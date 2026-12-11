package coreio_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

func TestReadTreeJSONTellsJSONByItsOpeningBrace(t *testing.T) {
	// Setup
	tree, err := csdf.ParseStep2("", strings.NewReader("@startuml\nstate \"S\" as s0\n[*] --> s0\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	bs, err := cst.MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		raw     string
		wantErr string
	}{
		"JSON":                                       {raw: string(bs)},
		"JSON after whitespace":                      {raw: " \n\t" + string(bs)},
		"JSON after a UTF-8 BOM":                     {raw: "\xef\xbb\xbf" + string(bs)},
		"PlantUML after a UTF-8 BOM":                 {raw: "\xef\xbb\xbf@startuml\nstate \"S\" as s0\n[*] --> s0\n@enduml\n", wantErr: "not PlantUML; run csdfparse on the diagram first"},
		"JSON of another kind":                       {raw: `{"version":3,"name":""}`, wantErr: `want kind "csdf-syntax-tree" version 6, got kind "" version 3`},
		"a tree of version 5, before the reads node": {raw: `{"kind":"csdf-syntax-tree","version":5,"name":"","line":1,"col":1,"body":[]}`, wantErr: `want kind "csdf-syntax-tree" version 6, got kind "csdf-syntax-tree" version 5`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := coreio.ReadTreeJSON(strings.NewReader(c.raw))

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("got %v, want an error containing %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Body) != 2 {
				t.Errorf("body = %v, want the state and the start edge", got.Body)
			}
		})
	}
}

func TestReadTreeJSONRefusesATreeDeclaringRepresentations(t *testing.T) {
	// Setup
	tree, err := csdf.ParseRepresentations("", strings.NewReader("@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s0\n[*] --> s0 : a \\n b\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	bs, err := cst.MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = coreio.ReadTreeJSON(bytes.NewReader(bs))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "csdfswitch -representation") {
		t.Errorf("got %v, want a refusal naming csdfswitch -representation", err)
	}
}

func TestLooksLikeJSONTellsJSONByItsOpeningBrace(t *testing.T) {
	cases := map[string]struct {
		raw  string
		want bool
	}{
		"JSON":                       {raw: `{"kind":"csdf-syntax-tree"}`, want: true},
		"JSON after whitespace":      {raw: " \n\t{}", want: true},
		"JSON after a UTF-8 BOM":     {raw: "\xef\xbb\xbf{}", want: true},
		"PlantUML after a UTF-8 BOM": {raw: "\xef\xbb\xbf@startuml\n@enduml\n", want: false},
		"PNG":                        {raw: "\x89PNG\r\n\x1a\n", want: false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := coreio.LooksLikeJSON([]byte(c.raw))

			// Assert
			if got != c.want {
				t.Errorf("LooksLikeJSON(%q) = %v, want %v", c.raw, got, c.want)
			}
		})
	}
}
