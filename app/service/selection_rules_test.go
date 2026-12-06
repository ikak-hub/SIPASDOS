package service

import (
	"testing"
	"time"

	"sipasdos/app/model"
)

func TestValidateScheduleInterview(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	submitted := model.Application{ID: 1, Status: model.ApplicationSubmitted}
	verified := model.Application{ID: 1, Status: model.ApplicationVerified}

	if _, errs := ValidateScheduleInterview(submitted, model.ScheduleInterviewRequest{
		ScheduledAt: "2026-12-10T09:00:00Z",
		Location:    "Gedung C Ruang 202",
	}, now); errs["status"] == "" {
		t.Error("status submitted tidak boleh dijadwalkan wawancara")
	}

	if _, errs := ValidateScheduleInterview(verified, model.ScheduleInterviewRequest{
		ScheduledAt: "2026-12-01T09:00:00Z",
		Location:    "Gedung C Ruang 202",
	}, now); errs["scheduled_at"] == "" {
		t.Error("jadwal wawancara di masa lalu harus ditolak")
	}

	iv, errs := ValidateScheduleInterview(verified, model.ScheduleInterviewRequest{
		ScheduledAt: "2026-12-10T09:00:00+07:00",
		Location:    "  Gedung C Ruang 202  ",
		Notes:       "Bawa laptop",
	}, now)
	if len(errs) != 0 {
		t.Fatalf("tidak seharusnya error: %v", errs)
	}
	if iv.Location != "Gedung C Ruang 202" {
		t.Errorf("location belum di-trim: %q", iv.Location)
	}
}

func TestValidateAssessment(t *testing.T) {
	interviewApp := model.Application{ID: 2, Status: model.ApplicationInterview}

	if _, errs := ValidateAssessment(interviewApp, 3, model.CreateAssessmentRequest{
		Score:   105,
		Comment: "Over",
	}); errs["score"] == "" {
		t.Error("skor > 100 harus ditolak")
	}

	res, errs := ValidateAssessment(interviewApp, 3, model.CreateAssessmentRequest{
		Score:   88.5,
		Comment: "  Komunikasi jelas  ",
	})
	if len(errs) != 0 {
		t.Fatalf("tidak seharusnya error: %v", errs)
	}
	if res.Comment != "Komunikasi jelas" {
		t.Errorf("comment belum di-trim: %q", res.Comment)
	}
}