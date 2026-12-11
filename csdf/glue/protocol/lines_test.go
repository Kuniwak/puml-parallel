package protocol_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

func TestLinesGiveReadsLangEqualsCmdOncePerLanguage(t *testing.T) {
	tests := map[string]struct {
		words    []string
		want     protocol.Lines
		wantSaid string
	}{
		"two languages":                 {words: []string{"python=csdfglue-python defs.py", "ja=csdfglue-ja"}, want: protocol.Lines{"python": "csdfglue-python defs.py", "ja": "csdfglue-ja"}},
		"a command line holding =":      {words: []string{"go=g -x=1"}, want: protocol.Lines{"go": "g -x=1"}},
		"no language":                   {words: []string{"csdfglue-python"}, wantSaid: "want LANG=CMD"},
		"no command line":               {words: []string{"python="}, wantSaid: "want LANG=CMD"},
		"a language not of the grammar": {words: []string{"Py=g"}, wantSaid: "not of the grammar"},
		"a language twice":              {words: []string{"go=a", "go=b"}, wantSaid: "a glue of go is given twice"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var got protocol.Lines

			// Execute
			var err error
			for _, w := range tc.words {
				if err = got.Give(w); err != nil {
					break
				}
			}

			// Assert
			if tc.wantSaid != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantSaid) {
					t.Errorf("want an error holding %q, got %v", tc.wantSaid, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLinesWordsAreLangEqualsCmdInTheOrderOfTheLanguages(t *testing.T) {
	// Setup
	l := protocol.Lines{"python": "p defs.py", "go": "g"}

	// Execute
	got := l.Words()

	// Assert
	if diff := cmp.Diff([]string{"go=g", "python=p defs.py"}, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
