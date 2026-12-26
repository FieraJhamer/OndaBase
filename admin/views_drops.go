package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/lxn/walk"
)

type dropDraft struct {
	ID          string
	Nombre      string
	Tagline     string
	Fecha       string
	Destacado   bool
	Portada     string
	PendingFile string
	Productos   []string
	Sel         int
	Search      string
	Err         string
}

func newDropDraft(d *Drop) *dropDraft {
	if d == nil {
		return &dropDraft{Fecha: time.Now().Format("2006-01-02"), Sel: -1}
	}
	return &dropDraft{
		ID:        d.ID,
		Nombre:    d.Nombre,
		Tagline:   d.Tagline,
		Fecha:     d.Fecha,
		Destacado: d.Destacado,
		Portada:   d.Portada,
		Productos: append([]string(nil), d.Productos...),
		Sel:       -1,
	}
}

func (d *dropDraft) hasProducto(id string) bool {
	for _, p := range d.Productos {
		if p == id {
			return true
		}
	}
	return false
}

func (a *App) showDrops() {
	a.setActive("drops")
	p := a.beginPage()
	defer a.finishPage()

	top := a.composite(p)
	hbox(p, top, walk.Margins{}, 12)
	a.title(top, "Drops")
	count := fmt.Sprintf("%d DROPS", len(a.store.Drops))
	a.fixedLabel(top, count, a.th.smallBold, colMuted, 42, walk.TextRight)
	a.button(top, "Nuevo drop", btnPrimary, 0, 38, func() {
		a.notice = ""
		a.showDropForm(newDropDraft(nil))
	})

	sv := a.scrollView(p, 12)
	if len(a.store.Drops) == 0 {
		a.hint(sv, "Todavía no hay drops. Creá el primero con «Nuevo drop».", 40)
	}
	for i := range a.store.Drops {
		a.dropRow(sv, a.store.Drops[i])
	}

	a.pageFooter(p)
}

func (a *App) dropImage(d Drop) string {
	if d.Portada != "" {
		return d.Portada
	}
	for _, pid := range d.Productos {
		if prod := a.store.Producto(pid); prod != nil {
			return prod.Imagen
		}
	}
	return ""
}

