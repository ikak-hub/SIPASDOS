package repository

import (
	"context"
	"errors"

	"sipasdos/app/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AssessmentRepository interface {
	FindLecturerIDByUserID(ctx context.Context, userID int) (int, error)
	Create(ctx context.Context, a model.Assessment) (model.Assessment, error)
	FindByApplicationID(ctx context.Context, applicationID int) ([]model.Assessment, error)
}

type assessmentRepository struct {
	pool *pgxpool.Pool
}

func NewAssessmentRepository(pool *pgxpool.Pool) AssessmentRepository {
	return &assessmentRepository{pool: pool}
}

func (r *assessmentRepository) FindLecturerIDByUserID(ctx context.Context, userID int) (int, error) {
	var lecturerID int
	err := r.pool.QueryRow(ctx, `SELECT id FROM lecturers WHERE user_id = $1`, userID).Scan(&lecturerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	return lecturerID, nil
}

func (r *assessmentRepository) Create(ctx context.Context, a model.Assessment) (model.Assessment, error) {
	var saved model.Assessment
	err := r.pool.QueryRow(ctx, `
		INSERT INTO assessments (application_id, lecturer_id, score, comment)
		VALUES ($1, $2, $3, $4)
		RETURNING id, application_id, lecturer_id, score, comment
	`, a.ApplicationID, a.LecturerID, a.Score, a.Comment).
		Scan(&saved.ID, &saved.ApplicationID, &saved.LecturerID, &saved.Score, &saved.Comment)
	if err != nil {
		return model.Assessment{}, mapWriteError(err)
	}
	return saved, nil
}

func (r *assessmentRepository) FindByApplicationID(ctx context.Context, applicationID int) ([]model.Assessment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, application_id, lecturer_id, score, comment
		FROM assessments WHERE application_id = $1 ORDER BY id ASC
	`, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.Assessment{}
	for rows.Next() {
		var a model.Assessment
		if err := rows.Scan(&a.ID, &a.ApplicationID, &a.LecturerID, &a.Score, &a.Comment); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}