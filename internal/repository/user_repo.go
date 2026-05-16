package repository

import (
	"context"
	"crud-auth-go/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	DB *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		DB: pool,
	}
}

func (us *UserRepo) SaveUser(req models.User) error {
	query := `
		INSERT INTO users
		(name, email, password, role)
		VALUES ($1, $2, $3, $4)
	`
	_, err := us.DB.Exec(
		context.Background(),
		query,
		req.Name,
		req.Email,
		req.Password,
		req.Role,
	)
	if err != nil {
		return err
	}
	return nil
}
