// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdf/pdftest"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// comoSeLleva es la hoja en una línea por pieza, para compararla de un vistazo.
func comoSeLleva(t *testing.T, d *PDFDoc, op pdfoficina.Opciones, paginas ...int) string {
	t.Helper()
	if len(paginas) == 0 {
		paginas = []int{0}
	}
	doc, err := d.ParaOficina(paginas, op)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for i, h := range doc.Hojas {
		if i > 0 {
			out = append(out, "--")
		}
		for _, p := range h.Fondo {
			out = append(out, "fondo "+piezaEnLinea(p))
		}
		for _, p := range h.Piezas {
			out = append(out, piezaEnLinea(p))
		}
	}
	return strings.ReplaceAll(strings.Join(out, "\n"), refluLargo+" "+refluLargo+" y se acaba aqui.", "PROSA")
}

func piezaEnLinea(p pdfoficina.Pieza) string {
	caja := strings.ReplaceAll(fmt.Sprintf("%.0f", p.Caja), "-0", "0")
	var b strings.Builder
	b.WriteString(string(p.Papel) + string(p.Clase))
	if p.Nivel > 0 {
		fmt.Fprint(&b, p.Nivel)
	}
	if p.Alinear != "" {
		b.WriteString(" " + string(p.Alinear))
	}
	if p.Giro != 0 {
		fmt.Fprintf(&b, " @%g", p.Giro)
	}
	if p.Relleno != "" {
		b.WriteString(" #" + p.Relleno)
	}
	switch p.Clase {
	case pdfoficina.Tabla:
		fmt.Fprintf(&b, " %s %.0f", caja, p.Anchos)
		for _, f := range p.Filas {
			fmt.Fprintf(&b, "\n  %.0f", f.Alto)
			if f.Titulo {
				b.WriteString("T")
			}
			for _, c := range f.Celdas {
				b.WriteString(" |" + celdaEnLinea(c))
			}
		}
		return b.String()
	case pdfoficina.Figura:
		fmt.Fprintf(&b, " %s %s %dx%d %s", caja, p.Imagen.Tipo, p.Imagen.Ancho, p.Imagen.Alto, p.Alt)
		return strings.TrimSpace(b.String())
	case pdfoficina.Recuadro:
		return b.String() + " " + caja
	case pdfoficina.Parrafo, pdfoficina.Titulo, pdfoficina.Elemento, pdfoficina.Entrada:
	}
	if p.Renglones > 1 {
		fmt.Fprintf(&b, " %dr", p.Renglones)
	}
	if p.Primera != 0 {
		fmt.Fprintf(&b, " %+.0f", p.Primera)
	}
	if p.Signo != "" {
		b.WriteString(" " + p.Signo)
	}
	return b.String() + " " + tramosEnLinea(p.Tramos)
}

func celdaEnLinea(c pdfoficina.Celda) string {
	var b strings.Builder
	fmt.Fprint(&b, c.Columna)
	if c.Filas != 1 || c.Columnas != 1 {
		fmt.Fprintf(&b, "(%dx%d)", c.Filas, c.Columnas)
	}
	if c.Fondo != "" {
		b.WriteString("#" + c.Fondo)
	}
	if c.Vertical != "" {
		b.WriteString("^" + string(c.Vertical))
	}
	if slices.ContainsFunc(c.Bordes[:], func(x pdfoficina.Borde) bool { return x.Grosor > 0 }) {
		b.WriteString("[")
		for i, x := range c.Bordes {
			if x.Grosor > 0 {
				fmt.Fprintf(&b, "%c%g%s", "adbi"[i], x.Grosor, strings.TrimPrefix(x.Color, "000000"))
			}
		}
		b.WriteString("]")
	}
	for _, p := range c.Piezas {
		b.WriteString(" " + strings.TrimPrefix(piezaEnLinea(p), "parrafo "))
	}
	return b.String()
}

// tramosEnLinea calla lo corriente: Arial, 10 puntos, negro.
func tramosEnLinea(ts []pdfoficina.Tramo) string {
	var b strings.Builder
	for _, t := range ts {
		l := t.Letra
		var como []string
		for _, m := range []struct {
			si  bool
			con string
		}{
			{l.Familia != "Arial", l.Familia},
			{l.Genero != pdfoficina.SinRemate, string(l.Genero)},
			{l.Tam != 10, fmt.Sprint(l.Tam)},
			{l.Negrita, "n"},
			{l.Cursiva, "c"},
			{l.Subrayada, "sub"},
			{l.Tachada, "tach"},
			{l.Sube != 0, fmt.Sprintf("%+d", l.Sube)},
			{l.Color != "", l.Color},
			{l.Resaltado != "", "=" + l.Resaltado},
			{t.URL != "", t.URL},
			{t.Pagina != 0, fmt.Sprintf("p%d", t.Pagina)},
		} {
			if m.si {
				como = append(como, m.con)
			}
		}
		texto := strings.ReplaceAll(t.Texto, "\n", "↵")
		if len(como) == 0 {
			b.WriteString("«" + texto + "»")
		} else {
			fmt.Fprintf(&b, "{%s «%s»}", strings.Join(como, " "), texto)
		}
	}
	return b.String()
}

type casoDeOficina struct {
	nombre string
	doc    *PDFDoc
	op     pdfoficina.Opciones
	quiero string
}

