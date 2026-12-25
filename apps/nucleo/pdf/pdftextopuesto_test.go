// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

// hojaDeTexto es un documento de una página de 600×800 con ese contenido y las fuentes F1,
// Helvetica; F2, Helvetica-Bold; F3, Times-Roman; y F4, Courier. Lo de más empieza en el
// objeto 9, y lo que entra en /Resources o en la página, en recursos y pagina.
func hojaDeTexto(t *testing.T, contenido, recursos, pagina string, extra ...string) *PDFDoc {
	t.Helper()
	return hojaCon(t, "", contenido, recursos, pagina, extra...)
}

// hojaCon es la misma, con algo más en el catálogo.
func hojaCon(t *testing.T, catalogo, contenido, recursos, pagina string, extra ...string) *PDFDoc {
	t.Helper()
	fuente := func(nombre string) string {
		return `<< /Type /Font /Subtype /Type1 /BaseFont /` + nombre + ` /Encoding /WinAnsiEncoding >>`
	}
	objs := append([]string{
		`<< /Type /Catalog /Pages 2 0 R ` + catalogo + ` >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R /Resources << ` + recursos +
			` /Font << /F1 5 0 R /F2 6 0 R /F3 7 0 R /F4 8 0 R /F5 9 0 R >> >> ` + pagina + ` >>`,
		flujoPDF("", []byte(contenido)),
		fuente("Helvetica"), fuente("Helvetica-Bold"), fuente("Times-Roman"), fuente("Courier"),
	}, extra...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

func bloquesDe(t *testing.T, d *PDFDoc) []TextoDePagina {
	t.Helper()
	ts, err := d.TextosDeLaPagina(0)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

// unTexto es el único bloque de la página.
func unTexto(t *testing.T, d *PDFDoc) TextoDePagina {
	t.Helper()
	ts := bloquesDe(t, d)
	if len(ts) != 1 {
		t.Fatalf("hay %d bloques: %q", len(ts), losTextos(ts))
	}
	return ts[0]
}

func losTextos(ts []TextoDePagina) []string {
	out := make([]string, len(ts))
	for i, b := range ts {
		out[i] = b.Texto
	}
	return out
}

// lineas escribe cada una con Td, a ese interlineado.
func lineas(fuente string, tam, x, y, entre float64, textos ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "BT /%s %g Tf %g %g Td", fuente, tam, x, y)
	for i, s := range textos {
		if i > 0 {
			fmt.Fprintf(&b, " 0 %g Td", -entre)
		}
		fmt.Fprintf(&b, " (%s) Tj", s)
	}
	b.WriteString(" ET\n")
	return b.String()
}

func TestLosBloquesDeTexto(t *testing.T) {
	const (
		uno  = "El texto de un parrafo largo que ocupa varios"
		dos  = "renglones se junta en un solo bloque aunque cada"
		tres = "uno vaya por su cuenta."
	)
	casos := []struct {
		nombre, contenido string
		quiere            []string
	}{
		{"un párrafo", lineas("F1", 12, 50, 700, 14, uno, dos, tres), []string{uno + " " + dos + " " + tres}},
		{
			"dos párrafos separados", lineas("F1", 12, 50, 700, 14, uno, dos, tres) + lineas("F1", 12, 50, 640, 14, "Otro."),
			[]string{uno + " " + dos + " " + tres, "Otro."},
		},
		{
			"una línea corta acaba el párrafo", lineas("F1", 12, 50, 700, 14, uno, "corta.", "Otro que sigue debajo, seguido del que hay"),
			[]string{uno + " corta.\nOtro que sigue debajo, seguido del que hay"},
		},
		{
			"una palabra partida", lineas("F1", 12, 50, 700, 14, "El texto de un parrafo que se parte en una pala-", "bra y sigue."),
			[]string{"El texto de un parrafo que se parte en una palabra y sigue."},
		},
		{
			"dos columnas", lineas("F1", 12, 50, 700, 14, "Izquierda", "de dos") + lineas("F1", 12, 300, 700, 14, "Derecha", "tambien"),
			[]string{"Izquierda\nde dos", "Derecha\ntambien"},
		},
		{
			"celdas de un solo operador", "BT /F1 12 Tf 50 700 Td [(Nombre) -9000 (Edad) -9000 (Ciudad)] TJ ET",
			[]string{"Nombre", "Edad", "Ciudad"},
		},
		{"huecos de TJ entre palabras", "BT /F1 12 Tf 50 700 Td [(sin) -300 (espa) 20 (cios)] TJ ET", []string{"sin espacios"}},
		{"operadores sueltos de una línea", "BT /F1 12 Tf 50 700 Td (Tres) Tj 27 0 Td (trozos) Tj 36 0 Td (son) Tj ET", []string{"Tres trozos son"}},
		{"negrita a mitad de línea", "BT /F1 12 Tf 50 700 Td (Una ) Tj /F2 12 Tf (palabra) Tj /F1 12 Tf ( fuerte) Tj ET", []string{"Una palabra fuerte"}},
		{"un exponente", "BT /F1 12 Tf 50 700 Td (x) Tj /F1 7 Tf 5 Ts (2) Tj 0 Ts /F1 12 Tf ( y) Tj ET", []string{"x2 y"}},
		{"cuerpos distintos", lineas("F1", 24, 50, 700, 14, "Titular") + lineas("F1", 12, 50, 676, 14, "Entradilla"), []string{"Titular", "Entradilla"}},
		{
			"una lista", lineas("F1", 12, 70, 700, 14, "Primero de la lista", "Segundo de la lista") + lineas("F1", 12, 50, 700, 14, "\\225", "\\225"),
			[]string{"•\tPrimero de la lista\n•\tSegundo de la lista"},
		},
		{"una lista numerada", lineas("F1", 12, 50, 700, 14, "1. Uno", "2. Dos", "10. Diez"), []string{"1. Uno\n2. Dos\n10. Diez"}},
		{"comilla y comillas", "BT /F1 12 Tf 14 TL 50 700 Td (Una) Tj (Dos) ' 0 0 (Tres) \" ET", []string{"Una\nDos\nTres"}},
		{"girado", "BT /F1 12 Tf 0 1 -1 0 100 100 Tm (Sube) Tj ET", []string{"Sube"}},
		{"lo que no se ve", "BT /F1 12 Tf 3 Tr 50 700 Td (Oculto) Tj 0 Tr 0 -200 Td (Visto) Tj 0 -900 Td (Fuera) Tj ET", []string{"Visto"}},
		{"fuera de su recorte", "q 0 0 100 100 re W n BT /F1 12 Tf 50 700 Td (Cortado) Tj ET Q BT /F1 12 Tf 50 600 Td (Visto) Tj ET", []string{"Visto"}},
		{"una sombra debajo", "BT 0.5 g /F1 12 Tf 50.6 699.4 Td (Sombra) Tj 0 g -0.6 0.6 Td (Sombra) Tj ET", []string{"Sombra"}},
		{"copias cortadas en sitios distintos", "BT /F1 12 Tf 50 700 Td (Uno:) Tj 0.2 0 Td (Uno:) Tj 21.8 0 Td (: dos) Tj 3.5 0.2 Td ( dos) Tj ET", []string{"Uno: dos"}},
		{"el espaciado como hueco", "BT /F1 12 Tf 50 700 Td (solo) Tj 27 0 Td 3 Tc (af) Tj 13 0 Td 0 Tc (ew mas) Tj ET", []string{"solo a few mas"}},
		{"y repintado para que salga más negro", "BT /F1 12 Tf 50 700 Td (solo) Tj 27 0 Td 3 Tc (af) Tj 13 0 Td 0 Tc (ew mas) Tj -12.8 0 Td 3 Tc (af) Tj ET", []string{"solo a few mas"}},
		{"un espaciado de verdad", "BT /F1 12 Tf 50 700 Td 3 Tc (cla) Tj 23.34 0 Td (ro) Tj ET", []string{"claro"}},
		{"puntos de otras clases", lineas("F1", 12, 70, 700, 14, "Hueco", "Otro") + lineas("F4", 12, 50, 700, 14, "o", "o") + lineas("F1", 12, 70, 640, 14, "Cuarto", "Quinto") +
			lineas("F1", 12, 50, 640, 14, "iv.", "\\(b\\)"), []string{"o\tHueco\no\tOtro", "iv.\tCuarto\n(b)\tQuinto"}},
		{
			"lo que no es un punto", lineas("F1", 12, 90, 700, 40, "Hecho", "Pagado", "Dos", "20") + lineas("F1", 12, 50, 700, 40, "2024.", "12", "o", "3."),
			[]string{"Hecho", "Pagado", "Dos", "20", "2024.", "12", "o", "3."},
		},
		{"un punto lejos o en otro renglón", lineas("F1", 12, 110, 700, 40, "Lejos") + lineas("F1", 12, 50, 700, 30, "\\225", "\\225") + lineas("F1", 12, 60, 660, 40, "Abajo"), []string{"Lejos", "•", "•", "Abajo"}},
		{"dos interlineados", lineas("F1", 12, 50, 700, 14, uno, dos) + lineas("F1", 12, 50, 666, 14, "y otro texto que va debajo"), []string{uno + " " + dos, "y otro texto que va debajo"}},
		{"muy juntas o muy separadas", lineas("F1", 12, 50, 700, 8, uno, dos) + lineas("F1", 12, 50, 600, 32, uno, dos), []string{uno, dos, uno, dos}},
		{"un párrafo con aire", lineas("F1", 12, 50, 700, 20, uno, dos, tres), []string{uno + " " + dos + " " + tres}},
		{"filas de una tabla", lineas("F1", 12, 50, 700, 20, "manzanas", "peras", "y uvas"), []string{"manzanas", "peras", "y uvas"}},
		{"párrafos de una línea", lineas("F1", 12, 50, 700, 20, uno+" si", "Los renglones se separan cada uno del de encima"), []string{uno + " si", "Los renglones se separan cada uno del de encima"}},
		{"algo en medio", lineas("F1", 12, 50, 700, 28, uno, dos) + "BT /F2 7 Tf 60 686 Td (Una nota) Tj ET", []string{uno, dos, "Una nota"}},
		{
			"un párrafo con sangría", lineas("F1", 12, 70, 700, 14, uno) + lineas("F1", 12, 50, 686, 14, dos, "corta.") + lineas("F1", 12, 70, 658, 14, uno) + lineas("F1", 12, 50, 644, 14, dos),
			[]string{uno + " " + dos + " corta.\n" + uno + " " + dos},
		},
		{"muy a la derecha", lineas("F1", 12, 150, 700, 14, uno) + lineas("F1", 12, 50, 686, 14, dos), []string{uno, dos}},
		{"dos letras", lineas("F1", 12, 50, 700, 14, uno) + lineas("F3", 12, 50, 686, 14, dos), []string{uno, dos}},
		{"relleno y contorno", "BT /F1 12 Tf 50 700 Td (relleno) Tj 1 Tr ( contorno) Tj ET", []string{"relleno", "contorno"}},
		{"un guion invisible", lineas("F1", 12, 50, 700, 14, "El texto de un parrafo que se parte en una pala\\255", "bra y sigue."), []string{"El texto de un parrafo que se parte en una palabra y sigue."}},
		{"un guion de verdad", lineas("F1", 12, 50, 700, 14, "El texto de un parrafo que habla del Madrid-", "Barcelona y sigue."), []string{"El texto de un parrafo que habla del Madrid-Barcelona y sigue."}},
		{"y con una cifra", lineas("F1", 12, 50, 700, 14, "El texto de un parrafo que habla de los annos 2019-", "2021 y sigue."), []string{"El texto de un parrafo que habla de los annos 2019-2021 y sigue."}},
		{"un guion entre espacios", lineas("F1", 12, 50, 700, 14, "El texto de un parrafo que lleva un inciso largo -", "este mismo - y sigue."), []string{"El texto de un parrafo que lleva un inciso largo - este mismo - y sigue."}},
		{"un espacio que no separa", "BT /F1 12 Tf 50 700 Td [(ofi) 278 ( cina)] TJ 60 0 Td (ofi) Tj 9.336 0 Td (\\040cina) Tj ET", []string{"oficina", "oficina"}},
		{"girados distinto", "BT /F1 12 Tf 50 700 Td (Recto) Tj 0.99 0.1411 -0.1411 0.99 80 700 Tm (torcido) Tj ET", []string{"Recto", "torcido"}},
		{"sin letra", "BT 50 700 Td (Nada) Tj ET", []string{}},
		{"transparente del todo", "/GS0 gs BT /F1 12 Tf 50 700 Td (Nada) Tj 1 Tr 0 -20 Td (Borde) Tj ET", []string{"Borde"}},
		{"media transparencia", "BT /F1 12 Tf 50 700 Td (Una) Tj ET /GS1 gs BT /F1 12 Tf 72 700 Td (sombra) Tj ET", []string{"Una", "sombra"}},
		{"solo espacios", "BT /F1 12 Tf 50 700 Td (   ) Tj ET", []string{}},
	}
	for _, c := range casos {
		if hay := losTextos(bloquesDe(t, hojaDeTexto(t, c.contenido, "/ExtGState << /GS0 << /ca 0 >> /GS1 << /ca 0.5 >> >>", ""))); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s:\n hay %q\n quiere %q", c.nombre, hay, c.quiere)
		}
	}
}

func casi(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func casiCaja(a, b [4]float64, tol float64) bool {
	for i := range a {
		if !casi(a[i], b[i], tol) {
			return false
		}
	}
	return true
}

func TestComoEsUnBloqueDeTexto(t *testing.T) {
	d := hojaDeTexto(t, "1 0 0 rg "+lineas("F2", 20, 100, 700, 24, "Hola", "Mundo"), "", "")
	b := unTexto(t, d)
	// Los anchos de Helvetica-Bold: H 722, o 611, l 278, a 556; M 833, u 611, n 611, d 611.
	ancho := 20 * (833 + 611 + 611 + 611 + 611) / 1000.0
	if b.Texto != "Hola\nMundo" || b.Color != "#ff0000" || b.Fuente != "Helvetica-Bold" || !b.Negrita || b.Cursiva || b.Remate || b.AnchoFijo ||
		b.Tamano != 20 || b.Interlineado != 24 || b.Giro != 0 || b.Alinear != alinearIzquierda || b.SoloMover != "" || b.Pagina != 0 {
		t.Errorf("no es como se ve: %+v", b)
	}
	if !casiCaja(b.Rect, [4]float64{100, 676 - 5, 100 + ancho, 700 + 18}, 0.01) || !casi(b.Ancho, ancho, 0.01) || !casi(b.Alto, 47, 0.01) {
		t.Errorf("ocupa %v (%g × %g)", b.Rect, b.Ancho, b.Alto)
	}
	for _, c := range []struct {
		fuente          string
		remate, deAncho bool
	}{{"F3", true, false}, {"F4", false, true}} {
		if b := unTexto(t, hojaDeTexto(t, lineas(c.fuente, 12, 50, 700, 14, "Algo"), "", "")); b.Remate != c.remate || b.AnchoFijo != c.deAncho {
			t.Errorf("%s: %+v", c.fuente, b)
		}
	}
}

// El giro es el que se ve, con la página girada o no.
func TestElGiroDeUnTexto(t *testing.T) {
	for _, c := range []struct {
		matriz, pagina string
		giro           float64
	}{
		{"1 0 0 1 100 100", "", 0},
		{"0 1 -1 0 100 100", "", 270},
		{"0 -1 1 0 100 100", "", 90},
		{"-1 0 0 -1 100 100", "", 180},
		{"1 0 0 1 100 100", "/Rotate 90", 90},
		{"0 1 -1 0 100 100", "/Rotate 90", 0},
	} {
		b := unTexto(t, hojaDeTexto(t, "BT /F1 12 Tf "+c.matriz+" Tm (Texto) Tj ET", "", c.pagina))
		if !casi(b.Giro, c.giro, 0.01) {
			t.Errorf("%s %s: gira %g y no %g", c.matriz, c.pagina, b.Giro, c.giro)
		}
	}
}

// anchoDe es lo que ocupa el texto en Helvetica a 12 puntos, según el propio lector.
func anchoDe(t *testing.T, s string) float64 {
	t.Helper()
	return unTexto(t, hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, s), "", "")).Ancho
}

