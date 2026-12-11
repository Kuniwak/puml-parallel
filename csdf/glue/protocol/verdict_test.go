package protocol

import "testing"

func TestWhyNotIsNothingOfYesWhyOfNoAndAnErrorOfWhatItCannotTrust(t *testing.T) {
	yes, no, failed := true, false, "broken"
	tests := map[string]struct {
		verdict Verdict
		want    string
		wantErr string
	}{
		"yes":            {verdict: Verdict{Yes: &yes}},
		"no, saying why": {verdict: Verdict{Yes: &no, Why: "reads x"}, want: "reads x"},
		"an error":       {verdict: Verdict{Error: &failed}, wantErr: "an error: broken"},
		"neither":        {verdict: Verdict{}, wantErr: "the answer to lint says neither ok nor an error"},
		"no without why": {verdict: Verdict{Yes: &no}, wantErr: "the answer to lint is not ok but says no why"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tc.verdict.WhyNot(OpLint, "ok")

			// Assert
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if got != tc.want || gotErr != tc.wantErr {
				t.Errorf("WhyNot = %q, %q; want %q, %q", got, gotErr, tc.want, tc.wantErr)
			}
		})
	}
}
