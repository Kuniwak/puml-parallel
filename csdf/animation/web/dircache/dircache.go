// Package dircache keeps what a source builds under a directory, by a key,
// for the engine and the scripts of a page alike: a cache only makes the
// building faster, so an entry it cannot read is built again and replaced,
// and one it cannot write is only built again the next time.
package dircache

import (
	"fmt"
	"os"
	"path/filepath"
)

// Cache is the source of what src gives, kept under the key key() answers,
// so that src is asked only for a key not kept before.
type Cache[T any] func(key func() (string, error), src func() (T, error)) func() (T, error)

// None keeps nothing: it is src itself.
func None[T any](_ func() (string, error), src func() (T, error)) func() (T, error) {
	return src
}

// Dir is the Cache keeping each entry in the directory dir/<key>, read by
// read and written by write into a directory of its own (Stage). An entry
// read cannot read is replaced by the one built again.
func Dir[T any](dir string, read func(dir string) (T, error), write func(v T, dir string) error) Cache[T] {
	return func(key func() (string, error), src func() (T, error)) func() (T, error) {
		return func() (T, error) {
			var zero T
			k, err := key()
			if err != nil {
				return zero, err
			}
			kept := filepath.Join(dir, k)
			if v, err := read(kept); err == nil {
				return v, nil
			}
			v, err := src()
			if err != nil {
				return zero, err
			}
			// An entry read could not read is removed for Stage to put the
			// one built in its place. A run reading it between the two
			// finds none and builds it too; one whose Stage comes second
			// leaves the first's, which is as good, as Stage does. A
			// failure to keep it only builds it again the next time.
			_ = os.RemoveAll(kept)
			_ = Stage(kept, func(staged string) error { return write(v, staged) })
			return v, nil
		}
	}
}

// Stage makes the directory dir by write, which writes into a new
// directory beside it, renamed dir once written, so that a run reading dir
// never sees it half written. It leaves a dir already there as it is.
func Stage(dir string, write func(staged string) error) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return fmt.Errorf("dircache.Stage: %w", err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".staged-")
	if err != nil {
		return fmt.Errorf("dircache.Stage: %w", err)
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, "s")
	if err := write(staged); err != nil {
		return fmt.Errorf("dircache.Stage: %w", err)
	}
	if err := os.Rename(staged, dir); err != nil {
		if _, statErr := os.Stat(dir); statErr != nil {
			return fmt.Errorf("dircache.Stage: %w", err)
		}
	}
	return nil
}
