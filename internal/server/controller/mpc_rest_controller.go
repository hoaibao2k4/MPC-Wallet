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
	shareID, address, err := h.mpcService.Execute3PartyDKG(c.Request.Context(), req.UserID, walletID, curve)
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

// Transaction ...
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

	sigDER, pubKey, err := h.mpcService.Execute3PartySign(c.Request.Context(), req.WalletID, req.ShareID, payloadBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ký giao dịch thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.TransactionResponse{
		Status:    "success",
		TxHash:    "", // Not returned by Execute3PartySign
		Signature: hex.EncodeToString(sigDER),
		SignedTx:  hex.EncodeToString(pubKey), // Returning pubKey hex here as a placeholder for signedTx
	})
}

func generateUUID() string {
	// Simple UUID generation for now
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// AssignCoSigner ...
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

	newShareID, err := h.mpcService.Execute3PartyRefresh(c.Request.Context(), req.WalletID, oldShareID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Chỉ định co-signer thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.AssignCoSignerResponse{
		Status:     "success",
		WalletID:   req.WalletID,
		NewShareID: newShareID,
		Nodes:      []string{"node_1", "node_2", "node_3"},
	})
}

// RecoverWallet ...
func (h *MpcRestController) RecoverWallet(c *gin.Context) {
	var req dto.RecoverWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dữ liệu yêu cầu không hợp lệ", "details": err.Error()})
		return
	}

	err := h.mpcService.RestoreKeyShare(req.WalletID, req.ShareID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Khôi phục khoá thất bại", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.RecoverWalletResponse{
		Status:   "success",
		WalletID: req.WalletID,
		ShareID:  req.ShareID,
		Message:  "Khoá đã được khôi phục thành công từ mạng PVE-AC.",
	})
}
