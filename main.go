// Command mchunk splits Markdown documents into heading-aware JSONL chunks.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "mchunk:", err)
		os.Exit(1)
	}
}

type options struct {
	maxChars int
	minChars int
	ext      string
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("mchunk", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opts options
	fs.IntVar(&opts.maxChars, "max-chars", 1500, "hard upper bound on chunk size in bytes")
	fs.IntVar(&opts.minChars, "min-chars", 0, "drop chunks smaller than this many bytes")
	fs.StringVar(&opts.ext, "ext", ".md", "extension collected while walking directories")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if opts.maxChars <= 0 {
		return ErrMaxChars
	}
	targets := fs.Args()
	if len(targets) == 0 {
		return fmt.Errorf("no input paths given")
	}
	files, err := collect(targets, opts.ext)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		chunks, err := SplitDocument(path, string(data), opts.maxChars)
		if err != nil {
			return err
		}
		for _, chunk := range chunks {
			if chunk.Chars < opts.minChars {
				continue
			}
			if err := enc.Encode(chunk); err != nil {
				return err
			}
		}
	}
	return nil
}

// collect expands the argument list into a sorted set of files to chunk.
func collect(targets []string, ext string) ([]string, error) {
	seen := make(map[string]bool)
	var files []string
	add := func(path string) {
		if !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	}
	for _, target := range targets {
		info, err := os.Stat(target)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", target, err)
		}
		if !info.IsDir() {
			add(target)
			continue
		}
		err = filepath.WalkDir(target, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if path != target && strings.HasPrefix(entry.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.EqualFold(filepath.Ext(path), ext) {
				add(path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}
