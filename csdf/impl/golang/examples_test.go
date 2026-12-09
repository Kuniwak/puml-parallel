package golang

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
)

// The classic CSP programs under examples/csdfimpl, whose diagrams write their
// atoms in Go and are so their own formal twins in Go.

// exampleTree is the composition tree tree.json under examples/csdfimpl/dir,
// and what reads its REFER paths.
func exampleTree(t *testing.T, dir string) (compexpr.Expr, coreio.Loader) {
	t.Helper()
	path := filepath.Join("..", "..", "..", "examples", "csdfimpl", dir, dir+".json")
	bs, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	expr, err := compexpr.ParseExpr(bytes.NewReader(bs))
	if err != nil {
		t.Fatal(err)
	}
	return expr, coreio.FileLoader(filepath.Dir(path), goLift)
}

// runExample generates the program of the tree of examples/csdfimpl/dir, its
// own twin in Go, in the package main, builds it with driver, and is what
// it prints.
func runExample(t *testing.T, dir, driver string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	expr, load := exampleTree(t, dir)
	src, err := GenerateTree(expr, load, TreeOptions{Package: "main", Name: "System", Formal: map[string]FormalTree{"go": {Expr: expr, Load: load}}})
	if err != nil {
		t.Fatal(err)
	}
	return build(t, src, driver)
}

