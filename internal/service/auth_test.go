package service

import (
	"context"
	"errors"
	"testing"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
)

type usersStub struct {
	user    domain.User
	err     error
	created domain.User
}

func (u *usersStub) GetByEmail(context.Context, string) (domain.User, error) { return u.user, u.err }
func (u *usersStub) CreateIfAbsent(_ context.Context, user domain.User) error {
	u.created = user
	return u.err
}

type hasherStub struct{ err error }

func (h hasherStub) Hash(string) (string, error)  { return "hashed", h.err }
func (h hasherStub) Compare(string, string) error { return h.err }

type tokensStub struct{ err error }

func (s tokensStub) Generate(int, string) (string, error)   { return "token", s.err }
func (s tokensStub) Validate(string) (dto.Principal, error) { return dto.Principal{}, s.err }

func TestLoginFailures(t *testing.T) {
	dbErr := errors.New("database unavailable")
	for _, tt := range []struct {
		name                                 string
		repoErr, passwordErr, tokenErr, want error
	}{
		{"missing user", domain.ErrUserNotFound, nil, nil, domain.ErrInvalidCredentials},
		{"wrong password", nil, errors.New("mismatch"), nil, domain.ErrInvalidCredentials},
		{"database failure", dbErr, nil, nil, dbErr},
		{"token failure", nil, nil, errors.New("signing failed"), ErrTokenGeneration},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := NewAuth(&usersStub{err: tt.repoErr}, hasherStub{tt.passwordErr}, tokensStub{tt.tokenErr})
			_, err := s.Login(context.Background(), dto.LoginRequest{Email: "a@b.c", Password: "password"})
			if !errors.Is(err, tt.want) {
				t.Fatalf("error=%v, want %v", err, tt.want)
			}
		})
	}
}

func TestLoginAndAdminData(t *testing.T) {
	users := &usersStub{user: domain.User{ID: 42, Name: "Name", Role: "viewer", PasswordHash: "secret-hash"}}
	s := NewAuth(users, hasherStub{}, tokensStub{})
	result, err := s.Login(context.Background(), dto.LoginRequest{Email: "a@b.c", Password: "password"})
	if err != nil || result.User.ID != 42 || result.User.Role != "viewer" || result.Token != "token" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if err := s.EnsureAdmin(context.Background(), "admin@example.com", "password"); err != nil {
		t.Fatal(err)
	}
	if users.created.Email != "admin@example.com" || users.created.PasswordHash != "hashed" || users.created.Role != "admin" {
		t.Fatalf("created=%+v", users.created)
	}
}
