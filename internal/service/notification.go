package service

import (
	"context"

	"lostfound/internal/model"
	"lostfound/internal/repository"
)

// NotificationService 负责状态变更站内通知的生成与拉取。
type NotificationService struct {
	notifications *repository.NotificationRepository
}

func NewNotificationService(notifications *repository.NotificationRepository) *NotificationService {
	return &NotificationService{notifications: notifications}
}

// List 返回当前用户的未读通知列表及未读数。
func (s *NotificationService) List(ctx context.Context, userID int64, limit int) ([]model.Notification, int64, error) {
	ns, err := s.notifications.ListByUser(ctx, userID, limit)
	if err != nil {
		return nil, 0, model.Internal()
	}
	unread, err := s.notifications.CountUnread(ctx, userID)
	if err != nil {
		return nil, 0, model.Internal()
	}
	return ns, unread, nil
}

// MarkAllRead 将当前用户通知全部标记为已读。
func (s *NotificationService) MarkAllRead(ctx context.Context, userID int64) (int64, error) {
	n, err := s.notifications.MarkAllRead(ctx, userID)
	if err != nil {
		return 0, model.Internal()
	}
	return n, nil
}
