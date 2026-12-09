package csdf_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
	"github.com/google/go-cmp/cmp"
)

// writtenClauseAt is what a test compares of a cst.WrittenClause: where
// the clause is and what it is, not its syntax.
type writtenClauseAt struct {
	Line  int
	Text  string
	Post  bool
	Dst   string
	Where creole.Where
}

func TestWrittenClausesAreEveryClauseWrittenInTheOrderWritten(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []writtenClauseAt
	}{
		"no edge writes a clause (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a\n@enduml\n",
			want:   nil,
		},
		"a post of a start edge, a guard and a post of an edge, and a guard of an end edge in a state's body (representative value)": {
			source: `@startuml
state "A" as a {
  state "B" as b
  [*] --> b : $n' == 0
  b --> [*] : $n == 1
}
[*] --> a
a --> a : e ; $n == 0 ; $n' == 1
@enduml
`,
			want: []writtenClauseAt{
				{Line: 4, Text: "$n' == 0", Post: true, Dst: "b", Where: creole.EdgeLabel},
				{Line: 5, Text: "$n == 1", Where: creole.EdgeLabel},
				{Line: 8, Text: "$n == 0", Where: creole.InLabel},
				{Line: 8, Text: "$n' == 1", Post: true, Dst: "a", Where: creole.InLabel},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := csdf.Parse("", strings.NewReader(tt.source))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := cst.WrittenClauses(tree.Body)

			// Assert
			var at []writtenClauseAt
			for _, w := range got {
				at = append(at, writtenClauseAt{Line: w.Clause.Line, Text: w.Clause.Text, Post: w.Post, Dst: w.Dst, Where: w.Where})
			}
			if d := cmp.Diff(tt.want, at); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
