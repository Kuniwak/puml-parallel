package golang

import (
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

func TestGenerateSource(t *testing.T) {
	cases := map[string]struct {
		file          string
		formal        map[string]string
		want          []string
		wantErrPrefix string
	}{
		"of the diagram, taking the atoms of the formal twin": {
			file: "testdata/counter.puml", formal: map[string]string{"go": "testdata/counter_go.puml"},
			want: []string{"return count < 2"},
		},
		"of a promoted diagram named after its file": {
			file: "testdata/library.puml",
			want: []string{"func StartLibrary() *Party {", "type Member = map[string]any"},
		},
		"refusing a formal twin it cannot read, named by its language and its file": {
			file: "testdata/counter.puml", formal: map[string]string{"go": "testdata/no_such.puml"},
			wantErrPrefix: "the formal twin in go, testdata/no_such.puml: ",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			src := Source{Path: c.file, Base: "testdata", Bytes: readFile(t, c.file), Formal: c.formal}

			// Execute
			out, _, err := GenerateSource(src, SourceOptions{Package: "main", Spell: goSpell}, coreio.NoLift)

			// Assert
			if c.wantErrPrefix != "" {
				if err == nil || !strings.HasPrefix(err.Error(), c.wantErrPrefix) {
					t.Errorf("err = %v, want one beginning %q", err, c.wantErrPrefix)
				}
				return
			}
			assertContainsAll(t, out, err, c.want)
		})
	}
}

func TestGenerateTreeSourceNamesTheProgramAfterItsFile(t *testing.T) {
	// Setup
	src := Source{Path: "testdata/clocks.json", Base: "testdata", Bytes: readFile(t, "testdata/clocks.json"), Formal: map[string]string{"go": "testdata/clocks_go.json"}}

	// Execute
	out, err := GenerateTreeSource(src, SourceOptions{Package: "main", Spell: goSpell}, coreio.NoLift)

	// Assert
	assertContainsAll(t, out, err, []string{"func StartClocks() *Party {", "go runClock(p0)", "return count < 2"})
}

func TestNameOfFile(t *testing.T) {
	cases := map[string]struct{ path, want string }{
		"a file":         {"dir/clock_go.puml", "clock_go"},
		"standard input": {"-", "System"},
		"no path":        {"", "System"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := NameOfFile(c.path)

			// Assert
			if got != c.want {
				t.Errorf("NameOfFile(%q) = %q, want %q", c.path, got, c.want)
			}
		})
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	bs, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

func assertContainsAll(t *testing.T, out []byte, err error, want []string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range want {
		if !strings.Contains(string(out), w) {
			t.Errorf("want %q in\n%s", w, out)
		}
	}
}
