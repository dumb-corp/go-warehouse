package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"go-warehouse/internal/service"
)

func Dashboard(dashboard service.Dashboard) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := dashboard.Current(r.Context())
		if err != nil {
			log.Printf("dashboard: %v", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
