package auth

import (
	"errors"
	"net/http"
	"strings"
)

func getTokenOrApiKey(headers http.Header, prefix string) (string, error) {
	const (
		header = "Authorization"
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

func GetBearerToken(headers http.Header) (string, error) {
	const prefix = "Bearer "
	return getTokenOrApiKey(headers, prefix)
}

func GetApiKey(headers http.Header) (string, error) {
	const prefix = "ApiKey "
	return getTokenOrApiKey(headers, prefix)
}
