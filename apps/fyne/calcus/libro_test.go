// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// TestElHTMLDeLaCeldaEsElDeLaWeb son los casos de `parseCell`/`renderCellHtml`,
// `escapeHtml` y `stripHtml`: el envoltorio va en el orden alineación → negrita →
// cursiva, y leer y volver a escribir es la identidad.
func TestElHTMLDeLaCeldaEsElDeLaWeb(t *testing.T) {
	for _, html := range []string{
		"x",
		"<b>x</b>",
		"<i>x</i>",
		"<b><i>x</i></b>",
		`<div style="text-align: center;">x</div>`,
		`<div style="text-align: right;"><b><i>a &amp; b</i></b></div>`,
	} {
		if got := leerCelda(html).html(); got != html {
			t.Errorf("%q leído y vuelto a escribir da %q", html, got)
		}
	}
	// `parseCell` es tolerante con lo que llega de fuera: mayúsculas y sin espacio.
	if p := leerCelda(`<DIV style="text-align:right">x</DIV>`); p.alinear != "right" || p.dentro != "x" {
		t.Errorf("la alineación sin espacio y en mayúsculas se lee como %+v", p)
	}
	if got := escaparHTML(`a<b>&"c"`); got != "a&lt;b&gt;&amp;&quot;c&quot;" {
		t.Errorf("escapeHtml da %q", got)
	}
	if got := textoPlano("<b>a &amp;lt; b&nbsp;&quot;c&quot;</b>"); got != `a &lt; b "c"` {
		t.Errorf("stripHtml da %q: `&amp;lt;` tiene que quedarse en `&lt;`, no bajar a `<`", got)
	}
	if got := conTexto("<b>viejo</b>", "a<b"); got != "<b>a&lt;b</b>" {
		t.Errorf("escribir sobre una celda en negrita da %q", got)
	}
	if got := conTexto("<b>viejo</b>", "  "); got != "" {
		t.Errorf("vaciar una celda con formato da %q y la web la borra", got)
	}
	for html, quiero := range map[string]bool{
		"<b>x</b>": true, "a &amp; b": true, "a&nbsp;b": true, "=A1&amp;&quot;x&quot;": true,
		"<u>x</u>": true, "x<br>y": true, "<b><u>x</u></b>": true, `a <span style="color: rgb(255, 0, 0);">b</span>`: true,
		"caf&eacute;": false, "&#39;": false, `<img src="x">`: false, "<div>x</div>y": false,
	} {
		if got := celdaEntendida(html); got != quiero {
			t.Errorf("celdaEntendida(%q) = %v", html, got)
		}
	}
}

// TestDeshacerSonFotos: cada cambio es un paso, deshacer y rehacer van y vuelven, y
// escribir tras deshacer tira el futuro. Es `sheets/historial.ts` caso a caso.
func TestDeshacerSonFotos(t *testing.T) {
	l := NuevoLibro()
	l.Escribir(0, 0, "1")
	l.Escribir(0, 0, "2")
	l.Escribir(0, 0, "2") // no cambia nada: no gasta un paso
	l.Vaciar(0, 0, 3, 3)
	if !l.Deshacer() || l.Crudo(0, 0) != "2" {
		t.Fatalf("deshacer el vaciado deja %q", l.Crudo(0, 0))
	}
	if !l.Deshacer() || l.Crudo(0, 0) != "1" {
		t.Fatalf("deshacer «2» deja %q: escribir lo mismo ha gastado un paso", l.Crudo(0, 0))
	}
	if !l.Rehacer() || l.Crudo(0, 0) != "2" {
		t.Fatalf("rehacer deja %q", l.Crudo(0, 0))
	}
	l.Escribir(1, 0, "nuevo")
	if l.PuedeRehacer() {
		t.Error("escribir tras deshacer ha dejado un futuro que ya no existe")
	}
	// El motor vuelve con la foto: una fórmula ve el valor restaurado.
	l.Escribir(2, 0, "=A1*10")
	l.Escribir(0, 0, "5")
	l.Deshacer()
	if got := l.Texto(2, 0); got != "20" {
		t.Errorf("tras deshacer, `=A1*10` da %q y A1 vuelve a ser 2", got)
	}
	// El tope.
	for i := range 2 * TopeHistorial {
		l.Escribir(3, 3, formula.FormatNumber(float64(i)))
	}
	n := 0
	for l.Deshacer() {
		n++
	}
	if n != TopeHistorial {
		t.Errorf("se han podido deshacer %d pasos y el tope es %d", n, TopeHistorial)
	}
}

