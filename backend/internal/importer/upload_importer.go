package importer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"officecom/backend/internal/domain"
)

const importedTaskTypeName = "Импортированный заказ"

func importedTaskStatus(status domain.OrderStatus) domain.TaskStatus {
	switch status {
	case domain.OrderStatusReady, domain.OrderStatusCompleted:
		return domain.TaskStatusDone
	default:
		return domain.TaskStatusCreated
	}
}

func importedTaskStatusFromExternalCode(code int) (domain.TaskStatus, bool) {
	status, ok := domain.OrderStatusFromExternalCode(code)
	if !ok {
		return "", false
	}
	return importedTaskStatus(status), true
}

// Importer периодически забирает заказы с внешнего HTTP-сервера.
type Importer struct {
	db       *gorm.DB
	url      string
	interval time.Duration
	client   *http.Client
	log      *slog.Logger
}

// New создаёт импортёр HTTP-источника заказов.
func New(db *gorm.DB, url string, interval time.Duration, log *slog.Logger) *Importer {
	if log == nil {
		log = slog.Default()
	}
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &Importer{
		db:       db,
		url:      strings.TrimSpace(url),
		interval: interval,
		client:   &http.Client{Timeout: 15 * time.Second},
		log:      log,
	}
}

// Run выполняет первый импорт и затем повторяет его по таймеру.
func (i *Importer) Run(ctx context.Context) {
	i.importOnce(ctx)

	ticker := time.NewTicker(i.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			i.importOnce(ctx)
		}
	}
}

type orderPayload struct {
	ID          string             `json:"id"`
	Number      string             `json:"number"`
	CreatedAt   time.Time          `json:"created_at"`
	Client      string             `json:"client"`
	ClientPhone string             `json:"client_phone"`
	StatusCode  int                `json:"status_code"`
	Master      string             `json:"master"`
	Equipment   []equipmentPayload `json:"equipment"`
}

type equipmentPayload struct {
	Name         string `json:"name"`
	Model        string `json:"model"`
	SerialNumber string `json:"serial_number"`
	Barcode      string `json:"barcode"`
	Comment      string `json:"comment"`
}

func (i *Importer) importOnce(ctx context.Context) {
	if i.url == "" {
		i.log.Warn("upload orders url is empty")
		return
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, i.url, nil)
	if err != nil {
		i.log.Warn("upload orders request build failed", "url", i.url, "error", err)
		return
	}

	response, err := i.client.Do(request)
	if err != nil {
		i.log.Warn("upload orders request failed", "url", i.url, "error", err)
		return
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		i.log.Warn("upload orders bad status", "url", i.url, "status", response.StatusCode)
		return
	}

	var raw json.RawMessage
	decoder := json.NewDecoder(io.LimitReader(response.Body, 10<<20))
	if err := decoder.Decode(&raw); err != nil {
		i.log.Warn("upload orders json decode failed", "url", i.url, "error", err)
		return
	}

	orders, err := parseOrdersPayload(raw)
	if err != nil {
		i.log.Warn("upload orders json shape failed", "url", i.url, "error", err)
		return
	}

	imported := 0
	failed := 0
	for index, item := range orders {
		if err := i.upsert(ctx, item); err != nil {
			failed++
			i.log.Warn(
				"upload order import failed",
				"index", index,
				"external_id", item.ID,
				"number", item.Number,
				"error", err,
			)
			continue
		}
		imported++
	}

	if imported > 0 || failed > 0 {
		i.log.Info("upload orders import completed", "imported", imported, "failed", failed)
	}
}

func parseOrdersPayload(raw json.RawMessage) ([]orderPayload, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("пустой ответ")
	}

	switch trimmed[0] {
	case '[':
		var orders []orderPayload
		if err := json.Unmarshal(trimmed, &orders); err != nil {
			return nil, err
		}
		return orders, nil
	case '{':
		var wrapper struct {
			Orders []orderPayload `json:"orders"`
		}
		if err := json.Unmarshal(trimmed, &wrapper); err == nil && wrapper.Orders != nil {
			return wrapper.Orders, nil
		}

		// Источник может вернуть один заказ без обёртки.
		var order orderPayload
		if err := json.Unmarshal(trimmed, &order); err != nil {
			return nil, err
		}
		if order.ID == "" && order.Number == "" {
			return nil, fmt.Errorf("не найден заказ в JSON")
		}
		return []orderPayload{order}, nil
	default:
		return nil, fmt.Errorf("ожидался объект или массив заказов")
	}
}

