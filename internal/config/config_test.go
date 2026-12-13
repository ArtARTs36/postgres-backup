package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/artarts36/postgres-backup/internal/config"
)

func TestLoadFileSystemWithoutS3Credentials(t *testing.T) {
	passwordFile := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(passwordFile, []byte("test-password"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PG_HOST", "postgres")
	t.Setenv("PG_PORT", "5432")
	t.Setenv("PG_USER", "test")
	t.Setenv("PG_DATABASE", "test")
	t.Setenv("PG_PASSWORD_FILE", passwordFile)
	t.Setenv("STORAGE_TYPE", "fs")
	t.Setenv("FS_ROOT", t.TempDir())
	t.Setenv("STORAGE_S3_ACCESS_KEY_FILE", "/unused-s3-key")
	t.Setenv("STORAGE_S3_SECRET_KEY_FILE", "/unused-s3-secret")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.StorageType != config.StorageTypeFS {
		t.Fatalf("unexpected storage type: %s", cfg.StorageType)
	}
}
