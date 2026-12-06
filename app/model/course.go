package model

type Course struct {
	ID             int    `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	StudyProgramID int    `json:"study_program_id"`
}

type CourseFilter struct {
	StudyProgramID int
}

type CreateCourseRequest struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	StudyProgramID int    `json:"study_program_id"`
}

type ReplaceCourseRequest struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	StudyProgramID int    `json:"study_program_id"`
}

type PatchCourseRequest struct {
	Code           *string `json:"code"`
	Name           *string `json:"name"`
	StudyProgramID *int    `json:"study_program_id"`
}
