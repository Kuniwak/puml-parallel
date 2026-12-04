package cover

import (
	"reflect"
	"strings"
	"testing"
)

func TestReadRowsShouldReadOneRowPerLine(t *testing.T) {
	in := `{"candidate":"a","criterion":"edge","item":"e1"}
{"candidate":"b","criterion":"guard","item":"g1","weight":2}
`
	got, err := ReadRows(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}

	w := 2.0
	want := []Row{
		{Candidate: "a", Criterion: "edge", Item: "e1"},
		{Candidate: "b", Criterion: "guard", Item: "g1", Weight: &w},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestReadRowsShouldRefuseALineMissingAField(t *testing.T) {
	_, err := ReadRows(strings.NewReader(`{"candidate":"a","item":"e1"}` + "\n"))

	if err == nil || !strings.Contains(err.Error(), `line 1: no "criterion"`) {
		t.Errorf("got %v, want a refusal naming line 1 and criterion", err)
	}
}

func TestReadRowsShouldRefuseAnUnknownField(t *testing.T) {
	_, err := ReadRows(strings.NewReader(`{"candidate":"a","criterion":"edge","item":"e1","wieght":2}` + "\n"))

	if err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("got %v, want a refusal naming line 1", err)
	}
}

func TestReadRowsShouldSkipBlankLines(t *testing.T) {
	got, err := ReadRows(strings.NewReader("\n" + `{"candidate":"a","criterion":"edge","item":"e1"}` + "\n\n"))
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 {
		t.Errorf("got %+v, want one row", got)
	}
}

func TestReadKeysShouldReadTheUniverse(t *testing.T) {
	got, err := ReadKeys(strings.NewReader(`{"criterion":"edge","item":"e1"}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, []Key{{"edge", "e1"}}) {
		t.Errorf("got %+v", got)
	}
}

func TestReadKeysShouldAcceptRowsOfCandidates(t *testing.T) {
	got, err := ReadKeys(strings.NewReader(`{"candidate":"a","criterion":"edge","item":"e1"}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, []Key{{"edge", "e1"}}) {
		t.Errorf("got %+v", got)
	}
}
