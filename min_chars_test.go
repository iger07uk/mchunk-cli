package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunDropsChunksBelowMinChars(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "small.md")
	if err := os.WriteFile(path, []byte("# Tiny\n\nshort body\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	if err := run([]string{"--min-chars", "1000", dir}, &out, &errBuf); err != nil {
		t.Fatalf("run: %v (%s)", err, errBuf.String())
	}
	if out.Len() != 0 {
		t.Fatalf("expected no chunks, got %q", out.String())
	}

	out.Reset()
	if err := run([]string{"--min-chars", "1", dir}, &out, &errBuf); err != nil {
		t.Fatalf("run: %v (%s)", err, errBuf.String())
	}
	if out.Len() == 0 {
		t.Fatal("expected one chunk to survive the filter")
	}
}
