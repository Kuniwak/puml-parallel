// Package scriptload gives the scripts of a page package web writes: compiled
// by tsc from the TypeScript sources package web carries, or embedded in the
// binary as a release compiled them.
package scriptload

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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

// Tsc compiles Sources, a TypeScript project whose tsconfig.json is at its
// root, by the tsc whose command line, split into words, is Cmd. It keeps
// what it compiled under CacheDir/<digest of the sources>, unless CacheDir
// is "", and compiles no sources it has compiled before.
type Tsc struct {
	Cmd      []string
	Sources  fs.FS
	CacheDir string
}

// Source is the Source of the scripts tsc compiles of the sources.
func (c Tsc) Source() Source {
	return func() (fs.FS, error) {
		if c.CacheDir == "" {
			return c.compile("")
		}
		digest, err := digestOf(c.Sources)
		if err != nil {
			return nil, err
		}
		kept := filepath.Join(c.CacheDir, digest)
		if _, err := os.Stat(kept); err == nil {
			return readAll(os.DirFS(kept))
		}
		return c.compile(kept)
	}
}

// compile compiles the sources, and keeps the scripts at kept unless kept
// is "".
func (c Tsc) compile(kept string) (fs.FS, error) {
	dir, err := os.MkdirTemp("", "csdfreplweb-scripts-")
	if err != nil {
		return nil, fmt.Errorf("scriptload.Tsc: %w", err)
	}
	defer os.RemoveAll(dir)
	src, out := filepath.Join(dir, "src"), filepath.Join(dir, "out")
	if err := os.CopyFS(src, c.Sources); err != nil {
		return nil, fmt.Errorf("scriptload.Tsc: %w", err)
	}
	cmd := exec.Command(c.Cmd[0], append(c.Cmd[1:], "-p", src, "--outDir", out)...)
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("the tsc -tsc-cmd names, %q, failed: %v: %s", c.Cmd[0], err, strings.TrimSpace(output.String()))
	}
	if kept != "" {
		if err := keep(out, kept); err != nil {
			return nil, err
		}
	}
	return readAll(os.DirFS(out))
}

// keep moves the scripts at out to kept, through a directory of its own
// beside kept, so that a run reading kept never sees it half written.
func keep(out, kept string) error {
	if err := os.MkdirAll(filepath.Dir(kept), 0o755); err != nil {
		return fmt.Errorf("scriptload.keep: %w", err)
	}
	staged, err := os.MkdirTemp(filepath.Dir(kept), ".staged-")
	if err != nil {
		return fmt.Errorf("scriptload.keep: %w", err)
	}
	defer os.RemoveAll(staged)
	if err := os.CopyFS(filepath.Join(staged, "s"), os.DirFS(out)); err != nil {
		return fmt.Errorf("scriptload.keep: %w", err)
	}
	if err := os.Rename(filepath.Join(staged, "s"), kept); err != nil && !os.IsExist(err) {
		if _, statErr := os.Stat(kept); statErr != nil {
			return fmt.Errorf("scriptload.keep: %w", err)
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

// Choose is the Source a page takes its scripts from: the scripts embedded
// in the binary if there are some (embedded is not nil), else compile.
func Choose(embedded, compile Source) Source {
	if embedded != nil {
		return embedded
	}
	return compile
}
