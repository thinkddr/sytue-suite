// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// courierDR es una Courier New sin incrustar que declara todo WinAnsi.
var courierDR = strings.Replace(courierNewDR, "/FirstChar 56 /LastChar 56 /Widths [600]",
	"/FirstChar 32 /LastChar 255 /Widths ["+strings.TrimSpace(strings.Repeat("600 ", 224))+"]", 1)

const timesNegritaDR = `<< /Type /Font /Subtype /Type1 /BaseFont /Times-Bold /Encoding /WinAnsiEncoding >>`

// impreso es una hoja con un campo «a» (objeto 4) y /F1 (objeto 5) en el /DR. forma va
// además en el /AcroForm, o es la referencia a él; el resto son los objetos 6 y siguientes.
func impreso(t *testing.T, forma, widget, fuente string, mas ...string) *PDFDoc {
	t.Helper()
	if !strings.HasSuffix(forma, " 0 R") {
		forma = "<< /Fields [4 0 R] " + forma + " /DR << /Font << /F1 5 0 R >> >> >>"
	}
	objs := append([]string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm ` + forma + ` >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 300] /Annots [4 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /F 4 /T (a) ` + widget + ` >>`,
		fuente,
	}, mas...)
	return abrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

// apEscrita es lo que lleva dibujado un campo.
type apEscrita struct {
	fuente    pdfDict
	ref       pdfObj // a la fuente
	nombre    pdfName
	textos    []string
	x, y      []float64
	tam       float64
	contenido string
	matriz    pdfArray
}

var reEscrito = regexp.MustCompile(`1 0 0 1 (-?[0-9.]+) (-?[0-9.]+) Tm <([0-9A-F]*)> Tj`)

// loDibujado lee la /AP del sitio de un campo: con qué letra escribe y qué, de izquierda a
// derecha.
func loDibujado(t *testing.T, d *PDFDoc, nombre string, sitio int) (a apEscrita) {
	t.Helper()
	ap, _ := d.resolver(apDe(t, d, nombre, sitio)).(pdfDict)
	st, _ := d.resolver(ap["N"]).(*pdfStream)
	if st == nil {
		t.Fatalf("%s no tiene apariencia", nombre)
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil {
		t.Fatal(err)
	}
	a.contenido = string(datos)
	a.matriz, _ = d.resolver(st.Dict["Matrix"]).(pdfArray)
	rec, _ := d.resolver(st.Dict["Resources"]).(pdfDict)
	fuentes, _ := d.resolver(rec["Font"]).(pdfDict)
	a.ref = fuentes["SytueCampoF"]
	if a.fuente, _ = d.resolver(a.ref).(pdfDict); a.fuente == nil {
		return a
	}
	a.nombre, _ = a.fuente["BaseFont"].(pdfName)
	if m := reTf.FindStringSubmatch(a.contenido); m != nil {
		a.tam, _ = strconv.ParseFloat(m[1], 64)
	}
	f := (&lienzo{d: d, fuentes: map[string]*fuentePDF{}}).fuenteDeDict(a.fuente, "")
	for _, m := range reEscrito.FindAllStringSubmatch(a.contenido, -1) {
		x, _ := strconv.ParseFloat(m[1], 64)
		y, _ := strconv.ParseFloat(m[2], 64)
		crudo, _ := hex.DecodeString(m[3])
		texto := ""
		for _, g := range f.decodificar(pdfString(crudo)) {
			texto += g.texto
		}
		a.textos, a.x, a.y = append(a.textos, texto), append(a.x, x), append(a.y, y)
	}
	return a
}

func rellenado(t *testing.T, d *PDFDoc, valor string) *PDFDoc {
	t.Helper()
	out, err := RellenarFormularioPDF(d, map[string]string{"a": valor})
	if err != nil {
		t.Fatal(err)
	}
	d2 := abrir(t, out)
	if v := campoDe(t, d2, "a").Valor; v != valor {
		t.Errorf("guardado %q, se lee %q", valor, v)
	}
	return d2
}

func pideApariencias(d *PDFDoc) bool {
	v, _ := d.resolver(d.formulario()["NeedAppearances"]).(bool)
	return v
}

// Con esto, el impreso lleva una firma, y se rellena anexando.
const (
	deFirmado   = `/SigFlags 3`
	firmaSuelta = `<< /Type /Annot /Subtype /Widget /FT /Sig /T (firma) /Rect [0 0 0 0] /V << /Type /Sig /Filter /Adobe.PPKLite ` +
		`/SubFilter /adbe.pkcs7.detached /ByteRange [0 10 20 10] /Contents <00> >> >>`
)

// impresos son el mismo impreso por los dos caminos: el que se reescribe y el que se anexa.
func impresos(t *testing.T, widget, fuente string, mas ...string) map[string]*PDFDoc {
	t.Helper()
	n := 6 + len(mas)
	firmado := impreso(t, deFirmado+fmt.Sprintf(" /Fields [4 0 R %d 0 R]", n), widget, fuente, append(slices.Clone(mas), firmaSuelta)...)
	if !firmado.conservaFirmas() {
		t.Fatal("el firmado no se anexa")
	}
	return map[string]*PDFDoc{"reescrito": impreso(t, "", widget, fuente, mas...), "anexado": firmado}
}

// Un campo se rellena con la letra que pide el impreso, referida y no copiada, y si no tiene
// lo que hay que escribir, con la Liberation incrustada que más se le parece. Se escribía
// siempre con Liberation Sans.
func TestRellenarConLaLetraDelImpreso(t *testing.T) {
	const widget = `/FT /Tx /Rect [20 60 220 80] /DA (/F1 10 Tf 0 g)`
	for camino, d := range impresos(t, widget, courierDR) {
		a := loDibujado(t, rellenado(t, d, "Año 26"), "a", 0)
		if a.nombre != "CourierNew" || !slices.Equal(a.textos, []string{"Año 26"}) || a.tam != 10 {
			t.Errorf("%s: %q con %s a %v", camino, a.textos, a.nombre, a.tam)
		}
		if camino == "anexado" && a.ref != (pdfRef{Num: 5}) {
			t.Errorf("%s: la fuente va en %v, no la del impreso", camino, a.ref)
		}
		// Centrada con el ascendente y el descendente de esa letra: 10 − 10·(1021 − 680)/2000.
		if len(a.y) != 1 || !casiIgual(a.y[0], 8.295) {
			t.Errorf("%s: base %v, quiero 8,295", camino, a.y)
		}
	}
	for camino, d := range impresos(t, widget, timesNegritaDR) {
		a := loDibujado(t, rellenado(t, d, "Ω Жук"), "a", 0)
		if !strings.HasSuffix(string(a.nombre), "+LiberationSerif-Bold") || !slices.Equal(a.textos, []string{"Ω Жук"}) {
			t.Errorf("%s: %q con %s", camino, a.textos, a.nombre)
		}
		if len(a.y) != 1 || !casiIgual(a.y[0], 10-10*(890.0-248)/2000) {
			t.Errorf("%s: base %v, quiero la de la Times negrita", camino, a.y)
		}
	}
	// Cuenta lo que se ve: el rótulo de la opción y los puntos de una contraseña, no lo que se guarda.
	const da = ` /Rect [20 60 220 80] /DA (/F1 10 Tf 0 g)`
	out, err := RellenarFormularioPDF(impreso(t, "", `/FT /Ch /Ff 131072 /Opt [[(x) <FEFF0416>]]`+da, courierDR), map[string]string{"a": "x"})
	if err != nil {
		t.Fatal(err)
	}
	a := loDibujado(t, abrir(t, out), "a", 0)
	if !strings.HasSuffix(string(a.nombre), "+LiberationSans") || !slices.Equal(a.textos, []string{"Ж"}) {
		t.Errorf("desplegable: %q con %s", a.textos, a.nombre)
	}
	d := rellenado(t, impreso(t, "", `/FT /Tx /Ff 8192`+da, courierDR), "中文")
	if a = loDibujado(t, d, "a", 0); pideApariencias(d) || a.nombre != "CourierNew" || !slices.Equal(a.textos, []string{"••"}) {
		t.Errorf("contraseña: %q con %s", a.textos, a.nombre)
	}
}

// En un PDF/A toda letra va incrustada: la del impreso, si no lo está, no vale.
func TestRellenarUnPDFAConLetraIncrustada(t *testing.T) {
	const xmp = `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description rdf:about="" xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/"><pdfaid:part>2</pdfaid:part>` +
		`<pdfaid:conformance>B</pdfaid:conformance></rdf:Description></rdf:RDF></x:xmpmeta>`
	const widget = `/FT /Tx /Rect [20 60 220 80] /DA (/F1 10 Tf 0 g)`
	incrustada, _ := objsCompuestaCompleta(t, "Hola ")
	for _, c := range []struct {
		nombre, fuente string
		mas            []string
		quiero         string
	}{
		{"sin incrustar", courierDR, nil, "+LiberationSans"},
		{"incrustada", incrustada[0], incrustada[1:], "LiberationSans"},
	} {
		d := impreso(t, "", widget, c.fuente, append(slices.Clone(c.mas),
			fmt.Sprintf("<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n%s\nendstream", len(xmp), xmp))...)
		cat, _ := d.resolver(pdfRef{Num: 1}).(pdfDict)
		cat["Metadata"] = pdfRef{Num: 6 + len(c.mas)}
		if _, si := d.declaraPDFA(); !si {
			t.Fatal("el impreso no es un PDF/A")
		}
		a := loDibujado(t, rellenado(t, d, "Hola"), "a", 0)
		if !strings.HasSuffix(string(a.nombre), c.quiero) || strings.Contains(string(a.nombre), "+") != strings.HasPrefix(c.quiero, "+") ||
			!slices.Equal(a.textos, []string{"Hola"}) {
			t.Errorf("%s: %q con %s", c.nombre, a.textos, a.nombre)
		}
	}
}

// Una fuente compuesta e incrustada vale como otra cualquiera, y se centra con el descriptor
// de su descendiente: el de la compuesta no existe.
func TestRellenarConUnaCompuesta(t *testing.T) {
	objs, _ := objsCompuestaCompleta(t, "Hola שלם")
	d := impreso(t, "", `/FT /Tx /Rect [20 60 220 80] /DA (/F1 10 Tf 0 g)`, objs[0], objs[1:]...)
	a := loDibujado(t, rellenado(t, d, "Hola"), "a", 0)
	if a.nombre != "LiberationSans" || !slices.Equal(a.textos, []string{"Hola"}) || !casiIgual(a.y[0], 10-10*(905.0-212)/2000) {
		t.Errorf("%q con %s en %v", a.textos, a.nombre, a.y)
	}
	if a = loDibujado(t, rellenado(t, d, "שלם"), "a", 0); a.nombre != "LiberationSans" || !slices.Equal(a.textos, []string{"םלש"}) {
		t.Errorf("hebreo: %q con %s", a.textos, a.nombre)
	}
}

// Cada sitio de un campo, con la letra de su /DA. Y el recuadro (/MK) y el borde (/BS) pueden
// ir en su propio objeto: sin seguirlos, el recuadro se borraba y el texto salía tumbado.
func TestRellenarCadaSitioConSuLetra(t *testing.T) {
	d := abrir(t, pdfMinimo(t, `<< /Size 10 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R] /DR << /Font << /F1 5 0 R /F2 6 0 R >> >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 300] /Annots [7 0 R 8 0 R] >>`,
		`<< /FT /Tx /T (a) /DA (/F1 10 Tf 0 g) /Kids [7 0 R 8 0 R] >>`,
		courierDR,
		timesNegritaDR,
		`<< /Type /Annot /Subtype /Widget /Parent 4 0 R /Rect [20 200 120 220] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 4 0 R /Rect [20 20 40 120] /DA (/F2 9 Tf 0 g) /MK 9 0 R /BS << /W 9 0 R >> >>`,
		`<< /R 90 /BC [1 0 0] >>`,
	}))
	ad, _ := d.resolver(pdfRef{Num: 8}).(pdfDict)
	ad["BS"] = pdfRef{Num: 100}
	d.objs[100] = pdfDict{"W": pdfRef{Num: 101}, "S": pdfName("S")}
	d.objs[101] = int64(3)
	d2 := rellenado(t, d, "Hola")
	uno, dos := loDibujado(t, d2, "a", 0), loDibujado(t, d2, "a", 1)
	if uno.nombre != "CourierNew" || uno.tam != 10 || dos.nombre != "Times-Bold" || dos.tam != 9 {
		t.Errorf("letras %s a %v y %s a %v", uno.nombre, uno.tam, dos.nombre, dos.tam)
	}
	if len(dos.matriz) != 6 || comoReal(dos.matriz[1]) != 1 {
		t.Errorf("el girado lleva la matriz %v", dos.matriz)
	}
	if !strings.Contains(dos.contenido, "1 0 0 RG") || !strings.Contains(dos.contenido, "3 w") || dos.x[0] != 3 {
		t.Errorf("sin su recuadro de 3 puntos:\n%s", dos.contenido)
	}
}

