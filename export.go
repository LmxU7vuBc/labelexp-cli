package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Record is the minimum annotation shape accepted by the exporter.
type Record struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Label string `json:"label"`
	Notes string `json:"notes,omitempty"`
}

// ReadRecords parses JSONL input and returns valid records plus per-line errors.
func ReadRecords(r io.Reader) ([]Record, []error, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	var records []Record
	var problems []error
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}
		var rec Record
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			problems = append(problems, fmt.Errorf("line %d: %w", line, err))
			continue
		}
		if err := validateRecord(rec); err != nil {
			problems = append(problems, fmt.Errorf("line %d: %w", line, err))
			continue
		}
		records = append(records, rec)
	}
	if err := scanner.Err(); err != nil {
		return nil, problems, err
	}
	return records, problems, nil
}

func validateRecord(rec Record) error {
	if strings.TrimSpace(rec.ID) == "" {
		return errors.New("id is required")
	}
	if len(rec.ID) > 128 {
		return errors.New("id exceeds 128 bytes")
	}
	if strings.TrimSpace(rec.Text) == "" {
		return errors.New("text is required")
	}
	if strings.TrimSpace(rec.Label) == "" {
		return errors.New("label is required")
	}
	if len(rec.Label) > 64 {
		return errors.New("label exceeds 64 bytes")
	}
	if strings.IndexByte(rec.Label, 10) >= 0 || strings.IndexByte(rec.Label, 13) >= 0 {
		return errors.New("label contains a line break")
	}
	return nil
}

// WriteCSV writes the review table with a stable header and input order.
func WriteCSV(w io.Writer, records []Record) error {
	writer := csv.NewWriter(w)
	if err := writer.Write([]string{"id", "label", "text", "notes"}); err != nil {
		return err
	}
	for _, rec := range records {
		row := []string{rec.ID, rec.Label, rec.Text, rec.Notes}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
