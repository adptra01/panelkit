package panelkit

import (
	"reflect"
	"testing"
)

func TestParseCSVSkipsHeaderAndKeepsShortRows(t *testing.T) {
	data := "code,name,label\nA-1,First,One\nA-2,Second\n"
	rows, err := ParseCSV(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := [][]string{{"A-1", "First", "One"}, {"A-2", "Second"}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %#v, want %#v", rows, want)
	}
}

func TestParseCSVWithoutRecognizedHeader(t *testing.T) {
	data := "1,hello\n2,world\n"
	rows, err := ParseCSV(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
}

func TestParseCSVLegacyCompatibility(t *testing.T) {
	cases := []struct {
		name string
		data string
		want [][]string
	}{
		{
			name: "kode header",
			data: "kode,nama,harga\nP-1,Satu,1000\n",
			want: [][]string{{"P-1", "Satu", "1000"}},
		},
		{
			name: "single cell code header",
			data: "code\nA-1\n",
			want: [][]string{{"A-1"}},
		},
		{
			name: "code followed by numeric cell",
			data: "code,2024\nA-1,B-2\n",
			want: [][]string{{"A-1", "B-2"}},
		},
		{
			name: "id sku name is not skipped by legacy heuristic",
			data: "id,sku,name\n1,S-1,Widget\n",
			want: [][]string{{"id", "sku", "name"}, {"1", "S-1", "Widget"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseCSV(tc.data)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("rows = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestParseCSVWithOptionsHeaderDetection(t *testing.T) {
	cases := []struct {
		name string
		data string
		opts ParseOptions
		want [][]string
	}{
		{
			name: "code header auto",
			data: "code,name,label\nA-1,First,One\nA-2,Second\n",
			want: [][]string{{"A-1", "First", "One"}, {"A-2", "Second"}},
		},
		{
			name: "kode header auto",
			data: "kode,nama,harga\nP-1,Satu,1000\n",
			want: [][]string{{"P-1", "Satu", "1000"}},
		},
		{
			name: "id sku name header auto",
			data: "id,sku,name,price\n1,S-1,Widget,25\n2,S-2,Gadget,40\n",
			want: [][]string{{"1", "S-1", "Widget", "25"}, {"2", "S-2", "Gadget", "40"}},
		},
		{
			name: "generic name email header auto",
			data: "name,email\nAlice,alice@example.com\n",
			want: [][]string{{"Alice", "alice@example.com"}},
		},
		{
			name: "utf8 bom stripped from header",
			data: "\ufeffid,sku,name\n1,S-1,Widget\n",
			want: [][]string{{"1", "S-1", "Widget"}},
		},
		{
			name: "numeric first row kept",
			data: "1,hello\n2,world\n",
			want: [][]string{{"1", "hello"}, {"2", "world"}},
		},
		{
			name: "data-like first row kept",
			data: "A-1,First,One\nA-2,Second\n",
			want: [][]string{{"A-1", "First", "One"}, {"A-2", "Second"}},
		},
		{
			name: "single column header not guessed",
			data: "name\nAlice\n",
			want: [][]string{{"name"}, {"Alice"}},
		},
		{
			name: "explicit header true",
			data: "alpha,beta\n1,2\n",
			opts: ParseOptions{Header: true},
			want: [][]string{{"1", "2"}},
		},
		{
			name: "explicit no header",
			data: "code,name\nA-1,First\n",
			opts: ParseOptions{NoHeader: true},
			want: [][]string{{"code", "name"}, {"A-1", "First"}},
		},
		{
			name: "header takes precedence over no header",
			data: "code,name\nA-1,First\n",
			opts: ParseOptions{Header: true, NoHeader: true},
			want: [][]string{{"A-1", "First"}},
		},
		{
			name: "expected columns match out of order",
			data: "name,sku,id,price\nWidget,S-1,1,25\n",
			opts: ParseOptions{ExpectedColumns: []string{"id", "sku", "name"}},
			want: [][]string{{"Widget", "S-1", "1", "25"}},
		},
		{
			name: "expected columns do not match data row",
			data: "1,S-1,Widget\n2,S-2,Gadget\n",
			opts: ParseOptions{ExpectedColumns: []string{"id", "sku", "name"}},
			want: [][]string{{"1", "S-1", "Widget"}, {"2", "S-2", "Gadget"}},
		},
		{
			name: "single expected column",
			data: "id\n1\n",
			opts: ParseOptions{ExpectedColumns: []string{"ID"}},
			want: [][]string{{"1"}},
		},
		{
			name: "explicit header with empty input",
			data: "",
			opts: ParseOptions{Header: true},
			want: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseCSVWithOptions(tc.data, tc.opts)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("rows = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestParseCSVWithHeaderSkipsFirstRecordUnconditionally(t *testing.T) {
	rows, err := ParseCSVWithHeader("anything,here\n1,2\n")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := [][]string{{"1", "2"}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %#v, want %#v", rows, want)
	}
}

func TestParseCSVRejectsMalformedInput(t *testing.T) {
	if _, err := ParseCSV("code,name\n\"unterminated,value\n"); err == nil {
		t.Fatal("expected CSV parse error for unterminated quote")
	}
}
