package value

import "testing"

func field(k string, v *Value) Entry { return Entry{Key: String(k), Val: v} }

func TestVisibleIsAValueAsAGlueSeesIt(t *testing.T) {
	byState := map[string]Seen{"open": {Fields: map[string]bool{"c": true}, At: []string{"live"}, Views: []string{"live"}}}
	rec := Rec("open", Map(field("c", Int(1)), field("d", Int(2))))
	tests := map[string]struct {
		v, want *Value
		seen    map[string]Seen
	}{
		"an instance at a state seen": {v: rec, seen: byState,
			want: Instance(Map(field("c", Int(1))), []string{"live"}, []string{"live"})},
		"an instance at a state not seen": {v: rec, seen: nil, want: Map(field("c", Int(1)), field("d", Int(2)))},
		"an instance in a map":            {v: Map(field("k", rec)), seen: nil, want: Map(field("k", Map(field("c", Int(1)), field("d", Int(2)))))},
		"an instance in a tuple":          {v: Tuple(rec), seen: nil, want: Tuple(Map(field("c", Int(1)), field("d", Int(2))))},
		"a value holding none":            {v: Set(Int(1)), seen: byState, want: Set(Int(1))},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Visible(tc.v, tc.seen)

			// Verify
			if !Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestForgetViewsHoldsEachInstanceAsTheMapOfItsFields(t *testing.T) {
	// Setup
	fields := Map(field("c", Int(1)))
	v := Tuple(Instance(fields, []string{"live"}, []string{"live"}))

	// Execute
	got := ForgetViews(v)

	// Verify
	if want := Tuple(fields); !Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
