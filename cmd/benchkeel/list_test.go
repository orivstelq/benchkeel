package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestListBenchmarks(t *testing.T) {
	dir := t.TempDir()
	before, after := filepath.Join(dir, "old"), filepath.Join(dir, "new")
	if err := os.WriteFile(before, []byte("BenchmarkZ-4 1 20 ns/op\nBenchmarkA-2 1 5 ns/op\nBenchmarkZ-4 1 21 ns/op\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(after, []byte(`{"version":1,"ns_per_op":{"BenchmarkZ-4":[10],"BenchmarkA-4":[6]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	status, err := run(t.Context(), []string{"list", before, after}, &out, io.Discard)
	if err != nil || status != 0 {
		t.Fatal(status, err)
	}
	var rows []struct {
		Benchmark string
		Old       int `json:"baseline_samples"`
		New       int `json:"candidate_samples"`
	}
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Benchmark != "BenchmarkA-2" || rows[0].New != 0 || rows[1].Benchmark != "BenchmarkA-4" || rows[1].Old != 0 || rows[2].Old != 2 || rows[2].New != 1 {
		t.Fatal(out.String())
	}
	out.Reset()
	status, err = run(t.Context(), []string{"list", before, dir}, &out, io.Discard)
	if err == nil || status != 2 || out.Len() != 0 {
		t.Fatal(status, err)
	}
}
