package core_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
)

// promoted is promote(p), failing t on an error.
func promoted(t *testing.T, p core.Promotion) *core.Diagram {
	t.Helper()
	d, _, err := promote(p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestEachOperationCarriesTheLocalStatesOfTheFamilies(t *testing.T) {
	doors := core.FamilyStates{Map: "doors", Key: "loc", Init: "none", States: []string{"none", "shut"}, Vars: map[string][]string{}}
	keys := core.FamilyStates{Map: "keys", Key: "s", Init: "none", States: []string{"none", "held"}, Vars: map[string][]string{}}
	tests := map[string]struct {
		do   func(t *testing.T) (*core.Diagram, error)
		want []core.FamilyStates
	}{
		"Promote writes the local states of each family": {
			do: func(t *testing.T) (*core.Diagram, error) {
				d, _, err := promote(core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{
					{Map: "locations", ID: "loc", Local: location(t)}, {Map: "doors", ID: "d", Local: door()},
				}})
				return d, err
			},
			want: []core.FamilyStates{
				{Map: "doors", Key: "d", Init: "none", States: []string{"none", "shut", "wide"}, Vars: map[string][]string{}},
				{Map: "locations", Key: "loc", Init: "none", States: []string{"none", "open"}, Vars: map[string][]string{"open": {"stock"}}},
			},
		},
		"Hide keeps them": {
			do: func(t *testing.T) (*core.Diagram, error) {
				return core.Hide(promoted(t, fitting(plainDoor())), []string{"INSTALL"})
			},
			want: []core.FamilyStates{doors, keys},
		},
		"Compose renames a map the left one also has, in its family as in its variables": {
			do: func(t *testing.T) (*core.Diagram, error) {
				return core.Compose(promoted(t, fitting(plainDoor())), promoted(t, fitting(plainDoor())), nil)
			},
			want: []core.FamilyStates{doors, keys, underMap(doors, "doors2"), underMap(keys, "keys2")},
		},
		"ComposeAll carries those of each": {
			do: func(t *testing.T) (*core.Diagram, error) {
				return core.ComposeAll([]*core.Diagram{
					promoted(t, fitting(plainDoor())),
					promoted(t, core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{{Map: "locations", ID: "loc", Local: location(t)}}}),
					promoted(t, core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{{Map: "shut", ID: "d", Local: door()}}}),
				}, nil)
			},
			want: []core.FamilyStates{doors, keys,
				{Map: "locations", Key: "loc", Init: "none", States: []string{"none", "open"}, Vars: map[string][]string{"open": {"stock"}}},
				{Map: "shut", Key: "d", Init: "none", States: []string{"none", "shut", "wide"}, Vars: map[string][]string{}}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			d, err := tt.do(t)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			// The types of a family are another test's (types_promote_test.go).
			if diff := cmp.Diff(tt.want, d.Families, cmpopts.IgnoreFields(core.FamilyStates{}, "KeyType", "Types")); diff != "" {
				t.Errorf("Families (-want +got):\n%s", diff)
			}
			if err := d.FamiliesWellFormed(); err != nil {
				t.Error(err)
			}
		})
	}
}

// underMap is f of the map to.
func underMap(f core.FamilyStates, to string) core.FamilyStates {
	f.Map = to
	return f
}

func TestEachOperationCopiesTheLocalStatesOfTheFamilies(t *testing.T) {
	tests := map[string]func(d *core.Diagram) (*core.Diagram, error){
		"Hide": func(d *core.Diagram) (*core.Diagram, error) { return core.Hide(d, nil) },
		"Compose": func(d *core.Diagram) (*core.Diagram, error) {
			return core.Compose(&core.Diagram{States: []string{"a"}, Init: "a"}, d, nil)
		},
	}
	for name, do := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := promoted(t, fitting(location(t)))
			want := promoted(t, fitting(location(t))).Families

			// Execute
			out, err := do(d)
			if err != nil {
				t.Fatal(err)
			}
			for i := range out.Families {
				out.Families[i].States[0] = "changed"
				for s := range out.Families[i].Vars {
					out.Families[i].Vars[s][0] = "changed"
				}
				out.Families[i].Vars["changed"] = nil
			}

			// Assert
			if diff := cmp.Diff(want, d.Families); diff != "" {
				t.Errorf("the families of the operand (-want +got):\n%s", diff)
			}
		})
	}
}

