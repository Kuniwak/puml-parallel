package proofglue_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/proofglue"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
)

// The Go proof glue answers every request as the Python glue,
// csdfbmc.prover_glue, does, byte for byte. This test stays as long as the
// Python glue does.

func pythonAnswers(t *testing.T, args []string, requests []string) []string {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	cmd, err := csdfbmc.ModuleCommand(python, t.TempDir(), "csdfbmc.prover_glue", args...)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin = strings.NewReader(strings.Join(requests, "\n") + "\n")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	return strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
}

func goAnswers(t *testing.T, prover, prelude string, requests []string) []string {
	t.Helper()
	g, err := proofglue.New(prover, prelude)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := g.Serve(strings.NewReader(strings.Join(requests, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

// conform asserts the two glues answer requests alike, and gives the
// answers.
func conform(t *testing.T, prover string, defs string, requests []string) []string {
	t.Helper()
	args, prelude := []string{prover}, ""
	if defs != "" {
		path := filepath.Join(t.TempDir(), "defs")
		if err := os.WriteFile(path, []byte(defs), 0o644); err != nil {
			t.Fatal(err)
		}
		args, prelude = append(args, path), defs
	}
	want := pythonAnswers(t, args, requests)
	got := goAnswers(t, prover, prelude, requests)
	if len(want) != len(got) {
		t.Fatalf("%d answers, want %d:\n%s\nwant\n%s", len(got), len(want), strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for i := range want {
		if want[i] != got[i] {
			t.Errorf("request %s\n got %s\nwant %s", requests[i], got[i], want[i])
		}
	}
	return want
}

const hello = `{"op": "hello", "protocol": 3}`

func atom(text []string, holes []int, primed []bool) string {
	b, _ := json.Marshal(map[string]any{"text": text, "holes": holes, "primed": primed})
	return string(b)
}

func lift(atom string) string { return `{"op": "lift", "role": "guard", "atom": ` + atom + `}` }

func render(form, primed string) string {
	return `{"op": "render", "role": "post", "form": ` + form + `, "primed": ` + primed + `}`
}

var provers = []string{"isabelle", "lean"}

func TestConformanceOfTheSharedForms(t *testing.T) {
	data, err := os.ReadFile("../../csdfbmc/tests/marker_forms.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string          `json:"name"`
		Primed json.RawMessage `json:"primed"`
		Form   json.RawMessage `json:"form"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, prover := range provers {
		t.Run(prover, func(t *testing.T) {
			renders := []string{hello}
			for _, c := range cases {
				renders = append(renders, render(string(c.Form), string(c.Primed)))
			}
			answers := conform(t, prover, "", renders)
			lifts := []string{hello}
			for _, a := range answers[1:] {
				var r struct{ Atom json.RawMessage }
				if err := json.Unmarshal([]byte(a), &r); err != nil || r.Atom == nil {
					t.Fatalf("render answered %s", a)
				}
				lifts = append(lifts, lift(string(r.Atom)))
			}
			conform(t, prover, "", lifts)
		})
	}
}

func TestConformanceOfTheMarkers(t *testing.T) {
	literals := []string{`"鍵"`, `"a\"b'c\\d"`, `"a\nb\u007f"`, `""`, `-12345678901234567890`, `0`, `1.5`, `-0.25`, `5e-324`,
		`-2.5e300`, `0.0`, `-0.0`, `false`, `{"tuple": [1, "a", {"tuple": [true]}]}`, `{"tuple": []}`,
		`{"map": [["xs", {"tuple": [1.5, true, -3]}], ["名前", "a\"b"]]}`, `{"map": []}`, `1e16`, `123456789.125`, `1e-7`,
		`null`, `{"set": [1, 2]}`, `{"map": [[1, 2]]}`, `[1]`, `{"a": 1}`, `{"instance": {"fields": [["f", 1]], "at": ["V"], "views": ["V"]}}`}
	twoFalse := `[false, false]`
	forms := []string{
		`{"and": [{"empty": [{"arg": 0}]}, {"empty": [{"arg": 1}]}]}`,
		`{"and": [{"empty": [{"arg": 0}]}, {"atom": ` + atom([]string{"", " > 0"}, []int{1}, []bool{false, false}) + `}]}`,
		`{"and": [{"atom": ` + atom([]string{"", " > 0"}, []int{0}, []bool{false, false}) + `}, {"atom": ` + atom([]string{"", " < 3"}, []int{1}, []bool{false, false}) + `}]}`,
		`{"index": {"map": {"arg": 0}, "key": {"arg": 1}}}`,
		`{"nothing": []}`, `{"eq": [{"arg": 0}]}`, `{"eq": {"a": 1}}`, `[1]`, `{"eq": [{"arg": -1}, {"arg": 0}]}`,
		`{"eq": [{"arg": 5}, {"arg": 0}]}`, `{"eq": [{"bogus": 1}, {"arg": 0}]}`, `{"at": [{"arg": 0}, 5]}`,
		`{"hide": {"body": {"empty": [{"arg": 0}]}}}`, `{"atom": {"text": ["a"], "holes": [0]}}`, `{"atom": 5}`,
		`{"atom": {"text": ["a", "b"], "holes": [true]}}`,
	}
	for _, prover := range provers {
		t.Run(prover, func(t *testing.T) {
			renders := []string{hello}
			for _, v := range literals {
				renders = append(renders, render(`{"eq": [{"arg": 0}, {"value": `+v+`}]}`, `[true]`))
			}
			for _, f := range forms {
				renders = append(renders, render(f, twoFalse))
			}
			answers := conform(t, prover, "", renders)
			lifts := []string{hello}
			for _, a := range answers[1:] {
				var r struct{ Atom json.RawMessage }
				if json.Unmarshal([]byte(a), &r) == nil && r.Atom != nil {
					lifts = append(lifts, lift(string(r.Atom)))
				}
			}
			conform(t, prover, "", lifts)
		})
	}
	atoms := map[string][]string{
		"isabelle": {
			atom([]string{"", ` > 0 \<and> `, " < 3"}, []int{0, 1}, []bool{false, false}),
			atom([]string{"", ` > 0 \<or> `, " < 3"}, []int{0, 1}, []bool{false, false}),
			atom([]string{`f ''鍵'' \<and> `, " > 0"}, []int{0}, []bool{false}),
			atom([]string{`\<forall>x. x > `, ` \<and> x < 3`}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", " [''鍵'']"}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", " [[CHR 0x41]]"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValString [CHR 0x41])"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValString [CHR 0xE9])"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValString [CHR 0xC3, CHR 0xA9])"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValString [CHR 0x0a])"}, []int{0}, []bool{false}),
			atom([]string{"csdf_exists ''T'' ", " (csdf_empty ", ` \<and> (`, " > 0))"}, []int{1, 0, 1}, []bool{false, false}),
			atom([]string{"csdf_eq ", ` \<or> `, " > 0"}, []int{0, 1}, []bool{false, false}),
			atom([]string{"f (csdf_at ", " [Busy])"}, []int{0}, []bool{false}),
			atom([]string{"", ` > 0 \<longrightarrow> csdf_empty`}, []int{0}, []bool{false}),
			atom([]string{"csdf_empty ", ` \<or> `, " > 0"}, []int{0, 1}, []bool{false, false}),
			atom([]string{"f (csdf_at ", " [''Busy''])"}, []int{0}, []bool{false}),
			atom([]string{"csdf_let (", " > 0) [(", ", ", "), (", ", ", ")]"}, []int{0, 0, 1, 0, 2}, []bool{false, false, false}),
			atom([]string{"csdf_at  ", "   [ ''Busy'' ,''Done'' ]"}, []int{0}, []bool{false}),
			atom([]string{"", " > 0"}, []int{0}, []bool{false}),
			atom([]string{"csdf_nothing ", ""}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", ""}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", " [Busy]"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValFloat False 3 99999)"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValFloat True 3 (-2))"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValFloat False 4 0)"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValInt (-0))"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValDict [(''b'', ValInt 1), (''a'', ValInt 2)])"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValArray [ValInt 1, ValBool True])"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (x + 1)"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (csdf_index ", " ", ")"}, []int{0, 1, 2}, []bool{false, false, false}),
			atom([]string{"csdf_index ", " ", ""}, []int{0, 1}, []bool{false, false}),
			atom([]string{`\<lbrakk>`, `\<rbrakk> csdf_empty`}, []int{0}, []bool{false}),
			atom([]string{`csdf_empty \<`, ""}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", " [''a'' ''b'']"}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", " ((''a'')", ""}, []int{0, 0}, []bool{false}),
			atom([]string{"csdf_empty ", ", x"}, []int{0}, []bool{false}),
			atom([]string{"(csdf_empty ", `) \<and> ((`, " > 0))"}, []int{0, 1}, []bool{false, false}),
			atom([]string{"csdf_empty ", ` \<and> `}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValInt ²)"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", " (ValInt ٣)"}, []int{0}, []bool{false}),
			`{"text": ["a"], "holes": [], "primed": 5}`, `{"text": ["a"]}`, `[1]`, `{"text": ["a", "b"], "holes": [-1], "primed": []}`,
		},
		"lean": {
			atom([]string{"", " > 0 ∧ ", " < 3"}, []int{0, 1}, []bool{false, false}),
			atom([]string{"csdf_at ", ` ["a\nb"]`}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", ` ["\xZZ"]`}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", ` ["\x41"]`}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", ` ["\x0a"]`}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", ` ["a`}, []int{0}, []bool{false}),
			atom([]string{"csdf_at ", ` ["a`, `"]`}, []int{0, 0}, []bool{false}),
			atom([]string{"csdf_let (", " > 0) [(", ", ", "), (", ", ", ")]"}, []int{0, 0, 1, 0, 2}, []bool{false, false, false}),
			atom([]string{"csdf_eq ", " (Val.ValFloat true 1 (-1))"}, []int{0}, []bool{false}),
			atom([]string{"csdf_eq ", ` (Val.ValDict [("a", Val.ValInt 1)])`}, []int{0}, []bool{false}),
			atom([]string{"csdf_empty ", " ∨ ", " > 0"}, []int{0, 1}, []bool{false, false}),
		},
	}
	for prover, as := range atoms {
		t.Run(prover+" lift", func(t *testing.T) {
			requests := []string{hello}
			for _, a := range as {
				requests = append(requests, lift(a))
			}
			conform(t, prover, "", requests)
		})
	}
}

func TestConformanceOfTheProtocol(t *testing.T) {
	defs := "definition next :: \"val \\<Rightarrow> val\" where \"next v \\<equiv> v\"\n"
	requests := []string{
		`{"op": "prelude"}`,
		`{"op": "hello", "protocol": 2}`,
		`{"op": "hello"}`,
		`{"op": "hello", "protocol": 3.0}`,
		`{"op": "hello", "protocol": "3"}`,
		``,
		`   `,
		`[1]`,
		`"a"`,
		`{"op": "prelude"}`,
		`{"op": "guard", "atom": {"text": ["x"], "holes": [], "primed": []}, "values": [[1]]}`,
		`{"op": "guard", "values": [[{"bogus": 1}]]}`,
		`{"op": "guard", "values": 5}`,
		`{"op": "guard", "envs": [{"x": {"tuple": [1]}}]}`,
		`{"op": "guard", "envs": [[1]]}`,
		`{"op": ["x"]}`,
		`{"op": 5}`,
		`{}`,
		`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1", "p2"], "atom": ` + atom([]string{"", " > ", ""}, []int{1, 0}, []bool{false, false}) + `}`,
		`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1"], "function": "next"}`,
		`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1", "p2"], "function": "pair"}`,
		`{"op": "define", "target": "isabelle", "name": "c", "params": [], "function": "origin"}`,
		`{"op": "define", "target": "isabelle", "name": "c", "params": ["p1"], "type": "Nat"}`,
		`{"op": "define", "name": "c", "params": ["v"], "function": "next"}`,
		`{"op": "define", "target": "lean", "type": "Nat", "name": "c", "params": ["p1"]}`,
		`{"op": "define", "target": 5, "type": "Nat", "name": "c", "params": ["p1"]}`,
		`{"op": "define", "target": null, "type": "Nat", "name": "c", "params": ["p1"]}`,
		`{"op": "define", "name": "c", "type": "Nat"}`,
		`{"op": "define", "name": "c", "params": []}`,
		`{"op": "define", "name": "c", "params": ["a", 1], "function": "f"}`,
		`{"op": "define", "name": "c", "params": ["a"], "atom": {"text": ["", ""], "holes": [3], "primed": []}}`,
		`{"op": "define", "name": "c", "params": ["a"], "atom": {"text": ["", ""], "holes": [-1], "primed": []}}`,
		`{"op": "render", "primed": []}`,
		`{"op": "render", "form": {"empty": [{"arg": 0}]}}`,
		`{"op": "lift"}`,
		`{"op": "prelude"}`,
		`{"op": "lint"}`,
		`not json`,
		`{"op": "prelude"} {}`,
		`[`, `{`, `[1`, `[1,`, `{"a"`, `{"a":`, `{"a":1`, `{"a":1,`, `{1:2}`, `"abc`, `"a\q"`, `"\u12"`, `"\u12g4"`,
		`-`, `1.`, `1e`, `01`, `tru`, `[1 2]`, `{"a" 1}`, `NaN`, `-Infinity`, `"\ud83d\ude00"`, `1 2`, `"\`, "\ufeff{}",
		`{"op": "hello", "protocol": 3, "op": "prelude"}`, `{"op": "prelude", "x": 1e400}`,
		`{"op": "render", "form": {"eq": [{"arg": 0}, {"value": NaN}]}, "primed": [true]}`,
		`{"op": "render", "form": {"eq": [{"arg": 0}, {"value": 1e400}]}, "primed": [true]}`,
	}
	for _, prover := range provers {
		t.Run(prover, func(t *testing.T) {
			conform(t, prover, defs, requests)
			conform(t, prover, "", []string{hello, `{"op": "prelude"}`})
		})
	}
}

func TestConformanceOfLiftOnArbitraryText(t *testing.T) {
	fragments := []string{"csdf_eq ", "csdf_at ", "csdf_let ", "csdf_empty ", "csdf_index ", "csdf_exists ", "csdf_hide ", "(", ")", "[", "]",
		", ", "''a''", "''b''", `"a"`, `"\x01"`, "ValInt ", "Val.ValInt ", "1", "(-2)", `\<and>`, "∧", `\<or>`, "CHR 0x41", "CHR 0xE9",
		"ValString ", "ValBool True", "Val.ValBool true", "ValFloat False 3 (-1)", "ValArray ", "ValDict ", "x", " ", "'", `\`, "-->", "if "}
	seed := uint32(1)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>8) % n
	}
	for _, prover := range provers {
		t.Run(prover, func(t *testing.T) {
			requests := []string{hello}
			for range 400 {
				var text []string
				var holes []int
				piece := ""
				for range 1 + next(10) {
					if next(4) == 0 {
						text = append(text, piece)
						holes = append(holes, next(3))
						piece = ""
					} else {
						piece += fragments[next(len(fragments))]
					}
				}
				text = append(text, piece)
				requests = append(requests, lift(atom(text, holes, []bool{false, true, false})))
			}
			conform(t, prover, "", requests)
		})
	}
}
