package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
	"go-warehouse/internal/service"
)

func Robots(robots service.RobotIngest) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req dto.RobotRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("json decode error: %v", err)
			http.Error(w, "error json data", http.StatusBadRequest)
			return
		}
		token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		result, err := robots.Receive(r.Context(), token, req)
		if err != nil {
			var validation *domain.ValidationError
			switch {
			case errors.Is(err, domain.ErrUnauthorized):
				http.Error(w, "unauthorized", http.StatusUnauthorized)
			case errors.As(err, &validation):
				http.Error(w, err.Error(), http.StatusBadRequest)
			default:
				log.Printf("robot report: %v", err)
				http.Error(w, "db error", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
