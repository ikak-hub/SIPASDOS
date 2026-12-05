package service

import (
	"strings"

	"sipasdos/app/model"
)

// Business rules MURNI untuk lowongan asdos. Tidak menyentuh Fiber maupun
// database. Aturan yang butuh data periode (status closed) menerima periode
// sebagai argumen; service-lah yang mengambilnya dari repository.

const maxDescriptionLength = 1000

// VacancySortable adalah kolom yang boleh dipakai pada ?sort=.
var VacancySortable = map[string]bool{
	"id": true, "period_id": true, "course_id": true, "quota": true, "min_ipk": true,
}

// checkVacancyFields memeriksa seluruh field lowongan dan mengembalikan
// deskripsi yang sudah dirapikan.
func checkVacancyFields(
	errs map[string]string, v model.Vacancy,
) string {
	checkID(errs, "period_id", v.PeriodID)
	checkID(errs, "course_id", v.CourseID)
	checkID(errs, "lecturer_id", v.LecturerID)

	if v.Quota <= 0 {
		errs["quota"] = "harus lebih dari 0"
	}
	checkIPK(errs, "min_ipk", v.MinIPK)

	desc := strings.TrimSpace(v.Description)
	if len([]rune(desc)) > maxDescriptionLength {
		errs["description"] = "maksimal 1000 karakter"
	}
	return desc
}

// CheckPeriodAcceptsVacancy menolak perubahan lowongan pada periode closed.
// Mengembalikan pesan error dan false bila ditolak.
func CheckPeriodAcceptsVacancy(period model.RecruitmentPeriod) (string, bool) {
	if period.Status == model.PeriodClosed {
		return "periode rekrutmen sudah ditutup", false
	}
	return "", true
}

func ValidateCreateVacancy(req model.CreateVacancyRequest) (model.Vacancy, map[string]string) {
	v := model.Vacancy{
		PeriodID:    req.PeriodID,
		CourseID:    req.CourseID,
		LecturerID:  req.LecturerID,
		Quota:       req.Quota,
		MinIPK:      req.MinIPK,
		Description: req.Description,
	}
	errs := map[string]string{}
	v.Description = checkVacancyFields(errs, v)
	if len(errs) > 0 {
		return model.Vacancy{}, errs
	}
	return v, errs
}

func ValidateReplaceVacancy(
	current model.Vacancy, req model.ReplaceVacancyRequest,
) (model.Vacancy, map[string]string) {
	v := model.Vacancy{
		ID:          current.ID,
		PeriodID:    req.PeriodID,
		CourseID:    req.CourseID,
		LecturerID:  req.LecturerID,
		Quota:       req.Quota,
		MinIPK:      req.MinIPK,
		Description: req.Description,
	}
	errs := map[string]string{}
	v.Description = checkVacancyFields(errs, v)
	if len(errs) > 0 {
		return current, errs
	}
	return v, errs
}

func ApplyPatchVacancy(
	current model.Vacancy, req model.PatchVacancyRequest,
) (model.Vacancy, map[string]string) {
	updated := current
	if req.PeriodID != nil {
		updated.PeriodID = *req.PeriodID
	}
	if req.CourseID != nil {
		updated.CourseID = *req.CourseID
	}
	if req.LecturerID != nil {
		updated.LecturerID = *req.LecturerID
	}
	if req.Quota != nil {
		updated.Quota = *req.Quota
	}
	if req.MinIPK != nil {
		updated.MinIPK = *req.MinIPK
	}
	if req.Description != nil {
		updated.Description = *req.Description
	}

	errs := map[string]string{}
	updated.Description = checkVacancyFields(errs, updated)
	return updated, errs
}

func IsEmptyPatchVacancy(req model.PatchVacancyRequest) bool {
	return req.PeriodID == nil && req.CourseID == nil && req.LecturerID == nil &&
		req.Quota == nil && req.MinIPK == nil && req.Description == nil
}
