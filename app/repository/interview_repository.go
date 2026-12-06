package repository

import (
	"context"
	"errors"

	"sipasdos/app/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InterviewRepository interface {
	Upsert(ctx context.Context, iv model.Interview) (model.Interview, error)
	FindByApplicationID(ctx context.Context, applicationID int) (model.Interview, error)
}

type interviewRepository struct {
	pool *pgxpool.Pool
}

func NewInterviewRepository(pool *pgxpool.Pool) InterviewRepository {
	return &interviewRepository{pool: pool}
}

func (r *interviewRepository) Upsert(ctx context.Context, iv model.Interview) (model.Interview, error) {
	var saved model.Interview
	err := r.pool.QueryRow(ctx, `
		INSERT INTO interviews (application_id, scheduled_at, location, notes)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (application_id) DO UPDATE
		SET scheduled_at = EXCLUDED.scheduled_at,
		    location     = EXCLUDED.location,
		    notes        = EXCLUDED.notes
		RETURNING id, application_id, scheduled_at, location, notes
	`, iv.ApplicationID, iv.ScheduledAt, iv.Location, iv.Notes).
		Scan(&saved.ID, &saved.ApplicationID, &saved.ScheduledAt, &saved.Location, &saved.Notes)
	if err != nil {
		return model.Interview{}, err
	}
	return saved, nil
}

func (r *interviewRepository) FindByApplicationID(ctx context.Context, applicationID int) (model.Interview, error) {
	var iv model.Interview
	err := r.pool.QueryRow(ctx, `
		SELECT id, application_id, scheduled_at, location, notes
		FROM interviews WHERE application_id = $1
	`, applicationID).Scan(&iv.ID, &iv.ApplicationID, &iv.ScheduledAt, &iv.Location, &iv.Notes)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Interview{}, ErrNotFound
		}
		return model.Interview{}, err
	}
	return iv, nil
}