// Una lista rellenada enseña la opción elegida, y su /TI queda donde se dibujó. Al pintar,
// una que ya trae /TI se queda en él.
func TestRellenarUnaListaEnsenaLaElegida(t *testing.T) {
	d := impreso(t, "", `/FT /Ch /Opt [(o1) (o2) (o3) (o4) (o5) (o6) (o7) (o8)] /Rect [20 60 120 100] /DA (/F1 10 Tf 0 g)`, helveticaDR)
	ti := func(d *PDFDoc) (int, bool) {
		w, _ := d.resolver(d.paginas[0].dict["Annots"]).(pdfArray)
		ad, _ := d.resolver(w[0]).(pdfDict)
		n, ok := comoInt(ad["TI"])
		return n, ok
	}
	d2 := rellenado(t, d, "o6")
	a := loDibujado(t, d2, "a", 0)
	if n, _ := ti(d2); n != 3 || !slices.Equal(a.textos, []string{"o4", "o5", "o6", "o7"}) {
		t.Errorf("con o6: /TI %d y se ve %q", n, a.textos)
	}
	if !strings.Contains(a.contenido, "0 0.2 0.4431 rg") {
		t.Errorf("la elegida no lleva su banda:\n%s", a.contenido)
	}
	// Otra que ya se ve no la mueve; una de más arriba, sí.
	d3 := rellenado(t, d2, "o5")
	if n, _ := ti(d3); n != 3 {
		t.Errorf("con o5: /TI %d", n)
	}
	d4 := rellenado(t, d3, "o1")
	if n, hay := ti(d4); n != 0 || !hay || loDibujado(t, d4, "a", 0).textos[0] != "o1" {
		t.Errorf("con o1: /TI %d", n)
	}
	if _, hay := ti(rellenado(t, d, "o2")); hay {
		t.Error("sin mover la lista se ha escrito un /TI")
	}
	l, ad := campoParaRedibujar(t, `/FT /Ch /Opt [(o1) (o2) (o3) (o4) (o5) (o6) (o7) (o8)] /V (o6) /Rect [20 60 120 100] /DA (/F1 10 Tf 0 g)`, helveticaDR)
	if _, escritas, _ := redibujar(t, l, ad); escritas[0].cadena != "<6F31>" {
		t.Errorf("al pintar, la lista sin /TI empieza en %q", escritas[0].cadena)
	}
}

