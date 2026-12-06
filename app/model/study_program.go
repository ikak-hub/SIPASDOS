package model

type StudyProgram struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CreateStudyProgramRequest struct {
	Name string `json:"name"`
}

type ReplaceStudyProgramRequest struct {
	Name string `json:"name"`
}

type PatchStudyProgramRequest struct {
	Name *string `json:"name"`
}
