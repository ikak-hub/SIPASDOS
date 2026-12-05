package model

type StudyProgram struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// CreateStudyProgramRequest dipakai untuk POST.
type CreateStudyProgramRequest struct {
	Name string `json:"name"`
}

// ReplaceStudyProgramRequest dipakai untuk PUT; seluruh field wajib ada.
type ReplaceStudyProgramRequest struct {
	Name string `json:"name"`
}

// PatchStudyProgramRequest dipakai untuk PATCH; field nil berarti tidak diubah.
type PatchStudyProgramRequest struct {
	Name *string `json:"name"`
}
