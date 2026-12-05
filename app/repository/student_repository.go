package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sipasdos/app/model"
)

// StudentRepository adalah kontrak akses data profil mahasiswa.
type StudentRepository interface {
	FindAll(ctx context.Context, q model.ListQuery) ([]model.Student, int, error)
	FindByID(ctx context.Context, id int) (model.Student, error)
	Create(ctx context.Context, s model.Student) (model.Student, error)
	Update(ctx context.Context, s model.Student) (model.Student, error)
	Delete(ctx context.Context, id int) error
}

type studentRepository struct {
	pool *pgxpool.Pool
}

func NewStudentRepository(pool *pgxpool.Pool) StudentRepository {
	return &studentRepository{pool: pool}
}

const studentColumns = "id, user_id, nim, study_program_id, semester, ipk"

var studentSortColumns = map[string]string{
	"id":       "id",
	"nim":      "nim",
	"semester": "semester",
	"ipk":      "ipk",
}

func scanStudent(row pgx.Row) (model.Student, error) {
	var s model.Student
	err := row.Scan(&s.ID, &s.UserID, &s.NIM, &s.StudyProgramID, &s.Semester, &s.IPK)
	return s, err
}

func (r *studentRepository) FindAll(
	ctx context.Context, q model.ListQuery,
) ([]model.Student, int, error) {
	where := "WHERE 1=1"
	args := []any{}

	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND nim ILIKE $%d", len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM students "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	column, ok := studentSortColumns[q.Sort]
	if !ok {
		column = "id"
	}
	direction := "ASC"
	if q.Order == "desc" {
		direction = "DESC"
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	query := fmt.Sprintf(
		"SELECT %s FROM students %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		studentColumns, where, column, direction, len(args)-1, len(args),
	)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Student{}
	for rows.Next() {
		s, err := scanStudent(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, s)
	}
	return items, total, rows.Err()
}

func (r *studentRepository) FindByID(ctx context.Context, id int) (model.Student, error) {
	s, err := scanStudent(r.pool.QueryRow(ctx,
		"SELECT "+studentColumns+" FROM students WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Student{}, ErrNotFound
		}
		return model.Student{}, err
	}
	return s, nil
}

func (r *studentRepository) Create(ctx context.Context, s model.Student) (model.Student, error) {
	created, err := scanStudent(r.pool.QueryRow(ctx,
		`INSERT INTO students (user_id, nim, study_program_id, semester, ipk)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+studentColumns,
		s.UserID, s.NIM, s.StudyProgramID, s.Semester, s.IPK))
	if err != nil {
		return model.Student{}, mapWriteError(err)
	}
	return created, nil
}

// Update tidak mengubah user_id: pemilik profil tetap sama.
func (r *studentRepository) Update(ctx context.Context, s model.Student) (model.Student, error) {
	updated, err := scanStudent(r.pool.QueryRow(ctx,
		`UPDATE students
		 SET nim = $2, study_program_id = $3, semester = $4, ipk = $5
		 WHERE id = $1
		 RETURNING `+studentColumns,
		s.ID, s.NIM, s.StudyProgramID, s.Semester, s.IPK))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Student{}, ErrNotFound
		}
		return model.Student{}, mapWriteError(err)
	}
	return updated, nil
}

func (r *studentRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM students WHERE id = $1", id)
	if err != nil {
		if pgErrorCode(err) == pgForeignKeyViolation {
			return ErrInUse // masih punya lamaran
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
