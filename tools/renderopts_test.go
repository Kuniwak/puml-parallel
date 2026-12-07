package tools_test

import (
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

// The options a page tool draws and runs its page by, which csdfreplweb and
// csdftutor share.
func TestDeclareRenderOptions(t *testing.T) {
	plantuml := []string{"plantuml", "-pipe", "-tsvg"}
	tests := map[string]struct {
		args    []string
		want    tools.RenderOptions
		wantErr string
	}{
		"none":                              {want: tools.RenderOptions{PumlExec: plantuml, TscCmd: []string{"tsc"}}},
		"a PlantUML command quoting a path": {args: []string{"-puml-exec", `java -jar "my dir/plantuml.jar" -pipe -tsvg`}, want: tools.RenderOptions{PumlExec: []string{"java", "-jar", "my dir/plantuml.jar", "-pipe", "-tsvg"}, TscCmd: []string{"tsc"}}},
		"an engine":                         {args: []string{"-engine", "e.wasm.gz"}, want: tools.RenderOptions{PumlExec: plantuml, TscCmd: []string{"tsc"}, Engine: "e.wasm.gz"}},
		"a TypeScript compiler":             {args: []string{"-tsc-cmd", "npx tsc"}, want: tools.RenderOptions{PumlExec: plantuml, TscCmd: []string{"npx", "tsc"}}},
		"a PlantUML command of words separated by a carriage return": {args: []string{"-puml-exec", "plantuml\r-pipe\r\n-tsvg"}, want: tools.RenderOptions{PumlExec: plantuml, TscCmd: []string{"tsc"}}},
		"a PlantUML command whose quote is not closed":               {args: []string{"-puml-exec", `java "x`}, wantErr: `-puml-exec: glue.SplitCommand: "java \"x" has no closing double quote`},
		"a PlantUML command of no words":                             {args: []string{"-puml-exec", "  "}, wantErr: "-puml-exec: names no command"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("test", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			render := tools.DeclareRenderOptions(flags)
			if err := flags.Parse(tt.args); err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := render()

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("render() = %v, want an error saying %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
