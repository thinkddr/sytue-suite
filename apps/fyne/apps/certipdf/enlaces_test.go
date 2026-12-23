// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func TestUnNumeroEsUnaPaginaYLoDemasUnaDireccion(t *testing.T) {
	t.Parallel()
	sin := documentoDePrueba()
	libro := documentoDePrueba()
	libro.Rotulos = &motor.RotulosDelDocumento{Paginas: []string{"i", "ii", "1", "2"}}
	pagina := func(n int) map[string]any { return map[string]any{"destino": n - 1} }
	direccion := func(s string) map[string]any { return map[string]any{"url": s, "destino": -1} }
	for _, c := range []struct {
		texto  string
		c      *Contenido
		quiero map[string]any
	}{
		{"12", sin, pagina(12)},
		{"0", sin, pagina(0)},
		{"(2)", sin, pagina(2)},
		{"-3", sin, direccion("-3")},
		{"ii", sin, direccion("ii")},
		{"www.example.org", sin, direccion("www.example.org")},
		// La que se llama así, y si ninguna, la que hace ese número.
		{"ii", libro, pagina(2)},
		{"II", libro, pagina(2)},
		{"2", libro, pagina(4)},
		{"3", libro, pagina(3)},
		{"(2)", libro, pagina(2)},
		{"ii (2)", libro, pagina(2)},
		{"https://example.org/PDF_(2)", libro, direccion("https://example.org/PDF_(2)")},
		{"ii (3)", libro, direccion("ii (3)")},
	} {
		if got := destinoEscrito(" "+c.texto+" ", c.c, nil); !reflect.DeepEqual(got, c.quiero) {
			t.Errorf("%q → %v; quería %v", c.texto, got, c.quiero)
		}
	}
	for quiero, e := range map[string]Enlace{
		"5": {Destino: 4}, "ana@example.org": {URL: "mailto:ana@example.org", Destino: -1}, "https://example.org": {URL: "https://example.org", Destino: -1},
	} {
		if got := comoSeEscribe(e, sin, nil); got != quiero {
			t.Errorf("%+v se escribe %q; quería %q", e, got, quiero)
		}
	}
	if got := comoSeEscribe(Enlace{Destino: 1}, libro, nil); got != "ii (2)" {
		t.Errorf("la segunda del libro se escribe %q", got)
	}
}

// Con la herramienta de enlaces, los que hay se ven y se pulsan para cambiarlos; con las
// demás de dibujo, no están.
func TestLosEnlacesSeEditanConSuHerramienta(t *testing.T) {
	c := documentoDePrueba()
	c.Enlaces = []Enlace{{Pagina: 1, Rect: Rect{10, 10, 60, 30}, Destino: 0}, {Pagina: 0, Rect: Rect{100, 700, 200, 720}, URL: "https://example.org", Destino: -1}}
	c.Direcciones = []Enlace{{Pagina: 0, Rect: Rect{100, 600, 200, 620}, URL: "https://escrita.example", Destino: -1}}
	p, w := pantallaConDocumento(t, c, PanelPaginas)
	defer w.Close()
	if !p.barra.PuedeAnotar {
		t.Fatal("el documento de prueba no se puede anotar")
	}
	hoja := p.hojas[0]
	edita := func() *enlaceHoja {
		var x *enlaceHoja
		todos(hoja, func(o fyne.CanvasObject) {
			if e, ok := o.(*enlaceHoja); ok && e.editable {
				x = e
			}
		})
		return x
	}
	if edita() != nil {
		t.Error("con la mano los enlaces se siguen, no se editan")
	}
	pulsables := func() (n int) {
		todos(hoja, func(o fyne.CanvasObject) {
			if e, ok := o.(*enlaceHoja); ok && e.Visible() {
				n++
			}
		})
		return n
	}
	if n := pulsables(); n != 2 {
		t.Errorf("con la mano se pulsan %d: el enlace y la dirección escrita", n)
	}
	p.barra.Herramienta = Rectangulo
	p.sincronizarHojas()
	if edita() != nil {
		t.Error("un enlace bajo el trazo se lo comería")
	}
	p.barra.Herramienta = Enlazar
	p.sincronizarHojas()
	x := edita()
	if x == nil || x.Nombre != "Cambiar o quitar el enlace a https://example.org" || x.Size().Width <= 0 {
		t.Fatalf("con su herramienta sale %+v", x)
	}
	if n := pulsables(); n != 1 {
		t.Errorf("se ofrecen a cambiar %d: la dirección escrita no es un enlace del documento", n)
	}
	if !slices.Contains(enPestana[PestAnotar], Enlazar) {
		t.Error("la herramienta no está en la cinta")
	}
}
