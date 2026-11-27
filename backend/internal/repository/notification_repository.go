package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type notificationRepository struct {
	db *gorm.DB
}

func newNotificationRepository(db *gorm.DB) *notificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(ctx context.Context, notification *domain.Notification) error {
	return wrapError("create notification", r.db.WithContext(ctx).Create(notification).Error)
}

func (r *notificationRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	var notification domain.Notification
	err := r.db.WithContext(ctx).First(&notification, "id = ?", id).Error
	if err != nil {
		return nil, wrapError("find notification by id", err)
	}
	return &notification, nil
}

func (r *notificationRepository) ListByUser(
	ctx context.Context,
	userID uuid.UUID,
	filter NotificationFilter,
) ([]domain.Notification, int64, error) {
	base := func() *gorm.DB {
		query := r.db.WithContext(ctx).
			Model(&domain.Notification{}).
			Where("user_id = ?", userID)

		if filter.UnreadOnly {
			query = query.Where("read_at IS NULL")
		}
		if filter.OrderID != nil {
			query = query.Where("order_id = ?", *filter.OrderID)
		}
		return query
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, wrapError("count notifications", err)
	}

	limit, offset := filter.Page.normalize()
	var notifications []domain.Notification
	err := base().
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).
		Error
	if err != nil {
		return nil, 0, wrapError("list notifications", err)
	}
	return notifications, total, nil
}

func (r *notificationRepository) CountUnread(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&domain.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Count(&count).
		Error
	if err != nil {
		return 0, wrapError("count unread notifications", err)
	}
	return count, nil
}

func (r *notificationRepository) MarkRead(ctx context.Context, userID, notificationID uuid.UUID) (*domain.Notification, error) {
	var notification domain.Notification
	err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", notificationID, userID).
		First(&notification).
		Error
	if err != nil {
		return nil, wrapError("find notification for read", err)
	}

	if notification.ReadAt == nil {
		now := time.Now().UTC()
		if err := r.db.WithContext(ctx).
			Model(&notification).
			Update("read_at", now).
			Error; err != nil {
			return nil, wrapError("mark notification read", err)
		}
		notification.ReadAt = &now
	}

	return &notification, nil
}

func (r *notificationRepository) MarkAllRead(ctx context.Context, userID uuid.UUID) (int64, error) {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&domain.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", now)
	if result.Error != nil {
		return 0, wrapError("mark all notifications read", result.Error)
	}
	return result.RowsAffected, nil
}
