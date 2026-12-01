package value

import "testing"

func TestRenamingsAreEveryPermutationWithinEachGroup(t *testing.T) {
	// Execute
	got := Renamings([][]string{{"a", "b"}, {"x", "y", "z"}})

	// Assert
	if len(got) != 12 {
		t.Errorf("want 2 × 6 renamings, got %d", len(got))
	}
	for _, r := range got {
		if (r["a"] != "a" && r["a"] != "b") || r["x"] == "a" || r["x"] == "b" {
			t.Errorf("a renaming crosses its group: %v", r)
		}
	}
}

func TestRenameRenamesTheStringsAtAnyDepth(t *testing.T) {
	// Setup
	v := Map(Entry{Key: String("a"), Val: Rec("s", Map(Entry{Key: String("f"), Val: Set(String("b"), Int(1))}))})

	// Execute
	got := Rename(v, map[string]string{"a": "b", "b": "a"})

	// Assert
	want := Map(Entry{Key: String("b"), Val: Rec("s", Map(Entry{Key: String("f"), Val: Set(String("a"), Int(1))}))})
	if !Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
