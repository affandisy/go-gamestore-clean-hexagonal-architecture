package domain

import "time"

type PaymentStatus string

const (
	PaymentPending PaymentStatus = "PENDING"
	PaymentSuccess PaymentStatus = "SUCCESS"
	PaymentFailed  PaymentStatus = "FAILED"
)

type Payment struct {
	ID        int64
	OrderID   int64
	Method    string
	Status    PaymentStatus
	Amount    float64
	Reference string
	PaidAt    *time.Time
	CreatedAt time.Time
}
