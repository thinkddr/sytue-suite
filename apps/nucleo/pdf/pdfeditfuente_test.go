// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Editar con letras que la fuente del documento no tiene (pdfeditfuente.go).
// Lo que se vigila: que el texto nuevo SE LEE (se extrae tal cual), que cae en
// el mismo sitio y al mismo tamaño, y que una edición con letras que la fuente sí
// tiene sigue exactamente como antes.
package pdf

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// objSubconjunto es una TrueType simple sin programa cuyo subconjunto solo trae
// las letras de `letras` (y el espacio): las demás tienen anchura 0 en /Widths,
// que es como un generador dice que no incrustó su glifo. Todas miden 600.
func objSubconjunto(letras string) string {
	anchos := make([]string, 0, 95)
	for c := 32; c <= 126; c++ {
		w := "0"
		if c == ' ' || strings.ContainsRune(letras, rune(c)) {
			w = "600"
		}
		anchos = append(anchos, w)
	}
	return `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Prueba /FirstChar 32 /LastChar 126 ` +
		`/Encoding /WinAnsiEncoding /Widths [` + strings.Join(anchos, " ") + `] >>`
}

func docSubconjunto(t *testing.T, contenido string, extras ...string) *PDFDoc {
	t.Helper()
	objs := append([]string{objSubconjunto("Hola")}, extras...)
	d, err := LeerPDF(pdfConContenido(t, contenido, helvetica, objs...))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// fuentesDeSalida devuelve el /Font de la primera página del PDF editado.
func fuentesDeSalida(t *testing.T, d *PDFDoc) pdfDict {
	t.Helper()
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	cat, _ := d.resolver(rec["Font"]).(pdfDict)
	return cat
}

func textoSeguido(frags []PDFFragmento) string {
	var b strings.Builder
	for _, f := range frags {
		b.WriteString(f.Texto)
	}
	return b.String()
}

// El caso del corpus (veraPDF e Isartor): la fuente es un subconjunto sin «$».
// El texto se escribe, se LEE igual que se escribió —la sustitución lleva su
// /ToUnicode— y la fuente nueva va incrustada.
func TestEditarConLetraFueraDelSubconjunto(t *testing.T) {
	d := docSubconjunto(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`)
	salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola $5"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "Hola $5" {
		t.Errorf("texto extraído = %q, quería «Hola $5»", got)
	}
	// «$» y «5»; el espacio lo tiene la original.
	if informe.sustituidas != 2 || informe.ampliadas != 0 {
		t.Errorf("informe = %+v, quería 2 sustituidas", informe)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	cat := fuentesDeSalida(t, d2)
	sust, _ := d2.resolver(cat["SytueEditR0"]).(pdfDict)
	if sust == nil || cat["F1"] == nil {
		t.Fatalf("fuentes de la página = %v, quería F1 y SytueEditR0", clavesOrdenadas(cat))
	}
	if sub, _ := sust["Subtype"].(pdfName); sub != "Type0" || sust["ToUnicode"] == nil {
		t.Errorf("la sustitución = %v, quería una Type0 con /ToUnicode", sust)
	}
}

// Texto con `Tf 1` y la escala en la matriz de texto (InDesign), o con `Tz`.
var contenidosEscalados = []struct{ nombre, contenido string }{
	{"Tf", `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`},
	{"Tm", `BT /F1 1 Tf 12 0 0 12 10 50 Tm (Hola) Tj ET`},
	{"Tz", `BT /F1 12 Tf 80 Tz 10 50 Td (Hola) Tj ET`},
}

// Lo mismo con las letras que la fuente tiene, que van por otro camino: con la
// matriz escalada, el `Tc` salía en el espacio de la matriz y separaba las letras
// doce veces de más (cuarenta y ocho en un `48 0 0 48 Tm`).
func TestEditarConservaElHuecoConLaMatrizEscalada(t *testing.T) {
	for _, c := range contenidosEscalados {
		t.Run(c.nombre, func(t *testing.T) {
			d := docSubconjunto(t, c.contenido)
			an, err := d.AnalizarEdicion(0)
			if err != nil || len(an.Fragmentos) != 1 {
				t.Fatalf("análisis = %+v, %v", an.Fragmentos, err)
			}
			orig := an.Fragmentos[0]
			salida, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola Hola"}})
			if err != nil {
				t.Fatal(err)
			}
			d2, err := LeerPDF(salida)
			if err != nil {
				t.Fatal(err)
			}
			an2, err := d2.AnalizarEdicion(0)
			if err != nil || len(an2.Fragmentos) != 1 || an2.Fragmentos[0].Texto != "Hola Hola" {
				t.Fatalf("análisis tras editar = %+v, %v", an2.Fragmentos, err)
			}
			nuevo := an2.Fragmentos[0]
			if nuevo.X != orig.X || math.Abs(nuevo.AnchoDisponible-orig.AnchoDisponible) > 0.01 {
				t.Errorf("ocupa [%v, +%v], quería [%v, +%v]", nuevo.X, nuevo.AnchoDisponible, orig.X, orig.AnchoDisponible)
			}
		})
	}
}

// Posición y tamaño: el texto nuevo empieza donde el viejo, acaba donde el viejo
// (el `Tc` reparte la diferencia) y la letra sustituida va al mismo cuerpo.
func TestEditarConSustitucionConservaPosicionYTamano(t *testing.T) {
	for _, c := range contenidosEscalados {
		t.Run(c.nombre, func(t *testing.T) {
			d := docSubconjunto(t, c.contenido)
			an, err := d.AnalizarEdicion(0)
			if err != nil || len(an.Fragmentos) != 1 {
				t.Fatalf("análisis = %+v, %v", an.Fragmentos, err)
			}
			orig := an.Fragmentos[0]
			salida, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola $"}})
			if err != nil {
				t.Fatalf("editar: %v", err)
			}
			d2, err := LeerPDF(salida)
			if err != nil {
				t.Fatal(err)
			}
			an2, err := d2.AnalizarEdicion(0)
			if err != nil || len(an2.Fragmentos) < 2 {
				t.Fatalf("análisis tras editar = %+v, %v", an2.Fragmentos, err)
			}
			primero, ultimo := an2.Fragmentos[0], an2.Fragmentos[len(an2.Fragmentos)-1]
			if primero.X != orig.X || primero.Y != orig.Y {
				t.Errorf("empieza en (%v, %v), quería (%v, %v)", primero.X, primero.Y, orig.X, orig.Y)
			}
			if fin, quiero := ultimo.X+ultimo.AnchoDisponible, orig.X+orig.AnchoDisponible; math.Abs(fin-quiero) > 0.01 {
				t.Errorf("acaba en %v, quería %v: el texto nuevo no ocupa el hueco del viejo", fin, quiero)
			}
			for _, f := range an2.Fragmentos {
				if f.Tamano != orig.Tamano || f.Y != orig.Y {
					t.Errorf("fragmento %q: tamaño %v en y=%v, quería %v en y=%v", f.Texto, f.Tamano, f.Y, orig.Tamano, orig.Y)
				}
			}
		})
	}
}

// Lo que sigue en el flujo da por seleccionada la fuente de antes: tras las letras
// sustituidas se vuelve a poner. Sin eso, el texto siguiente se leería con la
// de sustitución —otros glifos, otras letras—. El nombre a restaurar respeta q/Q.
func TestEditarConSustitucionRestauraLaFuente(t *testing.T) {
	// /F2 lee los mismos bytes como otras letras: si tras la sustitución se
	// volviera a poner la que no es, «aloH» saldría «YZWX».
	f2 := `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica ` +
		`/Encoding << /Differences [72 /X 97 /Y 108 /Z 111 /W] >> >>`
	d, err := LeerPDF(pdfConContenido(t,
		`BT /F1 12 Tf ET q BT /F2 9 Tf ET Q BT 10 50 Td (Hola) Tj 0 -12 Td (aloH) Tj ET`,
		`/Resources << /Font << /F1 5 0 R /F2 6 0 R >> >>`, objSubconjunto("Hola"), f2))
	if err != nil {
		t.Fatal(err)
	}
	salida, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola $"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	c := string(contenidoDeSalida(t, salida))
	if i := strings.Index(c, "/SytueEditR0"); i < 0 || !strings.Contains(c[i:], "/F1 12 Tf") {
		t.Errorf("tras la sustitución no se vuelve a poner /F1 (la vigente tras el Q):\n%s", c)
	}
	frags := fragmentosDeSalida(t, salida)
	if got := frags[len(frags)-1].Texto; got != "aloH" {
		t.Errorf("el texto que sigue se lee %q, quería «aloH»", got)
	}
}

func contenidoDeSalida(t *testing.T, salida []byte) []byte {
	t.Helper()
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	c, err := d.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// EL guardián de «no cambia nada»: con todas las letras en la fuente, el operador
// que se escribe es idéntico con el contexto de sustitución y sin él, y el
// documento no gana fuentes.
func TestEditarConLetrasQueTieneNoCambia(t *testing.T) {
	d := docSubconjunto(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`)
	p, _ := d.Pagina(0)
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	st := estadoInicial(identidad)
	st.fuente, st.tamano = l.fuente("F1", recursos), 12
	f := FragmentoEditable{AnchoDisponible: 28.8, escalaTm: 1}
	ctx := &contextoFuente{ed: nuevoEditorFuentes(d), nombre: "F1", recursos: recursos}
	for _, nuevo := range []string{"aloH", "Hola Hola", "H"} {
		sin, err1 := sustitucionDeTexto(nuevo, f, st, "Tj", nil)
		con, err2 := sustitucionDeTexto(nuevo, f, st, "Tj", ctx)
		if err1 != nil || err2 != nil || sin != con {
			t.Errorf("%q: sin contexto %q (%v), con contexto %q (%v)", nuevo, sin, err1, con, err2)
		}
	}
	if len(ctx.usos) != 0 {
		t.Errorf("con todas las letras no se debe añadir ninguna fuente: %v", ctx.usos)
	}
	salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "aloH"}})
	if err != nil || informe != (informeEdicion{}) || strings.Contains(string(salida), "SytueEdit") {
		t.Errorf("editar con letras que tiene: informe %+v, err %v, fuentes nuevas %v",
			informe, err, strings.Contains(string(salida), "SytueEdit"))
	}
}

