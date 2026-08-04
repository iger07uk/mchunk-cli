package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	maxChars := flag.Int("max-chars", 1500, "hard upper bound on chunk size in bytes")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: mchunk [flags] <file.md>")
		os.Exit(2)
	}
	path := flag.Arg(0)
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mchunk:", err)
		os.Exit(1)
	}
	chunks, err := SplitDocument(path, string(data), *maxChars)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mchunk:", err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for _, chunk := range chunks {
		if err := enc.Encode(chunk); err != nil {
			fmt.Fprintln(os.Stderr, "mchunk:", err)
			os.Exit(1)
		}
	}
}
