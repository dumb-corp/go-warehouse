package domain

import (
	"strings"
	"time"
)

func (req RobotReport) Validate() error {
	if strings.TrimSpace(req.Robot.ID) == "" {
		return Invalid("id is required")
	}

	if req.Robot.BatteryLevel > 100 || req.Robot.BatteryLevel < 0 {
		return Invalid("invalid battery level")
	}

	if strings.TrimSpace(req.Robot.Location.Zone) == "" {
		return Invalid("zone is required")
	}

	for _, s := range req.ScanResults {
		if strings.TrimSpace(s.ID) == "" {
			return Invalid("product id is required")
		}

		if s.Quantity < 0 {
			return Invalid("quantity must be >= 0")
		}
	}

	return nil
}

func RobotStatus(now, lastUpdate time.Time, batteryLevel float32) string {
	if now.Sub(lastUpdate) > 60*time.Second {
		return "offline"
	}
	if batteryLevel < 20 {
		return "low_battery"
	}
	return "active"
}
