package usecase

import (
	"context"
	"gamestore/internal/domain"
	"gamestore/internal/ports"
	"time"
)

type PaymentService struct {
	Payments ports.PaymentRepository
	Orders   ports.OrderRepository
}

func (s *PaymentService) PaySuccessTx(ctx context.Context, tx any, orderID int64, method, reference string, amount float64) error {
	now := time.Now()

	p := &domain.Payment{
		OrderID:   orderID,
		Method:    method,
		Status:    domain.PaymentSuccess,
		Amount:    amount,
		Reference: reference,
		PaidAt:    &now,
	}

	if _, err := s.Payments.CreateTx(ctx, tx, p); err != nil {
		return err
	}

	if err := s.Orders.UpdateStatusTx(ctx, tx, orderID, domain.OrderPaid); err != nil {
		return err
	}

	return nil
}
