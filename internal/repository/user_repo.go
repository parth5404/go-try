package repository

import (
	"context"
	"crud-auth-go/internal/models"

	"github.com/jackc/pgx/v5"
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

func (us *UserRepo) SaveUser(ctx context.Context, req models.User) error {
	query := `
		INSERT INTO users
		(name, email, password, role)
		VALUES ($1, $2, $3, $4)
	`
	_, err := us.DB.Exec(
		ctx,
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
func (us *UserRepo) Check(ctx context.Context, req models.LoginRequest) error {
	query := `
		SELECT email
		FROM users
		WHERE email = $1
	`
	err := us.DB.QueryRow(ctx, query, req.Email).Scan(req.Email)
	if err != nil {
		if err == pgx.ErrNoRows {
			return err
		}
	}
	return nil
}
