package model

import (
	"fmt"
	"slices"
	"strings"
)

// UndeclaredError is --env giving functions the checks data's environment
// does not declare.
type UndeclaredError struct{ Functions []string }

func (e *UndeclaredError) Error() string {
	return fmt.Sprintf("the environment gives %s, which the checks module's ENVIRONMENT does not declare", quoted(e.Functions))
}

// UndecidedError is functions the checks data's environment declares and
// neither it nor --env gives.
type UndecidedError struct{ Functions []string }

func (e *UndecidedError) Error() string {
	return fmt.Sprintf("nothing decides the environment's functions %s", quoted(e.Functions))
}

func quoted(names []string) string {
	qs := make([]string, len(names))
	for i, n := range names {
		qs[i] = fmt.Sprintf("%q", n)
	}
	return strings.Join(qs, ", ")
}

// CheckEnvironment refuses env giving a function declared does not hold,
// and a function of left, those of declared the checks data leaves to
// --env, that env does not give, naming every one in order.
func CheckEnvironment(declared, left []string, env map[string]bool) error {
	var undeclared, undecided []string
	for n := range env {
		if !slices.Contains(declared, n) {
			undeclared = append(undeclared, n)
		}
	}
	for _, n := range left {
		if _, ok := env[n]; !ok {
			undecided = append(undecided, n)
		}
	}
	if len(undeclared) > 0 {
		slices.Sort(undeclared)
		return &UndeclaredError{Functions: undeclared}
	}
	if len(undecided) > 0 {
		slices.Sort(undecided)
		return &UndecidedError{Functions: undecided}
	}
	return nil
}