// Si faltan más de la mitad de las letras, la frase entera va con la sustitución:
// alternar tipografía letra a letra parece un anónimo de recortes.
func TestEditarConSustitucionDeLaFraseEntera(t *testing.T) {
	d := docSubconjunto(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`)
	salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Buenas tardes"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	an, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := an.AnalizarEdicion(0)
	if len(a.Fragmentos) != 1 || a.Fragmentos[0].Texto != "Buenas tardes" {
		t.Errorf("fragmentos = %+v, quería uno solo con la frase entera", a.Fragmentos)
	}
	if informe.sustituidas != 12 {
		t.Errorf("sustituidas = %d, quería las 12 letras visibles", informe.sustituidas)
	}
	// Y con una sola letra que falta, solo esa cambia de fuente.
	salida, _, err = editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola!"}})
	if err != nil {
		t.Fatal(err)
	}
	if c := string(contenidoDeSalida(t, salida)); strings.Count(c, " Tj") != 2 {
		t.Errorf("quería dos tramos (la original y la «!»):\n%s", c)
	}
}

// Escrituras que necesitan modelado: pintar sus letras sueltas, en su forma
// aislada y de izquierda a derecha, sería escribir otra cosa. Se niega con el
// motivo, y con el código propio en la API. El hebreo no une sus letras: va con
// la de sustitución, en orden visual, y se lee en orden de lectura.
func TestEditarConEscrituraComplejaSeNiega(t *testing.T) {
	d := docSubconjunto(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`)
	for _, c := range []struct{ nuevo, letra, motivo string }{
		// El árabe se modela con la fuente del documento, y se nombra la primera
		// letra que se lee, con la forma que le tocaba.
		{"Hola سلام", "«س», en la forma inicial", "derecha a izquierda"},
		{"नमस्ते", "«न»", "junta varias letras"},
		{"漢字", "«漢»", "tampoco la tiene"},
	} {
		_, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: c.nuevo}})
		if !errors.Is(err, ErrLetraSinSustituto) || !strings.Contains(err.Error(), c.letra) ||
			!strings.Contains(err.Error(), c.motivo) {
			t.Errorf("%q: err = %v, quería ErrLetraSinSustituto con %s y «%s»", c.nuevo, err, c.letra, c.motivo)
		}
		if f := DescribeOperationError(err); f.Code != "pdf_letter_unavailable" {
			t.Errorf("%q: código = %q", c.nuevo, f.Code)
		}
	}
	salida, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "שלום"}})
	if err != nil {
		t.Fatalf("hebreo: %v", err)
	}
	editado, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	if plano, _ := editado.TextoPlano(0); strings.TrimSpace(plano) != "שלום" {
		t.Errorf("el hebreo se lee %q", plano)
	}
}

