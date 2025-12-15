package main

import (
	"database/sql"
	"errors"
	"github.com/RajivTathireddy/minibank/internal/database"
	"github.com/RajivTathireddy/minibank/internal/hashing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"net/http"
)

type createUserRequest struct {
	Name     string `binding:"required" json:"name"`
	Email    string `binding:"required,email" json:"email"`
	Password string `binding:"required" json:"password"`
}

type userResponse struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Created_at string `json:"created_at"`
}

func (a *App) handlerCreateUser(c *gin.Context) {
	var createRequest createUserRequest
	id := uuid.New()
	if err := c.ShouldBindJSON(&createRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, err := hashing.GetHash(createRequest.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	user, err := a.db.CreateUser(c.Request.Context(), database.CreateUserParams{ID: id, Name: createRequest.Name, Email: createRequest.Email, Hash: hash})
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "Email taken, choose another"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, userResponse{Id: user.ID.String(), Name: user.Name, Email: user.Email, Created_at: user.CreatedAt.Format(http.TimeFormat)})
}

type getUserRequest struct {
	Email string `binding:"required,email" json:"email"`
}

func (a *App) handlerGetUser(c *gin.Context) {
	var getRequest getUserRequest
	if err := c.ShouldBindJSON(&getRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := a.db.GetUserbyEmail(c, getRequest.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, userResponse{Id: user.ID.String(), Name: user.Name, Email: user.Email, Created_at: user.CreatedAt.Format(http.TimeFormat)})
}

type loginRequest struct {
	Email string `binding:"required,email" json:"email"`
	Password string `binding:"required" json:"password"`
}

func (a *App) handlerUserLogin(c *gin.Context) {
	var loginRequest loginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := a.db.GetUserbyEmail(c, loginRequest.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	err = hashing.Compare(loginRequest.Password,user.Hash)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"msg":"login successful"})
}

func (a *App) handlerDeleteUser(c *gin.Context) {
	var getRequest getUserRequest
	if err := c.ShouldBindJSON(&getRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := a.db.GetUserbyEmail(c, getRequest.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	err = a.db.DeleteUserbyEmail(c,user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unble to delete user"})
		return
	}
	c.JSON(http.StatusNoContent,gin.H{} )
}
