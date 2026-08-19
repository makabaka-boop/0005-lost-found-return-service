package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"lostfound/internal/model"
)

// NotificationRepository 管理站内通知持久化。
type NotificationRepository struct {
	q Q
}

func NewNotificationRepository(q Q) *NotificationRepository {
	return &NotificationRepository{q: q}
}

// CreateTx 在事务内创建通知。
func (r *NotificationRepository) CreateTx(ctx context.Context, tx pgx.Tx, n *model.Notification) (*model.Notification, error) {
	out := &model.Notification{}
	err := tx.QueryRow(ctx,
		`INSERT INTO notifications (user_id, item_id, kind, message)
		 VALUES ($1,$2,$3,$4)
		 RETURNING id, user_id, item_id, kind, message, read, created_at`,
		n.UserID, n.ItemID, n.Kind, n.Message).
		Scan(&out.ID, &out.UserID, &out.ItemID, &out.Kind, &out.Message, &out.Read, &out.CreatedAt)
	return out, err
}

// ListByUser 返回指定用户的未读通知，按时间倒序。
func (r *NotificationRepository) ListByUser(ctx context.Context, userID int64, limit int) ([]model.Notification, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.q.Query(ctx,
		`SELECT id, user_id, item_id, kind, message, read, created_at
		 FROM notifications
		 WHERE user_id = $1 AND read = false
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ns := make([]model.Notification, 0)
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.ItemID, &n.Kind, &n.Message, &n.Read, &n.CreatedAt); err != nil {
			return nil, err
		}
		ns = append(ns, n)
	}
	return ns, rows.Err()
}

// CountUnread 返回指定用户未读通知数。
func (r *NotificationRepository) CountUnread(ctx context.Context, userID int64) (int64, error) {
	var n int64
	err := r.q.QueryRow(ctx,
		`SELECT count(*)
		 FROM notifications
		 WHERE user_id = $1 AND read = false`, userID).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

// MarkAllRead 将指定用户全部通知标记为已读。
func (r *NotificationRepository) MarkAllRead(ctx context.Context, userID int64) (int64, error) {
	tag, err := r.q.Exec(ctx,
		`UPDATE notifications
		 SET read = true
		 WHERE user_id = $1 AND read = false`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
