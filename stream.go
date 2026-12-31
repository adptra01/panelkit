package panelkit

import (
	"encoding/csv"
	"fmt"
	"io"
	"iter"
	"mime"
	"strings"

	"go.laravel.com/web"
)

// ExportCSV streams rows with constant memory: the iterator is drained while
// writing each record directly to the response writer.
//
// T is unused by the stream itself and is kept for source compatibility with
// host applications that call ExportCSV[Model](...). The filename is formatted
// as an RFC 6266 attachment parameter so a host-supplied value cannot inject
// header lines or break out of the quoted filename.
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
	res.Header.Set("Content-Disposition", contentDisposition(filename))
	return res
}

// contentDisposition formats filename for Content-Disposition. Control
// characters, quotes and backslashes are replaced before FormatMediaType quotes
// (or RFC 2231-encodes) the parameter, which prevents CRLF header injection.
func contentDisposition(filename string) string {
	safe := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, filename)
	return mime.FormatMediaType("attachment", map[string]string{"filename": safe})
}
