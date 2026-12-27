// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// etiquetado etiqueta el documento y lo vuelve a abrir. Lo que se ve tiene que ser lo mismo,
// byte a byte.
func etiquetado(t *testing.T, d *PDFDoc, o OpcionesDeEtiquetado) *PDFDoc {
	t.Helper()
	out, err := EtiquetarPDF(d, o)
	if err != nil {
		t.Fatal(err)
	}
	nuevo := reabrir(t, out)
	mismaPintura(t, d, nuevo)
	for _, p := range AccesibilidadPDF(nuevo).Problemas {
		switch p.Codigo {
		case accSinMarcar, accAnotacionSinMarcar, accSinEtiquetas, accTablaMalHecha, accListaMalHecha, accTituloSaltado, accSinOrdenDeTabulador:
			t.Errorf("mal etiquetado: %+v", p)
		}
	}
	return nuevo
}

func mismaPintura(t *testing.T, a, b *PDFDoc) {
	t.Helper()
	if a.NumPaginas() != b.NumPaginas() {
		t.Fatalf("tenía %d páginas y tiene %d", a.NumPaginas(), b.NumPaginas())
	}
	pintar := func(d *PDFDoc, i int) []byte {
		img, err := d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		return img.Pix
	}
	for i := range a.NumPaginas() {
		if !bytes.Equal(pintar(a, i), pintar(b, i)) {
			t.Errorf("la página %d ya no se ve igual", i+1)
		}
	}
}

// comoSeLee es el árbol en una línea: «H1(Título) L(LI(Lbl(•) LBody(uno)))».
func comoSeLee(d *PDFDoc) string {
	var b strings.Builder
	prof := -1
	for _, e := range AccesibilidadPDF(d).Elementos {
		for ; prof >= e.Prof; prof-- {
			b.WriteByte(')')
		}
		if n := b.Len(); n > 0 && b.String()[n-1] != '(' {
			b.WriteByte(' ')
		}
		b.WriteString(e.Tipo + "(" + e.Texto)
		if e.Alt != "" {
			b.WriteString("«" + e.Alt + "»")
		}
		prof = e.Prof
	}
	b.WriteString(strings.Repeat(")", prof+1))
	if dentro, ok := strings.CutPrefix(b.String(), "Document("); ok {
		return strings.TrimSuffix(dentro, ")")
	}
	return b.String()
}

func TestEtiquetarLoQueHayEnLaPagina(t *testing.T) {
	const largo = "Un parrafo cualquiera que ocupa casi todo el ancho de la hoja"
	parrafo := func(y float64) string { return lineas("F1", 10, 50, y, 12, largo, largo, "y se acaba aqui.") }
	seguido := largo + " " + largo + " y se acaba aqui."
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{
			"título y párrafos", lineas("F2", 20, 50, 700, 24, "Un titulo") + parrafo(660) + parrafo(600),
			"H1(Un titulo) P(" + seguido + ") P(" + seguido + ")",
		},
		{
			"dos niveles", lineas("F2", 20, 50, 700, 24, "Uno") + parrafo(660) + lineas("F2", 14, 50, 600, 24, "Uno punto uno") + parrafo(570),
			"H1(Uno) P(" + seguido + ") H2(Uno punto uno) P(" + seguido + ")",
		},
		{
			"negrita del mismo cuerpo", lineas("F2", 10, 50, 700, 24, "Un apartado") + parrafo(660),
			"H1(Un apartado) P(" + seguido + ")",
		},
		{
			"negrita que acaba en punto", lineas("F2", 10, 50, 700, 24, "No es un titulo.") + parrafo(660),
			"P(No es un titulo.) P(" + seguido + ")",
		},
		{
			"se pinta de abajo arriba", parrafo(600) + parrafo(660) + lineas("F2", 20, 50, 700, 24, "Un titulo"),
			"H1(Un titulo) P(" + seguido + ") P(" + seguido + ")",
		},
		{
			"dos columnas", lineas("F1", 10, 50, 700, 12, "La primera de las dos columnas", "de esta hoja no se mezcla nunca", "con la otra.") +
				lineas("F1", 10, 320, 700, 12, "Y la segunda, que esta al lado,", "va entera detras de la primera", "y no antes."),
			"P(La primera de las dos columnas de esta hoja no se mezcla nunca con la otra.) P(Y la segunda, que esta al lado, va entera detras de la primera y no antes.)",
		},
		{
			"lista con su signo aparte", parrafo(700) + "BT /F1 10 Tf 50 650 Td (\225) Tj 15 0 Td (uno) Tj -15 -12 Td (\225) Tj 15 0 Td (dos) Tj ET\n",
			"P(" + seguido + ") L(LI(Lbl(•) LBody(uno)) LI(Lbl(•) LBody(dos)))",
		},
		{
			"lista con el signo pegado", parrafo(700) + lineas("F1", 10, 50, 650, 12, "1. uno", "2. dos"),
			"P(" + seguido + ") L(LI(LBody(1. uno)) LI(LBody(2. dos)))",
		},
		{
			"un índice", lineas("F1", 10, 50, 700, 14, "Uno ........................ 1", "Dos ........................ 4", "Tres ....................... 12"),
			"TOC(TOCI(Uno ........................ 1) TOCI(Dos ........................ 4) TOCI(Tres ....................... 12))",
		},
		{
			"un índice sin puntos", lineas("F1", 10, 50, 700, 14, "Uno", "Dos", "Tres") + lineas("F1", 10, 400, 700, 14, "1", "1", "4"),
			"TOC(TOCI(Uno 1) TOCI(Dos 1) TOCI(Tres 4))",
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := etiquetado(t, hojaDeTexto(t, c.contenido, "", ""), OpcionesDeEtiquetado{})
			if hay := comoSeLee(d); hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

// rejillaDe dibuja las rayas de una tabla.
func rejillaDe(xs, ys []float64) string {
	var b strings.Builder
	for _, x := range xs {
		fmt.Fprintf(&b, "%g %g m %g %g l S\n", x, ys[0], x, ys[len(ys)-1])
	}
	for _, y := range ys {
		fmt.Fprintf(&b, "%g %g m %g %g l S\n", xs[0], y, xs[len(xs)-1], y)
	}
	return b.String()
}

func TestEtiquetarLoQueNoSeVe(t *testing.T) {
	const visto, oculto = "BT /F1 10 Tf 0 Tr 50 700 Td (Se ve) Tj ET ", "BT /F1 10 Tf 3 Tr 50 %d Td (Reconocido) Tj ET "
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"solo el texto reconocido", fmt.Sprintf(oculto, 700), "P(Reconocido)"},
		{"donde no hay otro", visto + fmt.Sprintf(oculto, 600), "P(Se ve) P(Reconocido)"},
		{"debajo de otro", visto + fmt.Sprintf(oculto, 702), "P(Se ve)"},
		{"fuera de la hoja", visto + "BT /F1 10 Tf 0 Tr 50 900 Td (Fuera) Tj ET ", "P(Se ve)"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := comoSeLee(etiquetado(t, hojaDeTexto(t, c.contenido, "", ""), OpcionesDeEtiquetado{})); hay != c.quiero {
				t.Errorf("se lee %s, no %s", hay, c.quiero)
			}
		})
	}
}

