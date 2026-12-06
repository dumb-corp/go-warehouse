package handler

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestParsingPagination(t *testing.T) {
	var paginationParsingTests = []struct {
		name       string
		query      string
		wantLimit  int
		wantOffset int
		wantErr    bool
	}{
		{"defaults", "", 50, 0, false},
		{"only limit", "limit=100", 100, 0, false},
		{"only offset", "offset=20", 50, 20, false},
		{"limit and offset", "limit=100&offset=20", 100, 20, false},
		{"empty limit", "limit=", 50, 0, false},
		{"empty offset", "offset=", 50, 0, false},
		{"overflow limit", "limit=500", -1, -1, true},
		{"negative offset", "offset=-1", -1, -1, true},
		{"trash in limit and offset", "offset=abc&limit=abc", -1, -1, true},
	}
	for _, tt := range paginationParsingTests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			limit, offset, err := parsePagination(req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if limit != tt.wantLimit || offset != tt.wantOffset {
				t.Fatalf("got (%d, %d) want (%d, %d)", limit, offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}

func TestParseHistoryFilters(t *testing.T) {
	var parseHistoryFiltersTesting = []struct {
		name         string
		query        string
		wantZones    []string
		wantStatuses []string
		wantFrom     *time.Time
		wantTo       *time.Time
		wantErr      bool
	}{
		{
			"defaults",
			"",
			[]string{},
			[]string{},
			nil,
			nil,
			false,
		},
		{
			"only from",
			"from=0001-01-01",
			[]string{},
			[]string{},
			new(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
			nil,
			false,
		},
		{
			"only to",
			"to=0001-01-01",
			[]string{},
			[]string{},
			nil,
			new(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
			false,
		},
		{
			"from == to",
			"from=0001-01-01&to=0001-01-01",
			[]string{},
			[]string{},
			new(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
			new(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
			false,
		},
		{
			"from < to",
			"from=0001-01-01&to=0001-01-02",
			[]string{},
			[]string{},
			new(time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)),
			new(time.Date(1, 1, 2, 0, 0, 0, 0, time.UTC)),
			false,
		},
		{
			"from > to",
			"from=0001-01-02&to=0001-01-01",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
		{
			"invalid 'from' date",
			"from=asdf",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
		{
			"invalid 'to' date",
			"from=2026-11-01&to=asdf",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
		{
			"nonexistent date",
			"from=2026-02-30",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
		{
			"lowercase zone",
			"zone=a,%20b",
			[]string{"A", "B"},
			[]string{},
			nil,
			nil,
			false,
		},
		{
			"lowercase status",
			"status=ok,%20low_stock",
			[]string{},
			[]string{"OK", "LOW_STOCK"},
			nil,
			nil,
			false,
		},
		{
			"all filters",
			"from=2026-11-01&to=2026-11-30&zone=A,B&status=OK,LOW_STOCK,CRITICAL",
			[]string{"A", "B"},
			[]string{"OK", "LOW_STOCK", "CRITICAL"},
			new(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)),
			new(time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)),
			false,
		},
		{
			"invalid status",
			"status=ok,%20hello",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
		{
			"invalid zone",
			"zone=a,%201",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
		{
			"empty zone in list",
			"zone=A,,B",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
		{
			"empty status in list",
			"status=OK,",
			[]string{},
			[]string{},
			nil,
			nil,
			true,
		},
	}
	for _, tt := range parseHistoryFiltersTesting {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.query, nil)
			filter, err := parseHistoryFilters(req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			fromEqual := filter.From == tt.wantFrom ||
				(filter.From != nil && tt.wantFrom != nil && filter.From.Equal(*tt.wantFrom))
			toEqual := filter.To == tt.wantTo ||
				(filter.To != nil && tt.wantTo != nil && filter.To.Equal(*tt.wantTo))

			if !slices.Equal(filter.Zones, tt.wantZones) ||
				!slices.Equal(filter.Statuses, tt.wantStatuses) ||
				!fromEqual || !toEqual {
				t.Fatalf(
					"got (%v %v %v %v) want (%v %v %v %v)",
					filter.Zones, filter.Statuses, filter.From, filter.To,
					tt.wantZones, tt.wantStatuses, tt.wantFrom, tt.wantTo,
				)
			}
		})
	}
}

// func TestParseDate(t *testing.T) {
// 	var parseDateTests = []struct {
// 		name     string
// 		date     string
// 		wantDate *time.Time
// 		wantErr  bool
// 	}{
// 		{"valid date", "2026-11-30", timePtr(time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)), false},
// 		{"invalid format", "30-11-2026", nil, true},
// 		{"nonexistent date", "2026-02-30", nil, true},
// 		{"empty date", "", nil, true},
// 	}
// }
