package nlglue_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/nlglue"
)

var update = flag.Bool("update", false, "write testdata/conformance/LANGUAGE.answers from csdfbmc.nl_glue")

// conformance is the directory of the requests both glues are asked
// (generate.py) and the answers both give.
const conformance = "testdata/conformance"

// pythonAnswers is what csdfbmc.nl_glue answers the requests of language,
// skipping t when python3 is not on the PATH.
func pythonAnswers(t *testing.T, language string) []byte {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	requests, err := os.ReadFile(filepath.Join(conformance, language+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(python, "-E", "-s", "-B", "-m", "csdfbmc.nl_glue", language)
	cmd.Dir = "../../.."
	cmd.Stdin = bytes.NewReader(requests)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("csdfbmc.nl_glue %s: %v\n%s", language, err, stderr.String())
	}
	return out
}

func goAnswers(t *testing.T, language string) []byte {
	t.Helper()
	requests, err := os.Open(filepath.Join(conformance, language+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer requests.Close()
	g, err := nlglue.New(language)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := g.Serve(requests, &out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func wantAnswers(t *testing.T, language string) []byte {
	t.Helper()
	want, err := os.ReadFile(filepath.Join(conformance, language+".answers"))
	if err != nil {
		t.Fatal(err)
	}
	return want
}

// assertSameLines fails t on each line got answers otherwise than want.
func assertSameLines(t *testing.T, language string, got, want []byte) {
	t.Helper()
	requests, err := os.ReadFile(filepath.Join(conformance, language+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	asked := strings.Split(string(requests), "\n")
	g, w := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	if len(g) != len(w) {
		t.Errorf("%d answers; want %d", len(g)-1, len(w)-1)
	}
	for k := 0; k < len(g) && k < len(w); k++ {
		if g[k] != w[k] {
			t.Errorf("request %d %s\n got  %s\n want %s", k+1, asked[k], g[k], w[k])
		}
	}
}

// TestUpdateTheConformanceAnswers writes, under -update, what
// csdfbmc.nl_glue answers as the conformance answers; it asserts nothing,
// and the tests below compare both glues with what it wrote.
func TestUpdateTheConformanceAnswers(t *testing.T) {
	if !*update {
		t.Skip("-update is not given")
	}
	for _, language := range nlglue.Languages() {
		t.Run(language, func(t *testing.T) {
			// Setup
			answers := pythonAnswers(t, language)

			// Execute
			if err := os.WriteFile(filepath.Join(conformance, language+".answers"), answers, 0o644); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTheGoGlueAnswersEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	for _, language := range nlglue.Languages() {
		t.Run(language, func(t *testing.T) {
			// Execute
			got := goAnswers(t, language)

			// Assert
			assertSameLines(t, language, got, wantAnswers(t, language))
		})
	}
}

func TestThePythonGlueAnswersEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	for _, language := range nlglue.Languages() {
		t.Run(language, func(t *testing.T) {
			// Execute
			got := pythonAnswers(t, language)

			// Assert
			assertSameLines(t, language, got, wantAnswers(t, language))
		})
	}
}
