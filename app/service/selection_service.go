package service

import (
	"fmt"
	"strconv"
	"time"

	"sipasdos/app/model"
	"sipasdos/app/repository"
	"sipasdos/helper"

	"github.com/gofiber/fiber/v2"
)

type SelectionService struct {
	appRepo    repository.ApplicationRepository
	ivRepo     repository.InterviewRepository
	assessRepo repository.AssessmentRepository
	notifRepo  repository.NotificationRepository
}

func NewSelectionService(
	appRepo repository.ApplicationRepository,
	ivRepo repository.InterviewRepository,
	assessRepo repository.AssessmentRepository,
	notifRepo repository.NotificationRepository,
) *SelectionService {
	return &SelectionService{
		appRepo:    appRepo,
		ivRepo:     ivRepo,
		assessRepo: assessRepo,
		notifRepo:  notifRepo,
	}
}

func (s *SelectionService) ScheduleInterview(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	appID, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id lamaran harus berupa angka positif")
	}

	var req model.ScheduleInterviewRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	currentApp, err := s.appRepo.FindByID(ctx, appID)
	if err != nil {
		return translateError(c, err, applicationEntity, "gagal mengambil data lamaran")
	}

	iv, errs := ValidateScheduleInterview(currentApp, req, time.Now())
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	saved, err := s.ivRepo.Upsert(ctx, iv)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal menyimpan jadwal wawancara")
	}

	if currentApp.Status == model.ApplicationVerified {
		_, _ = s.appRepo.UpdateStatus(ctx, appID, model.ApplicationInterview)
	}
	_ = s.notifRepo.CreateForApplication(
		ctx,
		appID,
		fmt.Sprintf("Jadwal wawancara Anda ditetapkan pada %s di %s", saved.ScheduledAt.Format("02 Jan 2006 15:04"), saved.Location),
	)

	return helper.Created(c, "jadwal wawancara berhasil disimpan", saved, "/api/v1/applications/"+strconv.Itoa(appID)+"/interview")
}

func (s *SelectionService) GetInterview(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	appID, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id lamaran harus berupa angka positif")
	}

	iv, err := s.ivRepo.FindByApplicationID(ctx, appID)
	if err != nil {
		return translateError(c, err, "jadwal wawancara", "gagal mengambil jadwal wawancara")
	}

	return helper.Success(c, fiber.StatusOK, "jadwal wawancara ditemukan", iv)
}

func (s *SelectionService) SubmitAssessment(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	appID, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id lamaran harus berupa angka positif")
	}

	var req model.CreateAssessmentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	lecturerID := req.LecturerID
	if userID, ok := c.Locals("user_id").(int); ok && userID > 0 {
		if resolvedID, err := s.assessRepo.FindLecturerIDByUserID(ctx, userID); err == nil {
			lecturerID = resolvedID
		}
	}

	currentApp, err := s.appRepo.FindByID(ctx, appID)
	if err != nil {
		return translateError(c, err, applicationEntity, "gagal mengambil data lamaran")
	}

	assessment, errs := ValidateAssessment(currentApp, lecturerID, req)
	if len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	saved, err := s.assessRepo.Create(ctx, assessment)
	if err != nil {
		return translateError(c, err, "penilaian dosen", "gagal menyimpan penilaian")
	}

	return helper.Created(c, "penilaian berhasil disimpan", saved, "/api/v1/applications/"+strconv.Itoa(appID)+"/assessments")
}

func (s *SelectionService) ListAssessments(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	appID, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id lamaran harus berupa angka positif")
	}

	items, err := s.assessRepo.FindByApplicationID(ctx, appID)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil daftar penilaian")
	}

	return helper.Success(c, fiber.StatusOK, "daftar penilaian berhasil diambil", items)
}

func (s *SelectionService) ListNotifications(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	userID := c.QueryInt("user_id", 0)
	if uid, ok := c.Locals("user_id").(int); ok && uid > 0 {
		userID = uid
	}
	if userID < 1 {
		return helper.Fail(c, fiber.StatusBadRequest, "user_id tidak valid")
	}

	items, err := s.notifRepo.FindByUserID(ctx, userID)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil notifikasi")
	}

	return helper.Success(c, fiber.StatusOK, "daftar notifikasi berhasil diambil", items)
}

func (s *SelectionService) MarkNotificationRead(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.Fail(c, fiber.StatusBadRequest, "id notifikasi tidak valid")
	}

	if err := s.notifRepo.MarkAsRead(ctx, id); err != nil {
		return translateError(c, err, "notifikasi", "gagal memperbarui status notifikasi")
	}

	return helper.NoContent(c)
}