package service

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"sipasdos/app/model"
	"sipasdos/app/repository"
	"sipasdos/helper"
)

const studentEntity = "profil mahasiswa"

// StudentService menerima *fiber.Ctx (peran controller) dan memanggil business
// rules di academic_rules.go (peran use case). Polanya sama dengan PeriodService.
type StudentService struct {
	repo repository.StudentRepository
}

// NewStudentService menerima INTERFACE, bukan struct konkret.
func NewStudentService(repo repository.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

// allowed membaca identitas dari JWT (diisi middleware) lalu bertanya pada
// aturan murni apakah role dan pemilik profil ini boleh melakukan aksinya.
func (s *StudentService) allowed(
	c *fiber.Ctx, profile model.Student, rule func(string, int, model.Student) bool,
) bool {
	uid, role, ok := helper.CurrentUser(c)
	return ok && rule(role, uid, profile)
}

func (s *StudentService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c, StudentSortable)
	items, total, err := s.repo.FindAll(ctx, q)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil data profil mahasiswa")
	}

	return helper.SuccessList(c, "daftar profil mahasiswa berhasil diambil", items, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

func (s *StudentService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, studentEntity, "gagal mengambil data profil mahasiswa")
	}
	if !s.allowed(c, item, CanReadStudent) {
		return helper.Fail(c, fiber.StatusForbidden, "akses ditolak untuk profil ini")
	}
	return helper.Success(c, fiber.StatusOK, "profil mahasiswa ditemukan", item)
}

func (s *StudentService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	// Mahasiswa hanya boleh membuat profil untuk akunnya sendiri.
	if uid, role, ok := helper.CurrentUser(c); ok && role == model.RoleStudent {
		req.UserID = uid
	}

	item, errs := ValidateCreateStudent(req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	created, err := s.repo.Create(ctx, item)
	if err != nil {
		return translateError(c, err, studentEntity, "gagal menyimpan profil mahasiswa")
	}
	return helper.Created(c, "profil mahasiswa berhasil dibuat", created,
		"/api/v1/students/"+strconv.Itoa(created.ID))
}

func (s *StudentService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.ReplaceStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, studentEntity, "gagal mengambil data profil mahasiswa")
	}
	if !s.allowed(c, current, CanWriteStudent) {
		return helper.Fail(c, fiber.StatusForbidden, "akses ditolak untuk profil ini")
	}

	updated, errs := ValidateReplaceStudent(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, studentEntity, "gagal memperbarui profil mahasiswa")
	}
	return helper.Success(c, fiber.StatusOK, "profil mahasiswa berhasil diganti seluruhnya", result)
}

func (s *StudentService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.PatchStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if IsEmptyPatchStudent(req) {
		return helper.Fail(c, fiber.StatusBadRequest, "tidak ada field yang diubah")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, studentEntity, "gagal mengambil data profil mahasiswa")
	}
	if !s.allowed(c, current, CanWriteStudent) {
		return helper.Fail(c, fiber.StatusForbidden, "akses ditolak untuk profil ini")
	}

	updated, errs := ApplyPatchStudent(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	result, err := s.repo.Update(ctx, updated)
	if err != nil {
		return translateError(c, err, studentEntity, "gagal memperbarui profil mahasiswa")
	}
	return helper.Success(c, fiber.StatusOK, "profil mahasiswa berhasil diperbarui sebagian", result)
}

func (s *StudentService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, studentEntity, "gagal mengambil data profil mahasiswa")
	}
	if !s.allowed(c, current, CanWriteStudent) {
		return helper.Fail(c, fiber.StatusForbidden, "akses ditolak untuk profil ini")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, studentEntity, "gagal menghapus profil mahasiswa")
	}
	return helper.NoContent(c)
}
