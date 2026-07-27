package security

import (
	"strings"
	"testing"
)

// --- TestHashPassword ---

func TestHashPassword_Success(t *testing.T) {
	hash, err := HashPassword("password123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	// Hash bcrypt selalu diawali "$2a$" atau "$2b$"
	if !strings.HasPrefix(hash, "$2a$") && !strings.HasPrefix(hash, "$2b$") {
		t.Errorf("expected bcrypt hash prefix, got %q", hash[:4])
	}
}

func TestHashPassword_EmptyPassword(t *testing.T) {
	_, err := HashPassword("")
	if err == nil {
		t.Fatal("expected error for empty password")
	}
}

func TestHashPassword_DifferentHashesForSamePassword(t *testing.T) {
	// Bcrypt menghasilkan salt yang berbeda setiap kali,
	// jadi hash harus berbeda meskipun password sama.
	hash1, _ := HashPassword("same-password")
	hash2, _ := HashPassword("same-password")
	if hash1 == hash2 {
		t.Error("expected different hashes for same password due to random salt")
	}
}

func TestHashPassword_LongPassword(t *testing.T) {
	// Defense layer: HashPassword harus menolak password > MaxPasswordBytes
	// meskipun caller lupa validasi di layer atasnya.
	longPassword := strings.Repeat("a", MaxPasswordBytes+50)
	_, err := HashPassword(longPassword)
	if err == nil {
		t.Fatal("expected error for password exceeding MaxPasswordBytes")
	}
}

func TestHashPassword_BoundaryMaxPlusOne(t *testing.T) {
	// Tepat 1 byte di atas batas harus ditolak
	password := strings.Repeat("a", MaxPasswordBytes+1)
	_, err := HashPassword(password)
	if err == nil {
		t.Fatalf("expected error for %d-byte password", MaxPasswordBytes+1)
	}
}

func TestHashPassword_ExactlyMaxLength(t *testing.T) {
	// Password tepat MaxPasswordBytes seharusnya berhasil
	maxPassword := strings.Repeat("a", MaxPasswordBytes)
	hash, err := HashPassword(maxPassword)
	if err != nil {
		t.Fatalf("expected no error for %d-byte password, got %v", MaxPasswordBytes, err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
}

// --- TestCheckPassword ---

func TestCheckPassword_CorrectPassword(t *testing.T) {
	password := "mysecretpassword"
	hash, _ := HashPassword(password)

	if !CheckPassword(password, hash) {
		t.Error("expected CheckPassword to return true for correct password")
	}
}

func TestCheckPassword_WrongPassword(t *testing.T) {
	hash, _ := HashPassword("correct-password")

	if CheckPassword("wrong-password", hash) {
		t.Error("expected CheckPassword to return false for wrong password")
	}
}

func TestCheckPassword_EmptyPassword(t *testing.T) {
	hash, _ := HashPassword("somepassword")

	if CheckPassword("", hash) {
		t.Error("expected CheckPassword to return false for empty password")
	}
}

func TestCheckPassword_EmptyHash(t *testing.T) {
	if CheckPassword("somepassword", "") {
		t.Error("expected CheckPassword to return false for empty hash")
	}
}

func TestCheckPassword_InvalidHash(t *testing.T) {
	if CheckPassword("somepassword", "not-a-valid-bcrypt-hash") {
		t.Error("expected CheckPassword to return false for invalid hash")
	}
}

// --- TestCheckPassword Roundtrip (table-driven) ---

func TestCheckPassword_Roundtrip(t *testing.T) {
	passwords := []string{
		"simple",
		"P@ssw0rd!#$%^&*()",
		"password with spaces",
		"日本語パスワード",
		"a",
		strings.Repeat("x", 71), // mendekati max bcrypt length (72 bytes)
	}

	for _, pw := range passwords {
		t.Run(pw, func(t *testing.T) {
			hash, err := HashPassword(pw)
			if err != nil {
				t.Fatalf("HashPassword failed: %v", err)
			}

			if !CheckPassword(pw, hash) {
				t.Error("CheckPassword returned false for correct password")
			}

			if CheckPassword(pw+"extra", hash) {
				t.Error("CheckPassword returned true for wrong password")
			}
		})
	}
}

// --- TestDefaultCost ---

func TestDefaultCost_Value(t *testing.T) {
	if DefaultCost != 12 {
		t.Errorf("expected DefaultCost=12, got %d", DefaultCost)
	}
}

func TestMaxPasswordBytes_Value(t *testing.T) {
	if MaxPasswordBytes != 72 {
		t.Errorf("expected MaxPasswordBytes=72, got %d", MaxPasswordBytes)
	}
}
