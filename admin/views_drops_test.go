package main

import "testing"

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
