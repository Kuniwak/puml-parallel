package tools

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// ValidatePostModeOption is the post mode -post-mode raw gives, nil when
// raw is "", the option not given (core.ResolvePostMode).
func ValidatePostModeOption(raw string) (*core.PostMode, error) {
	if raw == "" {
		return nil, nil
	}
	m, err := core.ParsePostMode(raw)
	if err != nil {
		return nil, fmt.Errorf("-post-mode: %w", err)
	}
	return &m, nil
}