func (a *App) dropRow(parent walk.Container, drop Drop) *box {
	var b *box
	b = a.newBox(parent, 0, 92, true, func(c *walk.Canvas, r walk.Rectangle) {
		_ = a.th.fill(c, r, colBgAlt)
		border := colBorder
		if b.hover {
			border = colPrimary
		}
		a.th.border(c, r, border)

		imgR := walk.Rectangle{X: r.X + 12, Y: r.Y + 15, Width: 48, Height: 62}
		_ = a.th.fill(c, imgR, colBorder)
		a.drawImageFit(c, imgR, a.bitmap(a.absImage(a.dropImage(drop))))

		rightW := 150
		textW := r.Width - 74 - rightW - 12
		a.th.text(c, strings.ToUpper(drop.Nombre), a.th.displayMid, colText,
			walk.Rectangle{X: r.X + 74, Y: r.Y + 11, Width: textW, Height: 26},
			walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
		a.th.text(c, strings.ToUpper(formatFecha(drop.Fecha)), a.th.smallBold, colPrimary,
			walk.Rectangle{X: r.X + 74, Y: r.Y + 37, Width: textW, Height: 17},
			walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
		a.th.text(c, drop.Tagline, a.th.small, colMuted,
			walk.Rectangle{X: r.X + 74, Y: r.Y + 55, Width: textW, Height: 22},
			walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)

		piezas := fmt.Sprintf("%d %s", len(drop.Productos), "PIEZAS")
		if len(drop.Productos) == 1 {
			piezas = "1 PIEZA"
		}
		a.th.text(c, piezas, a.th.smallBold, colMuted,
			walk.Rectangle{X: r.X + r.Width - rightW - 26, Y: r.Y + 12, Width: rightW, Height: 20},
			walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
		if drop.Destacado {
			bw := textWidth(a.th.tinyBold, "ÚLTIMO DROP") + 20
			br := walk.Rectangle{X: r.X + r.Width - 26 - bw, Y: r.Y + 36, Width: bw, Height: 22}
			_ = a.th.fill(c, br, colPrimary)
			a.th.text(c, "ÚLTIMO DROP", a.th.tinyBold, colBg, br, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine)
		}
		a.th.text(c, "CLICK PARA EDITAR", a.th.tiny, colMuted,
			walk.Rectangle{X: r.X + r.Width - rightW - 26, Y: r.Y + 62, Width: rightW, Height: 18},
			walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
	})
	b.onClick = func() {
		if ptr := a.store.Drop(drop.ID); ptr != nil {
			a.notice = ""
			a.showDropForm(newDropDraft(ptr))
		}
	}
	return b
}

func (a *App) showDropForm(d *dropDraft) {
	a.setActive("drops")
	p := a.beginPage()
	defer a.finishPage()

	top := a.composite(p)
	hbox(p, top, walk.Margins{}, 12)
	a.button(top, "Volver", btnOutline, 0, 34, func() { a.showDrops() })
	if d.ID == "" {
		a.title(top, "Nuevo drop")
	} else {
		a.title(top, "Editar drop")
	}

	if d.Err != "" {
		a.errorLabel(p, d.Err)
	}

	row1 := a.composite(p)
	hbox(p, row1, walk.Margins{}, 16)

	nameCol := a.composite(row1)
	vbox(row1, nameCol, walk.Margins{}, 6)
	a.fieldLabel(nameCol, "Nombre")
	a.lineEdit(nameCol, d.Nombre, "Ej: Olas Negras", func(v string) { d.Nombre = v })

	fechaCol := a.composite(row1)
	vbox(row1, fechaCol, walk.Margins{}, 6)
	_ = fechaCol.SetMinMaxSize(walk.Size{Width: 170}, walk.Size{Width: 170})
	a.fieldLabel(fechaCol, "Fecha (AAAA-MM-DD)")
	a.lineEdit(fechaCol, d.Fecha, "2026-01-15", func(v string) { d.Fecha = v })

	destCol := a.composite(row1)
	vbox(row1, destCol, walk.Margins{}, 6)
	_ = destCol.SetMinMaxSize(walk.Size{Width: 160}, walk.Size{Width: 160})
	a.fieldLabel(destCol, "Último drop")
	a.toggle(destCol, "Destacado", 160, func() bool { return d.Destacado }, func() {
		d.Destacado = !d.Destacado
	})

	tagCol := a.composite(p)
	vbox(p, tagCol, walk.Margins{}, 6)
	a.fieldLabel(tagCol, "Tagline")
	a.lineEdit(tagCol, d.Tagline, "Frase corta que describe el drop", func(v string) { d.Tagline = v })

	portRow := a.composite(p)
	hbox(p, portRow, walk.Margins{}, 12)
	portadaPath := func() string {
		if d.PendingFile != "" {
			return d.PendingFile
		}
		return a.absImage(d.Portada)
	}
	a.previewBox(portRow, 52, 60, portadaPath, "—")
	portText := a.composite(portRow)
	vbox(portRow, portText, walk.Margins{}, 2)
	a.fieldLabel(portText, "Portada")
	pText := d.Portada
	if d.PendingFile != "" {
		pText = "Archivo nuevo: " + filepath.Base(d.PendingFile) + " (se copia al guardar)"
	}
	if pText == "" {
		pText = "Sin portada: se usa la imagen del primer producto del drop."
	}
	a.hint(portText, pText, 34)
	a.button(portRow, "Elegir archivo...", btnOutline, 0, 34, func() {
		if file, ok := a.pickImageFile(); ok {
			d.PendingFile = file
			d.Err = ""
			a.showDropForm(d)
		}
	})
	a.button(portRow, "Usar existente", btnOutline, 0, 34, func() {
		a.showImagePicker(func(ch imageChoice) {
			if ch.File != "" {
				d.PendingFile = ch.File
			} else {
				d.Portada = ch.Path
				d.PendingFile = ""
			}
			d.Err = ""
			a.showDropForm(d)
		}, func() { a.showDropForm(d) })
	})
	if d.Portada != "" || d.PendingFile != "" {
		a.button(portRow, "Quitar", btnOutline, 0, 34, func() {
			d.Portada = ""
			d.PendingFile = ""
			a.showDropForm(d)
		})
	}

	section := a.composite(p)
	vbox(p, section, walk.Margins{}, 4)
	a.fieldLabel(section, fmt.Sprintf("Productos del drop (%d) · click en el producto y luego en Agregar", len(d.Productos)))

	lists := a.composite(section)
	hbox(section, lists, walk.Margins{}, 24)

	left := a.composite(lists)
	vbox(lists, left, walk.Margins{}, 4)
	a.fixedLabel(left, "CATÁLOGO DISPONIBLE", a.th.smallBold, colMuted, 18, walk.TextLeft)
	var applyFilter func()
	armedID := ""
	var disarm func()
	a.lineEdit(left, d.Search, "Buscar producto por nombre o ID...", func(v string) {
		d.Search = v
		if armedID != "" && disarm != nil {
			armedID = ""
			disarm()
			disarm = nil
		}
		if applyFilter != nil {
			applyFilter()
		}
	})
	leftSV := a.scrollView(left, 8)
	var available []Producto
	var rows []*box
	for i := range a.store.Productos {
		prod := a.store.Productos[i]
		if d.hasProducto(prod.ID) {
			continue
		}
		available = append(available, prod)
		var row *box
		row = a.productAddRow(leftSV, prod,
			func() bool { return armedID == prod.ID },
			func() {
				prev := disarm
				armedID = prod.ID
				disarm = func() { _ = row.Invalidate() }
				if prev != nil {
					prev()
				}
				_ = row.Invalidate()
			},
			func() {
				d.Productos = append(d.Productos, prod.ID)
				d.Sel = -1
				a.showDropForm(d)
			})
		rows = append(rows, row)
	}
	if len(available) == 0 {
		a.hint(leftSV, "Todos los productos ya están en el drop.", 30)
	} else {
		emptyMsg := ""
		emptyHint := a.newBox(leftSV, 0, 30, false, func(c *walk.Canvas, r walk.Rectangle) {
			_ = a.th.fill(c, r, colBg)
			a.th.text(c, emptyMsg, a.th.small, colMuted, r, walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
		})
		emptyHint.SetVisible(false)
		applyFilter = func() {
			shown := 0
			for i, prod := range available {
				match := productMatchesQuery(prod, d.Search)
				rows[i].SetVisible(match)
				if match {
					shown++
				}
			}
			if normalizeText(d.Search) == "" {
				emptyHint.SetVisible(false)
			} else if shown == 0 {
				emptyMsg = fmt.Sprintf("Sin resultados para «%s».", strings.TrimSpace(d.Search))
				emptyHint.SetVisible(true)
				emptyHint.Invalidate()
			} else {
				emptyHint.SetVisible(false)
			}
			scrollToTop(leftSV)
		}
		applyFilter()
	}

	right := a.composite(lists)
	vbox(lists, right, walk.Margins{}, 4)
	rightTop := a.composite(right)
	hbox(right, rightTop, walk.Margins{}, 8)
	title := fmt.Sprintf("EN EL DROP (%d)", len(d.Productos))
	a.fixedLabel(rightTop, title, a.th.smallBold, colMuted, 30, walk.TextLeft)
	walk.NewHSpacer(rightTop)
	a.button(rightTop, "Subir", btnOutline, 74, 30, func() {
		if d.moveSel(-1) {
			a.showDropForm(d)
		}
	})
	a.button(rightTop, "Bajar", btnOutline, 74, 30, func() {
		if d.moveSel(1) {
			a.showDropForm(d)
		}
	})
	a.button(rightTop, "Quitar", btnDanger, 74, 30, func() {
		if d.removeSel() {
			a.showDropForm(d)
		}
	})
	rightSV := a.scrollView(right, 8)
	for i, pid := range d.Productos {
		prod := a.store.Producto(pid)
		if prod == nil {
			continue
		}
		idx := i
		a.productPickRow(rightSV, *prod, i, i == d.Sel, func() {
			d.Sel = idx
			a.showDropForm(d)
		})
	}
	if len(d.Productos) == 0 {
		a.hint(rightSV, "Elegí productos del catálogo de la izquierda.", 30)
	}

	btns := a.composite(p)
	hbox(p, btns, walk.Margins{VNear: 2}, 10)
	a.button(btns, "Guardar", btnPrimary, 0, 40, func() { a.saveDropForm(d) })
	a.button(btns, "Cancelar", btnOutline, 0, 40, func() { a.showDrops() })
	walk.NewHSpacer(btns)
	if d.ID != "" {
		a.button(btns, "Eliminar", btnDanger, 0, 40, func() { a.confirmDeleteDrop(d) })
	}
}

func (d *dropDraft) moveSel(delta int) bool {
	if d.Sel < 0 || d.Sel >= len(d.Productos) {
		return false
	}
	j := d.Sel + delta
	if j < 0 || j >= len(d.Productos) {
		return false
	}
	d.Productos[d.Sel], d.Productos[j] = d.Productos[j], d.Productos[d.Sel]
	d.Sel = j
	return true
}

func (d *dropDraft) removeSel() bool {
	if d.Sel < 0 || d.Sel >= len(d.Productos) {
		return false
	}
	d.Productos = append(d.Productos[:d.Sel], d.Productos[d.Sel+1:]...)
	d.Sel = -1
	return true
}

func productMatchesQuery(prod Producto, query string) bool {
	haystack := normalizeText(prod.Nombre + " " + prod.ID + " " + prod.Categoria)
	for _, token := range strings.Fields(normalizeText(query)) {
		if !strings.Contains(haystack, token) {
			return false
		}
	}
	return true
}

// productPickRow draws a compact row for the drop's product picker. idx < 0 hides the order number.
func (a *App) productPickRow(parent walk.Container, prod Producto, idx int, selected bool, onClick func()) *box {
	var b *box
	b = a.newBox(parent, 0, 40, true, func(c *walk.Canvas, r walk.Rectangle) {
		bg := colBgAlt
		border := colBorder
		if selected {
			bg = colSecondary
			border = colPrimary
		} else if b.hover {
			border = colPrimary
		}
		_ = a.th.fill(c, r, bg)
		a.th.border(c, r, border)

		x := r.X + 12
		if idx >= 0 {
			a.th.text(c, fmt.Sprintf("%02d", idx+1), a.th.smallBold, colPrimary,
				walk.Rectangle{X: x, Y: r.Y, Width: 26, Height: r.Height},
				walk.TextLeft|walk.TextVCenter|walk.TextSingleLine)
			x += 30
		}
		priceW := 86
		nameW := r.X + r.Width - 28 - priceW - x
		a.th.text(c, strings.ToUpper(prod.Nombre), a.th.displaySmall, colText,
			walk.Rectangle{X: x, Y: r.Y, Width: nameW, Height: r.Height},
			walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
		a.th.text(c, formatPrecio(prod.Precio), a.th.small, colMuted,
			walk.Rectangle{X: r.X + r.Width - 28 - priceW, Y: r.Y, Width: priceW, Height: r.Height},
			walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
	})
	b.onClick = onClick
	return b
}

const addButtonWidth = 92

func addButtonRect(r walk.Rectangle) walk.Rectangle {
	return walk.Rectangle{X: r.X + r.Width - 10 - addButtonWidth, Y: r.Y + (r.Height-30)/2, Width: addButtonWidth, Height: 30}
}

func pointInRect(x, y int, r walk.Rectangle) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

// productAddRow arms on the first click and adds only when the Agregar button is clicked.
func (a *App) productAddRow(parent walk.Container, prod Producto, armed func() bool, onArm, onAdd func()) *box {
	var b *box
	b = a.newBox(parent, 0, 40, true, func(c *walk.Canvas, r walk.Rectangle) {
		isArmed := armed()
		bg, border := colBgAlt, colBorder
		if isArmed {
			bg, border = colSecondary, colPrimary
		} else if b.hover {
			border = colPrimary
		}
		_ = a.th.fill(c, r, bg)
		a.th.border(c, r, border)

		x := r.X + 12
		priceW := 86
		if isArmed {
			br := addButtonRect(r)
			nameW := br.X - 10 - priceW - x
			a.th.text(c, strings.ToUpper(prod.Nombre), a.th.displaySmall, colText,
				walk.Rectangle{X: x, Y: r.Y, Width: nameW, Height: r.Height},
				walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
			a.th.text(c, formatPrecio(prod.Precio), a.th.small, colMuted,
				walk.Rectangle{X: br.X - 10 - priceW, Y: r.Y, Width: priceW, Height: r.Height},
				walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
			btnBg := colPrimary
			if b.hover && pointInRect(b.mouseX, b.mouseY, br) && !b.pressed {
				btnBg = colHover
			}
			_ = a.th.fill(c, br, btnBg)
			a.th.text(c, "AGREGAR", a.th.smallBold, colBg, br, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine)
			return
		}
		nameW := r.X + r.Width - 28 - priceW - x
		a.th.text(c, strings.ToUpper(prod.Nombre), a.th.displaySmall, colText,
			walk.Rectangle{X: x, Y: r.Y, Width: nameW, Height: r.Height},
			walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
		a.th.text(c, formatPrecio(prod.Precio), a.th.small, colMuted,
			walk.Rectangle{X: r.X + r.Width - 28 - priceW, Y: r.Y, Width: priceW, Height: r.Height},
			walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
	})
	b.onClick = func() {
		if armed() {
			onAdd()
		} else {
			onArm()
		}
	}
	b.onClickAt = func(x, y int) {
		if !armed() {
			onArm()
			return
		}
		if pointInRect(x, y, addButtonRect(b.ClientBounds())) {
			onAdd()
		}
	}
	return b
}

func (a *App) saveDropForm(d *dropDraft) {
	fail := func(msg string) {
		d.Err = msg
		a.showDropForm(d)
	}

	nombre := strings.TrimSpace(d.Nombre)
	tagline := strings.TrimSpace(d.Tagline)
	fecha := strings.TrimSpace(d.Fecha)

	drop := Drop{
		ID:        d.ID,
		Nombre:    nombre,
		Tagline:   tagline,
		Fecha:     fecha,
		Destacado: d.Destacado,
		Portada:   d.Portada,
		Productos: stringList(append([]string(nil), d.Productos...)),
	}
	if err := validateDrop(drop, a.store.productIDs()); err != nil {
		fail(err.Error())
		return
	}
	if d.PendingFile == "" && drop.Portada != "" && !imageExists(a.root, drop.Portada) {
		fail("La portada " + drop.Portada + " no existe en web/public/uploads. Elegí otra.")
		return
	}
	if drop.ID == "" {
		drop.ID = uniqueID(slugify(nombre), a.store.dropIDs())
	}
	if d.PendingFile != "" {
		web, err := copyImage(a.root, d.PendingFile, drop.ID+"-portada")
		if err != nil {
			fail("No se pudo copiar la portada: " + err.Error())
			return
		}
		drop.Portada = web
		d.Portada = web
		d.PendingFile = ""
	}

	a.store.addDrop(drop)
	if err := a.store.saveDrops(); err != nil {
		d.Err = a.formatError(err)
		a.showDropForm(d)
		return
	}
	a.setNotice("Drop guardado: "+drop.Nombre+". Recordá hacer commit y push para publicarlo.", false)
	a.showDrops()
}

func (a *App) confirmDeleteDrop(d *dropDraft) {
	msg := fmt.Sprintf("¿Eliminar el drop «%s»? Los productos no se eliminan; solo dejan de estar asociados a este drop. Esta acción no se puede deshacer.", d.Nombre)
	a.showConfirm("Eliminar drop", msg, "Eliminar drop", func() {
		a.store.DeleteDrop(d.ID)
		if err := a.store.saveDrops(); err != nil {
			a.setNotice(a.formatError(err), true)
			a.showDrops()
			return
		}
		a.setNotice("Drop eliminado: "+d.Nombre+".", false)
		a.showDrops()
	}, func() {
		a.showDropForm(d)
	})
}
