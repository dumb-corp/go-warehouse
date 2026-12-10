package dto

import "time"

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
