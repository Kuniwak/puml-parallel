package glue_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

func TestSendChecksCarriesTheChecksDataAndReadsWhatItsCodeReads(t *testing.T) {
	// Setup: the glue answers only the checks request carrying the data.
	c, err := glue.Start(exec.Command("sh", "-c", `read line; echo '{"language": "fake", "protocol": 3, "supports": ["checks"]}'; read line
case "$line" in
'{"op":"checks","data":{"csdf-checks":1,"types":{}}}') echo '{"ghosts": [{"name": "g", "updates": {"e": ["g", "n"]}}], "invariants": [{"name": "i", "reads": null}], "environment": {"f($_0)": "function"}}' ;;
*) echo '{"error": "another request"}' ;;
esac
cat > /dev/null`))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	got, err := c.SendChecks([]byte(`{"csdf-checks": 1, "types": {}}`))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Ghosts) != 1 || got.Ghosts[0].Name != "g" || !slices.Equal(*got.Ghosts[0].Updates["e"], []string{"g", "n"}) {
		t.Errorf("Ghosts = %+v", got.Ghosts)
	}
	if len(got.Invariants) != 1 || got.Invariants[0].Reads != nil {
		t.Errorf("Invariants = %+v", got.Invariants)
	}
	if !got.Environment["f($_0)"].Function {
		t.Errorf("Environment = %+v", got.Environment)
	}
}

func TestSendChecksSaysTheGlueRefusedTheData(t *testing.T) {
	// Setup
	c, err := glue.Start(exec.Command("sh", "-c", `read line; echo '{"language": "fake", "protocol": 3, "supports": ["checks"]}'; read line; echo '{"error": "no function f"}'; cat > /dev/null`))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	_, err = c.SendChecks([]byte(`{"csdf-checks": 1, "types": {}}`))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "no function f") {
		t.Errorf("SendChecks = %v, want the glue's error", err)
	}
}

func TestSendChecksGivesTheReferenceGlueTheTypesItsAtomsRead(t *testing.T) {
	// Setup
	cmd := pythonGlue(t)
	cmd.Args = append(cmd.Args, "examples/bmc/inputs/defs.py")
	c, err := glue.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	got, err := c.SendChecks([]byte(`{"csdf-checks": 1, "types": {"K": {"values": ["k1", "k2"]}}}`))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Ghosts) != 0 || len(got.Invariants) != 0 {
		t.Errorf("SendChecks = %+v, want no ghosts and no invariants", got)
	}
}
