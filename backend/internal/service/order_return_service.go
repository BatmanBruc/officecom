package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"officecom/backend/internal/domain"
	"officecom/backend/internal/repository"
)

func returnablePaymentStatus(status domain.PaymentStatus) bool {
	return status == domain.PaymentStatusPaid ||
		status == domain.PaymentStatusPartialRefunded
}

func isTonerOrderProduct(product *domain.OrderProduct) bool {
	return product != nil &&
		product.Product != nil &&
		product.Product.ProductType != nil &&
		product.Product.ProductType.Code == tonerProductTypeCode
}

// CreateProductReturnInput — оформление возврата товара заказа.
type CreateProductReturnInput struct {
	OrderProductID uuid.UUID
	Reason         string
	Final          bool
	Amount         float64
}

// UpdateReturnInput — изменение причины, суммы или окончательности возврата.
type UpdateReturnInput struct {
	Reason *string
	Final  *bool
	Amount *float64
}

// CreateProductReturn создаёт возврат товара. Сумма из заказа вычитается
// только при Final=true.
func (s *OrderService) CreateProductReturn(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID uuid.UUID,
	input CreateProductReturnInput,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: оформлять возврат может менеджер или администратор", ErrForbidden)
	}
	if s.returns == nil {
		return nil, fmt.Errorf("returns repository is not configured")
	}
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusCompleted ||
		!returnablePaymentStatus(order.PaymentStatus) {
		return nil, conflict(
			"возврат товара доступен только после оплаты и завершения заказа",
		)
	}

	product, err := s.orders.FindProduct(ctx, orderID, input.OrderProductID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if isTonerOrderProduct(product) {
		return nil, conflict("возврат тонера не поддерживается: тонер не входит в стоимость заказа")
	}
	if _, err := s.returns.FindByOrderProduct(ctx, input.OrderProductID); err == nil {
		return nil, conflict("возврат по этому товару уже оформлен")
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, mapRepositoryError(err)
	}

	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return nil, invalid("укажите причину возврата")
	}
	if len(reason) > maxCommentLength {
		return nil, invalid("причина возврата слишком длинная")
	}
	amount := input.Amount
	if amount == 0 {
		amount = product.TotalPrice
	}
	if amount <= 0 || amount > product.TotalPrice {
		return nil, invalid("сумма возврата должна быть больше нуля и не превышать стоимость товара")
	}

	item := &domain.OrderReturn{
		OrderID:        orderID,
		TargetType:     domain.ReturnTargetProduct,
		OrderProductID: &input.OrderProductID,
		Reason:         reason,
		Final:          input.Final,
		Amount:         amount,
		CreatedByID:    &actorID,
	}
	if err := s.returns.Create(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.orders.RecalculateTotal(ctx, orderID); err != nil {
		return nil, mapRepositoryError(err)
	}
	if err := s.recordEvent(
		ctx, order, actorID, "return_created",
		fmt.Sprintf(
			"Оформлен возврат товара «%s» на сумму %.2f %s",
			product.ProductName, amount, order.Currency,
		),
	); err != nil {
		return nil, err
	}
	return s.findOrder(ctx, orderID)
}

// UpdateReturn меняет окончательность возврата; сумма заказа пересчитывается
// после каждого изменения.
func (s *OrderService) UpdateReturn(
	ctx context.Context,
	actorID uuid.UUID,
	role domain.Role,
	orderID, returnID uuid.UUID,
	input UpdateReturnInput,
) (*domain.Order, error) {
	if role != domain.RoleManager && role != domain.RoleAdmin {
		return nil, fmt.Errorf("%w: изменять возврат может менеджер или администратор", ErrForbidden)
	}
	if s.returns == nil {
		return nil, fmt.Errorf("returns repository is not configured")
	}
	order, err := s.findOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusCompleted ||
		!returnablePaymentStatus(order.PaymentStatus) {
		return nil, conflict(
			"изменение возврата доступно только после оплаты и завершения заказа",
		)
	}
	item, err := s.returns.FindByID(ctx, returnID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	if item.OrderID != orderID {
		return nil, fmt.Errorf("%w: возврат не найден в заказе", ErrNotFound)
	}
	if item.TargetType == domain.ReturnTargetProduct && item.OrderProductID != nil {
		product, err := s.orders.FindProduct(ctx, orderID, *item.OrderProductID)
		if err != nil {
			return nil, mapRepositoryError(err)
		}
		if isTonerOrderProduct(product) {
			return nil, conflict("возврат тонера не поддерживается: тонер не входит в стоимость заказа")
		}
	}
	if item.Final && input.Final != nil && !*input.Final {
		return nil, conflict("нельзя отменить окончательный возврат")
	}
	wasFinal := item.Final

	if input.Reason != nil {
		reason := strings.TrimSpace(*input.Reason)
		if reason == "" {
			return nil, invalid("укажите причину возврата")
		}
		if len(reason) > maxCommentLength {
			return nil, invalid("причина возврата слишком длинная")
		}
		item.Reason = reason
	}
	if input.Amount != nil {
		if *input.Amount < 0 {
			return nil, invalid("сумма возврата не может быть отрицательной")
		}
		maxAmount := 0.0
		switch item.TargetType {
		case domain.ReturnTargetProduct:
			if item.OrderProductID != nil {
				product, err := s.orders.FindProduct(ctx, orderID, *item.OrderProductID)
				if err != nil {
					return nil, mapRepositoryError(err)
				}
				maxAmount = product.TotalPrice
			}
		case domain.ReturnTargetTask:
			if item.TaskID != nil && s.taskManager != nil {
				task, err := s.taskManager.tasks.FindByID(ctx, *item.TaskID)
				if err != nil {
					return nil, mapRepositoryError(err)
				}
				maxAmount = taskValue(task)
			}
		}
		if maxAmount > 0 && *input.Amount > maxAmount {
			return nil, invalid("сумма возврата не может превышать стоимость позиции")
		}
		item.Amount = *input.Amount
	}
	if input.Final != nil {
		item.Final = *input.Final
	}

	if err := s.returns.Update(ctx, item); err != nil {
		return nil, mapRepositoryError(err)
	}
	if item.TargetType == domain.ReturnTargetTask &&
		item.TaskID != nil &&
		item.Final &&
		!wasFinal {
		if s.taskManager == nil {
			return nil, fmt.Errorf("task manager is not configured")
		}
		if err := s.taskManager.FinalizeTaskReturn(ctx, *item.TaskID, actorID, item.Reason); err != nil {
			return nil, err
		}
	}
	if err := s.orders.RecalculateTotal(ctx, orderID); err != nil {
		return nil, mapRepositoryError(err)
	}
	eventType := "return_updated"
	action := "Изменён возврат"
	if item.Final && !wasFinal {
		eventType = "return_finalized"
		action = "Возврат стал окончательным"
	}
	target := "товара"
	if item.TargetType == domain.ReturnTargetTask {
		target = "задачи"
	}
	if err := s.recordEvent(
		ctx, order, actorID, eventType,
		fmt.Sprintf("%s %s на сумму %.2f %s", action, target, item.Amount, order.Currency),
	); err != nil {
		return nil, err
	}
	return s.findOrder(ctx, orderID)
}
