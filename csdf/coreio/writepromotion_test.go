package coreio_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/diagramtest"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestWritePromotionCanonical(t *testing.T) {
	// Setup
	source := `@startuml G
' a comment for the picture
state "稼働中" as running {
  running : n ; Nat
  running : reviews ; ReviewId ⇸ Review
  running : members ; MemberId ⇸ Member
  state "reviews : (r : ReviewId) ⇸ Review" as rR <<promote>> {
    !include local/REVIEW.puml
  }
  state "members : (m : MemberId) ⇸ Member" as rM <<promote>>
}
state "縮退中" as degraded {
  degraded : reviews ; ReviewId ⇸ Review
  degraded : members ; MemberId ⇸ Member
  state "members : (m : MemberId) ⇸ Member" as dM <<promote>> {
    !include "local/MEMBER.puml"
  }
}
[*] --> running : $n' = 0
running --> degraded : DEGRADE
degraded --> running : RECOVER
note as z
  assume fair
end note
note as s2
  sync REVIEW_END : reviews(r).END, members(m)
end note
note as s1
  sync BEGIN : reviews(r), members(m).BEGIN_REVIEW ; $n > 0
end note
note bottom of rR
  constrain REVIEW?r ; $r は x
end note
note as c
  constrain BEGIN?r?m ; $m は y
  prose under the directive
end note
' CSDF-POST-MODE predicate
@enduml
`
	p, err := coreio.ReadPromotionAsWritten("test.puml", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := coreio.WritePromotion(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := `@startuml G
state "縮退中" as degraded {
  degraded : reviews ; ReviewId ⇸ Review
  degraded : members ; MemberId ⇸ Member
  state "members : (m : MemberId) ⇸ Member" as dM <<promote>> {
    !include local/MEMBER.puml
  }
}
state "稼働中" as running {
  running : n ; Nat
  running : reviews ; ReviewId ⇸ Review
  running : members ; MemberId ⇸ Member
  state "members : (m : MemberId) ⇸ Member" as rM <<promote>>
  state "reviews : (r : ReviewId) ⇸ Review" as rR <<promote>> {
    !include local/REVIEW.puml
  }
}
[*] --> running : $n' = 0
degraded --> running : RECOVER
running --> degraded : DEGRADE
note as s1
  sync BEGIN : reviews(r), members(m).BEGIN_REVIEW ; $n > 0
end note
note as s2
  sync REVIEW_END : reviews(r).END, members(m)
end note
note as c
  constrain BEGIN?r?m ; $m は y
end note
note as constrain2
  constrain REVIEW?r ; $r は x
end note
note as z
  assume fair
end note
' CSDF-POST-MODE predicate
@enduml
`
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("WritePromotion (-want +got):\n%s", diff)
	}
}

func TestWritePromotionKeepsTheInputFunctionsByChannel(t *testing.T) {
	// Setup
	source := `@startuml G
state "稼働中" as running {
  state "cs : (k : K) ⇸ Counter" as rC <<promote>> {
    !include local/COUNTER.puml
  }
}
' CSDF-INPUTS start = Jobs; 2, 1
' CSDF-INPUTS make = Keys; 1
[*] --> running
' CSDF-POST-MODE predicate
@enduml
`
	p, err := coreio.ReadPromotionAsWritten("test.puml", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := coreio.WritePromotion(p)
	if err != nil {
		t.Fatal(err)
	}

	// Assert
	want := "@startuml G\n' CSDF-INPUTS make = Keys; 1\n' CSDF-INPUTS start = Jobs; 2, 1\nstate "
	if !strings.HasPrefix(got, want) {
		t.Errorf("WritePromotion: got\n%s\nwant it to start with\n%s", got, want)
	}
}

func TestWritePromotionExpandsAsTheSourceAndIsIdempotent(t *testing.T) {
	paths, err := diagramtest.GlobalDiagrams(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		dir := filepath.Dir(path)
		t.Run(filepath.Base(path), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			sorted := writePromotion(t, string(raw))
			if again := writePromotion(t, sorted); again != sorted {
				t.Errorf("not idempotent (-once +twice):\n%s", cmp.Diff(sorted, again))
			}
			// The sorted source draws its edges on other lines, outside the
			// meaning of the diagram.
			if diff := cmp.Diff(expand(t, string(raw), dir), expand(t, sorted, dir), cmpopts.IgnoreTypes([]core.Position(nil))); diff != "" {
				t.Errorf("expands otherwise (-source +sorted):\n%s", diff)
			}
		})
	}
}

func writePromotion(t *testing.T, source string) string {
	t.Helper()
	p, err := coreio.ReadPromotionAsWritten("test.puml", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	text, err := coreio.WritePromotion(p)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func expand(t *testing.T, source, dir string) *core.Diagram {
	t.Helper()
	p, err := step2test.ReadPromotion("test.puml", strings.NewReader(source), coreio.FileIncluder(dir))
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := coreio.Expand(p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestWritePromotionRefusesAGeneratedIDThatClashes(t *testing.T) {
	// Setup
	p, err := coreio.ReadPromotionAsWritten("test.puml", strings.NewReader(`@startuml
state "稼働中" as constrain1 {
  state "receipts : (r : ReceiptId) ⇸ Receipt" as rR <<promote>> {
    !include local/RECEIPT.puml
  }
}
[*] --> constrain1
note bottom of rR
  constrain RECEIVE?r ; $r は x
end note
' CSDF-POST-MODE predicate
@enduml
`))

	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = coreio.WritePromotion(p)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "constrain1") {
		t.Errorf("want an error naming constrain1, got %v", err)
	}
}

func TestWritePromotionFloatsANoteAtASideOfTheDiagram(t *testing.T) {
	// Setup
	p, err := coreio.ReadPromotionAsWritten("test.puml", strings.NewReader(`@startuml
state "稼働中" as running {
  state "receipts : (r : ReceiptId) ⇸ Receipt" as rR <<promote>> {
    !include local/RECEIPT.puml
  }
}
[*] --> running
note bottom
  sync RECEIVE : receipts(r)
end note
' CSDF-POST-MODE predicate
@enduml
`))

	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := coreio.WritePromotion(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "note as sync_RECEIVE\n  sync RECEIVE : receipts(r)\nend note\n") {
		t.Errorf("want the sync in a note floating as sync_RECEIVE, got %s", got)
	}
}

func TestWritePromotionKeepsTheLanguageTheGlobalDiagramRecords(t *testing.T) {
	// Setup
	source := `@startuml G
' CSDF-LANGUAGE go 2
state "稼働中" as running {
  state "cs : (k : K) ⇸ Counter" as rC <<promote>> {
    !include local/COUNTER.puml
  }
}
[*] --> running
' CSDF-POST-MODE predicate
@enduml
`
	p, err := coreio.ReadPromotionAsWritten("test.puml", strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := coreio.WritePromotion(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := "@startuml G\n' CSDF-LANGUAGE go 2\nstate "
	if !strings.HasPrefix(got, want) {
		t.Errorf("WritePromotion: got\n%s\nwant it to start with\n%s", got, want)
	}
}
