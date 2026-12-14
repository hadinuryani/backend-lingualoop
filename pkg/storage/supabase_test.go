package storage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSupabaseStorage_SaveDeleteAndURL(t *testing.T) {
	var gotMethod, gotPath, gotAPIKey, gotAuth, gotContentType, gotBody string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAPIKey = r.Header.Get("apikey")
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"Key":"lingualoop-uploads/public/avatars/test.webp"}`))
	}))
	defer srv.Close()

	store := NewSupabaseStorage(srv.URL, "sb_secret_test_key", "lingualoop-uploads")

	info, err := store.Save(context.Background(), strings.NewReader("webp-bytes"), "public/avatars", "avatar.webp", "image/webp")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("expected POST, got %s", gotMethod)
	}
	if !strings.HasPrefix(gotPath, "/storage/v1/object/lingualoop-uploads/public/avatars/") {
		t.Fatalf("unexpected upload path: %s", gotPath)
	}
	if gotAPIKey != "sb_secret_test_key" {
		t.Fatalf("expected apikey header, got %q", gotAPIKey)
	}
	if gotAuth != "" {
		t.Fatalf("expected empty Authorization header for sb_secret_ key, got %q", gotAuth)
	}
	if gotContentType != "image/webp" || gotBody != "webp-bytes" {
		t.Fatalf("unexpected contentType=%q body=%q", gotContentType, gotBody)
	}
	if info.Size != int64(len("webp-bytes")) || info.OriginalExt != ".webp" {
		t.Fatalf("unexpected info: %+v", info)
	}

	gotURL := store.GetURL(info.Path)
	expectedPrefix := srv.URL + "/storage/v1/object/public/lingualoop-uploads/public/avatars/"
	if !strings.HasPrefix(gotURL, expectedPrefix) {
		t.Fatalf("GetURL() = %q, want prefix %q", gotURL, expectedPrefix)
	}

	if err := store.Delete(context.Background(), info.Path); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Fatalf("expected DELETE, got %s", gotMethod)
	}
}

func TestSupabaseStorage_LegacyJWTHeader(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	store := NewSupabaseStorage(srv.URL, "header.payload.signature", "lingualoop-uploads")
	if _, err := store.Save(context.Background(), strings.NewReader("ok"), "public", "a.txt", "text/plain"); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if gotAuth != "Bearer header.payload.signature" {
		t.Fatalf("expected Bearer header for legacy JWT, got %q", gotAuth)
	}
}