// El hebreo se escribe en el orden en que se ve, en un campo, en uno de casillas y en un
// comentario. Salía al revés.
func TestElHebreoSeEscribeComoSeVe(t *testing.T) {
	const da = ` /Rect [20 60 220 80] /DA (/F1 10 Tf 0 g)`
	if a := loDibujado(t, rellenado(t, impreso(t, "", `/FT /Tx`+da, helveticaDR), "שלום 12"), "a", 0); !slices.Equal(a.textos, []string{"12 םולש"}) {
		t.Errorf("en un campo: %q", a.textos)
	}
	peine := loDibujado(t, rellenado(t, impreso(t, "", `/FT /Tx /Ff 16777216 /MaxLen 6`+da, helveticaDR), "שלום"), "a", 0)
	if !slices.Equal(peine.textos, []string{"ם", "ו", "ל", "ש"}) || !slices.IsSorted(peine.x) {
		t.Errorf("en casillas: %q en %v", peine.textos, peine.x)
	}
	texto, err := anotarYLeer(t, docDePrueba(t, "x"), []Anotacion{
		{Tipo: AnotTextoLibre, Rect: [4]float64{50, 600, 250, 640}, Texto: "שלום 12", Tamano: 12},
	}).TextoPlano(0)
	if err != nil || !strings.Contains(texto, "שלום 12") {
		t.Errorf("en un comentario se lee %q (%v)", texto, err)
	}
}

