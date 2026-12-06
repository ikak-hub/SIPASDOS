package repository

import (
	"context"

	"sipasdos/app/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepository interface {
	CreateForApplication(ctx context.Context, applicationID int, message string) error
	FindByUserID(ctx context.Context, userID int) ([]model.Notification, error)
	MarkAsRead(ctx context.Context, id int) error
}

type notificationRepository struct {
	pool *pgxpool.Pool
}

func NewNotificationRepository(pool *pgxpool.Pool) NotificationRepository {
	return &notificationRepository{pool: pool}
}

func (r *notificationRepository) CreateForApplication(ctx context.Context, applicationID int, message string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO notifications (user_id, message)
		SELECT s.user_id, $2
		FROM applications a
		JOIN students s ON s.id = a.student_id
		WHERE a.id = $1
	`, applicationID, message)
	return err
}

func (r *notificationRepository) FindByUserID(ctx context.Context, userID int) ([]model.Notification, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, message, is_read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Message, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *notificationRepository) MarkAsRead(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `UPDATE notifications SET is_read = TRUE WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}