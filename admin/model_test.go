package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Remera Básica Negra":   "remera-basica-negra",
		"  Buzo Doble Faz Boró": "buzo-doble-faz-boro",
		"Campera / Bomber!!":    "campera-bomber",
		"Ñandú 2026":            "nandu-2026",
		"":                      "",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUniqueID(t *testing.T) {
	taken := map[string]bool{"remera": true, "remera-2": true}
	if got := uniqueID("remera", taken); got != "remera-3" {
		t.Errorf("got %q", got)
	}
	if got := uniqueID("buzo", taken); got != "buzo" {
		t.Errorf("got %q", got)
	}
}

func TestParseTalles(t *testing.T) {
	if got := parseTalles(" S, M, l, S ,, L "); !reflect.DeepEqual(got, []string{"S", "M", "l"}) {
		t.Errorf("got %v", got)
	}
	if got := parseTalles(""); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestFormatPrecio(t *testing.T) {
	cases := map[int]string{8500: "$8.500", 500: "$500", 0: "$0", 1234567: "$1.234.567"}
	for in, want := range cases {
		if got := formatPrecio(in); got != want {
			t.Errorf("formatPrecio(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatFecha(t *testing.T) {
	if got := formatFecha("2026-01-15"); got != "15 de enero de 2026" {
		t.Errorf("got %q", got)
	}
	if got := formatFecha("15/01/2026"); got != "15/01/2026" {
		t.Errorf("got %q", got)
	}
}

func TestValidateDrop(t *testing.T) {
	productos := map[string]bool{"remera": true}
	base := Drop{Nombre: "Drop", Tagline: "x", Fecha: "2026-01-15", Productos: stringList{"remera"}}
	if err := validateDrop(base, productos); err != nil {
		t.Fatalf("valid drop rejected: %v", err)
	}
	bad := base
	bad.Fecha = "2026-02-30"
	if validateDrop(bad, productos) == nil {
		t.Error("expected invalid date error")
	}
	bad = base
	bad.Productos = stringList{"remera", "remera"}
	if validateDrop(bad, productos) == nil {
		t.Error("expected duplicate product error")
	}
	bad = base
	bad.Productos = stringList{"falta"}
	if validateDrop(bad, productos) == nil {
		t.Error("expected missing product error")
	}
}

func TestDeleteProductoCascadesToDrops(t *testing.T) {
	s := &Store{
		Productos: []Producto{{ID: "a"}, {ID: "b"}},
		Drops: []Drop{
			{ID: "d1", Productos: stringList{"a", "b"}},
			{ID: "d2", Productos: stringList{"b"}},
		},
	}
	s.DeleteProducto("a")
	if len(s.Productos) != 1 || s.Productos[0].ID != "b" {
		t.Fatalf("productos = %+v", s.Productos)
	}
	if !reflect.DeepEqual([]string(s.Drops[0].Productos), []string{"b"}) {
		t.Errorf("d1 productos = %v", s.Drops[0].Productos)
	}
	if !reflect.DeepEqual([]string(s.Drops[1].Productos), []string{"b"}) {
		t.Errorf("d2 productos = %v", s.Drops[1].Productos)
	}
}

func TestAddDropKeepsSingleDestacado(t *testing.T) {
	s := &Store{Drops: []Drop{{ID: "d1", Destacado: true}, {ID: "d2"}}}
	s.addDrop(Drop{ID: "d3", Destacado: true})
	if s.Drops[0].Destacado || s.Drops[2].Destacado == false {
		t.Errorf("destacados = %v %v %v", s.Drops[0].Destacado, s.Drops[1].Destacado, s.Drops[2].Destacado)
	}
	s.addDrop(Drop{ID: "d3", Destacado: false})
	if s.Drops[2].Destacado {
		t.Error("updated drop should not stay destacado")
	}
}

func TestStoreRoundTripFormatting(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "web", "src", "data")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		t.Fatal(err)
	}
	productos := `[
  {
    "id": "remera",
    "nombre": "Remera Básica",
    "precio": 8500,
    "categoria": "remeras",
    "talles": ["S", "M"],
    "imagen": "/uploads/remera.jpg",
    "descripcion": "Algodón 100%."
  }
]`
	drops := `[
  {
    "id": "drop",
    "nombre": "Drop",
    "tagline": "Tagline",
    "fecha": "2026-01-15",
    "destacado": true,
    "portada": "/uploads/remera.jpg",
    "productos": ["remera"]
  }
]`
	config := `{
  "hero": {
    "imagen": "/uploads/hero.jpg"
  },
  "nosotros": {
    "imagen": "/uploads/londres.jpg"
  }
}`
	os.WriteFile(filepath.Join(dataDir, "productos.json"), []byte(productos), 0644)
	os.WriteFile(filepath.Join(dataDir, "drops.json"), []byte(drops), 0644)
	os.WriteFile(filepath.Join(dataDir, "config.json"), []byte(config), 0644)

	s, err := loadStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.saveProductos(); err != nil {
		t.Fatal(err)
	}
	if err := s.saveDrops(); err != nil {
		t.Fatal(err)
	}
	if err := s.saveConfig(); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"productos.json": productos, "drops.json": drops, "config.json": config} {
		got, err := os.ReadFile(filepath.Join(dataDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s changed:\n got: %s\nwant: %s", name, got, want)
		}
	}

}

func writeTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: uint8(x + y), A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCopyImage(t *testing.T) {
	root := t.TempDir()
	uploads := filepath.Join(root, "web", "public", "uploads")
	os.MkdirAll(uploads, 0755)
	srcDir := t.TempDir()
	src := filepath.Join(srcDir, "foto.PNG")
	writeTestPNG(t, src, 2000, 1000)

	first, err := copyImage(root, src, "Remera Básica")
	if err != nil {
		t.Fatal(err)
	}
	second, err := copyImage(root, src, "Remera Básica")
	if err != nil {
		t.Fatal(err)
	}
	if first != "/uploads/remera-basica.webp" || second != "/uploads/remera-basica-2.webp" {
		t.Errorf("got %q and %q", first, second)
	}
	if !imageExists(root, first) || !imageExists(root, second) {
		t.Error("copied images should exist")
	}
	if cfg, err := decodeImageFile(imageAbs(root, first)); err != nil {
		t.Fatal(err)
	} else if b := cfg.Bounds(); b.Dx() != maxImageSide || b.Dy() != 800 {
		t.Errorf("resized image = %dx%d, want %dx800", b.Dx(), b.Dy(), maxImageSide)
	}
	if _, err := copyImage(root, src, "Remera Básica"); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(srcDir, "rota.jpg")
	os.WriteFile(bad, []byte("not an image"), 0644)
	if _, err := copyImage(root, bad, "rota"); err == nil {
		t.Error("expected decode error for invalid image")
	}
	if _, err := copyImage(root, filepath.Join(srcDir, "x.exe"), "x"); err == nil {
		t.Error("expected unsupported extension error")
	}
	if imageAbs(root, "/uploads/../config.json") != "" {
		t.Error("expected traversal to be rejected")
	}
}

func TestFindRepoRoot(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "web", "src", "data"), 0755)
	os.MkdirAll(filepath.Join(root, "admin", "sub"), 0755)
	os.WriteFile(filepath.Join(root, "web", "src", "data", "productos.json"), []byte("[]"), 0644)
	os.WriteFile(filepath.Join(root, "web", "src", "data", "drops.json"), []byte("[]"), 0644)
	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(filepath.Join(root, "admin", "sub"))
	got, err := findRepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(filepath.Clean(got), filepath.Clean(root)) {
		t.Errorf("got %q want %q", got, root)
	}
}
