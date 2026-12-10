package core_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestResolveDirective(t *testing.T) {
	t.Parallel()
	value := func(s string) *string { return &s }
	tests := map[string]struct {
		fromDiagram, fromCLI *string
		want, wantErr        string
	}{
		"directive alone":  {fromDiagram: value("next-state-func"), want: "next-state-func"},
		"option alone":     {fromCLI: value("next-state-func"), want: "next-state-func"},
		"neither":          {want: "default"},
		"both agreeing":    {fromDiagram: value("predicate"), fromCLI: value("predicate"), want: "predicate"},
		"both disagreeing": {fromDiagram: value("predicate"), fromCLI: value("next-state-func"), wantErr: "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func"},
		"both empty":       {fromDiagram: value(""), fromCLI: value(""), want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// Execute
			got, err := core.ResolveDirective("CSDF-POST-MODE", "-post-mode", tt.fromDiagram, tt.fromCLI, "default")

			// Verify
			if tt.wantErr != "" {
				var conflict *core.DirectiveConflict
				if !errors.As(err, &conflict) || err.Error() != tt.wantErr {
					t.Fatalf("want a *DirectiveConflict %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("want %q, got %q, %v", tt.want, got, err)
			}
		})
	}
}

// TestBothPostModesResolveByTheRuleOfEveryDirective resolves the post mode
// of reading (ResolvePostMode, next-state-func by default) and of
// csdflint -rewrite (RewritePostMode, predicate by default).
func TestBothPostModesResolveByTheRuleOfEveryDirective(t *testing.T) {
	predicate, nextStateFunc := core.PostModePredicate, core.PostModeNextStateFunc
	const disagreeing = "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func"
	cases := map[string]struct {
		resolve  func(string, *core.PostMode) (core.PostMode, error)
		recorded string
		given    *core.PostMode
		want     core.PostMode
		wantErr  string
	}{
		"reading, neither, the default next-state-func": {resolve: core.ResolvePostMode, want: core.PostModeNextStateFunc},
		"reading, the diagram alone":                    {resolve: core.ResolvePostMode, recorded: "predicate", want: core.PostModePredicate},
		"reading, the option alone":                     {resolve: core.ResolvePostMode, given: &predicate, want: core.PostModePredicate},
		"reading, both agreeing":                        {resolve: core.ResolvePostMode, recorded: "next-state-func", given: &nextStateFunc, want: core.PostModeNextStateFunc},
		"reading, both disagreeing, refused":            {resolve: core.ResolvePostMode, recorded: "predicate", given: &nextStateFunc, wantErr: disagreeing},
		"rewriting, neither, the default predicate":     {resolve: core.RewritePostMode, want: core.PostModePredicate},
		"rewriting, the option alone":                   {resolve: core.RewritePostMode, given: &nextStateFunc, want: core.PostModeNextStateFunc},
		"rewriting, the diagram alone":                  {resolve: core.RewritePostMode, recorded: "next-state-func", want: core.PostModeNextStateFunc},
		"rewriting, both agreeing":                      {resolve: core.RewritePostMode, recorded: "predicate", given: &predicate, want: core.PostModePredicate},
		"rewriting, both disagreeing, refused":          {resolve: core.RewritePostMode, recorded: "predicate", given: &nextStateFunc, wantErr: disagreeing},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := c.resolve(c.recorded, c.given)

			// Assert
			if c.wantErr != "" {
				var conflict *core.DirectiveConflict
				if !errors.As(err, &conflict) || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("error = %v, want a *DirectiveConflict saying %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}

func TestPostModeStringNamesNoModeForAValueNamingNone(t *testing.T) {
	// Execute
	got := core.PostMode(7).String()

	// Assert
	if got != "PostMode(7)" {
		t.Errorf("got %q, want %q", got, "PostMode(7)")
	}
}
