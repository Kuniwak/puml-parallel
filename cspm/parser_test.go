package cspm

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseReadsDeclarationsAsWritten(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []Decl
	}{
		"a channel declaration of events without data": {
			source: "channel a, b\n",
			want:   []Decl{&ChannelDecl{Pos: Pos{1, 1}, Names: []Ident{{Pos{1, 9}, "a"}, {Pos{1, 12}, "b"}}}},
		},
		"a definition of a prefix, which is right-associative": {
			source: "P = a -> b -> STOP",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "P"}, Body: &Prefix{
				Pos: Pos{1, 5}, Event: Ident{Pos{1, 5}, "a"},
				Proc: &Prefix{Pos: Pos{1, 10}, Event: Ident{Pos{1, 10}, "b"}, Proc: &Stop{Pos{1, 15}}},
			}}},
		},
		"prefix binds tighter than ;, ; than [], and [] than |~|": {
			source: "P = a -> STOP ; SKIP [] STOP |~| SKIP",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "P"}, Body: &Binary{
				Pos: Pos{1, 5}, Op: OpInternalChoice,
				L: &Binary{
					Pos: Pos{1, 5}, Op: OpExternalChoice,
					L: &Binary{
						Pos: Pos{1, 5}, Op: OpSequential,
						L: &Prefix{Pos: Pos{1, 5}, Event: Ident{Pos{1, 5}, "a"}, Proc: &Stop{Pos{1, 10}}},
						R: &Skip{Pos{1, 17}},
					},
					R: &Stop{Pos{1, 25}},
				},
				R: &Skip{Pos{1, 34}},
			}}},
		},
		"binary operators associate to the left": {
			source: "P = STOP ||| STOP ||| SKIP",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "P"}, Body: &Binary{
				Pos: Pos{1, 5}, Op: OpInterleave,
				L: &Binary{Pos: Pos{1, 5}, Op: OpInterleave, L: &Stop{Pos{1, 5}}, R: &Stop{Pos{1, 14}}},
				R: &Skip{Pos{1, 23}},
			}}},
		},
		"hiding binds looser than |||, and ||| than generalised parallel": {
			source: "P = STOP [| {a} |] STOP ||| SKIP \\ {| a |}",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "P"}, Body: &Hide{
				Pos: Pos{1, 5},
				Proc: &Binary{
					Pos: Pos{1, 5}, Op: OpInterleave,
					L: &GenParallel{
						Pos: Pos{1, 5}, L: &Stop{Pos{1, 5}},
						Sync: &Set{Pos: Pos{1, 13}, Events: []Ident{{Pos{1, 14}, "a"}}},
						R:    &Stop{Pos{1, 20}},
					},
					R: &Skip{Pos{1, 29}},
				},
				Set: &Set{Pos: Pos{1, 36}, Closure: true, Events: []Ident{{Pos{1, 39}, "a"}}},
			}}},
		},
		"an alphabetised parallel, its alphabets named": {
			source: "P = STOP [A || {}] SKIP",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "P"}, Body: &AlphaParallel{
				Pos: Pos{1, 5}, L: &Stop{Pos{1, 5}},
				A: &Name{Pos{1, 11}, "A"}, B: &Set{Pos: Pos{1, 16}},
				R: &Skip{Pos{1, 20}},
			}}},
		},
		"a renaming binds tighter than a prefix": {
			source: "P = a -> Q [[ a <- b, a <- c ]]",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "P"}, Body: &Prefix{
				Pos: Pos{1, 5}, Event: Ident{Pos{1, 5}, "a"},
				Proc: &Rename{Pos: Pos{1, 10}, Proc: &Name{Pos{1, 10}, "Q"}, Pairs: []RenamePair{
					{From: Ident{Pos{1, 15}, "a"}, To: Ident{Pos{1, 20}, "b"}},
					{From: Ident{Pos{1, 23}, "a"}, To: Ident{Pos{1, 28}, "c"}},
				}},
			}}},
		},
		"a definition of a set": {
			source: "A = {a, b}",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "A"}, Body: &Set{
				Pos: Pos{1, 5}, Events: []Ident{{Pos{1, 6}, "a"}, {Pos{1, 9}, "b"}},
			}}},
		},
		"assertions of refinement in each model, between comments": {
			source: "-- traces\nassert P [T= Q\n{- failures\n -} assert P [F= Q\nassert P [FD= Q",
			want: []Decl{
				&Assert{Pos: Pos{2, 1}, Spec: &Name{Pos{2, 8}, "P"}, Model: ModelTraces, Impl: &Name{Pos{2, 14}, "Q"}},
				&Assert{Pos: Pos{4, 5}, Spec: &Name{Pos{4, 12}, "P"}, Model: ModelFailures, Impl: &Name{Pos{4, 18}, "Q"}},
				&Assert{Pos: Pos{5, 1}, Spec: &Name{Pos{5, 8}, "P"}, Model: ModelFailuresDivergence, Impl: &Name{Pos{5, 15}, "Q"}},
			},
		},
		"parentheses, kept where written": {
			source: "P = (STOP)",
			want: []Decl{&Definition{Pos: Pos{1, 1}, Name: Ident{Pos{1, 1}, "P"}, Body: &Paren{
				Pos: Pos{1, 5}, Expr: &Stop{Pos{1, 6}},
			}}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Exercise
			got, err := Parse("", strings.NewReader(tt.source))

			// Verify
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if diff := cmp.Diff(tt.want, got.Decls); diff != "" {
				t.Errorf("Parse mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseRefusesWhatItCannotRead(t *testing.T) {
	tests := map[string]struct {
		source string
		want   string
		line   int
		col    int
	}{
		"a channel carrying data": {
			source: "channel c : {0..1}",
			want:   `':' is not in the fragment of CSPm without data (docs/CSPM.md), as written at line 1, col 11`,
			line:   1, col: 11,
		},
		"a dotted event": {
			source: "P = c.1 -> STOP",
			want:   `'.' is not in the fragment of CSPm without data (docs/CSPM.md), as written at line 1, col 6`,
			line:   1, col: 6,
		},
		"two parallel operators unparenthesised": {
			source: "P = STOP [| {} |] STOP [| {} |] STOP",
			want:   "a parallel operator does not associate, so parenthesise one of the two at line 1, col 24",
			line:   1, col: 24,
		},
		"a prefix of a process": {
			source: "P = (a -> STOP) -> STOP",
			want:   `expected an event before "->" at line 1, col 17`,
			line:   1, col: 17,
		},
		"an unclosed comment": {
			source: "{- P = STOP",
			want:   "a comment is not closed by -}, the one opened at line 1, col 1",
			line:   1, col: 1,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Exercise
			_, err := Parse("", strings.NewReader(tt.source))

			// Verify
			if err == nil {
				t.Fatal("Parse: want an error")
			}
			var pe *ParseError
			if errors.As(err, &pe) {
				if pe.Error() != tt.want || pe.Line != tt.line || pe.Col != tt.col {
					t.Errorf("Parse error = %q at %d:%d, want %q at %d:%d", pe.Error(), pe.Line, pe.Col, tt.want, tt.line, tt.col)
				}
				return
			}
			t.Errorf("Parse error = %q, want a *ParseError", err)
		})
	}
}