// libreLiberation es el programa entero de Liberation Sans, el mismo que trae
// pdffuente, para fabricar fuentes «completas» como las de un generador que no
// recorta.
func libreLiberation(t *testing.T) []byte {
	t.Helper()
	ttf, err := os.ReadFile("../pdffuente/datos/LiberationSans-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	return ttf
}

// objsCompuestaCompleta son los objetos 5-9 de una Type0 Identity-H con Liberation
// Sans ENTERA incrustada, pero cuya /ToUnicode y /W solo describen las letras de
// `letras`: un generador que incrusta la fuente completa y declara lo que usó.
// Devuelve también la cadena hex de esas letras.
func objsCompuestaCompleta(t *testing.T, letras string) ([]string, string) {
	t.Helper()
	ttf := libreLiberation(t)
	cara := pdffuente.Pila(false, false)[1]
	textos := map[uint16]string{}
	w := make([]string, 0, len(letras))
	var hex strings.Builder
	for _, r := range letras {
		g := cara.Glifo(r)
		textos[g] = string(r)
		w = append(w, fmt.Sprintf("%d [%d]", g, cara.Avance(g)))
		fmt.Fprintf(&hex, "%04X", g)
	}
	tu := pdffuente.ToUnicode(textos)
	return []string{
		`<< /Type /Font /Subtype /Type0 /BaseFont /LiberationSans /Encoding /Identity-H /DescendantFonts [6 0 R] /ToUnicode 7 0 R >>`,
		`<< /Type /Font /Subtype /CIDFontType2 /BaseFont /LiberationSans /CIDToGIDMap /Identity ` +
			`/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor 8 0 R ` +
			`/DW 1000 /W [` + strings.Join(w, " ") + `] >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(tu), tu),
		`<< /Type /FontDescriptor /FontName /LiberationSans /Flags 32 /FontBBox [-203 -303 1050 910] ` +
			`/ItalicAngle 0 /Ascent 905 /Descent -212 /CapHeight 729 /StemV 80 /FontFile2 9 0 R >>`,
		fmt.Sprintf("<< /Length %d /Length1 %d >>\nstream\n%s\nendstream", len(ttf), len(ttf), ttf),
	}, "<" + hex.String() + ">"
}

// AMPLIAR antes que sustituir: si el programa incrustado trae el glifo, el texto
// sale con la fuente del documento. Se escribe una COPIA de la fuente que declara
// las letras nuevas en /W y /ToUnicode; la original queda como estaba.
func TestEditarAmpliaLaFuenteCompuesta(t *testing.T) {
	objs, hex := objsCompuestaCompleta(t, "Hola")
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td `+hex+` Tj ET`, helvetica, objs...))
	if err != nil {
		t.Fatal(err)
	}
	salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola $"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "Hola $" {
		t.Errorf("texto extraído = %q, quería «Hola $»", got)
	}
	if informe.sustituidas != 0 || informe.ampliadas != 2 {
		t.Errorf("informe = %+v, quería 2 ampliadas (« » y «$») y ninguna sustituida", informe)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	cat := fuentesDeSalida(t, d2)
	if cat["SytueEditR0"] != nil || cat["SytueEditA0"] == nil {
		t.Fatalf("fuentes = %v, quería la copia ampliada y ninguna sustitución", clavesOrdenadas(cat))
	}
	dolar := pdffuente.Pila(false, false)[1].Glifo('$')
	if w := anchoCIDDeFuente(t, d2, cat["SytueEditA0"], dolar); w != 556 {
		t.Errorf("la copia declara el «$» con anchura %v, quería 556", w)
	}
	if w := anchoCIDDeFuente(t, d2, cat["F1"], dolar); w != 1000 {
		t.Errorf("la original cambió: el «$» mide %v, quería el /DW de siempre (1000)", w)
	}
	// Las dos comparten el programa: la copia no duplica megas de tipografía.
	if n := strings.Count(string(salida), "/FontFile2"); n != 1 {
		t.Errorf("/FontFile2 aparece %d veces, quería una (compartido)", n)
	}
}

