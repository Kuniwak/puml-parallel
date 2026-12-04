package cover

import (
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestWriteTSV(t *testing.T) {
	cases := map[string]struct {
		chosen []Choice
		want   string
	}{
		"each choice is a row of its rank, candidate and gain": {
			chosen: []Choice{{Candidate: "b", Gain: 2}, {Candidate: "c", Gain: 0.5}},
			want:   "rank\tcandidate\tgain\n1\tb\t2\n2\tc\t0.5\n",
		},
		"a candidate holding a tab is quoted": {
			chosen: []Choice{{Candidate: "a\tb", Gain: 1}},
			want:   "rank\tcandidate\tgain\n1\t\"a\tb\"\t1\n",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer

			// Execute
			err := WriteTSV(&buf, c.chosen)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, buf.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}
