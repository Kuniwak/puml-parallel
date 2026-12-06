package tools

import (
	"errors"
	"fmt"
	"syscall"
	"testing"
)

func TestQuietOnClosedPipe(t *testing.T) {
	other := errors.New("other")
	tests := map[string]struct {
		err  error
		want error
	}{
		"no error":                    {err: nil, want: nil},
		"a write to a closed pipe":    {err: fmt.Errorf("write: %w", syscall.EPIPE), want: nil},
		"any other error stays as is": {err: other, want: other},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := QuietOnClosedPipe(tc.err)

			// Assert
			if got != tc.want {
				t.Errorf("want %v, got %v", tc.want, got)
			}
		})
	}
}
