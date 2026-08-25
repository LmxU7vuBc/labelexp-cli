package main

import (
	"strings"
	"testing"
)

func TestReadRecordsKeepsValidRows(t *testing.T) {
	input := `{"id":"1","text":"hello","label":"ok"}

{"id":"2","text":"with, comma","label":"ok"}
`
	records, problems, err := ReadRecords(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	if len(records) != 2 {
		t.Fatalf("got %d records", len(records))
	}
	if records[1].Text != "with, comma" {
		t.Fatalf("text = %q", records[1].Text)
	}
}

func TestReadRecordsReportsInvalidLines(t *testing.T) {
	input := `{"id":"1","text":"missing label"}
{"id":"2","text":"ok","label":"yes"}
`
	records, problems, err := ReadRecords(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].ID != "2" {
		t.Fatalf("records = %+v", records)
	}
	if len(problems) != 1 {
		t.Fatalf("problems = %v", problems)
	}
}

func TestWriteCSVQuotesFields(t *testing.T) {
	var b strings.Builder
	records := []Record{{ID: "1", Label: "ok", Text: "a,b", Notes: `say "hi"`}}
	if err := WriteCSV(&b, records); err != nil {
		t.Fatal(err)
	}
	want := `id,label,text,notes
1,ok,"a,b","say ""hi"""
`
	if b.String() != want {
		t.Fatalf("csv = %q want %q", b.String(), want)
	}
}
