package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestRunRejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer server.Close()
	output := filepath.Join(t.TempDir(), "review.csv")
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--url", server.URL, "--out", output}, &stdout, &stderr); err == nil {
		t.Fatal("expected error")
	}
}
