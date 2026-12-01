package gosymmetry_test

import (
	"encoding/json"
	"os"
	"testing"
)

// tablePath is the table both readers judge: csdfbmc.formal in Python and
// gosymmetry in Go.
const tablePath = "testdata/tells_apart.json"

// table is tells_apart.json: the groups of IDs, and expressions and
// functions written in Python and in Go that mean the same, each with
// whether it tells the IDs apart.
type table struct {
	Groups      [][]string       `json:"groups"`
	Expressions []expressionCase `json:"expressions"`
	Functions   []functionCase   `json:"functions"`
}

// expressionCase is an expression with the names that range over the IDs
// and the maps keyed by them, and what the symmetric request says of what
// may hold one; a list left out (nil) is one the request leaves out,
// taken at its safe side.
type expressionCase struct {
	Name         string    `json:"name"`
	Python       string    `json:"python"`
	Go           string    `json:"go"`
	Params       []string  `json:"params"`
	Maps         []string  `json:"maps"`
	Fields       *[]string `json:"fields"`
	ScalarFields *[]string `json:"scalar_fields"`
	Valued       *[]string `json:"valued"`
	Records      *[]string `json:"records"`
	Scalars      *[]string `json:"scalars"`
	PythonDefs   string    `json:"python_defs"`
	GoDefs       string    `json:"go_defs"`
	Tells        bool      `json:"tells"`
}

// functionCase is a function of the environment with what each argument
// holds, as csdfbmc.formal names it ("scalar", "carry", "records", "map",
// "valued", "record valued" or "" for none).
type functionCase struct {
	Name       string   `json:"name"`
	Python     string   `json:"python"`
	Go         string   `json:"go"`
	Kinds      []string `json:"kinds"`
	PythonDefs string   `json:"python_defs"`
	GoDefs     string   `json:"go_defs"`
	Tells      bool     `json:"tells"`
}

func loadTable(t *testing.T) table {
	t.Helper()
	data, err := os.ReadFile(tablePath)
	if err != nil {
		t.Fatal(err)
	}
	var tb table
	if err := json.Unmarshal(data, &tb); err != nil {
		t.Fatal(err)
	}
	return tb
}
