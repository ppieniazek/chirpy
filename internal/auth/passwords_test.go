package auth

import "testing"

func TestHashPassword(t *testing.T) {
	password := "example-password"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == "" {
		t.Fatal("expected a non-empty hash")
	}
	if hash == password {
		t.Fatal("hash should not equal the plain password")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	hash, _ := HashPassword("correct")

	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"correct password", "correct", true},
		{"wrong password", "wrong", false},
		{"empty password", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CheckPasswordHash(tt.password, hash)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckPasswordHashInvalid(t *testing.T) {
	_, err := CheckPasswordHash("correct", "not-a-real-hash")
	if err == nil {
		t.Error("expected error for malformed hash")
	}
}
