package target_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestValidateDefsFile(t *testing.T) {
	testCases := map[string]struct {
		Target  target.Name
		File    string
		WantErr string
	}{
		"a theory of its own":        {Target: target.NameIsabelle, File: "Defs.thy"},
		"a module of its own":        {Target: target.NameLean, File: "Defs.lean"},
		"the base theory":            {Target: target.NameIsabelle, File: "Csdf_Value.thy", WantErr: "Csdf_Value"},
		"the base module":            {Target: target.NameLean, File: "CsdfValue.lean", WantErr: "CsdfValue"},
		"the obligation":             {Target: target.NameIsabelle, File: "Livelock_Obligation.thy", WantErr: "Livelock_Obligation"},
		"another prover's extension": {Target: target.NameLean, File: "Defs.thy", WantErr: "Defs.thy"},
		"under a directory":          {Target: target.NameIsabelle, File: "sub/Defs.thy", WantErr: "sub/Defs.thy"},
		"the extension alone":        {Target: target.NameLean, File: ".lean", WantErr: ".lean"},
		"a target of no skeleton":    {Target: target.NameIRJSON, File: "Defs.thy", WantErr: "ir-json"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: nothing beyond the case.

			// Execute
			err := target.ValidateDefsFile(tc.Target, "Livelock_Obligation", tc.File)

			// Assert
			if tc.WantErr == "" {
				if err != nil {
					t.Errorf("want nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
				t.Errorf("want an error saying %q, got %v", tc.WantErr, err)
			}
		})
	}
}

func TestSkeletonGivesTheFilesWithoutWritingThem(t *testing.T) {
	testCases := map[string]struct {
		Target target.Name
		Want   []string
	}{
		"isabelle": {Target: target.NameIsabelle, Want: []string{"Csdf_Value.thy", "Livelock_Obligation.thy", "ROOT"}},
		"lean":     {Target: target.NameLean, Want: []string{"CsdfValue.lean", "Livelock_Obligation.lean", "lakefile.toml"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			ir, err := obligationir.BuildLivelockFree(step2test.MustRead(t, defineSrc))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			files, err := target.Skeleton(ir, tc.Target, target.NoDefinitions)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for p := range files {
				got = append(got, p)
			}
			sort.Strings(got)
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
