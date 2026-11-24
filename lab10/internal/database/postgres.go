package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const databaseDSN = "postgres://postgres:postgres@127.0.0.1:5432/lab08b?sslmode=disable"

func Open() (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseDSN)

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS users (id SERIAL PRIMARY KEY, name TEXT NOT NULL, age INTEGER NOT NULL)"); err != nil {
		db.Close()

		return nil, fmt.Errorf("не удалось подготовить таблицу users: %w", err)
	}

	return db, nil
}
