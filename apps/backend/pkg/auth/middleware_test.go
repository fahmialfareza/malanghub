package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestRevokedBefore(t *testing.T) {
	cutoff := time.Unix(1_800_000_000, 0)
	cases := []struct {
		name       string
		claims     jwt.MapClaims
		validAfter *time.Time
		want       bool
	}{
		{"never revoked", jwt.MapClaims{"iat": float64(1)}, nil, false},
		{"legacy token, never revoked", jwt.MapClaims{}, nil, false},
		{"issued before revocation", jwt.MapClaims{"iat": float64(cutoff.Unix() - 1)}, &cutoff, true},
		{"issued in the revocation second", jwt.MapClaims{"iat": float64(cutoff.Unix())}, &cutoff, false},
		{"issued after revocation", jwt.MapClaims{"iat": float64(cutoff.Unix() + 60)}, &cutoff, false},
		{"legacy token after revocation", jwt.MapClaims{}, &cutoff, true},
	}
	for _, tc := range cases {
		if got := revokedBefore(tc.claims, tc.validAfter); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestGeneratedTokenHasIssuedAt(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-0123456789abcdef0123456789")
	if err := Init(); err != nil {
		t.Fatal(err)
	}
	tokStr, err := GenerateToken("aaaaaaaaaaaaaaaaaaaaaaaa")
	if err != nil {
		t.Fatal(err)
	}
	tok, err := ValidateTokenString(tokStr)
	if err != nil {
		t.Fatal(err)
	}
	iat, err := tok.Claims.(jwt.MapClaims).GetIssuedAt()
	if err != nil || iat == nil {
		t.Fatalf("token has no iat: %v", err)
	}
	if time.Since(iat.Time) > time.Minute {
		t.Fatalf("iat too old: %v", iat)
	}
}