// TestLasHojasSeAnadenDuplicanMuevenYBorran: las cinco operaciones de la barra de
// hojas, con los nombres que pone la web y el motor al día: una fórmula que apunta a
// una hoja que todavía no existe tiene que ver lo que se escriba en ella al crearla.
func TestLasHojasSeAnadenDuplicanMuevenYBorran(t *testing.T) {
	l := NuevoLibroCon([]string{"Datos"}, 0)
	l.Escribir(0, 0, "=Otra!A1+1")
	l.Anadir("Otra")
	if l.Activa() != 1 || l.Hoja() != "Otra" {
		t.Fatalf("la hoja nueva no es la activa: %d %q", l.Activa(), l.Hoja())
	}
	l.Escribir(0, 0, "41")
	l.Activar(0)
	if got := l.Texto(0, 0); got != "42" {
		t.Errorf("tras crear «Otra», `=Otra!A1+1` da %q", got)
	}

	l.Duplicar()
	l.Activar(0)
	l.Duplicar()
	if got := l.Hojas(); !slices.Equal(got, []string{"Datos", "Datos (3)", "Datos (2)", "Otra"}) {
		// Duplicar pone la copia JUSTO DETRÁS de la activa, y la copia pasa a serlo.
		t.Errorf("tras duplicar dos veces las hojas son %v", got)
	}
	if l.Crudo(0, 0) != "=Otra!A1+1" {
		t.Errorf("la hoja duplicada no trae las celdas: A1 es %q", l.Crudo(0, 0))
	}

	l.Renombrar(1, "  Resumen  ")
	l.Renombrar(1, "")
	if l.Hojas()[1] != "Resumen" {
		t.Errorf("renombrar recorta y no acepta el vacío: %v", l.Hojas())
	}

	l.Activar(3) // «Otra»
	l.Mover(3, 0)
	if l.Hojas()[0] != "Otra" || l.Hoja() != "Otra" {
		t.Errorf("mover la hoja activa al principio deja %v con la activa en %q", l.Hojas(), l.Hoja())
	}

	for len(l.Hojas()) > 1 {
		l.Borrar()
	}
	l.Borrar()
	if len(l.Hojas()) != 1 {
		t.Error("se ha podido borrar la última hoja")
	}
	for l.Deshacer() {
	}
	if got := l.Hojas(); !slices.Equal(got, []string{"Datos"}) {
		t.Errorf("deshaciendo todo se vuelve a %v y no al libro del principio", got)
	}
}

// TestElResumenEsElDeLaWeb son los casos de `selectionStats` en
// `packages/office/test/sheets-format.test.ts`, uno a uno.
func TestElResumenEsElDeLaWeb(t *testing.T) {
	for _, c := range []struct {
		vals []formula.Value
		e    Estadisticas
		ok   bool
	}{
		{[]formula.Value{1.0, 2.0, 3.0, "texto", ""}, Estadisticas{Recuento: 4, Numeros: 3, Suma: 6, Media: 2, Min: 1, Max: 3}, true},
		{[]formula.Value{10.0, formula.ErrDiv0, true, ""}, Estadisticas{Recuento: 3, Numeros: 1, Suma: 10, Media: 10, Min: 10, Max: 10}, true},
		{[]formula.Value{5.0, -2.0, "x", 0.0}, Estadisticas{Recuento: 4, Numeros: 3, Suma: 3, Media: 1, Min: -2, Max: 5}, true},
		{[]formula.Value{"a", "b"}, Estadisticas{}, false},
		{nil, Estadisticas{}, false},
		{[]formula.Value{1.0, 1.0, 0.0}, Estadisticas{Recuento: 3, Numeros: 3, Suma: 2, Media: 0.666667, Min: 0, Max: 1}, true},
		{[]formula.Value{1e12, 1e12}, Estadisticas{Recuento: 2, Numeros: 2, Suma: 2e12, Media: 1e12, Min: 1e12, Max: 1e12}, true},
	} {
		e, ok := resumenDe(c.vals)
		if ok != c.ok || math.Abs(e.Media-c.e.Media) > 1e-12 {
			t.Errorf("resumen de %v = (%+v, %v) y la web da (%+v, %v)", c.vals, e, ok, c.e, c.ok)
		}
		e.Media = c.e.Media
		if e != c.e {
			t.Errorf("resumen de %v = %+v y la web da %+v", c.vals, e, c.e)
		}
	}
}

