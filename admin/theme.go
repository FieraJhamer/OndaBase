package main

import (
	"embed"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

//go:embed fonts/*.ttf
var fontFS embed.FS

var (
	colBg        = walk.RGB(0x0a, 0x0d, 0x0d)
	colBgAlt     = walk.RGB(0x12, 0x16, 0x16)
	colPrimary   = walk.RGB(0xc9, 0xc9, 0xc9)
	colSecondary = walk.RGB(0x2f, 0x2f, 0x2f)
	colText      = walk.RGB(0xf0, 0xf0, 0xf0)
	colMuted     = walk.RGB(0xa0, 0xa0, 0xa0)
	colBorder    = walk.RGB(0x2a, 0x2f, 0x2f)
	colHover     = walk.RGB(0xa6, 0xa6, 0xa6)
	colError     = walk.RGB(0xe7, 0x4c, 0x3c)
	colSuccess   = walk.RGB(0x1d, 0xa8, 0x51)
	colAccent    = walk.RGB(0xb8, 0xff, 0x3d)
	colAccentHov = walk.RGB(0xd4, 0xff, 0x7a)
)

type Theme struct {
	body         *walk.Font
	bodyBold     *walk.Font
	small        *walk.Font
	smallBold    *walk.Font
	tiny         *walk.Font
	tinyBold     *walk.Font
	display      *walk.Font
	displayMid   *walk.Font
	displaySmall *walk.Font
	brand        *walk.Font

	brushes map[walk.Color]*walk.SolidColorBrush
}

// registerFonts extracts the embedded TTFs and loads them privately for this process.
func registerFonts() (cleanup func()) {
	dir, err := os.MkdirTemp("", "ondabase-admin-fonts-")
	if err != nil {
		return func() {}
	}
	entries, err := fontFS.ReadDir("fonts")
	if err != nil {
		os.RemoveAll(dir)
		return func() {}
	}
	for _, e := range entries {
		data, err := fontFS.ReadFile(filepath.Join("fonts", e.Name()))
		if err != nil {
			continue
		}
		path := filepath.Join(dir, e.Name())
		if err := os.WriteFile(path, data, 0644); err != nil {
			continue
		}
		p, _ := windows.UTF16PtrFromString(path)
		win.AddFontResourceEx(p, 0x10 /* FR_PRIVATE */, nil)
	}
	return func() { os.RemoveAll(dir) }
}

func mustFont(family string, size int, style walk.FontStyle) *walk.Font {
	f, err := walk.NewFont(family, size, style)
	if err != nil {
		panic(err)
	}
	return f
}

func newTheme() *Theme {
	t := &Theme{brushes: map[walk.Color]*walk.SolidColorBrush{}}
	t.body = mustFont("Inter", 10, 0)
	t.bodyBold = mustFont("Inter", 10, walk.FontBold)
	t.small = mustFont("Inter", 9, 0)
	t.smallBold = mustFont("Inter", 9, walk.FontBold)
	t.tiny = mustFont("Inter", 8, 0)
	t.tinyBold = mustFont("Inter", 8, walk.FontBold)
	t.display = mustFont("Oswald", 20, walk.FontBold)
	t.displayMid = mustFont("Oswald", 13, walk.FontBold)
	t.displaySmall = mustFont("Oswald", 11, walk.FontBold)
	t.brand = mustFont("Oswald", 16, walk.FontBold)
	return t
}

// brush returns a cached brush for canvas painting. Never attach these to windows:
// walk disposes a brush when its last window is disposed, which would leave the cache stale.
func (t *Theme) brush(c walk.Color) *walk.SolidColorBrush {
	if b, ok := t.brushes[c]; ok {
		return b
	}
	b, err := walk.NewSolidColorBrush(c)
	if err != nil {
		panic(err)
	}
	t.brushes[c] = b
	return b
}

// bg returns a fresh brush for SetBackground; walk owns and disposes it with the window.
func (t *Theme) bg(c walk.Color) *walk.SolidColorBrush {
	b, err := walk.NewSolidColorBrush(c)
	if err != nil {
		panic(err)
	}
	return b
}

func (t *Theme) fill(c *walk.Canvas, r walk.Rectangle, col walk.Color) error {
	if r.Width <= 0 || r.Height <= 0 {
		return nil
	}
	return c.FillRectangle(t.brush(col), r)
}

// border draws a 1px rectangle border using four filled strips.
func (t *Theme) border(c *walk.Canvas, r walk.Rectangle, col walk.Color) {
	if r.Width <= 0 || r.Height <= 0 {
		return
	}
	_ = t.fill(c, walk.Rectangle{X: r.X, Y: r.Y, Width: r.Width, Height: 1}, col)
	_ = t.fill(c, walk.Rectangle{X: r.X, Y: r.Y + r.Height - 1, Width: r.Width, Height: 1}, col)
	_ = t.fill(c, walk.Rectangle{X: r.X, Y: r.Y, Width: 1, Height: r.Height}, col)
	_ = t.fill(c, walk.Rectangle{X: r.X + r.Width - 1, Y: r.Y, Width: 1, Height: r.Height}, col)
}

func (t *Theme) text(c *walk.Canvas, s string, font *walk.Font, col walk.Color, r walk.Rectangle, flags walk.DrawTextFormat) {
	if s == "" {
		return
	}
	_ = c.DrawText(s, font, col, r, flags|walk.TextNoPrefix)
}

// textWidth measures a single line with a throwaway 1x1 canvas.
func textWidth(font *walk.Font, s string) int {
	bmp, err := walk.NewBitmap(walk.Size{Width: 1, Height: 1})
	if err != nil {
		return len([]rune(s)) * 8
	}
	defer bmp.Dispose()
	c, err := walk.NewCanvasFromImage(bmp)
	if err != nil {
		return len([]rune(s)) * 8
	}
	defer c.Dispose()
	r, _, err := c.MeasureTextPixels(s, font, walk.Rectangle{Width: 9999999}, walk.TextCalcRect|walk.TextSingleLine)
	if err != nil {
		return len([]rune(s)) * 8
	}
	return r.Width
}

// applyDarkTitleBar asks DWM for a dark title bar and caption colors on Windows 10/11.
func applyDarkTitleBar(hwnd win.HWND) {
	if hwnd == 0 {
		return
	}
	dwm := windows.NewLazySystemDLL("dwmapi.dll")
	setAttr := dwm.NewProc("DwmSetWindowAttribute")
	attr := func(id uint32, value uint32) {
		v := value
		setAttr.Call(uintptr(hwnd), uintptr(id), uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	}
	attr(20, 1)               // DWMWA_USE_IMMERSIVE_DARK_MODE (Win10 2004+)
	attr(19, 1)               // DWMWA_USE_IMMERSIVE_DARK_MODE (older Win10)
	attr(35, uint32(colBg))   // DWMWA_CAPTION_COLOR (Win11)
	attr(36, uint32(colText)) // DWMWA_TEXT_COLOR (Win11)
}

func showScrollBar(hwnd win.HWND, bar int32, show bool) {
	p := windows.NewLazySystemDLL("user32.dll").NewProc("ShowScrollBar")
	v := uintptr(0)
	if show {
		v = 1
	}
	p.Call(uintptr(hwnd), uintptr(bar), v)
}

func darkScrollbars(hwnd win.HWND) {
	if hwnd == 0 {
		return
	}
	theme, _ := windows.UTF16PtrFromString("DarkMode_Explorer")
	win.SetWindowTheme(hwnd, theme, nil)
}
