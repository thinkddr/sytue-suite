// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElNombreDeLaTarjetaVaEnDosLineas: el `line-clamp-2 break-words` de `Portada.tsx`.
// Todas las portadas son el mismo glifo y el nombre es lo único que distingue un PDF de
// otro: en una línea, «Factura 2026-0412 — Suministros…» se quedaba en «Factura
// 2026-0412 …» a 1280. En fila reserva las dos líneas (186, medido en Chromium el
// 2026-11-29); en la columna única del teléfono cada tarjeta mide lo que su nombre.
// VISTO EN ROJO con el nombre truncado en una línea.
func TestElNombreDeLaTarjetaVaEnDosLineas(t *testing.T) {
	largo := api.File{ID: "l", Name: "Factura 2026-0412 — Suministros Industriales del Norte, S. L. (rectificativa).pdf"}
	corto := api.File{ID: "c", Name: "Modelo 303.pdf"}
	tl, tc := nuevaTarjetaPDF(largo, "PDF", "es", nil), nuevaTarjetaPDF(corto, "PDF", "es", nil)

	lineas := ui.LineasDe(parrafoNombre(tl.nombre, color.NRGBA{}), editor.AnchoTextoTesela(192))
	if len(lineas) != editor.LineasTituloTesela || !strings.HasSuffix(lineas[1], "…") || strings.Contains(lineas[0], "…") {
		t.Fatalf("el nombre largo se reparte en %q; quiero dos líneas y solo la segunda con elipsis", lineas)
	}
	if strings.Contains(strings.Join(lineas, ""), ".pdf") {
		t.Errorf("el nombre enseña la extensión: %q", lineas)
	}
	if got := tc.altoSuelto(312); got != 164 {
		t.Errorf("«Modelo 303» sola en su fila mide %g; la web, 164", got)
	}
	if got := tl.altoSuelto(312); got != 186 {
		t.Errorf("el nombre largo solo en su fila mide %g; la web, 186", got)
	}

	// A 360 (una columna) cada una mide lo suyo y van a `gap-4` una de otra.
	p, w := portadaMontada(t, fyne.NewSize(360, 800))
	defer w.Close()
	p.Portada.Lista = []api.File{corto, largo, corto}
	p.Portada.Recomponer()
	w.Resize(fyne.NewSize(360, 801))
	w.Resize(fyne.NewSize(360, 800))
	ts := p.Portada.marco.tarjetas
	if len(ts) != 3 {
		t.Fatalf("hay %d tarjetas", len(ts))
	}
	if ts[0].Size().Height != 164 || ts[1].Size().Height != 186 {
		t.Errorf("a una columna miden %g y %g; quiero 164 y 186", ts[0].Size().Height, ts[1].Size().Height)
	}
	if d := absoluta(ts[1]).Y - absoluta(ts[0]).Y; d != 164+rejillaPDF.Hueco {
		t.Errorf("la segunda empieza a %g de la primera; quiero su alto más el hueco", d)
	}
	if d := absoluta(ts[2]).Y - absoluta(ts[1]).Y; d != 186+rejillaPDF.Hueco {
		t.Errorf("la tercera empieza a %g de la segunda; quiero su alto más el hueco", d)
	}
}

// TestSinPDFNoHayFiltro: con la lista cargada y sin un solo PDF no hay nada que filtrar,
// y el campo sobre el vacío era cromo que no hacía nada. Cargando, con PDF o tras un
// fallo sí va, con la lupa del filtro de las otras portadas de Office.
// VISTO EN ROJO con el filtro siempre a la vista.
func TestSinPDFNoHayFiltro(t *testing.T) {
	p, w := portadaMontada(t, fyne.NewSize(1280, 800))
	defer w.Close()
	po := p.Portada
	conFiltro := func() bool { return slices.Contains(po.vista.Objects, fyne.CanvasObject(po.filtro)) }
	if !conFiltro() {
		t.Fatal("con PDF recientes falta el filtro")
	}
	if po.filtro.Icono != iconos.Buscar {
		t.Errorf("el filtro lleva el icono %v; quiero la lupa", po.filtro.Icono)
	}
	po.Lista = []api.File{}
	po.Recomponer()
	if conFiltro() {
		t.Error("sin un solo PDF el filtro sigue a la vista")
	}
	// El vacío sube a donde acaba la fila, que ya solo mide el encabezado.
	if c := po.marco.cuerpo; c == nil {
		t.Error("sin PDF falta el estado vacío")
	}
	po.Lista = nil // cargando
	po.Recomponer()
	if !conFiltro() {
		t.Error("cargando falta el filtro: aún no se sabe que no haya PDF")
	}
	po.Lista, po.Fallo = []api.File{}, true
	po.Recomponer()
	if !conFiltro() {
		t.Error("tras un fallo falta el filtro: no se sabe que no haya PDF")
	}
}
