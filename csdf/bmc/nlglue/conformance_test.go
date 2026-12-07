package nlglue_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/glueconformance"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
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
	return glueconformance.Answers(t, gluetest.Python(t, "csdfbmc.nl_glue", language), requestsPath(language))
}

// requestsPath is the file of the requests of language.
func requestsPath(language string) string {
	return filepath.Join(conformance, language+".jsonl")
}

func goAnswers(t *testing.T, language string) []byte {
	t.Helper()
	requests, err := os.Open(requestsPath(language))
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

// answersPath is the file of the answers both glues give to the requests of
// language.
func answersPath(language string) string {
	return filepath.Join(conformance, language+".answers")
}

// glues are the glues the conformance answers hold, in order: with -update
// the Python glue writes the answers, which the Go glue, tested after, is held
// to.
var glues = []struct {
	name    string
	answers func(t *testing.T, language string) []byte
	want    func(t *testing.T, path string, got []byte) []byte
}{
	{name: "python", answers: pythonAnswers, want: func(t *testing.T, path string, got []byte) []byte {
		return glueconformance.Golden(t, path, *update, got)
	}},
	{name: "go", answers: goAnswers, want: func(t *testing.T, path string, _ []byte) []byte { return glueconformance.Read(t, path) }},
}

func TestTheGluesAnswerEveryRequestAsTheConformanceAnswersSay(t *testing.T) {
	for _, glue := range glues {
		for _, language := range nlglue.Languages() {
			t.Run(glue.name+"/"+language, func(t *testing.T) {
				// Execute
				got := glue.answers(t, language)

				// Assert
				glueconformance.AssertSameLines(t, requestsPath(language), got, glue.want(t, answersPath(language), got))
			})
		}
	}
}
