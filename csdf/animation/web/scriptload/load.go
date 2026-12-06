package scriptload

import (
	"errors"
	"fmt"
	"io/fs"
)

// Load is the scripts source answers, saying what to do when they
// cannot be compiled for want of tsc, and naming the tsc -tsc-cmd names
// when it fails.
func Load(source Source) (fs.FS, error) {
	scripts, err := source()
	if errors.Is(err, ErrNoTsc) {
		return nil, noTscError{err}
	}
	if err != nil {
		return nil, fmt.Errorf("the tsc -tsc-cmd names: %w", err)
	}
	return scripts, nil
}

// noTscError says what to do when the scripts cannot be compiled for want
// of tsc.
type noTscError struct{ err error }

func (e noTscError) Error() string {
	return "the scripts of the page are compiled by tsc, and there is none to run: " +
		"install TypeScript (npm install -g typescript), name its tsc with -tsc-cmd, " +
		"or use a release binary, which embeds the scripts"
}
func (e noTscError) Unwrap() error { return e.err }
func (noTscError) UserFacing()     {}
