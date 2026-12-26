// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// turnos son los campos de una página en el orden del tabulador, y la clave de cada uno.
func turnos(d *PDFDoc, pagina int) (nombres []string, ordenes []int) {
	type turno struct {
		nombre string
		orden  int
	}
	var ts []turno
	for _, c := range d.CamposDelFormulario() {
		for _, s := range c.Sitios {
			if s.Pagina == pagina {
				ts = append(ts, turno{c.Nombre, s.Orden})
			}
		}
	}
	slices.SortFunc(ts, func(a, b turno) int { return a.orden - b.orden })
	for _, x := range ts {
		nombres, ordenes = append(nombres, x.nombre), append(ordenes, x.orden)
	}
	return nombres, ordenes
}

func ordenarCampos(t *testing.T, doc *PDFDoc, ordenes ...OrdenDePagina) *PDFDoc {
	t.Helper()
	out, err := OrdenarCamposPDF(doc, ordenes)
	if err != nil {
		t.Fatalf("OrdenarCamposPDF: %v", err)
	}
	return abrir(t, out)
}

func TestOrdenarLosCampos(t *testing.T) {
	// Dos filas de dos, y un enlace en medio de la lista.
	doc := reabrir(t, formularioDe(t,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (abajo2) /Rect [200 100 300 120] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (arriba2) /Rect [200 200 300 220] >>`,
		`<< /Type /Annot /Subtype /Link /Rect [10 10 20 20] /A << /S /URI /URI (https://example.org) >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (abajo1) /Rect [20 100 120 120] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (arriba1) /Rect [20 200 120 220] >>`,
	))
	ver := func(d *PDFDoc, quiero string) {
		t.Helper()
		if n, _ := turnos(d, 0); strings.Join(n, " ") != quiero {
			t.Errorf("van %q, quiero %s", n, quiero)
		}
	}
	ver(doc, "abajo2 arriba2 abajo1 arriba1")
	_, ordenes := turnos(doc, 0)
	mano := ordenarCampos(t, doc, OrdenDePagina{Modo: "mano", Orden: []int{ordenes[3], ordenes[0], ordenes[2], ordenes[1]}})
	ver(mano, "arriba1 abajo2 abajo1 arriba2")
	if a := arrayResuelto(mano, mano.paginas[0].dict["Annots"]); len(a) != 5 || numDeRef(a[2]) != 7 || mano.paginas[0].dict["Tabs"] != pdfName("W") {
		t.Errorf("lo que no es un campo se mueve: %v, /Tabs %v", a, mano.paginas[0].dict["Tabs"])
	}
	// Los que no se nombran se quedan en su puesto.
	ver(ordenarCampos(t, doc, OrdenDePagina{Modo: "mano", Orden: []int{ordenes[3], ordenes[1]}}), "abajo2 arriba1 abajo1 arriba2")
	filas := ordenarCampos(t, mano, OrdenDePagina{Modo: "filas"})
	ver(filas, "arriba1 arriba2 abajo1 abajo2")
	ver(ordenarCampos(t, filas, OrdenDePagina{Modo: "columnas"}), "arriba1 abajo1 arriba2 abajo2")
	// Y así van también para quien no sabe de filas: en la lista y con /W.
	if a := arrayResuelto(filas, filas.paginas[0].dict["Annots"]); numDeRef(a[0]) != 9 || numDeRef(a[1]) != 6 || filas.paginas[0].dict["Tabs"] != pdfName("W") {
		t.Errorf("por filas queda %v, /Tabs %v", a, filas.paginas[0].dict["Tabs"])
	}
	// De unas filas que solo dice /Tabs a a mano, se parte del orden que se veía.
	filas = reabrir(t, formularioEn(t, "/Tabs /R",
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (abajo1) /Rect [20 100 120 120] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (arriba2) /Rect [200 200 300 220] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (abajo2) /Rect [200 100 300 120] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (arriba1) /Rect [20 200 120 220] >>`,
	))
	ver(filas, "arriba1 arriba2 abajo1 abajo2")
	_, ordenes = turnos(filas, 0)
	ver(ordenarCampos(t, filas, OrdenDePagina{Modo: "mano", Orden: []int{ordenes[1], ordenes[0], ordenes[2], ordenes[3]}}), "arriba2 arriba1 abajo1 abajo2")
}

// Cada página, la suya: con las dos a la vez, los números son los del documento de partida.
func TestOrdenarVariasPaginas(t *testing.T) {
	doc := formularioDeSitios(t)
	_, una := turnos(doc, 0)
	_, dos := turnos(doc, 1)
	slices.Reverse(una)
	slices.Reverse(dos)
	antes, _ := turnos(doc, 0)
	antes1, _ := turnos(doc, 1)
	con := ordenarCampos(t, doc, OrdenDePagina{Pagina: 0, Modo: "mano", Orden: una}, OrdenDePagina{Pagina: 1, Modo: "mano", Orden: dos})
	hay, _ := turnos(con, 0)
	hay1, _ := turnos(con, 1)
	slices.Reverse(antes)
	slices.Reverse(antes1)
	if !slices.Equal(hay, antes) || !slices.Equal(hay1, antes1) {
		t.Errorf("van %q y %q, quiero %q y %q", hay, hay1, antes, antes1)
	}
}

// En una hoja girada, las filas son las que se ven.
func TestOrdenarUnaPaginaGirada(t *testing.T) {
	campos := []string{
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (d) /Rect [300 300 320 400] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (c) /Rect [100 300 120 400] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (b) /Rect [300 100 320 200] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (a) /Rect [100 100 120 200] >>`,
	}
	for giro, quiero := range map[int][2]string{0: {"c d a b", "c a d b"}, 90: {"a c b d", "a b c d"}, 180: {"b a d c", "b d a c"}, 270: {"d b c a", "d c b a"}} {
		doc := reabrir(t, formularioEn(t, fmt.Sprintf("/Rotate %d", giro), campos...))
		for i, modo := range []string{"filas", "columnas"} {
			if n, _ := turnos(ordenarCampos(t, doc, OrdenDePagina{Modo: modo}), 0); strings.Join(n, " ") != quiero[i] {
				t.Errorf("girada %d, por %s van %q, quiero %s", giro, modo, n, quiero[i])
			}
		}
	}
}

func TestUnOrdenQueNoVale(t *testing.T) {
	doc := formularioDeSitios(t)
	_, dos := turnos(doc, 1)
	_, una := turnos(doc, 0)
	for _, o := range []OrdenDePagina{
		{Modo: "raro"},
		{Pagina: 2, Modo: "filas"},
		{Pagina: -1, Modo: "filas"},
		{Modo: "mano", Orden: dos},
		{Modo: "mano", Orden: []int{una[0], una[0]}},
	} {
		if _, err := OrdenarCamposPDF(doc, []OrdenDePagina{o}); err == nil {
			t.Errorf("%+v tenía que fallar", o)
		}
	}
	if _, err := OrdenarCamposPDF(doc, nil); err == nil {
		t.Error("sin nada que ordenar tenía que fallar")
	}
}
