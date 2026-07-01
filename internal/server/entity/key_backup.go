package entity

import "time"

type KeyBackup struct {
	WalletID      string    `db:"wallet_id"`
	ShareID       string    `db:"share_id"`
	NodeID        string    `db:"node_id"`
	PublicKeyBlob []byte    `db:"public_key_blob"`
	PublicShare   []byte    `db:"public_share"`
	Ciphertext    []byte    `db:"ciphertext"`
	CreatedAt     time.Time `db:"created_at"`
}

type BackupLeaf struct {
	LeafName  string    `db:"leaf_name"`
	EK        []byte    `db:"ek"`
	DK        []byte    `db:"dk"`
	CreatedAt time.Time `db:"created_at"`
}
