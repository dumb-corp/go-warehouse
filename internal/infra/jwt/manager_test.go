package jwt

import (
	"testing"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

func TestTokenCompatibility(t *testing.T) {
	m := New([]byte("test-secret"))
	raw, err := m.Generate(42, "viewer")
	if err != nil {
		t.Fatal(err)
	}
	principal, err := m.Validate(raw)
	if err != nil || principal.UserID != 42 || principal.Role != "viewer" {
		t.Fatalf("principal=%+v err=%v", principal, err)
	}
	c := &claims{}
	_, err = jwtlib.ParseWithClaims(raw, c, func(*jwtlib.Token) (any, error) { return []byte("test-secret"), nil })
	if err != nil {
		t.Fatal(err)
	}
	if c.ExpiresAt.Sub(c.IssuedAt.Time) != 24*time.Hour {
		t.Fatal("unexpected token lifetime")
	}
	if _, err := New([]byte("wrong-secret")).Validate(raw); err == nil {
		t.Fatal("wrong key accepted")
	}
	for _, tt := range []struct {
		name   string
		method jwtlib.SigningMethod
		expiry time.Time
	}{
		{"expired", jwtlib.SigningMethodHS256, time.Now().Add(-time.Hour)},
		{"wrong algorithm", jwtlib.SigningMethodHS384, time.Now().Add(time.Hour)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := jwtlib.NewWithClaims(tt.method, claims{UserID: 42, RegisteredClaims: jwtlib.RegisteredClaims{ExpiresAt: jwtlib.NewNumericDate(tt.expiry)}}).SignedString([]byte("test-secret"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.Validate(raw); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}
