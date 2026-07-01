package repo

import (
	"github.com/coinbase/cb-mpc-go/internal/server/entity"
)

type KeyRepository interface {
	// SaveKey saves user, wallet, and a key share (with share_id) in one transaction
	SaveKey(user *entity.User, wallet *entity.Wallet, key *entity.ServerKey) error
	// LoadKey loads a specific key share by wallet_id + share_id
	LoadKey(walletID, shareID string) (*entity.ServerKey, error)
	// SaveKeyShare saves a single key share (used by peer nodes receiving shares)
	SaveKeyShare(key *entity.ServerKey) error
	// LoadKeysByShareID loads all key shares for a wallet with a specific share_id
	LoadKeysByShareID(walletID, shareID string) ([]*entity.ServerKey, error)
	// ListShareIDs returns all distinct share_ids for a wallet
	ListShareIDs(walletID string) ([]string, error)
	
	// Backup methods
	SaveKeyBackup(backup *entity.KeyBackup) error
	LoadKeyBackup(walletID, shareID, nodeID string) (*entity.KeyBackup, error)
	SaveBackupLeaf(leaf *entity.BackupLeaf) error
	ListBackupLeaves() ([]*entity.BackupLeaf, error)
}
