package auth

import (
	"testing"
	"time"
)

func TestJWTGenerateAndParse(t *testing.T) {
	m := NewJWTManager("secret", time.Hour)

	token, err := m.GenerateAccess("user-1", "admin")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	claims, err := m.ParseAccess(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.Subject != "user-1" {
		t.Errorf("subject = %q, want user-1", claims.Subject)
	}
	if claims.Role != "admin" {
		t.Errorf("role = %q, want admin", claims.Role)
	}
}

func TestJWTExpired(t *testing.T) {
	m := NewJWTManager("secret", -time.Hour) // токен сразу просрочен
	token, err := m.GenerateAccess("u", "user")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err := m.ParseAccess(token); err == nil {
		t.Fatal("expected error for expired token, got nil")
	}
}

func TestJWTWrongSecret(t *testing.T) {
	issuer := NewJWTManager("secret-a", time.Hour)
	verifier := NewJWTManager("secret-b", time.Hour)

	token, _ := issuer.GenerateAccess("u", "user")
	if _, err := verifier.ParseAccess(token); err == nil {
		t.Fatal("expected error for wrong secret, got nil")
	}
}

func TestJWTGarbageToken(t *testing.T) {
	m := NewJWTManager("secret", time.Hour)
	if _, err := m.ParseAccess("not-a-jwt"); err == nil {
		t.Fatal("expected error for garbage token, got nil")
	}
}
