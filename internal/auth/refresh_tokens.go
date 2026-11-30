package auth

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

const (
	AccessTokenExpiration  time.Duration = time.Hour
	RefreshTokenExpiration               = time.Hour * 24 * 60
)

func MakeRefreshToken() string {
	key := make([]byte, 32)
	rand.Read(key)
	return hex.EncodeToString(key)
}