// Lo que no sabe escribir ninguna letra a mano —chino, árabe— se guarda, y lo dibuja quien
// lo abra (/NeedAppearances). Se escribía un cuadro por letra. La apariencia se queda con el
// recuadro: sin ella, pyHanko rechaza el cambio en un firmado.
func TestRellenarLoQueNadieSabeEscribir(t *testing.T) {
	const widget = `/FT /Tx /Rect [20 60 220 80] /DA (/F1 10 Tf 0 g) /MK << /BC [1 0 0] >>`
	docs := impresos(t, widget, helveticaDR)
	docs["anexado, con el formulario en su objeto"] = impreso(t, "7 0 R", widget, helveticaDR, firmaSuelta,
		`<< /Fields [4 0 R 6 0 R] /SigFlags 3 /DR << /Font << /F1 5 0 R >> >> >>`)
	for camino, d := range docs {
		for _, valor := range []string{"中文 abc", "مرحبا"} {
			d2 := rellenado(t, d, valor)
			a := loDibujado(t, d2, "a", 0)
			cat, _ := d2.resolver(d2.trailer["Root"]).(pdfDict)
			if _, suelto := cat["AcroForm"].(pdfRef); suelto != strings.Contains(camino, "en su objeto") {
				t.Errorf("%s: el catálogo lleva el formulario %v", camino, cat["AcroForm"])
			}
			if !pideApariencias(d2) || len(a.textos) != 0 || !strings.Contains(a.contenido, "1 0 0 RG") {
				t.Errorf("%s, %q: /NeedAppearances %v y dibujado\n%s", camino, valor, pideApariencias(d2), a.contenido)
			}
		}
		if pideApariencias(rellenado(t, d, "Ana")) {
			t.Errorf("%s: /NeedAppearances sin que haga falta", camino)
		}
	}
	// También al cambiarle una propiedad y al crearlo ya escrito.
	d := cambiarCampos(t, impreso(t, "", widget+" /V <FEFF4E2D>", helveticaDR), CampoCambiado{Nombre: "a", Tamano: ptr(14.0)})
	if a := loDibujado(t, d, "a", 0); !pideApariencias(d) || len(a.textos) != 0 {
		t.Errorf("al cambiarlo: %v %q", pideApariencias(d), a.textos)
	}
	out, err := AnadirCamposPDF(docDePrueba(t, "x"), []CampoNuevo{{Tipo: CampoTexto, Nombre: "a", Rect: [4]float64{50, 600, 250, 620}, Valor: "中文"}})
	if err != nil {
		t.Fatal(err)
	}
	if d = abrir(t, out); !pideApariencias(d) || len(loDibujado(t, d, "a", 0).textos) != 0 {
		t.Errorf("al crearlo: %v", pideApariencias(d))
	}
}

