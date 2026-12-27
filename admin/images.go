package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
	vpxwebp "github.com/gen2brain/vpx/webp"
)

const (
	maxImageSide   = 1600
	webpQuality    = 80
	maxImagePixels = 40_000_000
	// WebP files under this size and inside maxImageSide are treated as already optimized.
	webpSkipSize = 300 << 10
)

type optimizeResult struct {
	Optimized int
	Skipped   int
	Saved     int64
	Renames   map[string]string // old upload filename -> new upload filename
	Errors    []string
}

func isUploadExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	}
	return false
}

func decodeImageFile(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, errors.New("formato no soportado o archivo dañado")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxImagePixels {
		return nil, errors.New("la imagen es demasiado grande")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	return imaging.Decode(f, imaging.AutoOrientation(true))
}

// encodeWebP fixes orientation, caps the largest side and returns WebP bytes.
func encodeWebP(img image.Image) ([]byte, error) {
	if b := img.Bounds(); b.Dx() > maxImageSide || b.Dy() > maxImageSide {
		img = imaging.Fit(img, maxImageSide, maxImageSide, imaging.Lanczos)
	}
	var buf bytes.Buffer
	if err := vpxwebp.Encode(&buf, img, vpxwebp.EncodeOptions{Quality: webpQuality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeImageFile(path string) ([]byte, error) {
	img, err := decodeImageFile(path)
	if err != nil {
		return nil, err
	}
	return encodeWebP(img)
}

func nextUploadName(candidate string, names map[string]bool) string {
	if !names[candidate] {
		return candidate
	}
	ext := filepath.Ext(candidate)
	base := strings.TrimSuffix(candidate, ext)
	for n := 2; ; n++ {
		name := fmt.Sprintf("%s-%d%s", base, n, ext)
		if !names[name] {
			return name
		}
	}
}

// optimizeUploads converts and compresses images in web/public/uploads without
// touching JSON references; see applyUploadRenames for that.
func optimizeUploads(root string) optimizeResult {
	res := optimizeResult{Renames: map[string]string{}}
	dir := uploadsDir(root)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !os.IsNotExist(err) {
			res.Errors = append(res.Errors, err.Error())
		}
		return res
	}
	names := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() {
			names[e.Name()] = true
		}
	}
	for _, e := range entries {
		if e.IsDir() || !isUploadExt(filepath.Ext(e.Name())) {
			continue
		}
		srcPath := filepath.Join(dir, e.Name())
		info, err := e.Info()
		if err != nil {
			res.Errors = append(res.Errors, e.Name()+": "+err.Error())
			continue
		}
		img, err := decodeImageFile(srcPath)
		if err != nil {
			res.Errors = append(res.Errors, e.Name()+": "+err.Error())
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		bounds := img.Bounds()
		needsResize := bounds.Dx() > maxImageSide || bounds.Dy() > maxImageSide
		if ext == ".webp" && !needsResize && info.Size() <= webpSkipSize {
			res.Skipped++
			continue
		}
		out, err := encodeWebP(img)
		if err != nil {
			res.Errors = append(res.Errors, e.Name()+": "+err.Error())
			continue
		}
		outSize := int64(len(out))
		// Re-encoding WebP only pays off for clearly unoptimized files, so a
		// second click does not keep degrading the same image.
		if ext == ".webp" && !needsResize && outSize >= info.Size()*7/10 {
			res.Skipped++
			continue
		}
		if outSize >= info.Size() {
			res.Skipped++
			continue
		}
		targetName := e.Name()
		if ext != ".webp" {
			base := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			targetName = nextUploadName(base+".webp", names)
		}
		if err := writeFileAtomic(filepath.Join(dir, targetName), out); err != nil {
			res.Errors = append(res.Errors, e.Name()+": "+err.Error())
			continue
		}
		if targetName != e.Name() {
			if err := os.Remove(srcPath); err != nil {
				res.Errors = append(res.Errors, e.Name()+": no se pudo borrar el original: "+err.Error())
				continue
			}
			delete(names, e.Name())
			names[targetName] = true
			res.Renames[e.Name()] = targetName
		}
		res.Optimized++
		res.Saved += info.Size() - outSize
	}
	return res
}

// applyUploadRenames updates JSON references in the store after files change
// name and persists only the data files that were affected.
func (s *Store) applyUploadRenames(renames map[string]string) error {
	if len(renames) == 0 {
		return nil
	}
	repl := func(webPath string) string {
		if !strings.HasPrefix(webPath, "/uploads/") {
			return webPath
		}
		if name, ok := renames[strings.TrimPrefix(webPath, "/uploads/")]; ok {
			return "/uploads/" + name
		}
		return webPath
	}
	changed := map[string]bool{}
	for i := range s.Productos {
		if next := repl(s.Productos[i].Imagen); next != s.Productos[i].Imagen {
			s.Productos[i].Imagen = next
			changed["productos.json"] = true
		}
	}
	for i := range s.Drops {
		if next := repl(s.Drops[i].Portada); next != s.Drops[i].Portada {
			s.Drops[i].Portada = next
			changed["drops.json"] = true
		}
	}
	if next := repl(s.Config.Hero.Imagen); next != s.Config.Hero.Imagen {
		s.Config.Hero.Imagen = next
		changed["config.json"] = true
	}
	if next := repl(s.Config.Nosotros.Imagen); next != s.Config.Nosotros.Imagen {
		s.Config.Nosotros.Imagen = next
		changed["config.json"] = true
	}
	savers := map[string]func() error{
		"productos.json": s.saveProductos,
		"drops.json":     s.saveDrops,
		"config.json":    s.saveConfig,
	}
	for name := range changed {
		if err := savers[name](); err != nil {
			return err
		}
	}
	return nil
}

func formatBytes(n int64) string {
	if n >= 1<<20 {
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%.0f KB", float64(n)/1024)
}
