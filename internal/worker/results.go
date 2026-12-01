package worker

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/41LL3R/Sandbox-like-Task-Runtime/internal/run"
)

// saveResult пишет отчёт о запуске в <dir>/<runID>.txt.
// Ошибки записи не фатальны — вызывающий логирует их.
func saveResult(dir string, r run.Run) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", dir, err)
	}
	path := filepath.Join(dir, r.ID+".txt")

	f, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create %s: %w", path, err)
	}
	defer f.Close()

	fmt.Fprintf(f, "run_id:      %s\n", r.ID)
	fmt.Fprintf(f, "status:      %s\n", r.Status)
	fmt.Fprintf(f, "image:       %s\n", r.Spec.Image)
	fmt.Fprintf(f, "created_at:  %s\n", r.CreatedAt.Format(time.RFC3339))
	if r.StartedAt != nil {
		fmt.Fprintf(f, "started_at:  %s\n", r.StartedAt.Format(time.RFC3339))
	}
	if r.FinishedAt != nil {
		fmt.Fprintf(f, "finished_at: %s\n", r.FinishedAt.Format(time.RFC3339))
	}
	if r.ExitCode != nil {
		fmt.Fprintf(f, "exit_code:   %d\n", *r.ExitCode)
	} else {
		fmt.Fprintf(f, "exit_code:   <none>\n")
	}
	if r.Error != "" {
		fmt.Fprintf(f, "error:       %s\n", r.Error)
	}
	fmt.Fprintf(f, "truncated:   %v\n", r.LogsTruncated)

	if len(r.OutputValues) > 0 {
		fmt.Fprintf(f, "\n=== outputs (values) ===\n")
		for k, v := range r.OutputValues {
			fmt.Fprintf(f, "%s=%s\n", k, v)
		}
	}
	if len(r.OutputFiles) > 0 {
		fmt.Fprintf(f, "\n=== outputs (files) ===\n")
		for k, v := range r.OutputFiles {
			fmt.Fprintf(f, "%s (%d bytes)\n", k, len(v))
		}
	}

	fmt.Fprintf(f, "\n=== stdout ===\n")
	f.Write(r.Stdout) // тут \n настоящие, файл не JSON
	fmt.Fprintf(f, "\n=== stderr ===\n")
	f.Write(r.Stderr)

	return path, nil
}
