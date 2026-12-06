package model

type Lecturer struct {
	ID             int    `json:"id"`
	UserID         int    `json:"user_id"`
	NIDN           string `json:"nidn"`
	StudyProgramID int    `json:"study_program_id"`
}

// CreateLecturerRequest dipakai untuk POST (data dosen).
type CreateLecturerRequest struct {
	UserID         int    `json:"user_id"`
	NIDN           string `json:"nidn"`
	StudyProgramID int    `json:"study_program_id"`
}

// ReplaceLecturerRequest dipakai untuk PUT. user_id tidak ikut karena
// pemilik profil tidak boleh berpindah akun setelah dibuat.
type ReplaceLecturerRequest struct {
	NIDN           string `json:"nidn"`
	StudyProgramID int    `json:"study_program_id"`
}

// PatchLecturerRequest dipakai untuk PATCH; field nil berarti tidak diubah.
type PatchLecturerRequest struct {
	NIDN           *string `json:"nidn"`
	StudyProgramID *int    `json:"study_program_id"`
}
