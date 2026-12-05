package service

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"sipasdos/app/model"
	"sipasdos/app/repository"
	"sipasdos/helper"
)

const lecturerEntity = "data dosen"

// LecturerService menerima *fiber.Ctx (peran controller) dan memanggil business
// rules di academic_rules.go (peran use case). Polanya sama dengan PeriodService.
type LecturerService struct {
	repo repository.LecturerRepository
}

// NewLecturerService menerima INTERFACE, bukan struct konkret.
func NewLecturerService(repo repository.LecturerRepository) *LecturerService {
	return &LecturerService{repo: repo}
}

func (s *LecturerService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c, LecturerSortable)
	items, total, err := s.repo.FindAll(ctx, q)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil data data dosen")
	}

	return helper.SuccessList(c, "daftar data dosen berhasil diambil", items, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

func (s *LecturerService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, lecturerEntity, "gagal mengambil data data dosen")
	}
	return helper.Success(c, fiber.StatusOK, "data dosen ditemukan", item)
}

func (s *LecturerService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateLecturerRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	item, errs := ValidateCreateLecturer(req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	created, err := s.repo.Create(ctx, item)
	if err != nil {
		return translateError(c, err, lecturerEntity, "gagal menyimpan data dosen")
	}
	return helper.Created(c, "data dosen berhasil dibuat", created,
		"/api/v1/lecturers/"+strconv.Itoa(created.ID))
}

func (s *LecturerService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.ReplaceLecturerRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, lecturerEntity, "gagal mengambil data data dosen")
	}

	updated, errs := ValidateReplaceLecturer(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, lecturerEntity, "gagal memperbarui data dosen")
	}
	return helper.Success(c, fiber.StatusOK, "data dosen berhasil diganti seluruhnya", result)
}

func (s *LecturerService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.PatchLecturerRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if IsEmptyPatchLecturer(req) {
		return helper.Fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, lecturerEntity, "gagal mengambil data data dosen")
	}

	updated, errs := ApplyPatchLecturer(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, lecturerEntity, "gagal memperbarui data dosen")
	}
	return helper.Success(c, fiber.StatusOK, "data dosen berhasil diperbarui sebagian", result)
}

func (s *LecturerService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, lecturerEntity, "gagal menghapus data dosen")
	}
	return helper.NoContent(c)
}