func pasarCasosDeOficina(t *testing.T, casos []casoDeOficina) {
	t.Helper()
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := comoSeLleva(t, c.doc, c.op); hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

// La letra de cada tramo: la suya, lo que se le pinta debajo o encima, y a dónde lleva.
func TestParaOficinaLaLetra(t *testing.T) {
	enlace := func(destino string) string {
		return "/Annots [<< /Type /Annot /Subtype /Link /Rect [48 698 72 712] /Border [0 0 0] " + destino + " >>]"
	}
	hoja := func(contenido, pagina string) *PDFDoc {
		return hojaDeTexto(t, contenido, "/ExtGState << /G << /ca 0.5 >> >>", pagina)
	}
	pasarCasosDeOficina(t, []casoDeOficina{
		{nombre: "sus familias", doc: hoja("BT /F1 10 Tf 50 700 Td (Uno ) Tj /F2 10 Tf (dos ) Tj /F3 12 Tf (tres ) Tj /F4 10 Tf (cuatro) Tj ET", ""), quiero: "parrafo «Uno »{n «dos »}{Times New Roman serif 12 «tres »}{Courier New mono «cuatro»}"},
		{nombre: "color y opacidad", doc: hoja("BT /F1 10 Tf 1 0 0 rg 50 700 Td (Rojo ) Tj 0 0 1 rg (azul) Tj ET BT /G gs 0 g /F1 10 Tf 50 600 Td (Agua) Tj ET", ""), quiero: `parrafo {ff0000 «Rojo »}{0000ff «azul»}
parrafo {808080 «Agua»}`},
		{nombre: "a trazo e inclinada", doc: hoja("BT /F1 10 Tf 2 Tr 50 700 Td (Gorda) Tj ET BT 0 Tr /F1 10 Tf 1 0 0.2 1 50 600 Tm (Inclinada) Tj ET", ""), quiero: `parrafo {n «Gorda»}
parrafo {c «Inclinada»}`},
		{nombre: "superindice", doc: hoja("BT /F1 10 Tf 50 700 Td (Metros) Tj /F1 6 Tf 4 Ts (2) Tj 0 Ts /F1 10 Tf ( de casa) Tj ET", ""), quiero: "parrafo «Metros»{+1 «2 »}«de casa»"},
		{nombre: "subrayada, tachada y resaltada", doc: hoja("1 1 0 rg 50 598 26 11 re f 0 g 50 698.5 m 108 698.5 l S 50 653 m 73 653 l S "+lineas("F1", 10, 50, 700, 12, "Raya debajo")+lineas("F1", 10, 50, 650, 12, "Raya encima")+lineas("F1", 10, 50, 600, 12, "Color detras de"), ""), quiero: `parrafo {sub «Raya debajo»}
parrafo {tach «Raya»}« encima»
parrafo {=ffff00 «Color»}« detras de»`},
		{nombre: "la raya de un hueco no subraya", doc: hoja("50 698.5 m 300 698.5 l S "+lineas("F1", 10, 50, 700, 12, "Nombre:"), ""), quiero: "parrafo «Nombre:»"},
		{nombre: "enlace a la web", doc: hoja(lineas("F1", 10, 50, 700, 12, "Aqui mismo"), enlace("/A << /S /URI /URI (https://sytue.eu/x) >>")), quiero: "parrafo {https://sytue.eu/x «Aqui»}« mismo»"},
		{nombre: "enlace a su hoja", doc: hoja(lineas("F1", 10, 50, 700, 12, "Aqui mismo"), enlace("/Dest [3 0 R /Fit]")), quiero: "parrafo {p1 «Aqui »}«mismo»"},
	})
}

// Cómo va cada párrafo: su alineación, su primer renglón, su giro y lo que tiene detrás.
func TestParaOficinaLosParrafos(t *testing.T) {
	prosa := refluParrafo(700)
	hoja := func(contenido string) *PDFDoc { return hojaDeTexto(t, contenido, "", "") }
	pasarCasosDeOficina(t, []casoDeOficina{
		{nombre: "seguido, centrado y a la derecha", doc: hoja(prosa + lineas("F1", 10, 166, 600, 12, "En medio") + lineas("F1", 10, 290, 560, 12, "A un lado")), quiero: `parrafo justificado 3r «PROSA»
parrafo centro «En medio»
parrafo derecha «A un lado»`},
		{nombre: "con sangria", doc: hoja(lineas("F1", 10, 70, 712, 12, "Estos"+refluLargo[10:]) + prosa), quiero: "parrafo 4r +20 «Estos cualquiera que ocupa casi todo el ancho de la hoja PROSA»"},
		{nombre: "titulos", doc: hoja(lineas("F2", 20, 50, 740, 12, "Uno") + prosa + lineas("F2", 14, 50, 640, 12, "Dos") + refluParrafo(600)), quiero: `titulo1 {20 n «Uno»}
parrafo justificado 3r «PROSA»
titulo2 {14 n «Dos»}
parrafo justificado 3r «PROSA»`},
		{nombre: "una lista con sus niveles", doc: hoja(prosa + lineas("F1", 10, 50, 640, 14, "1. Primero", "2. Segundo") + lineas("F1", 10, 70, 612, 14, "a\\) Dentro") + lineas("F1", 10, 50, 598, 14, "3. Tercero")), quiero: `parrafo justificado 3r «PROSA»
elemento -11 1. «Primero»
elemento -11 2. «Segundo»
elemento1 -12 a) «Dentro»
elemento -11 3. «Tercero»`},
		{nombre: "cifras sueltas", doc: hoja(lineas("F1", 10, 50, 700, 12, "1.200,50", "3.020,00", "4.445,10")), quiero: "parrafo justificado 3r «1.200,50↵3.020,00↵4.445,10»"},
		{nombre: "girado", doc: hoja(prosa + "BT /F1 10 Tf 0.7071 0.7071 -0.7071 0.7071 100 300 Tm (Borrador) Tj ET BT /F1 10 Tf 0 1 -1 0 500 300 Tm (De lado) Tj ET"), quiero: `parrafo justificado 3r «PROSA»
parrafo @-45 «Borrador»
parrafo @-90 «De lado»`},
		{nombre: "en un recuadro de color", doc: hoja("0 0 0.5 rg 40 690 300 24 re f 1 g " + lineas("F1", 10, 50, 698, 12, "Aviso") + " 0 g " + refluParrafo(640)), quiero: `parrafo #000080 {ffffff «Aviso»}
parrafo justificado 3r «PROSA»`},
		{nombre: "el papel de color no es suyo", doc: hoja("0.95 1 0.95 rg 0 0 600 800 re f 0 g " + prosa), quiero: "parrafo justificado 3r «PROSA»"},
		{nombre: "si es oscuro, si", doc: hoja("0 0 0.3 rg 0 0 600 800 re f 1 g " + prosa), quiero: "parrafo justificado #00004d 3r {ffffff «PROSA»}"},
	})
}

const refluCodigo = "for \\(;;\\) {"

// Un listado conserva sus líneas y sus espacios, también con un comentario al lado.
func TestParaOficinaUnListado(t *testing.T) {
	hoja := func(contenido string) *PDFDoc { return hojaDeTexto(t, contenido, "", "") }
	pasarCasosDeOficina(t, []casoDeOficina{
		{nombre: "con sangrias y comentarios", doc: hoja(refluParrafo(740) + lineas("F4", 10, 50, 680, 12, refluCodigo) + lineas("F4", 10, 74, 668, 12, "uno\\(1\\);", "dos\\(\\);") + lineas("F4", 10, 170, 668, 12, "// el primero", "// el segundo") + lineas("F4", 10, 50, 644, 12, "}")), quiero: `parrafo justificado 3r «PROSA»
parrafo 4r {Courier New mono «for (;;) {↵    uno(1);         // el primero↵    dos();          // el segundo↵}»}`},
		{nombre: "prosa a maquina", doc: hoja(lineas("F4", 10, 50, 680, 12, "esto es una carta escrita a maquina que", "sigue en el renglon de abajo hasta que", "se acaba")), quiero: "parrafo 3r {Courier New mono «esto es una carta escrita a maquina que sigue en el renglon de abajo hasta que se acaba»}"},
	})
}

// rayasDeTabla son las rayas de una tabla con esas columnas y esas filas.
func rayasDeTabla(xs, ys []float64) string {
	var b strings.Builder
	for _, x := range xs {
		fmt.Fprintf(&b, "%g %g m %g %g l S ", x, ys[0], x, ys[len(ys)-1])
	}
	for _, y := range ys {
		fmt.Fprintf(&b, "%g %g m %g %g l S ", xs[0], y, xs[len(xs)-1], y)
	}
	return b.String()
}

func TestParaOficinaUnaTabla(t *testing.T) {
	xs, ys := []float64{50, 150, 250, 350}, []float64{700, 680, 660, 640}
	celda := func(x, y float64, s string) string { return lineas("F1", 10, x, y, 12, s) }
	hoja := func(contenido string) *PDFDoc { return hojaDeTexto(t, contenido, "", "") }
	cuerpo := celda(55, 666, "Pan") + celda(228, 666, "10") + celda(290, 666, "Si") + celda(55, 646, "Leche") + celda(222, 646, "120") + celda(290, 646, "No")
	pasarCasosDeOficina(t, []casoDeOficina{
		{nombre: "con todo", doc: hoja("0.8 g 50 680 300 20 re f 0 g 1 0 0 RG 2 w 50 680 m 350 680 l S 0 G 0.5 w " + rayasDeTabla(xs, []float64{700, 660, 640}) +
			lineas("F2", 10, 55, 686, 12, "Que") + lineas("F2", 10, 190, 686, 12, "Precio") + lineas("F2", 10, 280, 686, 12, "Queda") + cuerpo), quiero: `tabla [50 100 350 160] [100 100 100]
  20T |0#cccccc^centro[a0.5d0.5b2ff0000i0.5] #cccccc {n «Que»} |1#cccccc^centro[a0.5d0.5b2ff0000i0.5] #cccccc {n «Precio»} |2#cccccc^centro[a0.5d0.5b2ff0000i0.5] #cccccc {n «Queda»}
  20 |0^centro[a2ff0000d0.5b0.5i0.5] «Pan» |1^centro[a2ff0000d0.5b0.5i0.5] derecha «10» |2^centro[a2ff0000d0.5b0.5i0.5] «Si»
  20 |0^centro[a0.5d0.5b0.5i0.5] «Leche» |1^centro[a0.5d0.5b0.5i0.5] derecha «120» |2^centro[a0.5d0.5b0.5i0.5] «No»`},
		{nombre: "una cifra detras de otra", doc: hoja(rayasDeTabla(xs, ys) + celda(55, 686, "Que") + celda(155, 686, "Uno") + celda(255, 686, "Dos") +
			"BT /F1 10 Tf 55 666 Td [(Pan) -8000 (10) -8800 (20)] TJ ET " + celda(55, 646, "Leche") + celda(155, 646, "30") + celda(255, 646, "40")), quiero: `tabla [50 100 350 160] [100 100 100]
  20T |0^centro[a1d1b1i1] «Que» |1^centro[a1d1b1i1] «Uno» |2^centro[a1d1b1i1] «Dos»
  20 |0^centro[a1d1b1i1] «Pan» |1^centro[a1d1b1i1] «10» |2^centro[a1d1b1i1] «20»
  20 |0^centro[a1d1b1i1] «Leche» |1^centro[a1d1b1i1] «30» |2^centro[a1d1b1i1] «40»`},
		{nombre: "filas sin raya", doc: hoja(rayasDeTabla(xs, []float64{700, 680, 620}) + celda(55, 686, "Que") + celda(155, 686, "Uno") + celda(255, 686, "Dos") +
			lineas("F1", 10, 55, 666, 18, "Pan", "Leche", "Huevos") + lineas("F1", 10, 155, 666, 18, "10", "20", "30") + lineas("F1", 10, 255, 666, 18, "1", "2", "3")), quiero: `tabla [50 100 350 180] [100 100 100]
  20T |0^centro[a1d1b1i1] «Que» |1^centro[a1d1b1i1] «Uno» |2^centro[a1d1b1i1] «Dos»
  20 |0^centro[a1d1i1] «Pan» |1^centro[a1d1i1] «10» |2^centro[a1d1i1] «1»
  18 |0^centro[d1i1] «Leche» |1^centro[d1i1] «20» |2^centro[d1i1] «2»
  22 |0[d1b1i1] «Huevos» |1[d1b1i1] «30» |2[d1b1i1] «3»`},
		{nombre: "combinada", doc: hoja("50 700 300 -20 re S 50 680 100 -40 re S 150 680 100 -20 re S 250 680 100 -20 re S 150 660 100 -20 re S 250 660 100 -20 re S " +
			celda(180, 686, "De lado a lado") + celda(55, 656, "Alta") + celda(155, 666, "A") + celda(255, 666, "B") + celda(155, 646, "C") + celda(255, 646, "D")), quiero: `tabla [50 100 350 160] [100 100 100]
  20T |0(1x3)^centro[a1d1b1i1] «De lado a lado»
  20 |0(2x1)^centro[a1d1b1i1] «Alta» |1^centro[a1d1b1i1] «A» |2^centro[a1d1b1i1] «B»
  20 |1^centro[a1d1b1i1] «C» |2^centro[a1d1b1i1] «D»`},
		{nombre: "un rotulo para dos", doc: hoja("50 700 m 350 700 l S 50 670 m 350 670 l S 50 650 m 350 650 l S 50 700 m 50 650 l S 150 700 m 150 650 l S 250 684 m 250 650 l S 350 700 m 350 650 l S " +
			celda(218, 688, "Los dos juntos") + celda(55, 674, "Que") + celda(155, 674, "Uno") + celda(255, 674, "Dos") + celda(55, 656, "Pan") + celda(155, 656, "1") + celda(255, 656, "2")), quiero: `tabla [50 100 350 150] [100 100 100]
  16T |0(2x1)^derecha[a1d1b1i1] «Que» |1(1x2)^derecha[a1d1i1] centro «Los dos juntos»
  14 |1[d1b1i1] «Uno» |2[d1b1i1] «Dos»
  20 |0^centro[a1d1b1i1] «Pan» |1^centro[a1d1b1i1] «1» |2^centro[a1d1b1i1] «2»`},
		{nombre: "una cifra que empieza en la de al lado", doc: hoja(rayasDeTabla([]float64{50, 100, 150, 200}, ys) + celda(55, 686, "Que") + celda(105, 686, "Uno") + celda(155, 686, "Dos") +
			celda(55, 666, "Pan") + "BT /F1 10 Tf 128 666 Td (636) Tj 26 0 Td (26.597,00) Tj ET " + celda(55, 646, "Sal") + celda(105, 646, "1") + celda(155, 646, "2")), quiero: `tabla [50 100 200 160] [50 50 50]
  20T |0^centro[a1d1b1i1] «Que» |1^centro[a1d1b1i1] «Uno» |2^centro[a1d1b1i1] «Dos»
  20 |0^centro[a1d1b1i1] «Pan» |1^centro[a1d1b1i1] derecha «636» |2^centro[a1d1b1i1] «26.597,00»
  20 |0^centro[a1d1b1i1] «Sal» |1^centro[a1d1b1i1] «1» |2^centro[a1d1b1i1] «2»`},
		{nombre: "sin rayas, con el fondo a trozos", doc: hoja("0 0 0.5 rg 50 696 100 14 re f 150 696 60 14 re f 210 696 60 14 re f 0.9 g 50 668 220 14 re f 1 g " +
			celda(55, 700, "Concepto") + celda(180, 700, "2023") + celda(240, 700, "2024") + " 0 g " + celda(55, 686, "Ventas") + celda(180, 686, "1.200") + celda(240, 686, "1.300") +
			celda(55, 672, "Otros ingresos") + celda(196, 672, "0") + celda(251, 672, "10") + celda(55, 658, "Capital") + "BT /F1 10 Tf 187.8 658 Td (309) Tj -3.3 0 Td (-) Tj 63 0 Td (665) Tj -3.4 0 Td (-) Tj ET"), quiero: `tabla [55 91 265 144] [95 60 60]
  13 |0#000080 #000080 {ffffff «Concepto»} |1#000080 derecha #000080 {ffffff «2023»} |2#000080 derecha #000080 {ffffff «2024»}
  14 |0 «Ventas» |1 derecha «1.200» |2 derecha «1.300»
  14 |0#e6e6e6 #e6e6e6 «Otros ingresos» |1#e6e6e6 derecha #e6e6e6 «0» |2#e6e6e6 derecha #e6e6e6 «10»
  13 |0 «Capital» |1 derecha «-309» |2 derecha «-665»`},
		{nombre: "con un texto cruzado encima", doc: hoja(rayasDeTabla(xs, ys) + celda(55, 686, "Que") + celda(155, 686, "Uno") + celda(255, 686, "Dos") + cuerpo + "BT 0.8 g /F1 30 Tf 0.9 0.43 -0.43 0.9 160 645 Tm (COPIA) Tj ET"), quiero: `tabla [50 100 350 160] [100 100 100]
  20T |0^centro[a1d1b1i1] «Que» |1^centro[a1d1b1i1] «Uno» |2^centro[a1d1b1i1] «Dos»
  20 |0^centro[a1d1b1i1] «Pan» |1^centro[a1d1b1i1] derecha «10» |2^centro[a1d1b1i1] «Si»
  20 |0^centro[a1d1b1i1] «Leche» |1^centro[a1d1b1i1] derecha «120» |2^centro[a1d1b1i1] «No»
parrafo @-25.54 {29.9 cccccc «COPIA»}`},
	})
}

// Lo que se repite en cada hoja va en su cabecera o en su pie, y no en el texto.
func TestParaOficinaVariasHojas(t *testing.T) {
	una := func(n int, texto string) string {
		return lineas("F1", 9, 50, 770, 12, "Informe de la casa") + lineas("F1", 9, 290, 30, 12, fmt.Sprint(n)) + lineas("F1", 10, 50, 700, 12, texto)
	}
	d := variasHojas(t, una(1, "Lo de la primera"), una(2, "Lo de la segunda"), una(3, "Lo de la tercera"))
	if hay, quiero := comoSeLleva(t, d, pdfoficina.Opciones{}, 1, 0), `cabeceraparrafo {9 «Informe de la casa»}
pieparrafo derecha {9 «2»}
parrafo «Lo de la segunda»
--
cabeceraparrafo {9 «Informe de la casa»}
pieparrafo derecha {9 «1»}
parrafo «Lo de la primera»`; hay != quiero {
		t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, quiero)
	}
}

