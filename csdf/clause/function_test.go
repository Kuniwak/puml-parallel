package clause

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// functionNames are the cases of testdata/function_names.json.
type functionNames struct {
	Named []struct {
		Case string   `json:"case"`
		Text string   `json:"text"`
		Name string   `json:"name"`
		Args []string `json:"args"`
	} `json:"named"`
}

func TestFunctionOfAnAtomAsTheSharedCasesSay(t *testing.T) {
	// Setup
	data, err := os.ReadFile("testdata/function_names.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases functionNames
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases.Named {
		t.Run(tc.Case, func(t *testing.T) {
			f, err := ParseStep2(tc.Text)
			if err != nil {
				t.Fatal(err)
			}
			a := firstAtom(f)
			want := Function{Name: tc.Name, Args: []Term{}}
			for _, n := range tc.Args {
				want.Args = append(want.Args, pre(n))
			}

			// Execute
			got, err := FunctionOf(a)

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %v", err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// Holes whose arguments are not names before the step (a path, a value after
// the step), which the shared cases leave out.
func TestFunctionOfAnAtomWithHolesOnlyGoReads(t *testing.T) {
	tests := map[string]struct {
		text string
		want Function
	}{
		"a term hole before a name gets a space": {text: "${m[k]}foo", want: Function{Name: "$_0 foo", Args: []Term{Index{Map: pre("m"), Key: pre("k")}}}},
		"a primed hole":                          {text: "$x' = $x", want: Function{Name: "$_0 = $_1", Args: []Term{post("x"), pre("x")}}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := ParseStep2(tc.text)
			if err != nil {
				t.Fatal(err)
			}
			a := firstAtom(f)

			// Execute
			got, err := FunctionOf(a)

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFunctionPiecesAreTheTextAndHolesOfTheAtomNamed(t *testing.T) {
	// Setup
	data, err := os.ReadFile("testdata/function_names.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases functionNames
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	texts := []string{"${m[k]}foo", "$x' = $x", "$k は古い", `a \$b $c`}
	for _, tc := range cases.Named {
		texts = append(texts, tc.Text)
	}
	for _, text := range texts {
		t.Run(text, func(t *testing.T) {
			f, err := ParseStep2(text)
			if err != nil {
				t.Fatal(err)
			}
			a := firstAtom(f)
			w, _, err := Wire(a)
			if err != nil {
				t.Fatal(err)
			}
			fn, err := FunctionOf(a)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			pieces, holes, err := FunctionPieces(fn.Name)

			// Assert
			if err != nil {
				t.Fatalf("want nil, got %v", err)
			}
			if diff := cmp.Diff(w.Text, pieces); diff != "" {
				t.Errorf("text mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(w.Holes, holes); diff != "" {
				t.Errorf("holes mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
