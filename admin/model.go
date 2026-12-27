package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type stringList []string

type Producto struct {
	ID          string     `json:"id"`
	Nombre      string     `json:"nombre"`
	Precio      int        `json:"precio"`
	Categoria   string     `json:"categoria"`
	Talles      stringList `json:"talles"`
	Imagen      string     `json:"imagen"`
	Descripcion string     `json:"descripcion"`
}

type Drop struct {
	ID        string     `json:"id"`
	Nombre    string     `json:"nombre"`
	Tagline   string     `json:"tagline"`
	Fecha     string     `json:"fecha"`
	Destacado bool       `json:"destacado"`
	Portada   string     `json:"portada"`
	Productos stringList `json:"productos"`
}

type Config struct {
	Hero struct {
		Imagen string `json:"imagen"`
	} `json:"hero"`
	Nosotros struct {
		Imagen string `json:"imagen"`
	} `json:"nosotros"`
}

type Store struct {
	Root      string
	Productos []Producto
	Drops     []Drop
	Config    Config
}

func findRepoRoot() (string, error) {
	var starts []string
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	for _, start := range starts {
		dir := start
		for i := 0; i < 6; i++ {
			if fileExists(filepath.Join(dir, "web", "src", "data", "productos.json")) &&
				fileExists(filepath.Join(dir, "web", "src", "data", "drops.json")) {
				return dir, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", errors.New("no se encontró la carpeta del proyecto (web/src/data/productos.json). Ejecutá el programa desde la raíz del repo o pasá la ruta como argumento.")
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (s *Store) dataPath(name string) string {
	return filepath.Join(s.Root, "web", "src", "data", name)
}

func loadStore(root string) (*Store, error) {
	s := &Store{Root: root}
	for _, item := range []struct {
		name string
		dst  any
	}{
		{"productos.json", &s.Productos},
		{"drops.json", &s.Drops},
		{"config.json", &s.Config},
	} {
		data, err := os.ReadFile(s.dataPath(item.name))
		if err != nil {
			return nil, fmt.Errorf("no se pudo leer %s: %w", item.name, err)
		}
		if err := json.Unmarshal(data, item.dst); err != nil {
			return nil, fmt.Errorf("%s no es un JSON válido: %w", item.name, err)
		}
	}
	for i := range s.Productos {
		if s.Productos[i].Talles == nil {
			s.Productos[i].Talles = stringList{}
		}
	}
	for i := range s.Drops {
		if s.Drops[i].Productos == nil {
			s.Drops[i].Productos = stringList{}
		}
	}
	return s, nil
}

// writeJSON writes already formatted JSON atomically, keeping the repo's hand-written style.
func writeJSON(path string, data []byte) error {
	return writeFileAtomic(path, data)
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func jsonString(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimRight(buf.String(), "\n")
}

func jsonStringList(list []string) string {
	parts := make([]string, len(list))
	for i, v := range list {
		parts[i] = jsonString(v)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func marshalProductos(productos []Producto) []byte {
	if len(productos) == 0 {
		return []byte("[]")
	}
	var b strings.Builder
	b.WriteString("[\n")
	for i, p := range productos {
		b.WriteString("  {\n")
		b.WriteString("    \"id\": " + jsonString(p.ID) + ",\n")
		b.WriteString("    \"nombre\": " + jsonString(p.Nombre) + ",\n")
		fmt.Fprintf(&b, "    \"precio\": %d,\n", p.Precio)
		b.WriteString("    \"categoria\": " + jsonString(p.Categoria) + ",\n")
		b.WriteString("    \"talles\": " + jsonStringList(p.Talles) + ",\n")
		b.WriteString("    \"imagen\": " + jsonString(p.Imagen) + ",\n")
		b.WriteString("    \"descripcion\": " + jsonString(p.Descripcion) + "\n")
		b.WriteString("  }")
		if i < len(productos)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("]")
	return []byte(b.String())
}

func marshalDrops(drops []Drop) []byte {
	if len(drops) == 0 {
		return []byte("[]")
	}
	var b strings.Builder
	b.WriteString("[\n")
	for i, d := range drops {
		b.WriteString("  {\n")
		b.WriteString("    \"id\": " + jsonString(d.ID) + ",\n")
		b.WriteString("    \"nombre\": " + jsonString(d.Nombre) + ",\n")
		b.WriteString("    \"tagline\": " + jsonString(d.Tagline) + ",\n")
		b.WriteString("    \"fecha\": " + jsonString(d.Fecha) + ",\n")
		fmt.Fprintf(&b, "    \"destacado\": %t,\n", d.Destacado)
		b.WriteString("    \"portada\": " + jsonString(d.Portada) + ",\n")
		b.WriteString("    \"productos\": " + jsonStringList(d.Productos) + "\n")
		b.WriteString("  }")
		if i < len(drops)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("]")
	return []byte(b.String())
}

func marshalConfig(c Config) []byte {
	return []byte("{\n  \"hero\": {\n    \"imagen\": " + jsonString(c.Hero.Imagen) + "\n  },\n  \"nosotros\": {\n    \"imagen\": " + jsonString(c.Nosotros.Imagen) + "\n  }\n}")
}

func (s *Store) saveProductos() error {
	if s.Productos == nil {
		s.Productos = []Producto{}
	}
	return writeJSON(s.dataPath("productos.json"), marshalProductos(s.Productos))
}

func (s *Store) saveDrops() error {
	if s.Drops == nil {
		s.Drops = []Drop{}
	}
	for i := range s.Drops {
		if s.Drops[i].Productos == nil {
			s.Drops[i].Productos = stringList{}
		}
	}
	return writeJSON(s.dataPath("drops.json"), marshalDrops(s.Drops))
}

func (s *Store) saveConfig() error {
	return writeJSON(s.dataPath("config.json"), marshalConfig(s.Config))
}

func (s *Store) Producto(id string) *Producto {
	for i := range s.Productos {
		if s.Productos[i].ID == id {
			return &s.Productos[i]
		}
	}
	return nil
}

func (s *Store) Drop(id string) *Drop {
	for i := range s.Drops {
		if s.Drops[i].ID == id {
			return &s.Drops[i]
		}
	}
	return nil
}

func (s *Store) Categorias() []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range s.Productos {
		if !seen[p.Categoria] {
			seen[p.Categoria] = true
			out = append(out, p.Categoria)
		}
	}
	return out
}

func (s *Store) productIDs() map[string]bool {
	ids := map[string]bool{}
	for _, p := range s.Productos {
		ids[p.ID] = true
	}
	return ids
}

func (s *Store) dropIDs() map[string]bool {
	ids := map[string]bool{}
	for _, d := range s.Drops {
		ids[d.ID] = true
	}
	return ids
}

func (s *Store) addProducto(p Producto) {
	for i := range s.Productos {
		if s.Productos[i].ID == p.ID {
			s.Productos[i] = p
			return
		}
	}
	s.Productos = append(s.Productos, p)
}

func (s *Store) addDrop(d Drop) {
	for i := range s.Drops {
		if s.Drops[i].ID == d.ID {
			if d.Destacado {
				for j := range s.Drops {
					if j != i {
						s.Drops[j].Destacado = false
					}
				}
			}
			s.Drops[i] = d
			return
		}
	}
	if d.Destacado {
		for i := range s.Drops {
			s.Drops[i].Destacado = false
		}
	}
	s.Drops = append(s.Drops, d)
}

// DeleteProducto removes the product and any reference to it from drops.
func (s *Store) DeleteProducto(id string) {
	out := s.Productos[:0]
	for _, p := range s.Productos {
		if p.ID != id {
			out = append(out, p)
		}
	}
	s.Productos = out
	for i := range s.Drops {
		list := s.Drops[i].Productos[:0]
		for _, pid := range s.Drops[i].Productos {
			if pid != id {
				list = append(list, pid)
			}
		}
		s.Drops[i].Productos = list
	}
}

func (s *Store) DeleteDrop(id string) {
	out := s.Drops[:0]
	for _, d := range s.Drops {
		if d.ID != id {
			out = append(out, d)
		}
	}
	s.Drops = out
}

func (s *Store) DropsWithProduct(id string) []string {
	var names []string
	for _, d := range s.Drops {
		for _, pid := range d.Productos {
			if pid == id {
				names = append(names, d.Nombre)
				break
			}
		}
	}
	return names
}

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "ä", "a", "â", "a",
	"é", "e", "è", "e", "ë", "e", "ê", "e",
	"í", "i", "ì", "i", "ï", "i", "î", "i",
	"ó", "o", "ò", "o", "ö", "o", "ô", "o",
	"ú", "u", "ù", "u", "ü", "u", "û", "u",
	"ñ", "n", "ç", "c",
)

func normalizeText(s string) string {
	return accentReplacer.Replace(strings.ToLower(strings.TrimSpace(s)))
}

func slugify(s string) string {
	s = normalizeText(s)
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case !prevDash && b.Len() > 0:
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func uniqueID(base string, taken map[string]bool) string {
	if base == "" {
		base = "item"
	}
	if !taken[base] {
		return base
	}
	for n := 2; ; n++ {
		candidate := base + "-" + strconv.Itoa(n)
		if !taken[candidate] {
			return candidate
		}
	}
}

func parseTalles(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || unicode.IsSpace(r)
	})
	return dedupeTalles(fields)
}

// dedupeTalles trims entries and drops empty or case-duplicated sizes, keeping order.
func dedupeTalles(list []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range list {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		key := normalizeText(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
	}
	return out
}

func validateFecha(fecha string) error {
	if _, err := time.Parse("2006-01-02", fecha); err != nil {
		return errors.New("Fecha inválida: usá el formato AAAA-MM-DD (ej: 2026-01-15).")
	}
	return nil
}

func validateProducto(p Producto) error {
	if strings.TrimSpace(p.Nombre) == "" {
		return errors.New("El nombre no puede estar vacío.")
	}
	if p.Precio < 0 {
		return errors.New("El precio no puede ser negativo.")
	}
	if strings.TrimSpace(p.Categoria) == "" {
		return errors.New("La categoría no puede estar vacía.")
	}
	if len(p.Talles) == 0 {
		return errors.New("Cargá al menos un talle.")
	}
	return nil
}

func validateDrop(d Drop, productos map[string]bool) error {
	if strings.TrimSpace(d.Nombre) == "" {
		return errors.New("El nombre del drop no puede estar vacío.")
	}
	if strings.TrimSpace(d.Tagline) == "" {
		return errors.New("La tagline no puede estar vacía.")
	}
	if err := validateFecha(d.Fecha); err != nil {
		return err
	}
	if len(d.Productos) == 0 {
		return errors.New("Agregá al menos un producto al drop.")
	}
	seen := map[string]bool{}
	for _, id := range d.Productos {
		if !productos[id] {
			return fmt.Errorf("El producto %q ya no existe en el catálogo.", id)
		}
		if seen[id] {
			return fmt.Errorf("El producto %q está repetido en el drop.", id)
		}
		seen[id] = true
	}
	return nil
}

func uploadsDir(root string) string {
	return filepath.Join(root, "web", "public", "uploads")
}

// imageAbs maps a "/uploads/name" web path to a local file path, rejecting traversal.
func imageAbs(root, webPath string) string {
	if !strings.HasPrefix(webPath, "/uploads/") {
		return ""
	}
	name := strings.TrimPrefix(webPath, "/uploads/")
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return ""
	}
	return filepath.Join(uploadsDir(root), name)
}

func imageExists(root, webPath string) bool {
	abs := imageAbs(root, webPath)
	return abs != "" && fileExists(abs)
}

func listUploads(root string) []string {
	entries, err := os.ReadDir(uploadsDir(root))
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".jpg", ".jpeg", ".png", ".webp":
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// copyImage encodes src as optimized WebP in web/public/uploads using baseName as slug.
func copyImage(root, src, baseName string) (string, error) {
	if !isUploadExt(filepath.Ext(src)) {
		return "", errors.New("Formato no soportado. Usá JPG, PNG o WEBP.")
	}
	info, err := os.Stat(src)
	if err != nil || info.IsDir() {
		return "", errors.New("No se encontró el archivo elegido.")
	}
	if info.Size() > 20<<20 {
		return "", errors.New("La imagen supera los 20 MB.")
	}
	data, err := encodeImageFile(src)
	if err != nil {
		return "", errors.New("No se pudo procesar la imagen: " + err.Error())
	}
	dir := uploadsDir(root)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	base := slugify(baseName)
	if base == "" {
		base = "imagen"
	}
	name := base + ".webp"
	for n := 2; ; n++ {
		if _, err := os.Stat(filepath.Join(dir, name)); os.IsNotExist(err) {
			break
		}
		name = base + "-" + strconv.Itoa(n) + ".webp"
	}
	if err := writeFileAtomic(filepath.Join(dir, name), data); err != nil {
		return "", err
	}
	return "/uploads/" + name, nil
}

func formatPrecio(v int) string {
	s := strconv.Itoa(v)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := "$" + strings.Join(parts, ".")
	if neg {
		return "-" + out
	}
	return out
}

var meses = [...]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}

func formatFecha(fecha string) string {
	t, err := time.Parse("2006-01-02", fecha)
	if err != nil {
		return fecha
	}
	return fmt.Sprintf("%d de %s de %d", t.Day(), meses[t.Month()-1], t.Year())
}
