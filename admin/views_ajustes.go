package main

import (
	"path/filepath"

	"github.com/lxn/walk"
)

type heroDraft struct {
	Imagen      string
	PendingFile string
	Err         string
}

func (a *App) showAjustes() {
	a.setActive("ajustes")
	a.renderAjustes(&heroDraft{Imagen: a.store.Config.Hero.Imagen})
}

func (a *App) renderAjustes(d *heroDraft) {
	p := a.beginPage()
	defer a.finishPage()

	top := a.composite(p)
	hbox(p, top, walk.Margins{}, 12)
	a.title(top, "Ajustes")

	if d.Err != "" {
		a.errorLabel(p, d.Err)
	}

	a.fieldLabel(p, "Imagen del hero (portada)")
	imagePath := func() string {
		if d.PendingFile != "" {
			return d.PendingFile
		}
		return a.absImage(d.Imagen)
	}
	a.previewBox(p, 0, 320, imagePath, "SIN IMAGEN")

	pathText := d.Imagen
	if d.PendingFile != "" {
		pathText = "Archivo nuevo: " + filepath.Base(d.PendingFile) + " (se copia a web/public/uploads al guardar)"
	}
	if pathText == "" {
		pathText = "Sin imagen seleccionada."
	}
	a.hint(p, pathText, 22)

	btns := a.composite(p)
	hbox(p, btns, walk.Margins{}, 10)
	a.button(btns, "Guardar", btnPrimary, 0, 40, func() { a.saveAjustes(d) })
	a.button(btns, "Elegir archivo...", btnOutline, 0, 40, func() {
		if file, ok := a.pickImageFile(); ok {
			d.PendingFile = file
			d.Err = ""
			a.renderAjustes(d)
		}
	})
	a.button(btns, "Usar existente", btnOutline, 0, 40, func() {
		a.showImagePicker(func(ch imageChoice) {
			if ch.File != "" {
				d.PendingFile = ch.File
			} else {
				d.Imagen = ch.Path
				d.PendingFile = ""
			}
			d.Err = ""
			a.renderAjustes(d)
		}, func() { a.renderAjustes(d) })
	})
	walk.NewHSpacer(btns)

	a.pageFooter(p)
}

func (a *App) saveAjustes(d *heroDraft) {
	fail := func(msg string) {
		d.Err = msg
		a.renderAjustes(d)
	}

	if d.PendingFile != "" {
		web, err := copyImage(a.root, d.PendingFile, "hero")
		if err != nil {
			fail("No se pudo copiar la imagen: " + err.Error())
			return
		}
		d.Imagen = web
		d.PendingFile = ""
	} else {
		if d.Imagen == "" {
			fail("Elegí una imagen para el hero.")
			return
		}
		if !imageExists(a.root, d.Imagen) {
			fail("La imagen " + d.Imagen + " no existe en web/public/uploads. Elegí otra.")
			return
		}
	}

	a.store.Config.Hero.Imagen = d.Imagen
	if err := a.store.saveConfig(); err != nil {
		d.Err = a.formatError(err)
		a.renderAjustes(d)
		return
	}
	a.setNotice("Hero guardado. Recordá hacer commit y push para publicarlo.", false)
	a.renderAjustes(d)
}