// Una foto va como está en el fichero; lo que lleva algo encima o es un dibujo, pintado.
func TestParaOficinaLasFiguras(t *testing.T) {
	foto := "<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /ASCIIHexDecode"
	const pixeles = "FF0000 00FF00 0000FF FFFF00>"
	hoja := func(contenido string) *PDFDoc {
		return hojaDeTexto(t, contenido, "/XObject << /I 9 0 R >>", "", flujoPDF(strings.TrimPrefix(foto, "<< "), []byte(pixeles)))
	}
	const puesta = "q 100 0 0 100 50 500 cm /I Do Q "
	curva := "50 500 m 100 600 200 400 300 550 c 300 600 200 640 50 500 c S\n"
	prosa := refluParrafo(700)
	comoLaHoja := pdfoficina.Opciones{ComoLaHoja: true}
	pasarCasosDeOficina(t, []casoDeOficina{
		{nombre: "tal cual", doc: hoja(prosa + puesta), quiero: `parrafo justificado 3r «PROSA»
figura [50 200 150 300] png 2x2`},
		{nombre: "con algo encima", doc: hoja(prosa + puesta + "1 0 0 rg 80 530 40 40 re f"), quiero: `parrafo justificado 3r «PROSA»
figura [50 200 150 300] png 279x279`},
		{nombre: "girada", doc: hoja(prosa + "q 0 100 -100 0 150 500 cm /I Do Q"), quiero: `parrafo justificado 3r «PROSA»
figura [50 200 150 300] png 279x279`},
		{nombre: "recortada", doc: hoja(prosa + "q 50 500 50 100 re W n " + puesta + "Q"), quiero: `parrafo justificado 3r «PROSA»
figura [50 200 100 300] png 140x279`},
		{nombre: "un dibujo", doc: hoja(prosa + curva), quiero: `parrafo justificado 3r «PROSA»
figura [50 203 300 309] png 698x294`},
		{nombre: "sin imagenes", doc: hoja(prosa + puesta), op: pdfoficina.Opciones{SinImagenes: true}, quiero: "parrafo justificado 3r «PROSA»"},
		{nombre: "solo un dibujo", doc: hoja("2 w 50 500 m 100 560 l S"), quiero: "figura [49 239 101 301] png 145x173"},
		{nombre: "el fondo, si va como la hoja", doc: hoja("0.9 1 0.9 rg 40 660 340 60 re f 0 0 1 RG 2 w 40 650 m 380 650 l S 0 g " + prosa + "50 500 m 100 560 l S"), op: comoLaHoja, quiero: `fondo recuadro #e6ffe6 [40 80 380 140]
fondo recuadro #0000ff [40 149 380 151]
parrafo justificado #e6ffe6 3r «PROSA»
figura [49 239 101 301] png 145x173`},
		{nombre: "y si no, no", doc: hoja("0.9 1 0.9 rg 40 660 340 60 re f 0 0 1 RG 2 w 40 650 m 380 650 l S 0 g " + prosa), quiero: "parrafo justificado #e6ffe6 3r «PROSA»"},
	})
}

