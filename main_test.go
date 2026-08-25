package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRunExportsLocalFile(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "data.jsonl")
	output := filepath.Join(dir, "review.csv")
	content := []byte(`{"id":"a","text":"hello","label":"ok"}
`)
	if err := os.WriteFile(input, content, 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{input, "--out", output}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v stderr=%s", err, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	want := `id,label,text,notes
a,ok,hello,
`
	if string(data) != want {
		t.Fatalf("csv = %q", data)
	}
}

func TestRunFetchesHTTP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Write([]byte(`{"id":"b","text":"remote","label":"ok"}
`))
	}))
	defer server.Close()
	dir := t.TempDir()
	output := filepath.Join(dir, "review.csv")
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--url", server.URL, "--out", output}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v stderr=%s", err, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("b,ok,remote,")) {
		t.Fatalf("csv = %q", data)
	}
}

func TestRunRequiresOutput(t *testing.T) {
	if err := run([]string{"input.jsonl"}, &bytes.Buffer{}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected error")
	}
}
