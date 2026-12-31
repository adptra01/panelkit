package panelkit

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// RowError reports one rejected CSV row.
type RowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

// ImportRows executes insert inside an outer transaction and wraps every row
// in a nested transaction (a SAVEPOINT). A rejected row rolls back only its own
// savepoint; valid rows are preserved and the import commits as a whole.
//
// For SQLite, nested transactions use the driver's SAVEPOINT support; for
// PostgreSQL the framework emits SAVEPOINT / ROLLBACK TO SAVEPOINT / RELEASE.
// Failures is always a non-nil slice so JSON envelopes serialize "failed":[]
// instead of null when no row is rejected.
func ImportRows(ctx context.Context, rows [][]string, insert func(ctx context.Context, row []string) error) (int, []RowError, error) {
	inserted := 0
	failures := []RowError{}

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
