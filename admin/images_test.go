package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	vpxwebp "github.com/gen2brain/vpx/webp"
)

func writeTestJPEG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x*255)/w) ^ uint8(y%251),
				G: uint8((y*255)/h) ^ uint8(x%241),
				B: uint8((x + y) % 256),
				A: 255,
			})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func writeTestWebP(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 2), G: uint8(y * 2), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := vpxwebp.Encode(&buf, img, vpxwebp.EncodeOptions{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestOptimizeUploadsUpdatesReferences(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "web", "src", "data")
	uploads := filepath.Join(root, "web", "public", "uploads")
	for _, dir := range []string{dataDir, uploads} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"productos.json": `[
  {
    "id": "grande",
    "nombre": "Grande",
    "precio": 1000,
    "categoria": "remeras",
    "talles": ["M"],
    "imagen": "/uploads/grande.jpg",
    "descripcion": ""
  }
]`,
		"drops.json": `[
  {
    "id": "drop",
    "nombre": "Drop",
    "tagline": "x",
    "fecha": "2026-01-15",
    "destacado": true,
    "portada": "/uploads/grande.jpg",
    "productos": ["grande"]
  }
]`,
		"config.json": `{
  "hero": {
    "imagen": "/uploads/grande.jpg"
  },
  "nosotros": {
    "imagen": "/uploads/chica.webp"
  }
}`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dataDir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeTestJPEG(t, filepath.Join(uploads, "grande.jpg"), 2000, 1500)
	writeTestWebP(t, filepath.Join(uploads, "chica.webp"), 120, 80)
	if err := os.WriteFile(filepath.Join(uploads, "rota.jpg"), []byte("not an image"), 0644); err != nil {
		t.Fatal(err)
	}

	store, err := loadStore(root)
	if err != nil {
		t.Fatal(err)
	}
	res := optimizeUploads(root)
	if res.Optimized != 1 || len(res.Renames) != 1 || res.Renames["grande.jpg"] != "grande.webp" {
		t.Fatalf("result = %+v, want grande.jpg -> grande.webp", res)
	}
	if res.Saved <= 0 {
		t.Errorf("saved = %d, want > 0", res.Saved)
	}
	if len(res.Errors) != 1 {
		t.Errorf("errors = %v, want one error for rota.jpg", res.Errors)
	}
	if fileExists(filepath.Join(uploads, "grande.jpg")) {
		t.Error("source jpg should be removed after conversion")
	}
	info, err := decodeImageFile(filepath.Join(uploads, "grande.webp"))
	if err != nil {
		t.Fatal(err)
	}
	if b := info.Bounds(); b.Dx() > maxImageSide || b.Dy() > maxImageSide {
		t.Errorf("optimized size = %dx%d, exceeds %d", b.Dx(), b.Dy(), maxImageSide)
	}
	if err := store.applyUploadRenames(res.Renames); err != nil {
		t.Fatal(err)
	}
	reloaded, err := loadStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Productos[0].Imagen != "/uploads/grande.webp" {
		t.Errorf("product image = %q", reloaded.Productos[0].Imagen)
	}
	if reloaded.Drops[0].Portada != "/uploads/grande.webp" {
		t.Errorf("drop portada = %q", reloaded.Drops[0].Portada)
	}
	if reloaded.Config.Hero.Imagen != "/uploads/grande.webp" {
		t.Errorf("hero image = %q", reloaded.Config.Hero.Imagen)
	}
	if reloaded.Config.Nosotros.Imagen != "/uploads/chica.webp" {
		t.Errorf("nosotros image = %q", reloaded.Config.Nosotros.Imagen)
	}

	before, _ := os.ReadFile(filepath.Join(uploads, "grande.webp"))
	again := optimizeUploads(root)
	if again.Optimized != 0 || len(again.Renames) != 0 {
		t.Errorf("second run = %+v, want no changes", again)
	}
	after, _ := os.ReadFile(filepath.Join(uploads, "grande.webp"))
	if !bytes.Equal(before, after) {
		t.Error("optimized webp changed on second run")
	}
}

func TestOptimizeUploadsAvoidsNameCollision(t *testing.T) {
	root := t.TempDir()
	uploads := filepath.Join(root, "web", "public", "uploads")
	if err := os.MkdirAll(uploads, 0755); err != nil {
		t.Fatal(err)
	}
	writeTestJPEG(t, filepath.Join(uploads, "foto.jpg"), 1800, 1200)
	writeTestWebP(t, filepath.Join(uploads, "foto.webp"), 100, 80)
	existing, _ := os.ReadFile(filepath.Join(uploads, "foto.webp"))

	res := optimizeUploads(root)
	if res.Renames["foto.jpg"] != "foto-2.webp" {
		t.Fatalf("renames = %v, want foto.jpg -> foto-2.webp", res.Renames)
	}
	if _, err := os.Stat(filepath.Join(uploads, "foto-2.webp")); err != nil {
		t.Fatalf("collision target missing: %v", err)
	}
	kept, _ := os.ReadFile(filepath.Join(uploads, "foto.webp"))
	if !bytes.Equal(existing, kept) {
		t.Error("existing webp should not be overwritten")
	}
}
