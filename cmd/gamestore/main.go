package main

import (
	"context"
	"fmt"
	"gamestore/internal/adapters/cli"
	"gamestore/internal/adapters/postgres"
	"gamestore/internal/usecase"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	dsn := os.Getenv("dsn")
	if dsn == "" {
		log.Fatal("Error: DSN not founnd in environment variables")
	}

	db, err := postgres.NewDB(dsn)
	if err != nil {
		fmt.Println("DB Error: ", err)
		os.Exit(1)
	}

	log.Println("Database connected successfully")

	userRepo := &postgres.UserRepo{DB: db}
	catRepo := &postgres.CategoryRepo{DB: db}
	gameRepo := &postgres.GameRepo{DB: db}
	orderRepo := &postgres.OrderRepo{DB: db}
	itemRepo := &postgres.OrderItemRepo{DB: db}
	payRepo := &postgres.PaymentRepo{DB: db}

	userSvc := &usecase.UserService{Users: userRepo}
	catSvc := &usecase.CategoryService{Categories: catRepo}
	gameSvc := &usecase.GameService{Games: gameRepo}
	orderSvc := &usecase.OrderService{
		DB:         db.Conn,
		Orders:     orderRepo,
		OrderItems: itemRepo,
		Games:      gameRepo,
		Payments:   payRepo,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := db.Conn.PingContext(ctx); err != nil {
		fmt.Println("Ping Failed: ", err)
		os.Exit(1)
	}

	app := &cli.AppCLI{
		UserSvc:  userSvc,
		CatSvc:   catSvc,
		GameSvc:  gameSvc,
		OrderSvc: orderSvc,
	}

	app.Run()
}
