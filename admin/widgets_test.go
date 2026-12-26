package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadWebPBitmap(t *testing.T) {
	data, err := base64.StdEncoding.DecodeString("UklGRjoAAABXRUJQVlA4IC4AAACQAQCdASoIAAgAAUAmJaACdLoAA5gA/vCbQ/4DdfFtMv/ucD/uyf/2yf+pAAAA")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "foto.webp")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	bmp, err := loadWebPBitmap(path)
	if err != nil {
		t.Fatal(err)
	}
	defer bmp.Dispose()
	if sz := bmp.Size(); sz.Width != 8 || sz.Height != 8 {
		t.Errorf("size = %dx%d, want 8x8", sz.Width, sz.Height)
	}
}
