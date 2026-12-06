package tracechk_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

func TestNewMode(t *testing.T) {
	testCases := map[string]struct {
		Reading tracechk.Reading
		Expect  tracechk.Expect
		WantErr bool
	}{
		"must, member":           {Reading: tracechk.ReadingMust, Expect: tracechk.ExpectMember},
		"may, member":            {Reading: tracechk.ReadingMay, Expect: tracechk.ExpectMember},
		"may, absent":            {Reading: tracechk.ReadingMay, Expect: tracechk.ExpectAbsent},
		"must, absent":           {Reading: tracechk.ReadingMust, Expect: tracechk.ExpectAbsent, WantErr: true},
		"an unknown reading":     {Reading: tracechk.Reading(99), Expect: tracechk.ExpectMember, WantErr: true},
		"an unknown expectation": {Reading: tracechk.ReadingMay, Expect: tracechk.Expect(99), WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			m, err := tracechk.NewMode(tc.Reading, tc.Expect)

			// Assert
			if tc.WantErr {
				if err == nil {
					t.Errorf("want an error, got %#v", m)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if m.Reading() != tc.Reading || m.Expect() != tc.Expect {
				t.Errorf("got %#v", m)
			}
		})
	}
}

func TestModeViolated(t *testing.T) {
	shown := tracechk.RefusalStep{Paths: []tracechk.RefusalPath{{Dst: "a"}}}
	testCases := map[string]struct {
		Expect  tracechk.Expect
		Results []tracechk.Result
		Want    bool
	}{
		"member: an accepted trace is no violation": {
			Expect: tracechk.ExpectMember, Results: []tracechk.Result{{}},
		},
		"member: a rejected trace is one": {
			Expect: tracechk.ExpectMember, Results: []tracechk.Result{{}, {Rejection: &tracechk.Rejection{}}}, Want: true,
		},
		"member: a trace no run performs is one": {
			Expect: tracechk.ExpectMember, Results: []tracechk.Result{{Unperformed: &tracechk.Unperformed{}}}, Want: true,
		},
		"member: a refusal the diagram cannot make is one": {
			Expect: tracechk.ExpectMember, Results: []tracechk.Result{{Unrefused: &tracechk.Unrefused{}}}, Want: true,
		},
		"absent: an accepted trace whose refusals are all shown is one": {
			Expect: tracechk.ExpectAbsent, Results: []tracechk.Result{{Refused: []tracechk.RefusalStep{shown}}}, Want: true,
		},
		"absent: a trace no run performs is no violation": {
			Expect: tracechk.ExpectAbsent, Results: []tracechk.Result{{Unperformed: &tracechk.Unperformed{}}},
		},
		"absent: a refusal the diagram cannot make is no violation": {
			Expect: tracechk.ExpectAbsent, Results: []tracechk.Result{{Unrefused: &tracechk.Unrefused{}}},
		},
		"absent: a refusal not shown is no violation": {
			Expect: tracechk.ExpectAbsent, Results: []tracechk.Result{{Refused: []tracechk.RefusalStep{shown, {}}}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			m, err := tracechk.NewMode(tracechk.ReadingMay, tc.Expect)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := m.Violated(tc.Results)

			// Assert
			if got != tc.Want {
				t.Errorf("Violated = %v, want %v", got, tc.Want)
			}
		})
	}
}
