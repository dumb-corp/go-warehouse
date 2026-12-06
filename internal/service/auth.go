package service

import (
	"context"
	"errors"
	"fmt"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
	"go-warehouse/internal/repo"
)

var ErrTokenGeneration = errors.New("token generation failed")

type AuthService struct {
	users  repo.UserRepository
	hasher PasswordHasher
	tokens TokenManager
}

func NewAuth(users repo.UserRepository, hasher PasswordHasher, tokens TokenManager) *AuthService {
	return &AuthService{users: users, hasher: hasher, tokens: tokens}
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return dto.LoginResponse{}, domain.Invalid("email and password are required")
	}
	user, err := s.users.GetByEmail(ctx, req.Email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return dto.LoginResponse{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return dto.LoginResponse{}, err
	}
	if err := s.hasher.Compare(user.PasswordHash, req.Password); err != nil {
		return dto.LoginResponse{}, domain.ErrInvalidCredentials
	}
	token, err := s.tokens.Generate(user.ID, user.Role)
	if err != nil {
		return dto.LoginResponse{}, fmt.Errorf("%w: %w", ErrTokenGeneration, err)
	}
	return dto.LoginResponse{Token: token, User: dto.UserResponse{ID: user.ID, Name: user.Name, Role: user.Role}}, nil
}

func (s *AuthService) Authenticate(token string) (dto.Principal, error) {
	return s.tokens.Validate(token)
}

func (s *AuthService) EnsureAdmin(ctx context.Context, email, password string) error {
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("generate hash for user: %w", err)
	}
	err = s.users.CreateIfAbsent(ctx, domain.User{Email: email, PasswordHash: hash, Name: "admin", Role: "admin"})
	if err != nil {
		return fmt.Errorf("insert new user into db: %w", err)
	}
	return nil
}

var _ Auth = (*AuthService)(nil)
