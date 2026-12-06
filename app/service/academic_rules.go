package service

import (
	"math"
	"regexp"
	"strings"

	"sipasdos/app/model"
)

// File ini berisi business rules MURNI untuk data akademik: program studi,
// profil mahasiswa, profil dosen, dan mata kuliah. Tidak ada fiber.Ctx,
// tidak ada database; semuanya bisa diuji tanpa server.
//
// Pola setiap entitas sama dengan period_rules.go:
//   ValidateCreateX, ValidateReplaceX, ApplyPatchX, IsEmptyPatchX.
// Untuk PUT dan PATCH, hasil akhirnya (entitas gabungan) divalidasi ulang
// dengan fungsi cek yang sama dengan POST, supaya aturannya tidak ganda.

const (
	maxAcademicNameLength = 100
	minSemester           = 1
	maxSemester           = 14
	maxIPK                = 4.0
	msgRequired           = "wajib diisi"
	msgPositiveID         = "wajib diisi dengan angka positif"
	msgMaxName            = "maksimal 100 karakter"
	msgIPKRange           = "harus di antara 0 sampai 4"
	msgIPKDecimals        = "maksimal 2 angka di belakang koma"
	msgSemesterBand       = "harus di antara 1 sampai 14"
)

var (
	nimPattern        = regexp.MustCompile(`^[0-9]{8,20}$`)
	nidnPattern       = regexp.MustCompile(`^[0-9]{10}$`)
	courseCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{1,19}$`)
)

// StudyProgramSortable, StudentSortable, LecturerSortable, dan CourseSortable
// adalah kolom yang boleh dipakai pada ?sort=.
var (
	StudyProgramSortable = map[string]bool{"id": true, "name": true}
	StudentSortable      = map[string]bool{"id": true, "nim": true, "semester": true, "ipk": true}
	LecturerSortable     = map[string]bool{"id": true, "nidn": true}
	CourseSortable       = map[string]bool{"id": true, "code": true, "name": true}
)

// ---------- fungsi cek yang dipakai bersama ----------

func checkName(errs map[string]string, field, value string) string {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		errs[field] = msgRequired
	case len([]rune(value)) > maxAcademicNameLength:
		errs[field] = msgMaxName
	}
	return value
}

func checkID(errs map[string]string, field string, value int) {
	if value < 1 {
		errs[field] = msgPositiveID
	}
}

// isTwoDecimals memastikan nilai tidak punya lebih dari dua angka desimal,
// karena kolom NUMERIC(3,2) di database akan membulatkannya diam-diam.
func isTwoDecimals(v float64) bool {
	return math.Abs(v*100-math.Round(v*100)) < 1e-6
}

func checkIPK(errs map[string]string, field string, value float64) {
	switch {
	case value < 0 || value > maxIPK:
		errs[field] = msgIPKRange
	case !isTwoDecimals(value):
		errs[field] = msgIPKDecimals
	}
}

func checkSemester(errs map[string]string, value int) {
	if value < minSemester || value > maxSemester {
		errs["semester"] = msgSemesterBand
	}
}

// checkNIM mengembalikan NIM yang sudah dirapikan. NIM berupa 8-20 digit.
func checkNIM(errs map[string]string, value string) string {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		errs["nim"] = msgRequired
	case !nimPattern.MatchString(value):
		errs["nim"] = "harus berupa 8 sampai 20 digit angka"
	}
	return value
}

// checkNIDN mengembalikan NIDN yang sudah dirapikan. NIDN berupa 10 digit.
func checkNIDN(errs map[string]string, value string) string {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		errs["nidn"] = msgRequired
	case !nidnPattern.MatchString(value):
		errs["nidn"] = "harus berupa 10 digit angka"
	}
	return value
}

// checkCourseCode mengembalikan kode dalam huruf besar. Contoh: TIF1234, MK-01.
func checkCourseCode(errs map[string]string, value string) string {
	value = strings.ToUpper(strings.TrimSpace(value))
	switch {
	case value == "":
		errs["code"] = msgRequired
	case !courseCodePattern.MatchString(value):
		errs["code"] = "2 sampai 20 karakter: huruf, angka, atau tanda hubung"
	}
	return value
}

// ---------- program studi ----------

func ValidateCreateStudyProgram(
	req model.CreateStudyProgramRequest,
) (model.StudyProgram, map[string]string) {
	errs := map[string]string{}
	name := checkName(errs, "name", req.Name)
	if len(errs) > 0 {
		return model.StudyProgram{}, errs
	}
	return model.StudyProgram{Name: name}, errs
}

func ValidateReplaceStudyProgram(
	current model.StudyProgram, req model.ReplaceStudyProgramRequest,
) (model.StudyProgram, map[string]string) {
	errs := map[string]string{}
	name := checkName(errs, "name", req.Name)
	if len(errs) > 0 {
		return current, errs
	}
	current.Name = name
	return current, errs
}

func ApplyPatchStudyProgram(
	current model.StudyProgram, req model.PatchStudyProgramRequest,
) (model.StudyProgram, map[string]string) {
	errs := map[string]string{}
	updated := current
	if req.Name != nil {
		updated.Name = checkName(errs, "name", *req.Name)
	}
	return updated, errs
}

func IsEmptyPatchStudyProgram(req model.PatchStudyProgramRequest) bool {
	return req.Name == nil
}

// ---------- profil mahasiswa ----------

// checkStudentFields memeriksa field yang boleh diubah dan mengembalikan
// NIM yang sudah dirapikan.
func checkStudentFields(
	errs map[string]string, nim string, programID, semester int, ipk float64,
) string {
	nim = checkNIM(errs, nim)
	checkID(errs, "study_program_id", programID)
	checkSemester(errs, semester)
	checkIPK(errs, "ipk", ipk)
	return nim
}

func ValidateCreateStudent(req model.CreateStudentRequest) (model.Student, map[string]string) {
	errs := map[string]string{}
	checkID(errs, "user_id", req.UserID)
	nim := checkStudentFields(errs, req.NIM, req.StudyProgramID, req.Semester, req.IPK)
	if len(errs) > 0 {
		return model.Student{}, errs
	}
	return model.Student{
		UserID:         req.UserID,
		NIM:            nim,
		StudyProgramID: req.StudyProgramID,
		Semester:       req.Semester,
		IPK:            req.IPK,
	}, errs
}

func ValidateReplaceStudent(
	current model.Student, req model.ReplaceStudentRequest,
) (model.Student, map[string]string) {
	errs := map[string]string{}
	nim := checkStudentFields(errs, req.NIM, req.StudyProgramID, req.Semester, req.IPK)
	if len(errs) > 0 {
		return current, errs
	}
	current.NIM = nim
	current.StudyProgramID = req.StudyProgramID
	current.Semester = req.Semester
	current.IPK = req.IPK
	return current, errs
}

func ApplyPatchStudent(
	current model.Student, req model.PatchStudentRequest,
) (model.Student, map[string]string) {
	updated := current
	if req.NIM != nil {
		updated.NIM = *req.NIM
	}
	if req.StudyProgramID != nil {
		updated.StudyProgramID = *req.StudyProgramID
	}
	if req.Semester != nil {
		updated.Semester = *req.Semester
	}
	if req.IPK != nil {
		updated.IPK = *req.IPK
	}

	// Entitas gabungan divalidasi dengan aturan yang sama seperti POST.
	errs := map[string]string{}
	updated.NIM = checkStudentFields(errs,
		updated.NIM, updated.StudyProgramID, updated.Semester, updated.IPK)
	return updated, errs
}

func IsEmptyPatchStudent(req model.PatchStudentRequest) bool {
	return req.NIM == nil && req.StudyProgramID == nil && req.Semester == nil && req.IPK == nil
}

// CanReadStudent: admin dan dosen boleh melihat profil mana pun;
// mahasiswa hanya profilnya sendiri.
func CanReadStudent(role string, userID int, s model.Student) bool {
	switch role {
	case model.RoleAdmin, model.RoleLecturer:
		return true
	case model.RoleStudent:
		return s.UserID == userID
	}
	return false
}

// CanWriteStudent: admin boleh mengubah profil mana pun; mahasiswa hanya
// profilnya sendiri; dosen tidak boleh mengubah profil mahasiswa.
func CanWriteStudent(role string, userID int, s model.Student) bool {
	switch role {
	case model.RoleAdmin:
		return true
	case model.RoleStudent:
		return s.UserID == userID
	}
	return false
}

// ---------- profil dosen ----------

func ValidateCreateLecturer(req model.CreateLecturerRequest) (model.Lecturer, map[string]string) {
	errs := map[string]string{}
	checkID(errs, "user_id", req.UserID)
	nidn := checkNIDN(errs, req.NIDN)
	checkID(errs, "study_program_id", req.StudyProgramID)
	if len(errs) > 0 {
		return model.Lecturer{}, errs
	}
	return model.Lecturer{
		UserID:         req.UserID,
		NIDN:           nidn,
		StudyProgramID: req.StudyProgramID,
	}, errs
}

func ValidateReplaceLecturer(
	current model.Lecturer, req model.ReplaceLecturerRequest,
) (model.Lecturer, map[string]string) {
	errs := map[string]string{}
	nidn := checkNIDN(errs, req.NIDN)
	checkID(errs, "study_program_id", req.StudyProgramID)
	if len(errs) > 0 {
		return current, errs
	}
	current.NIDN = nidn
	current.StudyProgramID = req.StudyProgramID
	return current, errs
}

func ApplyPatchLecturer(
	current model.Lecturer, req model.PatchLecturerRequest,
) (model.Lecturer, map[string]string) {
	updated := current
	if req.NIDN != nil {
		updated.NIDN = *req.NIDN
	}
	if req.StudyProgramID != nil {
		updated.StudyProgramID = *req.StudyProgramID
	}

	errs := map[string]string{}
	updated.NIDN = checkNIDN(errs, updated.NIDN)
	checkID(errs, "study_program_id", updated.StudyProgramID)
	return updated, errs
}

func IsEmptyPatchLecturer(req model.PatchLecturerRequest) bool {
	return req.NIDN == nil && req.StudyProgramID == nil
}

// ---------- mata kuliah ----------

func checkCourseFields(
	errs map[string]string, code, name string, programID int,
) (string, string) {
	code = checkCourseCode(errs, code)
	name = checkName(errs, "name", name)
	checkID(errs, "study_program_id", programID)
	return code, name
}

func ValidateCreateCourse(req model.CreateCourseRequest) (model.Course, map[string]string) {
	errs := map[string]string{}
	code, name := checkCourseFields(errs, req.Code, req.Name, req.StudyProgramID)
	if len(errs) > 0 {
		return model.Course{}, errs
	}
	return model.Course{Code: code, Name: name, StudyProgramID: req.StudyProgramID}, errs
}

func ValidateReplaceCourse(
	current model.Course, req model.ReplaceCourseRequest,
) (model.Course, map[string]string) {
	errs := map[string]string{}
	code, name := checkCourseFields(errs, req.Code, req.Name, req.StudyProgramID)
	if len(errs) > 0 {
		return current, errs
	}
	current.Code = code
	current.Name = name
	current.StudyProgramID = req.StudyProgramID
	return current, errs
}

func ApplyPatchCourse(
	current model.Course, req model.PatchCourseRequest,
) (model.Course, map[string]string) {
	updated := current
	if req.Code != nil {
		updated.Code = *req.Code
	}
	if req.Name != nil {
		updated.Name = *req.Name
	}
	if req.StudyProgramID != nil {
		updated.StudyProgramID = *req.StudyProgramID
	}

	errs := map[string]string{}
	updated.Code, updated.Name = checkCourseFields(errs,
		updated.Code, updated.Name, updated.StudyProgramID)
	return updated, errs
}

func IsEmptyPatchCourse(req model.PatchCourseRequest) bool {
	return req.Code == nil && req.Name == nil && req.StudyProgramID == nil
}
