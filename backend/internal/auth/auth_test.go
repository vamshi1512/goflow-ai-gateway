package auth

import (
	"testing"
	"time"
)

func TestPasswordHashing(t *testing.T) {
	password := "my-secret-password-123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Failed to hash password: %v", err)
	}

	if hash == password {
		t.Fatal("Hashed password matches plaintext password")
	}

	if !CheckPassword(password, hash) {
		t.Fatal("CheckPassword returned false for correct password")
	}

	if CheckPassword("wrong-password", hash) {
		t.Fatal("CheckPassword returned true for incorrect password")
	}
}

func TestJWTTokenLifecycle(t *testing.T) {
	secret := "test-secret-key-at-least-32-chars-long"
	expiration := 1 * time.Hour
	manager := NewJWTManager(secret, expiration)

	userID := "user-123-uuid"
	email := "user@example.com"

	token, err := manager.Generate(userID, email)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	claims, err := manager.Validate(token)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("UserID = %s, want %s", claims.UserID, userID)
	}

	if claims.Email != email {
		t.Errorf("Email = %s, want %s", claims.Email, email)
	}
}

func TestExpiredJWT(t *testing.T) {
	secret := "test-secret-key-at-least-32-chars-long"
	expiration := -1 * time.Second // already expired
	manager := NewJWTManager(secret, expiration)

	token, err := manager.Generate("user-123", "user@example.com")
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	_, err = manager.Validate(token)
	if err == nil {
		t.Fatal("Validation succeeded for expired token")
	}
}
