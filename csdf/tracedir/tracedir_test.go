package tracedir_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
	"github.com/google/go-cmp/cmp"
)

func TestPrepareMakesADirectoryMissing(t *testing.T) {
	// Setup
	dir := filepath.Join(t.TempDir(), "a", "b")

	// Execute
	err := tracedir.Prepare(dir)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Errorf("want %s made, got %v", dir, err)
	}
}

func TestWriterWritesATraceAFileAndListsItsPath(t *testing.T) {
	// Setup
	dir := t.TempDir()
	var list bytes.Buffer
	w := tracedir.NewWriter(dir, &list)
	traces := []tracechk.Trace{{Events: []string{}}, {Events: []string{"insert?coin", "a\tb"}}}

	// Execute
	for i, tr := range traces {
		if err := w.Write(tracedir.SeqName(i+1), tr); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}

	// Assert
	paths, err := tracechk.ReadTraceListTSV(&list)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "t000001.json"), filepath.Join(dir, "t000002.json")}
	if diff := cmp.Diff(want, paths); diff != "" {
		t.Fatalf("listed (-want +got):\n%s", diff)
	}
	for i, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		got, err := tracechk.ReadJSON(f)
		_ = f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(traces[i].Events, got.Events); diff != "" {
			t.Errorf("%s (-written +read):\n%s", p, diff)
		}
	}
}

func TestWriterListsNothingButTheHeaderOfNoTrace(t *testing.T) {
	// Setup
	var list bytes.Buffer
	w := tracedir.NewWriter(t.TempDir(), &list)

	// Execute
	err := w.Flush()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("path\n", list.String()); diff != "" {
		t.Errorf("listed (-want +got):\n%s", diff)
	}
}

func TestWriterReturnsTheErrorOfAFileItCannotWrite(t *testing.T) {
	// Setup
	var list bytes.Buffer
	w := tracedir.NewWriter(filepath.Join(t.TempDir(), "missing"), &list)

	// Execute
	err := w.Write(tracedir.SeqName(1), tracechk.Trace{Events: []string{}})

	// Assert
	if err == nil {
		t.Error("want an error")
	}
	if list.Len() != 0 {
		t.Errorf("want nothing listed, got %q", list.String())
	}
}

func TestSeqEmitter(t *testing.T) {
	tests := map[string]struct {
		dir      func(t *testing.T) string
		wantGoOn []bool
		wantErr  bool
	}{
		"writes each trace in order": {
			dir:      func(t *testing.T) string { return t.TempDir() },
			wantGoOn: []bool{true, true},
		},
		"stops at a write that fails": {
			dir:      func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing") },
			wantGoOn: []bool{false},
			wantErr:  true,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var list bytes.Buffer
			e := tracedir.NewSeqEmitter(tracedir.NewWriter(tc.dir(t), &list))

			// Execute
			got := []bool{}
			for range tc.wantGoOn {
				got = append(got, e.Emit([]string{"a"}))
			}

			// Assert
			if diff := cmp.Diff(tc.wantGoOn, got); diff != "" {
				t.Error(diff)
			}
			if (e.Err() != nil) != tc.wantErr {
				t.Errorf("Err() = %v, want an error: %v", e.Err(), tc.wantErr)
			}
		})
	}
}
