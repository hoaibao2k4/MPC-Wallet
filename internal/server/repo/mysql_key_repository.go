package repo

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/coinbase/cb-mpc-go/internal/server/entity"
	_ "github.com/go-sql-driver/mysql"
)

type MysqlKeyRepository struct {
	db *sql.DB
}

func NewMysqlKeyRepository(dsn string) (*MysqlKeyRepository, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("[Server DB] Database connected successfully!")

	// Fail-safe basic table migration (helps if liquibase wasn't run for local testing)
	if err := runSelfMigration(db); err != nil {
		log.Printf("[Server DB] Warning: self-migration check failed: %v", err)
	}

	return &MysqlKeyRepository{db: db}, nil
}

func runSelfMigration(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(255) PRIMARY KEY,
			username VARCHAR(255) NOT NULL UNIQUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS wallets (
			id VARCHAR(255) PRIMARY KEY,
			user_id VARCHAR(255) NOT NULL,
			address VARCHAR(255) NOT NULL UNIQUE,
			curve_type VARCHAR(20) DEFAULT 'secp256k1',
			status VARCHAR(50) DEFAULT 'ACTIVE' NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS server_keys (
			wallet_id VARCHAR(255) NOT NULL,
			share_id VARCHAR(36) NOT NULL,
			node_id VARCHAR(50) NOT NULL,
			session_id VARBINARY(255),
			curve_type VARCHAR(20) DEFAULT 'secp256k1',
			key_blob LONGBLOB NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (wallet_id, share_id)
		);`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (s *MysqlKeyRepository) SaveKey(user *entity.User, wallet *entity.Wallet, key *entity.ServerKey) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// 1. Insert user if not exists
	userQuery := `
	INSERT INTO users (id, username) 
	VALUES (?, ?) 
	ON DUPLICATE KEY UPDATE username = VALUES(username);`
	if _, err := tx.Exec(userQuery, user.ID, user.Username); err != nil {
		return fmt.Errorf("failed to insert user: %v", err)
	}

	// 2. Insert wallet
	walletQuery := `
	INSERT INTO wallets (id, user_id, address, curve_type, status) 
	VALUES (?, ?, ?, ?, ?) 
	ON DUPLICATE KEY UPDATE address = VALUES(address), curve_type = VALUES(curve_type);`
	if _, err := tx.Exec(walletQuery, wallet.ID, wallet.UserID, wallet.Address, wallet.CurveType, wallet.Status); err != nil {
		return fmt.Errorf("failed to insert wallet: %v", err)
	}

	// 3. Insert server key share with share_id
	keyQuery := `
	INSERT INTO server_keys (wallet_id, share_id, node_id, session_id, curve_type, key_blob) 
	VALUES (?, ?, ?, ?, ?, ?) 
	ON DUPLICATE KEY UPDATE session_id = VALUES(session_id), curve_type = VALUES(curve_type), key_blob = VALUES(key_blob);`
	if _, err := tx.Exec(keyQuery, key.WalletID, key.ShareID, key.NodeID, key.SessionID, key.CurveType, key.KeyBlob); err != nil {
		return fmt.Errorf("failed to insert server key share: %v", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	log.Printf("[Server DB] Saved key successfully for User: %s, Wallet: %s, ShareID: %s, Address: %s",
		user.ID, wallet.ID, key.ShareID, wallet.Address)
	return nil
}

func (s *MysqlKeyRepository) LoadKey(walletID, shareID string) (*entity.ServerKey, error) {
	var key entity.ServerKey
	err := s.db.QueryRow(
		"SELECT wallet_id, share_id, node_id, session_id, curve_type, key_blob FROM server_keys WHERE wallet_id = ? AND share_id = ?",
		walletID, shareID,
	).Scan(&key.WalletID, &key.ShareID, &key.NodeID, &key.SessionID, &key.CurveType, &key.KeyBlob)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("key not found for wallet: %s, share: %s", walletID, shareID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load key: %v", err)
	}
	return &key, nil
}

func (s *MysqlKeyRepository) SaveKeyShare(key *entity.ServerKey) error {
	query := `
	INSERT INTO server_keys (wallet_id, share_id, node_id, session_id, curve_type, key_blob) 
	VALUES (?, ?, ?, ?, ?, ?) 
	ON DUPLICATE KEY UPDATE session_id = VALUES(session_id), curve_type = VALUES(curve_type), key_blob = VALUES(key_blob);`
	_, err := s.db.Exec(query, key.WalletID, key.ShareID, key.NodeID, key.SessionID, key.CurveType, key.KeyBlob)
	if err != nil {
		return fmt.Errorf("failed to save key share: %v", err)
	}
	log.Printf("[Server DB] Saved key share for Wallet: %s, ShareID: %s, NodeID: %s",
		key.WalletID, key.ShareID, key.NodeID)
	return nil
}

func (s *MysqlKeyRepository) LoadKeysByShareID(walletID, shareID string) ([]*entity.ServerKey, error) {
	query := `SELECT wallet_id, share_id, node_id, key_blob FROM server_keys WHERE wallet_id = ? AND share_id = ?;`
	rows, err := s.db.Query(query, walletID, shareID)
	if err != nil {
		return nil, fmt.Errorf("failed to query keys by share_id: %v", err)
	}
	defer rows.Close()

	var keys []*entity.ServerKey
	for rows.Next() {
		var key entity.ServerKey
		if err := rows.Scan(&key.WalletID, &key.ShareID, &key.NodeID, &key.KeyBlob); err != nil {
			return nil, fmt.Errorf("failed to scan key row: %v", err)
		}
		keys = append(keys, &key)
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("no key shares found for wallet: %s, share: %s", walletID, shareID)
	}

	return keys, nil
}

func (s *MysqlKeyRepository) ListShareIDs(walletID string) ([]string, error) {
	query := `SELECT share_id FROM server_keys WHERE wallet_id = ? ORDER BY created_at ASC;`
	rows, err := s.db.Query(query, walletID)
	if err != nil {
		return nil, fmt.Errorf("failed to list share_ids: %v", err)
	}
	defer rows.Close()

	var shareIDs []string
	for rows.Next() {
		var shareID string
		if err := rows.Scan(&shareID); err != nil {
			return nil, fmt.Errorf("failed to scan share_id: %v", err)
		}
		shareIDs = append(shareIDs, shareID)
	}
	return shareIDs, nil
}

func (s *MysqlKeyRepository) SaveKeyBackup(backup *entity.KeyBackup) error {
	query := `
	INSERT INTO key_backups (wallet_id, share_id, node_id, public_key_blob, public_share, ciphertext) 
	VALUES (?, ?, ?, ?, ?, ?) 
	ON DUPLICATE KEY UPDATE public_key_blob = VALUES(public_key_blob), public_share = VALUES(public_share), ciphertext = VALUES(ciphertext);`
	_, err := s.db.Exec(query, backup.WalletID, backup.ShareID, backup.NodeID, backup.PublicKeyBlob, backup.PublicShare, backup.Ciphertext)
	if err != nil {
		return fmt.Errorf("failed to save key backup: %v", err)
	}
	return nil
}

func (s *MysqlKeyRepository) LoadKeyBackup(walletID, shareID, nodeID string) (*entity.KeyBackup, error) {
	query := `SELECT wallet_id, share_id, node_id, public_key_blob, public_share, ciphertext FROM key_backups WHERE wallet_id = ? AND share_id = ? AND node_id = ?;`
	row := s.db.QueryRow(query, walletID, shareID, nodeID)

	var backup entity.KeyBackup
	if err := row.Scan(&backup.WalletID, &backup.ShareID, &backup.NodeID, &backup.PublicKeyBlob, &backup.PublicShare, &backup.Ciphertext); err != nil {
		return nil, fmt.Errorf("failed to load key backup: %v", err)
	}
	return &backup, nil
}

func (s *MysqlKeyRepository) SaveBackupLeaf(leaf *entity.BackupLeaf) error {
	query := `
	INSERT INTO backup_leaves (leaf_name, ek, dk) 
	VALUES (?, ?, ?) 
	ON DUPLICATE KEY UPDATE ek = VALUES(ek), dk = VALUES(dk);`
	_, err := s.db.Exec(query, leaf.LeafName, leaf.EK, leaf.DK)
	if err != nil {
		return fmt.Errorf("failed to save backup leaf: %v", err)
	}
	return nil
}

func (s *MysqlKeyRepository) ListBackupLeaves() ([]*entity.BackupLeaf, error) {
	query := `SELECT leaf_name, ek, dk FROM backup_leaves;`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list backup leaves: %v", err)
	}
	defer rows.Close()

	var leaves []*entity.BackupLeaf
	for rows.Next() {
		var leaf entity.BackupLeaf
		if err := rows.Scan(&leaf.LeafName, &leaf.EK, &leaf.DK); err != nil {
			return nil, fmt.Errorf("failed to scan backup leaf: %v", err)
		}
		leaves = append(leaves, &leaf)
	}
	return leaves, nil
}

func (s *MysqlKeyRepository) Close() error {
	return s.db.Close()
}
