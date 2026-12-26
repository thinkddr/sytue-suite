// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de la censura real y del saneado de metadatos (ola P7).
//
// Aquí hay UN test que importa por encima de todos, y no es que la función
// devuelva algo: es que el texto censurado **ya no exista en el fichero**. Una
// censura que tapa sin borrar pasa cualquier comprobación razonable —el PDF abre,
// se ve el recuadro negro, la función no da error— y sigue entregando el texto a
// quien lo seleccione con el ratón. Por eso cada caso comprueba las DOS cosas:
//
//  1. que el extractor de texto ya no lo devuelve, y
//  2. que los BYTES no están en el fichero, que es lo que ve un editor hexadecimal.
//
// La segunda es la que de verdad distingue censurar de tapar: si el flujo viejo
// se copiara al documento nuevo y solo se dejara de apuntar, (1) pasaría y (2) no.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// pdfConLineas escribe un PDF de una página con una línea por texto, y devuelve
// también la Y aproximada de cada una para poder marcarlas.
func pdfConLineas(t *testing.T, lineas ...string) *PDFDoc {
	t.Helper()
	w := pdfsimple.Nuevo()
	for _, l := range lineas {
		w.Texto(l, "F1", 12)
	}
	d, err := LeerPDF(w.Bytes())
	if err != nil {
		t.Fatalf("preparar el PDF: %v", err)
	}
	return d
}

// yDelTexto localiza la línea base de un fragmento por su texto.
func yDelTexto(t *testing.T, doc *PDFDoc, aguja string) float64 {
	t.Helper()
	frags, err := doc.TextoDePagina(0)
	if err != nil {
		t.Fatalf("TextoDePagina: %v", err)
	}
	for _, f := range frags {
		if strings.Contains(f.Texto, aguja) {
			return f.Y
		}
	}
	t.Fatalf("no encontré %q en la página", aguja)
	return 0
}

func TestRedactarBorraElTextoDeVerdad(t *testing.T) {
	const secreto = "NUMERO DE CUENTA ES1234567890"
	doc := pdfConLineas(t, "linea publica de arriba", secreto, "linea publica de abajo")

	y := yDelTexto(t, doc, "NUMERO")
	datos, err := RedactarPDF(doc, []AreaRedaccion{{
		Pagina: 0,
		X1:     0, Y1: y - 4,
		X2: 600, Y2: y + 12,
	}})
	if err != nil {
		t.Fatalf("RedactarPDF: %v", err)
	}

	// (1) El extractor ya no lo devuelve.
	d2, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("releer el PDF censurado: %v", err)
	}
	texto, err := d2.TextoPlano(0)
	if err != nil {
		t.Fatalf("TextoPlano: %v", err)
	}
	if strings.Contains(texto, "NUMERO") || strings.Contains(texto, "ES1234567890") {
		t.Errorf("el texto censurado sigue siendo extraíble: %q", texto)
	}

	// (2) Y los BYTES no están en el fichero. Esta es la que separa censurar de
	// tapar: con el flujo viejo copiado y solo desapuntado, (1) pasaría igual.
	if bytes.Contains(datos, []byte("ES1234567890")) {
		t.Error("el texto censurado sigue DENTRO del fichero: se tapó, no se borró")
	}

	// Y lo de alrededor sobrevive: censurar de más también es un fallo.
	if !strings.Contains(texto, "arriba") || !strings.Contains(texto, "abajo") {
		t.Errorf("se llevó por delante texto que no estaba marcado: %q", texto)
	}
}

func TestRedactarNoTocaLoQueEstaFueraDeLaZona(t *testing.T) {
	doc := pdfConLineas(t, "primera", "segunda", "tercera")
	y := yDelTexto(t, doc, "segunda")

	datos, err := RedactarPDF(doc, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: y - 4, X2: 600, Y2: y + 12}})
	if err != nil {
		t.Fatalf("RedactarPDF: %v", err)
	}
	d2, _ := LeerPDF(datos)
	texto, _ := d2.TextoPlano(0)

	if strings.Contains(texto, "segunda") {
		t.Errorf("no se censuró la línea marcada: %q", texto)
	}
	for _, quiero := range []string{"primera", "tercera"} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("desapareció %q, que estaba fuera de la zona: %q", quiero, texto)
		}
	}
}