func anchoCIDDeFuente(t *testing.T, d *PDFDoc, ref pdfObj, cid uint16) float64 {
	t.Helper()
	fd, _ := d.resolver(ref).(pdfDict)
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}, texto: &recolectorTexto{}}
	f := l.fuenteDeDict(fd, "")
	return f.glifoCompuesto(uint32(cid), uint32(cid), 2, false).ancho
}

// En una simple, ampliar es declarar la anchura de un código que la codificación
// ya tiene y el programa dibuja, pero que el subconjunto dejó a cero.
func TestEditarAmpliaLaFuenteSimple(t *testing.T) {
	ttf := libreLiberation(t)
	cara := pdffuente.Pila(false, false)[1]
	anchos := make([]string, 0, 95)
	for c := rune(32); c <= 126; c++ {
		w := 0
		if strings.ContainsRune(" Hola", c) {
			w = cara.Avance(cara.Glifo(c))
		}
		anchos = append(anchos, fmt.Sprint(w))
	}
	objs := []string{
		`<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+LiberationSans /FirstChar 32 /LastChar 126 ` +
			`/Encoding /WinAnsiEncoding /FontDescriptor 6 0 R /Widths [` + strings.Join(anchos, " ") + `] >>`,
		`<< /Type /FontDescriptor /FontName /ABCDEF+LiberationSans /Flags 32 /FontBBox [-203 -303 1050 910] ` +
			`/ItalicAngle 0 /Ascent 905 /Descent -212 /CapHeight 729 /StemV 80 /FontFile2 7 0 R >>`,
		fmt.Sprintf("<< /Length %d /Length1 %d >>\nstream\n%s\nendstream", len(ttf), len(ttf), ttf),
	}
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`, helvetica, objs...))
	if err != nil {
		t.Fatal(err)
	}
	salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola!"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "Hola!" || informe.ampliadas != 1 || informe.sustituidas != 0 {
		t.Fatalf("texto %q, informe %+v; quería «Hola!» con una letra ampliada", got, informe)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	cat := fuentesDeSalida(t, d2)
	for nombre, quiero := range map[pdfName]float64{"SytueEditA0": 278, "F1": 0} {
		fd, _ := d2.resolver(cat[nombre]).(pdfDict)
		w, _ := d2.resolver(fd["Widths"]).(pdfArray)
		primero, _ := comoEntero(d2.resolver(fd["FirstChar"]))
		if i := int('!') - int(primero); i < 0 || i >= len(w) || comoReal(d2.resolver(w[i])) != quiero {
			t.Errorf("%s: anchura de «!» en /Widths %v, quería %v", nombre, w, quiero)
		}
	}
}

// /Font indirecto en los recursos de la página: al añadir la sustitución, la
// página conserva sus fuentes. Se resolvía la referencia YA renumerada contra el
// documento de origen, que es leer otro objeto.
func TestEditarConSustitucionYFontIndirecto(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`,
		`/Resources << /Font 6 0 R >>`, objSubconjunto("Hola"), `<< /F1 5 0 R >>`))
	if err != nil {
		t.Fatal(err)
	}
	salida, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "Hola $"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	cat := fuentesDeSalida(t, d2)
	f1, _ := d2.resolver(cat["F1"]).(pdfDict)
	if base, _ := f1["BaseFont"].(pdfName); base != "ABCDEF+Prueba" || cat["SytueEditR0"] == nil {
		t.Errorf("fuentes = %v (F1 = %v), quería la F1 original y la sustitución", clavesOrdenadas(cat), f1)
	}
}

