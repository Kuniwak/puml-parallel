package proto_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

type countAnswer func(clause.And, core.Role, *core.Language) (int, error)

func TestReplayedAnswersGivesTheAnswersRecordingAnswersRecordedInTheirOrder(t *testing.T) {
	// Setup
	n := 0
	recording, recorded := proto.RecordingAnswers(countAnswer(func(clause.And, core.Role, *core.Language) (int, error) {
		n++
		return n, nil
	}), func(i int) (string, error) { return strconv.Itoa(i), nil })
	for range 2 {
		if _, err := recording(clause.And{}, core.RoleGuard, nil); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := recorded()
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := proto.ReplayedAnswers[countAnswer](raw, strconv.Atoi, "who", "counted")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	var got []int
	for range 2 {
		i, err := replayed(clause.And{}, core.RoleGuard, nil)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, i)
	}

	// Assert
	if want := []int{1, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("replayed %v; want %v", got, want)
	}
}

func TestReplayedAnswersRefusesAskingMoreThanItRecorded(t *testing.T) {
	// Setup
	replayed, err := proto.ReplayedAnswers[countAnswer]([]byte(`[]`), strconv.Atoi, "who", "counted")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = replayed(clause.And{}, core.RoleGuard, nil)

	// Assert
	if want := "who: 0 clauses counted, but more asked"; err == nil || err.Error() != want {
		t.Errorf("err = %v; want %q", err, want)
	}
}
