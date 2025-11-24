package utils

import (
	"time"

	"errors"

	"github.com/golang-jwt/jwt/v5"
)

const JwtSecretKey = "your_secret_key"

func GenerateToken(email string, userId int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":  email,
		"userID": userId,
		"exp":    time.Now().Add(time.Hour * 2).Unix(),
	})
	return token.SignedString([]byte(JwtSecretKey))
}
func ValidateToken(tokenString string) (int64, error) {
	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenMalformed
		}
		return []byte(JwtSecretKey), nil
	})
	if err != nil || !parsedToken.Valid {
		return 0, errors.New("invalid or expired token")
	}

	// Extract claims
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid token claims")
	}

	// Safely extract userId from claims
	userIDFloat, ok := claims["userId"].(float64)
	if !ok {
		return 0, errors.New("userId not found in token claims")
	}

	return int64(userIDFloat), nil
}
