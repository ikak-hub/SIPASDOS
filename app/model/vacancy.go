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

type VacancyFilter struct {
	PeriodID int
	CourseID int
}

type CreateVacancyRequest struct {
	PeriodID    int     `json:"period_id"`
	CourseID    int     `json:"course_id"`
	LecturerID  int     `json:"lecturer_id"`
	Quota       int     `json:"quota"`
	MinIPK      float64 `json:"min_ipk"`
	Description string  `json:"description"`
}

type ReplaceVacancyRequest struct {
	PeriodID    int     `json:"period_id"`
	CourseID    int     `json:"course_id"`
	LecturerID  int     `json:"lecturer_id"`
	Quota       int     `json:"quota"`
	MinIPK      float64 `json:"min_ipk"`
	Description string  `json:"description"`
}

type PatchVacancyRequest struct {
	PeriodID    *int     `json:"period_id"`
	CourseID    *int     `json:"course_id"`
	LecturerID  *int     `json:"lecturer_id"`
	Quota       *int     `json:"quota"`
	MinIPK      *float64 `json:"min_ipk"`
	Description *string  `json:"description"`
}
