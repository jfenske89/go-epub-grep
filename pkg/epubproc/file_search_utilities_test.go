package epubproc

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// TestScanTextFileWithPool verifies that the scanner pool implementation
// correctly processes text files and finds pattern matches.
func TestScanTextFileWithPool(t *testing.T) {
	// prepare test data
	testText := "This is line 1\nThis contains pattern\nThis is line 3\nAnother pattern here\nFinal line"
	reader := strings.NewReader(testText)

	// compile a test pattern
	pattern, err := regexp.Compile("pattern")
	if err != nil {
		t.Fatalf("Failed to compile pattern: %v", err)
	}

	// test without context
	matches, err := scanTextFile(reader, pattern, "test.txt", 0)
	if err != nil {
		t.Fatalf("Unexpected scan error: %v", err)
	}

	// verify we found the expected matches
	expectedMatches := 2
	if len(matches) != expectedMatches {
		t.Errorf("Expected %d matches, got %d", expectedMatches, len(matches))
	}

	// verify match content
	if !strings.Contains(matches[0].Line, "contains pattern") {
		t.Errorf("First match should contain 'contains pattern', got: %s", matches[0].Line)
	}

	if !strings.Contains(matches[1].Line, "Another pattern here") {
		t.Errorf("Second match should contain 'Another pattern here', got: %s", matches[1].Line)
	}

	// verify filename is set correctly
	for _, match := range matches {
		if match.FileName != "test.txt" {
			t.Errorf("Expected filename 'test.txt', got: %s", match.FileName)
		}
	}
}

// TestScanTextFileWithContext verifies that context lines work correctly with the pool.
func TestScanTextFileWithContext(t *testing.T) {
	testText := "Before line\nThis contains target\nAfter line"
	reader := strings.NewReader(testText)

	pattern, err := regexp.Compile("target")
	if err != nil {
		t.Fatalf("Failed to compile pattern: %v", err)
	}

	// test with 1 line of context
	matches, err := scanTextFile(reader, pattern, "test.txt", 1)
	if err != nil {
		t.Fatalf("Unexpected scan error: %v", err)
	}

	if len(matches) != 1 {
		t.Fatalf("Expected 1 match, got %d", len(matches))
	}

	// should include before and after lines
	expectedLines := []string{"Before line", "This contains target", "After line"}
	fullMatch := matches[0].Line

	for _, expectedLine := range expectedLines {
		if !strings.Contains(fullMatch, expectedLine) {
			t.Errorf("Match should contain '%s', got: %s", expectedLine, fullMatch)
		}
	}
}

// TestScanHTMLFileWithPool verifies that the HTML tokenizer pool implementation
// correctly processes HTML files and finds pattern matches.
func TestScanHTMLFileWithPool(t *testing.T) {
	// test HTML with various tags
	testHTML := `<html><body>
		<p>This is paragraph one with target word.</p>
		<div>This is a div with another target.</div>
		<h1>Header without match</h1>
		<span>Inline text with target</span>
	</body></html>`

	reader := strings.NewReader(testHTML)
	pattern, err := regexp.Compile("target")
	if err != nil {
		t.Fatalf("Failed to compile pattern: %v", err)
	}

	// test without context
	ctx := context.Background()
	matches, err := scanHTMLFile(ctx, reader, pattern, "test.html", 0)
	if err != nil {
		t.Fatalf("Unexpected scan error: %v", err)
	}

	// should find 3 matches (paragraph, div, and span)
	expectedMatches := 3
	if len(matches) != expectedMatches {
		t.Errorf("Expected %d matches, got %d", expectedMatches, len(matches))
		for i, match := range matches {
			t.Logf("Match %d: %s", i, match.Line)
		}
	}

	// verify filename is set correctly
	for _, match := range matches {
		if match.FileName != "test.html" {
			t.Errorf("Expected filename 'test.html', got: %s", match.FileName)
		}
	}
}

// TestScanHTMLFileWithContext verifies that context lines work correctly with HTML parsing.
func TestScanHTMLFileWithContext(t *testing.T) {
	testHTML := `<html><body>
		<p>Before paragraph</p>
		<p>This contains the target word</p>
		<p>After paragraph</p>
	</body></html>`

	reader := strings.NewReader(testHTML)
	pattern, err := regexp.Compile("target")
	if err != nil {
		t.Fatalf("Failed to compile pattern: %v", err)
	}

	// test with 1 line of context
	ctx := context.Background()
	matches, err := scanHTMLFile(ctx, reader, pattern, "test.html", 1)
	if err != nil {
		t.Fatalf("Unexpected scan error: %v", err)
	}

	if len(matches) != 1 {
		t.Fatalf("Expected 1 match, got %d", len(matches))
	}

	// should include before and after paragraphs
	fullMatch := matches[0].Line
	if !strings.Contains(fullMatch, "Before paragraph") {
		t.Errorf("Match should contain 'Before paragraph', got: %s", fullMatch)
	} else if !strings.Contains(fullMatch, "target word") {
		t.Errorf("Match should contain 'target word', got: %s", fullMatch)
	} else if !strings.Contains(fullMatch, "After paragraph") {
		t.Errorf("Match should contain 'After paragraph', got: %s", fullMatch)
	}
}

