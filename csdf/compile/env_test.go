package compile

import (
	"slices"
	"testing"
)

func TestTheBuildEnvironmentFixesWhatChangesTheExecutable(t *testing.T) {
	// Setup
	b := Builder{Environ: []string{"HOME=/h", "GOAMD64=v3", "GOEXPERIMENT=rangefunc", "GOOS=plan9", "GOARCH=386", "GOFLAGS=-tags=x"}}

	// Execute
	got := b.environ()

	// Assert
	for _, want := range []string{"HOME=/h", "GOAMD64=v1", "GOEXPERIMENT=", "GOFLAGS=", "GOARM64=v8.0", "GOFIPS140=off"} {
		if !slices.Contains(got, want) {
			t.Errorf("want %s in %v", want, got)
		}
	}
	for _, gone := range []string{"GOAMD64=v3", "GOEXPERIMENT=rangefunc", "GOOS=plan9", "GOARCH=386", "GOFLAGS=-tags=x"} {
		if slices.Contains(got, gone) {
			t.Errorf("%s is left in %v", gone, got)
		}
	}
}

func TestTheKeyTellsToolchainsOfOneVersionApart(t *testing.T) {
	// Setup
	a := goVersion{version: "devel go1.28-abc", goos: "darwin", goarch: "arm64", root: "/go", tools: "1"}
	b := a
	b.tools = "2"

	// Execute
	ka, kb := key(nil, a, nil), key(nil, b, nil)

	// Assert
	if ka == kb {
		t.Errorf("two toolchains of one version share the key %s", ka)
	}
}
