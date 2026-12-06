package service

import (
	"context"

	"go-warehouse/internal/dto"
)

type UserAuthenticator interface {
	Authenticate(string) (dto.Principal, error)
}

type Auth interface {
	UserAuthenticator
	Login(context.Context, dto.LoginRequest) (dto.LoginResponse, error)
}

type RobotIngest interface {
	Receive(context.Context, string, dto.RobotRequest) (dto.RobotResponse, error)
}
type History interface {
	Get(context.Context, dto.HistoryFilter, dto.Pagination) (dto.HistoryResponse, error)
}
type Dashboard interface {
	Current(context.Context) (dto.DashboardResponse, error)
}
type InventoryImport interface {
	Import(context.Context, dto.ImportBatch) (dto.ImportResponse, error)
}

type PasswordHasher interface {
	Hash(string) (string, error)
	Compare(string, string) error
}

type TokenManager interface {
	Generate(int, string) (string, error)
	Validate(string) (dto.Principal, error)
}
