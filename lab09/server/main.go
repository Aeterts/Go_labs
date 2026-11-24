package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"lab09/serverapp"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	db, err := sql.Open("pgx", serverapp.DatabaseDSN)

	if err != nil {
		return err
	}

	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("не удалось подключиться к PostgreSQL: %w", err)
	}

	if _, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS users "+serverapp.UserTable); err != nil {
		return fmt.Errorf("не удалось подготовить таблицу users: %w", err)
	}

	server := &http.Server{
		Addr:              "127.0.0.1:8001",
		Handler:           serverapp.NewMux(db),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Сервер запущен на http://127.0.0.1:8001")

	return server.ListenAndServe()
}
