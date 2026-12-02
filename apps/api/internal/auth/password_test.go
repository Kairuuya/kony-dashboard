package auth

import (
	"strings"
	"testing"
)

func TestPasswordHashing(t *testing.T) {
	password := "FactorySecure#2026"

	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword second call failed: %v", err)
	}

	if hash1 == hash2 {
		t.Fatal("expected distinct salts to produce different hashes")
	}
	if strings.Contains(hash1, password) {
		t.Fatal("encoded hash must not contain plaintext password")
	}

	ok, err := VerifyPassword(hash1, password)
	if err != nil || !ok {
		t.Fatalf("expected valid password verification, ok=%v err=%v", ok, err)
	}

	ok, err = VerifyPassword(hash1, "WrongPassword#2026")
	if err != nil {
		t.Fatalf("unexpected error on wrong password: %v", err)
	}
	if ok {
		t.Fatal("expected wrong password to fail verification")
	}
}

func TestPasswordMinimumLength(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("expected error for short password")
	}
}