func TestRedactarSoloAfectaALaPaginaMarcada(t *testing.T) {
	w := pdfsimple.Nuevo()
	w.Texto("secreto en la una", "F1", 12)
	w.NuevaPagina()
	w.Texto("secreto en la dos", "F1", 12)
	doc, err := LeerPDF(w.Bytes())
	if err != nil {
		t.Fatalf("preparar: %v", err)
	}
	y := yDelTexto(t, doc, "una")

	datos, err := RedactarPDF(doc, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: y - 4, X2: 600, Y2: y + 12}})
	if err != nil {
		t.Fatalf("RedactarPDF: %v", err)
	}
	d2, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("releer: %v", err)
	}
	if d2.NumPaginas() != 2 {
		t.Fatalf("páginas = %d, quería 2", d2.NumPaginas())
	}
	if t0, _ := d2.TextoPlano(0); strings.Contains(t0, "una") {
		t.Errorf("la página 0 no se censuró: %q", t0)
	}
	if t1, _ := d2.TextoPlano(1); !strings.Contains(t1, "dos") {
		t.Errorf("la página 1 se censuró sin estar marcada: %q", t1)
	}
}

func TestRedactarRectanguloAlReves(t *testing.T) {
	// Dibujar de derecha a izquierda o de abajo arriba es la mitad de las veces.
	// Sin normalizar, la superficie sale negativa y no se censuraría NADA — con
	// el recuadro negro pintado igual, que es la peor combinación posible.
	doc := pdfConLineas(t, "arriba", "el dato sensible", "abajo")
	y := yDelTexto(t, doc, "sensible")

	datos, err := RedactarPDF(doc, []AreaRedaccion{{
		Pagina: 0,
		X1:     600, Y1: y + 12, // esquinas invertidas a propósito
		X2: 0, Y2: y - 4,
	}})
	if err != nil {
		t.Fatalf("RedactarPDF: %v", err)
	}
	d2, _ := LeerPDF(datos)
	if texto, _ := d2.TextoPlano(0); strings.Contains(texto, "sensible") {
		t.Errorf("un rectángulo con las esquinas invertidas no censuró: %q", texto)
	}
}

func TestRedactarSinZonasFalla(t *testing.T) {
	doc := pdfConLineas(t, "x")
	if _, err := RedactarPDF(doc, nil); err == nil {
		t.Error("censurar sin marcar ninguna zona debería fallar, no devolver el original")
	}
}

func TestRedactarZonaSinSuperficieFalla(t *testing.T) {
	// Es el caso más traicionero: un rectángulo de área cero pintaría el recuadro
	// negro y no borraría nada. Falla en vez de mentir.
	doc := pdfConLineas(t, "x")
	casos := []AreaRedaccion{
		{Pagina: 0, X1: 10, Y1: 10, X2: 10, Y2: 50}, // ancho cero
		{Pagina: 0, X1: 10, Y1: 10, X2: 50, Y2: 10}, // alto cero
		{Pagina: 0}, // todo a cero
	}
	for i, a := range casos {
		if _, err := RedactarPDF(doc, []AreaRedaccion{a}); err == nil {
			t.Errorf("caso %d: una zona sin superficie debería fallar", i)
		}
	}
}

func TestRedactarPaginaInexistenteFalla(t *testing.T) {
	doc := pdfConLineas(t, "x")
	_, err := RedactarPDF(doc, []AreaRedaccion{{Pagina: 7, X1: 0, Y1: 0, X2: 10, Y2: 10}})
	if err == nil {
		t.Fatal("marcar una página que no existe debería fallar")
	}
	if !strings.Contains(err.Error(), "no existe") {
		t.Errorf("mensaje = %q; debería decir que esa página no existe", err.Error())
	}
}

func TestRedactarDevuelveUnPDFQueSeAbre(t *testing.T) {
	// El criterio de este motor: lo que sale se vuelve a LEER. Un fichero que se
	// escribe sin error pero que ningún lector abre pasaría cualquier
	// comprobación sobre los bytes.
	doc := pdfConLineas(t, "uno", "dos")
	y := yDelTexto(t, doc, "uno")
	datos, err := RedactarPDF(doc, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: y - 4, X2: 600, Y2: y + 12}})
	if err != nil {
		t.Fatalf("RedactarPDF: %v", err)
	}
	d2, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("el PDF censurado no se puede releer: %v", err)
	}
	if d2.NumPaginas() != 1 {
		t.Errorf("páginas = %d, quería 1", d2.NumPaginas())
	}
	p, err := d2.Pagina(0)
	if err != nil {
		t.Fatalf("Pagina(0): %v", err)
	}
	if p.Ancho <= 0 || p.Alto <= 0 {
		t.Errorf("la página censurada quedó sin tamaño: %.0f×%.0f", p.Ancho, p.Alto)
	}
}

