package csdfrepldcmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

// goSpelling is the lift and the spell tools.WithSpelling gives with no
// glue named. It starts no glue, so both stay usable after it returns, for a
// diagram recording go, which they read by the Go glue's table in-process.
func goSpelling(t *testing.T) (coreio.Lift, core.Spell) {
	t.Helper()
	var lift coreio.Lift
	var spell core.Spell
	if err := tools.WithSpelling(csdfbmc.GlueCommand{}, cli.SpyProcInout().New(), func(l coreio.Lift, s core.Spell) error {
		lift, spell = l, s
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return lift, spell
}

func TestServiceOfShowsEachConjunctWrittenBackAsTheDiagramSpellsIt(t *testing.T) {
	// Setup
	lift, spell := goSpelling(t)
	service := serviceOf(&Options{Common: &tools.CommonOptions{}}, lift, spell)
	created := service.Handle(proto.Request{Command: proto.CommandSessionNew, Path: "d.puml", Content: []byte(lifttest.GoMarkers)})
	if !created.OK {
		t.Fatalf("session_new failed: %s", created.Error)
	}

	// Execute
	resp := service.Handle(proto.Request{Command: proto.CommandRead, Session: created.Session})

	// Assert
	var view proto.View
	if err := json.Unmarshal(resp.Data, &view); err != nil {
		t.Fatal(err)
	}
	want := "csdfbuiltin.Eq($n', csdfbuiltin.Int(0))"
	if got := view.Pending.PostFrame.RestLines; len(got) != 1 || got[0] != want {
		t.Errorf("post lines = %q, want [%q]", got, want)
	}
	if !strings.Contains(resp.Output, "Post Condition:\n  "+want+"\n") {
		t.Errorf("the value prompt does not show the post as the diagram writes it:\n%s", resp.Output)
	}
}
