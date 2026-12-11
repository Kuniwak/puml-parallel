// Package gluetest names the glues a composing tool is given, as the cases
// of the tests that run a tool with each.
package gluetest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/internal/gobuild"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
)

// Glue is a glue a composing tool is given, as a test case: Name names the
// case, Args the tool's arguments naming it, and NeedsPython says whether
// it runs python3, without which the case is skipped (Require).
type Glue struct {
	Name        string
	Args        []string
	NeedsPython bool
}

// Require skips t when g needs what is not there.
func (g Glue) Require(t testing.TB) {
	t.Helper()
	if g.NeedsPython {
		pythontest.Require(t)
	}
}

// PythonGlues are the reference glue of the protocol named both ways a tool
// takes it, root being the repository root relative to the test.
func PythonGlues(root string) []Glue {
	return []Glue{
		{Name: "-evaluator", Args: []string{"-evaluator", "python=sh -c 'cd " + root + " && exec python3 -E -s -B -m csdfbmc.python_glue'"}, NeedsPython: true},
	}
}

// RequireGo skips t when go is not on the PATH.
func RequireGo(t testing.TB) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the PATH")
	}
}

// EnvRecordingGo is a go command, goCmd, that records the value of the
// environment variable name it runs in and fails; recorded is the value
// it recorded.
func EnvRecordingGo(t *testing.T, name string) (goCmd string, recorded func() (string, error)) {
	t.Helper()
	dir := t.TempDir()
	got := filepath.Join(dir, "recorded")
	goCmd = filepath.Join(dir, "go")
	if err := os.WriteFile(goCmd, []byte("#!/bin/sh\nprintf '%s' \"$"+name+"\" > '"+got+"'\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return goCmd, func() (string, error) {
		bs, err := os.ReadFile(got)
		return string(bs), err
	}
}

// Built is the path of the glue command tool, csdfglue-go or another of
// tools, built from its package (tools/TOOL) into a directory of t's, t
// being skipped as RequireGo says.
func Built(t testing.TB, tool string) string {
	t.Helper()
	RequireGo(t)
	_, here, _, _ := runtime.Caller(0)
	bin := t.TempDir()
	if err := gobuild.Build(filepath.Dir(here), filepath.Join("..", tool), bin); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(bin, tool)
}

// GlueCommands are the glue commands BuildGlues builds: the one of Go and
// those a release bundles, running the sources csdfbmc embeds.
var GlueCommands = []string{"csdfglue-go", "csdfglue-python", "csdfglue-ja", "csdfglue-en"}

// BuildGlues builds the glue commands (GlueCommands, tools/csdfglue-LANG)
// into dir, which the caller owns and removes, and is the environment of a
// spied tool whose PATH holds only them, so that the tool runs them as the
// default glues, or as Evaluator names them.
func BuildGlues(dir string) (map[string]string, error) {
	_, here, _, _ := runtime.Caller(0)
	for _, tool := range GlueCommands {
		if err := gobuild.Build(filepath.Dir(here), filepath.Join("..", tool), dir); err != nil {
			return nil, err
		}
	}
	return map[string]string{"PATH": dir}, nil
}

// GoCommandEnv is the environment, cache the directory of csdfglue-go's
// cache, in which a built csdfglue-go can still run go: the test's PATH and
// what go reads of its home and its caches.
func GoCommandEnv(cache string) map[string]string {
	env := map[string]string{gluelaunch.CacheVariable: cache}
	for _, k := range []string{"PATH", "HOME", "GOCACHE", "GOPATH", "GOMODCACHE", "GOFLAGS", "GOTOOLCHAIN"} {
		if v, ok := os.LookupEnv(k); ok {
			env[k] = v
		}
	}
	return env
}

// GluePath is the path of the glue csdfglue-LANG BuildGlues built into
// env's PATH, for the language LANG.
func GluePath(env map[string]string, language string) string {
	return filepath.Join(env["PATH"], "csdfglue-"+language)
}

// Evaluator is the -evaluator naming, by its path (GluePath), the glue of
// the language LANG BuildGlues built, followed by args, its own arguments
// such as its DEFS: named by path, it is the one built, not one installed
// on the PATH of the test.
func Evaluator(env map[string]string, language string, args ...string) string {
	return strings.Join(append([]string{language + "=" + GluePath(env, language)}, args...), " ")
}

// EvaluatorArgs are the arguments -evaluator Evaluator(env, language,
// args...) of a tool reading a diagram recording language through the
// glue BuildGlues built for it, none for a language it built no glue of
// (GlueCommands).
func EvaluatorArgs(env map[string]string, language string, args ...string) []string {
	if !slices.Contains(GlueCommands, "csdfglue-"+language) {
		return nil
	}
	return []string{"-evaluator", Evaluator(env, language, args...)}
}

// EnvIfGoGlue is env, the environment BuildGlues gave, when goGlue, a
// test case running csdfglue-go, else none.
func EnvIfGoGlue(goGlue bool, env map[string]string) map[string]string {
	if goGlue {
		return env
	}
	return nil
}

// FakeGlue writes, in dir, the script name of a glue whose hello reports
// language, providing and supporting nothing, which records its arguments
// in dir when it starts (Started), and is its path.
func FakeGlue(t testing.TB, dir, name, language string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	script := `#!/bin/sh
echo "$@" > "` + filepath.Join(dir, name+".started") + `"
read line
printf '{"protocol": 3, "language": "` + language + `", "provides": []}\n'
while read line; do printf '{"error": "unasked"}\n'; done
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// Started says whether the fake glue name of dir (FakeGlue) was started,
// and with what arguments.
func Started(dir, name string) (string, bool) {
	bs, err := os.ReadFile(filepath.Join(dir, name+".started"))
	return strings.TrimSpace(string(bs)), err == nil
}

// ConventionGlue writes, in dir, the script name of a glue answering
// --convention by answer, a shell fragment ending in its exit, recording
// that it was asked (Asked); started otherwise it records its arguments in
// dir (Started) and runs serve, a shell fragment, or exits 3 for none. It
// is the script's path.
func ConventionGlue(t testing.TB, dir, name, answer, serve string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if serve == "" {
		serve = "exit 3"
	}
	script := `#!/bin/sh
if [ "$1" = "--convention" ]; then
  : > "` + path + `.asked"
  ` + answer + `
fi
echo "$@" > "` + path + `.started"
` + serve + `
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// Asked says whether the glue name of dir (ConventionGlue) was asked
// --convention.
func Asked(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name+".asked"))
	return err == nil
}

// InWorkDir makes a directory of t's the current directory, holding each
// file named, of no matter what contents, and is its path; t.TempDir and
// t.Chdir undo it.
func InWorkDir(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("package defs\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Abs is path, relative to the test's directory, made absolute, for a
// test changing its current directory.
func Abs(t testing.TB, path string) string {
	t.Helper()
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

// RunBuildingGlues runs m, a TestMain's, with *env the environment
// BuildGlues gives of a directory it removes after.
// It is the exit status of the test binary.
func RunBuildingGlues(m *testing.M, env *map[string]string) int {
	dir, err := os.MkdirTemp("", "csdfglues-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	if *env, err = BuildGlues(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return m.Run()
}
