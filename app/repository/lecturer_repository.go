package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sipasdos/app/model"
)

// LecturerRepository adalah kontrak akses data dosen.
type LecturerRepository interface {
	FindAll(ctx context.Context, q model.ListQuery) ([]model.Lecturer, int, error)
	FindByID(ctx context.Context, id int) (model.Lecturer, error)
	Create(ctx context.Context, l model.Lecturer) (model.Lecturer, error)
	Update(ctx context.Context, l model.Lecturer) (model.Lecturer, error)
	Delete(ctx context.Context, id int) error
}

type lecturerRepository struct {
	pool *pgxpool.Pool
}

func NewLecturerRepository(pool *pgxpool.Pool) LecturerRepository {
	return &lecturerRepository{pool: pool}
}

const lecturerColumns = "id, user_id, nidn, study_program_id"

var lecturerSortColumns = map[string]string{
	"id":   "id",
	"nidn": "nidn",
}

func scanLecturer(row pgx.Row) (model.Lecturer, error) {
	var l model.Lecturer
	err := row.Scan(&l.ID, &l.UserID, &l.NIDN, &l.StudyProgramID)
	return l, err
}

func (r *lecturerRepository) FindAll(
	ctx context.Context, q model.ListQuery,
) ([]model.Lecturer, int, error) {
	where := "WHERE 1=1"
	args := []any{}

	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND nidn ILIKE $%d", len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM lecturers "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	column, ok := lecturerSortColumns[q.Sort]
	if !ok {
		column = "id"
	}
	direction := "ASC"
	if q.Order == "desc" {
		direction = "DESC"
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	query := fmt.Sprintf(
		"SELECT %s FROM lecturers %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		lecturerColumns, where, column, direction, len(args)-1, len(args),
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Lecturer{}
	for rows.Next() {
		l, err := scanLecturer(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, l)
	}
	return items, total, rows.Err()
}

func (r *lecturerRepository) FindByID(ctx context.Context, id int) (model.Lecturer, error) {
	l, err := scanLecturer(r.pool.QueryRow(ctx,
		"SELECT "+lecturerColumns+" FROM lecturers WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Lecturer{}, ErrNotFound
		}
		return model.Lecturer{}, err
	}
	return l, nil
}

func (r *lecturerRepository) Create(ctx context.Context, l model.Lecturer) (model.Lecturer, error) {
	created, err := scanLecturer(r.pool.QueryRow(ctx,
		`INSERT INTO lecturers (user_id, nidn, study_program_id)
		 VALUES ($1, $2, $3)
		 RETURNING `+lecturerColumns,
		l.UserID, l.NIDN, l.StudyProgramID))
	if err != nil {
		return model.Lecturer{}, mapWriteError(err)
	}
	return created, nil
}

// Update tidak mengubah user_id: pemilik profil tetap sama.
func (r *lecturerRepository) Update(ctx context.Context, l model.Lecturer) (model.Lecturer, error) {
	updated, err := scanLecturer(r.pool.QueryRow(ctx,
		`UPDATE lecturers SET nidn = $2, study_program_id = $3
		 WHERE id = $1
		 RETURNING `+lecturerColumns,
		l.ID, l.NIDN, l.StudyProgramID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Lecturer{}, ErrNotFound
		}
		return model.Lecturer{}, mapWriteError(err)
	}
	return updated, nil
}

func (r *lecturerRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM lecturers WHERE id = $1", id)
	if err != nil {
		if pgErrorCode(err) == pgForeignKeyViolation {
			return ErrInUse // masih punya lowongan atau penilaian
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