// La API lo cuenta: la pantalla puede decir «se usó otra fuente para N letras».
func TestEditOperationCuentaLasLetrasSustituidas(t *testing.T) {
	d := docSubconjunto(t, `BT /F1 12 Tf 10 50 Td (Hola) Tj ET`)
	res, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{
		"op": "texto", "cambios": `[{"pagina":0,"id":0,"nuevo":"Hola $"}]`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if res.SubstitutedLetters != 1 || EditOperationHeaders(res)["X-Sytue-Letras-Sustituidas"] != "1" {
		t.Errorf("sustituidas = %d, cabeceras %v", res.SubstitutedLetters, EditOperationHeaders(res))
	}
	res, err = ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{
		"op": "texto", "cambios": `[{"pagina":0,"id":0,"nuevo":"aloH"}]`,
	}})
	if err != nil || res.SubstitutedLetters != 0 || len(EditOperationHeaders(res)) != 0 {
		t.Errorf("sin sustituir: %d, %v, %v", res.SubstitutedLetters, EditOperationHeaders(res), err)
	}
}

// El desplazamiento con que empieza un TJ (`[200 (Hola)] TJ`) es de la colocación,
// no del texto: se conserva al reescribir, y el texto nuevo empieza donde el
// viejo. Antes se perdía y el ajuste al hueco lo repartía entre las letras.
func TestEditarConservaElDesplazamientoDelTJ(t *testing.T) {
	d := docSubconjunto(t, `BT /F1 12 Tf 10 50 Td [200 (Hola)] TJ ET`)
	antes, err := d.TextoDePagina(0)
	if err != nil || len(antes) != 1 {
		t.Fatalf("fragmentos %+v, %v", antes, err)
	}
	salida, err := EditarTextoPDF(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "aloH"}})
	if err != nil {
		t.Fatal(err)
	}
	if c := string(contenidoDeSalida(t, salida)); !strings.Contains(c, "[200 <616c6f48>] TJ") || strings.Contains(c, "Tc") {
		t.Errorf("quería el prefijo conservado y sin ajuste (misma anchura):\n%s", c)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	despues, err := d2.TextoDePagina(0)
	if err != nil || len(despues) != 1 || despues[0].Texto != "aloH" || math.Abs(despues[0].X-antes[0].X) > 1e-6 {
		t.Errorf("antes %+v, después %+v (%v)", antes, despues, err)
	}
}

