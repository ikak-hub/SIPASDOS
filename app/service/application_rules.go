package service

import (
	"fmt"
	"strings"

	"sipasdos/app/model"
)

var validApplicationStatus = map[string]bool{
	model.ApplicationSubmitted: true,
	model.ApplicationVerified:  true,
	model.ApplicationInterview: true,
	model.ApplicationAccepted:  true,
	model.ApplicationRejected:  true,
}

var validDocumentTypes = map[string]bool{
	model.DocumentCV:         true,
	model.DocumentTranscript: true,
	model.DocumentOther:      true,
}

var applicationTransitions = map[string][]string{
	model.ApplicationSubmitted: {model.ApplicationVerified, model.ApplicationRejected},
	model.ApplicationVerified:  {model.ApplicationInterview, model.ApplicationRejected},
	model.ApplicationInterview: {model.ApplicationAccepted, model.ApplicationRejected},
}

var ApplicationSortable = map[string]bool{
	"id":         true,
	"status":     true,
	"applied_at": true,
}

func CanTransitionApplication(from, to string) bool {
	if from == to {
		return true
	}
	for _, next := range applicationTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func ValidateApply(
	vacancyID int,
	studentID int,
	applyCtx model.ApplyContext,
	req model.CreateApplicationRequest,
) (model.Application, []model.ApplicationDocument, map[string]string) {
	errs := map[string]string{}

	if vacancyID < 1 {
		errs["vacancy_id"] = "lowongan tidak valid"
	}
	if studentID < 1 {
		errs["student_id"] = "profil mahasiswa wajib diisi"
	}
	if applyCtx.PeriodStatus != model.PeriodOpen {
		errs["period"] = "pendaftaran hanya dibuka saat periode rekrutmen berstatus open"
	}
	if applyCtx.AlreadyApplied {
		errs["vacancy_id"] = "mahasiswa sudah pernah melamar pada lowongan ini"
	}
	if applyCtx.StudentIPK < applyCtx.MinIPK {
		errs["ipk"] = fmt.Sprintf("IPK mahasiswa (%.2f) kurang dari syarat minimal (%.2f)", applyCtx.StudentIPK, applyCtx.MinIPK)
	}

	motivation := strings.TrimSpace(req.Motivation)
	if motivation == "" {
		errs["motivation"] = "motivasi melamar wajib diisi"
	}

	hasCV := false
	hasTranscript := false
	docs := make([]model.ApplicationDocument, 0, len(req.Documents))

	for i, d := range req.Documents {
		docType := strings.ToLower(strings.TrimSpace(d.Type))
		fileURL := strings.TrimSpace(d.FileURL)

		if !validDocumentTypes[docType] {
			errs[fmt.Sprintf("documents.%d.type", i)] = "tipe dokumen harus cv, transkrip, atau lainnya"
			continue
		}
		if fileURL == "" {
			errs[fmt.Sprintf("documents.%d.file_url", i)] = "file_url wajib diisi"
			continue
		}

		if docType == model.DocumentCV {
			hasCV = true
		}
		if docType == model.DocumentTranscript {
			hasTranscript = true
		}

		docs = append(docs, model.ApplicationDocument{
			Type:    docType,
			FileURL: fileURL,
		})
	}

	if !hasCV || !hasTranscript {
		errs["documents"] = "wajib melampirkan minimal dokumen cv dan transkrip"
	}

	if len(errs) > 0 {
		return model.Application{}, nil, errs
	}

	return model.Application{
		VacancyID:  vacancyID,
		StudentID:  studentID,
		Motivation: motivation,
		Status:     model.ApplicationSubmitted,
	}, docs, errs
}

func ValidateTransitionApplication(
	current model.Application,
	req model.UpdateApplicationStatusRequest,
) (model.Application, map[string]string) {
	errs := map[string]string{}
	next := strings.ToLower(strings.TrimSpace(req.Status))

	if !validApplicationStatus[next] {
		errs["status"] = "status harus salah satu dari submitted, verified, interview, accepted, rejected"
		return current, errs
	}
	if !CanTransitionApplication(current.Status, next) {
		errs["status"] = fmt.Sprintf("tidak bisa berpindah dari %s ke %s", current.Status, next)
		return current, errs
	}

	current.Status = next
	return current, errs
}