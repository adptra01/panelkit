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
