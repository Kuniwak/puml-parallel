package isabelleglue

import (
	"fmt"
	"os/exec"
	"strings"
)

// Release is a release of Isabelle the glue runs on: Identifier is its
// ISABELLE_IDENTIFIER, and Tool the isabelle tool that runs the glue's ML
// on it.
type Release struct {
	Identifier, Tool string
}

// Releases are the releases of Isabelle the glue supports; the CI tests
// it on each (.github/workflows/provers.yaml). Supporting another means
// adding a row, with what differs on it.
var Releases = []Release{
	{Identifier: "Isabelle2025-2", Tool: "ML_process"},
}

// UnsupportedError is the error of an isabelle whose release is none of
// Releases.
type UnsupportedError struct {
	Identifier string
}

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("Isabelle release %q is not supported; supported: %s", e.Identifier, Supported())
}

// Supported is the identifiers of Releases, comma separated, for a
// message or a usage to name them.
func Supported() string {
	supported := make([]string, len(Releases))
	for i, r := range Releases {
		supported[i] = r.Identifier
	}
	return strings.Join(supported, ", ")
}

// Identify is the release of the isabelle command isabelle, asked by
// isabelle getenv -b ISABELLE_IDENTIFIER in the environment env, or an
// UnsupportedError when it is none of Releases.
func Identify(isabelle string, env []string) (Release, error) {
	cmd := exec.Command(isabelle, "getenv", "-b", "ISABELLE_IDENTIFIER")
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		return Release{}, fmt.Errorf("cannot ask %s getenv -b ISABELLE_IDENTIFIER: %w", isabelle, err)
	}
	identifier := strings.TrimSpace(string(out))
	for _, r := range Releases {
		if r.Identifier == identifier {
			return r, nil
		}
	}
	return Release{}, &UnsupportedError{Identifier: identifier}
}
