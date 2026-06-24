package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestHashTokenDeterministicAndCorrect(t *testing.T) {
	sum := sha256.Sum256([]byte("token-value"))
	want := hex.EncodeToString(sum[:])

	if got := HashToken("token-value"); got != want {
		t.Errorf("HashToken = %q, want %q", got, want)
	}
	if HashToken("a") == HashToken("b") {
		t.Error("different inputs must produce different hashes")
	}
}

func TestGenerateOpaqueToken(t *testing.T) {
	a, err := GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(a) != 64 { // 32 байта в hex
		t.Errorf("token length = %d, want 64", len(a))
	}
	if _, err := hex.DecodeString(a); err != nil {
		t.Errorf("token is not valid hex: %v", err)
	}

	b, _ := GenerateOpaqueToken()
	if a == b {
		t.Error("two generated tokens must differ")
	}
}
