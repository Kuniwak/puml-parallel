package engineload

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
)

// enginePackage is the package of the engine, relative to the module root.
const enginePackage = "./csdf/animation/web/engine"

// ErrNoGo is the error of a Go that cannot run because no go command is on
// the PATH.
var ErrNoGo = errors.New("no go command is on the PATH to build the engine with")

// Go runs the go command.
type Go interface {
	// Run runs go with args in dir, with env added to the environment, and
	// returns what it writes on its standard output.
	Run(dir string, env []string, args ...string) ([]byte, error)
}

// ExecGo is the Go that runs the go command on the PATH of Environ, the
// environment it is given, as os.Environ gives one, in that environment
// and no other: an environment without a PATH has no go command.
type ExecGo struct{ Environ []string }

func (g ExecGo) Run(dir string, env []string, args ...string) ([]byte, error) {
	bin, err := g.lookGo()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(slices.Clone(g.Environ), env...)
	if cmd.Env == nil {
		cmd.Env = []string{}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go %s failed: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// lookGo is the go command in the first directory of the PATH of
// g.Environ holding one.
func (g ExecGo) lookGo() (string, error) {
	for _, dir := range filepath.SplitList(environValue(g.Environ, "PATH")) {
		if dir == "" {
			continue
		}
		if bin, err := exec.LookPath(filepath.Join(dir, "go")); err == nil {
			return bin, nil
		}
	}
	return "", ErrNoGo
}

// environValue is the value environ gives key, the last when it gives
// several, as the process it starts reads it; "" when it gives none.
func environValue(environ []string, key string) string {
	for i := len(environ) - 1; i >= 0; i-- {
		if v, ok := strings.CutPrefix(environ[i], key+"="); ok {
			return v
		}
	}
	return ""
}

// Module is the main module of a binary: its path and version.
type Module struct {
	Path, Version string
}

// ThisModule is the main module of the running binary.
func ThisModule() Module {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return Module{}
	}
	return Module{Path: info.Main.Path, Version: info.Main.Version}
}

// released tells whether v names a version the module proxy may hold: not
// a build from a work tree.
func released(v string) bool {
	return v != "" && v != "(devel)" && !strings.HasSuffix(v, "+dirty")
}

// Builder builds the engine with Go from the source of Module: of the
// version it names, from the module cache, if it is a released one, else
// from the work tree of the module WorkDir is in. It keeps what it built
// from a released version by Cache, under the version.
type Builder struct {
	Go      Go
	Module  Module
	WorkDir string
	Cache   Cache
}

// Source is the Source that builds the engine.
func (b Builder) Source() Source {
	return func() (web.Engine, error) {
		engine, err := b.engine()
		if err != nil {
			return web.Engine{}, fmt.Errorf("engineload.Builder: %w", err)
		}
		return engine, nil
	}
}

// errNotDownloaded is the error of a released version the go command
// cannot download, which the work tree is built in place of.
var errNotDownloaded = errors.New("not downloaded")

func (b Builder) engine() (web.Engine, error) {
	if released(b.Module.Version) {
		engine, err := b.Cache(b.version, b.released)()
		if !errors.Is(err, errNotDownloaded) {
			return engine, err
		}
	}
	dir, err := b.workTree()
	if err != nil {
		return web.Engine{}, err
	}
	return b.build(dir, "")
}

func (b Builder) version() (string, error) { return b.Module.Version, nil }

// released builds the engine of the released version of Module.
func (b Builder) released() (web.Engine, error) {
	dir, err := b.download()
	if errors.Is(err, ErrNoGo) {
		return web.Engine{}, err
	}
	if err != nil {
		return web.Engine{}, fmt.Errorf("%w: %w", errNotDownloaded, err)
	}
	return b.build(dir, b.Module.Version)
}

func (b Builder) download() (string, error) {
	out, err := b.Go.Run(b.WorkDir, []string{"GOWORK=off"}, "mod", "download", "-json", b.Module.Path+"@"+b.Module.Version)
	if err != nil {
		return "", err
	}
	var mod struct{ Dir string }
	if err := json.Unmarshal(out, &mod); err != nil {
		return "", err
	}
	if mod.Dir == "" {
		return "", fmt.Errorf("go mod download gave no directory for %s@%s", b.Module.Path, b.Module.Version)
	}
	return mod.Dir, nil
}

func (b Builder) workTree() (string, error) {
	out, err := b.Go.Run(b.WorkDir, []string{"GOWORK=off"}, "list", "-m", "-f", "{{.Path}} {{.Dir}}")
	if errors.Is(err, ErrNoGo) {
		return "", err
	}
	path, dir, ok := strings.Cut(strings.TrimSpace(string(out)), " ")
	if err != nil || !ok || path != b.Module.Path {
		return "", fmt.Errorf("this binary was built from a work tree of %s (version %q): run it inside that work tree to build the engine from it, or give the engine with -engine", b.Module.Path, b.Module.Version)
	}
	return dir, nil
}

func (b Builder) build(dir, version string) (web.Engine, error) {
	return Build(b.Go, dir, b.Module.Path, version)
}

// Build builds the engine with g in dir, the root of the module modulePath,
// stamping it with version unless version is "".
func Build(g Go, dir, modulePath, version string) (web.Engine, error) {
	tmp, err := os.MkdirTemp("", "engineload-")
	if err != nil {
		return web.Engine{}, err
	}
	defer os.RemoveAll(tmp)
	wasm := filepath.Join(tmp, "engine.wasm")
	ldflags := "-s -w"
	if version != "" {
		ldflags += " -X " + modulePath + "/version.Version=" + version
	}
	env := []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0", "GOWORK=off"}
	if _, err := g.Run(dir, env, "build", "-trimpath", "-buildvcs=false", "-ldflags="+ldflags, "-o", wasm, enginePackage); err != nil {
		return web.Engine{}, err
	}
	raw, err := os.ReadFile(wasm)
	if err != nil {
		return web.Engine{}, err
	}
	gz, err := Gzip(raw)
	if err != nil {
		return web.Engine{}, err
	}
	goroot, err := g.Run(dir, env, "env", "GOROOT")
	if err != nil {
		return web.Engine{}, err
	}
	glue, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		return web.Engine{}, err
	}
	return web.Engine{WasmGz: gz, Glue: glue}, nil
}
