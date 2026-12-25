package main

import "testing"

func TestValidateRecordRejectsLabelLineBreak(t *testing.T) {
	rec := Record{ID: "1", Text: "text", Label: "ok\nbad"}
	if err := validateRecord(rec); err == nil {
		t.Fatal("expected error")
	}
}