// plainDoor: NEW creates it shut, and GONE deletes it.
func plainDoor() *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "shut"},
		Init:   "none",
		Edges: []core.Edge{
			{Src: "none", Dst: "shut", Event: coretest.Ev("NEW")},
			{Src: "shut", Dst: "none", Event: coretest.Ev("GONE")},
		},
	}
}

// fitting is doors created and deleted together with a key, INSTALL and
// SCRAP, the doors running door.
func fitting(door *core.Diagram) core.Promotion {
	return core.Promotion{Modes: []string{"G"}, Init: "G",
		Families: []core.Family{{Map: "doors", ID: "loc", Local: door}, {Map: "keys", ID: "s", Local: key()}},
		Syncs: []core.Sync{
			{Event: "INSTALL", Targets: []core.Target{{Map: "doors", ID: "loc", Event: "NEW"}, {Map: "keys", ID: "s", Event: "CUT"}}},
			{Event: "SCRAP", Targets: []core.Target{{Map: "doors", ID: "loc", Event: "GONE"}, {Map: "keys", ID: "s", Event: "LOST"}}},
		}}
}

func TestFamilyStatesLocalsAreTheVariablesOfSourceThenOfTargetEachOnce(t *testing.T) {
	tests := map[string]struct {
		source, target string
		want           []string
	}{
		"a self-loop":                        {source: "idle", target: "idle", want: []string{"n", "m"}},
		"two states sharing a variable":      {source: "idle", target: "busy", want: []string{"n", "m", "job"}},
		"a creation, from the state of none": {source: "none", target: "idle", want: []string{"n", "m"}},
		"a deletion, into the state of none": {source: "busy", target: "none", want: []string{"n", "job"}},
	}
	f := core.FamilyStates{Map: "cs", Init: "none", States: []string{"none", "idle", "busy"}, Vars: map[string][]string{"idle": {"n", "m"}, "busy": {"n", "job"}}}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := f.Locals(tt.source, tt.target)

			// Assert
			if !slices.Equal(got, tt.want) {
				t.Errorf("Locals(%s, %s) = %v, want %v", tt.source, tt.target, got, tt.want)
			}
		})
	}
}

func TestOwnVarsAreTheVariablesOfAStateButTheMapsOfTheFamilies(t *testing.T) {
	// Setup
	d := &core.Diagram{Vars: map[string][]string{"running": {"cs", "c", "ks"}}, Families: []core.FamilyStates{{Map: "cs"}, {Map: "ks"}}}

	// Execute
	got := d.OwnVars("running")

	// Assert
	if want := []string{"c"}; !slices.Equal(got, want) {
		t.Errorf("OwnVars(running) = %v, want %v", got, want)
	}
	if want := []string{"cs", "c", "ks"}; !slices.Equal(d.Vars["running"], want) {
		t.Errorf("OwnVars changed the variables of running to %v", d.Vars["running"])
	}
}

func TestStateVarNamesAreTheMapsAndTheControllerVariablesOfEveryModeEachOnce(t *testing.T) {
	// Setup
	p := core.Promotion{Modes: []string{"running", "idle"}, Vars: map[string][]string{"running": {"c"}, "idle": {"c", "d"}}, Families: []core.Family{{Map: "cs"}}}

	// Execute
	got := p.StateVarNames()

	// Assert
	if want := []string{"c", "cs", "d"}; !slices.Equal(got, want) {
		t.Errorf("StateVarNames() = %v, want %v", got, want)
	}
}
