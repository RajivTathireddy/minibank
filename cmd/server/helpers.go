package main

import (
	"errors"
	"net/http"

	"github.com/RajivTathireddy/minibank/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (a *App) validateUserCookie(targetUserID uuid.UUID, c *gin.Context) (int, error) {
	tokenString, err := c.Cookie("access_token")
	if err != nil || tokenString == "" {
		return http.StatusUnauthorized, errors.New("missing access token")
	}

	requesterID, err := auth.ValidateJWT(tokenString, a.secret)
	if err != nil {
		return http.StatusUnauthorized, errors.New("invalid or expired access token")
	}

	if targetUserID != requesterID {
		return http.StatusForbidden, errors.New("you do not have permission to delete this user")
	}
	return http.StatusOK, nil
}