// Lo que el autor ya dijo que no es contenido no se lee, esté donde esté.
func TestEtiquetarRespetaLosAdornos(t *testing.T) {
	texto := func(y int, dice string) string { return fmt.Sprintf("BT /F1 10 Tf 50 %d Td (%s) Tj ET ", y, dice) }
	contenido := texto(700, "Se lee") + "/Artifact BMC " + texto(600, "Adorno") + "EMC " +
		"/Artifact << /MCID 4 /Type /Pagination >> BDC " + texto(560, "Pagina 1") + "EMC " +
		"/Artifact BMC /Fm Do EMC /Medio Do"
	caja := "/Type /XObject /Subtype /Form /BBox [0 0 600 800] /Resources << /Font << /F1 5 0 R >> >>"
	d := hojaDeTexto(t, contenido, "/XObject << /Fm 9 0 R /Medio 10 0 R >>", "",
		flujoPDF(caja, []byte(texto(500, "Sello"))),
		flujoPDF(caja, []byte(texto(400, "Dentro")+"/Artifact BMC "+texto(300, "Marca")+"EMC")))
	nuevo := etiquetado(t, d, OpcionesDeEtiquetado{})
	if hay := comoSeLee(nuevo); hay != "P(Se lee) P(Dentro)" {
		t.Errorf("se lee %s", hay)
	}
	p, _ := nuevo.Pagina(0)
	raw, _ := nuevo.contenidoDePagina(p)
	queda := strings.Join(strings.Fields(string(raw)), " ")
	if n := strings.Count(queda, "/Artifact"); n != 3 || strings.Contains(queda, "/MCID 4") || !strings.Contains(queda, "/Type /Pagination") {
		t.Errorf("las marcas de adorno son %d:\n%s", n, queda)
	}
}

func TestEtiquetarPalabrasMarcadasUnaAUna(t *testing.T) {
	contenido := "BT /F1 10 Tf 50 700 Td /Span << /MCID 0 >> BDC (Cada ) Tj EMC /Span << /MCID 1 >> BDC (palabra ) Tj EMC /Span << /MCID 2 >> BDC (suelta) Tj EMC ET"
	d := etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{})
	if hay := comoSeLee(d); hay != "P(Cada palabra suelta)" {
		t.Errorf("se lee %s", hay)
	}
}

// Un enlace de una hoja apaisada con /Rotate va con su palabra.
func TestEtiquetarUnaHojaGirada(t *testing.T) {
	contenido := "BT /F1 10 Tf 0 1 -1 0 100 50 Tm (Uno dos tres) Tj 0 1 -1 0 112 50 Tm (cuatro cinco.) Tj ET BT /F1 10 Tf 0 1 -1 0 300 50 Tm (Otro parrafo) Tj ET"
	d := etiquetado(t, hojaDeTexto(t, contenido, "", "/Rotate 90 /Annots [9 0 R]",
		"<< /Type /Annot /Subtype /Link /Rect [102 48 115 110] /Border [0 0 0] /A << /S /URI /URI (https://sytue.eu/) >> >>"), OpcionesDeEtiquetado{})
	if hay := comoSeLee(d); hay != "P(Uno dos tres Link(cuatro cinco.)) P(Otro parrafo)" {
		t.Errorf("se lee %s", hay)
	}
}

// Un texto pintado a medio trazado no es lo que dice la norma, pero los hay: el adorno empieza
// detrás.
func TestEtiquetarUnTextoAMedioTrazado(t *testing.T) {
	d := etiquetado(t, hojaDeTexto(t, "50 690 100 20 re BT /F1 10 Tf 55 695 Td (Dentro) Tj ET 1 0 0 RG S", "", ""), OpcionesDeEtiquetado{})
	p, _ := d.Pagina(0)
	contenido, _ := d.contenidoDePagina(p)
	const quiero = "50 690 100 20 re /P << /MCID 0 >> BDC BT /F1 10 Tf 55 695 Td (Dentro) Tj ET EMC /Artifact BMC 1 0 0 RG S EMC"
	if hay := strings.Join(strings.Fields(string(contenido)), " "); hay != quiero {
		t.Errorf("queda\n%s\nno\n%s", hay, quiero)
	}
}

