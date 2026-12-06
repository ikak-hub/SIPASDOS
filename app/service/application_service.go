package service

import (
	"fmt"
	"strconv"

	"sipasdos/app/model"
	"sipasdos/app/repository"
	"sipasdos/helper"

	"github.com/gofiber/fiber/v2"
)

const applicationEntity = "lamaran"

type ApplicationService struct {
	repo      repository.ApplicationRepository
	notifRepo repository.NotificationRepository
}

func NewApplicationService(
	repo repository.ApplicationRepository,
	notifRepo repository.NotificationRepository,
) *ApplicationService {
	return &ApplicationService{
		repo:      repo,
		notifRepo: notifRepo,
	}
}

func (s *ApplicationService) Apply(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	vacancyID, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id lowongan harus berupa angka positif")
	}

	var req model.CreateApplicationRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	studentID := req.StudentID
	if userID, ok := c.Locals("user_id").(int); ok && userID > 0 {
		if resolvedID, err := s.repo.FindStudentIDByUserID(ctx, userID); err == nil {
			studentID = resolvedID
		}
	}

	applyCtx, err := s.repo.GetApplyContext(ctx, vacancyID, studentID)
	if err != nil {
		return translateError(c, err, "lowongan atau profil mahasiswa", "gagal memeriksa syarat pendaftaran")
	}

	app, docs, errs := ValidateApply(vacancyID, studentID, applyCtx, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	created, err := s.repo.CreateWithDocuments(ctx, app, docs)
	if err != nil {
		return translateError(c, err, applicationEntity, "gagal menyimpan lamaran")
	}

	return helper.Created(c, "lamaran berhasil dikirim", created, "/api/v1/applications/"+strconv.Itoa(created.ID))
}

func (s *ApplicationService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c, ApplicationSortable)
	vacancyID := c.QueryInt("vacancy_id", 0)

	items, total, err := s.repo.FindAll(ctx, q, vacancyID)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil daftar lamaran")
	}

	totalPages := 0
	if q.Limit > 0 {
		totalPages = (total + q.Limit - 1) / q.Limit
	}

	return helper.SuccessList(c, "daftar lamaran berhasil diambil", items, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: totalPages,
	})
}

func (s *ApplicationService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, applicationEntity, "gagal mengambil detail lamaran")
	}

	return helper.Success(c, fiber.StatusOK, "lamaran ditemukan", item)
}

func (s *ApplicationService) UpdateStatus(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}

	var req model.UpdateApplicationStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	current, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, applicationEntity, "gagal mengambil data lamaran")
	}

	nextApp, errs := ValidateTransitionApplication(current, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	updated, err := s.repo.UpdateStatus(ctx, id, nextApp.Status)
	if err != nil {
		return translateError(c, err, applicationEntity, fmt.Sprintf("gagal mengubah status lamaran menjadi %s", nextApp.Status))
	}

	if s.notifRepo != nil {
		_ = s.notifRepo.CreateForApplication(
			ctx,
			id,
			fmt.Sprintf("Status lamaran Anda berubah menjadi %s", updated.Status),
		)
	}

	return helper.Success(c, fiber.StatusOK, "status lamaran berhasil diperbarui", updated)
}