func TestLaAlineacionDeUnBloque(t *testing.T) {
	textos := []string{"Un renglon cualquiera del parrafo", "otro algo mas largo que el de antes", "y el tercero, que ya es corto"}
	poner := func(x func(i int, ancho float64) (float64, string)) string {
		var b strings.Builder
		for i, s := range textos {
			en, antes := x(i, anchoDe(t, s))
			fmt.Fprintf(&b, "BT /F1 12 Tf %s 1 0 0 1 %g %g Tm (%s) Tj ET\n", antes, en, 700-14*float64(i), s)
		}
		return b.String()
	}
	const derecha = 260.0
	casos := []struct{ nombre, contenido, quiere string }{
		{"izquierda", poner(func(int, float64) (float64, string) { return 50, "" }), alinearIzquierda},
		{"derecha", poner(func(_ int, a float64) (float64, string) { return derecha - a, "" }), alinearDerecha},
		{"centro", poner(func(_ int, a float64) (float64, string) { return 200 - a/2, "" }), alinearCentro},
		{"justificado", poner(func(i int, a float64) (float64, string) {
			if i == 2 {
				return 50, "0 Tw"
			}
			return 50, fmt.Sprintf("%g Tw", (derecha-50-a)/float64(strings.Count(textos[i], " ")))
		}), justificado},
	}
	for _, c := range casos {
		if b := unTexto(t, hojaDeTexto(t, c.contenido, "", "")); b.Alinear != c.quiere {
			t.Errorf("%s: %s", c.nombre, b.Alinear)
		}
	}
	if b := unTexto(t, hojaDeTexto(t, lineas("F1", 12, 50, 700, 14, "Solo uno"), "", "")); b.Alinear != alinearIzquierda {
		t.Error("un renglón solo no dice cómo se alinea")
	}
}