func TestEtiquetarTablas(t *testing.T) {
	celda := func(x, y float64, s string) string { return lineas("F1", 10, x, y, 12, s) }
	filas := func(datos ...[]string) string {
		var b strings.Builder
		for i, f := range datos {
			for j, s := range f {
				if s != "" {
					b.WriteString(celda(55+100*float64(j), 705-20*float64(i), s))
				}
			}
		}
		return b.String()
	}
	datos := filas([]string{"Pais", "Capital", "Habitantes"}, []string{"Francia", "Paris", "2.100"}, []string{"Italia", "Roma", "2.800"})
	const suTabla = "Table(TR(TH(Pais) TH(Capital) TH(Habitantes)) TR(TD(Francia) TD(Paris) TD(2.100)) TR(TD(Italia) TD(Roma) TD(2.800)))"
	xs, ys := []float64{50, 150, 250, 350}, []float64{720, 700, 680, 660}
	recuadros := ""
	for _, x := range xs[:3] {
		for _, y := range ys[1:] {
			recuadros += fmt.Sprintf("%g %g 100 20 re S\n", x, y)
		}
	}
	const prosa = "un renglon con sus siete palabras seguidas"
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"con rayas", rejillaDe(xs, ys) + datos, suTabla},
		{"con recuadros", recuadros + datos, suTabla},
		{"sin rayas", datos, suTabla},
		{
			"números arriba", rejillaDe(xs, ys) + filas([]string{"1", "2", "3"}, []string{"a", "b", "c"}, []string{"d", "e", "f"}),
			"Table(TR(TD(1) TD(2) TD(3)) TR(TD(a) TD(b) TD(c)) TR(TD(d) TD(e) TD(f)))",
		},
		{
			"una columna vacía no cuenta", rejillaDe(xs, ys) + filas([]string{"Pais", "", "Habitantes"}, []string{"Francia", "", "2.100"}, []string{"Italia", "", "2.800"}),
			"Table(TR(TH(Pais) TH(Habitantes)) TR(TD(Francia) TD(2.100)) TR(TD(Italia) TD(2.800)))",
		},
		{
			"un hueco sí", rejillaDe(xs, ys) + filas([]string{"Pais", "Capital", "Habitantes"}, []string{"Francia", "", "2.100"}, []string{"Italia", "Roma", "2.800"}),
			"Table(TR(TH(Pais) TH(Capital) TH(Habitantes)) TR(TD(Francia) TD() TD(2.100)) TR(TD(Italia) TD(Roma) TD(2.800)))",
		},
		{"un recuadro no es una tabla", rejillaDe([]float64{50, 350}, []float64{720, 660}) + celda(55, 700, "Un aviso"), "P(Un aviso)"},
		{
			"prosa en columnas", lineas("F1", 10, 50, 700, 12, prosa, prosa, prosa) + lineas("F1", 10, 320, 700, 12, prosa, prosa, prosa),
			"P(" + strings.TrimSpace(strings.Repeat(prosa+" ", 3)) + ") P(" + strings.TrimSpace(strings.Repeat(prosa+" ", 3)) + ")",
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := etiquetado(t, hojaDeTexto(t, c.contenido, "", ""), OpcionesDeEtiquetado{})
			if hay := comoSeLee(d); hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

// Lo que está uno al lado de otro no es siempre una tabla: aquí, lo que la distingue.
func TestColumnasQueNoSonTablas(t *testing.T) {
	a := func(x, y, paso float64, ls ...string) string { return lineas("F1", 10, x, y, paso, ls...) }
	seisCosas := []string{"Uno", "Dos", "Tres", "Cuatro", "Cinco", "Seis"}
	const (
		frase = "Una nota larga que explica lo de arriba"
		linea = "un renglon con sus siete palabras seguidas"
	)
	const empieza, sigue = "Un credito por cuidar a los menores", "de la casa y a los mayores de ella"
	palabras := func(y, paso float64, n int) string {
		return a(300, y, paso, []string{"Uno", "Dos", "Tres", "Cuatro"}[:n]...) + a(400, y, paso, []string{"Si", "No", "Si", "No"}[:n]...)
	}
	nota := make([]string, 14) // más de 500 letras
	for i := range nota {
		nota[i] = frase
	}
	larga := strings.Repeat(frase+" ", 4) + "…"
	// De dos filas: sin sus rayas no se sabría que lo es.
	tabla := rejillaDe([]float64{50, 200, 350}, []float64{720, 700, 680}) + a(55, 705, 20, "Pais", "Francia") + a(205, 705, 20, "Capital", "Paris")
	const suTabla = "Table(TR(TH(Pais) TH(Capital)) TR(TD(Francia) TD(Paris)))"
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"cada una a su paso", a(50, 700, 20, seisCosas...) + a(200, 700, 200, "Solo") + a(300, 700, 26, "Primera", "Segunda", "Tercera", "Cuarta", "Quinta"), "sin tabla"},
		{
			"a su paso, y al final cuadran tres", a(50, 700, 20, "Uno", "Dos", "Tres", "Cuatro", "Cinco", "Seis", "Siete", "Ocho", "Nueve", "Diez") +
				a(300, 700, 26, "Primera", "Segunda", "Tercera", "Cuarta", "Quinta") + a(300, 560, 20, "Octava", "Novena", "Decima"), "sin tabla",
		},
		{
			"celdas de dos renglones, centradas", a(50, 706, 12, "Pais o", "region") + a(200, 701, 20, "Capital") + a(350, 700, 20, "Moneda") +
				a(50, 670, 20, "Francia", "Italia") + a(200, 670, 20, "Paris", "Roma") + a(350, 670, 20, "Euro", "Euro") +
				a(50, 630, 12, "Grecia e", "Islas") + a(200, 624, 20, "Atenas") + a(350, 624, 20, "Euro"),
			"Table(TR(TH(Pais o region) TH(Capital) TH(Moneda)) TR(TD(Francia) TD(Paris) TD(Euro)) TR(TD(Italia) TD(Roma) TD(Euro)) TR(TD(P(Grecia e) P(Islas)) TD(Atenas) TD(Euro)))",
		},
		{
			"una fila con una sola celda", a(50, 700, 12, "Francia", "Italia", "Grecia", "Malta") + a(200, 700, 12, "Paris", "", "Atenas", "Valeta"),
			"Table(TR(TH(Francia) TH(Paris)) TR(TD(Italia) TD()) TR(TD(Grecia) TD(Atenas)) TR(TD(Malta) TD(Valeta)))",
		},
		{
			"y otra, que empieza en minúscula", a(50, 700, 20, "Francia", "italia", "Grecia", "Malta") + a(200, 700, 20, "Paris", "", "Atenas", "Valeta"),
			"Table(TR(TH(Francia) TH(Paris)) TR(TD(italia) TD()) TR(TD(Grecia) TD(Atenas)) TR(TD(Malta) TD(Valeta)))",
		},
		{
			"una columna vacía al lado", a(50, 706, 12, "Pais o", "region") + a(200, 701, 20, "Capital") + a(50, 670, 20, "Francia", "Italia") + a(200, 670, 20, "Paris", "Roma") + a(350, 670, 20, "Euro", "Euro"),
			"Table(TR(TH(Pais o region) TH(Capital) TH()) TR(TD(Francia) TD(Paris) TD(Euro)) TR(TD(Italia) TD(Roma) TD(Euro)))",
		},
		{
			"una columna vacía en medio", a(50, 706, 12, "Pais o", "Region") + a(350, 701, 12, "Moneda", "Oficial") + a(50, 670, 20, "Francia", "Italia") + a(200, 670, 20, "Paris", "Roma") + a(350, 670, 20, "Euro", "Euro"),
			"P(Pais o) P(Region) P(Moneda) P(Oficial) P(Francia) P(Italia) P(Paris) P(Roma) P(Euro) P(Euro)",
		},
		{
			"una nota debajo", a(50, 700, 12, "Francia", "Italia", "Grecia", "Fuente", "la de siempre") + a(200, 700, 12, "Paris", "Roma", "Atenas"),
			"Table(TR(TH(Francia) TH(Paris)) TR(TD(Italia) TD(Roma)) TR(TD(Grecia) TD(Atenas))) P(Fuente) P(la de siempre)",
		},
		{"dos renglones y dos palabras", palabras(700, 12, 4) + a(50, 700, 12, empieza, sigue, "Uno", "Dos"), "Table(TR(TH(" + empieza + ") TH(Uno) TH(Si)) TR(TD(" + sigue + ") TD(Dos) TD(No)) TR(TD(Uno) TD(Tres) TD(Si)) TR(TD(Dos) TD(Cuatro) TD(No)))"},
		{
			"y una fila entera de ellas", a(50, 706, 12, "Pais o", "region") + a(200, 700, 20, "Capital") + a(50, 670, 20, "Francia", "Italia") + a(200, 670, 20, "Paris", "Roma"),
			"Table(TR(TH(Pais o region) TH(Capital)) TR(TD(Francia) TD(Paris)) TR(TD(Italia) TD(Roma)))",
		},
		{
			"lo de encima y lo de debajo, no", a(50, 720, 20, "Paises", "Francia", "Italia", "Grecia", "Y nada mas") + a(200, 700, 20, "Paris", "Roma", "Atenas"),
			"P(Paises) Table(TR(TH(Francia) TH(Paris)) TR(TD(Italia) TD(Roma)) TR(TD(Grecia) TD(Atenas))) P(Y nada mas)",
		},
		{"con dos filas no basta", a(50, 700, 20, "Francia", "Italia", "Grecia") + a(200, 700, 40, "Paris", "Atenas"), "sin tabla"},
		{"dos filas partidas no son tres", a(50, 706, 12, "Uno", "dos") + a(200, 700, 20, "Tres") + a(50, 670, 12, "Cuatro", "cinco") + a(200, 664, 20, "Seis"), "sin tabla"},
		{
			"un párrafo al lado de unas palabras", a(50, 700, 12, "Un parrafo que empieza en su renglon", linea, linea, "Fin") + a(320, 700, 12, "Uno", "Dos", "Tres", "Cuatro") +
				a(420, 700, 12, "Uno", "Dos", "Tres", "Cuatro"), "sin tabla",
		},
		// Al lado de dos columnas de palabras, lo que no llega a ser un párrafo es de la tabla.
		{"frases de dos renglones", palabras(700, 24, 3) + a(50, 700, 12, empieza, sigue) + a(50, 652, 12, empieza, sigue), "Table(TR(TH(" + empieza + " " + sigue + ") TH(Uno) TH(Si)) TR(TD() TD(Dos) TD(No)) TR(TD(" + empieza + " " + sigue + ") TD(Tres) TD(Si)))"},
		{"frases con una palabra en medio", palabras(700, 12, 4) + a(50, 700, 12, empieza, "Uno", empieza, sigue), "Table(TR(TH(" + empieza + ") TH(Uno) TH(Si)) TR(TD(Uno) TD(Dos) TD(No)) TR(TD(" + empieza + ") TD(Tres) TD(Si)) TR(TD(" + sigue + ") TD(Cuatro) TD(No)))"},
		{"frases separadas", palabras(700, 20, 3) + a(50, 700, 20, empieza, sigue, empieza), "Table(TR(TH(" + empieza + ") TH(Uno) TH(Si)) TR(TD(" + sigue + ") TD(Dos) TD(No)) TR(TD(" + empieza + ") TD(Tres) TD(Si)))"},
		{"una que acaba a medio renglón", palabras(700, 12, 3) + a(50, 700, 12, empieza, "y acaba en este de aqui", empieza), "Table(TR(TH(" + empieza + ") TH(Uno) TH(Si)) TR(TD(y acaba en este de aqui) TD(Dos) TD(No)) TR(TD(" + empieza + ") TD(Tres) TD(Si)))"},
		{
			"frases que no siguen", a(50, 700, 12, "Un credito por cuidar a menores", "Los gastos de estudios del articulo", "Otras cosas que se pueden restar") + a(320, 700, 12, "10 %", "20 %", "30 %") + a(420, 700, 12, "Si", "No", "Si"),
			"Table(TR(TD(Un credito por cuidar a menores) TD(10 %) TD(Si)) TR(TD(Los gastos de estudios del articulo) TD(20 %) TD(No)) TR(TD(Otras cosas que se pueden restar) TD(30 %) TD(Si)))",
		},
		{"una nota debajo, en su recuadro", tabla + "50 500 300 180 re S\n" + a(55, 668, 12, nota...), suTabla + " P(" + larga + ")"},
		{"una nota encima, en su recuadro", "1 0 0 1 0 -200 cm 50 720 300 180 re S\n" + a(55, 888, 12, nota...) + tabla, "P(" + larga + ") " + suTabla},
		{
			"dos notas, cada una en el suyo", tabla + "50 590 300 90 re S 50 500 300 90 re S\n" + a(55, 668, 12, nota[:7]...) + a(55, 578, 12, nota[:7]...),
			suTabla + " P(" + larga + ") P(" + larga + ")",
		},
		{"una corta sí es de la tabla", tabla + "50 660 300 20 re S\n" + a(55, 665, 12, frase), strings.TrimSuffix(suTabla, ")") + " TR(TD(" + frase + ")))"},
		{
			"el marco de un cartel", rejillaDe([]float64{50, 300, 550}, []float64{800, 660, 640}) + "50 640 m 50 20 l 550 20 l 550 640 l S\n" +
				a(55, 788, 9, nota...) + a(305, 788, 9, nota...) + a(55, 645, 12, "Uno") + a(305, 645, 12, "Dos") + a(55, 628, 9, slices.Concat(nota, nota, nota)...), "sin tabla",
		},
		{
			"un recuadro con columnas dentro", rejillaDe([]float64{50, 400, 550}, []float64{720, 560, 540}) + a(55, 705, 20, seisCosas...) +
				a(250, 699, 20, "Primera", "Segunda", "Tercera", "Cuarta", "Quinta") + a(405, 705, 20, "Al lado") + a(55, 545, 20, "Debajo") + a(405, 545, 20, "Fin"), "sin tabla",
		},
		{
			"la viñeta y su guion", "BT /F1 10 Tf 50 700 Td (\225) Tj 25 0 Td (- uno) Tj -25 -14 Td (\225) Tj 25 0 Td (- dos) Tj -25 -14 Td (\225) Tj 25 0 Td (- \"tres\") Tj ET\n",
			"L(LI(Lbl(•) LBody(- uno)) LI(Lbl(•) LBody(- dos)) LI(Lbl(•) LBody(- \"tres\")))",
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			hay := comoSeLee(etiquetado(t, hojaDeTexto(t, c.contenido, "", ""), OpcionesDeEtiquetado{}))
			if c.quiero == "sin tabla" {
				if strings.Contains(hay, "Table(") {
					t.Errorf("no es una tabla, y se lee\n%s", hay)
				}
			} else if hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

// atributosDelTipo son los /A de los elementos de ese tipo.
func atributosDelTipo(d *PDFDoc, tipo pdfName) []pdfDict {
	var out []pdfDict
	d.estructura().recorrer(func(e *elementoLeido) {
		if e.tipo == tipo {
			a, _ := d.resolver(e.dict["A"]).(pdfDict)
			out = append(out, a)
		}
	})
	return out
}

func TestEtiquetarCeldasQueOcupanVarias(t *testing.T) {
	// La primera fila es una sola celda, y la primera columna, otra de dos filas.
	contenido := "50 660 300 60 re S 50 700 m 350 700 l S 150 700 m 150 660 l S 250 700 m 250 660 l S 150 680 m 350 680 l S\n" +
		lineas("F1", 10, 55, 705, 12, "Ventas") + lineas("F1", 10, 55, 675, 12, "Norte") +
		lineas("F1", 10, 155, 685, 12, "Enero") + lineas("F1", 10, 255, 685, 12, "Febrero") +
		lineas("F1", 10, 155, 665, 12, "10") + lineas("F1", 10, 255, 665, 12, "20")
	d := etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{})
	const quiero = "Table(TR(TH(Ventas)) TR(TD(Norte) TD(Enero) TD(Febrero)) TR(TD(10) TD(20)))"
	if hay := comoSeLee(d); hay != quiero {
		t.Fatalf("se lee %s", hay)
	}
	if a := atributosDelTipo(d, etCabecera)[0]; a["ColSpan"] != int64(3) || a["RowSpan"] != nil || a["Scope"] != pdfName("Column") || a["O"] != pdfName(etTabla) {
		t.Errorf("la cabecera: %v", a)
	}
	if a := atributosDelTipo(d, etCelda); a[0]["RowSpan"] != int64(2) || a[0]["ColSpan"] != nil || a[1] != nil {
		t.Errorf("las celdas: %v", a)
	}
	for _, p := range AccesibilidadPDF(d).Problemas {
		if p.Codigo == accTablaIrregular || p.Codigo == accTablaSinCabecera {
			t.Errorf("la tabla está bien, y dice %+v", p)
		}
	}
}

// Un formulario dibujado con rayas, con las columnas de cada fila en su sitio, no es una tabla.
func TestUnFormularioNoEsUnaTabla(t *testing.T) {
	contenido := "50 640 500 80 re S 50 700 m 550 700 l S 50 680 m 550 680 l S 50 660 m 550 660 l S\n" +
		"200 720 m 200 700 l S 300 700 m 300 680 l S 380 700 m 380 680 l S 120 680 m 120 660 l S 440 660 m 440 640 l S\n"
	for _, c := range []struct {
		x, y float64
		s    string
	}{{55, 705, "Nombre"}, {205, 705, "Apellidos"}, {55, 685, "Calle"}, {305, 685, "Piso"}, {385, 685, "Puerta"}, {55, 665, "Codigo"}, {125, 665, "Ciudad"}, {55, 645, "Correo"}, {445, 645, "Edad"}} {
		contenido += lineas("F1", 9, c.x, c.y, 12, c.s)
	}
	d := etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{})
	if strings.Contains(comoSeLee(d), "Table(") {
		t.Errorf("se lee %s", comoSeLee(d))
	}
}

