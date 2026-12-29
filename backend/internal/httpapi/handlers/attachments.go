package handlers

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
	"officecom/backend/internal/service"
)

type AttachmentManagementService interface {
	List(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		ownerType domain.AttachmentOwnerType,
		ownerID uuid.UUID,
	) ([]domain.Attachment, error)
	Upload(ctx context.Context, input service.UploadAttachmentInput) (*domain.Attachment, error)
	Download(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		attachmentID uuid.UUID,
	) (*domain.Attachment, error)
	Delete(
		ctx context.Context,
		actorID uuid.UUID,
		role domain.Role,
		attachmentID uuid.UUID,
	) error
}

type AttachmentHandler struct {
	attachments AttachmentManagementService
}

func NewAttachmentHandler(attachments AttachmentManagementService) *AttachmentHandler {
	return &AttachmentHandler{attachments: attachments}
}

func (h *AttachmentHandler) ListOrder(c *gin.Context) {
	h.list(c, domain.AttachmentOwnerOrder, "orderID")
}

func (h *AttachmentHandler) UploadOrder(c *gin.Context) {
	h.upload(c, domain.AttachmentOwnerOrder, "orderID")
}

func (h *AttachmentHandler) ListTask(c *gin.Context) {
	h.list(c, domain.AttachmentOwnerTask, "taskID")
}

func (h *AttachmentHandler) UploadTask(c *gin.Context) {
	h.upload(c, domain.AttachmentOwnerTask, "taskID")
}

func (h *AttachmentHandler) list(
	c *gin.Context,
	ownerType domain.AttachmentOwnerType,
	param string,
) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	ownerID, err := uuid.Parse(c.Param(param))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "владелец должен быть UUID")
		return
	}
	items, err := h.attachments.List(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		ownerType,
		ownerID,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"items": items})
}

func (h *AttachmentHandler) upload(
	c *gin.Context,
	ownerType domain.AttachmentOwnerType,
	param string,
) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	ownerID, err := uuid.Parse(c.Param(param))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "владелец должен быть UUID")
		return
	}
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		service.MaxAttachmentSize+1024*1024,
	)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(
				c,
				http.StatusRequestEntityTooLarge,
				"file_too_large",
				"Файл слишком большой (максимум 8 МБ)",
			)
			return
		}
		response.Error(c, http.StatusBadRequest, "invalid_request", "Файл не передан")
		return
	}
	if fileHeader.Size > service.MaxAttachmentSize {
		response.Error(
			c,
			http.StatusRequestEntityTooLarge,
			"file_too_large",
			"Файл слишком большой (максимум 8 МБ)",
		)
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Не удалось открыть файл")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, service.MaxAttachmentSize+1))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "Не удалось прочитать файл")
		return
	}
	if len(data) > service.MaxAttachmentSize {
		response.Error(
			c,
			http.StatusRequestEntityTooLarge,
			"file_too_large",
			"Файл слишком большой (максимум 8 МБ)",
		)
		return
	}
	attachment, err := h.attachments.Upload(c.Request.Context(), service.UploadAttachmentInput{
		ActorID:     claims.UserID,
		ActorRole:   claims.Role,
		OwnerType:   ownerType,
		OwnerID:     ownerID,
		FileName:    fileHeader.Filename,
		ContentType: fileHeader.Header.Get("Content-Type"),
		Data:        data,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	response.JSON(c, http.StatusCreated, attachment)
}

func (h *AttachmentHandler) Download(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	id, err := uuid.Parse(c.Param("attachmentID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "attachmentID должен быть UUID")
		return
	}
	attachment, err := h.attachments.Download(
		c.Request.Context(),
		claims.UserID,
		claims.Role,
		id,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{
		"filename": attachment.FileName,
	})
	if disposition == "" {
		disposition = "attachment"
	}
	c.Header("Content-Disposition", disposition)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	contentType := attachment.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Data(http.StatusOK, contentType, attachment.Data)
}

func (h *AttachmentHandler) Delete(c *gin.Context) {
	claims, ok := middleware.CurrentClaims(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	id, err := uuid.Parse(c.Param("attachmentID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_request", "attachmentID должен быть UUID")
		return
	}
	if err := h.attachments.Delete(c.Request.Context(), claims.UserID, claims.Role, id); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
