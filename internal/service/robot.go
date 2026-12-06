package service

import (
	"context"
	"crypto/subtle"
	"fmt"
	"time"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
	"go-warehouse/internal/repo"
)

type RobotService struct{ robots repo.RobotRepository }

func NewRobot(robots repo.RobotRepository) *RobotService { return &RobotService{robots: robots} }

func (s *RobotService) Receive(ctx context.Context, token string, req dto.RobotRequest) (dto.RobotResponse, error) {
	want := "robot_token_" + req.ID
	if subtle.ConstantTimeCompare([]byte(want), []byte(token)) != 1 {
		return dto.RobotResponse{}, domain.ErrUnauthorized
	}
	report := domain.RobotReport{Robot: domain.Robot{
		ID: req.ID, LastUpdate: req.LastUpdate, BatteryLevel: req.BatteryLevel,
		Location: domain.Location{Zone: req.Location.Zone, Row: req.Location.Row, Shelf: req.Location.Shelf},
	}}
	for _, scan := range req.ScanResults {
		report.ScanResults = append(report.ScanResults, domain.ScanResult{ID: scan.ID, Name: scan.Name, Quantity: scan.Quantity, Status: scan.Status})
	}
	if err := report.Validate(); err != nil {
		return dto.RobotResponse{}, err
	}
	if report.Robot.LastUpdate.IsZero() {
		report.Robot.LastUpdate = time.Now()
	}
	report.Robot.LastUpdate = report.Robot.LastUpdate.UTC()
	now := time.Now().UTC()
	report.Robot.Status = domain.RobotStatus(now, now, report.Robot.BatteryLevel)
	if err := s.robots.SaveReport(ctx, report); err != nil {
		return dto.RobotResponse{}, err
	}
	return dto.RobotResponse{Status: "received", MessageID: fmt.Sprintf("%s-%d", req.ID, time.Now().UnixNano())}, nil
}

var _ RobotIngest = (*RobotService)(nil)
