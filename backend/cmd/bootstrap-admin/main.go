package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/uniswap-ethiopia/backend/internal/database"
	"github.com/uniswap-ethiopia/backend/internal/platform/security"
	"golang.org/x/term"
)

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load environment: %w", err)
	}

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Initial administrator email: ")
	emailInput, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read email: %w", err)
	}
	email := strings.ToLower(strings.TrimSpace(emailInput))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 255 {
		return errors.New("a valid administrator email is required")
	}

	fmt.Print("New administrator password (hidden): ")
	passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	defer clear(passwordBytes)

	fmt.Print("Confirm administrator password (hidden): ")
	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		clear(confirmation)
		return fmt.Errorf("confirm password: %w", err)
	}
	defer clear(confirmation)

	if !bytes.Equal(passwordBytes, confirmation) {
		return errors.New("passwords do not match")
	}
	clear(confirmation)

	passwordHash, err := security.HashPassword(string(passwordBytes))
	clear(passwordBytes)
	if err != nil {
		return fmt.Errorf("validate or hash administrator password: %w", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is missing")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := database.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin bootstrap transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(741852963)"); err != nil {
		return fmt.Errorf("lock admin bootstrap: %w", err)
	}

	var count int
	if err = tx.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE role = 'SYSTEM_ADMIN'").Scan(&count); err != nil {
		return fmt.Errorf("check existing administrators: %w", err)
	}
	if count != 0 {
		return errors.New("bootstrap refused: a SYSTEM_ADMIN account already exists")
	}

	var userID string
	err = tx.QueryRow(ctx, `
        INSERT INTO users (role, email, password_hash)
        VALUES ('SYSTEM_ADMIN', $1, $2)
        RETURNING id
    `, email, passwordHash).Scan(&userID)
	if err != nil {
		return fmt.Errorf("create administrator: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit administrator creation: %w", err)
	}

	fmt.Printf("Initial SYSTEM_ADMIN created successfully. User ID: %s\n", userID)
	fmt.Printf("Administrator email: %s\n", email)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Admin bootstrap failed:", err)
		os.Exit(1)
	}
}
