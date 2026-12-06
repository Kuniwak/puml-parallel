package layout

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestIDsNextGivesIDsOfThePrefixTheDrawingDoesNotUse(t *testing.T) {
	// Setup
	doc := Doc{Groups: []Group{{ID: "ent0002"}, {ID: "ent0007"}, {ID: "lnk0001"}, {ID: "ent12a"}}}
	ids := doc.IDs()

	// Execute
	got := []string{ids.Next("ent0001"), ids.Next("ent0099"), ids.Next("lnk0001"), ids.Next("not0001")}

	// Assert
	want := []string{"ent0008", "ent0009", "lnk0002", "not0001"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Next() mismatch (-want +got):\n%s", diff)
	}
}
