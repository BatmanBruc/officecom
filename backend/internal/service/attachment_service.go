package service

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

const MaxAttachmentSize = 8 * 1024 * 1024

type attachmentOrderAccess interface {
	Get(ctx context.Context, actorID uuid.UUID, role domain.Role, orderID uuid.UUID) (*domain.Order, error)
}

type attachmentTaskAccess interface {
	Get(ctx context.Context, actorID uuid.UUID, role domain.Role, taskID uuid.UUID) (*domain.Task, error)
}

type attachmentStorageCleanup interface {
	StoragePathsForOwner(
		ctx context.Context,
		ownerType domain.AttachmentOwnerType,
		ownerID uuid.UUID,
	) ([]string, error)
	RemoveStorageFiles(paths []string)
}

// AttachmentService — вложения заказов и задач.
type AttachmentService struct {
	attachments repository.AttachmentRepository
	orders      attachmentOrderAccess
	tasks       attachmentTaskAccess
	users       repository.UserRepository
	dir         string
}

func NewAttachmentService(
	attachments repository.AttachmentRepository,
	orders attachmentOrderAccess,
	tasks attachmentTaskAccess,
	users repository.UserRepository,
	dir string,
) *AttachmentService {
	if strings.TrimSpace(dir) == "" {
		dir = "./data/attachments"
	}
	return &AttachmentService{
		attachments: attachments,
		orders:      orders,
		tasks:       tasks,
		users:       users,
		dir:         dir,
	}
}

type UploadAttachmentInput struct {
	ActorID     uuid.UUID
	ActorRole   domain.Role
	OwnerType   domain.AttachmentOwnerType
	OwnerID     uuid.UUID
	FileName    string
	ContentType string
	Data        []byte
}

func (s *AttachmentService) List(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	ownerType domain.AttachmentOwnerType,
	ownerID uuid.UUID,
) ([]domain.Attachment, error) {
	if err := s.ensureOwnerAccess(ctx, actorID, role, ownerType, ownerID); err != nil {
		return nil, err
	}
	items, err := s.attachments.ListByOwner(ctx, ownerType, ownerID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	for index := range items {
		items[index].URL = attachmentURL(items[index].ID)
	}
	return items, nil
}

func (s *AttachmentService) Upload(
	ctx context.Context,
	input UploadAttachmentInput,
) (*domain.Attachment, error) {
	if err := s.ensureOwnerAccess(
		ctx,
		input.ActorID,
		input.ActorRole,
		input.OwnerType,
		input.OwnerID,
	); err != nil {
		return nil, err
	}
	fileName := cleanAttachmentFileName(input.FileName)
	if fileName == "" {
		return nil, invalid("не указано имя файла")
	}
	if len(input.Data) == 0 {
		return nil, invalid("файл пустой")
	}
	if int64(len(input.Data)) > MaxAttachmentSize {
		return nil, invalid("файл слишком большой (максимум 8 МБ)")
	}
	contentType := strings.TrimSpace(input.ContentType)
	if contentType == "" {
		contentType = http.DetectContentType(input.Data)
	}
	uploadedByName := ""
	if s.users != nil {
		if user, err := s.users.FindByID(ctx, input.ActorID); err == nil && user != nil {
			uploadedByName = user.DisplayName()
		}
	}
	attachmentID := uuid.New()
	storagePath := path.Join(time.Now().UTC().Format("2006/01"), attachmentID.String())
	fullPath, err := s.resolveStoragePath(storagePath)
	if err != nil {
		return nil, err
	}
	attachment := &domain.Attachment{
		ID:             attachmentID,
		FileName:       fileName,
		ContentType:    contentType,
		Size:           int64(len(input.Data)),
		StoragePath:    storagePath,
		UploadedByID:   &input.ActorID,
		UploadedByName: uploadedByName,
	}
	switch input.OwnerType {
	case domain.AttachmentOwnerOrder:
		ownerID := input.OwnerID
		attachment.OrderID = &ownerID
	case domain.AttachmentOwnerTask:
		ownerID := input.OwnerID
		attachment.TaskID = &ownerID
	default:
		return nil, invalid("неизвестный тип владельца вложения")
	}
	if err := writeStoredFile(fullPath, input.Data); err != nil {
		return nil, fmt.Errorf("сохранить файл вложения: %w", err)
	}
	if err := s.attachments.Create(ctx, attachment); err != nil {
		_ = os.Remove(fullPath)
		return nil, mapRepositoryError(err)
	}
	attachment.URL = attachmentURL(attachment.ID)
	return attachment, nil
}

func (s *AttachmentService) Download(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	attachmentID uuid.UUID,
) (*domain.Attachment, error) {
	attachment, err := s.attachments.FindByID(ctx, attachmentID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	ownerType, ownerID := attachmentOwner(attachment)
	if ownerType == "" {
		return nil, ErrNotFound
	}
	if err := s.ensureOwnerAccess(ctx, actorID, role, ownerType, ownerID); err != nil {
		return nil, err
	}
	if attachment.StoragePath != "" {
		fullPath, err := s.resolveStoragePath(attachment.StoragePath)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(fullPath)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, ErrNotFound
			}
			return nil, fmt.Errorf("прочитать файл вложения: %w", err)
		}
		attachment.Data = data
	} else if len(attachment.Data) == 0 {
		return nil, ErrNotFound
	}
	attachment.URL = attachmentURL(attachment.ID)
	return attachment, nil
}

