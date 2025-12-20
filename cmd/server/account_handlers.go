package main

import (
	"database/sql"
	"net/http"

	"github.com/RajivTathireddy/minibank/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type accountResponse struct {
	Id         string `json:"id"`
	UserId     string `json:"user_id"`
	Balance    int64  `json:"balance"`
	Created_at string `json:"created_at"`
}

func (a *App) handlerCreateAccount(c *gin.Context) {
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in context"})
		return
	}
	userID := userIDInterface.(uuid.UUID)
	accountId := uuid.New()
	account, err := a.db.CreateAccount(c, database.CreateAccountParams{ID: accountId, UserID: userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, accountResponse{Id: accountId.String(), UserId: userID.String(), Balance: account.Balance, Created_at: account.CreatedAt.Format(http.TimeFormat)})
}

func (a *App) handlerGetAccounts(c *gin.Context) {
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in context"})
		return
	}
	userID := userIDInterface.(uuid.UUID)
	accounts, err := a.db.GetAccountsByUserId(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var responses []accountResponse
	for _, acc := range accounts {
		responses = append(responses, accountResponse{
			Id:         acc.ID.String(),
			UserId:     acc.UserID.String(),
			Balance:    acc.Balance,
			Created_at: acc.CreatedAt.Format(http.TimeFormat),
		})
	}
	if responses == nil {
		responses = []accountResponse{}
	}

	c.JSON(http.StatusOK, responses)
}

func (a *App) handlerGetAccount(c *gin.Context) {
	id := c.Param("id")
	accountID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID format"})
		return
	}
	userIDInterface, _ := c.Get("userID")
	requesterID := userIDInterface.(uuid.UUID)
	account, err := a.db.GetAccountById(c, accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch account"})
		return
	}
	if account.UserID != requesterID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to view this account"})
		return
	}

	c.JSON(http.StatusOK, accountResponse{
		Id:         account.ID.String(),
		UserId:     account.UserID.String(),
		Balance:    account.Balance,
		Created_at: account.CreatedAt.Format(http.TimeFormat),
	})
}

func (a *App) handlerDeleteAccount(c *gin.Context) {
	id := c.Param("id")
	accountID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID format"})
		return
	}
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in context"})
		return
	}
	requesterID := userIDInterface.(uuid.UUID)
	account, err := a.db.GetAccountById(c, accountID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch account or account does not exist"})
		return
	}
	if account.UserID != requesterID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You do not have permission to delete this account"})
		return
	}
	rows, err := a.db.DeleteAccountbyID(c, accountID)
	if err != nil || rows == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}
	c.Status(http.StatusNoContent)
}

type updateBalanceRequest struct {
    Amount int64 `json:"amount" binding:"required"`
}

func (a *App) handlerUpdateAccountBalance(c *gin.Context) {
	// 1. Parse Input (ID and Amount)
	id := c.Param("id")
	accountID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID format"})
		return
	}

	var req updateBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID not found in context"})
		return
	}
	requesterID := userIDInterface.(uuid.UUID)

	updatedAccount, err := a.db.UpdateAccountBalance(c, database.UpdateAccountBalanceParams{
        Balance: req.Amount,
        ID: accountID,
        UserID: requesterID,
    })

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Account not found or access denied"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction failed"})
		}
		return
	}
	c.JSON(http.StatusOK, accountResponse{
		Id:         updatedAccount.ID.String(),
		UserId:     updatedAccount.UserID.String(),
		Balance:    updatedAccount.Balance,
		Created_at: updatedAccount.CreatedAt.Format(http.TimeFormat),
	})
}