// --- Saneado de metadatos ----------------------------------------------------

func TestSanearMetadatosQuitaLaProcedencia(t *testing.T) {
	// /Info con autor y aplicación de origen: lo que delata de dónde salió un
	// documento que se envía fuera.
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 /MediaBox [0 0 200 200] >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
		`<< /Author (Nombre Apellido) /Producer (AplicacionInterna 4.2) /Title (Borrador confidencial) >>`,
	}
	doc, err := LeerPDF(pdfMinimo(t, `<< /Size 5 /Root 1 0 R /Info 4 0 R >>`, objs))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}

	datos, err := SanearMetadatosPDF(doc)
	if err != nil {
		t.Fatalf("SanearMetadatosPDF: %v", err)
	}
	for _, rastro := range []string{"Nombre Apellido", "AplicacionInterna", "Borrador confidencial"} {
		if bytes.Contains(datos, []byte(rastro)) {
			t.Errorf("sigue en el fichero: %q", rastro)
		}
	}
	// Y el documento sigue siendo un PDF legible.
	if _, err := LeerPDF(datos); err != nil {
		t.Errorf("el PDF saneado no se puede releer: %v", err)
	}
}

func TestSanearNoBorraElContenido(t *testing.T) {
	// Sanear no es censurar: el texto del documento tiene que seguir ahí.
	doc := pdfConLineas(t, "esto es el contenido legítimo")
	datos, err := SanearMetadatosPDF(doc)
	if err != nil {
		t.Fatalf("SanearMetadatosPDF: %v", err)
	}
	d2, err := LeerPDF(datos)
	if err != nil {
		t.Fatalf("releer: %v", err)
	}
	texto, _ := d2.TextoPlano(0)
	if !strings.Contains(texto, "contenido") {
		t.Errorf("sanear se llevó el contenido: %q", texto)
	}
}

func TestErrRedaccionNoGarantizadaEsDistinguible(t *testing.T) {
	// La interfaz tiene que poder distinguir «no se pudo garantizar» de un fallo
	// cualquiera, para ofrecer una salida (rasterizar, recortar) en vez de un
	// error genérico. Si el centinela deja de existir, esto no compila.
	if !errors.Is(ErrRedaccionNoGarantizada, ErrRedaccionNoGarantizada) {
		t.Error("el centinela no es comparable con errors.Is")
	}
	if ErrRedaccionNoGarantizada.Error() == "" {
		t.Error("el centinela no dice nada")
	}
}

