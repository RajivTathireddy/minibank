package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RajivTathireddy/minibank/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type App struct {
	router *gin.Engine
	db     *database.Queries
	store  *database.Store
	secret string
}

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("error loading .env")
	}
	dbPath := os.Getenv("DB_URL")
	if dbPath == "" {
		log.Fatal("unable to get db url")
	}
	secret := os.Getenv("JWT_SECRET")
	if dbPath == "" {
		log.Fatal("unable to get db url")
	}
	app := App{}
	app.secret = secret
	db, err := sql.Open("postgres", dbPath)
	if err != nil {
		log.Fatal("unable to connect to database")
	}
	app.db = database.New(db)
	app.store = database.NewStore(db)
	app.router = app.routes()
	srv := &http.Server{
		Addr:    ":8080",
		Handler: app.router.Handler(),
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutdown Server ...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("Server Shutdown:", err)
	}
	log.Println("Shutdown complete")
}
