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

func TestFrameShouldBeWrittenInJSONByItsLinesWithItsRowsAndNoTextOfItsRest(t *testing.T) {
	tests := map[string]struct {
		frame Frame
		want  string
	}{
		"a rest and kept variables": {
			frame: Frame{RestLines: []string{"@eq(n', 1)"}, Unchanged: []string{"m"}},
			want:  `{"rest_lines":["@eq(n', 1)"],"unchanged":["m"],"rows":[{"kind":"rest","lines":["@eq(n', 1)"]},{"kind":"kept","lines":["m"]}]}`,
		},
		"only kept variables": {
			frame: Frame{Unchanged: []string{"m"}},
			want:  `{"unchanged":["m"],"rows":[{"kind":"kept","lines":["m"]}]}`,
		},
		"nothing": {
			frame: Frame{},
			want:  `{"rows":[{"kind":"rest"}]}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := json.Marshal(tt.frame)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var gotFields, wantFields any
			if err := json.Unmarshal(got, &gotFields); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tt.want), &wantFields); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(wantFields, gotFields); diff != "" {
				t.Errorf("JSON of the frame mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
