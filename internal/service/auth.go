package service

import (
	"crud-auth-go/internal/models"
	"crud-auth-go/internal/repository"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Auth struct {
	userRepo *repository.UserRepo
}

func NewAuthService(repo *repository.UserRepo) *Auth {
	return &Auth{
		userRepo: repo,
	}
}

func (am *Auth) SignUp(req models.User) error {
	err := am.userRepo.SaveUser(req)
	if err != nil {
		log.Printf(err.Error())
		return err
	}
	return nil
}

var SecretKey = []byte("my-secret-key")

func (am *Auth) LoginJWT(req models.LoginRequest) (string, error) {
	claimsMap := jwt.MapClaims{
		"email": req.Email,
		"role":  req.Role,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claimsMap)
	tokenstr, err := token.SignedString(SecretKey)
	if err != nil {
		log.Printf("Error in creating token")
		return "", err
	}
	return tokenstr, nil
}
