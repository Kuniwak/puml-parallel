package csdfimplcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	diagram := "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"
	cases := map[string]struct {
		args  []string
		stdin string
		want  *Options
	}{
		"-h (representative value)": {
			args: []string{"-h"},
			want: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v (representative value)": {
			args: []string{"-v"},
			want: &Options{Common: tools.CommonOptionsVersion},
		},
		"a diagram on standard input, in the package main": {
			args:  []string{"-lang", "go", "-"},
			stdin: diagram,
			want:  &Options{Common: tools.NewCommonOptionsDefault(), Lang: "go", Package: "main", Formal: formalFiles{}, Path: "", Base: ".", Bytes: []byte(diagram)},
		},
		"a tree with formal twins in two languages, its paths against -base": {
			args:  []string{"-lang", "go", "-tree", "-main", "-output", "out;why", "-formal", "go=a_go.json", "-formal", "python=a_py.json", "-base", "elsewhere", "-"},
			stdin: diagram,
			want: &Options{
				Common: tools.NewCommonOptionsDefault(), Lang: "go", Package: "main", Tree: true, Main: true, Outputs: []string{"out", "why"},
				Formal: formalFiles{"go": "a_go.json", "python": "a_py.json"}, Path: "", Base: "elsewhere", Bytes: []byte(diagram),
			},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader(c.stdin)

			// Execute
			opts, err := parseOptions(c.args, spy.New(t.Context()))

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %v: %s", err, spy.Stderr.String())
			}
			if diff := cmp.Diff(c.want, opts, cmp.AllowUnexported(tools.CommonOptions{})); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewParseOptionsFuncRefuses(t *testing.T) {
	cases := map[string]struct {
		args []string
		want string
	}{
		"no language":                        {args: []string{"-"}, want: "-lang is required: go"},
		"a language it writes no program in": {args: []string{"-lang", "occam", "-"}, want: "-lang occam: csdfimpl writes no program in occam yet (only go)"},
		"a -formal that is not LANG=FILE":    {args: []string{"-lang", "go", "-formal", "go", "-"}, want: `want LANG=FILE, such as go=diagram_go.puml, not "go"`},
		"a -formal with no file":             {args: []string{"-lang", "go", "-formal", "go=", "-"}, want: `not "go="`},
		"two -formal in one language":        {args: []string{"-lang", "go", "-formal", "go=a", "-formal", "go=b", "-"}, want: "a is already the formal twin in go"},
		"-output without -main":              {args: []string{"-lang", "go", "-output", "out", "-"}, want: "-output names the outputs of -main, which is not given"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()

			// Execute
			_, err := parseOptions(c.args, spy.New(t.Context()))

			// Assert
			if err == nil {
				t.Fatalf("want an error saying %q, got nil", c.want)
			}
			if got := err.Error() + spy.Stderr.String(); !strings.Contains(got, c.want) {
				t.Errorf("want %q in %q", c.want, got)
			}
		})
	}
}
