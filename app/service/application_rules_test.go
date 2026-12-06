package service

import (
	"testing"

	"sipasdos/app/model"
)

func TestCanTransitionApplication(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{model.ApplicationSubmitted, model.ApplicationVerified, true},
		{model.ApplicationSubmitted, model.ApplicationRejected, true},
		{model.ApplicationSubmitted, model.ApplicationAccepted, false},
		{model.ApplicationVerified, model.ApplicationInterview, true},
		{model.ApplicationVerified, model.ApplicationRejected, true},
		{model.ApplicationInterview, model.ApplicationAccepted, true},
		{model.ApplicationInterview, model.ApplicationRejected, true},
		{model.ApplicationAccepted, model.ApplicationRejected, false},
		{model.ApplicationRejected, model.ApplicationVerified, false},
	}

	for _, tc := range cases {
		if got := CanTransitionApplication(tc.from, tc.to); got != tc.want {
			t.Errorf("%s -> %s: harap %v, dapat %v", tc.from, tc.to, tc.want, got)
		}
	}
}

func TestValidateApply(t *testing.T) {
	validDocs := []model.DocumentInput{
		{Type: model.DocumentCV, FileURL: "https://drive.example.com/cv.pdf"},
		{Type: model.DocumentTranscript, FileURL: "https://drive.example.com/transkrip.pdf"},
	}

	t.Run("lamaran valid", func(t *testing.T) {
		ctxData := model.ApplyContext{
			PeriodStatus:   model.PeriodOpen,
			MinIPK:         3.25,
			StudentIPK:     3.80,
			AlreadyApplied: false,
		}
		app, docs, errs := ValidateApply(1, 5, ctxData, model.CreateApplicationRequest{
			Motivation: "Tertarik membantu praktikum struktur data",
			Documents:  validDocs,
		})
		if len(errs) != 0 {
			t.Fatalf("tidak seharusnya error: %v", errs)
		}
		if app.Status != model.ApplicationSubmitted || len(docs) != 2 {
			t.Errorf("hasil tidak sesuai: %+v, docs=%d", app, len(docs))
		}
	})

	t.Run("ditolak saat periode closed, double apply, IPK kurang, dan tanpa transkrip", func(t *testing.T) {
		ctxData := model.ApplyContext{
			PeriodStatus:   model.PeriodClosed,
			MinIPK:         3.50,
			StudentIPK:     3.10,
			AlreadyApplied: true,
		}
		_, _, errs := ValidateApply(1, 5, ctxData, model.CreateApplicationRequest{
			Motivation: "",
			Documents:  []model.DocumentInput{{Type: model.DocumentCV, FileURL: "https://drive.example.com/cv.pdf"}},
		})
		for _, field := range []string{"period", "vacancy_id", "ipk", "motivation", "documents"} {
			if errs[field] == "" {
				t.Errorf("harap error pada field %q", field)
			}
		}
	})
}

func TestValidateTransitionApplication(t *testing.T) {
	current := model.Application{ID: 1, Status: model.ApplicationSubmitted}

	updated, errs := ValidateTransitionApplication(current, model.UpdateApplicationStatusRequest{
		Status: model.ApplicationVerified,
	})
	if len(errs) != 0 || updated.Status != model.ApplicationVerified {
		t.Fatalf("transisi submitted -> verified seharusnya berhasil: %v", errs)
	}

	if _, errs := ValidateTransitionApplication(current, model.UpdateApplicationStatusRequest{
		Status: model.ApplicationAccepted,
	}); errs["status"] == "" {
		t.Error("transisi submitted -> accepted seharusnya ditolak")
	}
}