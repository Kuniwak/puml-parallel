package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
)

type EnvFunc func(name string) string

func NewEnvFunc(env map[string]string) EnvFunc {
	return func(name string) string {
		return env[name]
	}
}

type FDReader interface {
	io.Reader
	Fd() uintptr
}

type FDWriter interface {
	io.Writer
	Fd() uintptr
}

type FDReaderStub struct {
	io.Reader
	fd uintptr
}

func (r FDReaderStub) Fd() uintptr { return r.fd }

func StubStdin(r io.Reader) FDReader { return FDReaderStub{r, 0} }

type FDWriterStub struct {
	io.Writer
	fd uintptr
}

func (s FDWriterStub) Fd() uintptr { return s.fd }

func StubStdout(w io.Writer) FDWriter { return FDWriterStub{w, 1} }
func StubStderr(w io.Writer) FDWriter { return FDWriterStub{w, 2} }

// EnvironFunc is the whole environment, each variable as NAME=value, as
// os.Environ gives it.
type EnvironFunc func() []string

// NewEnvironFunc is the environment of the variables of env, sorted by
// name.
func NewEnvironFunc(env map[string]string) EnvironFunc {
	return func() []string {
		environ := make([]string, 0, len(env))
		for _, name := range slices.Sorted(maps.Keys(env)) {
			environ = append(environ, name+"="+env[name])
		}
		return environ
	}
}

// EnvMapOf is the variables of environ, each NAME=value, by name: the map
// NewEnvFunc and NewEnvironFunc take.
func EnvMapOf(environ []string) map[string]string {
	env := make(map[string]string, len(environ))
	for _, kv := range environ {
		name, value, _ := strings.Cut(kv, "=")
		env[name] = value
	}
	return env
}

// ClosedAfter is a writer whose reader goes away after N writes: each later
// write fails as a write to a closed pipe does.
type ClosedAfter struct{ N int }

func (w *ClosedAfter) Write(p []byte) (int, error) {
	if w.N == 0 {
		return 0, syscall.EPIPE
	}
	w.N--
	return len(p), nil
}

// ProcInout is what a run of a tool reads and writes: its streams, its
// environment, a variable at a time (Env) or whole (Environ), for a
// process it starts, Warnings, the warnings it says on Stderr once each,
// and Context, the context of the run: of a process, a root cancelled
// when the run ends, which handles no signal; of a test, the test's.
type ProcInout struct {
	Context  context.Context
	Stdin    FDReader
	Stdout   FDWriter
	Stderr   FDWriter
	Env      EnvFunc
	Environ  EnvironFunc
	Warnings *Warner
}

// NewProcInout is the ProcInout of the process, its Context the root
// context of the run, which stop cancels. It handles no signal: a tool
// that stops its work on one derives a context of its own.
func NewProcInout() (inout *ProcInout, stop context.CancelFunc) {
	ctx, stop := context.WithCancel(context.Background())
	return &ProcInout{
		Context:  ctx,
		Stdin:    os.Stdin,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
		Env:      os.Getenv,
		Environ:  os.Environ,
		Warnings: NewWarner(os.Stderr),
	}, stop
}

func StubProcInout(ctx context.Context, r io.Reader, env map[string]string) *ProcInout {
	return &ProcInout{
		Context:  ctx,
		Stdin:    StubStdin(r),
		Stdout:   StubStdout(io.Discard),
		Stderr:   StubStdout(io.Discard),
		Env:      NewEnvFunc(env),
		Environ:  NewEnvironFunc(env),
		Warnings: NewWarner(io.Discard),
	}
}

// Warner writes a warning to its writer once per key.
type Warner struct {
	mu   sync.Mutex
	w    io.Writer
	seen map[string]bool
}

// NewWarner is a Warner writing to w, having said nothing.
func NewWarner(w io.Writer) *Warner { return &Warner{w: w, seen: map[string]bool{}} }

// Warn writes "Warning: message" unless a warning of key was written.
func (w *Warner) Warn(key, message string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.seen[key] {
		return
	}
	w.seen[key] = true
	fmt.Fprintf(w.w, "Warning: %s\n", message)
}

type ProcInoutSpy struct {
	Stdin  io.Reader
	Stdout *LockedBuffer
	Stderr *LockedBuffer
	Env    map[string]string
}

func SpyProcInout() *ProcInoutSpy {
	return &ProcInoutSpy{
		Stdin:  &bytes.Buffer{},
		Stdout: NewLockedBuffer(),
		Stderr: NewLockedBuffer(),
		Env:    nil,
	}
}

// New is the ProcInout of s, of the context ctx.
func (s *ProcInoutSpy) New(ctx context.Context) *ProcInout {
	return &ProcInout{
		Context:  ctx,
		Stdin:    StubStdin(s.Stdin),
		Stdout:   StubStdout(s.Stdout),
		Stderr:   StubStderr(s.Stderr),
		Env:      NewEnvFunc(s.Env),
		Environ:  NewEnvironFunc(s.Env),
		Warnings: NewWarner(s.Stderr),
	}
}

type CommandFunc func(args []string, inout *ProcInout) int
type MainFunc[T any] func(opts T, procInout *ProcInout) error
type ParseOptionsFunc[T any] func(args []string, inouts *ProcInout) (T, error)

func (c CommandFunc) Run() {
	args := os.Args[1:]
	inout, stop := NewProcInout()
	exitStatus := c(args, inout)
	stop()
	os.Exit(exitStatus)
}

type LockedBuffer struct {
	mu     sync.Mutex
	buffer *bytes.Buffer
}

func NewLockedBuffer() *LockedBuffer {
	return &LockedBuffer{
		buffer: &bytes.Buffer{},
	}
}

func (b *LockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *LockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

func (b *LockedBuffer) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Len()
}
