package core

import (
	"strings"
	"testing"
)

func TestSentByMovesRefusesAMoveOfNoFamily(t *testing.T) {
	// Setup: a move of a map no family lives in, which Promote never makes.
	moves := []Move{{Map: "nowhere", Edge: 0}}

	// Execute
	_, err := sentByMoves(Promotion{}, moves)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "no family lives in nowhere") {
		t.Errorf("sentByMoves: got %v, want an error naming the map", err)
	}
}
