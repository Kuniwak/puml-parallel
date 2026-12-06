package tracedir_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
	"github.com/google/go-cmp/cmp"
)

func TestNewOrEmpty(t *testing.T) {
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(full, "x")

	tests := map[string]struct {
		dir     string
		wantErr string
	}{
		"a directory missing":   {dir: filepath.Join(t.TempDir(), "new")},
		"an empty directory":    {dir: t.TempDir()},
		"a directory not empty": {dir: full, wantErr: full + " is not empty; give a directory new or empty"},
		"a file":                {dir: file, wantErr: "give a directory new or empty"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tracedir.NewOrEmpty(tc.dir)

			// Assert
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("want nil, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("want an error saying %q, got %v", tc.wantErr, err)
			}
		})
	}
}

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
	want := []string{filepath.Join(dir, "t000001.tsv"), filepath.Join(dir, "t000002.tsv")}
	if diff := cmp.Diff(want, paths); diff != "" {
		t.Fatalf("listed (-want +got):\n%s", diff)
	}
	for i, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		got, err := tracechk.ReadTSV(f)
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
