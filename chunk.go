package main

import (
	"bufio"
	"bytes"
	"errors"
	"strings"
)

// Chunk is a contiguous slice of a Markdown document, bounded by headings or
// by the configured byte budget.
type Chunk struct {
	Path    string `json:"path"`
	Heading string `json:"heading"`
	Level   int    `json:"level"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Chars   int    `json:"chars"`
	Text    string `json:"text"`
}

// ErrMaxChars is returned when the chunk budget is not positive.
var ErrMaxChars = errors.New("max-chars must be positive")

type section struct {
	heading string
	level   int
	start   int
	end     int
	text    string
}

// scanKeepNewline splits on '\n' and reports the delimiter length so callers
// can advance a byte offset without rescanning the source.
func scanKeepNewline(data []byte, atEOF bool) (int, []byte, error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// parseHeading returns the level and title of an ATX heading line.
func parseHeading(line string) (int, string, bool) {
	trimmed := strings.TrimRight(line, " \t")
	if !strings.HasPrefix(trimmed, "#") {
		return 0, "", false
	}
	level := 0
	for level < len(trimmed) && trimmed[level] == '#' {
		level++
	}
	if level > 6 || level >= len(trimmed) {
		return 0, "", false
	}
	if trimmed[level] != ' ' && trimmed[level] != '\t' {
		return 0, "", false
	}
	title := strings.TrimSpace(trimmed[level:])
	if strings.HasSuffix(title, "#") {
		stripped := strings.TrimRight(title, "#")
		if stripped == "" || strings.HasSuffix(stripped, " ") {
			title = strings.TrimSpace(stripped)
		}
	}
	if title == "" {
		return 0, "", false
	}
	return level, title, true
}

// splitSections groups the document into heading delimited sections. Text
// before the first heading becomes a section with an empty title.
func splitSections(src string) []section {
	var out []section
	sc := bufio.NewScanner(strings.NewReader(src))
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	sc.Split(scanKeepNewline)

	offset := 0
	cur := section{start: 0}
	var body strings.Builder

	flush := func(end int) {
		if body.Len() == 0 {
			return
		}
		cur.end = end
		cur.text = body.String()
		out = append(out, cur)
		body.Reset()
	}

	for sc.Scan() {
		line := sc.Text()
		advance := len(line) + 1
		if offset+len(line) >= len(src) {
			advance = len(line)
		}
		if level, title, ok := parseHeading(line); ok {
			flush(offset)
			cur = section{heading: title, level: level, start: offset}
		}
		body.WriteString(line)
		if advance > len(line) {
			body.WriteString("\n")
		}
		offset += advance
	}
	flush(offset)
	return out
}

// SplitDocument returns one chunk per heading section.
func SplitDocument(path, src string, maxChars int) ([]Chunk, error) {
	if maxChars <= 0 {
		return nil, ErrMaxChars
	}
	var chunks []Chunk
	for _, sec := range splitSections(src) {
		chunks = append(chunks, Chunk{
			Path:    path,
			Heading: sec.heading,
			Level:   sec.level,
			Start:   sec.start,
			End:     sec.end,
			Chars:   len(sec.text),
			Text:    sec.text,
		})
	}
	return chunks, nil
}
