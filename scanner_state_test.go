package tree_sitter_test

import (
	"strings"
	"testing"

	. "github.com/gortexhq/go-tree-sitter"
	"github.com/gortexhq/go-tree-sitter/internal/growingstate"
	tree_sitter_go "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

// An external scanner may keep a state of up to 1024 bytes. A parse that needs
// a longer one ends without a tree, and the parser stays usable.
func TestScannerStateLength(t *testing.T) {
	const limit = 1024
	growing := NewLanguage(growingstate.Language())
	parser := NewParser()
	defer parser.Close()

	parse := func(source string) *Tree {
		t.Helper()
		if err := parser.SetLanguage(growing); err != nil {
			t.Fatal(err)
		}
		return parser.Parse([]byte(source), nil)
	}
	checkParses := func(source string, tokens uint) {
		t.Helper()
		tree := parse(source)
		if tree == nil {
			t.Fatal("no tree for a state within the limit")
		}
		defer tree.Close()
		root := tree.RootNode()
		if root.HasError() || root.Kind() != "source" || root.ChildCount() != tokens || root.EndByte() != uint(len(source)) {
			t.Fatalf("wrong tree: %.80s", root.ToSexp())
		}
	}

	for _, entry := range []struct {
		name    string
		source  string
		tokens  uint
		tooLong bool
	}{
		{"empty state", strings.Repeat(".", 5000), 5000, false},
		{"grows to the limit", strings.Repeat("b", limit), limit, false},
		{"stays at the limit", strings.Repeat("b", limit) + strings.Repeat(".", 5000), limit + 5000, false},
		{"one byte too long", strings.Repeat("b", limit+1), 0, true},
		{"two bytes too long", strings.Repeat("b", limit-3) + "(b)", 0, true},
		{"emptied in time", strings.Repeat(strings.Repeat("b", limit)+"-", 20), 20 * (limit + 1), false},
		{"name at the limit", "(" + strings.Repeat("n", limit/4) + ")", 1, false},
		{"name one letter too long", "(" + strings.Repeat("n", limit/4+1) + ")", 0, true},
		{"long name", "(" + strings.Repeat("n", 100_000) + ")", 0, true},
		{"very long name", "(" + strings.Repeat("n", 8<<20) + ")", 0, true},
		{"long name after a full state", strings.Repeat("b", limit) + "(" + strings.Repeat("n", 100_000) + ")", 0, true},
		{"long names one after the other", strings.Repeat("("+strings.Repeat("n", limit/4)+")-", 500), 1000, false},
	} {
		t.Run(entry.name, func(t *testing.T) {
			if !entry.tooLong {
				checkParses(entry.source, entry.tokens)
				return
			}
			if tree := parse(entry.source); tree != nil {
				tree.Close()
				t.Fatal("got a tree for a state above the limit")
			}

			// The same parser goes on with the same language and with another.
			checkParses("b.b-(name)", 5)
			if err := parser.SetLanguage(NewLanguage(tree_sitter_go.Language())); err != nil {
				t.Fatal(err)
			}
			tree := parser.Parse([]byte("package a\n"), nil)
			if tree == nil {
				t.Fatal("no tree after a state above the limit")
			}
			defer tree.Close()
			if got := tree.RootNode().ToSexp(); got != "(source_file (package_clause (package_identifier)))" {
				t.Fatalf("wrong tree after a state above the limit: %s", got)
			}
		})
	}
}

// A new parse of a changed text reuses the old tree, and the old tree has to
// survive a parse that ends early.
func TestScannerStateTooLongAfterEdit(t *testing.T) {
	parser := NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(NewLanguage(growingstate.Language())); err != nil {
		t.Fatal(err)
	}
	source := strings.Repeat("b", 1000)
	old := parser.Parse([]byte(source), nil)
	if old == nil {
		t.Fatal("no tree")
	}
	defer old.Close()

	edited := old.Clone()
	defer edited.Close()
	edited.Edit(&InputEdit{
		StartByte: 1000, OldEndByte: 1000, NewEndByte: 1100,
		StartPosition: NewPoint(0, 1000), OldEndPosition: NewPoint(0, 1000), NewEndPosition: NewPoint(0, 1100),
	})
	if tree := parser.Parse([]byte(source+strings.Repeat("b", 100)), edited); tree != nil {
		tree.Close()
		t.Fatal("got a tree for a state above the limit")
	}
	if got := old.RootNode().ChildCount(); got != 1000 {
		t.Fatalf("old tree has %d children", got)
	}
	tree := parser.Parse([]byte(source), nil)
	if tree == nil {
		t.Fatal("no tree after a state above the limit")
	}
	defer tree.Close()
	if got := tree.RootNode().ChildCount(); got != 1000 {
		t.Fatalf("new tree has %d children", got)
	}
}

// A scanner that does not see the end of the text would never return. The parse
// ends without a tree, and the parser stays usable.
func TestScannerThatMissesTheEnd(t *testing.T) {
	growing, golang := NewLanguage(growingstate.Language()), NewLanguage(tree_sitter_go.Language())
	parser := NewParser()
	defer parser.Close()
	check := func(language *Language, source, want string) {
		t.Helper()
		if err := parser.SetLanguage(language); err != nil {
			t.Fatal(err)
		}
		tree := parser.Parse([]byte(source), nil)
		if tree == nil {
			if want != "" {
				t.Fatalf("no tree for %q", source)
			}
			return
		}
		defer tree.Close()
		if got := tree.RootNode().ToSexp(); got != want {
			t.Fatalf("wrong tree for %q: %s", source, got)
		}
	}
	for _, source := range []string{"/", "b.(name)/text", "*"} {
		check(growing, source, "")
		check(growing, "b/text\n.", "(source (token) (token) (token))")
		check(growing, source, "")
		check(golang, "package a\n", "(source_file (package_clause (package_identifier)))")
	}
	check(growing, "+", "(source (token))")

	// The end can also be the end of a part of the text.
	if err := parser.SetLanguage(growing); err != nil {
		t.Fatal(err)
	}
	if err := parser.SetIncludedRanges([]Range{{StartByte: 0, EndByte: 3, EndPoint: NewPoint(0, 3)}}); err != nil {
		t.Fatal(err)
	}
	if tree := parser.Parse([]byte("/ab\n."), nil); tree != nil {
		tree.Close()
		t.Fatal("got a tree")
	}
}