// Los renglones centrados o a la derecha pueden ser cada uno una línea: solo se juntan si el
// texto sigue y no cabía.
func TestLosRenglonesEnBandera(t *testing.T) {
	const larga = "Firmado en Valencia, a doce de marzo"
	poner := func(entre, parte float64, textos ...string) string {
		var b strings.Builder
		for i, s := range textos {
			fmt.Fprintf(&b, "BT /F1 12 Tf %g %g Td (%s) Tj ET\n", 300-parte*anchoDe(t, s), 700-entre*float64(i), s)
		}
		return b.String()
	}
	casos := []struct{ nombre, contenido, alinear, quiere string }{
		{"cifras a la derecha", poner(14, 1, "Total sin impuestos: 1.250,00", "IVA: 262,50", "Total: 1.512,50"), alinearDerecha, "Total sin impuestos: 1.250,00\nIVA: 262,50\nTotal: 1.512,50"},
		{"cada una es una línea", poner(14, 0.5, larga, "Universidad de Valencia", "Facultad de Derecho"), alinearCentro, larga + "\nUniversidad de Valencia\nFacultad de Derecho"},
		{"una frase que sigue", poner(14, 0.5, larga, "ante las dos partes", "y sus testigos"), alinearCentro, larga + " ante las dos partes\ny sus testigos"},
		{"y muy separados", poner(18, 0.5, larga, "ante las dos partes", "y sus testigos"), alinearCentro, larga + " ante las dos partes\ny sus testigos"},
		{
			"un párrafo centrado", poner(14, 0.5, larga, "Universidad de Valencia y todas las", "Facultades de Derecho y Economia"), alinearCentro,
			larga + " Universidad de Valencia y todas las Facultades de Derecho y Economia",
		},
		{"dos líneas estrechas", poner(14, 0.5, "Uno que va", "y otro"), alinearCentro, "Uno que va\ny otro"},
	}
	for _, c := range casos {
		if b := unTexto(t, hojaDeTexto(t, c.contenido, "", "")); b.Texto != c.quiere || b.Alinear != c.alinear {
			t.Errorf("%s: %s\n hay %q\n quiere %q", c.nombre, b.Alinear, b.Texto, c.quiere)
		}
	}
}

