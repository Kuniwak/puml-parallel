package csdfdecoratecmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

const diagram = `@startuml
' CSDF-LANGUAGE go 1
state "idle" as idle
idle : n ; N
[*] --> idle : $n' == 0
idle --> idle : tick ; ; csdfbuiltin.Eq($n', $n)
@enduml
`

func TestMainPrintsTheDiagramDecoratedInTheLanguageGiven(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(diagram))

	// Execute
	exitStatus := cmdFunc([]string{"-lang", "ja"}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("exit status = %d, stderr = %s", exitStatus, spy.Stderr.String())
	}
	if want := `idle --> idle : <color:#888>イベント:</color> <b>tick</b>\l<color:#888>維持:</color> <color:#0b57d0>n</color>\l`; !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("stdout = %q, want it to hold %q", spy.Stdout.String(), want)
	}
}

func TestMainRefusesALanguageItHasNoWordsFor(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(diagram))

	// Execute
	exitStatus := cmdFunc([]string{"-lang", "fr"}, spy.New())

	// Assert
	if exitStatus == 0 || !strings.Contains(spy.Stderr.String(), "en or ja") {
		t.Errorf("exit status = %d, stderr = %q, want a failure saying the languages", exitStatus, spy.Stderr.String())
	}
}

const promoted = `@startuml
!define PROMOTED
state "on" as on {
  on : members ; MemberId ⇸ Member
  state "members : (id : MemberId) ⇸ Member" as onMembers <<promote>> {
    !include local/MEMBER.puml
  }
}
state "off" as off {
  off : members ; MemberId ⇸ Member
}
[*] --> on
on --> off : PAUSE
@enduml
`

const member = `@startuml MEMBER
state "none" as memNone
state "active" as memActive
memActive : n ; Nat
[*] --> memNone
memNone --> memActive : OPEN ; ; $n' は 0
@enduml
`

// promotedFile is promoted written into a directory of its own, with the
// local diagram it includes, and its path.
func promotedFile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "local"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "local", "MEMBER.puml"), []byte(member), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "MEMBERS.puml")
	if err := os.WriteFile(file, []byte(promoted), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestMainDecoratesTheEdgesAPromotedDiagramWritesItself(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
	exitStatus := cmdFunc([]string{"-lang", "ja", promotedFile(t)}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("exit status = %d, stderr = %s", exitStatus, spy.Stderr.String())
	}
	out := spy.Stdout.String()
	if want := "on --> off : <color:#888>イベント:</color> <b>PAUSE</b>\n"; !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want it to hold %q", out, want)
	}
	if want := "    !include local/MEMBER.puml\n"; !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want the !include left as written", out)
	}
	if got, want := strings.Count(out, "\n"), strings.Count(promoted, "\n"); got != want {
		t.Errorf("stdout has %d lines, want %d", got, want)
	}
}

func TestMainWritesTheLocalDiagramsAPromotedDiagramIncludesDecoratedUnderIncludes(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	dir := t.TempDir()

	// Execute
	exitStatus := cmdFunc([]string{"-lang", "ja", "-includes", dir, promotedFile(t)}, spy.New())

	// Assert
	if exitStatus != 0 {
		t.Fatalf("exit status = %d, stderr = %s", exitStatus, spy.Stderr.String())
	}
	local := filepath.Join(dir, "local", "MEMBER.puml")
	if want := "    !include " + local + "\n"; !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("stdout = %q, want it to hold %q", spy.Stdout.String(), want)
	}
	written, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if want := `memNone --> memActive : <color:#888>イベント:</color> <b>OPEN</b>\l`; !strings.Contains(string(written), want) {
		t.Errorf("%s = %q, want it to hold %q", local, written, want)
	}
}
