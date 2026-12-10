package dto

import "time"

type RobotRequest struct {
	ID             string       `json:"robot_id"`
	LastUpdate     time.Time    `json:"timestamp"`
	Location       Location     `json:"location"`
	ScanResults    []ScanResult `json:"scan_results"`
	BatteryLevel   float32      `json:"battery_level"`
	NextCheckpoint string       `json:"next_checkpoint"`
}

type RobotResponse struct {
	Status    string `json:"status"`
	MessageID string `json:"message_id"`
}

type RobotDashboard struct {
	ID           string    `json:"robot_id"`
	LastUpdate   time.Time `json:"last_update"`
	Location     Location  `json:"location"`
	BatteryLevel float32   `json:"battery_level"`
	Status       string    `json:"status"`
}
