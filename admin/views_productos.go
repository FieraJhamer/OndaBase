package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

type prodDraft struct {
	ID          string
	Nombre      string
	Precio      string
	Categoria   string
	Talles      string
	Descripcion string
	Imagen      string
	PendingFile string
	Err         string
}

func newProdDraft(p *Producto) *prodDraft {
	if p == nil {
		return &prodDraft{}
	}
	return &prodDraft{
		ID:          p.ID,
		Nombre:      p.Nombre,
		Precio:      strconv.Itoa(p.Precio),
		Categoria:   p.Categoria,
		Talles:      strings.Join(p.Talles, ", "),
		Descripcion: p.Descripcion,
		Imagen:      p.Imagen,
	}
}

func (a *App) showProductos() {
	a.setActive("productos")
	p := a.beginPage()
	defer a.finishPage()

	top := a.composite(p)
	hbox(p, top, walk.Margins{}, 12)
	a.title(top, "Productos")
	count := fmt.Sprintf("%d PRODUCTOS", len(a.store.Productos))
	a.fixedLabel(top, count, a.th.smallBold, colMuted, 42, walk.TextRight)
	a.button(top, "Nuevo producto", btnPrimary, 0, 38, func() {
		a.notice = ""
		a.showProductForm(&prodDraft{})
	})

	sv := a.scrollView(p, 12)
	if len(a.store.Productos) == 0 {
		a.hint(sv, "Todavía no hay productos. Creá el primero con «Nuevo producto».", 40)
	}
	for i := range a.store.Productos {
		a.productRow(sv, a.store.Productos[i])
	}

	a.pageFooter(p)
}

