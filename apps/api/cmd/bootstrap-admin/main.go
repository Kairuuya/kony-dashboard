package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"kony-dashboard/apps/api/db"
	"kony-dashboard/apps/api/internal/auth"
	"kony-dashboard/apps/api/internal/platform/config"
	"kony-dashboard/apps/api/internal/platform/database"
	"kony-dashboard/apps/api/internal/platform/database/sqlcgen"
)

func main() {
	email := flag.String("email", "", "Administrator email (required)")
	username := flag.String("username", "", "Optional administrator username")
	displayName := flag.String("name", "System Administrator", "Display name")
	password := flag.String("password", "", "Initial local password (optional if using Google OAuth only)")
	flag.Parse()

	cleanEmail := strings.ToLower(strings.TrimSpace(*email))
	if cleanEmail == "" {
		fmt.Fprintln(os.Stderr, "error: -email is required")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect database: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := db.MigrateUp(ctx, pool); err != nil {
		fmt.Fprintf(os.Stderr, "apply migrations: %v\n", err)
		os.Exit(1)
	}

	queries := sqlcgen.New(pool)
	if existing, err := queries.GetUserByEmail(ctx, cleanEmail); err == nil {
		fmt.Printf("admin user already exists: id=%s email=%s role=%s\n", existing.ID, existing.Email, existing.Role)
		return
	} else if !errors.Is(err, pgx.ErrNoRows) {
		fmt.Fprintf(os.Stderr, "check existing user: %v\n", err)
		os.Exit(1)
	}

	var passwordHash *string
	if strings.TrimSpace(*password) != "" {
		hashed, err := auth.HashPassword(*password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "hash password: %v\n", err)
			os.Exit(1)
		}
		passwordHash = &hashed
	}

	var uname *string
	if trimmed := strings.TrimSpace(*username); trimmed != "" {
		uname = &trimmed
	}

	created, err := queries.CreateUser(ctx, sqlcgen.CreateUserParams{
		ID:           uuid.New(),
		Email:        cleanEmail,
		Username:     uname,
		DisplayName:  strings.TrimSpace(*displayName),
		PasswordHash: passwordHash,
		Role:         string(auth.RoleAdmin),
		IsActive:     true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "create admin user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("created admin user: id=%s email=%s role=%s\n", created.ID, created.Email, created.Role)
}
