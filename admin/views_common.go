package main

import (
	"path/filepath"

	"github.com/lxn/walk"
)

type imageChoice struct {
	Path string // existing "/uploads/..." path
	File string // local file chosen from disk, to be copied on save
}

func (a *App) showImagePicker(onPick func(imageChoice), onCancel func()) {
	p := a.beginPage()
	defer a.finishPage()

	top := a.composite(p)
	hbox(p, top, walk.Margins{}, 12)
	a.button(top, "Volver", btnOutline, 0, 34, onCancel)
	a.title(top, "Elegir imagen")
	a.button(top, "Subir archivo...", btnPrimary, 0, 38, func() {
		if file, ok := a.pickImageFile(); ok {
			onPick(imageChoice{File: file})
		}
	})

	a.hint(p, "Elegí una imagen de web/public/uploads o subí una nueva desde tu equipo.", 20)

	sv := a.scrollView(p, 10)
	names := listUploads(a.root)
	if len(names) == 0 {
		a.hint(sv, "No hay imágenes en web/public/uploads.", 40)
	}
	for _, name := range names {
		name := name
		var row *box
		row = a.newBox(sv, 0, 76, true, func(c *walk.Canvas, r walk.Rectangle) {
			_ = a.th.fill(c, r, colBgAlt)
			border := colBorder
			if row.hover {
				border = colPrimary
			}
			a.th.border(c, r, border)

			imgR := walk.Rectangle{X: r.X + 10, Y: r.Y + 8, Width: 45, Height: 60}
			_ = a.th.fill(c, imgR, colBorder)
			a.drawImageFit(c, imgR, a.bitmap(filepath.Join(uploadsDir(a.root), name)))

			textW := r.Width - 68 - 110
			a.th.text(c, name, a.th.bodyBold, colText,
				walk.Rectangle{X: r.X + 68, Y: r.Y + 14, Width: textW, Height: 24},
				walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
			a.th.text(c, "/uploads/"+name, a.th.small, colMuted,
				walk.Rectangle{X: r.X + 68, Y: r.Y + 40, Width: textW, Height: 20},
				walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
			a.th.text(c, "ELEGIR", a.th.tinyBold, colPrimary,
				walk.Rectangle{X: r.X + r.Width - 102, Y: r.Y, Width: 86, Height: r.Height},
				walk.TextRight|walk.TextVCenter|walk.TextSingleLine)
		})
		row.onClick = func() {
			onPick(imageChoice{Path: "/uploads/" + name})
		}
	}

	a.pageFooter(p)
}

func (a *App) showConfirm(titleText, message, confirmLabel string, onConfirm, onCancel func()) {
	p := a.beginPage()
	defer a.finishPage()

	a.title(p, titleText)
	a.textBox(p, message, a.th.body, colText, 96, walk.TextLeft|walk.TextTop|walk.TextWordbreak)

	btns := a.composite(p)
	hbox(p, btns, walk.Margins{VNear: 6}, 10)
	a.button(btns, confirmLabel, btnDangerSolid, 0, 40, onConfirm)
	a.button(btns, "Cancelar", btnOutline, 0, 40, onCancel)
	walk.NewHSpacer(btns)

	a.hint(p, "Los cambios se escriben en web/src/data/*.json al confirmar.", 18)
}
