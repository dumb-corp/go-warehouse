package password

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type Hasher struct{}

func (Hasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("generate has error: %w", err)
	}
	return string(hash), nil
}
func (Hasher) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
