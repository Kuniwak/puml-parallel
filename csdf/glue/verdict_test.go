package glue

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

func TestVerdictAnswerSaysYesOrNoAndWhy(t *testing.T) {
	tests := map[string]struct {
		why  string
		want string
	}{
		"yes":            {"", `{"ok":true}`},
		"no, saying why": {"reads x", `{"ok":false,"why":"reads x"}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := VerdictAnswer("ok", tc.why)

			// Assert
			if err != nil || string(got) != tc.want {
				t.Errorf("VerdictAnswer = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
}