func (s *AttachmentService) Delete(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	attachmentID uuid.UUID,
) error {
	attachment, err := s.attachments.FindByID(ctx, attachmentID)
	if err != nil {
		return mapRepositoryError(err)
	}
	ownerType, ownerID := attachmentOwner(attachment)
	if ownerType == "" {
		return ErrNotFound
	}
	if err := s.ensureOwnerAccess(ctx, actorID, role, ownerType, ownerID); err != nil {
		return err
	}
	isManager := role == domain.RoleManager || role == domain.RoleAdmin
	isUploader := attachment.UploadedByID != nil && *attachment.UploadedByID == actorID
	if !isManager && !isUploader {
		return fmt.Errorf("%w: удалить файл может только автор или руководитель", ErrForbidden)
	}
	storagePath := attachment.StoragePath
	if err := s.attachments.Delete(ctx, attachmentID); err != nil {
		return mapRepositoryError(err)
	}
	if storagePath != "" {
		if fullPath, err := s.resolveStoragePath(storagePath); err == nil {
			_ = os.Remove(fullPath)
		}
	}
	return nil
}

func (s *AttachmentService) StoragePathsForOwner(
	ctx context.Context,
	ownerType domain.AttachmentOwnerType,
	ownerID uuid.UUID,
) ([]string, error) {
	items, err := s.attachments.ListByOwner(ctx, ownerType, ownerID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	paths := make([]string, 0, len(items))
	for _, item := range items {
		if item.StoragePath != "" {
			paths = append(paths, item.StoragePath)
		}
	}
	return paths, nil
}

func (s *AttachmentService) RemoveStorageFiles(paths []string) {
	for _, storagePath := range paths {
		fullPath, err := s.resolveStoragePath(storagePath)
		if err != nil {
			continue
		}
		_ = os.Remove(fullPath)
	}
}

func (s *AttachmentService) ensureOwnerAccess(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	ownerType domain.AttachmentOwnerType,
	ownerID uuid.UUID,
) error {
	if ownerID == uuid.Nil {
		return invalid("владелец вложения не указан")
	}
	switch ownerType {
	case domain.AttachmentOwnerOrder:
		if s.orders == nil {
			return fmt.Errorf("%w: доступ к заказу недоступен", ErrForbidden)
		}
		_, err := s.orders.Get(ctx, actorID, role, ownerID)
		return err
	case domain.AttachmentOwnerTask:
		if s.tasks == nil {
			return fmt.Errorf("%w: доступ к задаче недоступен", ErrForbidden)
		}
		_, err := s.tasks.Get(ctx, actorID, role, ownerID)
		return err
	default:
		return invalid("неизвестный тип владельца вложения")
	}
}

func attachmentOwner(
	attachment *domain.Attachment,
) (domain.AttachmentOwnerType, uuid.UUID) {
	if attachment == nil {
		return "", uuid.Nil
	}
	if attachment.OrderID != nil {
		return domain.AttachmentOwnerOrder, *attachment.OrderID
	}
	if attachment.TaskID != nil {
		return domain.AttachmentOwnerTask, *attachment.TaskID
	}
	return "", uuid.Nil
}

func attachmentURL(id uuid.UUID) string {
	return "/api/v1/attachments/" + id.String()
}

func (s *AttachmentService) resolveStoragePath(storagePath string) (string, error) {
	root, err := filepath.Abs(s.dir)
	if err != nil {
		return "", fmt.Errorf("определить каталог вложений: %w", err)
	}
	clean := filepath.Clean(filepath.FromSlash(storagePath))
	if clean == "." || clean == ".." || filepath.IsAbs(clean) ||
		strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("некорректный путь вложения")
	}
	fullPath := filepath.Join(root, clean)
	relative, err := filepath.Rel(root, fullPath)
	if err != nil || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("некорректный путь вложения")
	}
	return fullPath, nil
}

func writeStoredFile(fullPath string, data []byte) error {
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(tempName)
		}
	}()
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tempName, 0o640); err != nil {
		return err
	}
	if err := os.Rename(tempName, fullPath); err != nil {
		return err
	}
	removeTemp = false
	return nil
}

func cleanAttachmentFileName(raw string) string {
	name := strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
	name = filepath.Base(name)
	name = strings.Map(func(char rune) rune {
		if char < 32 || char == 127 {
			return -1
		}
		return char
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return ""
	}
	runes := []rune(name)
	if len(runes) > 200 {
		name = string(runes[:200])
	}
	return name
}