// unPixel es una imagen, que va en el objeto 9.
func unPixel() string {
	return flujoPDF("/Type /XObject /Subtype /Image /Width 1 /Height 1 /BitsPerComponent 8 /ColorSpace /DeviceGray", []byte{90})
}

func TestEtiquetarImagenes(t *testing.T) {
	texto := lineas("F1", 10, 50, 700, 12, "Arriba.") + lineas("F1", 10, 50, 400, 12, "Abajo.")
	foto := func(x, y, w, h float64) string { return fmt.Sprintf("q %g 0 0 %g %g %g cm /Im Do Q\n", w, h, x, y) }
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"entre dos párrafos", texto + foto(50, 450, 200, 200), "P(Arriba.) Figure() P(Abajo.)"},
		{"en pedazos", texto + foto(50, 550, 200, 100) + foto(50, 450, 200, 100), "P(Arriba.) Figure() P(Abajo.)"},
		{"dos", texto + foto(50, 450, 100, 100) + foto(250, 450, 100, 100), "P(Arriba.) Figure() Figure() P(Abajo.)"},
		{"un adorno", texto + foto(50, 450, 8, 8), "P(Arriba.) P(Abajo.)"},
		{"un fondo", foto(0, 0, 600, 800) + texto, "P(Arriba.) P(Abajo.)"},
		{"la hoja entera", foto(0, 0, 600, 800), "Figure()"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := etiquetado(t, hojaDeTexto(t, c.contenido, "/XObject << /Im 9 0 R >>", "", unPixel()), OpcionesDeEtiquetado{})
			if hay := comoSeLee(d); hay != c.quiero {
				t.Errorf("se lee %s y tenía que ser %s", hay, c.quiero)
			}
		})
	}
}

