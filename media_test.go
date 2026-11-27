package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPruneWacliMedia(t *testing.T) {
	root := t.TempDir()
	t.Setenv("WACLI_STORE_DIR", root)
	media := filepath.Join(root, "accounts", "acct", "media", "chat")
	oldFile := filepath.Join(media, "OLD", "image", "message-OLD.jpg")
	newFile := filepath.Join(media, "NEW", "image", "message-NEW.jpg")
	for _, f := range []string{oldFile, newFile} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-mediaMaxAge - time.Hour)
	if err := os.Chtimes(oldFile, past, past); err != nil {
		t.Fatal(err)
	}

	pruneWacliMedia()

	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Errorf("old file still present (err=%v)", err)
	}
	if _, err := os.Stat(filepath.Join(media, "OLD")); !os.IsNotExist(err) {
		t.Errorf("emptied message dir not removed (err=%v)", err)
	}
	if _, err := os.Stat(newFile); err != nil {
		t.Errorf("recent file was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "accounts", "acct", "media")); err != nil {
		t.Errorf("media root itself was removed: %v", err)
	}
}
