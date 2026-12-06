package service

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"sipasdos/app/model"
	"sipasdos/app/repository"
	"sipasdos/helper"
)

const studyProgramEntity = "program studi"

// StudyProgramService menerima *fiber.Ctx (peran controller) dan memanggil business
// rules di academic_rules.go (peran use case). Polanya sama dengan PeriodService.
type StudyProgramService struct {
	repo repository.StudyProgramRepository
}

// NewStudyProgramService menerima INTERFACE, bukan struct konkret.
func NewStudyProgramService(repo repository.StudyProgramRepository) *StudyProgramService {
	return &StudyProgramService{repo: repo}
}

func (s *StudyProgramService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c, StudyProgramSortable)
	items, total, err := s.repo.FindAll(ctx, q)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil data program studi")
	}

	return helper.SuccessList(c, "daftar program studi berhasil diambil", items, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

func (s *StudyProgramService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, studyProgramEntity, "gagal mengambil data program studi")
	}
	return helper.Success(c, fiber.StatusOK, "program studi ditemukan", item)
}

func (s *StudyProgramService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateStudyProgramRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	item, errs := ValidateCreateStudyProgram(req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	created, err := s.repo.Create(ctx, item)
	if err != nil {
		return translateError(c, err, studyProgramEntity, "gagal menyimpan program studi")
	}
	return helper.Created(c, "program studi berhasil dibuat", created,
		"/api/v1/study-programs/"+strconv.Itoa(created.ID))
}

func (s *StudyProgramService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.ReplaceStudyProgramRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, studyProgramEntity, "gagal mengambil data program studi")
	}

	updated, errs := ValidateReplaceStudyProgram(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, studyProgramEntity, "gagal memperbarui program studi")
	}
	return helper.Success(c, fiber.StatusOK, "program studi berhasil diganti seluruhnya", result)
}

func (s *StudyProgramService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.PatchStudyProgramRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if IsEmptyPatchStudyProgram(req) {
		return helper.Fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, studyProgramEntity, "gagal mengambil data program studi")
	}

	updated, errs := ApplyPatchStudyProgram(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, studyProgramEntity, "gagal memperbarui program studi")
	}
	return helper.Success(c, fiber.StatusOK, "program studi berhasil diperbarui sebagian", result)
}

func (s *StudyProgramService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, studyProgramEntity, "gagal menghapus program studi")
	}
	return helper.NoContent(c)
}
