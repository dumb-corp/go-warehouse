package service

import (
	"context"
	"time"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
	"go-warehouse/internal/repo"
)

func scansDTO(scans []domain.Scan) []dto.ScanOut {
	out := make([]dto.ScanOut, 0, len(scans))
	for _, s := range scans {
		out = append(out, dto.ScanOut{RobotID: s.RobotID, ProductID: s.ProductID, Name: s.Name, Quantity: s.Quantity, Zone: s.Zone, Status: s.Status, ScannedAt: s.ScannedAt})
	}
	return out
}

type HistoryService struct{ inventory repo.InventoryRepository }

func NewHistory(inventory repo.InventoryRepository) *HistoryService {
	return &HistoryService{inventory: inventory}
}
func (s *HistoryService) Get(ctx context.Context, filter dto.HistoryFilter, page dto.Pagination) (dto.HistoryResponse, error) {
	scans, total, err := s.inventory.History(ctx, filter, page)
	if err != nil {
		return dto.HistoryResponse{}, err
	}
	return dto.HistoryResponse{Total: total, Items: scansDTO(scans), Pagination: page}, nil
}

type DashboardService struct {
	inventory repo.InventoryRepository
	robots    repo.RobotRepository
}

func NewDashboard(inventory repo.InventoryRepository, robots repo.RobotRepository) *DashboardService {
	return &DashboardService{inventory: inventory, robots: robots}
}
func (s *DashboardService) Current(ctx context.Context) (dto.DashboardResponse, error) {
	scans, err := s.inventory.RecentScans(ctx)
	if err != nil {
		return dto.DashboardResponse{}, err
	}
	robots, err := s.robots.ListRobots(ctx)
	if err != nil {
		return dto.DashboardResponse{}, err
	}
	out := make([]dto.RobotDashboard, 0, len(robots))
	for _, r := range robots {
		out = append(out, dto.RobotDashboard{ID: r.ID, LastUpdate: r.LastUpdate,
			BatteryLevel: r.BatteryLevel, Status: domain.RobotStatus(time.Now(), r.LastUpdate, r.BatteryLevel),
			Location: dto.Location{Zone: r.Location.Zone, Row: r.Location.Row, Shelf: r.Location.Shelf}})
	}
	count, err := s.inventory.CountToday(ctx)
	if err != nil {
		return dto.DashboardResponse{}, err
	}
	return dto.DashboardResponse{Robots: out, RecentScans: scansDTO(scans), Statistics: dto.Statistics{RobotCount: len(robots), ScansCount: count}}, nil
}

type ImportService struct{ inventory repo.InventoryRepository }

func NewImport(inventory repo.InventoryRepository) *ImportService {
	return &ImportService{inventory: inventory}
}
func (s *ImportService) Import(ctx context.Context, batch dto.ImportBatch) (dto.ImportResponse, error) {
	if len(batch.Valid) > 0 {
		rows := make([]domain.InventoryRow, 0, len(batch.Valid))
		for _, r := range batch.Valid {
			rows = append(rows, domain.InventoryRow{ProductID: r.ProductID, ProductName: r.ProductName, Zone: r.Zone, Quantity: r.Quantity, Date: r.Date, Row: r.Row, Shelf: r.Shelf})
		}
		if err := s.inventory.Import(ctx, rows); err != nil {
			return dto.ImportResponse{}, err
		}
	}
	errs := batch.Errs
	if errs == nil {
		errs = []string{}
	}
	return dto.ImportResponse{Success: len(batch.Valid), Failed: batch.Failed, Errors: errs, ErrorsTruncated: len(batch.Errs) < batch.Failed}, nil
}

var (
	_ History         = (*HistoryService)(nil)
	_ Dashboard       = (*DashboardService)(nil)
	_ InventoryImport = (*ImportService)(nil)
)
