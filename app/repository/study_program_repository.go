package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sipasdos/app/model"
)

// StudyProgramRepository adalah kontrak akses data program studi.
type StudyProgramRepository interface {
	FindAll(ctx context.Context, q model.ListQuery) ([]model.StudyProgram, int, error)
	FindByID(ctx context.Context, id int) (model.StudyProgram, error)
	Create(ctx context.Context, sp model.StudyProgram) (model.StudyProgram, error)
	Update(ctx context.Context, sp model.StudyProgram) (model.StudyProgram, error)
	Delete(ctx context.Context, id int) error
}

type studyProgramRepository struct {
	pool *pgxpool.Pool
}

func NewStudyProgramRepository(pool *pgxpool.Pool) StudyProgramRepository {
	return &studyProgramRepository{pool: pool}
}

const studyProgramColumns = "id, name"

// Hanya nilai di peta ini yang boleh masuk ke ORDER BY.
var studyProgramSortColumns = map[string]string{
	"id":   "id",
	"name": "name",
}

func scanStudyProgram(row pgx.Row) (model.StudyProgram, error) {
	var sp model.StudyProgram
	err := row.Scan(&sp.ID, &sp.Name)
	return sp, err
}

func (r *studyProgramRepository) FindAll(
	ctx context.Context, q model.ListQuery,
) ([]model.StudyProgram, int, error) {
	where := "WHERE 1=1"
	args := []any{}

	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND name ILIKE $%d", len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM study_programs "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	column, ok := studyProgramSortColumns[q.Sort]
	if !ok {
		column = "id"
	}
	direction := "ASC"
	if q.Order == "desc" {
		direction = "DESC"
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	query := fmt.Sprintf(
		"SELECT %s FROM study_programs %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		studyProgramColumns, where, column, direction, len(args)-1, len(args),
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.StudyProgram{}
	for rows.Next() {
		sp, err := scanStudyProgram(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, sp)
	}
	return items, total, rows.Err()
}

func (r *studyProgramRepository) FindByID(ctx context.Context, id int) (model.StudyProgram, error) {
	sp, err := scanStudyProgram(r.pool.QueryRow(ctx,
		"SELECT "+studyProgramColumns+" FROM study_programs WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.StudyProgram{}, ErrNotFound
		}
		return model.StudyProgram{}, err
	}
	return sp, nil
}

func (r *studyProgramRepository) Create(
	ctx context.Context, sp model.StudyProgram,
) (model.StudyProgram, error) {
	created, err := scanStudyProgram(r.pool.QueryRow(ctx,
		"INSERT INTO study_programs (name) VALUES ($1) RETURNING "+studyProgramColumns,
		sp.Name))
	if err != nil {
		return model.StudyProgram{}, mapWriteError(err)
	}
	return created, nil
}

func (r *studyProgramRepository) Update(
	ctx context.Context, sp model.StudyProgram,
) (model.StudyProgram, error) {
	updated, err := scanStudyProgram(r.pool.QueryRow(ctx,
		"UPDATE study_programs SET name = $2 WHERE id = $1 RETURNING "+studyProgramColumns,
		sp.ID, sp.Name))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.StudyProgram{}, ErrNotFound
		}
		return model.StudyProgram{}, mapWriteError(err)
	}
	return updated, nil
}

func (r *studyProgramRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM study_programs WHERE id = $1", id)
	if err != nil {
		if pgErrorCode(err) == pgForeignKeyViolation {
			return ErrInUse // masih dipakai mahasiswa, dosen, atau mata kuliah
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
