package repository

import (
	"context"
	"errors"
	"fmt"

	"sipasdos/app/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ApplicationRepository interface {
	GetApplyContext(ctx context.Context, vacancyID, studentID int) (model.ApplyContext, error)
	FindStudentIDByUserID(ctx context.Context, userID int) (int, error)
	CreateWithDocuments(ctx context.Context, app model.Application, docs []model.ApplicationDocument) (model.Application, error)
	FindAll(ctx context.Context, q model.ListQuery, vacancyID int) ([]model.Application, int, error)
	FindByID(ctx context.Context, id int) (model.Application, error)
	UpdateStatus(ctx context.Context, id int, status string) (model.Application, error)
}

type applicationRepository struct {
	pool *pgxpool.Pool
}

func NewApplicationRepository(pool *pgxpool.Pool) ApplicationRepository {
	return &applicationRepository{pool: pool}
}

var applicationSortColumns = map[string]string{
	"id":         "id",
	"status":     "status",
	"applied_at": "applied_at",
}

func (r *applicationRepository) FindStudentIDByUserID(ctx context.Context, userID int) (int, error) {
	var studentID int
	err := r.pool.QueryRow(ctx, `SELECT id FROM students WHERE user_id = $1`, userID).Scan(&studentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	return studentID, nil
}

func (r *applicationRepository) GetApplyContext(ctx context.Context, vacancyID, studentID int) (model.ApplyContext, error) {
	var res model.ApplyContext

	err := r.pool.QueryRow(ctx, `
		SELECT rp.status, v.min_ipk
		FROM vacancies v
		JOIN recruitment_periods rp ON rp.id = v.period_id
		WHERE v.id = $1
	`, vacancyID).Scan(&res.PeriodStatus, &res.MinIPK)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ApplyContext{}, ErrNotFound
		}
		return model.ApplyContext{}, err
	}

	err = r.pool.QueryRow(ctx, `SELECT ipk FROM students WHERE id = $1`, studentID).Scan(&res.StudentIPK)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ApplyContext{}, ErrNotFound
		}
		return model.ApplyContext{}, err
	}

	err = r.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM applications WHERE vacancy_id = $1 AND student_id = $2)
	`, vacancyID, studentID).Scan(&res.AlreadyApplied)
	if err != nil {
		return model.ApplyContext{}, err
	}

	return res, nil
}

func (r *applicationRepository) CreateWithDocuments(
	ctx context.Context,
	app model.Application,
	docs []model.ApplicationDocument,
) (model.Application, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.Application{}, err
	}
	defer tx.Rollback(ctx)

	var created model.Application
	err = tx.QueryRow(ctx, `
		INSERT INTO applications (vacancy_id, student_id, motivation, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, vacancy_id, student_id, motivation, status, applied_at
	`, app.VacancyID, app.StudentID, app.Motivation, app.Status).
		Scan(&created.ID, &created.VacancyID, &created.StudentID, &created.Motivation, &created.Status, &created.AppliedAt)
	if err != nil {
		return model.Application{}, mapWriteError(err)
	}

	savedDocs := make([]model.ApplicationDocument, 0, len(docs))
	for _, d := range docs {
		var saved model.ApplicationDocument
		err = tx.QueryRow(ctx, `
			INSERT INTO application_documents (application_id, type, file_url)
			VALUES ($1, $2, $3)
			RETURNING id, application_id, type, file_url
		`, created.ID, d.Type, d.FileURL).
			Scan(&saved.ID, &saved.ApplicationID, &saved.Type, &saved.FileURL)
		if err != nil {
			return model.Application{}, err
		}
		savedDocs = append(savedDocs, saved)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Application{}, err
	}

	created.Documents = savedDocs
	return created, nil
}

func (r *applicationRepository) FindAll(
	ctx context.Context,
	q model.ListQuery,
	vacancyID int,
) ([]model.Application, int, error) {
	where := "WHERE 1=1"
	args := []any{}

	if vacancyID > 0 {
		args = append(args, vacancyID)
		where += fmt.Sprintf(" AND vacancy_id = $%d", len(args))
	}
	if q.Status != "" {
		args = append(args, q.Status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND motivation ILIKE $%d", len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM applications "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	column, ok := applicationSortColumns[q.Sort]
	if !ok {
		column = "id"
	}
	direction := "ASC"
	if q.Order == "desc" {
		direction = "DESC"
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	query := fmt.Sprintf(`
		SELECT id, vacancy_id, student_id, motivation, status, applied_at
		FROM applications
		%s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, where, column, direction, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []model.Application{}
	for rows.Next() {
		var a model.Application
		if err := rows.Scan(&a.ID, &a.VacancyID, &a.StudentID, &a.Motivation, &a.Status, &a.AppliedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, a)
	}
	return list, total, rows.Err()
}

func (r *applicationRepository) FindByID(ctx context.Context, id int) (model.Application, error) {
	var a model.Application
	err := r.pool.QueryRow(ctx, `
		SELECT id, vacancy_id, student_id, motivation, status, applied_at
		FROM applications WHERE id = $1
	`, id).Scan(&a.ID, &a.VacancyID, &a.StudentID, &a.Motivation, &a.Status, &a.AppliedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Application{}, ErrNotFound
		}
		return model.Application{}, err
	}

	docRows, err := r.pool.Query(ctx, `
		SELECT id, application_id, type, file_url
		FROM application_documents WHERE application_id = $1 ORDER BY id ASC
	`, id)
	if err != nil {
		return model.Application{}, err
	}
	defer docRows.Close()

	a.Documents = []model.ApplicationDocument{}
	for docRows.Next() {
		var d model.ApplicationDocument
		if err := docRows.Scan(&d.ID, &d.ApplicationID, &d.Type, &d.FileURL); err != nil {
			return model.Application{}, err
		}
		a.Documents = append(a.Documents, d)
	}
	return a, docRows.Err()
}

func (r *applicationRepository) UpdateStatus(ctx context.Context, id int, status string) (model.Application, error) {
	var a model.Application
	err := r.pool.QueryRow(ctx, `
		UPDATE applications
		SET status = $2
		WHERE id = $1
		RETURNING id, vacancy_id, student_id, motivation, status, applied_at
	`, id, status).Scan(&a.ID, &a.VacancyID, &a.StudentID, &a.Motivation, &a.Status, &a.AppliedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Application{}, ErrNotFound
		}
		return model.Application{}, err
	}
	return a, nil
}