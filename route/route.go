package route

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"sipasdos/app/service"
	"sipasdos/helper"
	"sipasdos/middleware"
)

type Services struct {
	Auth   *service.AuthService
	Period *service.PeriodService

	// Akademik
	StudyProgram *service.StudyProgramService
	Student      *service.StudentService
	Lecturer     *service.LecturerService
	Course       *service.CourseService

	// Lowongan
	Vacancy *service.VacancyService

	// Application *service.ApplicationService
}

func Register(app *fiber.App, pool *pgxpool.Pool, s Services, authRequired fiber.Handler) {
	api := app.Group("/api/v1")
	adminOnly := middleware.RequireRole(helper.RoleAdmin)
	adminOrLecturer := middleware.RequireRole(helper.RoleAdmin, helper.RoleLecturer)
	adminOrStudent := middleware.RequireRole(helper.RoleAdmin, helper.RoleStudent)

	api.Get("/health", healthCheck(pool))

	auth := api.Group("/auth", middleware.RequireJSON)
	auth.Post("/register", s.Auth.Register)
	auth.Post("/login", s.Auth.Login)

	api.Get("/auth/me", authRequired, s.Auth.Me)

	periods := api.Group("/periods", authRequired, middleware.RequireJSON)
	periods.Get("/", s.Period.List)
	periods.Get("/:id", s.Period.Get)
	periods.Post("/", adminOnly, s.Period.Create)
	periods.Put("/:id", adminOnly, s.Period.Replace)
	periods.Patch("/:id", adminOnly, s.Period.Patch)
	periods.Delete("/:id", adminOnly, s.Period.Delete)

	// Akademik: semua role boleh membaca, hanya admin yang menulis
	programs := api.Group("/study-programs", authRequired, middleware.RequireJSON)
	programs.Get("/", s.StudyProgram.List)
	programs.Get("/:id", s.StudyProgram.Get)
	programs.Post("/", adminOnly, s.StudyProgram.Create)
	programs.Put("/:id", adminOnly, s.StudyProgram.Replace)
	programs.Patch("/:id", adminOnly, s.StudyProgram.Patch)
	programs.Delete("/:id", adminOnly, s.StudyProgram.Delete)

	courses := api.Group("/courses", authRequired, middleware.RequireJSON)
	courses.Get("/", s.Course.List)
	courses.Get("/:id", s.Course.Get)
	courses.Post("/", adminOnly, s.Course.Create)
	courses.Put("/:id", adminOnly, s.Course.Replace)
	courses.Patch("/:id", adminOnly, s.Course.Patch)
	courses.Delete("/:id", adminOnly, s.Course.Delete)

	lecturers := api.Group("/lecturers", authRequired, middleware.RequireJSON)
	lecturers.Get("/", s.Lecturer.List)
	lecturers.Get("/:id", s.Lecturer.Get)
	lecturers.Post("/", adminOnly, s.Lecturer.Create)
	lecturers.Put("/:id", adminOnly, s.Lecturer.Replace)
	lecturers.Patch("/:id", adminOnly, s.Lecturer.Patch)
	lecturers.Delete("/:id", adminOnly, s.Lecturer.Delete)

	// Profil mahasiswa: daftar hanya admin/dosen; mahasiswa mengelola profilnya
	// sendiri (kepemilikan diperiksa di StudentService lewat rules)
	students := api.Group("/students", authRequired, middleware.RequireJSON)
	students.Get("/", adminOrLecturer, s.Student.List)
	students.Get("/:id", s.Student.Get)
	students.Post("/", adminOrStudent, s.Student.Create)
	students.Put("/:id", adminOrStudent, s.Student.Replace)
	students.Patch("/:id", adminOrStudent, s.Student.Patch)
	students.Delete("/:id", adminOrStudent, s.Student.Delete)

	// Lowongan: semua role boleh membaca, dosen dan admin yang mengelola
	vacancies := api.Group("/vacancies", authRequired, middleware.RequireJSON)
	vacancies.Get("/", s.Vacancy.List)
	vacancies.Get("/:id", s.Vacancy.Get)
	vacancies.Post("/", adminOrLecturer, s.Vacancy.Create)
	vacancies.Put("/:id", adminOrLecturer, s.Vacancy.Replace)
	vacancies.Patch("/:id", adminOrLecturer, s.Vacancy.Patch)
	vacancies.Delete("/:id", adminOrLecturer, s.Vacancy.Delete)
}

func healthCheck(pool *pgxpool.Pool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			return helper.Fail(c, fiber.StatusServiceUnavailable,
				"database tidak dapat dihubungi")
		}
		return helper.Success(c, fiber.StatusOK, "server dan database berjalan", nil)
	}
}
