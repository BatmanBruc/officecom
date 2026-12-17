package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"officecom/backend/internal/domain"
)

// Claim locks the task before checking availability; assignment, status and both
// audit records commit together. A competing claimant observes the assignment.
func (r *taskRepository) Claim(ctx context.Context, taskID, engineerID uuid.UUID) (*domain.Task, error) {
	var result *domain.Task
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var task domain.Task
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&task, "id = ?", taskID).Error; err != nil {
			return err
		}
		if task.EngineerID != nil || task.OrderID == nil || task.ExternalID != "" || !task.Status.CanTransitionTo(domain.TaskStatusInProgress) {
			return ErrConflict
		}
		var order domain.Order
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).First(&order, "id = ?", *task.OrderID).Error; err != nil {
			return err
		}
		if order.Status != domain.OrderStatusFormed || order.ExternalID != "" {
			return ErrConflict
		}
		var returns []domain.OrderReturn
		if err := tx.Where("task_id = ?", taskID).Order("created_at DESC").Limit(1).Find(&returns).Error; err != nil {
			return err
		}
		if task.Status == domain.TaskStatusReturned && len(returns) > 0 && returns[0].Final {
			return ErrConflict
		}
		update := tx.Model(&domain.Task{}).Where("id = ? AND engineer_id IS NULL", taskID).Updates(map[string]interface{}{
			"engineer_id": engineerID, "status": domain.TaskStatusInProgress, "postpone_reason": "",
			"completed_at": nil, "work_started_at": gorm.Expr("COALESCE(work_started_at, ?)", time.Now().UTC()),
		})
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return ErrConflict
		}
		if err := tx.Create(&domain.TaskStatusHistory{ID: uuid.New(), TaskID: taskID, OldStatus: task.Status, NewStatus: domain.TaskStatusInProgress, OldPostponeReason: task.PostponeReason, ChangedBy: &engineerID}).Error; err != nil {
			return err
		}
		if err := tx.Create(&domain.OrderStatusHistory{OrderID: order.ID, Status: order.Status, EventType: "task_claimed", Comment: fmt.Sprintf("Инженер взял задачу %s в работу", taskID), ChangedByID: &engineerID}).Error; err != nil {
			return err
		}
		var claimed domain.Task
		if err := r.taskWithDetails(tx).First(&claimed, "tasks.id = ?", taskID).Error; err != nil {
			return err
		}
		result = &claimed
		return nil
	})
	return result, wrapError("claim task", err)
}
