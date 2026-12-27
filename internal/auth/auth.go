package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func CheckPasswordHash(password, hashedPassword string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return false, err
	}
	return true, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expirationTime time.Duration) (string, error) {
	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"issuer":    "chirpy-access",
		"IssuedAt":  time.Now().Unix(),
		"ExpiresAt": time.Now().Add(expirationTime).Unix(),
		"Subject":   userID.String(),
	})

	token, err := claims.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}

	return token, nil
}

func ValidateJWT(tokenString string, tokenSecret string) (uuid.UUID, error) {

	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}
	idString, err := (token.Claims.GetSubject())
	if err != nil {
		return uuid.UUID{}, err
	}

	id, err := uuid.Parse(idString)
	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}
