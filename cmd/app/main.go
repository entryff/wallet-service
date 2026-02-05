package main

import (
	"context"
	"fmt"
	"homework/internal/handler"
	"homework/internal/repository"
	"homework/internal/service"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load("config.env")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewWalletRepo(db)
	svc := service.NewWalletService(repo)
	h := handler.NewHandler(svc, repo)

	log.Println("Server started :8080")
	http.ListenAndServe(":8080", h.Routes())
}