func (a *App) productRow(parent walk.Container, prod Producto) *box {
	var b *box
	b = a.newBox(parent, 0, 86, true, func(c *walk.Canvas, r walk.Rectangle) {
		_ = a.th.fill(c, r, colBgAlt)
		border := colBorder
		if b.hover {
			border = colPrimary
		}
		a.th.border(c, r, border)

		imgR := walk.Rectangle{X: r.X + 12, Y: r.Y + 11, Width: 48, Height: 64}
		_ = a.th.fill(c, imgR, colBorder)
		a.drawImageFit(c, imgR, a.bitmap(a.absImage(prod.Imagen)))

		rightW := 150
		textR := walk.Rectangle{X: r.X + 74, Y: r.Y, Width: r.Width - 74 - rightW - 12, Height: r.Height}
		a.th.text(c, strings.ToUpper(prod.Nombre), a.th.displayMid, colText,
			walk.Rectangle{X: textR.X, Y: r.Y + 15, Width: textR.Width, Height: 28},
			walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
		meta := strings.ToUpper(prod.Categoria) + "  ·  " + strings.Join(prod.Talles, " / ")
		a.th.text(c, meta, a.th.small, colMuted,
			walk.Rectangle{X: textR.X, Y: r.Y + 44, Width: textR.Width, Height: 22},
			walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)

		a.th.text(c, formatPrecio(prod.Precio), a.th.bodyBold, colPrimary,
			walk.Rectangle{X: r.X + r.Width - rightW - 26, Y: r.Y + 15, Width: rightW, Height: 28},
			walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
		a.th.text(c, "CLICK PARA EDITAR", a.th.tiny, colMuted,
			walk.Rectangle{X: r.X + r.Width - rightW - 26, Y: r.Y + 44, Width: rightW, Height: 20},
			walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
	})
	b.onClick = func() {
		if prodPtr := a.store.Producto(prod.ID); prodPtr != nil {
			a.notice = ""
			a.showProductForm(newProdDraft(prodPtr))
		}
	}
	return b
}

func (a *App) showProductForm(d *prodDraft) {
	a.setActive("productos")
	p := a.beginPage()
	defer a.finishPage()

	top := a.composite(p)
	hbox(p, top, walk.Margins{}, 12)
	a.button(top, "Volver", btnOutline, 0, 34, func() { a.showProductos() })
	if d.ID == "" {
		a.title(top, "Nuevo producto")
	} else {
		a.title(top, "Editar producto")
	}

	if d.Err != "" {
		a.errorLabel(p, d.Err)
	}

	body := a.composite(p)
	hbox(p, body, walk.Margins{}, 32)

	left := a.composite(body)
	vbox(body, left, walk.Margins{}, 8)

	a.fieldLabel(left, "Nombre")
	a.lineEdit(left, d.Nombre, "Ej: Remera Oversized Negra", func(v string) { d.Nombre = v })

	row := a.composite(left)
	hbox(left, row, walk.Margins{}, 16)

	priceCol := a.composite(row)
	vbox(row, priceCol, walk.Margins{}, 6)
	_ = priceCol.SetMinMaxSize(walk.Size{Width: 180}, walk.Size{Width: 180})
	a.fieldLabel(priceCol, "Precio ($)")
	a.lineEdit(priceCol, d.Precio, "8500", func(v string) { d.Precio = v })

	catCol := a.composite(row)
	vbox(row, catCol, walk.Margins{}, 6)
	a.fieldLabel(catCol, "Categoría")
	a.lineEdit(catCol, d.Categoria, "remeras, buzos, camperas...", func(v string) { d.Categoria = v })
	if cats := a.store.Categorias(); len(cats) > 0 {
		a.hint(catCol, "Existentes: "+strings.Join(cats, ", "), 18)
	}

	a.fieldLabel(left, "Talles")
	a.lineEdit(left, d.Talles, "S, M, L, XL", func(v string) { d.Talles = v })
	a.hint(left, "Separados por coma o espacio. Se eliminan duplicados al guardar.", 18)

	a.fieldLabel(left, "Descripción")
	a.textEdit(left, d.Descripcion, func(v string) { d.Descripcion = v })

	idText := "El ID se genera automáticamente a partir del nombre."
	if d.ID != "" {
		idText = "ID: " + d.ID
	}
	a.hint(left, idText, 18)

	btns := a.composite(left)
	hbox(left, btns, walk.Margins{VNear: 8}, 10)
	a.button(btns, "Guardar", btnPrimary, 0, 40, func() { a.saveProductForm(d) })
	a.button(btns, "Cancelar", btnOutline, 0, 40, func() { a.showProductos() })
	walk.NewHSpacer(btns)
	if d.ID != "" {
		a.button(btns, "Eliminar", btnDanger, 0, 40, func() { a.confirmDeleteProduct(d) })
	}

	right := a.composite(body)
	vbox(body, right, walk.Margins{}, 10)
	_ = right.SetMinMaxSize(walk.Size{Width: 300}, walk.Size{Width: 300})

	a.fieldLabel(right, "Imagen")
	imagePath := func() string {
		if d.PendingFile != "" {
			return d.PendingFile
		}
		return a.absImage(d.Imagen)
	}
	a.previewBox(right, 0, 300, imagePath, "SIN IMAGEN")

	pathText := d.Imagen
	if d.PendingFile != "" {
		pathText = "Archivo nuevo: " + filepath.Base(d.PendingFile) + " (se copia a web/public/uploads al guardar)"
	}
	if pathText == "" {
		pathText = "Sin imagen seleccionada."
	}
	a.hint(right, pathText, 36)

	a.button(right, "Elegir archivo...", btnOutline, 300, 38, func() {
		if file, ok := a.pickImageFile(); ok {
			d.PendingFile = file
			d.Err = ""
			a.showProductForm(d)
		}
	})
	a.button(right, "Usar existente", btnOutline, 300, 38, func() {
		a.showImagePicker(func(ch imageChoice) {
			if ch.File != "" {
				d.PendingFile = ch.File
			} else {
				d.Imagen = ch.Path
				d.PendingFile = ""
			}
			d.Err = ""
			a.showProductForm(d)
		}, func() {
			a.showProductForm(d)
		})
	})
}

func (a *App) saveProductForm(d *prodDraft) {
	fail := func(msg string) {
		d.Err = msg
		a.showProductForm(d)
	}

	nombre := strings.TrimSpace(d.Nombre)
	if nombre == "" {
		fail("El nombre no puede estar vacío.")
		return
	}
	precio, err := strconv.Atoi(strings.TrimSpace(d.Precio))
	if err != nil || precio < 0 {
		fail("Precio inválido: ingresá un número entero sin puntos ni signos (ej: 8500).")
		return
	}
	categoria := strings.ToLower(strings.TrimSpace(d.Categoria))
	if categoria == "" {
		fail("La categoría no puede estar vacía.")
		return
	}
	talles := stringList(parseTalles(d.Talles))
	if len(talles) == 0 {
		fail("Cargá al menos un talle.")
		return
	}
	imagen := d.Imagen
	if d.PendingFile == "" {
		if imagen == "" {
			fail("Elegí una imagen para el producto.")
			return
		}
		if !imageExists(a.root, imagen) {
			fail("La imagen " + imagen + " no existe en web/public/uploads. Elegí otra.")
			return
		}
	}

	p := Producto{
		ID:          d.ID,
		Nombre:      nombre,
		Precio:      precio,
		Categoria:   categoria,
		Talles:      talles,
		Imagen:      imagen,
		Descripcion: strings.TrimSpace(d.Descripcion),
	}
	if err := validateProducto(p); err != nil {
		fail(err.Error())
		return
	}
	if p.ID == "" {
		p.ID = uniqueID(slugify(nombre), a.store.productIDs())
	}
	if d.PendingFile != "" {
		web, err := copyImage(a.root, d.PendingFile, p.ID)
		if err != nil {
			fail("No se pudo copiar la imagen: " + err.Error())
			return
		}
		p.Imagen = web
		d.PendingFile = ""
		d.Imagen = web
	}

	a.store.addProducto(p)
	if err := a.store.saveProductos(); err != nil {
		d.Err = a.formatError(err)
		a.showProductForm(d)
		return
	}
	a.setNotice("Producto guardado: "+p.Nombre+". Recordá hacer commit y push para publicarlo.", false)
	a.showProductos()
}

func (a *App) confirmDeleteProduct(d *prodDraft) {
	affected := a.store.DropsWithProduct(d.ID)
	msg := fmt.Sprintf("¿Eliminar «%s» del catálogo? Esta acción no se puede deshacer.", d.Nombre)
	if len(affected) > 0 {
		msg += " También se quitará de los drops: " + strings.Join(affected, ", ") + "."
	} else {
		msg += " No pertenece a ningún drop."
	}
	a.showConfirm("Eliminar producto", msg, "Eliminar producto", func() {
		a.store.DeleteProducto(d.ID)
		if len(affected) > 0 {
			if err := a.store.saveDrops(); err != nil {
				a.setNotice(a.formatError(err), true)
				a.showProductos()
				return
			}
		}
		if err := a.store.saveProductos(); err != nil {
			a.setNotice(a.formatError(err), true)
			a.showProductos()
			return
		}
		a.setNotice("Producto eliminado: "+d.Nombre+".", false)
		a.showProductos()
	}, func() {
		a.showProductForm(d)
	})
}

func (a *App) pickImageFile() (string, bool) {
	dlg := new(walk.FileDialog)
	dlg.Title = "Elegir imagen"
	dlg.Filter = "Imágenes (*.jpg;*.jpeg;*.png;*.webp)|*.jpg;*.jpeg;*.png;*.webp"
	dlg.InitialDirPath = uploadsDir(a.root)
	dlg.Flags = win.OFN_FILEMUSTEXIST | win.OFN_PATHMUSTEXIST | win.OFN_NOCHANGEDIR
	ok, err := dlg.ShowOpen(a.mw)
	if err != nil || !ok {
		return "", false
	}
	return dlg.FilePath, true
}
