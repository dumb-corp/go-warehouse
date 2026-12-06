package domain

import (
	"testing"
	"time"
)

func TestRobotStatusBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name    string
		age     time.Duration
		battery float32
		want    string
	}{
		{"active", 0, 100, "active"},
		{"battery threshold", 0, 20, "active"},
		{"low battery", 0, 19.9, "low_battery"},
		{"timeout boundary", 60 * time.Second, 100, "active"},
		{"offline overrides battery", 60*time.Second + time.Nanosecond, 0, "offline"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := RobotStatus(now, now.Add(-tt.age), tt.battery); got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestRobotReportPreservesAcceptedValues(t *testing.T) {
	report := RobotReport{Robot: Robot{ID: "RB-1", BatteryLevel: 19.1, Location: Location{Zone: "custom", Row: -1}},
		ScanResults: []ScanResult{{ID: "P1", Quantity: 0, Status: "CUSTOM"}}}
	if err := report.Validate(); err != nil {
		t.Fatal(err)
	}
	report.ScanResults[0].Quantity = -1
	if err := report.Validate(); err == nil || err.Error() != "quantity must be >= 0" {
		t.Fatalf("unexpected error: %v", err)
	}
}
