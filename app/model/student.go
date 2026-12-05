package model

type Student struct {
	ID             int     `json:"id"`
	UserID         int     `json:"user_id"`
	NIM            string  `json:"nim"`
	StudyProgramID int     `json:"study_program_id"`
	Semester       int     `json:"semester"`
	IPK            float64 `json:"ipk"`
}

// CreateStudentRequest dipakai untuk POST (melengkapi profil mahasiswa).
type CreateStudentRequest struct {
	UserID         int     `json:"user_id"`
	NIM            string  `json:"nim"`
	StudyProgramID int     `json:"study_program_id"`
	Semester       int     `json:"semester"`
	IPK            float64 `json:"ipk"`
}

// ReplaceStudentRequest dipakai untuk PUT. user_id tidak ikut karena
// pemilik profil tidak boleh berpindah akun setelah dibuat.
type ReplaceStudentRequest struct {
	NIM            string  `json:"nim"`
	StudyProgramID int     `json:"study_program_id"`
	Semester       int     `json:"semester"`
	IPK            float64 `json:"ipk"`
}

// PatchStudentRequest dipakai untuk PATCH; field nil berarti tidak diubah.
type PatchStudentRequest struct {
	NIM            *string  `json:"nim"`
	StudyProgramID *int     `json:"study_program_id"`
	Semester       *int     `json:"semester"`
	IPK            *float64 `json:"ipk"`
}
