package animation

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSplitFrameShouldSeparateTheKeptVariablesFromTheRestOfAPost(t *testing.T) {
	tests := map[string]struct {
		post          string
		wantUnchanged []string
		wantRest      []string
	}{
		"what a post empties left in the rest": {
			post:          `@empty(a') ∧ @eq(b', b) ∧ @eq(c, c') ∧ @eq(d', "on") ∧ @eq(e', f)`,
			wantUnchanged: []string{"b", "c"},
			wantRest:      []string{"@empty(a')", `@eq(d', "on")`, "@eq(e', f)"},
		},
		"no rest when all is kept": {
			post:          `@eq(a, a') ∧ @eq(b', b)`,
			wantUnchanged: []string{"a", "b"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c := post(t, tt.post)

			// Execute
			unchanged, rest := SplitFrame(c)

			// Assert
			if diff := cmp.Diff(tt.wantUnchanged, unchanged); diff != "" {
				t.Errorf("SplitFrame() kept mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantRest, ClauseLines(rest)); diff != "" {
				t.Errorf("SplitFrame() rest mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFrameRowsShouldShowTheRestThenTheKeptVariablesLeavingOutAnEmptyRestBeforeThem(t *testing.T) {
	tests := map[string]struct {
		frame Frame
		want  []FrameRow
	}{
		"a rest and kept variables": {
			frame: Frame{RestLines: []string{"@eq(n', 1)"}, Unchanged: []string{"m", "k"}},
			want:  []FrameRow{{Kind: RowRest, Lines: []string{"@eq(n', 1)"}}, {Kind: RowKept, Lines: []string{"m", "k"}}},
		},
		"only kept variables": {
			frame: Frame{Unchanged: []string{"m"}},
			want:  []FrameRow{{Kind: RowKept, Lines: []string{"m"}}},
		},
		"only a rest": {
			frame: Frame{RestLines: []string{"@eq(n', 1)"}},
			want:  []FrameRow{{Kind: RowRest, Lines: []string{"@eq(n', 1)"}}},
		},
		"nothing": {
			frame: Frame{},
			want:  []FrameRow{{Kind: RowRest}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.frame.Rows()

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Frame.Rows() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestFrameShouldBeWrittenInJSONWithItsRowsSoAFrontEndLaysThemOutAsEveryDisplayToolDoes(t *testing.T) {
	// Setup
	f := Frame{RestLines: []string{"@eq(n', 1)"}, Unchanged: []string{"m"}}

	// Execute
	got, err := json.Marshal(f)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Rows []struct {
			Kind  string   `json:"kind"`
			Lines []string `json:"lines"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(got, &decoded); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		Kind  string   `json:"kind"`
		Lines []string `json:"lines"`
	}{{Kind: "rest", Lines: []string{"@eq(n', 1)"}}, {Kind: "kept", Lines: []string{"m"}}}
	if diff := cmp.Diff(want, decoded.Rows); diff != "" {
		t.Errorf("rows mismatch (-want +got):\n%s\nin %s", diff, got)
	}
}

func TestFrameShouldBeWrittenInJSONByItsLinesAloneWithoutTheTextOfItsRest(t *testing.T) {
	// Setup
	f := Frame{RestLines: []string{"@eq(n', 1)"}, Unchanged: []string{"m"}}

	// Execute
	got, err := json.Marshal(f)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(got, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["rest"]; ok {
		t.Errorf("the frame is written with the text of its rest: %s", got)
	}
}
