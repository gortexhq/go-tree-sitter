package tree_sitter_test

import (
	"strings"
	"testing"
	"unicode/utf16"

	. "github.com/gortexhq/go-tree-sitter"
	"github.com/gortexhq/go-tree-sitter/internal/pointer"
	tree_sitter_go "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

// A parse saves values for C to call back with and must release all of them:
// https://github.com/tree-sitter/go-tree-sitter/issues/55
func TestParseReleasesSavedValues(t *testing.T) {
	parser := NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(NewLanguage(tree_sitter_go.Language())); err != nil {
		t.Fatal(err)
	}

	source := []byte("package a\n")
	source16 := utf16.Encode([]rune(string(source)))
	read := func(i int, _ Point) []byte {
		if i < len(source) {
			return source[i:]
		}
		return nil
	}
	read16 := func(i int, _ Point) []uint16 {
		if i < len(source16) {
			return source16[i:]
		}
		return nil
	}
	options := &ParseOptions{ProgressCallback: func(ParseState) bool { return false }}

	for _, entry := range []struct {
		name  string
		parse func() *Tree
	}{
		{"ParseWithOptions", func() *Tree { return parser.ParseWithOptions(read, nil, options) }},
		{"ParseUTF16LEWithOptions", func() *Tree { return parser.ParseUTF16LEWithOptions(read16, nil, options) }},
		{"ParseUTF16BEWithOptions", func() *Tree { return parser.ParseUTF16BEWithOptions(read16, nil, options) }},
		// A custom encoding needs a C decode function. It is never called
		// for an empty text.
		{"ParseCustomEncoding", func() *Tree {
			empty := func(int, Point) []byte { return nil }
			return parser.ParseCustomEncoding(empty, nil, options, nil)
		}},
	} {
		t.Run(entry.name, func(t *testing.T) {
			before := pointer.Len()
			for range 100 {
				tree := entry.parse()
				if tree == nil {
					t.Fatal("parse failed")
				}
				tree.Close()
			}
			if left := pointer.Len() - before; left != 0 {
				t.Errorf("%d saved values left after 100 parses", left)
			}
		})
	}
}

// The C parser keeps the options of a parse until the next one sets its own, so
// releasing them must not leave a later parse calling back into them.
func TestParseAfterReleasedOptions(t *testing.T) {
	parser := NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(NewLanguage(tree_sitter_go.Language())); err != nil {
		t.Fatal(err)
	}

	source := []byte("package a\n" + strings.Repeat("func f() {}\n", 1000))
	read := func(i int, _ Point) []byte {
		if i < len(source) {
			return source[i:]
		}
		return nil
	}
	calls := 0
	cancel := &ParseOptions{ProgressCallback: func(ParseState) bool {
		calls++
		return true
	}}

	if tree := parser.ParseWithOptions(read, nil, cancel); tree != nil {
		t.Fatal("the parse was not cancelled")
	}
	if calls == 0 {
		t.Fatal("the progress callback was not called")
	}
	made := calls

	// Resume the cancelled parse without options.
	tree := parser.Parse(source, nil)
	if tree == nil {
		t.Fatal("parse failed")
	}
	tree.Close()
	if calls != made {
		t.Errorf("released options were called %d more times", calls-made)
	}
}
