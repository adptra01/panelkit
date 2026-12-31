package panelkit

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// ParseOptions configures header handling in ParseCSVWithOptions.
type ParseOptions struct {
	// Header forces the first record to be discarded as a header regardless of
	// its column names. It takes precedence over NoHeader and auto-detection.
	Header bool
	// NoHeader forces the first record to be kept as data even when it looks
	// like a header.
	NoHeader bool
	// ExpectedColumns are column names the host expects in a header row.
	// Under auto-detection, a first record matching at least two of these
	// names (case- and whitespace-insensitive, regardless of order; one when
	// only one distinct name is given) is treated as a header.
	ExpectedColumns []string
}

// knownHeaderColumns lists conservative first-column names used by auto-detection.
var knownHeaderColumns = map[string]bool{
	"code": true, "kode": true, "id": true, "sku": true,
	"name": true, "nama": true, "label": true, "title": true,
	"judul": true, "description": true, "deskripsi": true,
}

// headerIdentifier matches a single column name (letters/underscore followed
// by letters, digits or underscore). Data cells such as "1" or "A-1" do not.
var headerIdentifier = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_]*$`)

// ParseCSV parses CSV text using the legacy header heuristic: the first record
// is skipped only when its first cell is "code" or "kode". Call
// ParseCSVWithOptions for broader detection or explicit header handling.
func ParseCSV(data string) ([][]string, error) {
	return parseCSV(data, true, ParseOptions{})
}

// ParseCSVWithHeader parses CSV text and always discards the first record as a
// header. Use it when the host knows a header is present regardless of its
// column names.
func ParseCSVWithHeader(data string) ([][]string, error) {
	return ParseCSVWithOptions(data, ParseOptions{Header: true})
}

// ParseCSVWithOptions parses CSV text with configurable header handling.
//
// With Header=true the first record is always dropped; with NoHeader=true it
// is always kept. Otherwise auto-detection treats the first record as a header
// when ExpectedColumns is set and at least two of them match (or one, when only
// one is given), or when it has at least two cells, its first cell is one of
// knownHeaderColumns, and every cell looks like a column identifier. Detection
// is deliberately narrow so data rows are not dropped by mistake.
//
// A leading UTF-8 BOM is stripped from the first cell. Short rows are kept
// unchanged; FieldsPerRecord is disabled so ragged CSVs parse like ParseCSV.
func ParseCSVWithOptions(data string, opts ParseOptions) ([][]string, error) {
	return parseCSV(data, false, opts)
}

func parseCSV(data string, legacy bool, opts ParseOptions) ([][]string, error) {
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
	if len(rows) > 0 {
		if len(rows[0]) > 0 {
			rows[0][0] = strings.TrimPrefix(rows[0][0], "\ufeff")
		}
		skip := false
		switch {
		case opts.Header:
			skip = true
		case opts.NoHeader:
			skip = false
		case legacy:
			skip = looksLikeLegacyHeader(rows[0])
		default:
			skip = looksLikeHeader(rows[0], opts.ExpectedColumns)
		}
		if skip {
			rows = rows[1:]
		}
	}
	return rows, nil
}

// looksLikeLegacyHeader preserves ParseCSV's original behavior.
func looksLikeLegacyHeader(row []string) bool {
	if len(row) == 0 {
		return false
	}
	first := strings.ToLower(strings.TrimSpace(row[0]))
	return first == "code" || first == "kode"
}

func looksLikeHeader(row []string, expected []string) bool {
	if len(row) == 0 {
		return false
	}
	cells := make([]string, len(row))
	for i, cell := range row {
		cells[i] = strings.ToLower(strings.TrimSpace(cell))
	}

	if len(expected) > 0 {
		want := make(map[string]bool, len(expected))
		for _, name := range expected {
			want[strings.ToLower(strings.TrimSpace(name))] = true
		}
		matches := 0
		for _, cell := range cells {
			if want[cell] {
				matches++
			}
		}
		threshold := min(2, len(want))
		return matches >= threshold
	}

	if len(row) == 1 {
		return looksLikeLegacyHeader(row)
	}
	if !knownHeaderColumns[cells[0]] {
		return false
	}
	for _, cell := range cells {
		if !headerIdentifier.MatchString(cell) {
			return false
		}
	}
	return true
}