// TestGetFileType verifies file type detection.
func TestGetFileType(t *testing.T) {
	tests := []struct {
		filename string
		expected fileType
	}{
		{"test.txt", fileTypeText},
		{"page.html", fileTypeHTML},
		{"content.xhtml", fileTypeHTML},
		{"metadata.xml", fileTypeHTML},
		{"image.png", fileTypeOther},
		{"", fileTypeOther},
		{"test", fileTypeOther},
	}

	for _, test := range tests {
		result := getFileType(test.filename)
		if result != test.expected {
			t.Errorf("getFileType(%s): expected %d, got %d", test.filename, test.expected, result)
		}
	}
}

// TestShouldSkipFile verifies file skipping logic.
func TestShouldSkipFile(t *testing.T) {
	tests := []struct {
		filename string
		expected bool
	}{
		{"mimetype", true},
		{"META-INF/container.xml", true},
		{"cover.xhtml", true},
		{"toc.xhtml", true},
		{"sample_chapter.html", true},
		{"ads.xhtml", true},
		{"content/chapter1.xhtml", false},
		{"text/page1.txt", false},
		{"", false},
	}

	for _, test := range tests {
		result := shouldSkipFile(test.filename)
		if result != test.expected {
			t.Errorf("shouldSkipFile(%s): expected %t, got %t", test.filename, test.expected, result)
		}
	}
}

// TestMatchesMetadataFilters verifies metadata filtering logic.
func TestMatchesMetadataFilters(t *testing.T) {
	metadata := Metadata{
		Title:   "Test Book",
		Authors: []string{"John Doe", "Jane Smith"},
		Series:  "Test Series",
	}

	tests := []struct {
		name     string
		filters  *SearchRequestFilters
		expected bool
	}{
		{
			name:     "No filters",
			filters:  &SearchRequestFilters{},
			expected: true,
		},
		{
			name: "Author match",
			filters: &SearchRequestFilters{
				AuthorEquals: "John Doe",
			},
			expected: true,
		},
		{
			name: "Author no match",
			filters: &SearchRequestFilters{
				AuthorEquals: "Unknown Author",
			},
			expected: false,
		},
		{
			name: "Title match",
			filters: &SearchRequestFilters{
				TitleEquals: "Test Book",
			},
			expected: true,
		},
		{
			name: "Title no match",
			filters: &SearchRequestFilters{
				TitleEquals: "Different Book",
			},
			expected: false,
		},
		{
			name: "Series match",
			filters: &SearchRequestFilters{
				SeriesEquals: "Test Series",
			},
			expected: true,
		},
		{
			name: "Multiple filters match",
			filters: &SearchRequestFilters{
				AuthorEquals: "Jane Smith",
				TitleEquals:  "Test Book",
			},
			expected: true,
		},
		{
			name: "Multiple filters partial match",
			filters: &SearchRequestFilters{
				AuthorEquals: "John Doe",
				TitleEquals:  "Wrong Book",
			},
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			matchers, err := newFilterMatchers(test.filters)
			if err != nil {
				t.Fatalf("newFilterMatchers failed: %v", err)
			}

			result := matchesMetadataFilters(metadata, test.filters, matchers)
			if result != test.expected {
				t.Errorf("Expected %t, got %t", test.expected, result)
			}
		})
	}
}