// Lo pintado en los márgenes va en la cabecera y en el pie; lo que llega al texto, no.
func TestParaOficinaLosMargenes(t *testing.T) {
	prosa := refluParrafo(700)
	hoja := func(contenido string) *PDFDoc { return hojaDeTexto(t, contenido, "", "") }
	aWord := pdfoficina.Opciones{Formato: pdfoficina.DOCX}
	const bandas = "1 0 0 rg 0 760 600 20 re f 0 0 1 rg 0 10 600 12 re f 0 g "
	pasarCasosDeOficina(t, []casoDeOficina{
		{nombre: "una banda en cada uno", doc: hoja(bandas + prosa), op: aWord, quiero: `fondo cabecerarecuadro #ff0000 [0 20 600 40]
fondo pierecuadro #0000ff [0 778 600 790]
parrafo justificado 3r «PROSA»`},
		{nombre: "en un RTF, igual", doc: hoja(bandas + prosa), op: pdfoficina.Opciones{Formato: pdfoficina.RTF}, quiero: `fondo cabecerarecuadro #ff0000 [0 20 600 40]
fondo pierecuadro #0000ff [0 778 600 790]
parrafo justificado 3r «PROSA»`},
		{nombre: "en otros formatos", doc: hoja(bandas + prosa), op: pdfoficina.Opciones{Formato: pdfoficina.HTML}, quiero: "parrafo justificado 3r «PROSA»"},
		{nombre: "sin imagenes", doc: hoja(bandas + prosa), op: pdfoficina.Opciones{Formato: pdfoficina.DOCX, SinImagenes: true}, quiero: "parrafo justificado 3r «PROSA»"},
		{nombre: "una que baja hasta el texto", doc: hoja("1 0 0 rg 0 690 30 90 re f 0 g " + prosa), op: aWord, quiero: "parrafo justificado 3r «PROSA»"},
		{nombre: "una a media hoja", doc: hoja("1 0 0 rg 0 400 600 20 re f 0 g " + prosa), op: aWord, quiero: "parrafo justificado 3r «PROSA»"},
		{nombre: "un logotipo de muchos trazos", doc: hoja("0 0 1 rg " + strings.Repeat("50 760 m 60 780 l 70 760 l f ", maxFormasDeMargen+1) + "0 g " + prosa), op: aWord, quiero: `fondo cabecerafigura [50 20 70 40] png 57x57
parrafo justificado 3r «PROSA»`},
	})
}