// TestPegarDesplazaLasFormulas: lo copiado dentro de Calcus se pega con las
// referencias relativas movidas; lo que llega de fuera es texto; cortar mueve; y todo
// en un solo paso de deshacer.
func TestPegarDesplazaLasFormulas(t *testing.T) {
	c := lienzoDePrueba()
	r := c.Rejilla
	c.Libro.Escribir(0, 0, "1")
	c.Libro.Escribir(0, 1, "2")
	c.Libro.Escribir(1, 0, "=A1+$A$1")
	r.Seleccionar(1, 0, false)
	r.Copiar(nil, false)
	if r.copiado.tsv != "2" {
		t.Errorf("al portapapeles va lo que se ve (2) y ha ido %q", r.copiado.tsv)
	}
	r.Seleccionar(1, 1, false)
	r.Pegar(r.copiado.tsv, false)
	if got := c.Libro.Crudo(1, 1); got != "=A2+$A$1" {
		t.Errorf("`=A1+$A$1` pegada una fila más abajo es %q", got)
	}
	if got := c.Libro.Texto(1, 1); got != "3" {
		t.Errorf("y vale %q", got)
	}
	r.Seleccionar(2, 1, false)
	r.Pegar(r.copiado.tsv, true)
	if got := c.Libro.Crudo(2, 1); got != "2" {
		t.Errorf("pegar solo valores deja %q", got)
	}

	// De fuera: TSV con dos filas y el salto final que añaden los portapapeles.
	r.Seleccionar(3, 3, false)
	r.Pegar("a\tb<c\nd\te\n", false)
	if c.Libro.Crudo(4, 3) != "b<c" || c.Libro.HTML(4, 3) != "b&lt;c" || c.Libro.Crudo(4, 4) != "e" {
		t.Errorf("el TSV de fuera se ha pegado mal: %q %q", c.Libro.HTML(4, 3), c.Libro.Crudo(4, 4))
	}
	if c1, f1, c2, f2 := r.Rango(); c1 != 3 || f1 != 3 || c2 != 4 || f2 != 4 {
		t.Errorf("lo pegado queda seleccionado: %d,%d–%d,%d", c1, f1, c2, f2)
	}
	c.Deshacer(false)
	if c.Libro.Crudo(3, 3) != "" || c.Libro.Crudo(4, 4) != "" {
		t.Error("deshacer no ha quitado el bloque pegado de una vez")
	}

	// Cortar es mover.
	r.Seleccionar(0, 0, false)
	r.Copiar(nil, true)
	r.Seleccionar(5, 5, false)
	r.Pegar(r.copiado.tsv, false)
	if c.Libro.Crudo(0, 0) != "" || c.Libro.Crudo(5, 5) != "1" {
		t.Errorf("cortar y pegar deja el origen %q y el destino %q", c.Libro.Crudo(0, 0), c.Libro.Crudo(5, 5))
	}
}

// TestUnTextoForzadoSeLeeSinElApostrofo: «007» se guarda como «'007» para que siga siendo un
// texto; en la celda se lee «007», no cuenta como número y al editarla se ve el apóstrofo.
func TestUnTextoForzadoSeLeeSinElApostrofo(t *testing.T) {
	l := NuevoLibro()
	l.Escribir(0, 0, "'007")
	l.Escribir(0, 1, "5")
	l.Escribir(0, 2, "=SUM(A1:A2)")
	l.Escribir(1, 0, "'=1+1")
	l.PonerFormatoNumero("thousands", "", 0, 0, 0, 0)
	for _, c := range []struct {
		c, f   int
		quiero string
	}{{0, 0, "007"}, {0, 2, "5"}, {1, 0, "=1+1"}} {
		if got := l.Texto(c.c, c.f); got != c.quiero {
			t.Errorf("%s enseña %q; tenía que ser %q", fmt.Sprint(c.c, ",", c.f), got, c.quiero)
		}
	}
	if got := l.Crudo(0, 0); got != "'007" {
		t.Errorf("al editarla se ve %q", got)
	}
}

// TestCombinarElContenidoJuntaLoQueSeLeia: junta lo que se leía en las celdas, no sus
// fórmulas, y una sola se queda como estaba.
func TestCombinarElContenidoJuntaLoQueSeLeia(t *testing.T) {
	l := NuevoLibro()
	l.Escribir(0, 0, "'007")
	l.Escribir(1, 0, "=1+1")
	l.Escribir(0, 2, "=2+2")
	l.CombinarContenido(0, 0, 1, 0)
	l.CombinarContenido(0, 2, 1, 2)
	if a, b := l.Crudo(0, 0), l.Crudo(0, 2); a != "007 2" || b != "=2+2" {
		t.Errorf("queda %q y %q; tenían que ser «007 2» y «=2+2»", a, b)
	}
}

// TestUnaMascaraAdmiteLosCaracteresDeExcel: 255, como un código de formato de Excel.
func TestUnaMascaraAdmiteLosCaracteresDeExcel(t *testing.T) {
	m := `0"` + strings.Repeat("x", 252) + `"`
	if f, ok := (formatoCrudo{ID: "custom", Mascara: &m}).sanear(); !ok || f.Mascara != m {
		t.Errorf("queda en %d caracteres", len(f.Mascara))
	}
}