// TestMatchesMetadataFiltersWordMode verifies word-boundary metadata filtering (FilterMatchWord).
func TestMatchesMetadataFiltersWordMode(t *testing.T) {
	metadata := Metadata{
		Title:   "The Fellowship of the Ring",
		Authors: []string{"J.R.R. Tolkien", "José Saramago"},
		Series:  "The Lord of the Rings,",
	}

	tests := []struct {
		name     string
		filters  *SearchRequestFilters
		expected bool
	}{
		{
			name:     "Whole-word match at end of field",
			filters:  &SearchRequestFilters{AuthorEquals: "Tolkien", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "Case-insensitive whole-word match",
			filters:  &SearchRequestFilters{AuthorEquals: "TOLKIEN", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "Partial-word substring does not match",
			filters:  &SearchRequestFilters{AuthorEquals: "tolk", MatchMode: FilterMatchWord},
			expected: false,
		},
		{
			name:     "Full exact string still matches in word mode",
			filters:  &SearchRequestFilters{AuthorEquals: "J.R.R. Tolkien", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "Multi-word phrase bounded by word boundaries on both ends",
			filters:  &SearchRequestFilters{AuthorEquals: "R. Tolkien", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "Contiguous multi-word phrase matches title",
			filters:  &SearchRequestFilters{TitleEquals: "Fellowship of the Ring", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "Non-contiguous tokens do not match as a phrase",
			filters:  &SearchRequestFilters{TitleEquals: "Fellowship Ring", MatchMode: FilterMatchWord},
			expected: false,
		},
		{
			name:     "Punctuation-adjacent boundary at end of series string",
			filters:  &SearchRequestFilters{SeriesEquals: "Rings", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "Unicode letter boundary",
			filters:  &SearchRequestFilters{AuthorEquals: "Saramago", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "Regex metacharacters in filter value are treated literally",
			filters:  &SearchRequestFilters{TitleEquals: "The Fellowship of the Ring.", MatchMode: FilterMatchWord},
			expected: false,
		},
		{
			name:     "Multi-author slice: match on any single author",
			filters:  &SearchRequestFilters{AuthorEquals: "Saramago", MatchMode: FilterMatchWord},
			expected: true,
		},
		{
			name:     "No match on unrelated word",
			filters:  &SearchRequestFilters{AuthorEquals: "Rowling", MatchMode: FilterMatchWord},
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			matchers, err := newFilterMatchers(test.filters)
			if err != nil {
				t.Fatalf("newFilterMatchers failed: %v", err)
			}

			result := matchesMetadataFilters(metadata, test.filters, matchers)
			if result != test.expected {
				t.Errorf("Expected %t, got %t", test.expected, result)
			}
		})
	}
}

// dataThenErrorReader returns its data once and then fails, like a damaged zip entry that is read halfway.
type dataThenErrorReader struct {
	data string
	done bool
}

func (r *dataThenErrorReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, errors.New("read failed")
	}
	r.done = true
	return copy(p, r.data), nil
}

// TestScanTextFileErrors verifies that a read error fails the scan instead of returning partial matches, which
// would look like complete results.
func TestScanTextFileErrors(t *testing.T) {
	pattern := regexp.MustCompile("test")

	for _, contextLines := range []int{0, 1} {
		t.Run(fmt.Sprintf("NoDataContext%d", contextLines), func(t *testing.T) {
			matches, err := scanTextFile(&errorReader{}, pattern, "test.txt", contextLines)

			if err == nil {
				t.Fatal("Expected an error when nothing could be read")
			}
			if len(matches) != 0 {
				t.Errorf("Expected no matches when nothing could be read, got %v", matches)
			}
		})

		t.Run(fmt.Sprintf("MatchesBeforeErrorContext%d", contextLines), func(t *testing.T) {
			reader := &dataThenErrorReader{data: "first test line\nsecond line\n"}

			matches, err := scanTextFile(reader, pattern, "test.txt", contextLines)

			if err == nil {
				t.Fatal("Expected the read error to be returned")
			}
			if len(matches) != 0 {
				t.Errorf("Expected no partial matches after a read error, got %+v", matches)
			}
		})
	}
}

// TestScanHTMLFileErrors tests error handling in scanHTMLFile
func TestScanHTMLFileErrors(t *testing.T) {
	// test with context cancellation during HTML parsing
	t.Run("ContextCancellation", func(t *testing.T) {
		// create HTML that will take some time to process
		var largeHTML strings.Builder
		largeHTML.WriteString("<html><body>")
		for range 200 {
			largeHTML.WriteString("<p>Some content here</p>")
		}
		largeHTML.WriteString("</body></html>")

		reader := strings.NewReader(largeHTML.String())
		pattern, _ := regexp.Compile("content")

		// create context that cancels immediately
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		matches, err := scanHTMLFile(ctx, reader, pattern, "test.html", 0)

		// the cancelled context must be returned as an error, not as "no matches"
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Expected context.Canceled, got %v", err)
		}
		if matches != nil {
			t.Errorf("Expected nil matches on cancelled context, got %v", matches)
		}
	})

	// a read error mid-stream must be returned, not swallowed into partial matches
	t.Run("ReadError", func(t *testing.T) {
		pattern := regexp.MustCompile("content")

		matches, err := scanHTMLFile(context.Background(), &errorReader{}, pattern, "test.html", 0)

		if err == nil {
			t.Fatal("Expected the read error to be returned")
		}
		if len(matches) != 0 {
			t.Errorf("Expected no partial matches, got %+v", matches)
		}
	})

	// test with malformed HTML that causes tokenizer errors
	t.Run("MalformedHTML", func(t *testing.T) {
		// HTML with unclosed tags and other issues
		malformedHTML := "<html><body><p>Unclosed paragraph<div><span>Nested"
		reader := strings.NewReader(malformedHTML)
		pattern, _ := regexp.Compile("paragraph")

		matches, err := scanHTMLFile(context.Background(), reader, pattern, "test.html", 0)
		// the html tokenizer is lenient about unclosed tags, so malformed HTML is not an error
		if err != nil {
			t.Fatalf("Unexpected error for malformed HTML: %v", err)
		}
		// should handle malformed HTML gracefully and still find matches
		if len(matches) == 0 {
			t.Error("Expected to handle malformed HTML and find matches")
		}
	})
}

// errorReader is a helper that always returns an error when Read is called
type errorReader struct{}

func (er *errorReader) Read(p []byte) (n int, err error) {
	return 0, fmt.Errorf("simulated read error")
}
