package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Product struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Price     numeric.Decimal `json:"price"`
	Stock     int             `json:"stock"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