func (i *Importer) upsert(ctx context.Context, item orderPayload) error {
	externalID := strings.TrimSpace(item.ID)
	number := strings.TrimSpace(item.Number)
	if number == "" {
		number = externalID
	}
	if externalID == "" {
		externalID = number
	}
	if externalID == "" {
		return fmt.Errorf("пустой id")
	}
	if strings.TrimSpace(item.Client) == "" {
		return fmt.Errorf("пустой клиент")
	}
	if item.CreatedAt.IsZero() {
		return fmt.Errorf("не указана дата создания")
	}
	status, ok := importedTaskStatusFromExternalCode(item.StatusCode)
	if !ok {
		return fmt.Errorf("неизвестный код статуса %d", item.StatusCode)
	}

	equipment := make([]domain.TaskEquipment, 0, len(item.Equipment))
	for _, entry := range item.Equipment {
		name := strings.TrimSpace(entry.Name)
		if name == "" {
			return fmt.Errorf("пустое название оборудования")
		}
		barcode := strings.TrimSpace(entry.Barcode)
		if barcode == "" {
			barcode = externalID
		}
		equipment = append(equipment, domain.TaskEquipment{
			EquipmentName:    name,
			EquipmentBarcode: barcode,
		})
	}

	return i.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task domain.Task
		err := tx.Where("external_id = ?", externalID).First(&task).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}

		statusChanged := false
		if err == gorm.ErrRecordNotFound {
			createdAt := item.CreatedAt
			if createdAt.IsZero() {
				createdAt = time.Now().UTC()
			}
			task = domain.Task{
				ID:                 uuid.New(),
				TaskTypeName:       importedTaskTypeName,
				ExternalID:         externalID,
				ExternalNumber:     number,
				ExternalStatusCode: item.StatusCode,
				ClientName:         strings.TrimSpace(item.Client),
				ClientPhone:        strings.TrimSpace(item.ClientPhone),
				Master:             strings.TrimSpace(item.Master),
				Status:             status,
				Position:           0,
				CreatedAt:          createdAt,
				UpdatedAt:          createdAt,
			}
			if err := tx.
				Omit("Order", "Engineer", "Equipment", "Services", "Products", "Returns").
				Create(&task).
				Error; err != nil {
				return err
			}
		} else {
			updates := map[string]any{
				"task_type_name":  importedTaskTypeName,
				"external_number": number,
				"client_name":     strings.TrimSpace(item.Client),
				"client_phone":    strings.TrimSpace(item.ClientPhone),
				"master":          strings.TrimSpace(item.Master),
				"created_at":      item.CreatedAt,
				"updated_at":      time.Now().UTC(),
			}
			oldStatus := task.Status
			if task.ExternalStatusCode != item.StatusCode {
				oldMapped, hadOld := importedTaskStatusFromExternalCode(task.ExternalStatusCode)
				if task.ExternalStatusCode == 0 || (hadOld && task.Status == oldMapped) {
					if task.Status != status {
						statusChanged = true
					}
					updates["status"] = status
				}
			}
			updates["external_status_code"] = item.StatusCode
			if err := tx.Model(&task).Updates(updates).Error; err != nil {
				return err
			}
			if statusChanged {
				if err := tx.Create(&domain.TaskStatusHistory{
					ID:            uuid.New(),
					TaskID:        task.ID,
					OldStatus:     oldStatus,
					NewStatus:     status,
					Reason:        fmt.Sprintf("Статус импортирован из внешней системы: %d · %s", item.StatusCode, status.Label()),
					ChangedByName: "Импорт",
				}).Error; err != nil {
					return err
				}
			}
		}

		if err := tx.Where("task_id = ?", task.ID).Delete(&domain.TaskEquipment{}).Error; err != nil {
			return err
		}
		seen := make(map[string]struct{}, len(equipment))
		for index := range equipment {
			key := equipment[index].EquipmentName + "\x00" + equipment[index].EquipmentBarcode
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			equipment[index].TaskID = task.ID
			if err := tx.Create(&equipment[index]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
