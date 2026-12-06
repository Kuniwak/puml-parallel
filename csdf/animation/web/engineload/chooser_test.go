//go:build !embedengine

package engineload

import (
	"errors"
	"strings"
	"testing"
)

func TestChooserRefusesToBuildWithoutTheDirectoriesItIsToBuildIn(t *testing.T) {
	ok := func() (string, error) { return t.TempDir(), nil }
	failing := func() (string, error) { return "", errors.New("no such directory") }
	testCases := map[string]struct {
		Getwd, UserCacheDir func() (string, error)
	}{
		"no working directory":    {Getwd: failing, UserCacheDir: ok},
		"no user cache directory": {Getwd: ok, UserCacheDir: failing},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := Chooser(nil, tc.Getwd, tc.UserCacheDir)("")

			// Execute
			_, err := source()

			// Assert
			if err == nil || !strings.Contains(err.Error(), "no such directory") {
				t.Errorf("err = %v, want the directory's error", err)
			}
		})
	}
}
