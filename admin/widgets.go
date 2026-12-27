package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	vpxwebp "github.com/gen2brain/vpx/webp"
	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// box is a custom-painted widget with optional click handling.
type box struct {
	*walk.CustomWidget
	paint     func(c *walk.Canvas, r walk.Rectangle)
	onClick   func()
	onClickAt func(x, y int)
	mouseX    int
	mouseY    int
	w, h      int
	hover     bool
	pressed   bool
	track     bool
}

func newBox(parent walk.Container, w, h int, clickable bool, paint func(*walk.Canvas, walk.Rectangle)) *box {
	b := &box{w: w, h: h, paint: paint}
	style := uint(0)
	if clickable {
		style = win.WS_TABSTOP
	}
	cw, err := walk.NewCustomWidget(parent, style, func(c *walk.Canvas, _ walk.Rectangle) error {
		if b.paint != nil {
			b.paint(c, b.ClientBounds())
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	b.CustomWidget = cw
	if err := walk.InitWrapperWindow(b); err != nil {
		panic(err)
	}
	cw.SetPaintMode(walk.PaintBuffered)
	cw.SetInvalidatesOnResize(true)
	// Adding the child triggers a synchronous layout with the unwrapped CustomWidget;
	// request another pass now that this wrapper is in place.
	cw.RequestLayout()
	return b
}

type boxLayoutItem struct {
	walk.LayoutItemBase
	flags walk.LayoutFlags
	ideal walk.Size
}

func (li *boxLayoutItem) LayoutFlags() walk.LayoutFlags { return li.flags }
func (li *boxLayoutItem) IdealSize() walk.Size          { return li.ideal }

func (b *box) CreateLayoutItem(ctx *walk.LayoutContext) walk.LayoutItem {
	li := &boxLayoutItem{}
	if b.w > 0 {
		li.ideal.Width = walk.IntFrom96DPI(b.w, ctx.DPI())
		li.flags |= walk.ShrinkableHorz
	} else {
		li.flags |= walk.ShrinkableHorz | walk.GrowableHorz | walk.GreedyHorz
	}
	if b.h > 0 {
		li.ideal.Height = walk.IntFrom96DPI(b.h, ctx.DPI())
		li.flags |= walk.ShrinkableVert
	} else {
		li.flags |= walk.ShrinkableVert | walk.GrowableVert | walk.GreedyVert
	}
	return li
}

func (b *box) WndProc(hwnd win.HWND, msg uint32, wParam, lParam uintptr) uintptr {
	if b.onClick != nil || b.onClickAt != nil {
		switch msg {
		case win.WM_LBUTTONDOWN:
			win.SetFocus(hwnd)
			b.pressed = true
			b.Invalidate()
		case win.WM_LBUTTONUP:
			was := b.pressed
			b.pressed = false
			b.Invalidate()
			if was && b.hover {
				if b.onClickAt != nil {
					x, y := int(win.GET_X_LPARAM(lParam)), int(win.GET_Y_LPARAM(lParam))
					click(func() { b.onClickAt(x, y) })
				} else {
					click(b.onClick)
				}
			}
		case win.WM_MOUSEMOVE:
			if !b.track {
				var tme win.TRACKMOUSEEVENT
				tme.CbSize = uint32(unsafe.Sizeof(tme))
				tme.DwFlags = win.TME_LEAVE
				tme.HwndTrack = hwnd
				win.TrackMouseEvent(&tme)
				b.track = true
			}
			if b.onClickAt != nil {
				x, y := int(win.GET_X_LPARAM(lParam)), int(win.GET_Y_LPARAM(lParam))
				if x != b.mouseX || y != b.mouseY {
					b.mouseX, b.mouseY = x, y
					b.Invalidate()
				}
			}
			if !b.hover {
				b.hover = true
				b.Invalidate()
			}
		case win.WM_MOUSELEAVE:
			b.track = false
			if b.hover || b.pressed {
				b.hover = false
				b.pressed = false
				b.Invalidate()
			}
		case win.WM_KEYDOWN:
			if wParam == win.VK_SPACE || wParam == win.VK_RETURN {
				click(b.onClick)
				return 0
			}
		}
	}
	return b.CustomWidget.WndProc(hwnd, msg, wParam, lParam)
}

// click schedules fn on the UI thread after the current message returns,
// so the callback can safely rebuild the whole page.
func click(fn func()) {
	if fn == nil {
		return
	}
	a := uiApp
	if a == nil || a.mw == nil {
		return
	}
	go a.mw.Synchronize(fn)
}

func (a *App) newBox(parent walk.Container, w, h int, clickable bool, paint func(*walk.Canvas, walk.Rectangle)) *box {
	return newBox(parent, w, h, clickable, paint)
}

func vbox(parent walk.Container, c walk.Container, margins walk.Margins, spacing int) *walk.BoxLayout {
	l := walk.NewVBoxLayout()
	_ = l.SetMargins(margins)
	_ = l.SetSpacing(spacing)
	_ = c.SetLayout(l)
	return l
}

func hbox(parent walk.Container, c walk.Container, margins walk.Margins, spacing int) *walk.BoxLayout {
	l := walk.NewHBoxLayout()
	_ = l.SetMargins(margins)
	_ = l.SetSpacing(spacing)
	_ = l.SetAlignment(walk.AlignHNearVCenter)
	_ = c.SetLayout(l)
	return l
}

func (a *App) composite(parent walk.Container) *walk.Composite {
	comp, err := walk.NewComposite(parent)
	if err != nil {
		panic(err)
	}
	comp.SetBackground(a.th.bg(colBg))
	return comp
}

type btnKind int

const (
	btnPrimary btnKind = iota
	btnOutline
	btnGhost
	btnDanger
	btnDangerSolid
)

func (a *App) button(parent walk.Container, text string, kind btnKind, w, h int, onClick func()) *box {
	label := strings.ToUpper(text)
	font := a.th.smallBold
	if h == 0 {
		h = 40
	}
	if w == 0 {
		w = textWidth(font, label) + 44
		if w < 96 {
			w = 96
		}
	}
	var b *box
	b = a.newBox(parent, w, h, true, func(c *walk.Canvas, r walk.Rectangle) {
		bg, fg, border, drawBorder := colBg, colText, colBorder, true
		switch kind {
		case btnPrimary:
			bg, fg, border = colPrimary, colBg, colPrimary
			if b.hover {
				bg, border = colHover, colHover
			}
			if b.pressed {
				bg, border = colPrimary, colPrimary
			}
		case btnOutline:
			bg, fg, border = colBg, colText, colBorder
			if b.hover {
				fg, border = colPrimary, colPrimary
			}
			if b.pressed {
				bg = colSecondary
			}
		case btnGhost:
			bg, fg, drawBorder = colBg, colMuted, false
			if b.hover {
				fg = colPrimary
			}
		case btnDanger:
			bg, fg, border = colBg, colError, colError
			if b.hover {
				bg, fg = colError, colBg
			}
		case btnDangerSolid:
			bg, fg, border = colError, colBg, colError
			if b.hover {
				bg, border = walk.RGB(0xc8, 0x40, 0x33), walk.RGB(0xc8, 0x40, 0x33)
			}
		}
		_ = a.th.fill(c, r, bg)
		if drawBorder {
			a.th.border(c, r, border)
		}
		a.th.text(c, label, font, fg, r, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine)
	})
	b.onClick = onClick
	return b
}

func (a *App) toggle(parent walk.Container, text string, w int, active func() bool, onToggle func()) *box {
	label := strings.ToUpper(text)
	if w == 0 {
		w = textWidth(a.th.smallBold, label) + 44
	}
	var b *box
	b = a.newBox(parent, w, 34, true, func(c *walk.Canvas, r walk.Rectangle) {
		bg, fg, border := colBg, colMuted, colBorder
		if active() {
			bg, fg, border = colPrimary, colBg, colPrimary
		} else if b.hover {
			fg, border = colPrimary, colPrimary
		}
		_ = a.th.fill(c, r, bg)
		a.th.border(c, r, border)
		a.th.text(c, label, a.th.smallBold, fg, r, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine)
	})
	b.onClick = func() {
		onToggle()
		b.Invalidate()
	}
	return b
}

func (a *App) textBox(parent walk.Container, text string, font *walk.Font, col walk.Color, h int, flags walk.DrawTextFormat) *box {
	return a.newBox(parent, 0, h, false, func(c *walk.Canvas, r walk.Rectangle) {
		_ = a.th.fill(c, r, colBg)
		a.th.text(c, text, font, col, r, flags)
	})
}

func (a *App) title(parent walk.Container, text string) *box {
	return a.textBox(parent, strings.ToUpper(text), a.th.display, colText, 42, walk.TextLeft|walk.TextVCenter|walk.TextSingleLine|walk.TextEndEllipsis)
}

func (a *App) fieldLabel(parent walk.Container, text string) *box {
	return a.textBox(parent, strings.ToUpper(text), a.th.smallBold, colMuted, 18, walk.TextLeft|walk.TextVCenter|walk.TextSingleLine)
}

func (a *App) hint(parent walk.Container, text string, h int) *box {
	return a.textBox(parent, text, a.th.small, colMuted, h, walk.TextLeft|walk.TextTop|walk.TextWordbreak)
}

func (a *App) errorLabel(parent walk.Container, text string) *box {
	return a.textBox(parent, text, a.th.smallBold, colError, 36, walk.TextLeft|walk.TextTop|walk.TextWordbreak)
}

func (a *App) noticeLabel(parent walk.Container, text string, ok bool) *box {
	col := colSuccess
	if !ok {
		col = colError
	}
	return a.textBox(parent, text, a.th.smallBold, col, 24, walk.TextLeft|walk.TextVCenter|walk.TextSingleLine)
}

// fixedLabel is a label that takes only the width of its text.
func (a *App) fixedLabel(parent walk.Container, text string, font *walk.Font, col walk.Color, h int, flags walk.DrawTextFormat) *box {
	w := textWidth(font, text) + 6
	return a.newBox(parent, w, h, false, func(c *walk.Canvas, r walk.Rectangle) {
		_ = a.th.fill(c, r, colBg)
		a.th.text(c, text, font, col, r, flags|walk.TextVCenter|walk.TextSingleLine)
	})
}

func (a *App) lineEdit(parent walk.Container, text, cue string, onChanged func(string)) *walk.LineEdit {
	le, err := walk.NewLineEdit(parent)
	if err != nil {
		panic(err)
	}
	le.SetFont(a.th.body)
	le.SetBackground(a.th.bg(colBgAlt))
	le.SetTextColor(colText)
	if cue != "" {
		_ = le.SetCueBanner(cue)
	}
	_ = le.SetText(text)
	_ = le.SetMinMaxSize(walk.Size{Height: 34}, walk.Size{})
	if onChanged != nil {
		le.TextChanged().Attach(func() { onChanged(le.Text()) })
	}
	return le
}

func (a *App) textEdit(parent walk.Container, text string, onChanged func(string)) *walk.TextEdit {
	te, err := walk.NewTextEdit(parent)
	if err != nil {
		panic(err)
	}
	te.SetFont(a.th.body)
	te.SetBackground(a.th.bg(colBgAlt))
	te.SetTextColor(colText)
	_ = te.SetText(text)
	_ = te.SetMinMaxSize(walk.Size{Height: 96}, walk.Size{})
	if onChanged != nil {
		te.TextChanged().Attach(func() { onChanged(te.Text()) })
	}
	return te
}

func (a *App) scrollView(parent walk.Container, spacing int) *walk.ScrollView {
	sv, err := walk.NewScrollView(parent)
	if err != nil {
		panic(err)
	}
	sv.SetBackground(a.th.bg(colBg))
	// walk.ScrollView only grows horizontally when the (unused) h-scrollbar is enabled, so enable it and hide the bar.
	sv.SetScrollbars(true, true)
	showScrollBar(sv.Handle(), win.SB_HORZ, false)
	darkScrollbars(sv.Handle())
	l := walk.NewVBoxLayout()
	_ = l.SetMargins(walk.Margins{})
	_ = l.SetSpacing(spacing)
	_ = sv.SetLayout(l)
	return sv
}

func scrollToTop(sv *walk.ScrollView) {
	for i := 0; i < 100; i++ {
		var si win.SCROLLINFO
		si.CbSize = uint32(unsafe.Sizeof(si))
		si.FMask = win.SIF_POS
		if !win.GetScrollInfo(sv.Handle(), win.SB_VERT, &si) || si.NPos == 0 {
			return
		}
		win.SendMessage(sv.Handle(), win.WM_VSCROLL, uintptr(win.SB_PAGEUP), 0)
	}
}

// loadWebPBitmap decodes WebP in Go because GDI+ lacks built-in support.
func loadWebPBitmap(path string) (*walk.Bitmap, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := vpxwebp.Decode(f)
	if err != nil {
		return nil, err
	}
	return walk.NewBitmapFromImage(img)
}

// loadImageBitmap uses GDI+ first and falls back to WebP decoding.
func loadImageBitmap(path string) (*walk.Bitmap, error) {
	b, err := walk.NewBitmapFromFile(path)
	if err == nil || !strings.EqualFold(filepath.Ext(path), ".webp") {
		return b, err
	}
	return loadWebPBitmap(path)
}

// bitmap loads and caches an image for the lifetime of the current page.
func (a *App) bitmap(path string) *walk.Bitmap {
	if path == "" {
		return nil
	}
	if b, ok := a.imgCache[path]; ok {
		return b
	}
	b, err := loadImageBitmap(path)
	if err != nil {
		b = nil
	}
	a.imgCache[path] = b
	return b
}

func (a *App) drawImageFit(c *walk.Canvas, r walk.Rectangle, bmp *walk.Bitmap) {
	if bmp == nil {
		return
	}
	sz := bmp.Size()
	if sz.Width <= 0 || sz.Height <= 0 {
		return
	}
	scale := math.Min(float64(r.Width)/float64(sz.Width), float64(r.Height)/float64(sz.Height))
	w := int(float64(sz.Width) * scale)
	h := int(float64(sz.Height) * scale)
	if w < 1 || h < 1 {
		return
	}
	x := r.X + (r.Width-w)/2
	y := r.Y + (r.Height-h)/2
	_ = c.DrawImageStretched(bmp, walk.Rectangle{X: x, Y: y, Width: w, Height: h})
}

func (a *App) previewBox(parent walk.Container, w, h int, imagePath func() string, placeholder string) *box {
	return a.newBox(parent, w, h, false, func(c *walk.Canvas, r walk.Rectangle) {
		_ = a.th.fill(c, r, colBgAlt)
		inner := walk.Rectangle{X: r.X + 1, Y: r.Y + 1, Width: r.Width - 2, Height: r.Height - 2}
		bmp := a.bitmap(imagePath())
		if bmp != nil {
			a.drawImageFit(c, inner, bmp)
		} else {
			a.th.text(c, placeholder, a.th.smallBold, colMuted, inner, walk.TextCenter|walk.TextVCenter|walk.TextSingleLine)
		}
		a.th.border(c, r, colBorder)
	})
}
