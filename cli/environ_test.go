package cli

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNewEnvironFuncIsTheVariablesSortedAsNameEqualsValue(t *testing.T) {
	// Setup
	environ := NewEnvironFunc(map[string]string{"B": "2", "A": "1=1"})

	// Execute
	got := environ()

	// Assert
	if diff := cmp.Diff([]string{"A=1=1", "B=2"}, got); diff != "" {
		t.Error(diff)
	}
}

func TestSpyProcInoutEnvironIsTheSpysEnv(t *testing.T) {
	// Setup
	spy := SpyProcInout()
	spy.Env = map[string]string{"A": "1"}

	// Execute
	got := spy.New(t.Context()).Environ()

	// Assert
	if diff := cmp.Diff([]string{"A=1"}, got); diff != "" {
		t.Error(diff)
	}
}

func TestEnvMapOfIsTheVariablesByName(t *testing.T) {
	// Execute
	got := EnvMapOf([]string{"A=1=1", "B="})

	// Assert
	if diff := cmp.Diff(map[string]string{"A": "1=1", "B": ""}, got); diff != "" {
		t.Error(diff)
	}
}
