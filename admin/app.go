package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lxn/walk"
)

var uiApp *App

type App struct {
	root  string
	store *Store
	th    *Theme

	mw       *walk.MainWindow
	pageHost *walk.Composite
	page     *walk.Composite

	navs   []*box
	active string

	notice    string
	noticeErr bool

	publishBtn *box
	publishing bool
	publishSeq int
	publishMsg string
	publishErr bool

	optimizing   bool
	imagesStatus string
	imagesErr    bool

	imgCache map[string]*walk.Bitmap
	icon     *walk.Icon
}

func main() {
	root := ""
	if len(os.Args) > 1 {
		abs, err := filepath.Abs(os.Args[1])
		if err != nil {
			fatal(nil, "Ruta inválida: "+err.Error())
			return
		}
		root = abs
	} else {
		found, err := findRepoRoot()
		if err != nil {
			fatal(nil, err.Error())
			return
		}
		root = found
	}

	store, err := loadStore(root)
	if err != nil {
		fatal(nil, err.Error())
		return
	}

	cleanupFonts := registerFonts()
	defer cleanupFonts()

	a := &App{
		root:     root,
		store:    store,
		th:       newTheme(),
		imgCache: map[string]*walk.Bitmap{},
	}
	uiApp = a
	a.build()
	a.navigate("productos")
	a.mw.Show()
	a.mw.SetSuspended(false)
	a.mw.Run()
}

func fatal(owner walk.Form, msg string) {
	walk.MsgBox(owner, "ONDA BASE · Admin", msg, walk.MsgBoxIconError)
}

func (a *App) build() {
	mw, err := walk.NewMainWindow()
	if err != nil {
		panic(err)
	}
	a.mw = mw
	// Keep Walk from laying out while proposedSize is still zero; that shrinks
	// the window to its content minimum and leaves the client area stale.
	mw.SetSuspended(true)
	mw.SetTitle("ONDA BASE · Admin")
	mw.SetBackground(a.th.bg(colBg))
	mw.SetFont(a.th.body)
	_ = mw.SetMinMaxSize(walk.Size{Width: 1020, Height: 720}, walk.Size{})
	_ = mw.SetSize(walk.Size{Width: 1180, Height: 800})
	if iconPath := filepath.Join(a.root, "web", "public", "ondabase.ico"); fileExists(iconPath) {
		if ic, err := walk.NewIconFromFile(iconPath); err == nil {
			a.icon = ic
			_ = mw.SetIcon(ic)
		}
	}
	applyDarkTitleBar(mw.Handle())

	vbox(mw, mw, walk.Margins{}, 0)

	header, err := walk.NewComposite(mw)
	if err != nil {
		panic(err)
	}
	header.SetBackground(a.th.bg(colBg))
	hbox(mw, header, walk.Margins{HNear: 28, VNear: 14, HFar: 28, VFar: 14}, 14)

	brand := a.newBox(header, 230, 44, false, func(c *walk.Canvas, r walk.Rectangle) {
		_ = a.th.fill(c, r, colBg)
		a.th.text(c, "ONDA BASE", a.th.brand, colText, walk.Rectangle{X: r.X, Y: r.Y + 1, Width: r.Width, Height: 26}, walk.TextLeft|walk.TextVCenter|walk.TextSingleLine)
		a.th.text(c, "ADMIN · CATÁLOGO", a.th.tinyBold, colMuted, walk.Rectangle{X: r.X, Y: r.Y + 25, Width: r.Width, Height: 16}, walk.TextLeft|walk.TextVCenter|walk.TextSingleLine)
	})
	_ = brand

	walk.NewHSpacer(header)

	for _, tab := range []struct{ key, label string }{
		{"productos", "Productos"},
		{"drops", "Drops"},
		{"ajustes", "Ajustes"},
	} {
		key := tab.key
		label := strings.ToUpper(tab.label)
		var b *box
		w := textWidth(a.th.smallBold, label) + 48
		b = a.newBox(header, w, 38, true, func(c *walk.Canvas, r walk.Rectangle) {
			bg, fg, border := colBg, colMuted, colBorder
			if a.active == key {
				bg, fg, border = colPrimary, colBg, colPrimary
			} else if b.hover {
				fg, border = colPrimary, colPrimary
			}
			_ = a.th.fill(c, r, bg)
			a.th.border(c, r, border)
			a.th.text(c, label, a.th.smallBold, fg, r, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine)
		})
		b.onClick = func() {
			a.notice = ""
			a.navigate(key)
		}
		a.navs = append(a.navs, b)
	}

	a.publishBtn = a.newBox(header, 132, 38, true, func(c *walk.Canvas, r walk.Rectangle) {
		label := "PUBLICAR"
		bg, fg, border := colAccent, colBg, colAccent
		if a.publishing {
			label = "PUBLICANDO..."
			bg, border = colMuted, colMuted
		} else if a.publishMsg != "" {
			label = strings.ToUpper(a.publishMsg)
			bg, fg, border = colPrimary, colBg, colPrimary
			if a.publishErr {
				bg, fg, border = colError, colBg, colError
			} else if a.publishMsg == "Publicado." {
				bg, fg, border = colSuccess, colBg, colSuccess
			}
		} else if a.publishBtn.hover {
			bg, border = colAccentHov, colAccentHov
		}
		if a.publishBtn.pressed && !a.publishing {
			bg, border = colHover, colHover
		}
		_ = a.th.fill(c, r, bg)
		a.th.border(c, r, border)
		a.th.text(c, label, a.th.smallBold, fg, r, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine)
	})
	a.publishBtn.onClick = a.publish

	// 1px separator like the header border on the site.
	a.newBox(mw, 0, 1, false, func(c *walk.Canvas, r walk.Rectangle) {
		_ = a.th.fill(c, r, colBorder)
	})

	pageHost, err := walk.NewComposite(mw)
	if err != nil {
		panic(err)
	}
	pageHost.SetBackground(a.th.bg(colBg))
	vbox(mw, pageHost, walk.Margins{}, 0)
	a.pageHost = pageHost
}

