package layout

import (
	"strings"
	"testing"
)

func TestSourceIncluderReadsWhatTheSourceRecordedAndRefusesTheRest(t *testing.T) {
	src := Source{Name: "d.puml", Includes: []Included{{From: "d.puml", Path: "a.puml", Name: "lib/a.puml", Text: "x"}}}
	tests := map[string]struct {
		from, path, wantName, wantErr string
	}{
		"an !include recorded":                  {from: "d.puml", path: "a.puml", wantName: "lib/a.puml"},
		"the same path in another file, not it": {from: "lib/a.puml", path: "a.puml", wantErr: `"a.puml" in "lib/a.puml"`},
		"an !include the source did not read":   {from: "d.puml", path: "b.puml", wantErr: `"b.puml"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, _, err := src.Includer()(tt.from, tt.path)

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("want an error telling %s, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil || got != tt.wantName {
				t.Errorf("got %q, %v, want %q", got, err, tt.wantName)
			}
		})
	}
}