// Lo que se quita se sustituye por lo que el operador hacía además de pintar
// (el salto de línea de «'»). Se escribía pegado al operador anterior —«TjT*»—,
// y ese operador desconocido se llevaba por delante el Tj de la línea de arriba.
func TestRedactarNoPegaElSustitutoAlOperadorAnterior(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 12 Tf 14 TL 10 80 Td (uno) Tj(secreto)'(dos)' ET`, helvetica, objHelvetica))
	if err != nil {
		t.Fatal(err)
	}
	// «secreto» va en la línea de y = 66; la caja de «dos» (y = 52) llega a 62,8.
	salida, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: 64, X2: 100, Y2: 70}})
	if err != nil {
		t.Fatal(err)
	}
	frags := fragmentosDeSalida(t, salida)
	if len(frags) != 2 || frags[0].Texto != "uno" || frags[1].Texto != "dos" || frags[1].Y != 52 {
		t.Fatalf("fragmentos = %+v, quería «uno» en 80 y «dos» en 52", frags)
	}
}

// Censurar quitaba el catálogo entero: con él se iban también el idioma, cómo
// se abre el documento y la numeración de sus páginas, que no pueden repetir lo
// tapado. Eso se conserva; el índice, que sí puede, no.
func TestRedactarConservaDelCatalogoLoQueNoLlevaTexto(t *testing.T) {
	contenido := "BT /F1 12 Tf 10 50 Td (hola) Tj ET"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /Lang (es-ES) /PageLayout /TwoColumnLeft ` +
			`/ViewerPreferences << /DisplayDocTitle true >> /PageLabels << /Nums [0 << /S /r >>] >> ` +
			`/OpenAction [3 0 R /Fit] /Outlines 5 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Contents 4 0 R ` +
			`/Resources << /Font << /F1 7 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		`<< /Type /Outlines /First 6 0 R /Last 6 0 R /Count 1 >>`,
		`<< /Title (Expediente secreto) /Parent 5 0 R /Dest [3 0 R /Fit] >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}
	doc, err := LeerPDF(pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := RedactarPDF(doc, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: 40, X2: 200, Y2: 70}})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(datos, []byte("Expediente secreto")) {
		t.Error("el índice viajó con la censura")
	}
	d2, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	raiz, _ := d2.resolver(d2.trailer["Root"]).(pdfDict)
	for _, k := range []pdfName{"Lang", "PageLayout", "ViewerPreferences", "PageLabels", "OpenAction"} {
		if raiz[k] == nil {
			t.Errorf("el catálogo censurado perdió /%s", k)
		}
	}
	if raiz["Outlines"] != nil {
		t.Error("el catálogo censurado conserva /Outlines")
	}
}

// Las capas viajan con la censura: sin /OCProperties, lo de una capa apagada se
// pintaba encima de lo demás. Y lo que cae en la zona se borra aunque esté en
// una capa apagada, que es justo lo que no se ve al marcar.
func TestRedactarConservaLasCapas(t *testing.T) {
	contenido := "/OC /oc1 BDC BT /F1 12 Tf 10 50 Td (ocultodentro) Tj ET " +
		"BT /F1 12 Tf 10 10 Td (ocultofuera) Tj ET EMC BT /F1 12 Tf 10 80 Td (visible) Tj ET"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R] ` +
			`/D << /Order [5 0 R] /OFF [5 0 R] >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 100] /Contents 4 0 R ` +
			`/Resources << /Font << /F1 6 0 R >> /Properties << /oc1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		`<< /Type /OCG /Name (Borrador) >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}
	doc, err := LeerPDF(pdfMinimo(t, `<< /Size 7 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := RedactarPDF(doc, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: 40, X2: 200, Y2: 70}})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	texto := ""
	frags, err := d2.TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range frags {
		texto += f.Texto + " "
	}
	if strings.Contains(texto, "ocultodentro") {
		t.Error("lo de la capa apagada que caía en la zona sigue en el fichero")
	}
	if !strings.Contains(texto, "ocultofuera") || !strings.Contains(texto, "visible") {
		t.Errorf("la censura se llevó lo de fuera de la zona: %q", texto)
	}
	raiz, _ := d2.resolver(d2.trailer["Root"]).(pdfDict)
	oc, _ := d2.resolver(raiz["OCProperties"]).(pdfDict)
	if oc == nil {
		t.Fatal("el catálogo censurado perdió las capas: la apagada se vería")
	}
	def, _ := d2.resolver(oc["D"]).(pdfDict)
	apagadas, _ := d2.resolver(def["OFF"]).(pdfArray)
	pagina, _ := d2.resolver(d2.paginas[0].dict["Resources"]).(pdfDict)
	props, _ := d2.resolver(pagina["Properties"]).(pdfDict)
	if len(apagadas) != 1 || props == nil || apagadas[0] != props["oc1"] {
		t.Errorf("la capa apagada no es la de la página: OFF %v, /Properties %v", apagadas, props)
	}
}

