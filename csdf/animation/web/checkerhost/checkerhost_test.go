package checkerhost_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/checkerhost"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

// fakeHost keeps files in a map and answers every run with answer.
type fakeHost struct {
	files  map[string]string
	ran    [][]string
	answer checkerhost.Result
	err    error
}

func newFakeHost(answer checkerhost.Result) *fakeHost {
	return &fakeHost{files: map[string]string{}, answer: answer}
}

func (h *fakeHost) WriteFile(path string, data []byte) error {
	h.files[path] = string(data)
	return nil
}

func (h *fakeHost) Remove(path string) error {
	delete(h.files, path)
	return nil
}

func (h *fakeHost) Run(args []string) (checkerhost.Result, error) {
	h.ran = append(h.ran, args)
	return h.answer, h.err
}

var testChecker = bmc.Checker{Checks: "c.py", EvaluatorModule: "csdfbmc.python_glue c.py"}

func testDiagram() *core.Diagram {
	d, err := step2test.ReadBytes("test.puml", strings.NewReader("@startuml\nstate \"S\" as s0\ns0 : n ; n\n[*] --> s0 : @eq(n', 0)\n' CSDF-POST-MODE predicate\n@enduml\n"), coreio.NoLift)
	if err != nil {
		panic(err)
	}
	return d
}

func TestSuggestersAskNothingWithoutAHost(t *testing.T) {
	// Setup
	factory := checkerhost.Suggesters(func() (checkerhost.Host, bmc.Checker, bool) { return nil, bmc.Checker{}, false })

	// Execute
	s, _, err := factory(testDiagram())

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Initial(); !errors.Is(err, animation.ErrNoSuggester) {
		t.Errorf("Initial() error = %v, want ErrNoSuggester", err)
	}
}

func TestSuggestersRunCsdfbmcNextInTheHostOnTheDiagramItKeeps(t *testing.T) {
	// Setup
	host := newFakeHost(checkerhost.Result{Stdout: `{"candidates":[{"params":{},"values":[3]}]}`})
	factory := checkerhost.Suggesters(func() (checkerhost.Host, bmc.Checker, bool) { return host, testChecker, true })

	// Execute
	s, cleanup, err := factory(testDiagram())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Initial()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(`[3]`, string(got[0].Values)); diff != "" {
		t.Errorf("Initial() mismatch (-want +got):\n%s", diff)
	}
	if len(host.ran) != 1 || len(host.files) != 1 {
		t.Fatalf("ran %v with files %v, want one run and one file", host.ran, host.files)
	}
	path := host.ran[0][1]
	want := append(testChecker.NextArgs(path), "--initial")
	if diff := cmp.Diff(want, host.ran[0]); diff != "" {
		t.Errorf("args mismatch (-want +got):\n%s", diff)
	}
	if !strings.Contains(host.files[path], `"s0"`) {
		t.Errorf("the kept diagram %q is not the session's", host.files[path])
	}
	cleanup()
	if len(host.files) != 0 {
		t.Errorf("files after cleanup = %v, want none", host.files)
	}
}

func TestEachSessionKeepsItsDiagramApart(t *testing.T) {
	// Setup
	host := newFakeHost(checkerhost.Result{})
	factory := checkerhost.Suggesters(func() (checkerhost.Host, bmc.Checker, bool) { return host, testChecker, true })

	// Execute
	_, _, _ = factory(testDiagram())
	_, _, _ = factory(testDiagram())

	// Assert
	if len(host.files) != 2 {
		t.Errorf("files = %v, want two", host.files)
	}
}

func TestAFailedRunIsWhatItSaidOnTheStandardError(t *testing.T) {
	tests := map[string]struct {
		answer checkerhost.Result
		err    error
		want   string
	}{
		"exit code": {answer: checkerhost.Result{Code: 2, Stderr: "csdfirbmc next: no TYPES\n"}, want: "csdfirbmc next: no TYPES"},
		"host":      {err: errors.New("Python is not loaded"), want: "Python is not loaded"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			host := newFakeHost(tc.answer)
			host.err = tc.err
			s, _, err := checkerhost.Suggesters(func() (checkerhost.Host, bmc.Checker, bool) { return host, testChecker, true })(testDiagram())
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err = s.Initial()

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Initial() error = %v, want one saying %q", err, tc.want)
			}
		})
	}
}

func TestSuggestersOfACheckerAskTheHostWithThatChecker(t *testing.T) {
	// Setup
	host := newFakeHost(checkerhost.Result{Stdout: `{"candidates":[{"params":{},"values":[3]}]}`})
	own := bmc.Checker{Checks: "d.py", EvaluatorModule: "csdfbmc.python_glue d.py"}
	of := checkerhost.CheckerSuggesters(func(json.RawMessage) (checkerhost.Host, error) { return host, nil })

	// Execute
	factory, err := of([]byte(`{"checks":"d.py","evaluator_module":"csdfbmc.python_glue d.py"}`))
	if err != nil {
		t.Fatal(err)
	}
	s, _, err := factory(testDiagram())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Initial()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := append(own.NextArgs(host.ran[0][1]), "--initial"); !cmp.Equal(want, host.ran[0]) {
		t.Errorf("args = %v, want %v", host.ran[0], want)
	}
}

func TestSuggestersOfACheckerRefuseOneThatIsNotJSON(t *testing.T) {
	// Execute
	_, err := checkerhost.CheckerSuggesters(noHostFor)([]byte(`not JSON`))

	// Assert
	if err == nil {
		t.Error("err = nil, want a refusal")
	}
}

func TestSuggestersOfACheckerRefuseOneOfBothGlues(t *testing.T) {
	// Execute
	_, err := checkerhost.CheckerSuggesters(noHostFor)(
		[]byte(`{"checks":"c.py","evaluator_module":"csdfbmc.python_glue","go_module":"module"}`))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "go_module") {
		t.Errorf("err = %v, want one naming go_module", err)
	}
}

// noHostFor is a page with no host for any checker.
func noHostFor(raw json.RawMessage) (checkerhost.Host, error) {
	return nil, errors.New("no host for " + string(raw))
}

func TestSuggestersOfACheckerAskTheHostOfThatChecker(t *testing.T) {
	// Setup
	of := map[string]*fakeHost{}
	hostFor := func(raw json.RawMessage) (checkerhost.Host, error) {
		h := newFakeHost(checkerhost.Result{Stdout: `{"candidates":[]}`})
		of[string(raw)] = h
		return h, nil
	}
	raw := `{"checks":"","go_module":"module"}`
	factory, err := checkerhost.CheckerSuggesters(hostFor)([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	s, _, err := factory(testDiagram())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Initial()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(of) != 1 || len(of[raw].ran) != 1 || len(of[raw].files) != 1 {
		t.Errorf("hosts asked = %v, want the checker's alone, run once", of)
	}
}

func TestSuggestersOfACheckerWithNoHostFail(t *testing.T) {
	// Setup
	factory, err := checkerhost.CheckerSuggesters(noHostFor)([]byte(`{"checks":"","go_module":"module"}`))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, _, err = factory(testDiagram())

	// Assert
	if err == nil || !strings.Contains(err.Error(), "no host for") {
		t.Errorf("err = %v, want the host's error", err)
	}
}
