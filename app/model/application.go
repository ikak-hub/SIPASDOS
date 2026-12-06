package model

import "time"

const (
	ApplicationSubmitted = "submitted"
	ApplicationVerified  = "verified"
	ApplicationInterview = "interview"
	ApplicationAccepted  = "accepted"
	ApplicationRejected  = "rejected"
)

type Application struct {
	ID         int                   `json:"id"`
	VacancyID  int                   `json:"vacancy_id"`
	StudentID  int                   `json:"student_id"`
	Motivation string                `json:"motivation"`
	Status     string                `json:"status"`
	AppliedAt  time.Time             `json:"applied_at"`
	Documents  []ApplicationDocument `json:"documents,omitempty"`
}

type DocumentInput struct {
	Type    string `json:"type"`
	FileURL string `json:"file_url"`
}

type CreateApplicationRequest struct {
	StudentID  int             `json:"student_id"`
	Motivation string          `json:"motivation"`
	Documents  []DocumentInput `json:"documents"`
}

type UpdateApplicationStatusRequest struct {
	Status string `json:"status"`
}

type ApplyContext struct {
	PeriodStatus   string
	MinIPK         float64
	StudentIPK     float64
	AlreadyApplied bool
}