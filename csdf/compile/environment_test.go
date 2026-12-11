package compile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// moduleDir is a directory of the checks module whose Module function has
// body.
func moduleDir(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	src := "package module\n\nimport \"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks\"\n\nfunc Module() checks.Module {\n" + body + "\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "module.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestEnvironmentOfReadsTheKeysOfENVIRONMENTFromTheSource(t *testing.T) {
	tests := map[string]struct {
		body string
		want []string
	}{
		"no environment": {body: "return checks.Module{}", want: nil},
		"string literals": {body: "return checks.Module{Environment: map[string]checks.Given{\"it rains\": checks.Truth(true), `$_0 holds`: checks.Truth(false)}}",
			want: []string{"$_0 holds", "it rains"}},
		"after other statements": {body: "x := checks.Truth(false)\n\treturn checks.Module{Environment: map[string]checks.Given{\"a\": x}}", want: []string{"a"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := EnvironmentOf(moduleDir(t, tc.body))
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestEnvironmentOfRefusesKeysItCannotRead(t *testing.T) {
	tests := map[string]struct {
		body string
		line int
		want string
	}{
		"a key that is no literal":          {body: "k := \"a\"\n\treturn checks.Module{Environment: map[string]checks.Given{k: checks.Truth(false)}}", line: 7, want: "string literal"},
		"an environment that is no literal": {body: "return checks.Module{Environment: env()}", line: 6, want: "map literal"},
		"a literal without field names":     {body: "return checks.Module{nil, nil, nil, nil, nil}", line: 6, want: "name its fields"},
		"a module that is no literal":       {body: "var m checks.Module\n\treturn m", line: 7, want: "checks.Module literal"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			dir := moduleDir(t, tc.body)
			_, err := EnvironmentOf(dir)
			var ee *EnvironmentError
			if !errors.As(err, &ee) || ee.Line != tc.line || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "module.go:") {
				t.Errorf("err = %v, want an EnvironmentError at line %d saying %q", err, tc.line, tc.want)
			}
		})
	}
}

func TestEnvironmentOfRefusesTwoModuleFunctions(t *testing.T) {
	// Setup
	dir := moduleDir(t, "return checks.Module{}")
	if err := os.WriteFile(filepath.Join(dir, "other.go"), []byte("package module\n\nfunc Module() int { return 0 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err := EnvironmentOf(dir)

	// Assert
	var ee *EnvironmentError
	if !errors.As(err, &ee) || !strings.Contains(err.Error(), "other.go:3") || !strings.Contains(err.Error(), "module.go:5") {
		t.Errorf("err = %v, want an EnvironmentError naming both functions", err)
	}
}
