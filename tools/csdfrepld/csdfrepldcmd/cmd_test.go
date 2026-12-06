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

func TestServiceOfShowsEachConjunctWrittenBackAsTheDiagramSpellsIt(t *testing.T) {
	// Setup
	var resp proto.Response

	// Execute
	err := tools.WithSpelling(csdfbmc.GlueCommand{}, cli.SpyProcInout().New(), func(lift coreio.Lift, spell core.Spell) error {
		service := serviceOf(&Options{Common: &tools.CommonOptions{}}, lift, spell)
		created := service.Handle(proto.Request{Command: proto.CommandSessionNew, Path: "d.puml", Content: []byte(lifttest.GoMarkers)})
		if !created.OK {
			t.Fatalf("session_new failed: %s", created.Error)
		}
		resp = service.Handle(proto.Request{Command: proto.CommandRead, Session: created.Session})
		return nil
	})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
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
