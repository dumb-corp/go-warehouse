package dto

import "time"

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
