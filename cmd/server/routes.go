package main

import (
	"github.com/gin-gonic/gin"
)

func (a *App) routes() *gin.Engine {
	router := gin.Default()
	router.POST("/api/users", a.handlerCreateUser)
	router.GET("/api/users/:id", a.handlerGetUser)
	router.POST("/api/login", a.handlerUserLogin)
	router.DELETE("/api/users/:id", a.handlerDeleteUser)

	router.POST("api/revoke", a.handlerRevoke)
	router.POST("api/refresh", a.handlerRefresh)
	return router
}
