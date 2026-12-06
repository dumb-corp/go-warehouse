package repo

import (
	"context"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
)

type UserRepository interface {
	GetByEmail(context.Context, string) (domain.User, error)
	CreateIfAbsent(context.Context, domain.User) error
}

type RobotRepository interface {
	SaveReport(context.Context, domain.RobotReport) error
	ListRobots(context.Context) ([]domain.Robot, error)
}

type InventoryRepository interface {
	History(context.Context, dto.HistoryFilter, dto.Pagination) ([]domain.Scan, int, error)
	RecentScans(context.Context) ([]domain.Scan, error)
	CountToday(context.Context) (int, error)
	Import(context.Context, []domain.InventoryRow) error
}