func (a *App) setActive(tab string) {
	a.active = tab
	for _, b := range a.navs {
		b.Invalidate()
	}
}

func (a *App) navigate(tab string) {
	switch tab {
	case "productos":
		a.showProductos()
	case "drops":
		a.showDrops()
	case "ajustes":
		a.showAjustes()
	}
}

// beginPage disposes the previous page (and its cached bitmaps) and adds a fresh one.
func (a *App) beginPage() *walk.Composite {
	if a.page != nil {
		a.page.Dispose()
		a.page = nil
	}
	for k, b := range a.imgCache {
		if b != nil {
			b.Dispose()
		}
		delete(a.imgCache, k)
	}
	p, err := walk.NewComposite(a.pageHost)
	if err != nil {
		panic(err)
	}
	p.SetBackground(a.th.bg(colBg))
	vbox(a.pageHost, p, walk.Margins{HNear: 32, VNear: 26, HFar: 32, VFar: 18}, 14)
	a.page = p
	return p
}

// finishPage runs one final layout pass over the assembled page.
func (a *App) finishPage() {
	// A trailing greedy spacer keeps the page composite filling the host even when
	// the page only has fixed-height rows (e.g. the confirm screen).
	if a.page != nil {
		_, _ = walk.NewVSpacer(a.page)
	}
	a.mw.RequestLayout()
	_ = a.pageHost.Invalidate()
	if a.page != nil {
		_ = a.page.Invalidate()
	}
}

func (a *App) setNotice(msg string, isErr bool) {
	a.notice = msg
	a.noticeErr = isErr
}

func (a *App) setPublishStatus(msg string, isErr bool) {
	a.publishMsg = msg
	a.publishErr = isErr
	if a.publishBtn != nil {
		a.publishBtn.Invalidate()
	}
}

func (a *App) publish() {
	if a.publishing {
		return
	}
	a.publishSeq++
	seq := a.publishSeq
	a.publishing = true
	a.setPublishStatus("", false)
	go func() {
		err := publishChanges(a.root)
		a.mw.Synchronize(func() {
			a.publishing = false
			if err != nil {
				a.setPublishStatus("Error al publicar.", true)
				walk.MsgBox(a.mw, "ONDA BASE - Publicar", "No se pudo publicar:\n"+err.Error(), walk.MsgBoxIconError)
				return
			}
			a.setPublishStatus("Publicado.", false)
			time.AfterFunc(2*time.Second, func() {
				a.mw.Synchronize(func() {
					if a.publishSeq == seq && !a.publishing {
						a.setPublishStatus("", false)
					}
				})
			})
		})
	}()
}

func (a *App) pageFooter(parent walk.Container) {
	if a.notice != "" {
		ok := !a.noticeErr
		a.noticeLabel(parent, a.notice, ok)
	}
	a.textBox(parent, "Los cambios se guardan en web/src/data/*.json y las imágenes en web/public/uploads/. Usá PUBLICAR para subirlos al sitio.", a.th.tiny, colMuted, 18, walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
}

func (a *App) absImage(webPath string) string {
	return imageAbs(a.root, webPath)
}

func (a *App) formatError(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("No se pudo guardar: %v", err)
}
