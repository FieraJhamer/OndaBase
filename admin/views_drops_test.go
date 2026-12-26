package main

import (
	"testing"

	"github.com/lxn/walk"
)

func TestProductMatchesQuery(t *testing.T) {
	prod := Producto{ID: "remera-basica-negra", Nombre: "Remera Básica Negra", Categoria: "remeras"}
	cases := []struct {
		query string
		want  bool
	}{
		{"", true},
		{"basica", true},
		{"REMERA NEGRA", true},
		{"remera-basica", true},
		{"buzo", false},
	}
	for _, c := range cases {
		if got := productMatchesQuery(prod, c.query); got != c.want {
			t.Errorf("productMatchesQuery(%q) = %v, want %v", c.query, got, c.want)
		}
	}
}

func TestAddButtonRect(t *testing.T) {
	row := walk.Rectangle{X: 0, Y: 0, Width: 435, Height: 40}
	btn := addButtonRect(row)
	if btn.Width != addButtonWidth || btn.Height != 30 || btn.X+btn.Width > row.Width {
		t.Fatalf("addButtonRect = %+v, want button inside row", btn)
	}
	if !pointInRect(btn.X+1, btn.Y+1, btn) {
		t.Error("button corner should be inside")
	}
	if pointInRect(btn.X-1, btn.Y+1, btn) || pointInRect(btn.X+btn.Width, btn.Y+1, btn) {
		t.Error("points outside button should not hit")
	}
}
