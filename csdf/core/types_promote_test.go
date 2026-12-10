package core_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// typedLocation is location with its variable and channels declared.
func typedLocation(t *testing.T) *core.Diagram {
	return coretest.Typed(location(t), map[string]types.Type{"stock": types.Named("N")}, map[string][]types.Type{"DEPART": {types.Named("Q")}, "ARRIVE": {types.Named("Q")}})
}

func TestPromoteDeclaresTheTypesOfItsMapsAndChannels(t *testing.T) {
	// Setup
	p := core.Promotion{
		Modes: []string{"G"}, Init: "G",
		Vars:     map[string][]string{"G": {"count"}},
		Types:    map[string]types.Type{"count": types.Named("N")},
		Channels: map[string][]types.Type{"HALT": {types.Named("Why")}},
		Families: []core.Family{{Map: "locations", ID: "loc", Key: types.Named("Loc"), Val: types.Named("Location"), Local: typedLocation(t)}},
		Syncs: []core.Sync{{Event: "MOVE", Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}, {Map: "locations", ID: "to", Event: "ARRIVE"}}}},
		Edges: []core.Edge{{Src: "G", Dst: "G", Event: coretest.Ev("HALT", coretest.Recv("why"))}},
	}

	// Execute
	got, _, err := core.Promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if err := got.WellFormed(); err != nil {
		t.Errorf("WellFormed() = %v, want what Promote builds well formed", err)
	}
	wantTypes := map[string]types.Type{"locations": types.MapOf(types.Named("Loc"), types.Named("Location")), "count": types.Named("N")}
	if diff := cmp.Diff(wantTypes, got.Types); diff != "" {
		t.Errorf("Types (-want +got):\n%s", diff)
	}
	loc, q := types.Named("Loc"), types.Named("Q")
	wantChannels := map[string][]types.Type{"OPEN": {loc}, "CLOSE": {loc}, "MOVE": {loc, loc, q}, "HALT": {types.Named("Why")}}
	if diff := cmp.Diff(wantChannels, got.Channels); diff != "" {
		t.Errorf("Channels (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(types.Named("Loc"), got.Families[0].KeyType); diff != "" {
		t.Errorf("KeyType (-want +got):\n%s", diff)
	}
}

func TestPromoteRefusesAFieldOfTwoTypes(t *testing.T) {
	// Setup
	local := typedLocation(t)
	local.Channels["ARRIVE"] = []types.Type{types.Named("R")}
	p := core.Promotion{
		Modes: []string{"G"}, Init: "G",
		Families: []core.Family{{Map: "locations", ID: "loc", Key: types.Named("Loc"), Val: types.Named("Location"), Local: local}},
		Syncs: []core.Sync{{Event: "MOVE", Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}, {Map: "locations", ID: "to", Event: "ARRIVE"}}}},
	}

	// Execute
	_, _, err := core.Promote(p)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the field q of MOVE is of the type Q and of the type R") {
		t.Errorf("Promote: got %v, want a refusal of the field q", err)
	}
}

func TestPromoteRefusesAChannelOfTwoArities(t *testing.T) {
	// Setup
	p := core.Promotion{
		Modes: []string{"G"}, Init: "G",
		Channels: map[string][]types.Type{"OPEN": {types.Named("Loc"), types.Named("Loc")}},
		Families: []core.Family{{Map: "locations", ID: "loc", Key: types.Named("Loc"), Val: types.Named("Location"), Local: typedLocation(t)}},
	}

	// Execute
	_, _, err := core.Promote(p)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the channel OPEN is declared OPEN : Loc.Loc and OPEN : Loc") {
		t.Errorf("Promote: got %v, want a refusal of the two arities of OPEN", err)
	}
}

func TestPromoteRefusesWhatItCannotType(t *testing.T) {
	typedFamily := core.Family{Map: "locations", ID: "loc", Key: types.Named("Loc"), Val: types.Named("Location"), Local: typedLocation(t)}
	untypedLocal := typedFamily
	untypedLocal.Local = location(t)
	noKey := typedFamily
	noKey.Key = types.Type{}
	tests := map[string]struct {
		p    core.Promotion
		want string
	}{
		"a family whose IDs have no type": {core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{noKey}},
			"the family of locations: its IDs or its instances have no type"},
		"a local channel with fields no note declares": {core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{untypedLocal}},
			"DEPART: the local DEPART carries q, but declares no type of it"},
		"a controller variable with no type": {core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{typedFamily}, Vars: map[string][]string{"G": {"count"}}},
			"the controller variable count has no type"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := core.Promote(tt.p)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Promote: got %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

func TestPromoteBindsTheInstanceOfAnInternalEventByTheTypeOfItsIDs(t *testing.T) {
	// Setup
	local := &core.Diagram{States: []string{"none", "a", "b"}, Init: "none", Edges: []core.Edge{
		{Src: "none", Dst: "a", Event: coretest.Ev("NEW")}, {Src: "a", Dst: "b", Event: coretest.Ev(core.Tau)}}}
	p := core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{{Map: "lamps", ID: "l", Key: types.Named("LampID"), Val: types.Named("Lamp"), Local: local}}}

	// Execute
	d, _, err := core.Promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range d.Edges {
		if e.Event.Channel == core.Tau {
			if got := printed(t, e.Guard); !strings.HasPrefix(got, "@exists(l : LampID)") {
				t.Errorf("the guard of the τ is %s, want it to bind l of the type LampID", got)
			}
		}
	}
}

func TestHideRefusesAFieldOfAnUndeclaredChannel(t *testing.T) {
	// Setup
	d := coretest.OneState(t, "c", nil, "", coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "$v = 0", ""))
	d.Channels = nil

	// Execute
	_, err := core.Hide(d, []string{"put"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "put carries v, but declares no type of it") {
		t.Errorf("Hide: got %v, want a refusal of the undeclared field", err)
	}
}

func TestMapTypeRangesTheFieldsOverTheirDeclaredTypes(t *testing.T) {
	// Setup: stock is of the type N, which the environment gives; no type
	// is named like it.
	f := core.Family{Map: "locations", ID: "loc", Key: types.Named("Loc"), Val: types.Named("Location"), Local: typedLocation(t)}
	env := core.Env{Types: map[string][]core.Value{"N": {0, 1}}}

	// Execute
	got, err := core.MapType(f, []core.Value{"a"}, env)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 { // absent, or open with a stock of 0 or 1
		t.Errorf("MapType gives %d maps, want 3: %v", len(got), got)
	}
}
