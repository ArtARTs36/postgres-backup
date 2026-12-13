package backup_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/artarts36/postgres-backup/internal/backup"
	"github.com/artarts36/postgres-backup/internal/storage"
)

type cleanupStorage struct {
	storage.Storage
	objects []storage.FileInfo
	listErr error
	deleted []string
}

func (s *cleanupStorage) List(_ string) ([]storage.FileInfo, error) {
	return s.objects, s.listErr
}

func (s *cleanupStorage) Delete(_ context.Context, key string) error {
	s.deleted = append(s.deleted, key)
	if len(s.deleted) == 1 {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func TestCleanupAttemptsAllOldBackupsAndReturnsError(t *testing.T) {
	t.Parallel()

	store := &cleanupStorage{
		objects: []storage.FileInfo{
			{Key: "db/backup_2026-12-13T00-00-00Z.dump"},
			{Key: "db/backup_2026-12-11T00-00-00Z.dump"},
			{Key: "db/backup_2026-12-12T00-00-00Z.dump"},
		},
	}
	err := backup.NewCleaner(store).CleanOldBackups(t.Context(), "db", 1)
	if err == nil {
		t.Fatal("expected cleanup failure")
	}
	if len(store.deleted) != 2 || store.deleted[0] != store.objects[1].Key || store.deleted[1] != store.objects[2].Key {
		t.Fatalf("expected attempts for both old backups, got %v", store.deleted)
	}
}

func TestCleanupListError(t *testing.T) {
	t.Parallel()

	store := &cleanupStorage{listErr: io.ErrUnexpectedEOF}
	err := backup.NewCleaner(store).CleanOldBackups(t.Context(), "db", 1)
	if !errors.Is(err, store.listErr) {
		t.Fatalf("expected list error, got %v", err)
	}
	if len(store.deleted) != 0 {
		t.Fatalf("unexpected deletion attempts: %v", store.deleted)
	}
}
