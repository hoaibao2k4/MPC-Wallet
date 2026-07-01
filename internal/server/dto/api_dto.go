package dto

type CreateWalletRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Curve  string `json:"curve"` // e.g., secp256k1 or ed25519
}

type CreateWalletResponse struct {
	Status   string `json:"status"`
	UserID   string `json:"user_id"`
	WalletID string `json:"wallet_id"`
	ShareID  string `json:"share_id"`
	Curve    string `json:"curve"`
	Address  string `json:"address"`
}

type TransactionRequest struct {
	WalletID string `json:"wallet_id" binding:"required"`
	ShareID  string `json:"share_id"` // optional: if empty, uses the latest share
	To       string `json:"to" binding:"required"`
	Value    string `json:"value" binding:"required"`
	Nonce    uint64 `json:"nonce"`
}

type TransactionResponse struct {
	Status    string `json:"status"`
	TxHash    string `json:"tx_hash"`
	Signature string `json:"signature"`
	SignedTx  string `json:"signed_tx"`
}

type AssignCoSignerRequest struct {
	WalletID string `json:"wallet_id" binding:"required"`
	ShareID  string `json:"share_id"` // optional: if empty, uses the first share
}

type AssignCoSignerResponse struct {
	Status     string   `json:"status"`
	WalletID   string   `json:"wallet_id"`
	NewShareID string   `json:"new_share_id"`
	Nodes      []string `json:"nodes"`
}

type RecoverWalletRequest struct {
	WalletID string `json:"wallet_id" binding:"required"`
	ShareID  string `json:"share_id" binding:"required"`
}

type RecoverWalletResponse struct {
	Status   string `json:"status"`
	WalletID string `json:"wallet_id"`
	ShareID  string `json:"share_id"`
	Message  string `json:"message"`
}

type CreateHDWalletRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Curve  string `json:"curve"` // e.g., secp256k1 or ed25519
}

type CreateHDWalletResponse struct {
	Status   string `json:"status"`
	UserID   string `json:"user_id"`
	WalletID string `json:"wallet_id"`
	ShareID  string `json:"share_id"`
	Curve    string `json:"curve"`
	Address  string `json:"address"`
}

type DeriveHDWalletRequest struct {
	WalletID string `json:"wallet_id" binding:"required"`
	ShareID  string `json:"share_id"` // optional
}

type DeriveHDWalletResponse struct {
	Status     string `json:"status"`
	WalletID   string `json:"wallet_id"`
	NewShareID string `json:"new_share_id"`
	Address    string `json:"address"`
}

type SignHDTransactionRequest struct {
	WalletID string `json:"wallet_id" binding:"required"`
	ShareID  string `json:"share_id"` // optional
	To       string `json:"to" binding:"required"`
	Value    string `json:"value" binding:"required"`
	Nonce    uint64 `json:"nonce"`
}
