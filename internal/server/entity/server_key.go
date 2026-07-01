package entity

import "time"

type ServerKey struct {
	WalletID  string    `db:"wallet_id"`
	ShareID   string    `db:"share_id"`
	NodeID    string    `db:"node_id"`
	SessionID []byte    `db:"session_id"`
	CurveType string    `db:"curve_type"`
	KeyBlob   []byte    `db:"key_blob"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
