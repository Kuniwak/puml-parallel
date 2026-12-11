package core_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

func TestRemovedAreTheVariablesEachPassSaysItRemoved(t *testing.T) {
	tests := map[string]struct {
		annotations map[string]json.RawMessage
		want        map[string][]string
		wantErr     bool
	}{
		"none":                        {},
		"a pass removing some":        {annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"removed":["k"]}`)}, want: map[string][]string{"csdfirbmcshrink": {"k"}}},
		"a pass removing none":        {annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"removed":[]}`)}, want: map[string][]string{"csdfirbmcshrink": {}}},
		"a pass saying another thing": {annotations: map[string]json.RawMessage{"other": json.RawMessage(`{"x":1}`)}},
		"removed not names":           {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"removed":1}`)}, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{Annotations: tc.annotations}

			// Execute
			got, err := d.Removed()

			// Verify
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Removed (-want +got):\n%s", diff)
			}
		})
	}
}

func TestIndependentIsTheIndependenceAPassAnnotates(t *testing.T) {
	tests := map[string]struct {
		annotations map[string]json.RawMessage
		want        core.Independence
		wantErr     bool
	}{
		"none": {},
		"a pass's": {annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"independent":{"open":{"tickets":{"0":"id","3":"id"}}}}`)},
			want: core.Independence{"open": {"tickets": {0: "id", 3: "id"}}}},
		"a pass finding none": {annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"independent":{}}`)},
			want: core.Independence{}},
		"a pass saying another thing": {annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"removed":[]}`)}},
		"an edge not an index":        {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"independent":{"s":{"m":{"x":"id"}}}}`)}, wantErr: true},
		"two passes saying it": {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"independent":{}}`), "q": json.RawMessage(`{"independent":{}}`)},
			wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{Annotations: tc.annotations}

			// Execute
			got, err := d.Independent()

			// Verify
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Independent (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSymmetryIsTheSymmetryAPassAnnotates(t *testing.T) {
	tests := map[string]struct {
		annotations map[string]json.RawMessage
		want        *core.Symmetry
		wantErr     bool
	}{
		"none": {},
		"a pass's": {annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"symmetry":{"groups":[["a","b"]],"names":["owner","tickets"],"fields":["by"],"maps":["tickets"]}}`)},
			want: &core.Symmetry{Groups: [][]string{{"a", "b"}}, Names: []string{"owner", "tickets"}, Fields: []string{"by"}, Maps: []string{"tickets"}}},
		"a pass saying another thing": {annotations: map[string]json.RawMessage{"csdfirbmcshrink": json.RawMessage(`{"removed":[]}`)}},
		"no group":                    {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"symmetry":{"groups":[],"names":[],"fields":[],"maps":[]}}`)}, wantErr: true},
		"two passes saying it": {annotations: map[string]json.RawMessage{"p": json.RawMessage(`{"symmetry":{"groups":[["a"]]}}`), "q": json.RawMessage(`{"symmetry":{"groups":[["a"]]}}`)},
			wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &core.Diagram{Annotations: tc.annotations}

			// Execute
			got, err := d.Symmetry()

			// Verify
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Symmetry (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAnnotateWritesThePassesKeysKeepingTheRestAsRead(t *testing.T) {
	tests := map[string]struct {
		raw, want string
		wantErr   bool
	}{
		"none before":           {raw: `{"x":1}`, want: `{"annotations":{"p":{"n":1}},"x":1}`},
		"another kept":          {raw: `{"annotations":{"q":{}}}`, want: `{"annotations":{"p":{"n":1},"q":{}}}`},
		"its own replaced":      {raw: `{"annotations":{"p":{"n":0}}}`, want: `{"annotations":{"p":{"n":1}}}`},
		"its other keys kept":   {raw: `{"annotations":{"p":{"m":0}}}`, want: `{"annotations":{"p":{"m":0,"n":1}}}`},
		"its own no object":     {raw: `{"annotations":{"p":[]}}`, wantErr: true},
		"a number kept as read": {raw: `{"n":12345678901234567890}`, want: `{"annotations":{"p":{"n":1}},"n":12345678901234567890}`},
		"annotations no object": {raw: `{"annotations":[]}`, wantErr: true},
		"no object":             {raw: `[]`, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := core.Annotate(strings.NewReader(tc.raw), "p", map[string]any{"n": 1})

			// Verify
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v", err)
			}
			if diff := cmp.Diff(tc.want, string(got)); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
