package main

import (
	"go-auth/internal/auth"
	"go-auth/internal/config"
	"go-auth/internal/database"
	"go-auth/internal/router"
	"go-auth/internal/todo"
	"go-auth/internal/user"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("postgresql database connected successfully")

	defer db.Close()

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(userService, cfg, authRepo)
	authHandler := auth.NewHandler(authService)

	todoRepo := todo.NewRepository(db)
	todoService := todo.NewService(todoRepo)
	todoHandler := todo.NewHandler(todoService)

	r := router.New(cfg, authHandler, todoHandler)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	log.Println("server running on port", cfg.Port)
	log.Fatal(server.ListenAndServe())

}
