package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseHeading(t *testing.T) {
	cases := []struct {
		in    string
		level int
		title string
		ok    bool
	}{
		{"# Intro", 1, "Intro", true},
		{"### Deep dive ###", 3, "Deep dive", true},
		{"#NoSpace", 0, "", false},
		{"####### seven", 0, "", false},
		{"plain text", 0, "", false},
		{"#", 0, "", false},
	}
	for _, tc := range cases {
		level, title, ok := parseHeading(tc.in)
		if ok != tc.ok || level != tc.level || title != tc.title {
			t.Fatalf("parseHeading(%q) = %d, %q, %v; want %d, %q, %v", tc.in, level, title, ok, tc.level, tc.title, tc.ok)
		}
	}
}

func TestSplitSectionsKeepsOffsets(t *testing.T) {
	src := "# One\n\nfirst\n\n## Two\n\nsecond\n"
	sections := splitSections(src)
	if len(sections) != 2 {
		t.Fatalf("want 2 sections, got %d", len(sections))
	}
	for _, sec := range sections {
		if src[sec.start:sec.end] != sec.text {
			t.Fatalf("offsets %d:%d do not match section text %q", sec.start, sec.end, sec.text)
		}
	}
}

func TestSplitDocumentBudget(t *testing.T) {
	src := "# Long\n\n" + strings.Repeat("alpha beta gamma delta.\n\n", 12)
	chunks, err := SplitDocument("doc.md", src, 120)
	if err != nil {
		t.Fatalf("SplitDocument: %v", err)
	}
	if len(chunks) < 2 {
		t.Fatalf("want multiple chunks, got %d", len(chunks))
	}
	for _, chunk := range chunks {
		if chunk.Chars > 120 {
			t.Fatalf("chunk of %d bytes exceeds budget", chunk.Chars)
		}
		if src[chunk.Start:chunk.End] != chunk.Text {
			t.Fatalf("offsets %d:%d do not match chunk text", chunk.Start, chunk.End)
		}
	}
}

func TestSplitDocumentRejectsZeroBudget(t *testing.T) {
	if _, err := SplitDocument("doc.md", "# a\n", 0); !errors.Is(err, ErrMaxChars) {
		t.Fatalf("want ErrMaxChars, got %v", err)
	}
}

func TestRunEmitsJSONL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("# Title\n\nbody text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errBuf bytes.Buffer
	if err := run([]string{"--max-chars", "40", dir}, &out, &errBuf); err != nil {
		t.Fatalf("run: %v (%s)", err, errBuf.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("want 1 chunk, got %d", len(lines))
	}
	var chunk Chunk
	if err := json.Unmarshal([]byte(lines[0]), &chunk); err != nil {
		t.Fatalf("decode chunk: %v", err)
	}
	if chunk.Path != path || chunk.Heading != "Title" || chunk.Level != 1 {
		t.Fatalf("unexpected chunk: %+v", chunk)
	}
}
