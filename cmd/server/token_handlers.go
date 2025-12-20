package main

import (
	"net/http"
	"time"

	"github.com/RajivTathireddy/minibank/internal/auth"
	"github.com/gin-gonic/gin"
)

func (a *App) handlerRefresh(c *gin.Context) {
	refreshToken, err := auth.GetBearerToken(c.Request.Header)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := a.db.GetUserFromRefreshToken(c, refreshToken)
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
	c.SetCookieData(&http.Cookie{
      Name:   "access_token",
      Value:  accessToken,
      Path:   "/",
      Domain:   "localhost",
      Expires:  time.Now().Add(1 * time.Hour),
      MaxAge:   3600,
      Secure:   true,
      HttpOnly: true,
      SameSite: http.SameSiteLaxMode,
    })
	c.Status(http.StatusOK)
}

func (a *App) handlerRevoke(c *gin.Context) {
	refreshToken, err := auth.GetBearerToken(c.Request.Header)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err = a.db.RevokeRefreshToken(c, refreshToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
        Name:     "access_token",
        Value:    "",  
        Path:     "/",
        MaxAge:   -1,  
        HttpOnly: true,
    })
	c.Status(http.StatusNoContent)
}
