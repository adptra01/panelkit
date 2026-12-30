package panelkit

import (
	"encoding/csv"
	"fmt"
	"io"
	"iter"

	"go.laravel.com/web"
)

// ExportCSV streams rows with constant memory: the iterator is drained while
// writing each record directly to the response writer.
func ExportCSV[T any](filename string, header []string, rows iter.Seq2[[]string, error]) *web.Response {
	res := web.Stream(func(w io.Writer) error {
		writer := csv.NewWriter(w)
		if len(header) > 0 {
			if err := writer.Write(header); err != nil {
				return fmt.Errorf("write CSV header: %w", err)
			}
		}
		for record, err := range rows {
			if err != nil {
				return fmt.Errorf("read export row: %w", err)
			}
			if err := writer.Write(record); err != nil {
				return fmt.Errorf("write CSV row: %w", err)
			}
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return fmt.Errorf("flush CSV: %w", err)
		}
		return nil
	})
	res.Header.Set("Content-Type", "text/csv; charset=utf-8")
	res.Header.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return res
}