// Lo escrito en un formulario es texto de la hoja, y nunca un título.
func TestParaOficinaUnFormulario(t *testing.T) {
	d := hojaCon(t, "/AcroForm << /Fields [9 0 R] /DR << /Font << /Helv 5 0 R >> >> /DA (/Helv 14 Tf 0 g) >>", lineas("F1", 10, 50, 700, 12, "Nombre")+refluParrafo(660), "", "/Annots [9 0 R]",
		"<< /Type /Annot /Subtype /Widget /FT /Tx /T (n) /V (Ana Sanz) /Rect [150 694 300 712] /P 3 0 R /F 4 /DA (/Helv 14 Tf 0 g) /AP << /N 10 0 R >> >>",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 150 18] /Resources << /Font << /Helv 5 0 R >> >>", []byte("/Tx BMC BT /Helv 14 Tf 0 g 2 6 Td (Ana Sanz) Tj ET EMC")))
	if hay, quiero := comoSeLleva(t, d, pdfoficina.Opciones{}), `parrafo «Nombre»
parrafo {14 «Ana Sanz»}
parrafo justificado 3r «PROSA»`; hay != quiero {
		t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, quiero)
	}
}

// Sin nada que llevar se dice, y no se da un fichero vacío.
func TestParaOficinaNada(t *testing.T) {
	soloTablas := pdfoficina.Opciones{Formato: pdfoficina.XLSX, SoloTablas: true}
	for _, c := range []struct {
		nombre, contenido string
		op                pdfoficina.Opciones
		hay               bool
	}{
		{"en blanco", "", pdfoficina.Opciones{}, false},
		{"solo un dibujo, sin imagenes", "50 500 m 100 560 l S", pdfoficina.Opciones{SinImagenes: true}, false},
		{"texto y solo las tablas", refluParrafo(700), soloTablas, false},
		{"una tabla y solo las tablas", tablaRefluida, soloTablas, true},
		{"texto a una hoja de calculo", refluParrafo(700), pdfoficina.Opciones{Formato: pdfoficina.XLSX}, true},
		{"texto a Word, aunque pida solo tablas", refluParrafo(700), pdfoficina.Opciones{Formato: pdfoficina.DOCX, SoloTablas: true}, true},
	} {
		_, err := hojaDeTexto(t, c.contenido, "", "").ParaOficina([]int{0}, c.op)
		if c.hay && err != nil || !c.hay && !errors.Is(err, ErrNadaQueConvertir) {
			t.Errorf("%s: %v", c.nombre, err)
		}
	}
}

