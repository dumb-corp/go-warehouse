package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-warehouse/internal/dto"
	"go-warehouse/internal/service"
)

func checkFilterZone(zone string) bool {
	if zone >= "A" && zone <= "Z" {
		return true
	}

	return false
}

var validStatuses = map[string]bool{
	"OK":        true,
	"LOW_STOCK": true,
	"CRITICAL":  true,
}

func checkFilterStatus(status string) bool {
	return validStatuses[status]
}

func parseDate(s string) (*time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, errors.New("invalid parameter")
	}
	return &t, nil
}

func parseHistoryFilters(r *http.Request) (dto.HistoryFilter, error) {
	var f dto.HistoryFilter
	q := r.URL.Query()

	var err error
	if s := q.Get("from"); s != "" {
		f.From, err = parseDate(s)
		if err != nil {
			return dto.HistoryFilter{}, errors.New("invalid 'from' parameter")
		}
	}

	if s := q.Get("to"); s != "" {
		f.To, err = parseDate(s)
		if err != nil {
			return dto.HistoryFilter{}, errors.New("invalid 'to' parameter")
		}
	}

	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return dto.HistoryFilter{}, errors.New("from must be <= to")
	}

	if s := q.Get("zone"); s != "" {
		for _, z := range strings.Split(s, ",") {
			z = strings.ToUpper(strings.TrimSpace(z))
			if !checkFilterZone(z) {
				return dto.HistoryFilter{}, errors.New("invalid zone")
			}
			f.Zones = append(f.Zones, z)
		}
	}

	if s := q.Get("status"); s != "" {
		for _, status := range strings.Split(s, ",") {
			status = strings.ToUpper(strings.TrimSpace(status))
			if !checkFilterStatus(status) {
				return dto.HistoryFilter{}, errors.New("invalid status")
			}
			f.Statuses = append(f.Statuses, status)
		}
	}

	return f, nil
}

func parsePagination(r *http.Request) (limit, offset int, err error) {
	limit, offset = 50, 0

	if s := r.URL.Query().Get("limit"); s != "" {
		limit, err = strconv.Atoi(s)
		if err != nil || limit < 1 || limit > 200 {
			return 0, 0, errors.New("limit must be 1...200")
		}
	}

	if s := r.URL.Query().Get("offset"); s != "" {
		offset, err = strconv.Atoi(s)
		if err != nil || offset < 0 {
			return 0, 0, errors.New("offset must be >= 0")
		}
	}

	return limit, offset, nil
}

func History(history service.History) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset, err := parsePagination(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		filter, err := parseHistoryFilters(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		result, err := history.Get(r.Context(), filter, dto.Pagination{Limit: limit, Offset: offset})
		if err != nil {
			log.Printf("history: %v", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