func TestEtiquetarEnlacesYCampos(t *testing.T) {
	contenido := "BT /F1 10 Tf 50 700 Td (Mira ) Tj (la norma) Tj ( entera.) Tj ET\n" + lineas("F1", 10, 50, 650, 12, "Nombre:") + lineas("F1", 10, 50, 600, 12, "Fin.")
	d := hojaDeTexto(t, contenido, "", "/Annots [9 0 R 10 0 R 11 0 R 12 0 R 13 0 R]",
		`<< /Type /Annot /Subtype /Link /Rect [72 696 111 710] /A << /S /URI /URI (https://ejemplo.eu/norma) >> >>`,
		`<< /Type /Annot /Subtype /Link /Rect [300 500 400 520] /A << /S /URI /URI (https://ejemplo.eu/hueco) >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /Rect [100 645 300 662] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (oculto) /F 2 /Rect [100 545 300 562] >>`,
		`<< /Type /Annot /Subtype /Popup /Rect [100 445 300 462] >>`)
	nuevo := etiquetado(t, d, OpcionesDeEtiquetado{Idioma: "es-ES"})
	const quiero = "P(Mira entera. Link(la norma)) P(Nombre:) Form() P(Fin.) Link()"
	if hay := comoSeLee(nuevo); hay != quiero {
		t.Errorf("se lee %s", hay)
	}
	for num, dice := range map[int]string{9: "la norma", 10: "https://ejemplo.eu/hueco"} {
		ad, _ := nuevo.resolver(pdfRef{Num: num}).(pdfDict)
		if s := textoDeObjeto(nuevo, ad["Contents"]); s != dice {
			t.Errorf("el enlace %d dice %q", num, s)
		}
	}
	informe := AccesibilidadPDF(nuevo)
	if informe.Idioma != "es-ES" {
		t.Errorf("el idioma es %q", informe.Idioma)
	}
	if i := slices.IndexFunc(informe.Problemas, func(p ProblemaAccesible) bool { return p.Codigo == accCampoSinNombre }); i < 0 || informe.Problemas[i].Detalle != "nombre" {
		t.Errorf("no dice que el campo no tiene nombre: %+v", informe.Problemas)
	}
	// El orden del enlace dentro del párrafo es el del texto.
	var p *elementoLeido
	nuevo.estructura().recorrer(func(e *elementoLeido) {
		if e.tipo == etParrafo && p == nil {
			p = e
		}
	})
	if len(p.hijos) != 3 || p.hijos[1].elemento == nil || p.hijos[0].elemento != nil {
		t.Errorf("el enlace no va entre las palabras: %+v", p.hijos)
	}
}

