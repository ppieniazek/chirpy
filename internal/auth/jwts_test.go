package auth

import (
	"net/http"
	"testing"
	"time"
	"uuid"
)

func TestValidateJWT(t *testing.T) {
	originalID := uuid.NewV7()
	secret := "secret"
	token, err := MakeJWT(originalID, secret, time.Minute*2)
	if err != nil {
		t.Fatalf("Couldn't make jwt: %v", err)
	}
	validatedID, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("Couldn't validate jwt: %v", err)
	}
	if originalID != validatedID {
		t.Fatal("UUID mismatch!")
	}

	if _, err = ValidateJWT(token, "wrong"); err == nil {
		t.Fatal("Token should not validate!")
	}

	expiredToken, err := MakeJWT(originalID, secret, -time.Second)
	if err != nil {
		t.Fatalf("Couldn't make jwt: %v", err)
	}
	if _, err = ValidateJWT(expiredToken, secret); err == nil {
		t.Fatal("Token should be expired!")
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
		wantErr bool
	}{
		{"empty header", http.Header{}, "", true},
		{"valid header", http.Header{"Authorization": {"Bearer sometokenstring"}}, "sometokenstring", false},
		{"invalid header", http.Header{"Authorization": {"invalidprefix tokenstring bla bla"}}, "", true},
		{"no space header", http.Header{"Authorization": {"Bearersometokenstring"}}, "", true},
		{"whitespace in token", http.Header{"Authorization": {"Bearer some badtoken\thaha"}}, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetBearerToken(tt.headers)
			if (err != nil) != tt.wantErr {
				t.Fatalf("GetBearerToken(%v) error = %v, wantErr %v", tt.headers, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("GetBearerToken(%v) = %q, want %q", tt.headers, got, tt.want)
			}
		})
	}
}
