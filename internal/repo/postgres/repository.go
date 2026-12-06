package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"go-warehouse/internal/repo"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

var (
	_ repo.UserRepository      = (*Repository)(nil)
	_ repo.RobotRepository     = (*Repository)(nil)
	_ repo.InventoryRepository = (*Repository)(nil)
)