// Los acentos que TeX escribe aparte y las marcas que combinan son parte de su letra.
func TestLosAcentosSueltos(t *testing.T) {
	casos := []struct{ nombre, contenido, quiere string }{
		// La «i» de Helvetica mide 222, y la diéresis, 333.
		{"delante de su letra", "BT /F1 12 Tf 50 700 Td [(na\\250) 305 (ive)] TJ ET", "naïve"},
		{"en otro operador, más alto", "BT /F1 12 Tf 50 700 Td (\\264) Tj -2 2.5 Td (E) Tj 8 -2.5 Td (tat) Tj ET", "État"},
		{"una cedilla detrás", "BT /F1 12 Tf 50 700 Td [(Fran) (c) 416 (\\270) 84 (ais)] TJ ET", "Français"},
		{"uno que no va encima de nada", "BT /F1 12 Tf 50 700 Td (a \\264 b) Tj ET", "a ´ b"},
	}
	for _, c := range casos {
		if b := unTexto(t, hojaDeTexto(t, c.contenido, "", "")); b.Texto != c.quiere {
			t.Errorf("%s: %q", c.nombre, b.Texto)
		}
	}
	// Una marca que combina, con anchura cero y con su sitio, detrás de la letra o delante.
	letras := []string{
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 97 /LastChar 98 /Widths [500 0] /ToUnicode 10 0 R >>`,
		flujoPDF("", []byte("1 begincodespacerange <00> <ff> endcodespacerange 2 beginbfchar <61> <0065> <62> <0301> endbfchar")),
	}
	d := hojaDeTexto(t, "BT /F5 12 Tf 50 700 Td (ab) Tj 40 0 Td [(b) 500 (a)] TJ ET", "", "", letras...)
	if ts := losTextos(bloquesDe(t, d)); !slices.Equal(ts, []string{"é", "é"}) {
		t.Errorf("la marca que combina no se junta: %q", ts)
	}
	// Sola en su operador no ocupa nada, y es tan de su letra como las demás: se va con ella.
	d = hojaDeTexto(t, "BT /F5 12 Tf 50 700 Td (aa) Tj (b) Tj (a) Tj ET", "", "", letras...)
	if b := unTexto(t, d); b.Texto != "eée" {
		t.Errorf("la marca sola en su operador: %q", b.Texto)
	}
	if sin := contenidoDe(t, cambiadoTexto(t, d, 0, CambioDeTextoPuesto{Quitar: true})); strings.Contains(sin, "(b)") {
		t.Errorf("la marca se queda en la página:\n%s", sin)
	}
}

// Una sombra pintada debajo no es otro texto: el color y la letra son los de lo que se ve.
func TestLaSombraNoEsOtroTexto(t *testing.T) {
	b := unTexto(t, hojaDeTexto(t, "BT 0.5 g /F1 12 Tf 50.6 699.4 Td (Sombra) Tj 0 1 0 rg -0.6 0.6 Td (Sombra) Tj ET", "", ""))
	if b.Color != "#00ff00" || !casi(b.Rect[0], 50, 0.01) {
		t.Errorf("lo que se ve es verde y empieza en 50: %+v", b)
	}
}

// cuadrosType3 es una fuente de tipo 3 cuyas letras A y B son un cuadro del color puesto.
func cuadrosType3(matriz string, ancho int) []string {
	return []string{
		`<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1000 1000] /FontMatrix [` + matriz + `] /CharProcs << /a 10 0 R /b 10 0 R >>` +
			` /Encoding << /Type /Encoding /Differences [65 /a /b] >> /FirstChar 65 /LastChar 66 /Widths [` + fmt.Sprintf("%d %d", ancho, ancho) + `] /ToUnicode 11 0 R >>`,
		flujoPDF("", []byte(fmt.Sprintf("%d 0 0 0 %d 700 d1 0 0 %d 700 re f", ancho, ancho, ancho))),
		flujoPDF("", []byte("1 begincodespacerange <00> <ff> endcodespacerange 1 beginbfrange <41> <42> <0041> endbfrange")),
	}
}

// El cuerpo de una fuente de tipo 3 lo da su matriz, y si no, lo que miden sus letras.
func TestElCuerpoDeUnaFuenteDeTipo3(t *testing.T) {
	for _, c := range []struct {
		matriz string
		ancho  int
		tam    float64
	}{{"0.001 0 0 0.001 0 0", 500, 1}, {"0.01 0 0 0.01 0 0", 50, 1}, {"1 0 0 1 0 0", 12, 24}} {
		b := unTexto(t, hojaDeTexto(t, "BT /F5 1 Tf 12 0 0 12 50 700 Tm (AB) Tj ET", "", "", cuadrosType3(c.matriz, c.ancho)...))
		if quiere := 12 * c.tam; b.Texto != "AB" || !casi(b.Tamano, quiere, 0.01) {
			t.Errorf("%s con letras de %d: %q de %g puntos y no de %g", c.matriz, c.ancho, b.Texto, b.Tamano, quiere)
		}
	}
}

// Los identificadores siguen el orden en que se pinta, y bajan por los formularios.
func TestLosTextosDeUnFormulario(t *testing.T) {
	d := hojaDeTexto(t, "BT /F1 12 Tf 50 700 Td (Antes) Tj ET q 1 0 0 1 0 -100 cm /Fm Do Q BT /F1 12 Tf 50 500 Td (Despues) Tj ET q 1 0 0 1 200 0 cm /Fm Do Q",
		"/XObject << /Fm 10 0 R >>", "", `<< >>`,
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /Resources << /Font << /F1 5 0 R >> >>", []byte("BT /F1 12 Tf 50 700 Td (Dentro) Tj ET")))
	ts := bloquesDe(t, d)
	if hay := losTextos(ts); !slices.Equal(hay, []string{"Antes", "Dentro", "Despues", "Dentro"}) {
		t.Fatalf("no salen en su orden: %q", hay)
	}
	if !casi(ts[1].Rect[0], 50, 0.01) || !casi(ts[3].Rect[0], 250, 0.01) || ts[1].ID == ts[3].ID || !strings.Contains(ts[1].ID, ".") {
		t.Errorf("los dos del formulario: %+v %+v", ts[1], ts[3])
	}
}

// De un formulario no se lee lo de una capa apagada, ni se entra en él desde él mismo.
func TestLosFormulariosQueNoSeLeen(t *testing.T) {
	for _, c := range []struct {
		nombre, dict string
		quiere       []string
	}{
		{"a la vista", "", []string{"Dentro", "Fuera"}},
		{"apagado", "/OC 11 0 R", []string{"Fuera"}},
	} {
		d := hojaDeTexto(t, "/Fm Do BT /F1 12 Tf 50 500 Td (Fuera) Tj ET", "/XObject << /Fm 10 0 R >>", "", `<< >>`,
			flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] "+c.dict+" /Resources << /Font << /F1 5 0 R >> /XObject << /Fm 10 0 R >> >>",
				[]byte("BT /F1 12 Tf 50 700 Td (Dentro) Tj ET 1 0 0 1 0 -100 cm /Fm Do")),
			`<< /Type /OCG /Name (Capa) >>`)
		d.catalogo()["OCProperties"] = pdfDict{"OCGs": pdfArray{pdfRef{11, 0}}, "D": pdfDict{"OFF": pdfArray{pdfRef{11, 0}}}}
		if hay := losTextos(bloquesDe(t, d)); !slices.Equal(hay, c.quiere) {
			t.Errorf("%s: %q", c.nombre, hay)
		}
	}
}

func TestLosTextosQueSoloSeMueven(t *testing.T) {
	casos := []struct{ nombre, toUnicode, quiere string }{
		{"hebreo", "<41> <05D0> <42> <05D1>", soloMoverEscritura},
		{"árabe", "<41> <0627> <42> <0628>", soloMoverEscritura},
		{"devanagari", "<41> <0915> <42> <093F>", soloMoverEscritura},
		{"griego", "<41> <03B1> <42> <03B2>", ""},
	}
	for _, c := range casos {
		d := hojaDeTexto(t, "BT /F5 12 Tf 50 700 Td (AB) Tj ET", "", "",
			`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 10 0 R >>`,
			flujoPDF("", []byte("1 begincodespacerange <00> <ff> endcodespacerange 2 beginbfchar "+c.toUnicode+" endbfchar")))
		if b := unTexto(t, d); b.SoloMover != c.quiere {
			t.Errorf("%s: %q en %q", c.nombre, b.SoloMover, b.Texto)
		}
	}
}

// Lo que una marca dice con /ActualText es lo que se lee.
func TestElActualTextDeUnBloque(t *testing.T) {
	const abre = "/Span << /ActualText (ffi) >> BDC "
	for _, c := range []struct{ nombre, marcado, quiere string }{
		{"una letra", abre + "(X) Tj EMC", "Una officina"},
		{"con otras marcas dentro", abre + "/P BMC (X) Tj EMC /A << >> BDC EMC EMC", "Una officina"},
		{"dos letras de un operador", abre + "(XY) Tj EMC", "Una officina"},
		{"es lo mismo", abre + "(ffi) Tj EMC", "Una officina"},
		// De quién es no se sabe: valen las letras.
		{"dos operadores", abre + "(X) Tj (Y) Tj EMC", "Una oXYcina"},
		{"y otro en una marca de dentro", abre + "(X) Tj /P BMC (Y) Tj EMC EMC", "Una oXYcina"},
		{"una marca cerrada", abre + "EMC (X) Tj", "Una oXcina"},
		{"la de dentro es la que vale", abre + "/Span << /ActualText (tr) >> BDC (X) Tj EMC EMC", "Una otrcina"},
		{"sin decir nada", "/Span << /ActualText () >> BDC (X) Tj EMC", "Una oXcina"},
	} {
		d := hojaDeTexto(t, "BT /F1 12 Tf 50 700 Td (Una o) Tj "+c.marcado+" (cina) Tj ET", "", "")
		if b := unTexto(t, d); b.Texto != c.quiere {
			t.Errorf("%s: se lee %q y no %q", c.nombre, b.Texto, c.quiere)
		}
	}
}

// El color es el de lo que se ve: el del contorno si es lo único, y ninguno si es un motivo.
func TestElColorDeUnTexto(t *testing.T) {
	const motivo = `/Pattern << /P1 << /PatternType 2 /Shading << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 600 0]` +
		` /Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> >> >> >>`
	for _, c := range []struct{ antes, quiere string }{
		{"", "#000000"},
		{"1 0 0 rg 0 0 1 RG", "#ff0000"},
		{"1 0 0 rg 0 0 1 RG 1 Tr", "#0000ff"},
		{"1 0 0 rg 0 0 1 RG 2 Tr", "#ff0000"},
		{"/Pattern cs /P1 scn", ""},
		{"/Pattern cs /P1 scn 0 1 0 RG 1 Tr", "#00ff00"},
		{"0 1 0 rg /Pattern CS /P1 SCN 1 Tr", ""},
		{"0 1 0 rg /Pattern CS /P1 SCN", "#00ff00"},
	} {
		if b := unTexto(t, hojaDeTexto(t, "BT /F1 12 Tf "+c.antes+" 50 700 Td (Texto) Tj ET", motivo, "")); b.Color != c.quiere {
			t.Errorf("%q: %q y no %q", c.antes, b.Color, c.quiere)
		}
	}
}

// El estilo de una fuente incrustada se sabe por su nombre y no por el /StemV.
func TestComoSeLlamaUnaFuente(t *testing.T) {
	l := &lienzo{d: hojaDeTexto(t, "", "", "")}
	for _, c := range []struct {
		nombre                  string
		desc                    pdfDict
		negrita, remate, deFijo bool
	}{
		{"ABCDEF+CMR10", nil, false, true, false},
		{"CMBX12", nil, true, true, false},
		{"CMTT10", nil, false, false, true},
		{"CMSS10", nil, false, false, false},
		{"NimbusRomNo9L-Medi", nil, true, true, false},
		{"NimbusMonL-Regu", nil, false, false, true},
		{"NimbusSanL-Bold", nil, true, false, false},
		{"URWPalladioL-Roma", nil, false, true, false},
		{"StixSans", nil, false, false, false},
		{"SFRM1000", nil, false, true, false},
		{"GTAmerica-Regular", pdfDict{"StemV": int64(141)}, false, false, false},
		{"OpenSans", pdfDict{"StemV": int64(190)}, false, false, false},
		{"HelveticaNeueLTStd-Bd", nil, true, false, false},
		{"HelveticaLTStd-UltraComp", pdfDict{"FontWeight": int64(900)}, true, false, false},
		{"HelveticaNeueLTStd-Roman", pdfDict{"FontWeight": int64(400)}, false, false, false},
		{"Inter-BlackItalic", nil, true, false, false},
		{"BlackadderITC", nil, false, false, false},
		{"CenturyGothic", nil, false, false, false},
		{"CenturySchoolbook", nil, false, true, false},
		{"Georgia", pdfDict{"Flags": int64(6)}, false, true, false},
	} {
		remate := familiaSustituta(c.nombre, l, c.desc) == familiaCSSSerif
		f := &fuentePDF{negrita: c.desc["StemV"] != nil, conRemate: remate}
		f.comoSeLlama(c.nombre, l, c.desc)
		if f.negrita != c.negrita || f.conRemate != c.remate || f.deAnchoFijo != c.deFijo {
			t.Errorf("%s: negrita %v, remate %v, de ancho fijo %v", c.nombre, f.negrita, f.conRemate, f.deAnchoFijo)
		}
	}
}

// Una fuente cuyo nombre no dice nada de su estilo lleva el que dice su programa, que se mira una vez.
func TestElEstiloDelPrograma(t *testing.T) {
	l := &lienzo{d: hojaDeTexto(t, "", "", "")}
	for _, c := range []struct {
		nombre           string
		macStyle         byte
		negrita, italica bool
		sinHead          bool
	}{
		{nombre: "AAAAAA+TrebuchetMS"},
		{nombre: "AAAAAA+TrebuchetMS", macStyle: 1, negrita: true},
		{nombre: "AAAAAA+TrebuchetMS", macStyle: 2, italica: true},
		{nombre: "AAAAAA+TrebuchetMS", macStyle: 3, negrita: true, italica: true},
		{nombre: "AAAAAA+Trebuchet-Regular", macStyle: 3},
		{nombre: "AAAAAA+TrebuchetMS", macStyle: 3, sinHead: true},
	} {
		tabla := "head"
		if c.sinHead {
			tabla = "name"
		}
		programa := append([]byte("\x00\x01\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00"+tabla+"\x00\x00\x00\x00\x00\x00\x00\x1c\x00\x00\x00\x36"), make([]byte, 54)...)
		programa[28+45] = c.macStyle
		desc := pdfDict{"FontFile2": &pdfStream{Dict: pdfDict{}, Raw: programa}}
		for vez := range 2 {
			f := &fuentePDF{}
			f.comoSeLlama(c.nombre, l, desc)
			if f.negrita != c.negrita || f.italica != c.italica {
				t.Errorf("%+v, la vez %d: negrita %v, italica %v", c, vez+1, f.negrita, f.italica)
			}
		}
	}
}
