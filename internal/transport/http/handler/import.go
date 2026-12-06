package handler

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"go-warehouse/internal/service"
	csvtransport "go-warehouse/internal/transport/csv"
)

func Import(inventory service.InventoryImport) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		file, _, err := r.FormFile("file")
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "file is too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "file is required", http.StatusBadRequest)
			return
		}
		defer file.Close()
		reader := csv.NewReader(file)
		reader.Comma = ';'
		reader.FieldsPerRecord = -1
		batch, err := csvtransport.Process(reader)
		var pe *csv.ParseError
		if err != nil {
			switch {
			case errors.Is(err, csvtransport.ErrInvalidHeader):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.As(err, &pe):
				http.Error(w, fmt.Sprintf("line %d: invalid csv format, check quotes. nothing was imported", pe.StartLine), http.StatusBadRequest)
			case err == io.EOF:
				http.Error(w, "file is empty", http.StatusBadRequest)
			default:
				log.Printf("processing csv file: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
			return
		}
		result, err := inventory.Import(r.Context(), batch)
		if err != nil {
			log.Printf("import csv: %v", err)
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
