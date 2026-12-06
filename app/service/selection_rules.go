package service

import (
	"strings"
	"time"

	"sipasdos/app/model"
)

func ValidateScheduleInterview(
	app model.Application,
	req model.ScheduleInterviewRequest,
	now time.Time,
) (model.Interview, map[string]string) {
	errs := map[string]string{}

	if app.Status != model.ApplicationVerified && app.Status != model.ApplicationInterview {
		errs["status"] = "wawancara hanya dapat dijadwalkan untuk lamaran berstatus verified atau interview"
	}

	scheduledAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.ScheduledAt))
	if err != nil {
		errs["scheduled_at"] = "wajib diisi dengan format RFC3339 (contoh: 2026-12-10T09:00:00+07:00)"
	} else if scheduledAt.Before(now) {
		errs["scheduled_at"] = "jadwal wawancara tidak boleh di masa lalu"
	}

	location := strings.TrimSpace(req.Location)
	if location == "" {
		errs["location"] = "lokasi atau tautan wawancara wajib diisi"
	} else if len([]rune(location)) > 150 {
		errs["location"] = "maksimal 150 karakter"
	}

	if len(errs) > 0 {
		return model.Interview{}, errs
	}

	return model.Interview{
		ApplicationID: app.ID,
		ScheduledAt:   scheduledAt,
		Location:      location,
		Notes:         strings.TrimSpace(req.Notes),
	}, errs
}

func ValidateAssessment(
	app model.Application,
	lecturerID int,
	req model.CreateAssessmentRequest,
) (model.Assessment, map[string]string) {
	errs := map[string]string{}

	if app.Status == model.ApplicationSubmitted || app.Status == model.ApplicationRejected {
		errs["status"] = "penilaian hanya dapat diberikan setelah berkas diverifikasi dan belum ditolak"
	}
	if lecturerID < 1 {
		errs["lecturer_id"] = "profil dosen penilai tidak valid"
	}
	if req.Score < 0 || req.Score > 100 {
		errs["score"] = "nilai harus antara 0 sampai 100"
	}

	if len(errs) > 0 {
		return model.Assessment{}, errs
	}

	return model.Assessment{
		ApplicationID: app.ID,
		LecturerID:    lecturerID,
		Score:         req.Score,
		Comment:       strings.TrimSpace(req.Comment),
	}, errs
}