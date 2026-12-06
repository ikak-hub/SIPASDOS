package service

import (
	"strings"
	"testing"

	"sipasdos/app/model"
)

// Pengujian ini tidak menyalakan server, tidak menyentuh database,
// dan tidak membuat fiber.Ctx.

func ptr[T any](v T) *T { return &v }

func hasErr(errs map[string]string, field string) bool {
	_, ok := errs[field]
	return ok
}

func TestValidateCreateStudyProgram(t *testing.T) {
	t.Run("valid, nama dirapikan", func(t *testing.T) {
		sp, errs := ValidateCreateStudyProgram(model.CreateStudyProgramRequest{Name: "  D4 Teknik Informatika "})
		if len(errs) != 0 || sp.Name != "D4 Teknik Informatika" {
			t.Fatalf("tidak sesuai harapan: %+v %v", sp, errs)
		}
	})
	t.Run("kosong", func(t *testing.T) {
		if _, errs := ValidateCreateStudyProgram(model.CreateStudyProgramRequest{Name: "   "}); !hasErr(errs, "name") {
			t.Error("nama kosong seharusnya ditolak")
		}
	})
	t.Run("terlalu panjang", func(t *testing.T) {
		long := strings.Repeat("a", 101)
		if _, errs := ValidateCreateStudyProgram(model.CreateStudyProgramRequest{Name: long}); !hasErr(errs, "name") {
			t.Error("nama 101 karakter seharusnya ditolak")
		}
	})
}

func TestStudyProgramReplaceAndPatch(t *testing.T) {
	current := model.StudyProgram{ID: 3, Name: "Lama"}

	got, errs := ValidateReplaceStudyProgram(current, model.ReplaceStudyProgramRequest{Name: "Baru"})
	if len(errs) != 0 || got.ID != 3 || got.Name != "Baru" {
		t.Errorf("replace salah: %+v %v", got, errs)
	}
	if _, errs := ValidateReplaceStudyProgram(current, model.ReplaceStudyProgramRequest{}); !hasErr(errs, "name") {
		t.Error("replace dengan nama kosong seharusnya ditolak")
	}

	got, errs = ApplyPatchStudyProgram(current, model.PatchStudyProgramRequest{})
	if len(errs) != 0 || got != current {
		t.Error("patch kosong tidak boleh mengubah apa pun")
	}
	if !IsEmptyPatchStudyProgram(model.PatchStudyProgramRequest{}) {
		t.Error("patch kosong harus terdeteksi")
	}
	if _, errs := ApplyPatchStudyProgram(current, model.PatchStudyProgramRequest{Name: ptr("")}); !hasErr(errs, "name") {
		t.Error("patch nama kosong seharusnya ditolak")
	}
}

func TestValidateCreateStudent(t *testing.T) {
	valid := model.CreateStudentRequest{
		UserID: 1, NIM: "434241001", StudyProgramID: 2, Semester: 5, IPK: 3.75,
	}

	t.Run("valid", func(t *testing.T) {
		s, errs := ValidateCreateStudent(valid)
		if len(errs) != 0 || s.NIM != "434241001" || s.IPK != 3.75 {
			t.Fatalf("tidak sesuai harapan: %+v %v", s, errs)
		}
	})

	cases := []struct {
		name   string
		mutate func(r *model.CreateStudentRequest)
		field  string
	}{
		{"user_id nol", func(r *model.CreateStudentRequest) { r.UserID = 0 }, "user_id"},
		{"nim kosong", func(r *model.CreateStudentRequest) { r.NIM = "" }, "nim"},
		{"nim berisi huruf", func(r *model.CreateStudentRequest) { r.NIM = "43424100A" }, "nim"},
		{"nim terlalu pendek", func(r *model.CreateStudentRequest) { r.NIM = "1234567" }, "nim"},
		{"prodi nol", func(r *model.CreateStudentRequest) { r.StudyProgramID = 0 }, "study_program_id"},
		{"semester 0", func(r *model.CreateStudentRequest) { r.Semester = 0 }, "semester"},
		{"semester 15", func(r *model.CreateStudentRequest) { r.Semester = 15 }, "semester"},
		{"ipk negatif", func(r *model.CreateStudentRequest) { r.IPK = -0.1 }, "ipk"},
		{"ipk di atas 4", func(r *model.CreateStudentRequest) { r.IPK = 4.01 }, "ipk"},
		{"ipk 3 desimal", func(r *model.CreateStudentRequest) { r.IPK = 3.456 }, "ipk"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := valid
			tc.mutate(&r)
			if _, errs := ValidateCreateStudent(r); !hasErr(errs, tc.field) {
				t.Errorf("harap error pada %q, dapat %v", tc.field, errs)
			}
		})
	}

	t.Run("batas semester dan ipk diterima", func(t *testing.T) {
		for _, sem := range []int{1, 14} {
			for _, ipk := range []float64{0, 4} {
				r := valid
				r.Semester, r.IPK = sem, ipk
				if _, errs := ValidateCreateStudent(r); len(errs) != 0 {
					t.Errorf("semester=%d ipk=%v seharusnya lolos: %v", sem, ipk, errs)
				}
			}
		}
	})
}

