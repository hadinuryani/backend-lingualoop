package storage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalStorage(t *testing.T) {
	tempDir := t.TempDir()
	store := NewLocalStorage(tempDir, "http://localhost:8080/uploads")

	t.Run("Save and GetURL success", func(t *testing.T) {
		content := []byte("hello world")
		reader := bytes.NewReader(content)

		info, err := store.Save(context.Background(), reader, "public/test", "sample.txt", "text/plain")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if info.Size != int64(len(content)) {
			t.Errorf("expected size %d, got %d", len(content), info.Size)
		}
		if info.MimeType != "text/plain" {
			t.Errorf("expected mimeType 'text/plain', got %q", info.MimeType)
		}
		if info.OriginalExt != ".txt" {
			t.Errorf("expected ext '.txt', got %q", info.OriginalExt)
		}
		if !strings.HasPrefix(info.Path, "public/test/") {
			t.Errorf("expected path to start with 'public/test/', got %q", info.Path)
		}

		url := store.GetURL(info.Path)
		expectedURL := "http://localhost:8080/uploads/" + info.Path
		if url != expectedURL {
			t.Errorf("expected URL %q, got %q", expectedURL, url)
		}

		// Verify file exists on disk
		fullPath := filepath.Join(tempDir, filepath.FromSlash(info.Path))
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Errorf("expected file at %q to exist", fullPath)
		}
	})

	t.Run("Delete success", func(t *testing.T) {
		reader := bytes.NewReader([]byte("to delete"))
		info, err := store.Save(context.Background(), reader, "public/test", "delete_me.png", "image/png")
		if err != nil {
			t.Fatalf("unexpected error saving: %v", err)
		}

		err = store.Delete(context.Background(), info.Path)
		if err != nil {
			t.Fatalf("unexpected error deleting: %v", err)
		}

		// Delete again (idempotent when not exist)
		err = store.Delete(context.Background(), info.Path)
		if err != nil {
			t.Errorf("expected no error deleting non-existent file, got %v", err)
		}
	})

	t.Run("GetURL empty path", func(t *testing.T) {
		if store.GetURL("") != "" {
			t.Error("expected empty string for empty path")
		}
	})
}