// Decisión del dueño, «conservar los de fuera»: viajan los campos cuyos widgets
// quedan todos fuera de la zona; el que toca la zona se quita entero, valor
// incluido; el que depende de uno quitado (un total calculado) también; y el XFA
// no viaja. Antes se quitaba el /AcroForm y los campos de fuera dejaban de
// verse, mientras el DNI quitado seguía en el fichero por los /Kids de su padre.
func TestRedactarConservaLosCamposDeFuera(t *testing.T) {
	xfa := "<xdp>SecretoXFA</xdp>"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 6 0 R 7 0 R 9 0 R] /DA (/Helv 0 Tf 0 g) ` +
			`/DR << /Font << /Helv 12 0 R >> >> /XFA 8 0 R >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [5 0 R 6 0 R 7 0 R 10 0 R 11 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (fuera) /V (Visible) /Rect [20 200 120 220] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (dentro) /V (Secreto) /Rect [20 100 120 120] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (total) /V (Calculado) /Rect [20 50 120 70] ` +
			`/AA << /C << /S /JavaScript /JS (AFSimple_Calculate\("SUM", new Array \("dentro"\)\);) >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(xfa), xfa),
		`<< /T (persona) /Kids [10 0 R 11 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /V (Ana) /Parent 9 0 R /Rect [150 200 250 220] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (dni) /V (12345678Z) /Parent 9 0 R /Rect [150 100 250 120] >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}
	d, err := LeerPDF(pdfMinimo(t, `<< /Size 13 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	datos, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: 95, X2: 300, Y2: 125}})
	if err != nil {
		t.Fatal(err)
	}
	for _, fuga := range []string{"Secreto", "12345678Z", "Calculado", "SecretoXFA"} {
		if bytes.Contains(datos, []byte(fuga)) {
			t.Errorf("sigue en el fichero: %q", fuga)
		}
	}
	d2, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	campos := d2.CamposDelFormulario()
	nombres := make([]string, 0, len(campos))
	for _, c := range campos {
		nombres = append(nombres, c.Nombre+"="+c.Valor)
	}
	if fmt.Sprint(nombres) != "[fuera=Visible persona.nombre=Ana]" {
		t.Errorf("campos de la salida = %v, quería [fuera=Visible persona.nombre=Ana]", nombres)
	}
}

// Una anotación se quita si se DIBUJA en la zona, aunque su /Rect quede fuera.
// La de marcado sin /AP se dibuja con su geometría y muchos ficheros traen un
// /Rect que no la cubre: en issue13447.pdf (pdf.js) un trazo a mano (/Ink)
// cruzaba la zona con el /Rect en otra parte, y Poppler y este pintor lo
// dibujaban encima del recuadro negro. Lo mismo una con la marca NoRotate en una
// página girada, que gira alrededor de su esquina, y el campo de formulario que
// se dibuja así. También se quita la que tiene el /Rect en la zona aunque se
// dibuje fuera, y la que no tiene /Rect, que no se sabe dónde está. La que se
// dibuja fuera se queda.
func TestCensurarQuitaLasAnotacionesQueSeDibujanEnLaZona(t *testing.T) {
	t.Parallel()
	girada := "/F 16 /AP << /N 10 0 R >> /Rect [90 60 95 110]"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [9 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Rotate 90 /Contents 4 0 R ` +
			`/Annots [5 0 R 6 0 R 7 0 R 8 0 R 9 0 R 11 0 R 12 0 R] >>`,
		flujoPDF("", nil),
		"<< /Type /Annot /Subtype /Ink /Rect [0 0 20 20] /InkList [[110 110 140 140]] /Contents (TINTADENTRO) >>",
		"<< /Type /Annot /Subtype /Line /Rect [0 0 20 20] /L [105 130 145 130] /Contents (LINEADENTRO) >>",
		"<< /Type /Annot /Subtype /Ink /Rect [0 0 20 20] /InkList [[5 5 15 15]] /Contents (TINTAFUERA) >>",
		"<< /Type /Annot /Subtype /Square " + girada + " /Contents (GIRADADENTRO) >>",
		"<< /Type /Annot /Subtype /Widget /FT /Tx /T (girado) /V (CAMPOGIRADO) " + girada + " >>",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 5 50]", []byte("0 0 1 rg 0 0 5 50 re f")),
		"<< /Type /Annot /Subtype /Ink /Rect [110 110 140 140] /InkList [[5 5 15 15]] /Contents (RECTDENTRO) >>",
		"<< /Type /Annot /Subtype /Text /Contents (SINRECT) >>",
	}
	orig := pdfMinimo(t, "<< /Size 13 /Root 1 0 R >>", objs)
	salida := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 100, Y1: 100, X2: 150, Y2: 150})
	todo := todoElFichero(t, salida)
	for _, fuga := range []string{"TINTADENTRO", "LINEADENTRO", "GIRADADENTRO", "CAMPOGIRADO", "RECTDENTRO", "SINRECT"} {
		if bytes.Contains(todo, []byte(fuga)) {
			t.Errorf("sigue en el fichero: %q", fuga)
		}
	}
	if !bytes.Contains(todo, []byte("TINTAFUERA")) {
		t.Error("se ha quitado la anotación que se dibuja fuera de la zona")
	}
}

// El hueco de lo censurado no pasa del tope de un real de PDF/A-1 (32767): se
// parte en varios números del mismo TJ, que suman lo mismo, y lo que sigue en la
// línea se queda donde estaba.
func TestRedactarHuecoLargoNoPasaDelTopeDePDFA(t *testing.T) {
	largo := strings.Repeat("W", 80) // 80 × 944 milésimas: 75 520
	anchos := make([]string, 0, 24)
	for c := 'W'; c <= 'n'; c++ {
		anchos = append(anchos, strconv.Itoa(int(anchosHelvetica[c-32])))
	}
	fuente := `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 87 /LastChar 110 /Widths [` +
		strings.Join(anchos, " ") + `] >>`
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 1 Tf 10 50 Td (`+largo+`) Tj (fin) Tj ET`, helvetica, fuente))
	if err != nil {
		t.Fatal(err)
	}
	// La zona tapa todas las «W», que acaban en x = 85,52: ahora se quitan las
	// letras de la zona y no la cadena entera.
	salida, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: 49, X2: 85, Y2: 52}})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	p, err := d2.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	contenido, err := d2.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`-?\d+(\.\d+)?`).FindAllString(string(contenido), -1) {
		if v, _ := strconv.ParseFloat(m, 64); math.Abs(v) > 32767 {
			t.Fatalf("número fuera del tope de PDF/A-1: %s en %q", m, contenido)
		}
	}
	frags := fragmentosDeSalida(t, salida)
	if len(frags) != 1 || frags[0].Texto != "fin" || math.Abs(frags[0].X-85.52) > 0.01 {
		t.Fatalf("fragmentos = %+v, quería «fin» en x = 85,52", frags)
	}
}