// Un campo nuevo con letras que WinAnsi no tiene las lleva incrustadas (salía «?»), y una
// lista nueva enseña sus opciones.
func TestCamposNuevosConSuTexto(t *testing.T) {
	out, err := AnadirCamposPDF(docDePrueba(t, "x"), []CampoNuevo{
		{Tipo: CampoTexto, Nombre: "griego", Rect: [4]float64{50, 600, 250, 620}, Valor: "Ω Жук"},
		{Tipo: CampoTexto, Nombre: "latino", Rect: [4]float64{50, 560, 250, 580}, Valor: "Año"},
		{Tipo: CampoLista, Nombre: "lista", Rect: [4]float64{50, 480, 250, 540}, Opciones: []string{"uno", "Жук"}},
		{Tipo: CampoBoton, Nombre: "boton", Rect: [4]float64{50, 440, 250, 460}, Etiqueta: "Ω"},
	})
	if err != nil {
		t.Fatal(err)
	}
	d := abrir(t, out)
	if pideApariencias(d) {
		t.Error("/NeedAppearances sin que haga falta")
	}
	for nombre, quiero := range map[string][]string{"griego": {"Ω Жук"}, "lista": {"uno", "Жук"}, "boton": {"Ω"}} {
		if a := loDibujado(t, d, nombre, 0); !strings.HasSuffix(string(a.nombre), "+LiberationSans") || !slices.Equal(a.textos, quiero) {
			t.Errorf("%s: %q con %s", nombre, a.textos, a.nombre)
		}
	}
	if a := loDibujado(t, d, "latino", 0); a.fuente["FontDescriptor"] != nil || a.fuente["DescendantFonts"] != nil {
		t.Errorf("el latino va con %v", a.fuente)
	}
}

