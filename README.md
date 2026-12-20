# go-epub-search

<p align="center">
  <img src="./logo.png" alt="Go ePUB grep" width="100" height="auto">
</p>

A tool to search the content of ePub files. Also includes a Go library for advanced integrations.

## Features

- Regular expression support
- Metadata support: title, authors, series, identifiers (ISBN, ASIN, DOI)
- High-performance multi-threaded processing for large collections
- Optionally filter results by author, title, series, or specific files
- Configurable context lines around matches for better readability
- Structured JSON output suitable for API integration and web applications

## Installation

### Using `go install`

```bash
go install github.com/jfenske89/go-epub-grep/cmd/epub-search@latest
```

This installs the `epub-search` binary to your `$GOPATH/bin` directory. Make sure that directory is in your `$PATH`.

### Using Docker

See the [Docker](#docker) section below.

## CLI Usage

### Basic Search

```bash
# Simple text search
epub-search search \
  -d /path/to/epubs \
  -p "search term"

# Case-insensitive search with context
epub-search search \
  -d /path/to/epubs \
  -p "Holmes" \
  --ignore-case \
  --context 2
```

### Regular Expression Search

```bash
# Regex pattern matching
epub-search search \
  -d /path/to/epubs \
  -p "Holmes|Watson" \
  --regex

# Complex pattern with case sensitivity
epub-search search \
  -d /path/to/epubs \
  -p "\b[A-Z][a-z]+\s+Holmes\b" \
  --regex \
  --context 1
```

### Metadata-Based Filtering

```bash
# Search with metadata extraction
epub-search search \
  -d /path/to/epubs \
  -p "mystery" \
  --extract-metadata

# Filter by specific author
epub-search search \
  -d /path/to/epubs \
  -p "detective" \
  --extract-metadata \
  --author "Arthur Conan Doyle"

# Filter by title and series
epub-search search \
  -d /path/to/epubs \
  -p "London" \
  --extract-metadata \
  --title "A Study in Scarlet"

# Whole-word matching: matches "Arthur Conan Doyle" without the full name
epub-search search \
  -d /path/to/epubs \
  -p "detective" \
  --extract-metadata \
  --author "Doyle" \
  --filter-match word
```

By default (`--filter-match exact`), `--author`, `--series`, and `--title` require an exact, case-insensitive match
against the full metadata field. `--filter-match word` instead matches if the filter value appears as a whole word (or
contiguous phrase) within the field, case-insensitively — so `--author "Doyle"` matches metadata author
`Arthur Conan Doyle`, but `--author "Doy"` does not, since it isn't a whole word.

### Performance Options

```bash
# Multi-threaded processing
epub-search search \
  -d /path/to/epubs \
  -p "text" \
  --threads 8

# Search specific files only
epub-search search \
  -d /path/to/epubs \
  -p "pattern" \
  --files-in "book1.epub,book2.epub"
```

### Command-Line Options

| Flag                 | Short | Description                                              | Required |
| -------------------- | ----- | -------------------------------------------------------- | -------- |
| `--directory`        | `-d`  | Directory containing ePUB files                          | ✓        |
| `--pattern`          | `-p`  | Search pattern (text or regex)                           | ✓        |
| `--regex`            |       | Treat pattern as regular expression                      |          |
| `--ignore-case`      | `-i`  | Case-insensitive search (plain text and `--regex`)       |          |
| `--context`          | `-c`  | Number of context lines around matches                   |          |
| `--threads`          | `-t`  | Maximum worker threads (default: CPU cores)              |          |
| `--extract-metadata` |       | Extract and include metadata in results                  |          |
| `--author`           |       | Filter by author (requires --extract-metadata)           |          |
| `--series`           |       | Filter by series (requires --extract-metadata)           |          |
| `--title`            |       | Filter by title (requires --extract-metadata)            |          |
| `--filter-match`     |       | Metadata filter matching mode: `exact` (default), `word` |          |
| `--files-in`         |       | Filter to specific ePUB files                            |          |
| `--pretty`           |       | Pretty-print JSON output                                 |          |

## Output Format

All commands output structured JSON. Example:

```json
{
  "results": [
    {
      "path": "The Adventures of Sherlock Holmes - Arthur Conan Doyle.epub",
      "metadata": {
        "title": "The Adventures of Sherlock Holmes",
        "authors": ["Arthur Conan Doyle"],
        "genres": [
          "Holmes, Sherlock (Fictitious character) -- Fiction",
          "Private investigators -- England -- Fiction",
          "Detective and mystery stories, English"
        ],
        "series": "",
        "seriesPosition": 0,
        "yearReleased": 1999,
        "identifiers": {
          "uri": "http://www.gutenberg.org/1661"
        }
      },
      "matches": [
        {
          "line": "when you have excluded the impossible, whatever remains, however improbable, must be the truth",
          "fileName": "OEBPS/1700050369960564526_1661-h-11.htm.xhtml",
          "metadata": {
            "chapter": "XI. THE ADVENTURE OF THE BERYL CORONET"
          }
        }
      ]
    }
  ],
  "summary": {
    "totalFiles": 1,
    "totalMatches": 1
  }
}
```

## Docker

### Building and Running with Docker

```bash
# Build the Docker image
docker build -t ghcr.io/jfenske89/go-epub-grep:latest .

# Run a search
docker run --rm -it -v $(pwd)/public-domain:/books \
      ghcr.io/jfenske89/go-epub-grep:latest \
       search -d /books \
      -p 'Holmes' \
      --ignore-case \
      --context 2 \
      --pretty
```

## Development

### Building and Testing

```bash
# Install development dependencies
task install-tools

# Run tests
task test

# Run benchmarks
task bench

# Lint code
task lint

# Format code
task fmt

# Build binary
task build
```

### Testing

The project includes end-to-end tests:

```bash
# Run the test suite with sample ePUBs
./test_cli.sh

# Run with custom ePUB directory
./test_cli.sh --directory /path/to/test/epubs

# Verbose output for debugging
./test_cli.sh --verbose
```

## Contributing

This project follows Go best practices and emphasizes:

- Clean, performant code
- Comprehensive documentation
- Concurrent-safe operations
- Memory-efficient processing
- Extensive test coverage

## AI Use Disclaimer

This project is developed with the help of an AI coding agent.

How it is used:

- The agent helps with planning, code review, tests, documentation, and code changes when the maintainer asks for them.
- The maintainer reviews and is responsible for all changes. AI output is not trusted without review, tests, and
  linting.
- The agent stages, commits, and pushes only when the maintainer asks. It never force pushes or rewrites history on its
  own.
- Read-only review agents check security, performance, Go conventions, and test quality. They report findings and do not
  edit files.
- A separate test-writing agent edits only test files and test fixtures.

The rules for these tools are public in the repository:

- [`AGENTS.md`](./AGENTS.md): project instructions for the agent
- [`.vibe/`](./.vibe/): agent permissions, hooks, and subagent definitions
- [`.agents/skills/`](./.agents/skills/): the Go conventions skill

AI tools can make mistakes. If you find a bug or a problem in the code, please open an issue.