// exampleSpec is the meaning of the tree of examples/csdfimpl/dir, as csdf/core
// composes and expands it with env.
func exampleSpec(t *testing.T, dir string, env core.Env) *lts.LTS {
	t.Helper()
	expr, load := exampleTree(t, dir)
	composed, err := coreio.ComposeTree(expr, load)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := coresem.Expand(composed, env)
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

// nats are the values of Nat from lo to hi.
func nats(lo, hi int) []core.Value {
	var out []core.Value
	for n := lo; n <= hi; n++ {
		out = append(out, n)
	}
	return out
}

func TestTheSieveSaysThePrimesOfTheNumbersItIsGivenInOrderAndTerminatesOnceTheyEnd(t *testing.T) {
	// Execute: 2 to 30 into a sieve of four cells, which says the first
	// four primes and drops what passes its last cell, then their end.
	out := runExample(t, "sieve", `package main

import "fmt"

type Nat = int

func main() {
	env := StartSystem()
	next, primes := 2, []any{}
	for {
		offers := []Offer{{Channel: "prime", Fields: []Field{Any}}, {Channel: Tick}}
		switch {
		case next <= 30:
			offers = append(offers, Offer{Channel: "c1", Fields: []Field{Is(next)}})
		case next == 31:
			offers = append(offers, Offer{Channel: "e1"})
		}
		i, vs := env.Choose(offers...)
		switch i {
		case 0:
			primes = append(primes, vs[0])
		case 1:
			fmt.Println(append(primes, Tick)...)
			return
		default:
			next++
		}
	}
}
`)

	// Assert
	if got, want := strings.TrimSpace(out), "2 3 5 7 ✓"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheSieveRefinesItsDiagrams(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagrams.
	spec := exampleSpec(t, "sieve", core.Env{
		Types: map[string][]core.Value{"Nat": nats(2, 5)},
		Atoms: map[string]func([]core.Value) bool{
			"#0 % #1 == 0": func(a []core.Value) bool { return a[0].(int)%a[1].(int) == 0 },
			"#0 % #1 != 0": func(a []core.Value) bool { return a[0].(int)%a[1].(int) != 0 },
		},
	})

	// Execute and assert: once 2 is said a prime, 4 is dropped.
	var offers []string
	for _, n := range nats(2, 5) {
		offers = append(offers, `{Channel: "c1", Fields: []Field{Is(`+fmt.Sprint(n)+`)}}`)
	}
	driver := randomDriver("StartSystem", "type Nat = int", append(offers,
		`{Channel: "prime", Fields: []Field{Any}}`, `{Channel: "e1"}`, `{Channel: Tick}`)...)
	assertRunsAreTracesOf(t, spec, []string{"c1.2", "prime.2", "c1.4", "prime.4"}, "prime.", func() string {
		return runExample(t, "sieve", driver)
	})
}

func TestTheSortingPipelineSaysTheNumbersItIsGivenLargestFirstAndTerminates(t *testing.T) {
	// Execute: three numbers into a pipeline of three cells, then a flush.
	out := runExample(t, "sort", `package main

import "fmt"

type Nat = int

func main() {
	env := StartSystem()
	for _, n := range []int{5, 9, 3} {
		env.Choose(Offer{Channel: "s1", Fields: []Field{Is(n)}})
	}
	env.Choose(Offer{Channel: "f1"})
	for range 3 {
		_, vs := env.Choose(Offer{Channel: "out", Fields: []Field{Any}})
		fmt.Print(vs[0], " ")
	}
	env.Choose(Offer{Channel: Tick})
	fmt.Println(Tick)
}
`)

	// Assert
	if got, want := strings.TrimSpace(out), "9 5 3 ✓"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}

func TestTheSortingPipelineRefinesItsDiagrams(t *testing.T) {
	// Setup: the specification, as csdf/core means the diagrams.
	spec := exampleSpec(t, "sort", core.Env{
		Types: map[string][]core.Value{"Nat": nats(0, 2)},
		Atoms: map[string]func([]core.Value) bool{
			"#0 > #1":  func(a []core.Value) bool { return a[0].(int) > a[1].(int) },
			"#0 <= #1": func(a []core.Value) bool { return a[0].(int) <= a[1].(int) },
		},
	})

	// Execute and assert: the largest number given is said first.
	var offers []string
	for _, n := range nats(0, 2) {
		offers = append(offers, `{Channel: "s1", Fields: []Field{Is(`+fmt.Sprint(n)+`)}}`)
	}
	driver := randomDriver("StartSystem", "type Nat = int", append(offers,
		`{Channel: "f1"}`, `{Channel: "out", Fields: []Field{Any}}`, `{Channel: Tick}`)...)
	assertRunsAreTracesOf(t, spec, []string{"s1.0", "s1.2", "f1", "out.0"}, "out.", func() string {
		return runExample(t, "sort", driver)
	})
}

func TestTheProgramWithAMainPlaysItsEnvironmentOnTheConsole(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	// Setup
	expr, load := exampleTree(t, "sort")
	src, err := GenerateTree(expr, load, TreeOptions{
		Package: "main", Name: "System", Formal: map[string]FormalTree{"go": {Expr: expr, Load: load}},
		Main: &Main{Outputs: []string{"out"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Execute: the types of the diagrams are all the program lacks.
	out, err := goRunInput(t, src, "package main\n\ntype Nat = int\n", "s1 5\ns1 9\ns1 3\nf1\n")

	// Assert
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if want := "s1 5\ns1 9\ns1 3\nf1\nout 9\nout 5\nout 3\n✓\n"; out != want {
		t.Errorf("want %q, got %q", want, out)
	}
}

func TestAMainIsRefused(t *testing.T) {
	cases := map[string]struct {
		pkg     string
		outputs []string
		want    string
	}{
		"in a package other than main":                     {pkg: "sort", want: "a program with a main is in the package main, not sort"},
		"with an output that is no channel of the program": {pkg: "main", outputs: []string{"s2"}, want: "the output s2 is no channel the environment takes part in"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			expr, load := exampleTree(t, "sort")

			// Execute
			_, err := GenerateTree(expr, load, TreeOptions{Package: c.pkg, Name: "System", Main: &Main{Outputs: c.outputs}})

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one saying %q", err, c.want)
			}
		})
	}
}

func TestTheProgramOfTheTutorialRunsOnTheConsoleAsItSays(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a Go program")
	}
	// Step 9-8 of the tutorial, in each language.
	cases := map[string]struct {
		outputs  []string
		in, want string
	}{
		"ja": {outputs: []string{"通信成功", "通信失敗"}, in: "送信\n送信\n", want: "送信\n通信成功\n送信\n通信成功\n"},
		"en": {outputs: []string{"showSuccess", "showFailure"}, in: "send\nsend\n", want: "send\nshowSuccess\nsend\nshowSuccess\n"},
	}
	for lang, c := range cases {
		t.Run(lang, func(t *testing.T) {
			// Setup
			dir := filepath.Join("..", "..", "..", "docs", "tutorial", lang, "diagrams")
			bs, err := os.ReadFile(filepath.Join(dir, "system.json"))
			if err != nil {
				t.Fatal(err)
			}
			expr, err := compexpr.ParseExpr(bytes.NewReader(bs))
			if err != nil {
				t.Fatal(err)
			}
			src, err := GenerateTree(expr, coreio.FileLoader(dir, goLift), TreeOptions{Package: "main", Name: "system", Main: &Main{Outputs: c.outputs}})
			if err != nil {
				t.Fatal(err)
			}

			// Execute: once the input ends, nothing happens any more, and
			// Go says the program deadlocked.
			out, _ := goRunInput(t, src, "package main\n", c.in)

			// Assert
			if !strings.HasPrefix(out, c.want) {
				t.Errorf("want %q first, got %q", c.want, out)
			}
			if !strings.Contains(out, "all goroutines are asleep - deadlock!") {
				t.Errorf("want Go to say the program deadlocked, got %q", out)
			}
		})
	}
}
