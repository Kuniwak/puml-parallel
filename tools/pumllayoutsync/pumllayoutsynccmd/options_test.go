package pumllayoutsynccmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func TestNewParseOptionsFuncOK(t *testing.T) {
	const drawing = `{"kind": "puml-layout"}`
	tests := map[string]struct {
		stdin string
		args  []string
		want  *Options
	}{
		"-h": {
			args: []string{"-h"},
			want: &Options{Common: tools.CommonOptionsHelp},
		},
		"-v": {
			args: []string{"-v"},
			want: &Options{Common: tools.CommonOptionsVersion},
		},
		"no args means stdin": {
			stdin: drawing,
			want:  &Options{Common: tools.NewCommonOptionsDefault(), Bytes: []byte(drawing)},
		},
		`a "-" argument means stdin`: {
			stdin: drawing,
			args:  []string{"-"},
			want:  &Options{Common: tools.NewCommonOptionsDefault(), Bytes: []byte(drawing)},
		},
		"-rewrite": {
			stdin: drawing,
			args:  []string{"-rewrite"},
			want:  &Options{Common: tools.NewCommonOptionsDefault(), Bytes: []byte(drawing), Rewrite: true},
		},
		// The catalog is about the tool and not about any input, so asking for
		// it must not block on a terminal that will never be typed into.
		"-list-rules reads no input": {
			args: []string{"-list-rules"},
			want: &Options{Common: tools.NewCommonOptionsDefault(), ListRules: true},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(tt.stdin))

			// Execute
			opts, err := NewParseOptionsFunc()(tt.args, spy.New(t.Context()))

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %v: %s", err, spy.Stderr.String())
			}
			if diff := cmp.Diff(tt.want, opts); diff != "" {
				t.Errorf("options (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	tests := map[string][]string{
		"an unknown flag":            {"-nope"},
		"a file that does not exist": {"testdata/missing.json"},
		`two "-" arguments`:          {"-", "-"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(""))

			// Execute
			_, err := NewParseOptionsFunc()(args, spy.New(t.Context()))

			// Assert
			if err == nil {
				t.Error("want an error, got nil")
			}
		})
	}
}
