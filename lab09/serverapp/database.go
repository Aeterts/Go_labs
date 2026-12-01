package serverapp

import (
	"context"
	"database/sql"
	"fmt"
)

func PrepareTables(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	)`); err != nil {
		return fmt.Errorf("не удалось подготовить таблицу users: %w", err)
	}

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS user_accounts (
		user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("не удалось подготовить таблицу user_accounts: %w", err)
	}

	return nil
}
