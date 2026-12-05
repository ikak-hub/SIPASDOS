package model

type Course struct {
	ID             int    `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	StudyProgramID int    `json:"study_program_id"`
}

// CourseFilter berisi penyaring tambahan untuk GET /courses.
// Nilai 0 berarti penyaring tidak dipakai.
type CourseFilter struct {
	StudyProgramID int
}

// CreateCourseRequest dipakai untuk POST.
type CreateCourseRequest struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	StudyProgramID int    `json:"study_program_id"`
}

// ReplaceCourseRequest dipakai untuk PUT; seluruh field wajib ada.
type ReplaceCourseRequest struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	StudyProgramID int    `json:"study_program_id"`
}

// PatchCourseRequest dipakai untuk PATCH; field nil berarti tidak diubah.
type PatchCourseRequest struct {
	Code           *string `json:"code"`
	Name           *string `json:"name"`
	StudyProgramID *int    `json:"study_program_id"`
}