func TestLoQueSeRepiteEnCadaPagina(t *testing.T) {
	paginas := make([]string, 0, 4)
	for i, n := range []string{"uno", "dos", "tres", "cuatro"} {
		paginas = append(paginas, lineas("F1", 10, 50, 760, 12, "Informe anual")+lineas("F1", 10, 50, 600, 12, "Lo que dice la pagina numero "+n+" y solo ella")+
			lineas("F1", 10, 290, 30, 12, fmt.Sprintf("Pagina %d", 9+i)))
	}
	d := etiquetado(t, variasHojas(t, paginas...), OpcionesDeEtiquetado{})
	const quiero = "P(Lo que dice la pagina numero uno y solo ella) P(Lo que dice la pagina numero dos y solo ella) " +
		"P(Lo que dice la pagina numero tres y solo ella) P(Lo que dice la pagina numero cuatro y solo ella)"
	if hay := comoSeLee(d); hay != quiero {
		t.Errorf("se lee %s", hay)
	}
	p, _ := d.Pagina(0)
	contenido, _ := d.contenidoDePagina(p)
	for _, lado := range []string{"/Header", "/Footer"} {
		if !bytes.Contains(contenido, []byte("/Artifact << /Type /Pagination /Subtype "+lado)) {
			t.Errorf("no marca el %s:\n%s", lado, contenido)
		}
	}
}

// Arriba de cada hoja y en letra más grande que el texto: el título de un capítulo solo cambia de
// número, y no es la cabecera de la página; el número de la página, sí.
func TestTitulosQueSoloCambianDeNumero(t *testing.T) {
	for _, c := range []struct {
		arriba string // «#» es la página y «@», cuatro más
		quiero string
	}{
		{"Capitulo #", "H1(Capitulo 1) P(Lo que dice la hoja uno.) H1(Capitulo 2) P(Lo que dice la hoja dos.) H1(Capitulo 3) P(Lo que dice la hoja tres.)"},
		{"Capitulo # bis", "H1(Capitulo 1 bis) P(Lo que dice la hoja uno.) H1(Capitulo 2 bis) P(Lo que dice la hoja dos.) H1(Capitulo 3 bis) P(Lo que dice la hoja tres.)"},
		// El primer número no es el de la página: son tres títulos.
		{"Tema @ de 9", "H1(Tema 5 de 9) P(Lo que dice la hoja uno.) H1(Tema 6 de 9) P(Lo que dice la hoja dos.) H1(Tema 7 de 9) P(Lo que dice la hoja tres.)"},
		{"Pagina # de 3", "P(Lo que dice la hoja uno.) P(Lo que dice la hoja dos.) P(Lo que dice la hoja tres.)"},
		{"#", "P(Lo que dice la hoja uno.) P(Lo que dice la hoja dos.) P(Lo que dice la hoja tres.)"},
		{"Informe de 2026", "P(Lo que dice la hoja uno.) P(Lo que dice la hoja dos.) P(Lo que dice la hoja tres.)"},
	} {
		paginas := make([]string, 0, 3)
		for i, n := range []string{"uno", "dos", "tres"} {
			paginas = append(paginas, lineas("F1", 20, 50, 760, 12, strings.NewReplacer("#", strconv.Itoa(i+1), "@", strconv.Itoa(i+5)).Replace(c.arriba))+lineas("F1", 10, 50, 600, 12, "Lo que dice la hoja "+n+"."))
		}
		if hay := comoSeLee(etiquetado(t, variasHojas(t, paginas...), OpcionesDeEtiquetado{})); hay != c.quiero {
			t.Errorf("%s: se lee %s", c.arriba, hay)
		}
	}
}

