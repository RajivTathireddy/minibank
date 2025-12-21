package main

import (
	"net/http"

	"github.com/RajivTathireddy/minibank/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type transferResponse struct {
	Id         string `json:"id"`
	FromAccID  string `json:"from_account_id"`
	ToAccID    string `json:"to_account_id"`
	Amount     int64  `json:"amount"`
	Created_at string `json:"created_at"`
}

type getTransfersRequest struct {
	AccountID string `json:"account_id" binding:"required"`
}

func (a *App) handlerGetTransfers(c *gin.Context) {
	// userIDInterface, exists := c.Get("userID")
	// if !exists {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in context"})
	// 	return
	// }
	// userID := userIDInterface.(uuid.UUID)
	var req getTransfersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	accountId, err := uuid.Parse(req.AccountID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	transfers, err := a.db.GettransfersByAccountId(c, accountId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var responses []transferResponse
	for _, t := range transfers {
		responses = append(responses, transferResponse{
			Id:         t.ID.String(),
			FromAccID:  t.FromAccID.String(),
			ToAccID:    t.ToAccID.String(),
			Amount:     t.Amount,
			Created_at: t.CreatedAt.Format(http.TimeFormat),
		})
	}
	if responses == nil {
		responses = []transferResponse{}
	}
	c.JSON(http.StatusOK, responses)
}

func (a *App) handlerGetTransfer(c *gin.Context) {
	id := c.Param("id")
	transferID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transfer ID format"})
		return
	}
	transfer, err := a.db.GetTransferById(c, transferID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, transferResponse{
		Id:         transfer.ID.String(),
		FromAccID:  transfer.FromAccID.String(),
		ToAccID:    transfer.ToAccID.String(),
		Amount:     transfer.Amount,
		Created_at: transfer.CreatedAt.Format(http.TimeFormat),
	})
}

type createTransfersRequest struct {
	FromAccID string `json:"from_account_id" binding:"required"`
	ToAccID   string `json:"to_account_id" binding:"required"`
	Amount    int64  `json:"amount" binding:"required"`
}

func (a *App) handlerCreateTransfer(c *gin.Context) {
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in context"})
		return
	}
	userID := userIDInterface.(uuid.UUID)
	var req createTransfersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Amount <= 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be positive"})
        return
    }

	fromAccountID, err := uuid.Parse(req.FromAccID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transfer ID format"})
		return
	}
	toAccountID, err := uuid.Parse(req.ToAccID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transfer ID format"})
		return
	}
	if fromAccountID == toAccountID {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot transfer to same account"})
        return
    }
	
	Account, err := a.db.GetAccountById(c, fromAccountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if userID != Account.UserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Account doesn't belong to the user"})
		return
	}
	if Account.Balance - req.Amount < 0{
		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient funds"})
		return
	}
	transferID := uuid.New()
	res,err := a.store.TransferTx(c,database.TransferTxParams{
		ID: transferID,
		FromAccountID: fromAccountID,
		ToAccountID: toAccountID,
		Amount: req.Amount,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, transferResponse{
		Id:         res.Transfer.ID.String(),
		FromAccID:  res.Transfer.FromAccID.String(),
		ToAccID:    res.Transfer.ToAccID.String(),
		Amount:     res.Transfer.Amount,
		Created_at: res.Transfer.CreatedAt.Format(http.TimeFormat),
	})
}
