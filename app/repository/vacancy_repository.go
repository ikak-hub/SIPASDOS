package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sipasdos/app/model"
)

// VacancyRepository adalah kontrak akses data lowongan asdos.
type VacancyRepository interface {
	FindAll(ctx context.Context, q model.ListQuery, f model.VacancyFilter) ([]model.Vacancy, int, error)
	FindByID(ctx context.Context, id int) (model.Vacancy, error)
	Create(ctx context.Context, v model.Vacancy) (model.Vacancy, error)
	Update(ctx context.Context, v model.Vacancy) (model.Vacancy, error)
	Delete(ctx context.Context, id int) error
}

type vacancyRepository struct {
	pool *pgxpool.Pool
}

func NewVacancyRepository(pool *pgxpool.Pool) VacancyRepository {
	return &vacancyRepository{pool: pool}
}

const vacancyColumns = "id, period_id, course_id, lecturer_id, quota, min_ipk, description"

// Nama kolom tidak boleh disambung dari input pengguna, jadi hanya nilai
// di peta ini yang dipakai pada ORDER BY.
var vacancySortColumns = map[string]string{
	"id":        "id",
	"period_id": "period_id",
	"course_id": "course_id",
	"quota":     "quota",
	"min_ipk":   "min_ipk",
}

func scanVacancy(row pgx.Row) (model.Vacancy, error) {
	var v model.Vacancy
	err := row.Scan(&v.ID, &v.PeriodID, &v.CourseID, &v.LecturerID,
		&v.Quota, &v.MinIPK, &v.Description)
	return v, err
}

func (r *vacancyRepository) FindAll(
	ctx context.Context, q model.ListQuery, f model.VacancyFilter,
) ([]model.Vacancy, int, error) {
	where := "WHERE 1=1"
	args := []any{}

	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND description ILIKE $%d", len(args))
	}
	if f.PeriodID > 0 {
		args = append(args, f.PeriodID)
		where += fmt.Sprintf(" AND period_id = $%d", len(args))
	}
	if f.CourseID > 0 {
		args = append(args, f.CourseID)
		where += fmt.Sprintf(" AND course_id = $%d", len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM vacancies "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	column, ok := vacancySortColumns[q.Sort]
	if !ok {
		column = "id"
	}
	direction := "ASC"
	if q.Order == "desc" {
		direction = "DESC"
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	query := fmt.Sprintf(
		"SELECT %s FROM vacancies %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		vacancyColumns, where, column, direction, len(args)-1, len(args),
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Vacancy{}
	for rows.Next() {
		v, err := scanVacancy(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, v)
	}
	return items, total, rows.Err()
}

func (r *vacancyRepository) FindByID(ctx context.Context, id int) (model.Vacancy, error) {
	v, err := scanVacancy(r.pool.QueryRow(ctx,
		"SELECT "+vacancyColumns+" FROM vacancies WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Vacancy{}, ErrNotFound
		}
		return model.Vacancy{}, err
	}
	return v, nil
}

func (r *vacancyRepository) Create(ctx context.Context, v model.Vacancy) (model.Vacancy, error) {
	created, err := scanVacancy(r.pool.QueryRow(ctx,
		`INSERT INTO vacancies (period_id, course_id, lecturer_id, quota, min_ipk, description)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING `+vacancyColumns,
		v.PeriodID, v.CourseID, v.LecturerID, v.Quota, v.MinIPK, v.Description))
	if err != nil {
		return model.Vacancy{}, mapWriteError(err) // FK salah -> ErrBadReference
	}
	return created, nil
}

func (r *vacancyRepository) Update(ctx context.Context, v model.Vacancy) (model.Vacancy, error) {
	updated, err := scanVacancy(r.pool.QueryRow(ctx,
		`UPDATE vacancies
		 SET period_id = $2, course_id = $3, lecturer_id = $4,
		     quota = $5, min_ipk = $6, description = $7
		 WHERE id = $1
		 RETURNING `+vacancyColumns,
		v.ID, v.PeriodID, v.CourseID, v.LecturerID, v.Quota, v.MinIPK, v.Description))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Vacancy{}, ErrNotFound
		}
		return model.Vacancy{}, mapWriteError(err)
	}
	return updated, nil
}

func (r *vacancyRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM vacancies WHERE id = $1", id)
	if err != nil {
		if pgErrorCode(err) == pgForeignKeyViolation {
			return ErrInUse // sudah ada yang melamar
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
