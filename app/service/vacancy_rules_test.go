package service

import (
	"strings"
	"testing"

	"sipasdos/app/model"
)

func validVacancyRequest() model.CreateVacancyRequest {
	return model.CreateVacancyRequest{
		PeriodID: 1, CourseID: 2, LecturerID: 3, Quota: 2, MinIPK: 3.25,
		Description: "  Membantu praktikum  ",
	}
}

func TestValidateCreateVacancy(t *testing.T) {
	t.Run("valid, deskripsi dirapikan", func(t *testing.T) {
		v, errs := ValidateCreateVacancy(validVacancyRequest())
		if len(errs) != 0 || v.Description != "Membantu praktikum" || v.Quota != 2 || v.MinIPK != 3.25 {
			t.Fatalf("tidak sesuai harapan: %+v %v", v, errs)
		}
	})

	cases := []struct {
		name   string
		mutate func(r *model.CreateVacancyRequest)
		field  string
	}{
		{"periode nol", func(r *model.CreateVacancyRequest) { r.PeriodID = 0 }, "period_id"},
		{"mata kuliah nol", func(r *model.CreateVacancyRequest) { r.CourseID = 0 }, "course_id"},
		{"dosen nol", func(r *model.CreateVacancyRequest) { r.LecturerID = 0 }, "lecturer_id"},
		{"kuota nol", func(r *model.CreateVacancyRequest) { r.Quota = 0 }, "quota"},
		{"kuota negatif", func(r *model.CreateVacancyRequest) { r.Quota = -1 }, "quota"},
		{"ipk negatif", func(r *model.CreateVacancyRequest) { r.MinIPK = -0.5 }, "min_ipk"},
		{"ipk di atas 4", func(r *model.CreateVacancyRequest) { r.MinIPK = 4.1 }, "min_ipk"},
		{"ipk 3 desimal", func(r *model.CreateVacancyRequest) { r.MinIPK = 3.251 }, "min_ipk"},
		{"deskripsi terlalu panjang", func(r *model.CreateVacancyRequest) { r.Description = strings.Repeat("x", 1001) }, "description"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := validVacancyRequest()
			tc.mutate(&r)
			if _, errs := ValidateCreateVacancy(r); !hasErr(errs, tc.field) {
				t.Errorf("harap error pada %q, dapat %v", tc.field, errs)
			}
		})
	}

	t.Run("batas ipk 0 dan 4 diterima, ipk 0 = tanpa syarat", func(t *testing.T) {
		for _, ipk := range []float64{0, 4} {
			r := validVacancyRequest()
			r.MinIPK = ipk
			if _, errs := ValidateCreateVacancy(r); len(errs) != 0 {
				t.Errorf("min_ipk=%v seharusnya lolos: %v", ipk, errs)
			}
		}
	})
}

func TestCheckPeriodAcceptsVacancy(t *testing.T) {
	cases := []struct {
		status string
		want   bool
	}{
		{model.PeriodDraft, true},
		{model.PeriodOpen, true},
		{model.PeriodClosed, false},
	}
	for _, tc := range cases {
		msg, ok := CheckPeriodAcceptsVacancy(model.RecruitmentPeriod{Status: tc.status})
		if ok != tc.want {
			t.Errorf("status %s: harap %v, dapat %v", tc.status, tc.want, ok)
		}
		if !ok && msg == "" {
			t.Errorf("status %s: penolakan harus membawa pesan", tc.status)
		}
	}
}

func TestValidateReplaceVacancy(t *testing.T) {
	current := model.Vacancy{ID: 11, PeriodID: 1, CourseID: 2, LecturerID: 3, Quota: 2, MinIPK: 3}

	got, errs := ValidateReplaceVacancy(current, model.ReplaceVacancyRequest{
		PeriodID: 1, CourseID: 5, LecturerID: 3, Quota: 4, MinIPK: 3.5, Description: "baru",
	})
	if len(errs) != 0 || got.ID != 11 || got.CourseID != 5 || got.Quota != 4 {
		t.Errorf("replace salah: %+v %v", got, errs)
	}

	if _, errs := ValidateReplaceVacancy(current, model.ReplaceVacancyRequest{}); len(errs) == 0 {
		t.Error("replace kosong seharusnya ditolak")
	}
}

func TestApplyPatchVacancy(t *testing.T) {
	current := model.Vacancy{ID: 11, PeriodID: 1, CourseID: 2, LecturerID: 3, Quota: 2, MinIPK: 3, Description: "lama"}

	t.Run("hanya mengubah field yang dikirim", func(t *testing.T) {
		got, errs := ApplyPatchVacancy(current, model.PatchVacancyRequest{Quota: ptr(5)})
		if len(errs) != 0 || got.Quota != 5 || got.MinIPK != 3 || got.Description != "lama" {
			t.Errorf("patch salah: %+v %v", got, errs)
		}
	})
	t.Run("min_ipk 0 diterapkan", func(t *testing.T) {
		got, errs := ApplyPatchVacancy(current, model.PatchVacancyRequest{MinIPK: ptr(0.0)})
		if len(errs) != 0 || got.MinIPK != 0 {
			t.Errorf("min_ipk 0 seharusnya diterapkan: %+v %v", got, errs)
		}
	})
	t.Run("nilai buruk ditolak", func(t *testing.T) {
		if _, errs := ApplyPatchVacancy(current, model.PatchVacancyRequest{Quota: ptr(0)}); !hasErr(errs, "quota") {
			t.Error("kuota 0 seharusnya ditolak")
		}
		if _, errs := ApplyPatchVacancy(current, model.PatchVacancyRequest{MinIPK: ptr(4.5)}); !hasErr(errs, "min_ipk") {
			t.Error("min_ipk 4.5 seharusnya ditolak")
		}
	})
	t.Run("patch kosong terdeteksi", func(t *testing.T) {
		if !IsEmptyPatchVacancy(model.PatchVacancyRequest{}) {
			t.Error("harus terdeteksi kosong")
		}
		if IsEmptyPatchVacancy(model.PatchVacancyRequest{MinIPK: ptr(0.0)}) {
			t.Error("min_ipk 0 bukan patch kosong")
		}
	})
}