// Un flujo ilegible no se lleva lo demás de la página.
func TestLeerConUnFlujoRoto(t *testing.T) {
	d := hojaDeTexto(t, refluParrafo(700), "", "", flujoPDF("/Filter /FlateDecode", []byte("esto no es zlib")))
	d.paginas[0].dict["Contents"] = pdfArray{pdfRef{Num: 9}, pdfRef{Num: 4}}
	if hay := comoSeLleva(t, d, pdfoficina.Opciones{}); !strings.Contains(hay, "PROSA") {
		t.Errorf("se lee %q", hay)
	}
}

func TestComoSeLlamaLaLetra(t *testing.T) {
	for _, c := range []struct {
		nombre, suya, quiero string
		fijo, remate         bool
	}{
		{nombre: "ABCDEF+TimesNewRomanPS-BoldMT", quiero: "Times New Roman"},
		{nombre: "ArialMT", quiero: "Arial"},
		{nombre: "Arial-BoldItalicMT", quiero: "Arial"},
		{nombre: "Helvetica-Oblique", quiero: "Arial"},
		{nombre: "ArialNarrow-Bold", quiero: "Arial Narrow"},
		{nombre: "OpenSans-SemiBold", quiero: "Open Sans"},
		{nombre: "SegoeUI", quiero: "Segoe UI"},
		{nombre: "Calibri,Bold", quiero: "Calibri"},
		{nombre: "GillSansMT", quiero: "Gill Sans MT"},
		{nombre: "NimbusRomNo9L-Regu", quiero: "Times New Roman"},
		{nombre: "LiberationSansNarrow", quiero: "Liberation Sans Narrow"},
		{nombre: "CMR10", remate: true, quiero: "Times New Roman"},
		{nombre: "CMTT9", fijo: true, quiero: "Courier New"},
		{nombre: "F1", quiero: "Arial"},
		{nombre: "AdvPS405B6", suya: "Garamond", quiero: "Garamond"},
		{nombre: "Frutiger_Next-Bold", quiero: "Frutiger Next"},
	} {
		f := &fuentePDF{nombreBase: c.nombre, deAnchoFijo: c.fijo, conRemate: c.remate, origen: pdfDict{"FontDescriptor": pdfDict{"FontFamily": pdfString(c.suya)}}}
		if hay := familiaDeOficina(&PDFDoc{}, f); hay != c.quiero {
			t.Errorf("%s es %q, y no %q", cmp.Or(c.suya, c.nombre), hay, c.quiero)
		}
	}
}

