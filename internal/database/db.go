package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func NewDB() (*pgx.Conn, error) {

	conn, err := pgx.Connect(
		context.Background(),
		"postgres://admin:1234@localhost:5432/backendLogin",
	)

	if err != nil {
		return nil, err
	}

	fmt.Println("Database Connected")

	return conn, nil
}
