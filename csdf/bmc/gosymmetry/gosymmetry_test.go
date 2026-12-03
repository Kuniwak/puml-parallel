package gosymmetry_test

import (
	"bytes"
	"encoding/json"
	"go/parser"
	"go/token"
	"os/exec"
	"slices"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gosymmetry"
)

// pythonJudges is whether csdfbmc.formal tells the IDs apart in each case
// of the table, expressions and functions, by name.
func pythonJudges(t *testing.T) (expressions, functions map[string]bool) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	cmd := exec.Command(python, "-E", "-s", "-B", "-c", `
import ast, json, sys
from csdfbmc.formal import definitions, function_tells_apart, tells_apart
table = json.load(open(sys.argv[1]))
groups = [frozenset(g) for g in table["groups"]]

def names(c, key):
    return None if c.get(key) is None else set(c[key])

expressions = {}
for c in table["expressions"]:
    defs = definitions([ast.parse(c.get("python_defs", ""))])
    found = tells_apart(ast.parse(c["python"]), set(c["params"]), set(c["maps"]), groups, defs, fields=c.get("fields"),
                        valued=names(c, "valued"), scalars=names(c, "scalars"), scalar_fields=c.get("scalar_fields"),
                        records=names(c, "records"))
    expressions[c["name"]] = found is not None
functions = {}
for c in table["functions"]:
    fn = ast.parse(c["python"]).body[0].value
    how = function_tells_apart(fn, [k or None for k in c["kinds"]], groups, definitions([ast.parse(c.get("python_defs", ""))]),
                               fields=[], scalar_fields=[])
    functions[c["name"]] = how is not None
json.dump({"expressions": expressions, "functions": functions}, sys.stdout)
`, "csdf/bmc/gosymmetry/"+tablePath)
	cmd.Dir = "../../.."
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v\n%s", err, stderr.String())
	}
	var judges struct{ Expressions, Functions map[string]bool }
	if err := json.Unmarshal(out, &judges); err != nil {
		t.Fatal(err)
	}
	return judges.Expressions, judges.Functions
}

func setOf(names []string) map[string]bool {
	out := map[string]bool{}
	for _, n := range names {
		out[n] = true
	}
	return out
}

// holdingOf is what the case says may hold an ID, as
// inprocess.Parsed.AtomTellsApart reads a symmetric request: a list left
// out at its safe side.
func holdingOf(c expressionCase) gosymmetry.Holding {
	h := gosymmetry.Holding{Kinds: map[string]gosymmetry.Kind{}}
	if c.Fields != nil {
		h.Fields = setOf(*c.Fields)
	}
	if c.ScalarFields != nil {
		h.ScalarFields = setOf(*c.ScalarFields)
	}
	for _, m := range c.Maps {
		switch {
		case c.Valued != nil && !slices.Contains(*c.Valued, m):
			h.Kinds[m] = gosymmetry.Map
		case c.Records != nil && slices.Contains(*c.Records, m):
			h.Kinds[m] = gosymmetry.RecordValued
		default:
			h.Kinds[m] = gosymmetry.Valued
		}
	}
	for _, p := range c.Params {
		h.Kinds[p] = gosymmetry.Scalar
		if c.Scalars != nil && !slices.Contains(*c.Scalars, p) {
			h.Kinds[p] = gosymmetry.Carry
		}
	}
	return h
}

func TestTellsApartJudgesGoAsCsdfbmcJudgesPython(t *testing.T) {
	tb := loadTable(t)
	python, _ := pythonJudges(t)
	for _, tc := range tb.Expressions {
		t.Run(tc.Name, func(t *testing.T) {
			// Setup
			expr, err := parser.ParseExpr(tc.Go)
			if err != nil {
				t.Fatal(err)
			}
			defs, err := parser.ParseFile(token.NewFileSet(), "defs.go", "package defs\n"+tc.GoDefs, 0)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, how, found := gosymmetry.TellsApart(expr, holdingOf(tc), tb.Groups, gosymmetry.DefsOf(defs))

			// Assert
			if found != tc.Tells || python[tc.Name] != tc.Tells {
				t.Errorf("Go judged %v (%q), Python %v, want %v", found, how, python[tc.Name], tc.Tells)
			}
			if found && how == "" {
				t.Error("Go told the IDs apart without saying how")
			}
		})
	}
}

func TestFuncTellsApartJudgesGoAsCsdfbmcJudgesPython(t *testing.T) {
	tb := loadTable(t)
	_, python := pythonJudges(t)
	kinds := map[string]gosymmetry.Kind{"": gosymmetry.None, "scalar": gosymmetry.Scalar, "carry": gosymmetry.Carry, "records": gosymmetry.Records,
		"map": gosymmetry.Map, "valued": gosymmetry.Valued, "record valued": gosymmetry.RecordValued}
	for _, tc := range tb.Functions {
		t.Run(tc.Name, func(t *testing.T) {
			// Setup
			fn, err := parser.ParseExpr(tc.Go)
			if err != nil {
				t.Fatal(err)
			}
			defs, err := parser.ParseFile(token.NewFileSet(), "defs.go", "package defs\n"+tc.GoDefs, 0)
			if err != nil {
				t.Fatal(err)
			}
			ks := make([]gosymmetry.Kind, len(tc.Kinds))
			for i, k := range tc.Kinds {
				ks[i] = kinds[k]
			}

			// Execute
			how := gosymmetry.FuncTellsApart(fn, ks, map[string]bool{}, map[string]bool{}, tb.Groups, gosymmetry.DefsOf(defs))

			// Assert
			if (how != "") != tc.Tells || python[tc.Name] != tc.Tells {
				t.Errorf("Go judged %q, Python tells %v, want tells %v", how, python[tc.Name], tc.Tells)
			}
		})
	}
}
