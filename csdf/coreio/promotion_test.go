package coreio_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// location: its start state none means it does not exist; OPEN creates it
// and CLOSE deletes it (docs/PROMOTION.md).
const location = `@startuml
state "なし" as none
state "空き" as free
free : 在庫 ; 在庫
[*] --> none
none --> free : OPEN ; ; $在庫' = 0
free --> free : DEPART ; $在庫 > 0 ; $在庫' = $在庫 - 1
free --> free : ARRIVE ; ; $在庫' = $在庫 + 1
free --> none : CLOSE ; $在庫 = 0
' CSDF-POST-MODE predicate
@enduml
`

// shipment: ORDER creates it waiting; SHIP ships it.
const shipment = `@startuml
state "なし" as none
state "待ち" as waiting
state "済み" as done
[*] --> none
none --> waiting : ORDER
waiting --> done : SHIP
' CSDF-POST-MODE predicate
@enduml
`

// files is an include that reads from a map of paths to sources.
func files(m map[string]string) coreio.Include {
	return func(path string) (string, string, error) {
		s, ok := m[path]
		if !ok {
			return "", "", fmt.Errorf("no file %s", path)
		}
		return s, path, nil
	}
}

func TestReadPromotion(t *testing.T) {
	loc, err := step2test.ReadAuthored("test.puml", strings.NewReader(location))
	if err != nil {
		t.Fatal(err)
	}
	shp, err := step2test.ReadAuthored("test.puml", strings.NewReader(shipment))
	if err != nil {
		t.Fatal(err)
	}
	include := files(map[string]string{"local/LOCATION.puml": location, "local/SHIPMENT.puml": shipment})
	cases := []struct {
		name, source string
		want         core.Promotion
	}{
		{
			name: "families and a sync, a picture's lines aside",
			source: `@startuml MOVE
' CSDF-IGNORE-BEGIN
title 移動
' CSDF-IGNORE-END
!define PROMOTED
state "稼働中" as running {
  state "locations : (l : 場所ID) ⇸ Location" as runningLocations <<promote>> {
    !include local/LOCATION.puml
  }
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
}
[*] --> running

note as move
  sync MOVE : shipments(s).SHIP, locations(from).DEPART, locations(to).ARRIVE ; ${locations[from].在庫} > 1
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Name:   "MOVE",
				Labels: map[string]string{"running": "稼働中"},
				Modes:  []string{"running"}, Init: "running",
				Families: []core.Family{
					{Map: "locations", ID: "l", Key: types.Named("場所ID"), Val: types.Named("Location"), Local: loc, Blocks: map[string]string{"running": "runningLocations"}},
					{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Blocks: map[string]string{"running": "runningShipments"}},
				},
				Syncs: []core.Sync{
					{Event: "MOVE", Guard: coretest.MustParse(t, "${locations[from].在庫} > 1"), Targets: []core.Target{
						{Map: "shipments", ID: "s", Event: "SHIP"},
						{Map: "locations", ID: "from", Event: "DEPART"},
						{Map: "locations", ID: "to", Event: "ARRIVE"},
					}},
				},
			},
		},
		{
			name: "map declarations, an anchored note, a note for the picture, and ->> in a title",
			source: `@startuml
state "稼働中" as running {
  running : shipments ; 出荷ID ⇸ Shipment
  state "shipments : (s : 出荷ID) ->> Shipment" as runningShipments <<promote>> {
    !include "local/SHIPMENT.puml"
  }
}
[*] --> running
note as picture
  出荷は一件ずつ
  sync IGNORED : others(o)
end note
note bottom of runningShipments
  sync SHIP : shipments(s)
  出荷する
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Labels: map[string]string{"running": "稼働中"},
				Modes:  []string{"running"}, Init: "running",
				Families: []core.Family{{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Blocks: map[string]string{"running": "runningShipments"}}},
				Syncs:    []core.Sync{{Event: "SHIP", Targets: []core.Target{{Map: "shipments", ID: "s", Event: "SHIP"}}}},
			},
		},
		{
			name: "notes at a side of the diagram, one for the picture and one of a sync",
			source: `@startuml
state "稼働中" as running {
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
}
[*] --> running
note top
  出荷は一件ずつ
end note
note bottom
  sync SHIP : shipments(s)
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Labels: map[string]string{"running": "稼働中"},
				Modes:  []string{"running"}, Init: "running",
				Families: []core.Family{{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Blocks: map[string]string{"running": "runningShipments"}}},
				Syncs:    []core.Sync{{Event: "SHIP", Targets: []core.Target{{Map: "shipments", ID: "s", Event: "SHIP"}}}},
			},
		},
		{
			name: "a bare target takes the local event named like the sync",
			source: `@startuml
state "稼働中" as running {
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
}
[*] --> running
note as n
  sync SHIP : shipments(s)
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Labels: map[string]string{"running": "稼働中"},
				Modes:  []string{"running"}, Init: "running",
				Families: []core.Family{{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Blocks: map[string]string{"running": "runningShipments"}}},
				Syncs:    []core.Sync{{Event: "SHIP", Targets: []core.Target{{Map: "shipments", ID: "s", Event: "SHIP"}}}},
			},
		},
		{
			name: "variables of the global state that are no family's map are the controller's",
			source: `@startuml
state "稼働中" as running {
  running : shipments ; 出荷ID ⇸ Shipment
  running : 件数 ; 件数
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
}
state "保守" as maint
maint : shipments ; 出荷ID ⇸ Shipment
maint : 理由 ; 理由
[*] --> running : @empty(shipments') ∧ $件数' = 0
running --> maint : HALT ; ; $理由' = 停止
maint --> running : RESUME ; ; $件数' = 0
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Labels: map[string]string{"maint": "保守", "running": "稼働中"},
				Modes:  []string{"running", "maint"}, Init: "running",
				Vars:     map[string][]string{"running": {"件数"}, "maint": {"理由"}},
				Types:    map[string]types.Type{"件数": types.Named("件数"), "理由": types.Named("理由")},
				InitPost: coretest.MustParse(t, "@empty(shipments') ∧ $件数' = 0"),
				Families: []core.Family{{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Frozen: []string{"maint"}, Blocks: map[string]string{"running": "runningShipments"}}},
				Edges: []core.Edge{
					{Src: "running", Dst: "maint", Event: core.Event{Channel: "HALT"}, Post: coretest.MustParse(t, "$理由' = 停止")},
					{Src: "maint", Dst: "running", Event: core.Event{Channel: "RESUME"}, Post: coretest.MustParse(t, "$件数' = 0")},
				},
			},
		},
		{
			name: "a constrain on an event and its fields",
			source: `@startuml
state "稼働中" as running {
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
}
[*] --> running
note bottom of runningShipments
  constrain ORDER?s ; @empty(shipments)
  一度に一件
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Labels: map[string]string{"running": "稼働中"},
				Modes:  []string{"running"}, Init: "running",
				Families:   []core.Family{{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Blocks: map[string]string{"running": "runningShipments"}}},
				Constrains: []core.Constrain{{Event: core.Event{Channel: "ORDER", Fields: []core.Field{{Name: "s"}}}, Guard: coretest.MustParse(t, "@empty(shipments)")}},
			},
		},
		{
			name: "a constrain after a comment, a comment among its lines",
			source: `@startuml
state "稼働中" as running {
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
}
[*] --> running
note bottom of runningShipments
  ' CSDF-OPTIMIZATION ORDER: none
  constrain ORDER?s ; @empty(shipments)
  ' a remark
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Labels: map[string]string{"running": "稼働中"},
				Modes:  []string{"running"}, Init: "running",
				Families:   []core.Family{{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Blocks: map[string]string{"running": "runningShipments"}}},
				Constrains: []core.Constrain{{Event: core.Event{Channel: "ORDER", Fields: []core.Field{{Name: "s"}}}, Guard: coretest.MustParse(t, "@empty(shipments)")}},
			},
		},
		{
			name: "modes, a bodyless block, a frozen family, hand-written edges, the start post and an assumption",
			source: `@startuml
state "稼働中" as running {
  running : shipments ; 出荷ID ⇸ Shipment
  running : locations ; 場所ID ⇸ Location
  state "shipments : (s : 出荷ID) ⇸ Shipment" as runningShipments <<promote>> {
    !include local/SHIPMENT.puml
  }
  state "locations : (l : 場所ID) ⇸ Location" as runningLocations <<promote>> {
    !include local/LOCATION.puml
  }
}
state "縮退中" as degraded {
  degraded : shipments ; 出荷ID ⇸ Shipment
  degraded : locations ; 場所ID ⇸ Location
  state "shipments : (s : 出荷ID) ⇸ Shipment" as degradedShipments <<promote>>
}
[*] --> running : @empty(shipments') ∧ @empty(locations')
running --> degraded : HALT?why ; @empty(locations)
degraded --> running : RESUME
note as channels
  channel HALT : 理由
end note
note as fair
  assume いずれ RESUME が起きる
end note
' CSDF-POST-MODE predicate
@enduml
`,
			want: core.Promotion{
				Labels: map[string]string{"degraded": "縮退中", "running": "稼働中"},
				Modes:  []string{"running", "degraded"}, Init: "running",
				InitPost: coretest.MustParse(t, "@empty(shipments') ∧ @empty(locations')"),
				Families: []core.Family{
					{Map: "shipments", ID: "s", Key: types.Named("出荷ID"), Val: types.Named("Shipment"), Local: shp, Blocks: map[string]string{"running": "runningShipments", "degraded": "degradedShipments"}},
					{Map: "locations", ID: "l", Key: types.Named("場所ID"), Val: types.Named("Location"), Local: loc, Frozen: []string{"degraded"}, Blocks: map[string]string{"running": "runningLocations"}},
				},
				Edges: []core.Edge{
					{Src: "running", Dst: "degraded", Event: core.Event{Channel: "HALT", Fields: []core.Field{{Name: "why"}}}, Guard: coretest.MustParse(t, "@empty(locations)")},
					{Src: "degraded", Dst: "running", Event: core.Event{Channel: "RESUME"}},
				},
				Assumes:  []core.Assumption{{ID: "fair", Text: "いずれ RESUME が起きる"}},
				Channels: map[string][]types.Type{"HALT": {types.Named("理由")}},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got, err := step2test.ReadPromotion("test.puml", strings.NewReader(c.source), include)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			c.want.PostMode = core.PostModePredicate
			if diff := cmp.Diff(c.want, got, sameClauses); diff != "" {
				t.Errorf("ReadPromotion (-want +got):\n%s", diff)
			}
		})
	}
}

// promoting is a global diagram of one family, shipments, with body after
// the block.
func promoting(body string) string {
	return fmt.Sprintf(`@startuml
state "稼働中" as running {
  state "shipments : (s : 出荷ID) ⇸ Shipment" as rs <<promote>> {
    !include S.puml
  }
}
%s' CSDF-POST-MODE predicate
@enduml
`, body)
}

func TestReadPromotionRefuses(t *testing.T) {
	cases := []struct {
		name, source, want string
	}{
		{"a constrain with an empty guard",
			promoting("[*] --> running\nnote as n\n  constrain ORDER?s ;\nend note\n"), "empty guard"},
		{"a constrain on a malformed event",
			promoting("[*] --> running\nnote as n\n  constrain ORDER?? ; @empty(shipments)\nend note\n"), "constrain ORDER??"},
		{"a constrain with a malformed guard",
			promoting("[*] --> running\nnote as n\n  constrain ORDER?s ; @ne(s)\nend note\n"), "constrain ORDER?s"},
		{"a constrain without its guard",
			promoting("[*] --> running\nnote as n\n  constrain ORDER?s\nend note\n"), "constrain ORDER?s"},
		{"a variable declared for a state that is no mode",
			promoting("[*] --> running\nnowhere : 件数 ; 件数\n"), "line 8: unexpected nowhere : 件数"},
		{"a <<promote>> block outside a mode",
			promoting("[*] --> running\nstate \"shipments : (s : 出荷ID) ⇸ Shipment\" as top <<promote>>\n"), "line 8: unexpected state top"},
		{"a second directive in a note",
			promoting("[*] --> running\nnote as n\n  sync SHIP : shipments(s)\n  assume いつか止まる\nend note\n"), "line 10: this note holds a second directive"},
		{"an anchored note of channel declarations",
			promoting("[*] --> running\nnote bottom of rs\n  channel HALT\nend note\n"), "line 8: a note of channel declarations must float"},
		{"a note of channel declarations at a side of the diagram",
			promoting("[*] --> running\nnote bottom\n  channel HALT\nend note\n"), "line 8: a note of channel declarations must float"},
		{"a mode holding no map of a family",
			promoting("state \"保守\" as maintenance\n[*] --> running\n"), "maintenance holds no map shipments"},
		{"a composite mode holding no map of a family",
			promoting("state \"保守\" as maintenance {\n}\n[*] --> running\n"), "maintenance holds no map shipments"},
		{"only bodyless blocks of a map",
			strings.Replace(promoting("[*] --> running\n"), "<<promote>> {\n    !include S.puml\n  }", "<<promote>>", 1), "no block of shipments includes its local diagram"},
		{"an anchored assume note",
			promoting("[*] --> running\nnote bottom of rs\n  assume いつか止まる\nend note\n"), "about the whole system"},
		{"an assume note at a side of the diagram",
			promoting("[*] --> running\nnote bottom\n  assume いつか止まる\nend note\n"), "about the whole system"},
		{"a hand-written edge whose label does not parse",
			promoting("[*] --> running\nrunning --> running : a?? ; ; \n"), "line 8"},
		{"a hand-written edge into no state",
			promoting("[*] --> running\nrunning --> nowhere : a\n"), "line 8: running --> nowhere names nowhere"},
		{"a global end edge",
			promoting("[*] --> running\nrunning --> [*]\n"), "line 8: running --> [*]: a global end edge is not supported yet"},
		{"the blocks of one map writing its ID apart",
			promoting("state \"保守\" as maintenance {\n  state \"shipments : (t : 出荷ID) ⇸ Shipment\" as ms <<promote>>\n}\n[*] --> running\n"), "write its ID as s and as t"},
		{"a second sync of one event",
			promoting("[*] --> running\nnote as n\n  sync SHIP : shipments(s)\nend note\nnote as m\n  sync SHIP : shipments(s)\nend note\n"), "a second sync of SHIP"},
		{"a second block of one map",
			strings.Replace(promoting("[*] --> running\n"), "}\n}\n", "}\n  state \"shipments : (t : 出荷ID) ⇸ Shipment\" as rt <<promote>> {\n    !include S.puml\n  }\n}\n", 1), "a second <<promote>> block of shipments"},
		{"!include_many",
			strings.Replace(promoting("[*] --> running\n"), "!include S.puml", "!include_many S.puml", 1), "!include_many"},
		{"!includesub",
			strings.Replace(promoting("[*] --> running\n"), "!include S.puml", "!includesub S.puml!x", 1), "!includesub"},
		{"an unterminated CSDF-IGNORE region",
			promoting("[*] --> running\n' CSDF-IGNORE-BEGIN\nskinparam x y\n"), "unterminated CSDF-IGNORE region"},
		{"a sync of an unknown map",
			promoting("[*] --> running\nnote as n\n  sync X : others(o)\nend note\n"), "others"},
		{"a block title without the instance's type",
			strings.Replace(promoting("[*] --> running\n"), "(s : 出荷ID) ⇸ Shipment", "s", 1), "<map> : (<ID> : <Key>) ⇸ <Type>"},
		{"a block title giving the IDs no type",
			strings.Replace(promoting("[*] --> running\n"), "(s : 出荷ID) ⇸ Shipment", "s ⇸ Shipment", 1), `its title "shipments : s ⇸ Shipment" gives the IDs no type; write it as "shipments : (s : <type of the IDs>) ⇸ Shipment"`},
		{"a map declared of another type than its block's",
			promoting("running : shipments ; 場所ID ⇸ Shipment\n[*] --> running\n"), "running declares the map shipments of the type 場所ID ⇸ Shipment, but its <<promote>> block gives it the type 出荷ID ⇸ Shipment"},
		{"a controller variable with no type",
			promoting("running : 件数\n[*] --> running\n"), "the variable 件数 of running has no type"},
		{"a hand-written edge on an undeclared channel with fields",
			promoting("[*] --> running\nrunning --> running : HALT?why\n"), "the channel HALT carries fields, and no channel note declares their types"},
		{"a target that is not map(id)",
			promoting("[*] --> running\nnote as n\n  sync X : shipments\nend note\n"), "map(id)"},
		{"a mode whose ID is a reserved word",
			promoting("state \"保守\" as null\n[*] --> running\n"), "null is a reserved word"},
		{"a controller variable starting with a digit",
			promoting("running : 1件数 ; 1件数\n[*] --> running\n"), "does not start with a digit, as 1件数"},
		{"a promote block whose ID is a reserved word",
			strings.Replace(promoting("[*] --> running\n"), "(s : 出荷ID)", "(true : 出荷ID)", 1), "true is a reserved word"},
		{"a promote block whose map starts with a digit",
			strings.Replace(promoting("[*] --> running\n"), "\"shipments : (s", "\"2shipments : (s", 1), "does not start with a digit, as 2shipments"},
		{"a sync of an event that is a reserved word",
			promoting("[*] --> running\nnote as n\n  sync false : shipments(s)\nend note\n"), "false is a reserved word"},
		{"a sync target whose ID starts with a digit",
			promoting("[*] --> running\nnote as n\n  sync SHIP : shipments(0s)\nend note\n"), "does not start with a digit, as 0s"},
		{"a note ID that is a reserved word",
			promoting("[*] --> running\nnote as null\n  sync SHIP : shipments(s)\nend note\n"), "null is a reserved word"},
		{"a sync guard whose ∃ binds the ID of a target",
			promoting("[*] --> running\nnote as n\n  sync SHIP : shipments(s) ; @exists(s : 出荷ID) (@notin(s, shipments))\nend note\n"), "the construct `exists` binds s, which is an ID of the sync; give it another name"},
		{"a constrain whose ∃ binds a map",
			promoting("[*] --> running\nnote as n\n  constrain ORDER?s ; @exists(shipments : 出荷ID) (@notin(s, shipments))\nend note\n"), "the construct `exists` binds shipments, which is a state variable of the global diagram; give it another name"},
		{"a constrain whose ∃ binds a field of its event",
			promoting("[*] --> running\nnote as n\n  constrain ORDER?s ; @exists(s : 出荷ID) (@notin(s, shipments))\nend note\n"), "the construct `exists` binds s, which is a field of the event; give it another name"},
		{"a hand-written edge whose ∃ binds a controller variable",
			promoting("running : 件数 ; 件数\n[*] --> running : @eq(件数', 0)\nrunning --> running : a ; ; @exists(件数 : 件数) (@eq(件数, 0))\n"), "the construct `exists` binds 件数, which is a state variable of the global diagram; give it another name"},
		{"a global start edge whose ∃ binds a controller variable",
			promoting("running : 件数 ; 件数\n[*] --> running : @exists(件数 : 件数) (@eq(件数, 0))\n"), "the construct `exists` binds 件数, which is a state variable of the global diagram; give it another name"},
		{"two input functions of the global diagram for one channel",
			promoting("' CSDF-INPUTS a = Jobs; 1\n' CSDF-INPUTS a = Others; 1\n[*] --> running\nrunning --> running : a?x\n"), "line 8: the CSDF-INPUTS of a at line 8: the channel a has one at line 7 already"},
		{"a missing include",
			strings.Replace(promoting("[*] --> running\n"), "S.puml", "T.puml", 1), "no file T.puml"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			_, err := step2test.ReadPromotion("test.puml", strings.NewReader(c.source), files(map[string]string{"S.puml": shipment}))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ReadPromotion: got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

// ordering: MAKE creates it at w, counting n from 0; ORDER?x takes x from
// the input function Orders of n and counts it.
const ordering = `@startuml
state "none" as none
state "w" as w
w : n ; N
[*] --> none
none --> w : MAKE ; ; @eq(n', 0)
' CSDF-INPUTS ORDER = Orders; 1
w --> w : ORDER?x ; ; @eq(n', x)
note as channels
  channel ORDER : N
end note
' CSDF-POST-MODE predicate
@enduml
`

// sending: OPEN creates it at r holding x; ORDER!x sends it.
const sending = `@startuml
state "none" as none
state "r" as r
r : x ; N
[*] --> none
none --> r : OPEN ; ; @eq(x', 0)
r --> r : ORDER!x
note as channels
  channel ORDER : N
end note
' CSDF-POST-MODE predicate
@enduml
`

// printedInputs is every @inputs of the guards of d, printed.
func printedInputs(t *testing.T, d *core.Diagram) []string {
	t.Helper()
	var got []string
	for _, e := range d.Edges {
		for _, b := range clause.InputFunctions(e.Guard) {
			s, err := clause.Print(clause.And{Conjuncts: []clause.Formula{b}})
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, s)
		}
	}
	return got
}

func TestPromoteRefusesAnInputFunctionOnAFieldAnotherTargetOfASyncSends(t *testing.T) {
	// Setup: a shipment takes ORDER?x from Orders; a sender sends ORDER!x.
	global := `@startuml
state "稼働中" as running {
  state "shipments : (s : 出荷ID) ⇸ Shipment" as rs <<promote>> {
    !include S.puml
  }
  state "senders : (t : 送り手ID) ⇸ Sender" as rt <<promote>> {
    !include T.puml
  }
}
[*] --> running
note as order
  sync ORDER : shipments(s), senders(t)
end note
' CSDF-POST-MODE predicate
@enduml
`
	p, err := step2test.ReadPromotion("test.puml", strings.NewReader(global), files(map[string]string{"S.puml": ordering, "T.puml": sending}))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, _, err = core.Promote(p)

	// Assert
	var sent *core.SentInputError
	if !errors.As(err, &sent) || *sent != (core.SentInputError{Event: "ORDER?s?t?x", Channel: "ORDER", Field: "x", Function: "Orders"}) {
		t.Fatalf("Promote error = %#v, want a SentInputError of Orders on the field x of ORDER", err)
	}
}

func TestPromoteSubstitutesTheLocalVariablesInTheInputsOfAnInputFunction(t *testing.T) {
	// Setup
	p, err := step2test.ReadPromotion("test.puml", strings.NewReader(promoting("[*] --> running\n")), files(map[string]string{"S.puml": ordering}))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	d, _, err := core.Promote(p)
	if err != nil {
		t.Fatal(err)
	}

	// Assert
	got := printedInputs(t, d)
	if diff := cmp.Diff([]string{"@inputs(Orders | shipments[s].n | x)"}, got); diff != "" {
		t.Error(diff)
	}
}

func TestPromoteConjoinsAGlobalInputFunctionOntoEveryEdgeOfItsChannel(t *testing.T) {
	// Setup: ORDER is generated, with the ID first; POKE is hand-written.
	global := "' CSDF-INPUTS ORDER = Orders; 2\n' CSDF-INPUTS POKE = Pokes; 1\nrunning : 件数 ; N\n" +
		"[*] --> running : @empty(shipments') ∧ @eq(件数', 0)\nrunning --> running : POKE?y\nnote as channels\n  channel POKE : N\nend note\n"
	p, err := step2test.ReadPromotion("test.puml", strings.NewReader(promoting(global)), files(map[string]string{"S.puml": ordering}))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	d, _, err := core.Promote(p)
	if err != nil {
		t.Fatal(err)
	}

	// Assert
	want := []string{"@inputs(Orders | shipments[s].n | x)", "@inputs(Orders | shipments, 件数 | x)", "@inputs(Pokes | shipments, 件数 | y)"}
	if diff := cmp.Diff(want, printedInputs(t, d)); diff != "" {
		t.Error(diff)
	}
}

func TestPromoteRefusesAGlobalInputFunction(t *testing.T) {
	cases := []struct {
		name, line, want string
	}{
		{"on a channel no edge carries", "' CSDF-INPUTS NONE = F; 1\n", "the CSDF-INPUTS of NONE at line 7: no edge of the promoted diagram is on NONE"},
		{"listing a position twice", "' CSDF-INPUTS ORDER = F; 1, 1\n", "the CSDF-INPUTS of ORDER at line 7 lists the position 1 twice"},
		{"at a position past the fields", "' CSDF-INPUTS ORDER = F; 3\n", "the CSDF-INPUTS of ORDER at line 7: the edge running --> running : ORDER?s?x has no received field at position 3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			p, err := step2test.ReadPromotion("test.puml", strings.NewReader(promoting(c.line+"[*] --> running\n")), files(map[string]string{"S.puml": ordering}))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, _, err = core.Promote(p)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Promote: got %v, want an error containing %q", err, c.want)
			}
		})
	}
}

func TestReadPromotionRecordsTheLanguageItsDiagramsRecord(t *testing.T) {
	python := &core.Language{Name: "python", Version: "1"}
	recording := func(version string) string {
		return strings.Replace(shipment, "@startuml\n", "@startuml\n' CSDF-LANGUAGE python "+version+"\n", 1)
	}
	cases := []struct {
		name, global, local string
		want                *core.Language
	}{
		{"none", promoting("[*] --> running\n"), shipment, nil},
		{"the global diagram's", promoting("' CSDF-LANGUAGE python 1\n[*] --> running\n"), shipment, python},
		{"a local diagram's", promoting("[*] --> running\n"), recording("1"), python},
		{"one both record", strings.Replace(promoting("[*] --> running\n"), "@startuml\n", "@startuml\n' CSDF-LANGUAGE python 1\n", 1), recording("1"), python},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got, err := step2test.ReadPromotion("test.puml", strings.NewReader(c.global), files(map[string]string{"S.puml": c.local}))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got.Language); diff != "" {
				t.Errorf("Language mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPromoteRefusesAGlobalInputFunctionOnAFieldAnInstanceSends(t *testing.T) {
	// Setup: a sender sends ORDER!x of its own.
	global := `@startuml
' CSDF-INPUTS ORDER = Orders; 2
state "稼働中" as running {
  state "senders : (t : 送り手ID) ⇸ Sender" as rt <<promote>> {
    !include T.puml
  }
}
[*] --> running
' CSDF-POST-MODE predicate
@enduml
`
	p, err := step2test.ReadPromotion("test.puml", strings.NewReader(global), files(map[string]string{"T.puml": sending}))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, _, err = core.Promote(p)

	// Assert
	var sent *core.SentInputError
	if !errors.As(err, &sent) || *sent != (core.SentInputError{Event: "ORDER?t?x", Channel: "ORDER", Field: "x", Function: "Orders"}) {
		t.Fatalf("Promote error = %#v, want a SentInputError of Orders on the field x of ORDER", err)
	}
}

func TestReadPromotionRefusesTwoLanguages(t *testing.T) {
	// Setup
	global := strings.Replace(promoting("[*] --> running\n"), "@startuml\n", "@startuml\n' CSDF-LANGUAGE python 1\n", 1)
	local := strings.Replace(shipment, "@startuml\n", "@startuml\n' CSDF-LANGUAGE python 2\n", 1)

	// Execute
	_, err := step2test.ReadPromotion("test.puml", strings.NewReader(global), files(map[string]string{"S.puml": local}))

	// Assert
	want := "S.puml records the language python 2, but the global diagram records python 1"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("ReadPromotion: got %v, want an error containing %q", err, want)
	}
}

func TestReadPromotionNamesTheLineOfABadEdgeOnce(t *testing.T) {
	// Execute
	_, err := step2test.ReadPromotion("test.puml", strings.NewReader(promoting("[*] --> running\nrunning --> running : a??\n")), files(map[string]string{"S.puml": shipment}))

	// Assert
	if err == nil || strings.Count(err.Error(), "line 8") != 1 {
		t.Errorf("ReadPromotion: got %v, want an error naming line 8 once", err)
	}
}

func TestReadPromotionGivesWhatPromoteTakes(t *testing.T) {
	cases := []struct{ name, source string }{
		{"one mode and a sync", `@startuml
state "稼働中" as running {
  state "locations : (l : 場所ID) ⇸ Location" as rl <<promote>> {
    !include L.puml
  }
}
[*] --> running
note as n
  sync MOVE : locations(from).DEPART, locations(to).ARRIVE
end note
' CSDF-POST-MODE predicate
@enduml
`},
		{"controller variables", `@startuml
state "稼働中" as running {
  running : 件数 ; 件数
  state "locations : (l : 場所ID) ⇸ Location" as rl <<promote>> {
    !include L.puml
  }
}
state "保守" as maint
maint : locations ; 場所ID ⇸ Location
maint : 件数 ; 件数
[*] --> running : $件数' = 0
running --> maint : HALT ; $件数 = 0 ; $件数' = 1
maint --> running : RESUME ; ; $件数' = $件数
' CSDF-POST-MODE predicate
@enduml
`},
		{"two modes, a frozen family and an assumption", `@startuml
state "稼働中" as running {
  state "locations : (l : 場所ID) ⇸ Location" as rl <<promote>> {
    !include L.puml
  }
}
state "保守" as maint {
  maint : locations ; 場所ID ⇸ Location
}
[*] --> running
running --> maint : HALT ; @empty(locations)
maint --> running : RESUME
note as fair
  assume いずれ RESUME が起きる
end note
' CSDF-POST-MODE predicate
@enduml
`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			p, err := step2test.ReadPromotion("test.puml", strings.NewReader(c.source), files(map[string]string{"L.puml": location}))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			d, _, err := core.Promote(p)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if _, err := core.MarshalDiagram(d); err != nil {
				t.Errorf("MarshalDiagram(Promote(p)): %v", err)
			}
		})
	}
}

func TestPromoteReadsAnIncludedLocalDiagramThroughItsObservations(t *testing.T) {
	observed := strings.Replace(location, "@startuml\n", "@startuml\n' CSDF-OBSERVE live = free\n", 1)
	global := func(guard string) string {
		return `@startuml
state "稼働中" as running {
  state "locations : (l : 場所ID) ⇸ Location" as rl <<promote>> {
    !include L.puml
  }
}
state "保守" as maint {
  maint : locations ; 場所ID ⇸ Location
}
[*] --> running
running --> maint : HALT?l ; ` + guard + `
maint --> running : RESUME
note as ch
  channel HALT : 場所ID
end note
' CSDF-POST-MODE predicate
@enduml
`
	}
	cases := []struct{ name, guard, want string }{
		{"a declared view", "@at(locations[l], live)", ""},
		{"a state", "@at(locations[l], free)", "add ' CSDF-OBSERVE <view> = free"},
		{"an undeclared variable", "${locations[l].在庫} = 0", "add ' CSDF-OBSERVE 在庫"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			p, err := step2test.ReadPromotion("test.puml", strings.NewReader(global(c.guard)), files(map[string]string{"L.puml": observed}))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, _, err = core.Promote(p)

			// Assert
			if c.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want one containing %q", err, c.want)
			}
		})
	}
}

// A promotion has one post mode, that of its global diagram, which each
// local diagram reads in: one recording another is refused.
func TestReadPromotionReadsEveryDiagramInThePostModeOfTheGlobalDiagram(t *testing.T) {
	nextStateFunc := core.PostModeNextStateFunc
	cases := map[string]struct {
		global, local string
		given         *core.PostMode
		want          core.PostMode
		wantErr       string
	}{
		"both recording predicate": {
			global: promoting("[*] --> running\n"), local: shipment, want: core.PostModePredicate},
		"a local diagram recording another post mode": {
			global: promoting("[*] --> running\n"), local: strings.Replace(shipment, "predicate", "next-state-func", 1),
			wantErr: "S.puml: the diagram records CSDF-POST-MODE next-state-func, but the global diagram is in predicate"},
		"the global diagram recording none, read in the default": {
			global: strings.Replace(promoting("[*] --> running\n"), "' CSDF-POST-MODE predicate\n", "", 1), local: shipment,
			wantErr: "S.puml: the diagram records CSDF-POST-MODE predicate, but the global diagram is in next-state-func"},
		"a global diagram recording two post modes": {
			global: promoting("[*] --> running\n' CSDF-POST-MODE next-state-func\n"), local: shipment,
			wantErr: "the diagram records its post mode at line 8 already"},
		"an option against the global diagram's record": {
			global: promoting("[*] --> running\n"), local: shipment, given: &nextStateFunc,
			wantErr: "CSDF-POST-MODE"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parsed, err := csdf.Parse("test.puml", strings.NewReader(c.global))
			if err != nil {
				t.Fatal(err)
			}
			tree, err := coreio.ResolveIncludes(parsed, files(map[string]string{"S.puml": c.local}))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := coreio.ReadPromotionTree("test.puml", tree, coreio.NoLift, c.given)

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Fatalf("got %v, want an error mentioning %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.PostMode != c.want {
				t.Errorf("got %s, want %s", got.PostMode, c.want)
			}
		})
	}
}
