package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lingga/fnb-ordering-service/internal/commons"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func OpenFromEnv() (*sql.DB, func(), error) {
	user, err := commons.GetEnv("POSTGRES_USER")
	if err != nil {
		return nil, nil, err
	}
	pass, err := commons.GetEnv("POSTGRES_PASSWORD")
	if err != nil {
		return nil, nil, err
	}
	host := commons.GetEnvDefault("POSTGRES_HOST", "localhost")
	port := commons.GetEnvDefault("POSTGRES_PORT", "5432")
	name, err := commons.GetEnv("POSTGRES_DB")
	if err != nil {
		return nil, nil, err
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, name)

	database, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("open db: %w", err)
	}

	database.SetMaxOpenConns(commons.GetEnvInt("POSTGRES_MAX_OPEN_CONNS", 25))
	database.SetMaxIdleConns(commons.GetEnvInt("POSTGRES_MAX_IDLE_CONNS", 5))
	database.SetConnMaxLifetime(5 * time.Minute)
	database.SetConnMaxIdleTime(2 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := database.PingContext(ctx); err != nil {
		_ = database.Close()
		return nil, nil, fmt.Errorf("ping db: %w", err)
	}

	close := func() { _ = database.Close() }
	return database, close, nil
}
