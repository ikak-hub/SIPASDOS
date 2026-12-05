package service

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"sipasdos/app/model"
	"sipasdos/app/repository"
	"sipasdos/helper"
)

const courseEntity = "mata kuliah"

// CourseService menerima *fiber.Ctx (peran controller) dan memanggil business
// rules di academic_rules.go (peran use case). Polanya sama dengan PeriodService.
type CourseService struct {
	repo repository.CourseRepository
}

// NewCourseService menerima INTERFACE, bukan struct konkret.
func NewCourseService(repo repository.CourseRepository) *CourseService {
	return &CourseService{repo: repo}
}

func (s *CourseService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c, CourseSortable)
	filter := model.CourseFilter{StudyProgramID: c.QueryInt("study_program_id", 0)}
	items, total, err := s.repo.FindAll(ctx, q, filter)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil data mata kuliah")
	}

	return helper.SuccessList(c, "daftar mata kuliah berhasil diambil", items, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

func (s *CourseService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, courseEntity, "gagal mengambil data mata kuliah")
	}
	return helper.Success(c, fiber.StatusOK, "mata kuliah ditemukan", item)
}

func (s *CourseService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateCourseRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	item, errs := ValidateCreateCourse(req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	created, err := s.repo.Create(ctx, item)
	if err != nil {
		return translateError(c, err, courseEntity, "gagal menyimpan mata kuliah")
	}
	return helper.Created(c, "mata kuliah berhasil dibuat", created,
		"/api/v1/courses/"+strconv.Itoa(created.ID))
}

func (s *CourseService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.ReplaceCourseRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, courseEntity, "gagal mengambil data mata kuliah")
	}

	updated, errs := ValidateReplaceCourse(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, courseEntity, "gagal memperbarui mata kuliah")
	}
	return helper.Success(c, fiber.StatusOK, "mata kuliah berhasil diganti seluruhnya", result)
}

func (s *CourseService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.PatchCourseRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if IsEmptyPatchCourse(req) {
		return helper.Fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, courseEntity, "gagal mengambil data mata kuliah")
	}

	updated, errs := ApplyPatchCourse(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, courseEntity, "gagal memperbarui mata kuliah")
	}
	return helper.Success(c, fiber.StatusOK, "mata kuliah berhasil diperbarui sebagian", result)
}

func (s *CourseService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, courseEntity, "gagal menghapus mata kuliah")
	}
	return helper.NoContent(c)
}
