// Package scriptload gives the scripts of a page package web writes: compiled
// by tsc from the TypeScript sources package web carries, or embedded in the
// binary as a release compiled them.
package scriptload

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing/fstest"
)

// Source gives the scripts of a page, by name (app.js, worker.js, ...).
type Source func() (fs.FS, error)

// ErrNoTsc is the error of a Tsc whose command cannot run: there is no such
// command, or none is given.
var ErrNoTsc = errors.New("no tsc to compile the scripts with")

// Of is the Source of the scripts of a page whose TypeScript is sources
// (Tsc): those the binary embeds (Release), else those the tsc tscCmd
// names compiles of sources, kept by cache.
func Of(tscCmd []string, cache Cache, sources ...fs.FS) Source {
	tsc := Tsc{Cmd: tscCmd, Sources: sources}
	return Release(sources, cache(tsc.Key, tsc.Source()))
}

// Cache is the Source of what src gives, kept under the key key() answers,
// so that src is asked only for a key not kept before.
type Cache func(key func() (string, error), src Source) Source

// NoCache keeps nothing: it is src itself.
func NoCache(_ func() (string, error), src Source) Source { return src }

// Tsc compiles Sources, the trees of files of one TypeScript project laid
// over each other, the first holding its tsconfig.json at its root, by the
// tsc whose command line, split into words, is Cmd. No two trees may hold
// the same path.
type Tsc struct {
	Cmd     []string
	Sources []fs.FS
}

// Key is what tells the scripts c compiles from others: the digest of the
// words of its command line, of what the tsc says its version is, and of
// its sources (SourcesDigest).
func (c Tsc) Key() (string, error) {
	version, err := c.version()
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, word := range c.Cmd {
		fmt.Fprintf(h, "%s\x00", word)
	}
	fmt.Fprintf(h, "\x00%s\x00", version)
	digest, err := SourcesDigest(c.Sources...)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(h, "%s\x00", digest)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// SourcesDigest is the SHA-256, in hexadecimal, of the paths and the
// contents of the files of each tree of sources, in their order.
func SourcesDigest(sources ...fs.FS) (string, error) {
	h := sha256.New()
	for _, tree := range sources {
		digest, err := digestOf(tree)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00", digest)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Source is the Source of the scripts tsc compiles of the sources.
func (c Tsc) Source() Source {
	return c.compile
}

// Cached is the Cache keeping scripts under dir/<key>. Scripts kept there
// that cannot be read are compiled again, and those that cannot be kept are
// only compiled again the next time.
func Cached(dir string) Cache {
	return func(key func() (string, error), src Source) Source {
		return cached(dir, key, src)
	}
}

func cached(dir string, key func() (string, error), src Source) Source {
	return func() (fs.FS, error) {
		k, err := key()
		if err != nil {
			return nil, err
		}
		kept := filepath.Join(dir, k)
		if scripts, err := readAll(os.DirFS(kept)); err == nil {
			return scripts, nil
		}
		scripts, err := src()
		if err != nil {
			return nil, err
		}
		_ = Write(scripts, kept)
		return scripts, nil
	}
}

// version is what the tsc says its version is.
func (c Tsc) version() (string, error) {
	out, err := c.run("--version")
	return string(out), err
}

// run runs the tsc with args after the words of its command line, and
// answers what it writes, its standard output and error together.
func (c Tsc) run(args ...string) ([]byte, error) {
	if len(c.Cmd) == 0 {
		return nil, ErrNoTsc
	}
	out, err := exec.Command(c.Cmd[0], append(c.Cmd[1:], args...)...).CombinedOutput()
	if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("scriptload.Tsc: %q: %w", c.Cmd[0], ErrNoTsc)
	}
	if err != nil {
		return nil, &TscError{Cmd: c.Cmd, Err: err, Output: strings.TrimSpace(string(out))}
	}
	return out, nil
}

// TscError is the error of a tsc that ran and failed: its command line,
// how it failed and what it wrote.
type TscError struct {
	Cmd    []string
	Err    error
	Output string
}

func (e *TscError) Error() string {
	return fmt.Sprintf("scriptload.Tsc: %q failed: %v: %s", e.Cmd[0], e.Err, e.Output)
}

func (e *TscError) Unwrap() error { return e.Err }

// compile compiles the sources.
func (c Tsc) compile() (fs.FS, error) {
	dir, err := os.MkdirTemp("", "scriptload-")
	if err != nil {
		return nil, fmt.Errorf("scriptload.Tsc: %w", err)
	}
	defer os.RemoveAll(dir)
	if err := disjoint(c.Sources); err != nil {
		return nil, fmt.Errorf("scriptload.Tsc: %w", err)
	}
	src, out := filepath.Join(dir, "src"), filepath.Join(dir, "out")
	for _, sources := range c.Sources {
		if err := os.CopyFS(src, sources); err != nil {
			return nil, fmt.Errorf("scriptload.Tsc: %w", err)
		}
	}
	if _, err := c.run("-p", src, "--outDir", out); err != nil {
		return nil, err
	}
	return readAll(os.DirFS(out))
}

// disjoint refuses sources two of which hold a file at the same path.
func disjoint(sources []fs.FS) error {
	held := map[string]bool{}
	for _, tree := range sources {
		err := fs.WalkDir(tree, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if held[path] {
				return fmt.Errorf("two of the sources hold %s", path)
			}
			held[path] = true
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// Write writes scripts into the directory dir, through a directory of its
// own beside dir, so that a run reading dir never sees it half written. It
// leaves a dir already there as it is.
func Write(scripts fs.FS, dir string) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return fmt.Errorf("scriptload.Write: %w", err)
	}
	staged, err := os.MkdirTemp(filepath.Dir(dir), ".staged-")
	if err != nil {
		return fmt.Errorf("scriptload.Write: %w", err)
	}
	defer os.RemoveAll(staged)
	if err := os.CopyFS(filepath.Join(staged, "s"), scripts); err != nil {
		return fmt.Errorf("scriptload.Write: %w", err)
	}
	if err := os.Rename(filepath.Join(staged, "s"), dir); err != nil && !os.IsExist(err) {
		if _, statErr := os.Stat(dir); statErr != nil {
			return fmt.Errorf("scriptload.Write: %w", err)
		}
	}
	return nil
}

// digestOf is the SHA-256 of the paths and the contents of the files of
// fsys, in hexadecimal.
func digestOf(fsys fs.FS) (string, error) {
	h := sha256.New()
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		bs, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", path, len(bs))
		h.Write(bs)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("scriptload.digestOf: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// readAll is the files of fsys held in memory.
func readAll(fsys fs.FS) (fs.FS, error) {
	files := fstest.MapFS{}
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		bs, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		files[path] = &fstest.MapFile{Data: bs}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scriptload.readAll: %w", err)
	}
	return files, nil
}
