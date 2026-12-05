package model

type Vacancy struct {
	ID          int     `json:"id"`
	PeriodID    int     `json:"period_id"`
	CourseID    int     `json:"course_id"`
	LecturerID  int     `json:"lecturer_id"`
	Quota       int     `json:"quota"`
	MinIPK      float64 `json:"min_ipk"`
	Description string  `json:"description"`
}

// VacancyFilter berisi penyaring tambahan untuk GET /vacancies.
// Nilai 0 berarti penyaring tidak dipakai.
type VacancyFilter struct {
	PeriodID int
	CourseID int
}

// CreateVacancyRequest dipakai untuk POST.
type CreateVacancyRequest struct {
	PeriodID    int     `json:"period_id"`
	CourseID    int     `json:"course_id"`
	LecturerID  int     `json:"lecturer_id"`
	Quota       int     `json:"quota"`
	MinIPK      float64 `json:"min_ipk"`
	Description string  `json:"description"`
}

// ReplaceVacancyRequest dipakai untuk PUT; seluruh field wajib ada.
type ReplaceVacancyRequest struct {
	PeriodID    int     `json:"period_id"`
	CourseID    int     `json:"course_id"`
	LecturerID  int     `json:"lecturer_id"`
	Quota       int     `json:"quota"`
	MinIPK      float64 `json:"min_ipk"`
	Description string  `json:"description"`
}

// PatchVacancyRequest dipakai untuk PATCH; field nil berarti tidak diubah.
type PatchVacancyRequest struct {
	PeriodID    *int     `json:"period_id"`
	CourseID    *int     `json:"course_id"`
	LecturerID  *int     `json:"lecturer_id"`
	Quota       *int     `json:"quota"`
	MinIPK      *float64 `json:"min_ipk"`
	Description *string  `json:"description"`
}
