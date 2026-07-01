package controller

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/coinbase/cb-mpc-go/internal/server/dto"
	"github.com/coinbase/cb-mpc-go/internal/server/service"
	"github.com/gin-gonic/gin"
)

type MpcRestController struct {
	mpcService *service.MpcService
}

func NewMpcRestController(mpcService *service.MpcService) *MpcRestController {
	return &MpcRestController{
		mpcService: mpcService,
	}
}

func (h *MpcRestController) CreateWallet(c *gin.Context) {
	var req dto.CreateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu yêu cầu không hợp lệ", "details": err.Error()})
		return
	}

	curve := req.Curve
	if curve == "" {
		curve = "secp256k1"
	}

	walletID := generateUUID()
	shareID, address, err := h.mpcService.Execute2PartyDKG(c.Request.Context(), req.UserID, walletID, curve)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Tạo ví thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.CreateWalletResponse{
		Status:   "success",
		UserID:   req.UserID,
		WalletID: walletID,
		ShareID:  shareID,
		Curve:    curve,
		Address:  address,
	})
}

// Transaction handles signing for standard 2-party wallets
func (h *MpcRestController) Transaction(c *gin.Context) {
	var req dto.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu yêu cầu không hợp lệ", "details": err.Error()})
		return
	}

	// Payload struct matches what the gRPC expects
	type SignPayload struct {
		To    string `json:"to"`
		Value string `json:"value"`
		Nonce uint64 `json:"nonce"`
	}
	
	payload := SignPayload{
		To:    req.To,
		Value: req.Value,
		Nonce: req.Nonce,
	}

	payloadBytes, _ := json.Marshal(payload)

	shareID := req.ShareID
	if shareID == "" {
		var err error
		shareID, err = h.mpcService.GetLatestShareID(req.WalletID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Không tìm thấy share ID", "details": err.Error()})
			return
		}
	}

	sigDER, pubKey, err := h.mpcService.Execute2PartySign(c.Request.Context(), req.WalletID, shareID, payloadBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ký giao dịch thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.TransactionResponse{
		Status:    "success",
		TxHash:    "", 
		Signature: hex.EncodeToString(sigDER),
		SignedTx:  hex.EncodeToString(pubKey), 
	})
}

func generateUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func (h *MpcRestController) AssignCoSigner(c *gin.Context) {
	var req dto.AssignCoSignerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu yêu cầu không hợp lệ", "details": err.Error()})
		return
	}

	oldShareID := req.ShareID
	if oldShareID == "" {
		var err error
		oldShareID, err = h.mpcService.GetFirstShareID(req.WalletID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Không tìm thấy share ID cũ", "details": err.Error()})
			return
		}
	}

	newShareID, err := h.mpcService.Execute2PartyRefresh(c.Request.Context(), req.WalletID, oldShareID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Chỉ định co-signer thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.AssignCoSignerResponse{
		Status:     "success",
		WalletID:   req.WalletID,
		NewShareID: newShareID,
		Nodes:      []string{"node_1", "node_2"},
	})
}

func (h *MpcRestController) RecoverWallet(c *gin.Context) {
	c.JSON(http.StatusMethodNotAllowed, gin.H{
		"error": "Chức năng không khả dụng",
		"details": "Chức năng PVE Backup/Restore chỉ khả dụng trong cấu hình Multi-Party (3+ nodes). Cấu hình 2-Party hiện tại không hỗ trợ chức năng này.",
	})
}

// ---- HD Wallet Endpoints ----

func (h *MpcRestController) CreateHDWallet(c *gin.Context) {
	var req dto.CreateHDWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu yêu cầu không hợp lệ", "details": err.Error()})
		return
	}

	curve := req.Curve
	if curve == "" {
		curve = "secp256k1"
	}

	walletID := generateUUID()
	shareID, address, err := h.mpcService.ExecuteHDDKG(c.Request.Context(), req.UserID, walletID, curve)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Tạo ví HD thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.CreateHDWalletResponse{
		Status:   "success",
		UserID:   req.UserID,
		WalletID: walletID,
		ShareID:  shareID,
		Curve:    curve,
		Address:  address,
	})
}

func (h *MpcRestController) DeriveHDWallet(c *gin.Context) {
	var req dto.DeriveHDWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu yêu cầu không hợp lệ", "details": err.Error()})
		return
	}

	shareID := req.ShareID
	if shareID == "" {
		var err error
		shareID, err = h.mpcService.GetLatestShareID(req.WalletID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Không tìm thấy share ID gốc", "details": err.Error()})
			return
		}
	}

	newShareID, address, err := h.mpcService.ExecuteHDDerive(c.Request.Context(), req.WalletID, shareID, "m/44'/0'/0'/0/0")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Phân nhánh khoá thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.DeriveHDWalletResponse{
		Status:     "success",
		WalletID:   req.WalletID,
		NewShareID: newShareID,
		Address:    address,
	})
}

func (h *MpcRestController) SignHDTransaction(c *gin.Context) {
	var req dto.SignHDTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu yêu cầu không hợp lệ", "details": err.Error()})
		return
	}

	// Payload struct
	type SignPayload struct {
		To    string `json:"to"`
		Value string `json:"value"`
		Nonce uint64 `json:"nonce"`
	}
	
	payload := SignPayload{
		To:    req.To,
		Value: req.Value,
		Nonce: req.Nonce,
	}

	payloadBytes, _ := json.Marshal(payload)

	// derived wallet ID is computed by walletID + "-" + hex(path)
	derivedWalletID := req.WalletID + "-" + hex.EncodeToString([]byte("m/44'/0'/0'/0/0"))

	shareID := req.ShareID
	if shareID == "" {
		var err error
		shareID, err = h.mpcService.GetLatestShareID(derivedWalletID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Không tìm thấy share ID phân nhánh. Vui lòng chạy derive trước.", "details": err.Error()})
			return
		}
	}

	sigDER, pubKey, err := h.mpcService.Execute2PartySign(c.Request.Context(), derivedWalletID, shareID, payloadBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ký giao dịch HD thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.TransactionResponse{
		Status:    "success",
		TxHash:    "", 
		Signature: hex.EncodeToString(sigDER),
		SignedTx:  hex.EncodeToString(pubKey), 
	})
}