func TestStudentReplaceAndPatch(t *testing.T) {
	current := model.Student{ID: 9, UserID: 4, NIM: "434241001", StudyProgramID: 2, Semester: 5, IPK: 3.5}

	t.Run("replace menjaga id dan user_id", func(t *testing.T) {
		got, errs := ValidateReplaceStudent(current, model.ReplaceStudentRequest{
			NIM: "434241002", StudyProgramID: 3, Semester: 6, IPK: 3.6,
		})
		if len(errs) != 0 || got.ID != 9 || got.UserID != 4 || got.NIM != "434241002" || got.Semester != 6 {
			t.Errorf("replace salah: %+v %v", got, errs)
		}
	})
	t.Run("replace wajib lengkap", func(t *testing.T) {
		_, errs := ValidateReplaceStudent(current, model.ReplaceStudentRequest{})
		for _, f := range []string{"nim", "study_program_id", "semester"} {
			if !hasErr(errs, f) {
				t.Errorf("harap error pada %q", f)
			}
		}
	})
	t.Run("patch hanya mengubah field yang dikirim", func(t *testing.T) {
		got, errs := ApplyPatchStudent(current, model.PatchStudentRequest{Semester: ptr(6)})
		if len(errs) != 0 || got.Semester != 6 || got.NIM != current.NIM || got.IPK != current.IPK {
			t.Errorf("patch salah: %+v %v", got, errs)
		}
	})
	t.Run("patch ipk nol sah (bukan dianggap tidak dikirim)", func(t *testing.T) {
		got, errs := ApplyPatchStudent(current, model.PatchStudentRequest{IPK: ptr(0.0)})
		if len(errs) != 0 || got.IPK != 0 {
			t.Errorf("ipk 0 seharusnya diterapkan: %+v %v", got, errs)
		}
	})
	t.Run("patch nilai buruk ditolak", func(t *testing.T) {
		if _, errs := ApplyPatchStudent(current, model.PatchStudentRequest{IPK: ptr(4.5)}); !hasErr(errs, "ipk") {
			t.Error("ipk 4.5 seharusnya ditolak")
		}
	})
	t.Run("patch kosong terdeteksi", func(t *testing.T) {
		if !IsEmptyPatchStudent(model.PatchStudentRequest{}) {
			t.Error("harus terdeteksi kosong")
		}
		if IsEmptyPatchStudent(model.PatchStudentRequest{IPK: ptr(0.0)}) {
			t.Error("ipk 0 bukan patch kosong")
		}
	})
}

func TestValidateCreateLecturer(t *testing.T) {
	valid := model.CreateLecturerRequest{UserID: 2, NIDN: "0712345678", StudyProgramID: 1}

	if l, errs := ValidateCreateLecturer(valid); len(errs) != 0 || l.NIDN != "0712345678" {
		t.Fatalf("valid seharusnya lolos: %+v %v", l, errs)
	}

	cases := []struct {
		name   string
		mutate func(r *model.CreateLecturerRequest)
		field  string
	}{
		{"user_id nol", func(r *model.CreateLecturerRequest) { r.UserID = 0 }, "user_id"},
		{"nidn kosong", func(r *model.CreateLecturerRequest) { r.NIDN = "" }, "nidn"},
		{"nidn 9 digit", func(r *model.CreateLecturerRequest) { r.NIDN = "071234567" }, "nidn"},
		{"nidn 11 digit", func(r *model.CreateLecturerRequest) { r.NIDN = "07123456789" }, "nidn"},
		{"nidn berisi huruf", func(r *model.CreateLecturerRequest) { r.NIDN = "07123456AB" }, "nidn"},
		{"prodi nol", func(r *model.CreateLecturerRequest) { r.StudyProgramID = 0 }, "study_program_id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := valid
			tc.mutate(&r)
			if _, errs := ValidateCreateLecturer(r); !hasErr(errs, tc.field) {
				t.Errorf("harap error pada %q, dapat %v", tc.field, errs)
			}
		})
	}
}

