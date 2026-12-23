// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestCompararHastaDonde(t *testing.T) {
	t.Parallel()
	for _, c := range [][5]int{
		{5, 5, 5, 5, 0},
		{3, 10, 5, 5, 3},
		{5, 5, 3, 10, 3},
		{5, 5, 8, 10, 8}, // el corto está entero
		{6, 10, 4, 10, 4},
		{4, 10, 6, 10, 4},
	} {
		if n := paginasEnComun(c[0], c[1], c[2], c[3]); n != c[4] {
			t.Errorf("%v: %d", c, n)
		}
	}
	// Lo de las páginas que no se han leído en los dos no entra.
	pieza := func(s string, tipo pdfName) piezaComparada {
		return piezaComparada{&piezaDePagina{tipo: tipo}, []palabraPuesta{{texto: s}}}
	}
	l := &ladoComparado{leidas: 2, sinTexto: []int{1, 2, 3}, imagenes: []imagenComparada{{pagina: 1}, {pagina: 2}}, paginas: []paginaComparada{
		{piezas: []piezaComparada{pieza("cabecera", etArtefacto), pieza("uno", etParrafo)}}, {piezas: []piezaComparada{pieza("dos", etParrafo)}}, {piezas: []piezaComparada{pieza("tres", etParrafo)}},
	}}
	l.juntar(&cotejo{claves: map[string]int32{}})
	if s := palabrasSeguidas(l.palabras); s != "uno dos" || len(l.claves) != 2 || palabrasSeguidas(l.paginas[0].adornos) != "cabecera" || !slices.Equal(l.sinTexto, []int{1, 2}) || len(l.imagenes) != 1 {
		t.Errorf("%q, cabeceras %q, sin texto %v, %d imágenes", s, palabrasSeguidas(l.paginas[0].adornos), l.sinTexto, len(l.imagenes))
	}
}

// escritaEn es una hoja escrita en una letra que dice qué caracteres son sus códigos, desde la A.
func escritaEn(t *testing.T, letras, contenido string) *PDFDoc {
	t.Helper()
	pares := make([]string, 0, len(letras))
	for i, r := range []rune(letras) {
		pares = append(pares, fmt.Sprintf("<%02X> <%04X>", 'A'+i, r))
	}
	tu := fmt.Sprintf("begincmap 1 begincodespacerange <00> <FF> endcodespacerange %d beginbfchar %s endbfchar endcmap", len(pares), strings.Join(pares, " "))
	return reabrir(t, pdfConContenido(t, contenido, "/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 5 0 R >> >> >>", flujoPDF("", []byte(tu))))
}

// En chino cada carácter es una palabra: se dice cuál cambia, y se lee sin espacios.
func TestCompararSinEspacios(t *testing.T) {
	t.Parallel()
	hoja := func(renglones ...string) *PDFDoc {
		return escritaEn(t, "月租金壹贰元。a", lineas("F1", 10, 20, 60, 12, renglones...))
	}
	c := sale(t, hoja("ABCDFG"), hoja("ABCEFG"), "1-1(1) | texto cambiado «壹»→«贰»")
	x := c.Cambios[0]
	if x.Antes != "月租金" || x.Despues != "元。" {
		t.Errorf("al lado: %q y %q", x.Antes, x.Despues)
	}
	if z := x.A.Sitios[0].Zonas; len(z) != 1 || z[0][0] < 30 || z[0][2]-z[0][0] > 12 {
		t.Errorf("la zona de una letra: %v", z)
	}
	// Con letras latinas pegadas, lo latino va junto.
	sale(t, hoja("ABHHC"), hoja("ABHC"), "1-1(1) | texto cambiado «aa»→«a»")
}

func TestCompararComoSeEscribe(t *testing.T) {
	t.Parallel()
	for _, igual := range [][]string{{"o\ufb01cina", "oficina", "o\u00adfi\u200bcina", "o fi\u00a0cina"}, {"1 000", "1000", "1\u202f000"}} {
		for _, s := range igual[1:] {
			if comoSeCompara(s) != comoSeCompara(igual[0]) {
				t.Errorf("%q y %q", igual[0], s)
			}
		}
	}
	if comoSeCompara("Renta") == comoSeCompara("renta") {
		t.Error("las mayúsculas sí cuentan")
	}
	// La «fi» en una letra, y las formas de presentación del árabe, se enseñan como se escriben.
	c := ladoALado(t, escritaEn(t, "ﻋﻠ", lineas("F1", 10, 20, 60, 12, "AB")), escritaEn(t, "x", lineas("F1", 10, 20, 60, 12, "A")))
	if len(c.Cambios) != 1 || strings.ContainsFunc(c.Cambios[0].A.Texto, func(r rune) bool { return r > 0xFB00 }) {
		t.Errorf("%+v", c.Cambios)
	}
}

// Una página cuyo texto se ve y no se puede leer se dice, en el lado que es.
func TestCompararPaginasSinTexto(t *testing.T) {
	t.Parallel()
	clara := lineas("F1", 10, 50, 600, 12, "La renta mensual asciende a mil doscientos euros")
	trazos := strings.Repeat("0 0 m 5 9 l 9 2 l 3 3 l h f\n", 400)
	c := ladoALado(t, variasHojas(t, clara, trazos), variasHojas(t, clara, clara))
	if !slices.Equal(c.SinTextoA, []int{2}) || len(c.SinTextoB) != 0 {
		t.Errorf("sin texto: %v y %v", c.SinTextoA, c.SinTextoB)
	}
}

// Entre páginas que empiezan igual y también cambian por dentro, la que falta es una entera.
func TestCompararDondeEmpiezaLoQueFalta(t *testing.T) {
	t.Parallel()
	ficha := func(nombre, nota string) string {
		return lineas("F1", 10, 50, 600, 12, "Ficha de inscripcion del alumno en el curso", "Alumno "+nombre, "Nota "+nota)
	}
	ana, blas, cruz, otra := ficha("Ana", "siete"), ficha("Blas", "ocho"), ficha("Cruz", "nueve"), ficha("Cruz", "diez")
	const dice = "Ficha de inscripcion del alumno en el curso Alumno Blas Nota ocho"
	sale(t, variasHojas(t, ana, blas, cruz), variasHojas(t, ana, otra),
		"1-1 2-0n(1) 3-2(1) | texto quitado «"+dice+"»→«» | texto cambiado «nueve»→«diez»")
	sale(t, variasHojas(t, ana, otra), variasHojas(t, ana, blas, cruz),
		"1-1 0-2n(1) 2-3(1) | texto anadido «»→«"+dice+"» | texto cambiado «diez»→«nueve»")
	// Y entre renglones, uno entero.
	lista := func(rs ...string) *PDFDoc { return variasHojas(t, lineas("F1", 10, 50, 600, 12, rs...)) }
	const uno, dos, tres = "Pago del mes de enero hecho", "Pago del mes de febrero hecho", "Pago del mes de marzo hecho"
	sale(t, lista(uno, dos, tres), lista(uno, tres), "1-1(1) | texto quitado «"+dos+"»→«»")
	sale(t, lista(uno, tres), lista(uno, dos, tres), "1-1(1) | texto anadido «»→«"+dos+"»")
}