func TestEtiquetarLoDeUnFormulario(t *testing.T) {
	formulario := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 200 50] /Resources << /Font << /F1 5 0 R >> >>", []byte("BT /F1 10 Tf 5 20 Td (Un sello) Tj ET"))
	contenido := lineas("F1", 10, 50, 700, 12, "Antes.") + "q 1 0 0 1 50 600 cm /Fm Do Q q 1 0 0 1 50 500 cm /Fm Do Q\n"
	d := hojaDeTexto(t, contenido, "/XObject << /Fm 9 0 R >>", "", formulario)
	nuevo := etiquetado(t, d, OpcionesDeEtiquetado{})
	if hay := comoSeLee(nuevo); hay != "P(Antes.) P(Un sello) P(Un sello)" {
		t.Errorf("se lee %s", hay)
	}
	// Cada uso es suyo: un formulario con marcas no se puede dibujar dos veces.
	p, _ := nuevo.Pagina(0)
	recursos, _ := nuevo.resolver(p.dict["Resources"]).(pdfDict)
	cat, _ := nuevo.resolver(recursos["XObject"]).(pdfDict)
	if len(cat) != 3 {
		t.Errorf("los formularios: %v", clavesOrdenadas(cat))
	}
}

func TestVolverAEtiquetar(t *testing.T) {
	const contenido = "/P << /MCID 0 >> BDC BT /F1 10 Tf 50 700 Td (Uno.) Tj ET EMC\n" +
		"/Span << /MCID 1 /ActualText (dos) >> BDC BT /F1 10 Tf 50 650 Td (2.) Tj ET EMC\n" +
		"/Artifact << /MCID 2 >> BDC BT /F1 10 Tf 50 600 Td (Un adorno.) Tj ET EMC\n"
	d := hojaCon(t, "/StructTreeRoot 9 0 R", contenido, "", "/StructParents 0",
		"<< /Type /StructTreeRoot /K 10 0 R /ParentTree << /Nums [0 [10 0 R 10 0 R 10 0 R]] >> >>",
		"<< /Type /StructElem /S /P /P 9 0 R /Pg 3 0 R /K [0 1 2] >>")
	if _, err := EtiquetarPDF(d, OpcionesDeEtiquetado{}); !errors.Is(err, errYaEtiquetado) {
		t.Fatalf("no dice que ya lo está: %v", err)
	}
	nuevo := etiquetado(t, d, OpcionesDeEtiquetado{Rehacer: true})
	if hay := comoSeLee(nuevo); hay != "P(Uno.) P(dos)" {
		t.Errorf("se lee %s", hay)
	}
	p, _ := nuevo.Pagina(0)
	escrito, _ := nuevo.contenidoDePagina(p)
	if n := bytes.Count(escrito, []byte("MCID")); n != 2 || !bytes.Contains(escrito, []byte("/ActualText")) {
		t.Errorf("las marcas:\n%s", escrito)
	}
	// Las claves de antes no se vuelven a usar.
	if n, _ := comoEntero(p.dict["StructParents"]); n < 1 {
		t.Errorf("la página usa la clave %d", n)
	}
}

func TestEtiquetarConTituloEIdioma(t *testing.T) {
	d := hojaDeTexto(t, lineas("F1", 10, 50, 700, 12, "Hola."), "", "", "<< /Title (Un informe) >>")
	d.trailer["Info"] = pdfRef{Num: 9}
	if _, err := EtiquetarPDF(d, OpcionesDeEtiquetado{Idioma: "español"}); err == nil {
		t.Error("admite «español» como idioma")
	}
	out, err := EtiquetarPDF(d, OpcionesDeEtiquetado{Idioma: "es"})
	if err != nil {
		t.Fatal(err)
	}
	informe := AccesibilidadPDF(reabrir(t, out))
	if !informe.Etiquetado || informe.Idioma != "es" || informe.Titulo != "Un informe" || len(informe.Problemas) > 0 {
		t.Errorf("queda %+v", informe)
	}
	for _, s := range []string{"es", "pt-BR", "zh-Hant", "ast", "de-CH-1996"} {
		if !esIdioma(s) {
			t.Errorf("%q es un idioma", s)
		}
	}
	for _, s := range []string{"", "e", "español", "es_ES", "es-", "-es", "1a", "es-ES-abcdefghi", "Spanish"} {
		if esIdioma(s) {
			t.Errorf("%q no es un idioma", s)
		}
	}
}

// Las cajas de fondo de una presentación (fondo de diapositiva + cabecera + barra lateral, o
// tarjetas con título y viñetas) no deben etiquetarse como una tabla.
func TestCajasDePresentacionNoSonTabla(t *testing.T) {
	// Diapositiva con fondo entero, cabecera superpuesta y barra lateral.
	diapo1 := "0.95 0.95 0.95 rg 0 0 600 800 re f " +
		"0.1 0.2 0.5 rg 0 700 600 100 re f " +
		"0.85 0.85 0.9 rg 0 0 180 800 re f 0 g " +
		lineas("F1", 18, 220, 740, 22, "Resultados anuales") +
		lineas("F1", 10, 20, 620, 14, "Resumen", "Ventas", "Margen") +
		lineas("F1", 12, 220, 620, 16, "Crecimiento sostenido en todos los mercados")
	if hay := comoSeLee(etiquetado(t, hojaDeTexto(t, diapo1, "", ""), OpcionesDeEtiquetado{})); strings.Contains(hay, "Table(") {
		t.Errorf("la diapositiva con cabecera y barra lateral salió como tabla:\n%s", hay)
	}
	// Tarjetas 2×2 rellenas con título grande + texto dentro.
	diapo2 := "0.9 0.95 1 rg 40 420 250 200 re f 310 420 250 200 re f 40 200 250 200 re f 310 200 250 200 re f 0 g " +
		lineas("F1", 16, 60, 580, 20, "Bloque A") + lineas("F1", 10, 60, 540, 14, "Detalle del bloque A") +
		lineas("F1", 16, 330, 580, 20, "Bloque B") + lineas("F1", 10, 330, 540, 14, "Detalle del bloque B") +
		lineas("F1", 16, 60, 360, 20, "Bloque C") + lineas("F1", 10, 60, 320, 14, "Detalle del bloque C") +
		lineas("F1", 16, 330, 360, 20, "Bloque D") + lineas("F1", 10, 330, 320, 14, "Detalle del bloque D")
	if hay := comoSeLee(etiquetado(t, hojaDeTexto(t, diapo2, "", ""), OpcionesDeEtiquetado{})); strings.Contains(hay, "Table(") {
		t.Errorf("las tarjetas de diapositiva salieron como tabla:\n%s", hay)
	}
}

