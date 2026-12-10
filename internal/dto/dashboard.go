package dto

type Statistics struct {
	RobotCount int `json:"robot_count"`
	ScansCount int `json:"scans_count"`
}

type DashboardResponse struct {
	Robots      []RobotDashboard `json:"robots"`
	RecentScans []ScanOut        `json:"recent_scans"`
	Statistics  Statistics       `json:"statistics"`
}
