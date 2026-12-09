package cst

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestReadSyntaxTreeNamesTheElementItRefuses(t *testing.T) {
	cases := map[string]struct{ body, want string }{
		"a malformed clause in an edge": {
			body: `{"kind":"edge","line":7,"col":1,"src":"a","dst":"b","event":{"line":7,"col":7,"text":"E","channel":"E","fields":[]},"segments":[{"line":7,"col":9,"guard":{"line":7,"col":11,"text":"@ne(x)"},"post":null}]}`,
			want: `the edge at line 7: the clause "@ne(x)": `,
		},
		"a tree in a pragma other than !include": {
			body: `{"kind":"pragma","line":2,"col":1,"name":"define","arg":"X","tree":{"kind":"csdf-syntax-tree","version":5,"name":"","line":1,"col":1,"body":[]}}`,
			want: "the pragma at line 2: !define holds a tree; only an !include does",
		},
		"an element of unknown kind": {
			body: `{"kind":"bogus","line":3,"col":1}`,
			want: "the bogus at line 3: an element of unknown kind",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Arrange
			raw := `{"kind":"csdf-syntax-tree","version":5,"name":"","line":1,"col":1,"body":[` + c.body + `]}`

			// Act
			_, err := ReadSyntaxTree(strings.NewReader(raw))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

// A resolved !include carries the tree of the file it names, written in
// full, and reads back with it.
func TestReadSyntaxTreeReadsBackAnIncludedTree(t *testing.T) {
	// Arrange
	included := &SyntaxTree{Pos: Pos{Line: 1, Col: 1}, Path: "local/A.puml", Name: "A", Body: []Element{
		&StateSyntax{Pos: Pos{Line: 2, Col: 1}, ID: "s0", Label: "S"},
	}}
	tree := &SyntaxTree{Pos: Pos{Line: 1, Col: 1}, Name: "G", Body: []Element{
		&PragmaSyntax{Pos: Pos{Line: 2, Col: 3}, Name: "include", Arg: "local/A.puml", Tree: included},
	}}
	want, err := MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}

	// Act
	back, err := ReadSyntaxTree(bytes.NewReader(want))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(tree, back); diff != "" {
		t.Error(diff)
	}
	if !strings.Contains(string(want), `"arg":"local/A.puml","tree":{"kind":"csdf-syntax-tree","version":5,"path":"local/A.puml"`) {
		t.Errorf("want the included tree after the path written, got %s", want)
	}
}

func TestTheSyntaxTreeJSONOfVersion3IsRefused(t *testing.T) {
	// Execute: version 3 knows no lint_disable element.
	_, err := ReadSyntaxTree(strings.NewReader(`{"kind":"csdf-syntax-tree","version":3,"body":[]}`))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "want kind \"csdf-syntax-tree\" version 5") {
		t.Errorf("want version 3 refused, got %v", err)
	}
}
