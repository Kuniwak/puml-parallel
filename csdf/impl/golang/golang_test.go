package golang

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/coreio"
)

// run generates the program of the diagram source in the package main,
// builds it with the file main.go holding driver, and is what it prints.
func run(t *testing.T, source, driver string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	d, err := coreio.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	src, err := Generate(d, Options{Package: "main"})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module generated\n\ngo 1.23\n")
	write(t, filepath.Join(dir, "process.go"), string(src))
	write(t, filepath.Join(dir, "main.go"), driver)
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s\n--- process.go\n%s", err, out, src)
	}
	return string(out)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheEnvironmentTakesTheEventsTheProcessOffers(t *testing.T) {
	out := run(t, `@startuml Clock
state "a" as a
state "b" as b
[*] --> a
a --> b : tick
b --> a : tock
@enduml
`, `package main

import "fmt"

func main() {
	env := StartClock()
	for range 2 {
		i, _ := env.Choose(Offer{Channel: "tick"}, Offer{Channel: "tock"})
		fmt.Println(i)
	}
}
`)
	if got, want := strings.TrimSpace(out), "0\n1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheProcessReceivesSendsAndKeepsValuesByItsFormalClauses(t *testing.T) {
	out := run(t, `@startuml Echo
state "idle" as idle
idle : last ; Msg
state "got" as got
got : last ; Msg
[*] --> idle : @eq(last', 0)
idle --> got : in?m ; @ne(m, last) ; @eq(last', m)
got --> idle : out!last ; ; @eq(last', last)

note as channels
  channel in : Msg
  channel out : Msg
end note
@enduml
`, `package main

import "fmt"

type Msg = int

func main() {
	env := StartEcho()
	i, _ := env.Choose(Offer{Channel: "in", Fields: []Field{Is(0)}}, Offer{Channel: "in", Fields: []Field{Is(7)}})
	fmt.Println(i)
	_, vs := env.Choose(Offer{Channel: "out", Fields: []Field{Any}})
	fmt.Println(vs[0])
}
`)
	if got, want := strings.TrimSpace(out), "1\n7"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheProcessRefusesAValueOutsideTheTypeOfAField(t *testing.T) {
	out := run(t, `@startuml Sink
state "a" as a
[*] --> a
a --> a : in?m

note as channels
  channel in : Msg
end note
@enduml
`, `package main

import "fmt"

type Msg int

func main() {
	env := StartSink()
	i, _ := env.Choose(Offer{Channel: "in", Fields: []Field{Is(7)}}, Offer{Channel: "in", Fields: []Field{Is(Msg(7))}})
	fmt.Println(i)
}
`)
	if got, want := strings.TrimSpace(out), "1"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}