func TestLecturerReplaceAndPatch(t *testing.T) {
	current := model.Lecturer{ID: 5, UserID: 8, NIDN: "0712345678", StudyProgramID: 1}

	got, errs := ValidateReplaceLecturer(current, model.ReplaceLecturerRequest{NIDN: "0787654321", StudyProgramID: 2})
	if len(errs) != 0 || got.ID != 5 || got.UserID != 8 || got.StudyProgramID != 2 {
		t.Errorf("replace salah: %+v %v", got, errs)
	}
	got, errs = ApplyPatchLecturer(current, model.PatchLecturerRequest{StudyProgramID: ptr(3)})
	if len(errs) != 0 || got.StudyProgramID != 3 || got.NIDN != current.NIDN {
		t.Errorf("patch salah: %+v %v", got, errs)
	}
	if _, errs := ApplyPatchLecturer(current, model.PatchLecturerRequest{NIDN: ptr("abc")}); !hasErr(errs, "nidn") {
		t.Error("patch nidn buruk seharusnya ditolak")
	}
	if !IsEmptyPatchLecturer(model.PatchLecturerRequest{}) {
		t.Error("patch kosong harus terdeteksi")
	}
}

func TestValidateCreateCourse(t *testing.T) {
	t.Run("kode dijadikan huruf besar", func(t *testing.T) {
		c, errs := ValidateCreateCourse(model.CreateCourseRequest{
			Code: " tif1234 ", Name: " Pemrograman Backend ", StudyProgramID: 1,
		})
		if len(errs) != 0 || c.Code != "TIF1234" || c.Name != "Pemrograman Backend" {
			t.Fatalf("tidak sesuai harapan: %+v %v", c, errs)
		}
	})

	cases := []struct {
		name  string
		req   model.CreateCourseRequest
		field string
	}{
		{"kode kosong", model.CreateCourseRequest{Name: "X", StudyProgramID: 1}, "code"},
		{"kode berspasi", model.CreateCourseRequest{Code: "TIF 12", Name: "X", StudyProgramID: 1}, "code"},
		{"kode 1 karakter", model.CreateCourseRequest{Code: "T", Name: "X", StudyProgramID: 1}, "code"},
		{"kode 21 karakter", model.CreateCourseRequest{Code: strings.Repeat("A", 21), Name: "X", StudyProgramID: 1}, "code"},
		{"nama kosong", model.CreateCourseRequest{Code: "TIF1", StudyProgramID: 1}, "name"},
		{"prodi nol", model.CreateCourseRequest{Code: "TIF1", Name: "X"}, "study_program_id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, errs := ValidateCreateCourse(tc.req); !hasErr(errs, tc.field) {
				t.Errorf("harap error pada %q, dapat %v", tc.field, errs)
			}
		})
	}
}

func TestCourseReplaceAndPatch(t *testing.T) {
	current := model.Course{ID: 7, Code: "TIF1", Name: "Lama", StudyProgramID: 1}

	got, errs := ValidateReplaceCourse(current, model.ReplaceCourseRequest{Code: "tif2", Name: "Baru", StudyProgramID: 2})
	if len(errs) != 0 || got.ID != 7 || got.Code != "TIF2" || got.StudyProgramID != 2 {
		t.Errorf("replace salah: %+v %v", got, errs)
	}
	got, errs = ApplyPatchCourse(current, model.PatchCourseRequest{Name: ptr("Baru")})
	if len(errs) != 0 || got.Name != "Baru" || got.Code != "TIF1" {
		t.Errorf("patch salah: %+v %v", got, errs)
	}
	if _, errs := ApplyPatchCourse(current, model.PatchCourseRequest{Code: ptr("!!")}); !hasErr(errs, "code") {
		t.Error("patch kode buruk seharusnya ditolak")
	}
	if !IsEmptyPatchCourse(model.PatchCourseRequest{}) {
		t.Error("patch kosong harus terdeteksi")
	}
}

func TestStudentAccessRules(t *testing.T) {
	profile := model.Student{ID: 1, UserID: 10}

	cases := []struct {
		name        string
		role        string
		userID      int
		read, write bool
	}{
		{"admin", model.RoleAdmin, 99, true, true},
		{"dosen", model.RoleLecturer, 99, true, false},
		{"mahasiswa pemilik", model.RoleStudent, 10, true, true},
		{"mahasiswa lain", model.RoleStudent, 11, false, false},
		{"role tidak dikenal", "tamu", 10, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanReadStudent(tc.role, tc.userID, profile); got != tc.read {
				t.Errorf("read: harap %v, dapat %v", tc.read, got)
			}
			if got := CanWriteStudent(tc.role, tc.userID, profile); got != tc.write {
				t.Errorf("write: harap %v, dapat %v", tc.write, got)
			}
		})
	}
}
