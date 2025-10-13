package usecase

import (
	"context"
	"database/sql"
	"errors"
	"gamestore/internal/domain"
	"gamestore/internal/ports"
	"time"
)

type OrderService struct {
	DB         *sql.DB
	Orders     ports.OrderRepository
	OrderItems ports.OrderItemRepository
	Games      ports.GameRepository
	Payments   ports.PaymentRepository
}

// OrderItemInput merepresentasikan input item saat membuat order
type OrderItemInput struct {
	GameID   int64
	Quantity int
}

func (s *OrderService) CreateOrderAndPay(ctx context.Context, userID int64, items []OrderItemInput, payNow bool, method string) (int64, error) {
	// Validasi minimal 1 item
	if len(items) == 0 {
		return 0, errors.New("empty items")
	}

	// buat konteks dengan timeout agar tidak menggantung
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, nil
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	var total float64 = 0
	for _, it := range items {
		g, err := s.Games.GetByID(ctx, it.GameID)
		if err != nil {
			return 0, err
		}

		if err := s.Games.DecreaseStockTx(ctx, tx, it.GameID, it.Quantity); err != nil {
			return 0, err
		}

		total += g.Price * float64(it.Quantity)
	}

	order := &domain.Order{
		UserID:      userID,
		Status:      domain.OrderPending,
		TotalAmount: total,
	}

	orderID, err := s.Orders.CreateTx(ctx, tx, order)
	if err != nil {
		return 0, err
	}

	for _, it := range items {
		g, err := s.Games.GetByID(ctx, it.GameID)
		if err != nil {
			return 0, err
		}
		item := &domain.OrderItem{
			OrderID:   orderID,
			GameID:    it.GameID,
			Quantity:  it.Quantity,
			UnitPrice: g.Price,
			LineTotal: g.Price * float64(it.Quantity),
		}
		if _, err := s.OrderItems.CreateTx(ctx, tx, item); err != nil {
			return 0, err
		}
	}

	if payNow {
		now := time.Now()
		p := &domain.Payment{
			OrderID:   orderID,
			Method:    method,
			Status:    domain.PaymentSuccess,
			Amount:    total,
			Reference: "AUTO-PAY",
			PaidAt:    &now,
		}
		if _, err := s.Payments.CreateTx(ctx, tx, p); err != nil {
			return 0, err
		}
		if err := s.Orders.UpdateStatusTx(ctx, tx, orderID, domain.OrderPaid); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	committed = true
	return orderID, nil
}
