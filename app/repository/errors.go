package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound  = errors.New("data tidak ditemukan")
	ErrDuplicate = errors.New("data sudah ada")
	ErrInUse     = errors.New("data masih dipakai data lain")
	// ErrBadReference: INSERT/UPDATE menunjuk data induk yang tidak ada
	// (pelanggaran FOREIGN KEY), misalnya course_id yang tidak ditemukan.
	ErrBadReference = errors.New("data rujukan tidak ditemukan")
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

func pgErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func mapWriteError(err error) error {
	if pgErrorCode(err) == pgUniqueViolation {
		return ErrDuplicate
	}
	// Pelanggaran FOREIGN KEY pada INSERT/UPDATE berarti data rujukan tidak ada.
	// (Untuk DELETE, ini berarti ErrInUse dan ditangani di method Delete.)
	if pgErrorCode(err) == pgForeignKeyViolation {
		return ErrBadReference
	}
	return err
}
