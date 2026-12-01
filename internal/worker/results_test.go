package worker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/41LL3R/Sandbox-like-Task-Runtime/internal/run"
)

func TestSaveResult(t *testing.T) {
	dir := t.TempDir()
	code := 3
	r := run.Run{
		ID:       "abc123",
		Spec:     run.Spec{Image: "alpine:3.20"},
		Status:   run.StatusFailed,
		ExitCode: &code,
		Error:    "process exited with code 3",
		Stdout:   []byte("out\n"),
		Stderr:   []byte("err\n"),
	}
	path, err := saveResult(dir, r)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "abc123.txt" {
		t.Errorf("unexpected filename: %s", path)
	}
	data, err := os.ReadFile(filepath.Join(dir, "abc123.txt"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{
		"run_id:      abc123",
		"exit_code:   3",
		"error:       process exited with code 3",
		"=== stdout ===",
		"out\n",
		"=== stderr ===",
		"err\n",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in saved file:\n%s", want, s)
		}
	}
}
