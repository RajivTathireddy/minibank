package main

import (
	"github.com/gin-gonic/gin"
)

func (a *App) routes() *gin.Engine {
	router := gin.Default()
	router.POST("/users", a.handlerCreateUser)
	router.GET("/users", a.handlerGetUser)
	router.POST("/login", a.handlerUserLogin)
	router.DELETE("/users", a.handlerDeleteUser)
	return router
}
