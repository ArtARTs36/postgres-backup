package application_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/artarts36/postgres-backup/internal/application"
	"github.com/artarts36/postgres-backup/internal/config"
	"github.com/artarts36/postgres-backup/internal/metrics"
)

func TestRunPublishesOnlyStoredBackups(t *testing.T) {
	bin := t.TempDir()
	pgDump := `#!/bin/sh
if [ "$1" = "--version" ]; then
  echo "pg_dump test"
  exit 0
fi
while [ "$#" -gt 0 ]; do
  case "$1" in
    -d) database="$2"; shift ;;
    -f) output="$2"; shift ;;
  esac
  shift
done
if [ "$database" = "dump_failed" ]; then
  exit 1
fi
printf 'test dump' > "$output"
`
	if err := os.WriteFile(filepath.Join(bin, "pg_dump"), []byte(pgDump), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "store_failed"), nil, 0600); err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	results := slog.New(slog.NewJSONHandler(&stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	oldLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(oldLogger) })

	app, err := application.NewApp(&config.Config{
		Postgres: config.PostgresConfig{
			Database: []string{"users", "dump_failed", "store_failed", "orders"},
		},
		StorageType: config.StorageTypeFS,
		FSRoot:      root,
		TempDir:     t.TempDir(),
	}, metrics.NoopCollector{}, results)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := app.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})

	err = app.Run(t.Context())
	if err == nil || !strings.Contains(err.Error(), "dump_failed") || !strings.Contains(err.Error(), "store_failed") {
		t.Fatalf("expected both database failures, got %v", err)
	}

	assertStoredBackups(t, &stdout, root, []string{"users", "orders"})
}

func assertStoredBackups(t *testing.T, stdout *bytes.Buffer, root string, databases []string) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != len(databases) {
		t.Fatalf("unexpected result events: %s", stdout)
	}

	for i, line := range lines {
		var event struct {
			Event     string `json:"event"`
			Database  string `json:"database"`
			ObjectKey string `json:"object_key"`
			SizeBytes int64  `json:"size_bytes"`
		}
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		if event.Event != "backup_stored" || event.Database != databases[i] ||
			!strings.HasPrefix(event.ObjectKey, databases[i]+"/") || event.SizeBytes != int64(len("test dump")) {
			t.Fatalf("unexpected event: %s", line)
		}
		data, err := os.ReadFile(filepath.Join(root, event.ObjectKey))
		if err != nil || string(data) != "test dump" {
			t.Fatalf("stored content: %q, error: %v", data, err)
		}
	}
}
