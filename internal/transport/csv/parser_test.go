package csv

import (
	"encoding/csv"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCSVFixtures(t *testing.T) {
	for _, tt := range []struct {
		file          string
		valid, failed int
		fatal         bool
	}{
		{"test.csv", 2, 0, false}, {"bom.csv", 2, 0, false}, {"test_broken.csv", 0, 1, false},
		{"bare_quote.csv", 1, 1, false}, {"many_bad.csv", 0, 150, false}, {"header_only.csv", 0, 0, false},
		{"bad_header.csv", 0, 0, true}, {"broken_quote.csv", 0, 0, true}, {"empty.csv", 0, 0, true},
	} {
		t.Run(tt.file, func(t *testing.T) {
			f, err := os.Open(filepath.Join("../../../csv_import_tests", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			reader := csv.NewReader(f)
			reader.Comma = ';'
			reader.FieldsPerRecord = -1
			batch, err := Process(reader)
			if (err != nil) != tt.fatal {
				t.Fatalf("error=%v, fatal=%v", err, tt.fatal)
			}
			if len(batch.Valid) != tt.valid || batch.Failed != tt.failed {
				t.Fatalf("batch=%+v", batch)
			}
			if len(batch.Errs) > 100 {
				t.Fatalf("too many reported errors: %d", len(batch.Errs))
			}
			if tt.file == "empty.csv" && !errors.Is(err, io.EOF) {
				t.Fatalf("error=%v", err)
			}
			if tt.file == "bad_header.csv" && !errors.Is(err, ErrInvalidHeader) {
				t.Fatalf("error=%v", err)
			}
		})
	}
}

func TestFatalCSVDiscardsEarlierRows(t *testing.T) {
	reader := csv.NewReader(strings.NewReader("product_id;product_name;quantity;zone;date\nP1;Name;1;A;2026-12-06\nP2;\"broken;1;A;2026-12-06\n"))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	batch, err := Process(reader)
	if err == nil || len(batch.Valid) != 0 {
		t.Fatalf("batch=%+v err=%v", batch, err)
	}
}
