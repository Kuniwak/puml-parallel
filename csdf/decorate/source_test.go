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

func TestWithIncludesShouldDecorateTheLocalDiagramsAtThePathsUnderDir(t *testing.T) {
	// Setup
	sources := map[string]string{"local/M.puml": local}
	includer := func(string) coreio.Include { return coreio.SourcesIncluder(sources) }
	dir := t.TempDir()

	// Execute
	out, locals, err := WithIncludes(global, coreio.SourcesIncluder(sources), includer, dir, coreio.NoLift, English, core.AsWritten)

	// Assert
	if err != nil {
		t.Fatalf("WithIncludes() error = %v", err)
	}
	target := filepath.Join(dir, "local", "M.puml")
	if want := "    !include " + target + "\n"; !strings.Contains(out, want) {
		t.Errorf("WithIncludes() = %q, want it to hold %q", out, want)
	}
	if want := "memNone --> memActive : <color:#888>Event:</color> <b>OPEN</b>"; !strings.Contains(string(locals[target]), want) {
		t.Errorf("locals[%s] = %q, want it to hold %q", target, locals[target], want)
	}
}