// Los marcadores (/Outlines) sirven de pista para marcar títulos y su nivel aunque vayan
// en el mismo cuerpo y peso que el texto corriente.
func TestEtiquetarTitulosConMarcadores(t *testing.T) {
	contenido := lineas("F1", 10, 50, 720, 14, "Introduccion") +
		lineas("F1", 10, 50, 680, 14, "Este parrafo va en texto corriente de diez puntos.") +
		lineas("F1", 10, 50, 630, 14, "Antecedentes") +
		lineas("F1", 10, 50, 590, 14, "Otro parrafo del mismo cuerpo y sin negrita.")
	d := hojaCon(t, "/Outlines 9 0 R", contenido, "", "",
		"<< /Type /Outlines /First 10 0 R /Last 10 0 R /Count 2 >>",
		"<< /Title (Introduccion) /Parent 9 0 R /First 11 0 R /Last 11 0 R /Count 1 /Dest [3 0 R /XYZ 0 720 0] >>",
		"<< /Title (Antecedentes) /Parent 10 0 R /Dest [3 0 R /XYZ 0 630 0] >>")
	hay := comoSeLee(etiquetado(t, d, OpcionesDeEtiquetado{}))
	quiero := "H1(Introduccion) P(Este parrafo va en texto corriente de diez puntos.) H2(Antecedentes) P(Otro parrafo del mismo cuerpo y sin negrita.)"
	if hay != quiero {
		t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, quiero)
	}
}

// Los pies junto a una figura o a una tabla se etiquetan como Caption y no como título ni párrafo suelto.
func TestEtiquetarPiesDeFigura(t *testing.T) {
	contenido := "q 200 0 0 150 50 500 cm /Im Do Q\n" +
		lineas("F2", 10, 50, 480, 12, "Figura 1. Evolucion anual de ingresos.") +
		lineas("F1", 10, 50, 420, 12, "Texto posterior del informe.")
	hay := comoSeLee(etiquetado(t, hojaDeTexto(t, contenido, "/XObject << /Im 9 0 R >>", "", unPixel()), OpcionesDeEtiquetado{}))
	quiero := "Figure() Caption(Figura 1. Evolucion anual de ingresos.) P(Texto posterior del informe.)"
	if hay != quiero {
		t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, quiero)
	}
}

// Una tabla con líneas verticales y cabecera separada pero sin rayas horizontales entre filas
// de datos parte las filas por sus renglones alineados, también cuando ninguna columna es numérica.
func TestEtiquetarTablaPartiendoFilasConLineas(t *testing.T) {
	xs := []float64{50, 170, 290, 410}
	contenido := rejillaDe(xs, []float64{700, 680, 610}) +
		lineas("F1", 10, 55, 686, 12, "Pais") + lineas("F1", 10, 175, 686, 12, "Capital") + lineas("F1", 10, 295, 686, 12, "Moneda") +
		lineas("F1", 10, 55, 666, 18, "Francia", "Italia", "Grecia") +
		lineas("F1", 10, 175, 666, 18, "Paris", "Roma", "Atenas") +
		lineas("F1", 10, 295, 666, 18, "Euro", "Euro", "Euro")
	hay := comoSeLee(etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{}))
	quiero := "Table(TR(TH(Pais) TH(Capital) TH(Moneda)) " +
		"TR(TD(Francia) TD(Paris) TD(Euro)) " +
		"TR(TD(Italia) TD(Roma) TD(Euro)) " +
		"TR(TD(Grecia) TD(Atenas) TD(Euro)))"
	if hay != quiero {
		t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, quiero)
	}
}

// Índices a dos columnas, portadas que no deben leerse como listas numeradas y figuras
// vectoriales o de mapa de bits con rótulos sueltos.
func TestEtiquetarIndiceDosColumnasPortadaYRotulos(t *testing.T) {
	t.Run("indice a dos columnas", func(t *testing.T) {
		contenido := lineas("F1", 16, 50, 740, 20, "Contenido") +
			lineas("F1", 10, 50, 700, 14, "Uno ......... 1", "Dos ......... 5", "Tres ........ 9") +
			lineas("F1", 10, 320, 700, 14, "Cuatro ...... 12", "Cinco ....... 18", "Seis ........ 24")
		hay := comoSeLee(etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{}))
		if !strings.Contains(hay, "TOC(TOCI(Uno ......... 1) TOCI(Dos ......... 5) TOCI(Tres ........ 9))") ||
			!strings.Contains(hay, "TOC(TOCI(Cuatro ...... 12) TOCI(Cinco ....... 18) TOCI(Seis ........ 24))") {
			t.Errorf("el índice a dos columnas se lee:\n%s", hay)
		}
	})
	t.Run("portada con iniciales y edicion no es lista", func(t *testing.T) {
		contenido := lineas("F1", 24, 180, 680, 28, "Geometria y Topologia") +
			lineas("F1", 10, 210, 600, 16, "J. R. Smith") +
			lineas("F1", 10, 220, 580, 16, "M. Garcia") +
			lineas("F1", 10, 230, 540, 16, "2. Edition")
		hay := comoSeLee(etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{}))
		if strings.Contains(hay, "L(") {
			t.Errorf("la portada se leyó como una lista:\n%s", hay)
		}
	})
	t.Run("figura multiparte con rotulos flotantes", func(t *testing.T) {
		// Un diagrama de 6 trazos (triángulo + líneas interiores) con rótulos A y B pegados a sus vértices.
		diagrama := "100 500 m 200 500 l S 200 500 m 150 580 l S 150 580 m 100 500 l S " +
			"150 500 m 150 580 l S 125 540 m 175 540 l S 100 500 m 175 540 l S\n"
		contenido := lineas("F1", 10, 50, 650, 12, "Texto anterior del teorema.") +
			diagrama +
			lineas("F1", 9, 90, 495, 11, "A") +
			lineas("F1", 9, 203, 495, 11, "B") +
			lineas("F1", 10, 50, 430, 12, "Texto siguiente del teorema.")
		hay := comoSeLee(etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{}))
		if strings.Contains(hay, "P(A)") || strings.Contains(hay, "P(B)") || !strings.Contains(hay, "Figure(") {
			t.Errorf("los rótulos del diagrama salieron sueltos:\n%s", hay)
		}
	})
}
