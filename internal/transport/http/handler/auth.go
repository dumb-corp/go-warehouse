package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"go-warehouse/internal/domain"
	"go-warehouse/internal/dto"
	"go-warehouse/internal/service"
)

func Login(auth service.Auth) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Printf("json error in login: %v", err)
			http.Error(w, "invaild json", http.StatusBadRequest)
			return
		}
		result, err := auth.Login(r.Context(), req)
		if err != nil {
			var validation *domain.ValidationError
			switch {
			case errors.As(err, &validation):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, domain.ErrInvalidCredentials):
				http.Error(w, "invalid credentials", http.StatusUnauthorized)
			case errors.Is(err, service.ErrTokenGeneration):
				log.Printf("token generation failed: %v", err)
				http.Error(w, "internal error", http.StatusInternalServerError)
			default:
				log.Printf("login query failed: %v", err)
				http.Error(w, "db error", http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
