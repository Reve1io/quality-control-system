package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(secret []byte, issuer, userID, username, role string, ttl time.Duration) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("secret is empty")
	}

	switch {
	case issuer == "":
		return "", fmt.Errorf("issuer is empty")
	case userID == "":
		return "", fmt.Errorf("userID is empty")
	case username == "":
		return "", fmt.Errorf("username is empty")
	case role == "":
		return "", fmt.Errorf("role is empty")
	}

	if ttl <= 0 {
		return "", errors.New("ttl is less than or equal to zero")
	}

	start := time.Now()

	claims := Claims{
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    issuer,
			ExpiresAt: jwt.NewNumericDate(start.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(start),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString(secret)
	if err != nil {
		return "", fmt.Errorf("failed generate token with error = %w", err)
	}

	return ss, nil
}

func ParseToken(secret []byte, tokenString, expectedIssuer string) (*Claims, error) {
	if len(secret) == 0 {
		return nil, errors.New("secret is empty")
	}

	if tokenString == "" {
		return nil, errors.New("token is empty")
	}

	if expectedIssuer == "" {
		return nil, errors.New("issuer is empty")
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(expectedIssuer),
	)

	if err != nil {
		return nil, fmt.Errorf("failed parse jwt token with error: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("token is invalid")
	}

	switch {
	case claims.Subject == "":
		return nil, errors.New("subject is empty")
	case claims.Username == "":
		return nil, errors.New("username is empty")
	case claims.Role == "":
		return nil, errors.New("role is empty")
	}

	return claims, nil
}