// Aplanar no puede dejar el texto para quien lo abra: si ninguna letra lo escribe se dice, en
// vez de dejar el impreso con un cuadro por letra. Salvo que el campo ya traiga dibujado el
// suyo, que entonces es el que queda.
func TestAplanarLoQueNadieSabeEscribir(t *testing.T) {
	const widget = `/FT /Tx /Rect [20 60 220 80] /DA (/F1 10 Tf 0 g)`
	d := rellenado(t, impreso(t, "", widget, helveticaDR), "中文")
	for nombre, aplanar := range map[string]func(*PDFDoc) ([]byte, error){"formulario": AplanarFormularioPDF, "todo": AplanarAnotacionesPDF} {
		if _, err := aplanar(d); !errors.Is(err, errAplanarSinLetra) || DescribeOperationError(err).Code != "pdf_flatten_letters" {
			t.Errorf("%s: aplanado con %v", nombre, err)
		}
	}
	if _, err := AplanarFormularioPDF(rellenado(t, d, "zhong")); err != nil {
		t.Errorf("con otro texto: %v", err)
	}
	suya := "<< /Type /XObject /Subtype /Form /BBox [0 0 200 20] /Resources << /Font << /F1 5 0 R >> >> /Length 41 >>\nstream\n" +
		"0 1 0 rg 0 0 200 20 re f BT (x) Tj ET    \nendstream"
	con := impreso(t, "/NeedAppearances true", widget+` /V <FEFF4E2D> /AP << /N 6 0 R >>`, helveticaDR, suya)
	out, err := AplanarFormularioPDF(con)
	if err != nil {
		t.Fatal(err)
	}
	img, err := abrir(t, out).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(100, 230); p.G < 200 || p.R > 60 {
		t.Errorf("no ha quedado su dibujo: %v", p)
	}
}
