package animation

import (
	"encoding/json"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFrameOfShouldSeparateTheUnchangedVariablesLeavingWhatAPostEmptiesInTheRest(t *testing.T) {
	// Setup
	c := post(t, `@empty(a') ∧ @eq(b', b) ∧ @eq(c, c') ∧ @eq(d', "on") ∧ @eq(e', f)`)

	// Execute
	got := FrameOf(c)

	// Assert
	want := Frame{RestLines: []string{"@empty(a')", `@eq(d', "on")`, "@eq(e', f)"}, Unchanged: []string{"b", "c"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FrameOf() mismatch (-want +got):\n%s", diff)
	}
}

func TestFrameOfShouldLeaveNoneWhenAllIsFrame(t *testing.T) {
	// Setup
	c := post(t, `@eq(a, a') ∧ @eq(b', b)`)

	// Execute
	got := FrameOf(c)

	// Assert
	want := Frame{Unchanged: []string{"a", "b"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FrameOf() mismatch (-want +got):\n%s", diff)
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
	f := FrameOf(post(t, `@eq(n', 1) ∧ @eq(m', m)`))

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
