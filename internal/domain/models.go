package domain

import "time"

type User struct {
	ID           int
	Email        string
	PasswordHash string
	Name         string
	Role         string
}

type Location struct {
	Zone  string
	Row   int
	Shelf int
}

type Robot struct {
	ID           string
	LastUpdate   time.Time
	Location     Location
	BatteryLevel float32
	Status       string
}

type ScanResult struct {
	ID       string
	Name     string
	Quantity int
	Status   string
}

type RobotReport struct {
	Robot       Robot
	ScanResults []ScanResult
}

type Scan struct {
	RobotID   *string
	ProductID string
	Name      string
	Quantity  int
	Zone      string
	Status    string
	ScannedAt time.Time
}

type InventoryRow struct {
	ProductID   string
	ProductName string
	Zone        string
	Quantity    int
	Date        time.Time
	Row         *int
	Shelf       *int
}
