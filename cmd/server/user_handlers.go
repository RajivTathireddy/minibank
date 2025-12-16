package main

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/RajivTathireddy/minibank/internal/auth"
	"github.com/RajivTathireddy/minibank/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"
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
	hash, err := auth.GetHash(createRequest.Password)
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

func (a *App) handlerGetUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	userId, err := uuid.Parse(id)
	if id == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	user, err := a.db.GetUserById(c, userId)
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
	Email    string `binding:"required,email" json:"email"`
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
	err = auth.Compare(loginRequest.Password, user.Hash)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	accessToken, err := auth.MakeJWT(
		user.ID,
		a.secret,
		time.Hour,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_, err = a.db.CreateRefreshToken(c, database.CreateRefreshTokenParams{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().UTC().Add(time.Hour * 24 * 60),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response := struct {
		User         userResponse
		Token        string
		RefreshToken string
	}{User: userResponse{
		Id:         user.ID.String(),
		Name:       user.Name,
		Email:      user.Email,
		Created_at: user.CreatedAt.Format(http.TimeFormat)},
		Token:        accessToken,
		RefreshToken: refreshToken,
	}
	c.JSON(http.StatusOK, response)
}

func (a *App) handlerDeleteUser(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	userId, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	rows, err := a.db.DeleteUserbyID(c, userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "unble to delete user"})
		return
	}
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
