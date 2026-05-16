package config

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDb() (*pgxpool.Pool, error) {

	pool, err := pgxpool.New(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		log.Printf("Unable to connect to database: %v\n", err)
		return nil, err
	}
	defer pool.Close()
	return pool, nil

}
