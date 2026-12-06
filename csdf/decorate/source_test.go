package decorate

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

const global = `@startuml
state "on" as on {
  on : members ; MemberId ⇸ Member
  state "members : (id : MemberId) ⇸ Member" as onMembers <<promote>> {
    !include local/M.puml
  }
}
[*] --> on
@enduml
`

const local = `@startuml M
state "none" as memNone
state "active" as memActive
[*] --> memNone
memNone --> memActive : OPEN
@enduml
`

func TestSource(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"plain", local, "memNone --> memActive : <color:#888>Event:</color> <b>OPEN</b>"},
		{"global", global, "    !include local/M.puml"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			include := coreio.SourcesIncluder(map[string]string{"local/M.puml": local})

			// Execute
			out, err := Source(c.source, include, coreio.NoLift, English, core.AsWritten)

			// Assert
			if err != nil {
				t.Fatalf("Source() error = %v", err)
			}
			if !strings.Contains(out, c.want) {
				t.Errorf("Source() = %q, want it to hold %q", out, c.want)
			}
		})
	}
}

func TestWithIncludesShouldWriteTheLocalDiagramsDecoratedAtThePathsUnderDir(t *testing.T) {
	for name, eol := range map[string]string{"LF": "\n", "CRLF": "\r\n"} {
		t.Run(name, func(t *testing.T) {
			// Setup
			sources := map[string]string{"local/M.puml": strings.ReplaceAll(local, "\n", eol)}
			includer := func(string) coreio.Include { return coreio.SourcesIncluder(sources) }
			dir := t.TempDir()
			written := map[string]string{}
			write := func(path string, data []byte) error {
				written[path] = string(data)
				return nil
			}

			// Execute
			out, err := WithIncludes(strings.ReplaceAll(global, "\n", eol), coreio.SourcesIncluder(sources), includer, dir, coreio.NoLift, English, core.AsWritten, write)

			// Assert
			if err != nil {
				t.Fatalf("WithIncludes() error = %v", err)
			}
			target := filepath.Join(dir, "local", "M.puml")
			if want := eol + "    !include " + target + eol; !strings.Contains(out, want) {
				t.Errorf("WithIncludes() = %q, want it to hold %q", out, want)
			}
			if want := "memNone --> memActive : <color:#888>Event:</color> <b>OPEN</b>"; !strings.Contains(written[target], want) {
				t.Errorf("written[%s] = %q, want it to hold %q", target, written[target], want)
			}
		})
	}
}
