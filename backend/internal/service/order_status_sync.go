package service

import (
	"context"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

// allWorkResolved сообщает, что по заказу не осталось незавершённой работы.
//
// Для заказов на задачах учитываются все задачи: выполненная, возвращённая и
// окончательно отказанная задача считаются закрытыми, отложенная/в работе — нет.
// Для старых заказов без задач проверяются позиции order_items.
func allWorkResolved(order *domain.Order) bool {
	if order == nil {
		return false
	}
	if len(order.Tasks) > 0 {
		for _, task := range order.Tasks {
			if task.Status != domain.TaskStatusDone &&
				task.Status != domain.TaskStatusReturned &&
				task.Status != domain.TaskStatusRefused {
				return false
			}
		}
		return true
	}
	for _, item := range order.Items {
		if item.CompletedAt == nil {
			return false
		}
	}
	return true
}

// syncOrderWorkStatus автоматически переводит заказ между «Оформленный» и
// «Готов» в зависимости от состояния задач. Статусы «Новый» и «Завершён»
// этим методом не меняются: первый выставляет менеджер, второй — оплата.
func syncOrderWorkStatus(
	ctx context.Context,
	orders repository.OrderRepository,
	orderID, actorID uuid.UUID,
) error {
	order, err := orders.FindByID(ctx, orderID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if order.Status != domain.OrderStatusFormed && order.Status != domain.OrderStatusReady {
		return nil
	}

	resolved := allWorkResolved(order)
	var (
		next    = order.Status
		comment string
	)
	switch {
	case order.Status == domain.OrderStatusFormed && resolved:
		next = domain.OrderStatusReady
		comment = "Все задачи выполнены"
	case order.Status == domain.OrderStatusReady && !resolved:
		next = domain.OrderStatusFormed
		comment = "Есть незавершённые задачи"
	default:
		return nil
	}

	order.Status = next
	history := &domain.OrderStatusHistory{
		OrderID: order.ID,
		Status:  next,
		Comment: comment,
	}
	if actorID != uuid.Nil {
		history.ChangedByID = &actorID
	}
	if err := orders.UpdateWithHistory(ctx, order, history); err != nil {
		return mapRepositoryError(err)
	}
	return nil
}
