package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

type attachmentRepository struct {
	db *gorm.DB
}

func newAttachmentRepository(db *gorm.DB) *attachmentRepository {
	return &attachmentRepository{db: db}
}

func (r *attachmentRepository) Create(
	ctx context.Context,
	attachment *domain.Attachment,
) error {
	return wrapError("create attachment", r.db.WithContext(ctx).Create(attachment).Error)
}

func (r *attachmentRepository) ListByOwner(
	ctx context.Context,
	ownerType domain.AttachmentOwnerType,
	ownerID uuid.UUID,
) ([]domain.Attachment, error) {
	query := r.db.WithContext(ctx).
		Model(&domain.Attachment{}).
		Select(
			"id, order_id, task_id, file_name, content_type, size, storage_path, " +
				"uploaded_by_id, uploaded_by_name, created_at",
		)
	switch ownerType {
	case domain.AttachmentOwnerOrder:
		query = query.Where("order_id = ?", ownerID)
	case domain.AttachmentOwnerTask:
		query = query.Where("task_id = ?", ownerID)
	default:
		return nil, ErrInvalidReference
	}
	var items []domain.Attachment
	if err := query.Order("created_at ASC").Find(&items).Error; err != nil {
		return nil, wrapError("list attachments", err)
	}
	return items, nil
}

func (r *attachmentRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*domain.Attachment, error) {
	var attachment domain.Attachment
	if err := r.db.WithContext(ctx).First(&attachment, "id = ?", id).Error; err != nil {
		return nil, wrapError("find attachment", err)
	}
	return &attachment, nil
}

func (r *attachmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&domain.Attachment{}, "id = ?", id)
	if result.Error != nil {
		return wrapError("delete attachment", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
