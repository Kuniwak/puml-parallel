package pyprotocol_test

import (
	"bufio"
	"fmt"
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

func TestExchangeIsEachAnswerOfTheRequestsInTheirOrder(t *testing.T) {
	tests := map[string]struct {
		requests []any
		want     string
	}{
		"two requests": {[]any{pyvalue.Obj("op", "hello"), pyvalue.Obj("op", "defs")}, `[{"op": "hello"}, {"op": "defs"}]`},
		"no request":   {nil, `[]`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			echo := func(in io.Reader, out io.Writer) error {
				s := bufio.NewScanner(in)
				for s.Scan() {
					fmt.Fprintln(out, s.Text())
				}
				return s.Err()
			}

			// Execute
			got, err := pyprotocol.Exchange(echo, tt.requests...)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if g := pyvalue.Dumps(pyvalue.List(got)); g != tt.want {
				t.Errorf("got %s, want %s", g, tt.want)
			}
		})
	}
}

func TestExchangeRefusesAnEmptyLineAmongTheAnswers(t *testing.T) {
	// Setup
	serve := func(in io.Reader, out io.Writer) error {
		_, err := io.WriteString(out, "{}\n\n{}\n")
		return err
	}

	// Execute
	_, err := pyprotocol.Exchange(serve, pyvalue.Obj("op", "hello"))

	// Assert
	if err == nil {
		t.Error("want an error")
	}
}

func TestRequestsCarryTheFieldsTheProtocolNames(t *testing.T) {
	atom := pyvalue.MustLoads(`{"text": ["F(", ")"], "holes": [0], "primed": [false]}`)
	form := pyvalue.MustLoads(`{"empty": [{"arg": 0}]}`)
	tests := map[string]struct {
		request *pyvalue.Object
		want    string
	}{
		"lift":   {pyprotocol.LiftRequest(atom, "guard"), `{"op": "lift", "atom": {"text": ["F(", ")"], "holes": [0], "primed": [false]}, "role": "guard"}`},
		"render": {pyprotocol.RenderRequest(form, "post", pyvalue.List{true}), `{"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "post", "primed": [true]}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := pyvalue.Dumps(tt.request)

			// Assert
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}