// Un «11 Tf» sin nombre pinta con la fuente de reserva (TestTfComoPDFium), que
// no tiene nombre que volver a poner tras unas letras escritas con otra: el
// seguidor lo olvida, y el editor lo dice (motivoSinNombre) en vez de volver a
// poner la de antes y cambiar la letra de lo que sigue.
//
// VISTO EN ROJO (2026-12-21): sin el «s.nombre = ""» se queda «F1».
func TestSeguidorDeFuenteOlvidaElNombreConTfSinEl(t *testing.T) {
	t.Parallel()
	var s seguidorDeFuente
	s.aplicar(&PDFDoc{}, nil, "Tf", []pdfObj{pdfName("F1"), int64(12)})
	if s.nombre != "F1" {
		t.Fatalf("tras «/F1 12 Tf», nombre = %q", s.nombre)
	}
	s.aplicar(&PDFDoc{}, nil, "Tf", []pdfObj{int64(11)})
	if s.nombre != "" {
		t.Fatalf("tras «11 Tf», nombre = %q; quería ninguno", s.nombre)
	}
}

// pdfTeX escribe en /Widths la anchura de todo el rango de la codificación,
// metiera la letra en el subconjunto o no. La anchura sola daba por buena una
// «B» que el programa no trae: se escribía con la fuente del documento y no se
// veía, ni aquí ni en PDFium. Ahora se mira el programa y la «B» se sustituye.
func TestEditarLetraConAnchuraPeroSinGlifoEnElSubconjunto(t *testing.T) {
	cuadrado := []byte{239, 239, 21, 248, 136, 6, 248, 136, 7, 252, 136, 6, 14}
	cff := cffConCharset([][]byte{{14}, cuadrado}, []uint16{34}, nil) // solo la «A»
	fuente := `<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Prueba /FirstChar 65 /LastChar 66 /Widths [700 700] ` +
		`/Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`
	desc := `<< /Type /FontDescriptor /FontName /ABCDEF+Prueba /Flags 32 /FontBBox [0 0 700 700] /ItalicAngle 0 ` +
		`/Ascent 700 /Descent 0 /CapHeight 700 /StemV 80 /FontFile3 7 0 R >>`
	flujo := fmt.Sprintf("<< /Subtype /Type1C /Length %d >>\nstream\n%s\nendstream", len(cff), cff)
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td (A) Tj ET`, helvetica, fuente, desc, flujo))
	if err != nil {
		t.Fatal(err)
	}
	salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "AB"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if informe.sustituidas != 1 {
		t.Errorf("informe = %+v, quería la «B» sustituida", informe)
	}
	if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "AB" {
		t.Errorf("texto = %q, quería «AB»", got)
	}
}

// Word no incrusta Times New Roman y escribe en /Widths solo las letras que
// usa: 0 para las demás del rango y /MissingWidth para las de fuera. Una «A»
// escrita con esa fuente no avanzaba (salía encima de lo que sigue) y una «Z»
// avanzaba 507 milésimas, como a máquina, también en PDFium (issue8702.pdf de
// pdf.js). Esas letras van con la sustituta; las que tienen anchura, no.
func TestEditarLetraSinAnchuraEnWidthsVaConLaSustituta(t *testing.T) {
	anchos := make([]string, 84-32+1)
	for i := range anchos {
		anchos[i] = "0"
	}
	anchos[0], anchos['E'-32], anchos['S'-32], anchos['T'-32] = "250", "611", "556", "611"
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /TimesNewRomanPSMT /FirstChar 32 /LastChar 84 ` +
		`/Widths [` + strings.Join(anchos, " ") + `] /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`
	desc := `<< /Type /FontDescriptor /FontName /TimesNewRomanPSMT /Flags 34 /FontBBox [-568 -216 2046 693] ` +
		`/ItalicAngle 0 /Ascent 891 /Descent -216 /CapHeight 693 /StemV 40 /MissingWidth 507 >>`
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 24 Tf 72 700 Td (TEST) Tj ET`, helvetica, fuente, desc))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		nuevo       string
		sustituidas int
	}{
		{"SET", 0},
		{"TASTE", 1}, // la «A» está en el rango con anchura 0
		{"Zeta", 4},  // ninguna está en el rango
	} {
		salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: c.nuevo}})
		if err != nil {
			t.Fatalf("editar %q: %v", c.nuevo, err)
		}
		if informe.sustituidas != c.sustituidas {
			t.Errorf("%q: %d letras sustituidas, quería %d", c.nuevo, informe.sustituidas, c.sustituidas)
		}
		if got := textoSeguido(fragmentosDeSalida(t, salida)); got != c.nuevo {
			t.Errorf("texto = %q, quería %q", got, c.nuevo)
		}
	}
}

// Una compuesta Identity-H que declara Adobe-Japan1 y no trae /ToUnicode —las
// de macOS (Hiragino) y OpenOffice— se lee por la colección de Adobe: el CID 34
// es la «A». Se leía, pero no se podía editar: «la fuente no dice qué letras
// usa» (nlp2004slides.pdf de pdfminer, arial_unicode_en_cidfont.pdf de pdf.js).
// Sin incrustar, vale cualquier CID de la colección; incrustada, solo los que
// tienen glifo en el programa, y lo demás va con la sustituta.
func TestEditarCompuestaSinToUnicodePorLaColeccion(t *testing.T) {
	cara, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	mapa := make([]byte, 2*37) // CID 34 «A» y 36 «C»; la «B» (35) no está
	for cid, r := range map[int]rune{34: 'A', 36: 'C'} {
		g, err := cara.GlyphIndex(&buf, r)
		if err != nil || g == 0 {
			t.Fatalf("sin glifo para %q", r)
		}
		binary.BigEndian.PutUint16(mapa[2*cid:], uint16(g))
	}
	for _, c := range []struct {
		que          string
		descendiente string
		extra        []string
		sustituidas  int
	}{
		{"sin incrustar", `/BaseFont /MS-Gothic`, nil, 0},
		{"incrustada", `/BaseFont /ABCDEF+Prueba /FontDescriptor 7 0 R /CIDToGIDMap 9 0 R`, []string{
			`<< /Type /FontDescriptor /FontName /ABCDEF+Prueba /Flags 32 /FontBBox [0 -200 1000 900] /ItalicAngle 0 ` +
				`/Ascent 900 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 8 0 R >>`,
			flujoPDF("", goregular.TTF),
			flujoPDF("", mapa),
		}, 1},
	} {
		t.Run(c.que, func(t *testing.T) {
			objs := append([]string{
				`<< /Type /Font /Subtype /Type0 /BaseFont /Prueba /Encoding /Identity-H /DescendantFonts [6 0 R] >>`,
				`<< /Type /Font /Subtype /CIDFontType2 ` + c.descendiente +
					` /CIDSystemInfo << /Registry (Adobe) /Ordering (Japan1) /Supplement 2 >> /DW 1000 /W [34 [600 600 600]] >>`,
			}, c.extra...)
			d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td <00220024> Tj ET`, helvetica, objs...))
			if err != nil {
				t.Fatal(err)
			}
			salida, informe, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "CAB"}})
			if err != nil {
				t.Fatalf("editar: %v", err)
			}
			if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "CAB" {
				t.Errorf("texto = %q, quería «CAB»", got)
			}
			if informe.sustituidas != c.sustituidas {
				t.Errorf("informe = %+v, quería %d sustituidas", informe, c.sustituidas)
			}
			if contenido := string(contenidoDeSalida(t, salida)); !strings.Contains(contenido, "<00240022") {
				t.Errorf("la «C» y la «A» van con sus CIDs de Adobe-Japan1:\n%s", contenido)
			}
		})
	}
}

