package dto

import "time"

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

type Principal struct {
	UserID int
	Role   string
}

type RobotResponse struct {
	Status    string `json:"status"`
	MessageID string `json:"message_id"`
}

type HistoryFilter struct {
	Zones    []string
	Statuses []string
	From     *time.Time
	To       *time.Time
}

type Pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type HistoryResponse struct {
	Total      int        `json:"total"`
	Items      []ScanOut  `json:"items"`
	Pagination Pagination `json:"pagination"`
}

type Statistics struct {
	RobotCount int `json:"robot_count"`
	ScansCount int `json:"scans_count"`
}

type DashboardResponse struct {
	Robots      []RobotDashboard `json:"robots"`
	RecentScans []ScanOut        `json:"recent_scans"`
	Statistics  Statistics       `json:"statistics"`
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

type ImportBatch struct {
	Valid  []InventoryRow
	Failed int
	Errs   []string
}

type ImportResponse struct {
	Success         int      `json:"success"`
	Failed          int      `json:"failed"`
	Errors          []string `json:"errors"`
	ErrorsTruncated bool     `json:"errors_truncated"`
}
