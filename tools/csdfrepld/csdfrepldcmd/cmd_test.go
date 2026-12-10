package csdfrepldcmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
)

func TestServiceOfShowsEachConjunctWrittenBackAsTheDiagramSpellsIt(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = goGlueEnv
	lift, spell, end := toolglue.Spelling(gluelaunch.GivenGlues{}, spy.New(t.Context()))
	t.Cleanup(func() {
		if err := end(); err != nil {
			t.Error(err)
		}
	})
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

	// Teardown: t.Cleanup ends the glue the lift and the spell would start.
}
