package models

import "time"

const (
	LoanPending  = "pending"
	LoanApproved = "approved"
	LoanRejected = "rejected"
	LoanReturned = "returned"
)

type Loan struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	ProductID  int64      `json:"product_id"`
	Quantity   int        `json:"quantity"`
	Status     string     `json:"status"`
	ApprovedAt *time.Time `json:"approved_at"`
	ReturnedAt *time.Time `json:"returned_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Product *Product `json:"product,omitzero" model:"belongs_to"`
}