func TestUnColorSobreOtro(t *testing.T) {
	for _, c := range []struct {
		color  string
		alfa   float64
		debajo string
		quiero string
	}{
		{"000000", 1, "", "000000"},
		{"000000", 0.5, "", "808080"},
		{"ff0000", 0.5, "0000ff", "800080"},
		{"ff0000", 0, "0000ff", "0000ff"},
		{"", 0.5, "0000ff", ""},
	} {
		if hay := sobreEl(c.color, c.alfa, c.debajo); hay != c.quiero {
			t.Errorf("%s al %g sobre %q es %q, y no %q", c.color, c.alfa, c.debajo, hay, c.quiero)
		}
	}
}

// Un marco pintado como un rectángulo con otro dentro son sus cuatro bandas.
func TestSinSuHueco(t *testing.T) {
	fuera, dentro, otro := [4]float64{0, 0, 100, 50}, [4]float64{1, 1, 99, 49}, [4]float64{200, 0, 210, 10}
	bandas := [][4]float64{{0, 49, 100, 50}, {0, 0, 100, 1}, {0, 1, 1, 49}, {99, 1, 100, 49}}
	for i, c := range []struct{ hay, quiero [][4]float64 }{
		{[][4]float64{fuera}, [][4]float64{fuera}},
		{[][4]float64{fuera, dentro}, bandas},
		{[][4]float64{dentro, fuera}, bandas},
		{[][4]float64{fuera, dentro, otro}, append(slices.Clip(bandas), otro)},
		{[][4]float64{fuera, otro}, [][4]float64{fuera, otro}},
	} {
		if hay := sinSuHueco(c.hay); !slices.Equal(hay, c.quiero) {
			t.Errorf("%d: %v", i, hay)
		}
	}
}

