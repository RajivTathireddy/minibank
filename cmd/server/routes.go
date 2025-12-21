package main

import (
	"github.com/gin-gonic/gin"
)

func (a *App) routes() *gin.Engine {
	router := gin.Default()
	router.POST("/api/login", a.handlerUserLogin)
	router.POST("/api/users", a.handlerCreateUser)
	router.POST("/api/refresh", a.handlerRefresh)
	protected := router.Group("/")
	protected.Use(a.AuthMiddleware())
	{
		protected.POST("api/revoke", a.handlerRevoke)

		protected.GET("/api/users/:id", a.handlerGetUser)
		protected.DELETE("/api/users/:id", a.handlerDeleteUser)

		protected.POST("/api/accounts", a.handlerCreateAccount)
		protected.GET("/api/accounts/:id", a.handlerGetAccount)
		protected.GET("/api/accounts", a.handlerGetAccounts)
		protected.DELETE("/api/accounts/:id", a.handlerDeleteAccount)
		protected.POST("/api/accounts/:id/balance", a.handlerUpdateAccountBalance)

		protected.GET("/api/transfers/:id", a.handlerGetTransfer)
		protected.GET("/api/transfers", a.handlerGetTransfers)
		protected.POST("/api/transfers", a.handlerCreateTransfer)
	}
	return router
}
