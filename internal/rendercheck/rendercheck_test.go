// Package rendercheck renders the hand-written global diagrams through PlantUML.
//
// A global diagram spells its promotion directives in PlantUML's own syntax -
// composite states, !include and notes - so that the diagram an author writes is
// also the picture a reader looks at. Nothing in the Go tests would notice if a
// spelling stopped rendering, so PlantUML itself is asked. The expanded form is
// not checked: it is one state with a bundle of self-loops and is never drawn.
// It also pins that PlantUML prints the natural-language glues' brackets as
// written.
//
// PlantUML is not vendored, so the check is skipped unless it is available:
//
//	CSDF_PLANTUML          the plantuml executable (default: "plantuml" on PATH)
//	CSDF_REQUIRE_PLANTUML  set to a non-empty value to fail rather than skip
//
// CI sets CSDF_REQUIRE_PLANTUML in the job that installs PlantUML, so a runner
// that lost it fails instead of reporting a pass having checked nothing.
package rendercheck

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	envPlantUML = "CSDF_PLANTUML"
	envRequire  = "CSDF_REQUIRE_PLANTUML"
)

// renderTimeout bounds one PlantUML invocation. A diagram of this size renders
// in about a second, so this is slack, not a budget.
const renderTimeout = 2 * time.Minute

// examplesDir holds the hand-written global diagrams. Its local/ subdirectory
// holds the local diagrams they !include, which are checked through their
// includers rather than on their own.
const examplesDir = "../../examples/csdfpromote"

func TestGlobalDiagramsRender(t *testing.T) {
	bin := plantUML(t)

	paths, err := filepath.Glob(filepath.Join(examplesDir, "*.puml"))
	if err != nil {
		t.Fatalf("Glob() error = %v", err)
	}
	if len(paths) == 0 {
		t.Fatalf("no global diagrams under %s", examplesDir)
	}

	for _, path := range paths {
		// The expanded form is one state with a bundle of self-loops. It is
		// never drawn, so there is nothing to check about how it renders.
		if strings.HasSuffix(path, ".expanded.puml") {
			continue
		}

		t.Run(filepath.Base(path), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), renderTimeout)
			defer cancel()

			// -checkonly reports a malformed diagram through the exit status;
			// without it PlantUML writes the error into the image and exits 0.
			cmd := exec.CommandContext(ctx, bin, "-checkonly", filepath.Base(path))
			cmd.Dir = filepath.Dir(path)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("plantuml -checkonly %s error = %v\n%s", path, err, out)
			}
		})
	}
}

// plantUML returns the executable to run, skipping the test when there is none
// and CSDF_REQUIRE_PLANTUML does not insist on one.
func plantUML(t *testing.T) string {
	t.Helper()

	bin := os.Getenv(envPlantUML)
	if bin == "" {
		bin = "plantuml"
	}
	if _, err := exec.LookPath(bin); err != nil {
		if os.Getenv(envRequire) != "" {
			t.Fatalf("%s is set but %s is not runnable: %v", envRequire, bin, err)
		}
		t.Skipf("%s not found; set %s to point at it", bin, envPlantUML)
	}
	return bin
}

// The natural-language glues' brackets and a bound hole are printed as
// written wherever a clause stands (docs/NO_BUILTIN_SYNTAX.md,
// Natural-language glues): an edge label, a label split by \n, and a
// one-line and a block note. The diagram is laid out by PlantUML's own
// smetana, since the job that installs PlantUML has no Graphviz.
func TestNaturalLanguageBracketsArePrintedVerbatim(t *testing.T) {
	bin := plantUML(t)
	// Setup
	diagram := `@startuml
!pragma layout smetana
state "Idle" as idle
[*] --> idle : {|$n' は0に等しい|} かつ [|$n' は $上限 未満|]
idle --> idle : pick ; {|<|Coin|> 型の ?c が存在して [|$金庫 に ?c がある|]|}\n{|(|[|?x is on the shelf|] and [|?x is free|]|) holds|}
note right of idle : [|a|] {|b|} (|c|) <|d|> ?e
note left of idle
  {|<|Item|> 型の ?x|}
  (|[|?x は棚にある|] かつ [|?x は空いている|]|)
end note
' CSDF-POST-MODE predicate
@enduml
`
	want := []string{
		"{|$n' は0に等しい|} かつ [|$n' は $上限 未満|]",
		"pick ; {|<|Coin|> 型の ?c が存在して [|$金庫 に ?c がある|]|}",
		"{|(|[|?x is on the shelf|] and [|?x is free|]|) holds|}",
		"[|a|] {|b|} (|c|) <|d|> ?e",
		"{|<|Item|> 型の ?x|}",
		"(|[|?x は棚にある|] かつ [|?x は空いている|]|)",
	}
	ctx, cancel := context.WithTimeout(context.Background(), renderTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-tsvg", "-pipe")
	cmd.Stdin = strings.NewReader(diagram)
	var stderr strings.Builder
	cmd.Stderr = &stderr

	// Execute
	out, err := cmd.Output()

	// Assert
	if err != nil {
		t.Fatalf("plantuml -tsvg -pipe error = %v\n%s", err, stderr.String())
	}
	texts, err := svgTexts(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range want {
		if !slices.Contains(texts, w) {
			t.Errorf("want the text %q printed, got %q", w, texts)
		}
	}
}

// svgTexts is the content of every text element of the SVG svg, in order.
func svgTexts(svg []byte) ([]string, error) {
	d := xml.NewDecoder(bytes.NewReader(svg))
	var texts []string
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return texts, nil
		}
		if err != nil {
			return nil, err
		}
		if start, ok := tok.(xml.StartElement); ok && start.Name.Local == "text" {
			var text string
			if err := d.DecodeElement(&text, &start); err != nil {
				return nil, err
			}
			texts = append(texts, text)
		}
	}
}
