package panelkit

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"go.laravel.com/db"
)

// RowError reports one rejected CSV row.
type RowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

// ParseCSV parses CSV text, skipping a single header row when present.
func ParseCSV(data string) ([][]string, error) {
	reader := csv.NewReader(strings.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true
	var rows [][]string
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse CSV: %w", err)
		}
		rows = append(rows, record)
	}
	if len(rows) > 0 && looksLikeHeader(rows[0]) {
		rows = rows[1:]
	}
	return rows, nil
}

func looksLikeHeader(row []string) bool {
	if len(row) == 0 {
		return false
	}
	first := strings.ToLower(strings.TrimSpace(row[0]))
	return first == "code" || first == "kode"
}

// ImportRows executes insert inside an outer transaction and wraps every row
// in a nested transaction (a SAVEPOINT). A rejected row rolls back only its own
// savepoint; valid rows are preserved and the import commits as a whole.
//
// For SQLite, nested transactions use the driver's SAVEPOINT support; for
// PostgreSQL the framework emits SAVEPOINT / ROLLBACK TO SAVEPOINT / RELEASE.
func ImportRows(ctx context.Context, rows [][]string, insert func(ctx context.Context, row []string) error) (int, []RowError, error) {
	inserted := 0
	var failures []RowError

	err := db.Transaction(ctx, func(txCtx context.Context) error {
		for i, row := range rows {
			rowNumber := i + 1
			rowErr := db.Transaction(txCtx, func(rowCtx context.Context) error {
				return insert(rowCtx, row)
			})
			if rowErr != nil {
				failures = append(failures, RowError{Row: rowNumber, Message: rowErr.Error()})
				continue
			}
			inserted++
		}
		return nil
	})
	if err != nil {
		return 0, failures, fmt.Errorf("import transaction: %w", err)
	}
	return inserted, failures, nil
}
