package tools

import (
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// PostModeFlag is the flag -post-mode every tool reading a diagram takes
// (docs/DIRECTIVES.md): Mode is the post mode it names, nil when it is not
// given; a value naming no post mode is refused (core.ParsePostMode).
type PostModeFlag struct {
	Mode *core.PostMode
}

func (f *PostModeFlag) String() string {
	if f == nil || f.Mode == nil {
		return ""
	}
	return f.Mode.String()
}

func (f *PostModeFlag) Set(value string) error {
	mode, err := core.ParsePostMode(value)
	if err != nil {
		return err
	}
	f.Mode = &mode
	return nil
}
