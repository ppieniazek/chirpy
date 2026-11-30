package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

type TokenType string

const (
	TokenTypeAccess TokenType = "chirpy-access"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	now := time.Now().UTC()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    string(TokenTypeAccess),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
		Subject:   userID.String(),
	})
	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.Nil(), err
	}

	userID, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.Nil(), err
	}

	issuer, err := token.Claims.GetIssuer()
	if issuer != string(TokenTypeAccess) {
		return uuid.Nil(), errors.New("invalid issuer")
	}
	return uuid.Parse(userID)
}

func GetBearerToken(headers http.Header) (string, error) {
	const (
		header = "Authorization"
		prefix = "Bearer "
	)
	authHeader := headers.Get(header)
	if authHeader == "" {
		return "", errors.New("Authorization header is missing")
	}
	if !strings.HasPrefix(authHeader, prefix) {
		return "", errors.New("Invalid authorization header")
	}

	tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	if tokenString == "" {
		return "", errors.New("Empty token")
	}
	if len(strings.Fields(tokenString)) > 1 {
		return "", errors.New("Invalid token string")
	}
	return tokenString, nil
}