// Las zonas van en el espacio de usuario de la página, como las manda la web
// (aPDF suma la esquina de la caja). En una página con /MediaBox [100 100 …] se
// les volvía a sumar la esquina, la censura caía 100 puntos más allá y el texto
// que se quería tapar se quedaba en el fichero.
func TestCensuraEnPaginaQueNoEmpiezaEnCero(t *testing.T) {
	cont := "BT /F1 12 Tf 150 800 Td (SECRETO) Tj ET BT /F1 12 Tf 150 300 Td (PUBLICO) Tj ET"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [100 100 712 892] /Contents 4 0 R ` +
			`/Resources << /Font << /F1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(cont), cont),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`,
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
	out, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 140, Y1: 790, X2: 300, Y2: 820}})
	if err != nil {
		t.Fatal(err)
	}
	censurado := reabrir(t, out)
	if s, _ := censurado.TextoPlano(0); strings.Contains(s, "SECRETO") || !strings.Contains(s, "PUBLICO") {
		t.Errorf("texto tras censurar: %q", s)
	}
	// Y el recuadro negro va donde se marcó: a escala 1, de (40, 72) a (200, 102).
	raw, err := censurado.RenderizarPaginaPNG(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if n := oscuros(t, raw, image.Rect(45, 77, 195, 97)); n < 140*15 {
		t.Errorf("el recuadro negro no está en la zona marcada (%d píxeles oscuros)", n)
	}
}

// Censurar en un documento cualquiera no cambia el gris del resto de la página.
// Se le ponía a cada página censurada un /DefaultGray calibrado para que el
// recuadro negro cumpliera PDF/A, y eso reinterpreta todo el gris de
// dispositivo: el 25 % se pintaba a 137 en vez de a 64, en texto gris, escaneos
// en escala de grises y sombreados. Visto en 57 páginas del corpus al censurar
// una zona fuera del papel.
func TestCensurarNoCambiaElGrisDeLaPagina(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R >>",
		flujoDePrueba("", "0.25 g 10 10 80 80 re f"),
	}))
	salida, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 120, Y1: 120, X2: 180, Y2: 180}})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	for i, x := range []*PDFDoc{d, d2} {
		img, err := x.RenderizarPaginaRGBA(0, OpcionesRender{})
		if err != nil {
			t.Fatal(err)
		}
		if c := img.RGBAAt(50, img.Bounds().Dy()-50); c.R != 64 {
			t.Errorf("documento %d: el gris del 25 %% se pinta a %d; quería 64", i, c.R)
		}
	}
	p, err := d2.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	rec, _ := d2.resolver(p.dict["Resources"]).(pdfDict)
	if cs, _ := d2.resolver(rec["ColorSpace"]).(pdfDict); cs["DefaultGray"] != nil {
		t.Errorf("la página censurada de un documento que no es PDF/A lleva /DefaultGray: %v", cs)
	}
}

// Un /AcroForm que no lista campos en /Fields —vacío, o algo que no es un
// array— se conserva al censurar, sin el XFA: sus widgets van solo en los
// /Annots de la página y el visor los pinta con su /NeedAppearances y su /DR.
// Se quitaba entero, como si censurar hubiera quitado todos los campos, y un
// botón de opción de fuera de la zona perdía su marca en PDFium (qpdf,
// form-bad-fields-array.pdf). Si censurar SÍ quita todos los campos de la
// lista, el formulario se sigue quitando.
func TestCensurarConservaUnFormularioSinListaDeCampos(t *testing.T) {
	t.Parallel()
	casos := []struct {
		nombre, forma string
		queda         bool
	}{
		{"/Fields que no es un array", `/Fields /patata /NeedAppearances true /DR << /Font << /Helv 6 0 R >> >> /XFA 7 0 R`, true},
		{"/Fields vacío", `/Fields [] /NeedAppearances true /DR << /Font << /Helv 6 0 R >> >> /XFA 7 0 R`, true},
		{"sin /Fields", `/NeedAppearances true /DR << /Font << /Helv 6 0 R >> >>`, true},
		{"solo un XFA", `/Fields [] /XFA 7 0 R`, false},
		{"todos sus campos censurados", `/Fields [8 0 R] /NeedAppearances true /DR << /Font << /Helv 6 0 R >> >>`, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			xfa := "<xdp>SecretoXFA</xdp>"
			d := reabrir(t, pdfMinimo(t, "<< /Size 9 /Root 1 0 R >>", []string{
				"<< /Type /Catalog /Pages 2 0 R /AcroForm << " + c.forma + " >> >>",
				"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
				"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [5 0 R 8 0 R] >>",
				"<< /Length 0 >>\nstream\n\nendstream",
				"<< /Type /Annot /Subtype /Widget /FT /Btn /Ff 32768 /T (opcion) /V /Si /AS /Si /Rect [20 200 40 220] " +
					"/MK << /CA (l) >> >>",
				"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
				fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(xfa), xfa),
				"<< /Type /Annot /Subtype /Widget /FT /Tx /T (dentro) /V (Secreto) /Rect [20 100 120 120] >>",
			}))
			salida, err := RedactarPDF(d, []AreaRedaccion{{Pagina: 0, X1: 0, Y1: 95, X2: 300, Y2: 125}})
			if err != nil {
				t.Fatal(err)
			}
			for _, fuga := range []string{"Secreto", "SecretoXFA"} {
				if bytes.Contains(salida, []byte(fuga)) {
					t.Errorf("sigue en el fichero: %q", fuga)
				}
			}
			d2 := reabrir(t, salida)
			raiz, _ := d2.resolver(d2.trailer["Root"]).(pdfDict)
			forma, _ := d2.resolver(raiz["AcroForm"]).(pdfDict)
			if !c.queda {
				if forma != nil {
					t.Fatalf("queda un /AcroForm: %v", forma)
				}
				return
			}
			campos, esArray := d2.resolver(forma["Fields"]).(pdfArray)
			if !esArray || len(campos) != 0 || forma["NeedAppearances"] != true ||
				forma["DR"] == nil || forma["XFA"] != nil {
				t.Fatalf("/AcroForm tras censurar = %v; quería /Fields [], /NeedAppearances y /DR, sin /XFA", forma)
			}
			annots, _ := d2.resolver(d2.paginas[0].dict["Annots"]).(pdfArray)
			if len(annots) != 1 {
				t.Errorf("/Annots tras censurar = %v; quería solo el botón de fuera", annots)
			}
		})
	}
}
