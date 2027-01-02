// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

const papelConLineas = `<div data-sytue-page="" data-width="794" data-height="1123" data-margins="96 96 96 96" data-lineas="seguida 1 1" contenteditable="false" aria-hidden="true"></div>`

// numerosDe son los que se pintan.
func numerosDe(f *Folio) []int {
	secciones, renglones := f.renglonesConNumero()
	sitios := make([]numeracion.SitioDeLinea, len(renglones))
	for i := range renglones {
		sitios[i] = renglones[i].SitioDeLinea
	}
	return numeracion.NumerarLineas(secciones, sitios)
}

func contar(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i + 1
	}
	return out
}

// TestLosNumerosDeLineaDeLaHoja: qué renglones los llevan y dónde caen.
func TestLosNumerosDeLineaDeLaHoja(t *testing.T) {
	const marca = `<div data-sytue-hoja="pagina" data-width="1123" data-height="794" data-margins="96 96 96 120" data-lineas="seccion 5 1" contenteditable="false" style="page-break-before:always;break-before:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"></div>`
	for nombre, c := range map[string]struct {
		html   string
		quiero []int
	}{
		"sin ellos":            {`<p>a</p>`, nil},
		"cada renglón":         {papelConLineas + `<h1>a</h1><p>b<br>c</p><p></p><ul><li>d</li></ul>`, contar(5)},
		"ni raya ni tabla":     {papelConLineas + `<p>a</p><hr><table><tbody><tr><td>b</td></tr></tbody></table><p>c</p>`, contar(2)},
		"ni un cuadro":         {papelConLineas + `<div data-marco="" style="width:200px;"><p>a</p></div><p>c</p>`, contar(1)},
		"ni encabezado ni pie": {papelConLineas + `<div data-doc-header="">e</div><p>c</p><div data-doc-footer="">p</div>`, contar(1)},
		"uno que no los lleva": {papelConLineas + `<p>a</p><p style="--sytue-lineas:no">b</p><p>c</p>`, contar(2)},
		"de cinco en cinco":    {papelConLineas + `<p>a</p>` + marca + strings.Repeat(`<p>b</p>`, 6), []int{1, 0, 0, 0, 0, 5, 0}},
	} {
		f := folioCon(t, c.html)
		if !f.editable() {
			t.Errorf("%s: el documento queda en solo lectura", nombre)
		}
		if hay := numerosDe(f); !slices.Equal(hay, c.quiero) {
			t.Errorf("%s: %v y no %v", nombre, hay, c.quiero)
		}
	}
	// En la segunda sección, más ancha y con más margen, van a la distancia de su texto.
	f := folioCon(t, papelConLineas+`<p>a</p>`+marca+`<p>b</p>`)
	_, rs := f.renglonesConNumero()
	for i, r := range rs {
		if hay := f.cajas[i+1].izq - r.x; rs[0].Pagina == rs[1].Pagina || hay != numeracion.SeparaLinea {
			t.Errorf("el %d.º está a %v de su texto", i+1, hay)
		}
	}
	// Y en unas columnas, al lado de la suya.
	f = folioCon(t, papelConLineas+`<div class="sytue-cols" data-cols="2" style="column-count: 2; column-gap: 2em;"><p>a</p><p>b</p></div>`)
	_, rs = f.renglonesConNumero()
	if len(rs) != 2 || rs[0].base != rs[1].base || f.cajas[len(f.cajas)-1].izq-rs[1].x != numeracion.SeparaLineaEntreColumna {
		t.Errorf("en las columnas: %v", rs)
	}
}

// TestPonerNumerosDeLinea: los de la sección del cursor, que se guardan con su paso de deshacer, y el
// párrafo que los quita y los devuelve.
func TestPonerNumerosDeLinea(t *testing.T) {
	f := folioCon(t, `<p>a</p><p>b</p>`)
	p := f.Pagina()
	p.Lineas = numeracion.LeerLineas("pagina 1 3")
	f.GuardarPagina(p)
	if !strings.Contains(f.doc.HTML(), `data-margins="96 96 96 96" data-lineas="pagina 1 3" contenteditable`) || !slices.Equal(numerosDe(f), []int{3, 4}) {
		t.Fatalf("%v\n%s", numerosDe(f), f.doc.HTML())
	}
	f.cur, f.anc = punto{0, 0}, punto{0, 0}
	f.Mandar(editor.SinNumerosDeLinea, "")
	if !strings.Contains(f.doc.HTML(), `<p style="--sytue-lineas: no;`) || !slices.Equal(numerosDe(f), []int{3}) {
		t.Fatalf("%v\n%s", numerosDe(f), f.doc.HTML())
	}
	// Con uno que los lleva y otro que no, se los quita a los dos; y a la siguiente, se los devuelve.
	f.anc, f.cur = punto{0, 0}, punto{1, 1}
	f.Mandar(editor.SinNumerosDeLinea, "")
	if n := strings.Count(f.doc.HTML(), "--sytue-lineas"); n != 2 {
		t.Fatalf("los quita en %d\n%s", n, f.doc.HTML())
	}
	f.Mandar(editor.SinNumerosDeLinea, "")
	if strings.Contains(f.doc.HTML(), "--sytue-lineas") {
		t.Fatal(f.doc.HTML())
	}
	for range 4 {
		f.Mandar(editor.Deshacer, "")
	}
	if strings.Contains(f.doc.HTML(), "lineas") || len(numerosDe(f)) != 0 {
		t.Fatalf("al deshacer quedan\n%s", f.doc.HTML())
	}
}
