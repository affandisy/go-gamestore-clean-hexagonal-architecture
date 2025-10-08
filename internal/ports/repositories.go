package ports

import (
	"context"
	"gamestore/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, u *domain.User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]domain.User, error)
}

type CategoryRepository interface {
	Create(ctx context.Context, c *domain.Category) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.Category, error)
	Update(ctx context.Context, c *domain.Category) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]domain.Category, error)
}

type GameRepository interface {
	Create(ctx context.Context, g *domain.Game) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.Game, error)
	Update(ctx context.Context, g *domain.Game) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]domain.Game, error)
	DecreaseStockTx(ctx context.Context, tx any, gameID int64, qty int) error
}

type OrderRepository interface {
	CreateTx(ctx context.Context, tx any, o *domain.Order) (int64, error)
	GetByID(ctx context.Context, id int64) (*domain.Order, error)
	UpdateStatusTx(ctx context.Context, tx any, id int64, status domain.OrderStatus) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]domain.Order, error)
}

type OrderItemRepository interface {
	CreateTx(ctx context.Context, tx any, it *domain.OrderItem) (int64, error)
	ListByOrderID(ctx context.Context, orderID int64) ([]domain.OrderItem, error)
	DeleteByOrderIDTx(ctx context.Context, tx any, orderID int64) error
}

type PaymentRepository interface {
	CreateTx(ctx context.Context, tx any, p *domain.Payment) (int64, error)
	ListByOrderID(ctx context.Context, orderID int64) ([]domain.Payment, error)
	DeleteByOrderIDTx(ctx context.Context, tx any, orderID int64) error
}