// Un código sin glifo cuyo texto no se ve —aquí el 0, que pdfTeX deja con
// anchura en /Widths (bug2021583 de pdf.js)— se sigue pudiendo escribir: está
// en la línea original, y descartarlo impedía editar la línea entera aunque
// nadie lo tocara.
func TestEditarConservaUnCodigoSinGlifoQueNoSeVe(t *testing.T) {
	cuadrado := []byte{239, 239, 21, 248, 136, 6, 248, 136, 7, 252, 136, 6, 14}
	cff := cffConCharset([][]byte{{14}, cuadrado}, []uint16{34}, nil) // solo la «A»
	anchos := strings.Repeat("0 ", 65)
	fuente := `<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Prueba /FirstChar 0 /LastChar 65 ` +
		`/Widths [667 ` + anchos[2:] + `700] /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`
	desc := `<< /Type /FontDescriptor /FontName /ABCDEF+Prueba /Flags 32 /FontBBox [0 0 700 700] /ItalicAngle 0 ` +
		`/Ascent 700 /Descent 0 /CapHeight 700 /StemV 80 /FontFile3 7 0 R >>`
	flujo := fmt.Sprintf("<< /Subtype /Type1C /Length %d >>\nstream\n%s\nendstream", len(cff), cff)
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 10 50 Td (A\000A) Tj ET`, helvetica, fuente, desc, flujo))
	if err != nil {
		t.Fatal(err)
	}
	a, err := d.AnalizarEdicion(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Fragmentos) != 1 || a.Fragmentos[0].Texto != "A\x00A" {
		t.Fatalf("fragmentos = %+v, quería uno con «A\\x00A»", a.Fragmentos)
	}
	salida, _, err := editarTexto(d, []CambioDeTexto{{Pagina: 0, ID: 0, Nuevo: "AA\x00A"}})
	if err != nil {
		t.Fatalf("editar: %v", err)
	}
	if got := textoSeguido(fragmentosDeSalida(t, salida)); got != "AA\x00A" {
		t.Errorf("texto = %q, quería «AA\\x00A»", got)
	}
}
