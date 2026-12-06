package csv

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"go-warehouse/internal/dto"
)

const maxReportedErrors = 100

var ErrInvalidHeader = errors.New("invalid csv header")
var requiredCols = []string{"product_id", "product_name", "quantity", "zone", "date"}

func parseHeader(header []string) (map[string]int, []string, error) {
	idx := make(map[string]int, len(header))
	normHeader := []string{}
	for i, name := range header {
		name = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))
		if name != "" {
			if _, ok := idx[name]; ok {
				return nil, nil, fmt.Errorf("duplicate column %q", name)
			}
			idx[name] = i
		}

		normHeader = append(normHeader, name)
	}

	for _, col := range requiredCols {
		if _, ok := idx[col]; !ok {
			return nil, nil, fmt.Errorf("missing required column %q", col)
		}
	}

	return idx, normHeader, nil
}

func parseRow(row []string, header []string, idx map[string]int, index int) (dto.InventoryRow, error) {
	if len(row) != len(header) {
		return dto.InventoryRow{}, fmt.Errorf("line %d: count values in row must be equal column count: expected %d, got %d", index, len(header), len(row))
	}

	get := func(s string) string { return strings.TrimSpace(row[idx[s]]) }

	var err error
	var invRow dto.InventoryRow
	for _, col := range header {
		if col == "" {
			continue
		}
		v := get(col)
		if v == "" && slices.Contains(requiredCols, col) {
			return dto.InventoryRow{}, fmt.Errorf("line %d: column '%s' mustn't be empty", index, col)
		}

		switch col {
		case "product_id":
			invRow.ProductID = v
		case "product_name":
			invRow.ProductName = v
		case "zone":
			invRow.Zone = v
		case "quantity":
			invRow.Quantity, err = strconv.Atoi(v)
			if err != nil {
				return dto.InventoryRow{}, fmt.Errorf("line %d: quantity must be integer: %w", index, err)
			}
			if invRow.Quantity < 0 {
				return dto.InventoryRow{}, fmt.Errorf("line %d: quantity must be >= 0", index)
			}
		case "date":
			invRow.Date, err = time.Parse("2006-01-02", v)
			if err != nil {
				return dto.InventoryRow{}, fmt.Errorf("line %d: invalid date format: %w", index, err)
			}
		case "row":
			if v == "" {
				return dto.InventoryRow{}, fmt.Errorf("line %d: row must not be empty when the column is present", index)
			}
			t, err := strconv.Atoi(v)
			if err != nil {
				return dto.InventoryRow{}, fmt.Errorf("line %d: row must be integer: %w", index, err)
			}
			if t < 0 {
				return dto.InventoryRow{}, fmt.Errorf("line %d: row must be >= 0", index)
			}
			invRow.Row = &t
		case "shelf":
			if v == "" {
				return dto.InventoryRow{}, fmt.Errorf("line %d: shelf must not be empty when the column is present", index)
			}
			t, err := strconv.Atoi(v)
			if err != nil {
				return dto.InventoryRow{}, fmt.Errorf("line %d: shelf must be integer: %w", index, err)
			}
			if t < 0 {
				return dto.InventoryRow{}, fmt.Errorf("line %d: shelf must be >= 0", index)
			}
			invRow.Shelf = &t
		}
	}

	return invRow, nil
}

func Process(reader *csv.Reader) (dto.ImportBatch, error) {
	res := dto.ImportBatch{}
	header, err := reader.Read()
	if err == io.EOF {
		return res, err
	} else if err != nil {
		return res, fmt.Errorf("reading header: %w", err)
	}
	idx, newHeader, err := parseHeader(header)
	if err != nil {
		return res, fmt.Errorf("%w: %w", ErrInvalidHeader, err)
	}
	var index int
	for {
		row, err := reader.Read()
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			if errors.Is(pe.Err, csv.ErrBareQuote) {
				res.Failed++
				if len(res.Errs) < maxReportedErrors {
					res.Errs = append(res.Errs, fmt.Sprintf("line %d: quote \" inside an unquote field", pe.StartLine))
				}
				continue
			} else {
				return dto.ImportBatch{}, fmt.Errorf("line %d: %w", pe.StartLine, pe)
			}
		} else if err == io.EOF {
			break
		} else if err != nil {
			return dto.ImportBatch{}, fmt.Errorf("reading row: %w", err)
		}
		index, _ = reader.FieldPos(0)
		invRow, err := parseRow(row, newHeader, idx, index)
		if err != nil {
			res.Failed++
			if len(res.Errs) < maxReportedErrors {
				res.Errs = append(res.Errs, err.Error())
			}
		} else {
			res.Valid = append(res.Valid, invRow)
		}
	}

	return res, nil
}
