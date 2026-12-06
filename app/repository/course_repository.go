package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sipasdos/app/model"
)

// CourseRepository adalah kontrak akses data mata kuliah.
type CourseRepository interface {
	FindAll(ctx context.Context, q model.ListQuery, f model.CourseFilter) ([]model.Course, int, error)
	FindByID(ctx context.Context, id int) (model.Course, error)
	Create(ctx context.Context, c model.Course) (model.Course, error)
	Update(ctx context.Context, c model.Course) (model.Course, error)
	Delete(ctx context.Context, id int) error
}

type courseRepository struct {
	pool *pgxpool.Pool
}

func NewCourseRepository(pool *pgxpool.Pool) CourseRepository {
	return &courseRepository{pool: pool}
}

const courseColumns = "id, code, name, study_program_id"

var courseSortColumns = map[string]string{
	"id":   "id",
	"code": "code",
	"name": "name",
}

func scanCourse(row pgx.Row) (model.Course, error) {
	var c model.Course
	err := row.Scan(&c.ID, &c.Code, &c.Name, &c.StudyProgramID)
	return c, err
}

func (r *courseRepository) FindAll(
	ctx context.Context, q model.ListQuery, f model.CourseFilter,
) ([]model.Course, int, error) {
	where := "WHERE 1=1"
	args := []any{}

	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND (name ILIKE $%d OR code ILIKE $%d)", len(args), len(args))
	}
	if f.StudyProgramID > 0 {
		args = append(args, f.StudyProgramID)
		where += fmt.Sprintf(" AND study_program_id = $%d", len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM courses "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	column, ok := courseSortColumns[q.Sort]
	if !ok {
		column = "id"
	}
	direction := "ASC"
	if q.Order == "desc" {
		direction = "DESC"
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	query := fmt.Sprintf(
		"SELECT %s FROM courses %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		courseColumns, where, column, direction, len(args)-1, len(args),
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Course{}
	for rows.Next() {
		c, err := scanCourse(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func (r *courseRepository) FindByID(ctx context.Context, id int) (model.Course, error) {
	c, err := scanCourse(r.pool.QueryRow(ctx,
		"SELECT "+courseColumns+" FROM courses WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Course{}, ErrNotFound
		}
		return model.Course{}, err
	}
	return c, nil
}

func (r *courseRepository) Create(ctx context.Context, c model.Course) (model.Course, error) {
	created, err := scanCourse(r.pool.QueryRow(ctx,
		`INSERT INTO courses (code, name, study_program_id)
		 VALUES ($1, $2, $3)
		 RETURNING `+courseColumns,
		c.Code, c.Name, c.StudyProgramID))
	if err != nil {
		return model.Course{}, mapWriteError(err)
	}
	return created, nil
}

func (r *courseRepository) Update(ctx context.Context, c model.Course) (model.Course, error) {
	updated, err := scanCourse(r.pool.QueryRow(ctx,
		`UPDATE courses SET code = $2, name = $3, study_program_id = $4
		 WHERE id = $1
		 RETURNING `+courseColumns,
		c.ID, c.Code, c.Name, c.StudyProgramID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Course{}, ErrNotFound
		}
		return model.Course{}, mapWriteError(err)
	}
	return updated, nil
}

func (r *courseRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM courses WHERE id = $1", id)
	if err != nil {
		if pgErrorCode(err) == pgForeignKeyViolation {
			return ErrInUse // masih dipakai lowongan
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
