package service

import (
	"fmt"
	"log"

	"github.com/coinbase/cb-mpc-go/internal/server/entity"
	"github.com/coinbase/cb-mpc-go/pkg/mpc"
)

var defaultBackupLabel = []byte("cb-mpc-go:mpc-project:backup")

// InitializeBackupLeaves ensures that exactly 3 backup leaves exist in the DB.
func (s *MpcService) InitializeBackupLeaves() error {
	leaves, err := s.repo.ListBackupLeaves()
	if err != nil {
		return fmt.Errorf("failed to list backup leaves: %v", err)
	}

	if len(leaves) >= 3 {
		log.Println("[Backup] Backup leaves already initialized.")
		return nil
	}

	log.Println("[Backup] Initializing backup leaves...")
	leafNames := []string{
		"urn:uuid:backup-admin-1",
		"urn:uuid:backup-admin-2",
		"urn:uuid:backup-admin-3",
	}

	for i := 0; i < 3; i++ {
		ek, dk, err := mpc.PVEGenerateBasePKERSAKeypair()
		if err != nil {
			return fmt.Errorf("failed to generate RSA key pair for leaf %d: %v", i, err)
		}
		
		leaf := &entity.BackupLeaf{
			LeafName: leafNames[i],
			EK:       ek,
			DK:       dk,
		}
		if err := s.repo.SaveBackupLeaf(leaf); err != nil {
			return fmt.Errorf("failed to save backup leaf %d: %v", i, err)
		}
	}
	log.Println("[Backup] Backup leaves initialized successfully.")
	return nil
}

// getBackupAccessStructure returns the access structure, leaf names, EKs, and DKs.
func (s *MpcService) getBackupAccessStructure() (*mpc.AccessStructure, []string, [][]byte, [][]byte, error) {
	leaves, err := s.repo.ListBackupLeaves()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if len(leaves) < 3 {
		return nil, nil, nil, nil, fmt.Errorf("not enough backup leaves (found %d, need 3)", len(leaves))
	}

	leafNames := make([]string, 3)
	eks := make([][]byte, 3)
	dks := make([][]byte, 3)
	for i := 0; i < 3; i++ {
		leafNames[i] = leaves[i].LeafName
		eks[i] = leaves[i].EK
		dks[i] = leaves[i].DK
	}

	access := &mpc.AccessStructure{
		Nodes: []mpc.AccessStructureNode{
			{Type: mpc.AccessNodeLeaf, LeafName: leafNames[0]},
			{Type: mpc.AccessNodeLeaf, LeafName: leafNames[1]},
			{Type: mpc.AccessNodeLeaf, LeafName: leafNames[2]},
			{Type: mpc.AccessNodeThreshold, ThresholdK: 2, Children: []int{0, 1, 2}},
		},
		Root: 3,
	}

	return access, leafNames, eks, dks, nil
}

// BackupKeyShare detaches the private scalar and encrypts it using PVE-AC.
func (s *MpcService) BackupKeyShare(walletID, shareID string) error {
	log.Printf("[%s] Starting backup for wallet %s, share %s", s.cfg.NodeID, walletID, shareID)

	key, err := s.repo.LoadKey(walletID, shareID)
	if err != nil {
		return fmt.Errorf("failed to load key: %v", err)
	}

	publicShare, err := mpc.ECDSAMPGetPublicShareCompressed(key.KeyBlob)
	if err != nil {
		return fmt.Errorf("failed to get public share: %v", err)
	}

	publicKeyBlob, privateScalar, err := mpc.ECDSAMPDetachPrivateScalar(key.KeyBlob)
	if err != nil {
		return fmt.Errorf("failed to detach private scalar: %v", err)
	}

	access, leafNames, eks, _, err := s.getBackupAccessStructure()
	if err != nil {
		return fmt.Errorf("failed to get access structure: %v", err)
	}

	// Encrypt a single row (privateScalar)
	ciphertext, err := mpc.PVEACEncrypt(nil, mpc.CurveSecp256k1, access, leafNames, eks, defaultBackupLabel, [][]byte{privateScalar})
	if err != nil {
		return fmt.Errorf("failed to encrypt private scalar: %v", err)
	}

	backup := &entity.KeyBackup{
		WalletID:      walletID,
		ShareID:       shareID,
		NodeID:        s.cfg.NodeID,
		PublicKeyBlob: publicKeyBlob,
		PublicShare:   publicShare,
		Ciphertext:    ciphertext,
	}

	if err := s.repo.SaveKeyBackup(backup); err != nil {
		return fmt.Errorf("failed to save key backup: %v", err)
	}

	log.Printf("[%s] Backup completed for wallet %s, share %s", s.cfg.NodeID, walletID, shareID)
	return nil
}

// RestoreKeyShare restores the keyshare from the PVE-AC backup ciphertext.
func (s *MpcService) RestoreKeyShare(walletID, shareID string) error {
	log.Printf("[%s] Starting restore for wallet %s, share %s", s.cfg.NodeID, walletID, shareID)

	backup, err := s.repo.LoadKeyBackup(walletID, shareID, s.cfg.NodeID)
	if err != nil {
		return fmt.Errorf("failed to load key backup: %v", err)
	}

	access, leafNames, _, dks, err := s.getBackupAccessStructure()
	if err != nil {
		return fmt.Errorf("failed to get access structure: %v", err)
	}

	// For 2-of-3, we use quorum of index 0 and 2
	quorumLeafIdx := []int{0, 2}
	quorumLeafNames := []string{leafNames[0], leafNames[2]}
	quorumShares := make([][]byte, len(quorumLeafIdx))

	for i, leafIdx := range quorumLeafIdx {
		share, err := mpc.PVEACPartyDecryptRow(nil, mpc.CurveSecp256k1, access, backup.Ciphertext, 0, leafNames[leafIdx], dks[leafIdx], defaultBackupLabel)
		if err != nil {
			return fmt.Errorf("failed to decrypt backup share for %s: %v", leafNames[leafIdx], err)
		}
		quorumShares[i] = share
	}

	recoveredScalars, err := mpc.PVEACAggregateToRestoreRow(nil, mpc.CurveSecp256k1, access, quorumLeafNames, quorumShares, backup.Ciphertext, 0, defaultBackupLabel)
	if err != nil {
		return fmt.Errorf("failed to aggregate backup shares: %v", err)
	}
	
	if len(recoveredScalars) == 0 {
		return fmt.Errorf("recovered scalars is empty")
	}

	restoredKeyBlob, err := mpc.ECDSAMPAttachPrivateScalar(backup.PublicKeyBlob, recoveredScalars[0], backup.PublicShare)
	if err != nil {
		return fmt.Errorf("failed to attach private scalar: %v", err)
	}

	// Need a SessionID. We'll use a dummy one or load existing if possible.
	// We'll fetch the old one if it still exists, else use empty.
	var sessionID []byte
	if key, _ := s.repo.LoadKey(walletID, shareID); key != nil {
		sessionID = key.SessionID
	}

	newKey := &entity.ServerKey{
		WalletID:  walletID,
		ShareID:   shareID,
		NodeID:    s.cfg.NodeID,
		SessionID: sessionID,
		KeyBlob:   restoredKeyBlob,
	}

	if err := s.repo.SaveKeyShare(newKey); err != nil {
		return fmt.Errorf("failed to save restored key share: %v", err)
	}

	log.Printf("[%s] Restore completed for wallet %s, share %s", s.cfg.NodeID, walletID, shareID)
	return nil
}
