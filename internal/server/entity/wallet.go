package entity

import "time"

type Wallet struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	Address   string    `db:"address"`
	CurveType string    `db:"curve_type"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
