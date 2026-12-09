package protoserver

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/google/go-cmp/cmp"
)

func TestHandleReadViewCarriesWhereEachTransitionWasDrawn(t *testing.T) {
	// Setup
	service, id := advance(t)

	// Execute
	resp := service.Handle(proto.Request{Command: proto.CommandRead, Session: id})

	// Assert
	view := decodeView(t, resp)
	if len(view.Transitions) != 1 || !slices.Equal(view.Transitions[0].Drawn, []core.PositionDoc{{File: "diagram.puml", Line: 8}}) {
		t.Errorf("transitions = %+v, want one drawn at diagram.puml:L8", view.Transitions)
	}
}

func TestHandleBackDropsThePendingTransition(t *testing.T) {
	// Setup
	service, id := advance(t)
	if resp := service.Handle(proto.Request{Command: proto.CommandSelect, Session: id, Index: intPtr(0)}); !resp.OK {
		t.Fatalf("select failed: %s", resp.Error)
	}

	// Execute
	resp := service.Handle(proto.Request{Command: proto.CommandBack, Session: id})

	// Assert
	if !resp.OK {
		t.Fatalf("back failed: %s", resp.Error)
	}
	view := decodeView(t, resp)
	if view.Mode != "command" || view.State == nil || view.State.ID != "s0" {
		t.Errorf("back view = %+v, want command mode at s0", view)
	}
}

func TestHandleErrorsCarryACode(t *testing.T) {
	tests := map[string]struct {
		prepare  []proto.Request
		request  proto.Request
		wantCode string
		wantArgs map[string]string
	}{
		"refused values": {
			request:  proto.Request{Command: proto.CommandStatevar, Values: "[1, 2]"},
			wantCode: proto.ErrorCodeRefusedValues,
			wantArgs: map[string]string{"reason": "expected 1 value(s) for [count], got 2"},
		},
		"an index out of range": {
			prepare:  []proto.Request{{Command: proto.CommandStatevar, Values: "[0]"}},
			request:  proto.Request{Command: proto.CommandSelect, Index: intPtr(5)},
			wantCode: proto.ErrorCodeIndexOutOfRange,
		},
		"a run that ended": {
			prepare: []proto.Request{
				{Command: proto.CommandStatevar, Values: "[0]"},
				{Command: proto.CommandSelect, Index: intPtr(0)},
				{Command: proto.CommandStatevar, Values: `["done"]`},
				{Command: proto.CommandEnd, Index: intPtr(0)},
			},
			request:  proto.Request{Command: proto.CommandSelect, Index: intPtr(0)},
			wantCode: proto.ErrorCodeEnded,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			service := NewService("test-version", false, AnyEnvironment, animation.NoSuggesters, coreio.NoLift, core.AsWritten)
			diagram := strings.Replace(twoStateDiagram, "note as", "s1 --> [*]\nnote as", 1)
			id := service.Handle(proto.Request{Command: proto.CommandSessionNew, Content: []byte(diagram)}).Session
			for _, req := range tt.prepare {
				req.Session = id
				if resp := service.Handle(req); !resp.OK {
					t.Fatalf("%s failed: %s", req.Command, resp.Error)
				}
			}
			tt.request.Session = id

			// Execute
			resp := service.Handle(tt.request)

			// Assert
			if resp.OK || resp.Error == "" {
				t.Fatalf("response = %+v, want a failure with its text", resp)
			}
			if resp.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", resp.Code, tt.wantCode)
			}
			if diff := cmp.Diff(tt.wantArgs, resp.Args); diff != "" {
				t.Errorf("args mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestHandleJSONAnswersARequestAsJSON(t *testing.T) {
	// Setup
	service := NewService("v9", false, AnyEnvironment, animation.NoSuggesters, coreio.NoLift, core.AsWritten)

	// Execute
	got := HandleJSON(service, strings.NewReader(`{"command":"server_version"}`))

	// Assert
	want := `{"ok":true,"output":"v9\n","data":{"version":"v9"}}`
	if string(got) != want {
		t.Errorf("HandleJSON = %s, want %s", got, want)
	}
}

func TestHandleJSONRefusesARequestThatIsNoJSON(t *testing.T) {
	// Setup
	service := NewService("v9", false, AnyEnvironment, animation.NoSuggesters, coreio.NoLift, core.AsWritten)

	// Execute
	got := HandleJSON(service, strings.NewReader(`{`))

	// Assert
	var resp proto.Response
	if err := json.Unmarshal(got, &resp); err != nil {
		t.Fatalf("HandleJSON = %s, not a response: %v", got, err)
	}
	if resp.OK || resp.Error == "" {
		t.Errorf("response = %+v, want a failure with its text", resp)
	}
}

func TestHandleBackRefusesWithNoHistory(t *testing.T) {
	// Setup
	service, id := newSession(t)

	// Execute
	resp := service.Handle(proto.Request{Command: proto.CommandBack, Session: id})

	// Assert
	if resp.OK {
		t.Error("back OK = true, want failure")
	}
}

func TestErrorFromARefusalOfAKindCarriesItsCodeAndReason(t *testing.T) {
	// Setup
	service := NewService("test", false, AnyEnvironment, animation.NoSuggesters, coreio.NoLift, core.AsWritten)
	err := &animation.RefusedValuesError{Reason: "members: not a map", Code: "not_instances", Args: map[string]string{"map": "members"}}

	// Execute
	resp := service.errorFromErr(err)

	// Assert
	if resp.Code != "not_instances" {
		t.Errorf("Code = %q, want %q", resp.Code, "not_instances")
	}
	if diff := cmp.Diff(map[string]string{"map": "members", "reason": "members: not a map"}, resp.Args); diff != "" {
		t.Errorf("Args mismatch (-want +got):\n%s", diff)
	}
}
