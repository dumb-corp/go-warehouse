package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"go-warehouse/internal/dto"
)

type claims struct {
	UserID int    `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type Manager struct{ secret []byte }

func New(secret []byte) *Manager { return &Manager{secret: append([]byte(nil), secret...)} }

func (m *Manager) Generate(userID int, role string) (string, error) {
	now := time.Now()
	c := claims{UserID: userID, Role: role, RegisteredClaims: jwt.RegisteredClaims{
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(m.secret)
}

func (m *Manager) Validate(raw string) (dto.Principal, error) {
	c := &claims{}
	token, err := jwt.ParseWithClaims(raw, c,
		func(t *jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
	)
	if err != nil {
		return dto.Principal{}, err
	}
	if !token.Valid {
		return dto.Principal{}, fmt.Errorf("invalid token")
	}
	return dto.Principal{UserID: c.UserID, Role: c.Role}, nil
}
