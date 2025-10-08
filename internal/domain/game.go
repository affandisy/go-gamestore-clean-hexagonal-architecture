package domain

import "time"

type Game struct {
	ID         int64
	Title      string
	Price      float64
	SKU        string
	CategoryID int64
	Stock      int
	PegiRating string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
