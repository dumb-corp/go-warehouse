package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
	"go-warehouse/internal/repo"
)

type robotsStub struct {
	repo.RobotRepository
	report domain.RobotReport
	calls  int
	err    error
}

func (r *robotsStub) SaveReport(_ context.Context, report domain.RobotReport) error {
	r.report = report
	r.calls++
	return r.err
}

func TestRobotAuthorizationAndValidationOrder(t *testing.T) {
	store := &robotsStub{}
	s := NewRobot(store)
	req := dto.RobotRequest{ID: "RB-1", BatteryLevel: -1}
	_, err := s.Receive(context.Background(), "wrong", req)
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("error=%v", err)
	}
	_, err = s.Receive(context.Background(), "robot_token_RB-1", req)
	if err == nil || err.Error() != "invalid battery level" {
		t.Fatalf("error=%v", err)
	}
	if store.calls != 0 {
		t.Fatal("invalid reports reached repository")
	}
}

func TestRobotTimestampAndRepositoryFailure(t *testing.T) {
	store := &robotsStub{}
	s := NewRobot(store)
	req := dto.RobotRequest{ID: "RB-1", BatteryLevel: 19.1, Location: dto.Location{Zone: "A"}}
	before := time.Now()
	result, err := s.Receive(context.Background(), "robot_token_RB-1", req)
	if err != nil || result.Status != "received" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if store.report.Robot.LastUpdate.Before(before) || store.report.Robot.LastUpdate.After(time.Now()) || store.report.Robot.LastUpdate.Location() != time.UTC {
		t.Fatalf("timestamp=%v", store.report.Robot.LastUpdate)
	}
	if store.report.Robot.Status != "low_battery" || store.report.Robot.BatteryLevel != 19.1 {
		t.Fatalf("robot=%+v", store.report.Robot)
	}
	dbErr := errors.New("write failed")
	store.err = dbErr
	if _, err := s.Receive(context.Background(), "robot_token_RB-1", req); !errors.Is(err, dbErr) {
		t.Fatalf("error=%v", err)
	}
}
