# mchunk-cli

Heading-aware Markdown chunker. Each document is cut at ATX headings, then
oversized sections are split on paragraph boundaries so no record exceeds the
byte budget. Output is JSONL with exact byte offsets into the source file.

## Quick start

```sh
go install github.com/iger07uk/mchunk-cli@latest
mchunk docs/ --max-chars 1500 > chunks.jsonl
```

Sample run on a two-heading file with a small budget:

```sh
$ mchunk docs/guide.md --max-chars 80
{"path":"docs/guide.md","heading":"Install","level":2,"start":0,"end":76,"chars":76,"text":"## Install\n\nGrab the binary and put it on your PATH.\n"}
{"path":"docs/guide.md","heading":"Install","level":2,"start":76,"end":131,"chars":55,"text":"Go 1.22 or newer is required to build from source.\n"}
```

## How it works

1. Every file is read once and scanned line by line with `bufio.Scanner`.
2. Lines starting with one to six `#` characters open a new section.
3. Sections larger than `--max-chars` are packed paragraph by paragraph; a
   new chunk starts before the paragraph that would overflow.
4. Each chunk records `start` and `end` byte offsets, so consumers can slice
   the original file and verify the text.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--max-chars` | `1500` | hard byte budget for one chunk |
| `--min-chars` | `0` | drop chunks smaller than this many bytes |
| `--ext` | `.md` | extension collected while walking directories |

Arguments may be files or directories. Directories are walked recursively and
dot directories are skipped; the final file list is sorted for stable output.

## Output format

One JSON object per line with the fields `path`, `heading`, `level`, `start`,
`end`, `chars`, and `text`. The preamble before the first heading is emitted
with an empty `heading` and level `0`.

## Development

```sh
go vet ./...
go test ./...
```

Tests cover heading parsing, offset accuracy, the byte budget, and the CLI
walker. There are no third-party dependencies.

## Limitations

A single paragraph longer than `--max-chars` is emitted whole rather than cut
mid-sentence. Setext headings and heading-like lines inside fenced code blocks
are not recognised. The tool only reads files; it never rewrites them.

## License

MIT. See LICENSE.
