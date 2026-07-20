package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewDB() (*pgxpool.Pool, error) {

	db, err := pgxpool.New(
		context.Background(),
		"postgres://admin:1234@localhost:5432/backendLogin",
	)

	if err != nil {
		return nil, err
	}

	err = db.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	fmt.Println("Database Connected")

	return db, nil
}
