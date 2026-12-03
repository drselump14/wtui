package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReadSyncPreview(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "photo.jpg")
	if _, _, _, ok := readSyncPreview(src); ok {
		t.Fatal("no preview file: want miss")
	}
	writePNG(t, src+syncPreviewSuffix, 480, 240)
	if _, w, h, ok := readSyncPreview(src); !ok || w != 480 || h != 240 {
		t.Fatalf("want 480x240 hit, got %dx%d ok=%v", w, h, ok)
	}
	writePNG(t, src+syncPreviewSuffix, previewMaxW*2, previewMaxH)
	if _, _, _, ok := readSyncPreview(src); ok {
		t.Fatal("oversized preview should be ignored")
	}
}