// La operación da el fichero del formato que se pide, y dice cuándo no hay nada que convertir.
func TestLaOperacionDeExportar(t *testing.T) {
	d := variasHojas(t, lineas("F1", 10, 50, 700, 12, "Hola a todos"), lineas("F1", 10, 50, 700, 12, "Adios"))
	exportar := func(d *PDFDoc, opciones, paginas string) (string, string, error) {
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "exportar", "exportar": opciones, "paginas": paginas}})
		return string(r.Data), r.ContentType, err
	}
	for _, c := range []struct{ opciones, paginas, tipo, empieza, dice string }{
		{`{"formato":"txt"}`, "", "text/plain; charset=utf-8", "Hola a todos", "Adios"},
		{`{"formato":"txt"}`, "2", "text/plain; charset=utf-8", "Adios", ""},
		{`{"formato":"html"}`, "1", "text/html; charset=utf-8", "<!DOCTYPE html>", "Hola a todos"},
		{`{"formato":"docx"}`, "", pdfoficina.TipoDe(pdfoficina.DOCX), "PK", "word/document.xml"},
		{`{"formato":"xlsx"}`, "", pdfoficina.TipoDe(pdfoficina.XLSX), "PK", "xl/workbook.xml"},
		{`{"formato":"pptx"}`, "", pdfoficina.TipoDe(pdfoficina.PPTX), "PK", "ppt/presentation.xml"},
		{`{"formato":"rtf"}`, "2", "application/rtf", `{\rtf1\ansi`, "Adios"},
	} {
		datos, tipo, err := exportar(d, c.opciones, c.paginas)
		if err != nil || tipo != c.tipo || !strings.HasPrefix(datos, c.empieza) || !strings.Contains(datos, c.dice) {
			t.Errorf("%s de %q: %v, %s, %.60q", c.opciones, c.paginas, err, tipo, datos)
		}
	}
	for _, mal := range [][2]string{{`{"formato":"odt"}`, ""}, {"", ""}, {`{"formato":"docx"}`, "3"}} {
		if datos, _, err := exportar(d, mal[0], mal[1]); err == nil || datos != "" {
			t.Errorf("%q: %v, %q", mal, err, datos)
		}
	}
	// Una hoja con solo una marca de agua tiene qué leer, pero no qué poner en una tabla.
	marca := hojaDeTexto(t, "BT /F1 40 Tf 0.7 0.7 -0.7 0.7 200 300 Tm (BORRADOR) Tj ET", "", "")
	if l := marca.leerPaginas([]int{0})[0]; l.cx != 1 || l.sy != 0 {
		t.Errorf("la hoja se lee como va su marca de agua: %v, %v", l.cx, l.sy)
	}
	for _, vacio := range []*PDFDoc{hojaDeTexto(t, "", "", ""), marca} {
		if _, _, err := exportar(vacio, `{"formato":"xlsx","hojas":"pagina"}`, ""); !errors.Is(err, ErrNadaQueConvertir) {
			t.Errorf("sin nada que convertir: %v", err)
		}
	}
}

// Un formulario XFA dinámico se lee como se ve, no la hoja de «espere» que trae el fichero.
func TestLeerUnFormularioDinamico(t *testing.T) {
	plantilla := `<template xmlns="http://www.xfa.org/schema/xfa-template/3.3/"><subform name="f" layout="tb">` +
		`<draw w="3in" h="0.5in"><value><text>Solicitud de alta</text></value></draw></subform></template>`
	d, err := LeerPDF(pdftest.Minimo(t, `<< /Size 7 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /NeedsRendering true /AcroForm << /Fields [] /XFA [(template) 5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R /Resources << /Font << /F1 6 0 R >> >> >>`,
		"<< /Length 45 >>\nstream\nBT /F1 12 Tf 50 500 Td (Please wait...) Tj ET\nendstream",
		"<< /Length " + strconv.Itoa(len(plantilla)) + " >>\nstream\n" + plantilla + "\nendstream",
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}))
	if err != nil {
		t.Fatal(err)
	}
	for op, quiero := range map[string]string{"exportar": "Solicitud de alta", "refluido": "Solicitud de alta", "contar": `"palabras":3`} {
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": op, "exportar": `{"formato":"txt"}`, "paginas": "1"}})
		if err != nil || !strings.Contains(string(r.Data), quiero) || strings.Contains(string(r.Data), "Please") {
			t.Errorf("%s: %v, %s", op, err, r.Data)
		}
	}
}

// Quien no puede copiar el contenido tampoco lo saca en otro formato; con la contraseña de permisos, sí.
func TestNoSeExportaLoQueNoSeDejaCopiar(t *testing.T) {
	for _, c := range []struct {
		copiar bool
		clave  string
		bien   bool
	}{{false, "lectura", false}, {false, "mando", true}, {true, "lectura", true}} {
		b, err := ProtegerPDF(contratoDePrueba(t), OpcionesProteccion{ContrasenaUsuario: "lectura", ContrasenaDueno: "mando", Permitir: Permisos{Copiar: c.copiar}})
		if err != nil {
			t.Fatal(err)
		}
		d, err := LeerPDFConClave(b, c.clave)
		if err != nil {
			t.Fatal(err)
		}
		r, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "exportar", "exportar": `{"formato":"txt"}`}})
		if c.bien && (err != nil || len(r.Data) == 0) || !c.bien && !errors.Is(err, ErrNoSeCopia) {
			t.Errorf("con %q y copiar=%v: %d bytes, %v", c.clave, c.copiar, len(r.Data), err)
		}
	}
}
