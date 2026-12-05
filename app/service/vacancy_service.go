package service

import (
	"context"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"sipasdos/app/model"
	"sipasdos/app/repository"
	"sipasdos/helper"
)

const vacancyEntity = "lowongan"

// VacancyService memegang dua peran seperti service lainnya (controller dan
// use case). Selain VacancyRepository, ia memakai PeriodRepository karena
// lowongan tidak boleh dibuat atau diubah pada periode yang sudah closed.
type VacancyService struct {
	repo    repository.VacancyRepository
	periods repository.PeriodRepository
}

func NewVacancyService(
	repo repository.VacancyRepository, periods repository.PeriodRepository,
) *VacancyService {
	return &VacancyService{repo: repo, periods: periods}
}

// periodErrors memeriksa setiap periode yang terlibat: harus ada dan tidak
// closed. Error kembalian adalah kegagalan sistem (bukan kesalahan input).
func (s *VacancyService) periodErrors(
	ctx context.Context, periodIDs ...int,
) (map[string]string, error) {
	errs := map[string]string{}
	for _, id := range periodIDs {
		period, err := s.periods.FindByID(ctx, id)
		if errors.Is(err, repository.ErrNotFound) {
			errs["period_id"] = "periode rekrutmen tidak ditemukan"
			continue
		}
		if err != nil {
			return nil, err
		}
		if msg, ok := CheckPeriodAcceptsVacancy(period); !ok {
			errs["period_id"] = msg
		}
	}
	return errs, nil
}

func (s *VacancyService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c, VacancySortable)
	filter := model.VacancyFilter{
		PeriodID: c.QueryInt("period_id", 0),
		CourseID: c.QueryInt("course_id", 0),
	}

	items, total, err := s.repo.FindAll(ctx, q, filter)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil data lowongan")
	}

	return helper.SuccessList(c, "daftar lowongan berhasil diambil", items, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

func (s *VacancyService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, vacancyEntity, "gagal mengambil data lowongan")
	}
	return helper.Success(c, fiber.StatusOK, "lowongan ditemukan", item)
}

func (s *VacancyService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateVacancyRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	vacancy, errs := ValidateCreateVacancy(req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	periodErrs, err := s.periodErrors(ctx, vacancy.PeriodID)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memeriksa periode rekrutmen")
	}
	if len(periodErrs) > 0 {
		return helper.FailValidation(c, periodErrs)
	}

	created, err := s.repo.Create(ctx, vacancy)
	if err != nil {
		return translateError(c, err, vacancyEntity, "gagal menyimpan lowongan")
	}
	return helper.Created(c, "lowongan berhasil dibuat", created,
		"/api/v1/vacancies/"+strconv.Itoa(created.ID))
}

func (s *VacancyService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.ReplaceVacancyRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, vacancyEntity, "gagal mengambil data lowongan")
	}

	updated, errs := ValidateReplaceVacancy(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	// Periode lama dan baru sama-sama tidak boleh closed.
	periodErrs, err := s.periodErrors(ctx, current.PeriodID, updated.PeriodID)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memeriksa periode rekrutmen")
	}
	if len(periodErrs) > 0 {
		return helper.FailValidation(c, periodErrs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, vacancyEntity, "gagal memperbarui lowongan")
	}
	return helper.Success(c, fiber.StatusOK, "lowongan berhasil diganti seluruhnya", result)
}

func (s *VacancyService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.PatchVacancyRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if IsEmptyPatchVacancy(req) {
		return helper.Fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, vacancyEntity, "gagal mengambil data lowongan")
	}

	updated, errs := ApplyPatchVacancy(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	periodErrs, err := s.periodErrors(ctx, current.PeriodID, updated.PeriodID)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memeriksa periode rekrutmen")
	}
	if len(periodErrs) > 0 {
		return helper.FailValidation(c, periodErrs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, vacancyEntity, "gagal memperbarui lowongan")
	}
	return helper.Success(c, fiber.StatusOK, "lowongan berhasil diperbarui sebagian", result)
}

func (s *VacancyService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, vacancyEntity, "gagal menghapus lowongan")
	}
	return helper.NoContent(c)
}
