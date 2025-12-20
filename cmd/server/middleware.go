package main

import (
	"net/http"

	"github.com/RajivTathireddy/minibank/internal/auth"
	"github.com/gin-gonic/gin"
)

func (a *App) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("access_token")
		if err != nil || tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentication cookie missing"})
			return
		}
		userID, err := auth.ValidateJWT(tokenString, a.secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}
		c.Set("userID", userID)
		c.Next()
	}
}
