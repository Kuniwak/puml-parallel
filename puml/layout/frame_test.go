package layout

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v10/puml/creole"

	"github.com/Kuniwak/puml-parallel/v10/puml/state"
)

func TestSideOfLabel(t *testing.T) {
	tests := map[string]struct {
		dir   state.Direction
		label string
		want  labelSide
	}{
		"one line":                  {dir: state.TopToBottom, label: "go", want: eitherSide},
		"ragged, aligned left":      {dir: state.TopToBottom, label: `a long line\lx\l`, want: rightSide},
		"ragged, aligned right":     {dir: state.TopToBottom, label: `a long line\rx\r`, want: leftSide},
		"ragged, centred":           {dir: state.TopToBottom, label: `a long line\nx`, want: eitherSide},
		"ragged, aligned both ways": {dir: state.TopToBottom, label: `a long line\lx\ry\l`, want: eitherSide},
		"ragged, ranks going right": {dir: state.LeftToRight, label: `a long line\lx\l`, want: eitherSide},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			b := measureText(tt.label, labelSize, creole.Style{})

			got := frameOf(tt.dir).sideOfLabel(b)

			if got != tt.want {
				t.Errorf("sideOfLabel(%q) = %v, want %v", tt.label, got, tt.want)
			}
		})
	}
}
