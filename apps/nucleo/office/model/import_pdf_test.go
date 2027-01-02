// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de abrir un PDF como documento editable (ola P6: convertir).
//
// El caso que de verdad cierra el círculo es el último: PDF → documento → DOCX.
package model

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/pdf/pdftest"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// pdfConTexto genera un PDF con el escritor de la casa.
func pdfConTexto(t *testing.T, lineas ...string) []byte {
	t.Helper()
	w := pdfsimple.Nuevo()
	for _, l := range lineas {
		w.Texto(l, "F1", 12)
	}
	return w.Bytes()
}

func TestImportPDFRecuperaElTexto(t *testing.T) {
	t.Parallel()
	datos := pdfConTexto(t, "Primera línea del contrato", "Segunda línea del contrato")

	res, err := Import("contrato.pdf", datos)
	kind, contenido := res.Kind, res.Content
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if kind != KindDocument {
		t.Errorf("kind = %q, quería document", kind)
	}
	if !strings.Contains(contenido, "Primera línea") {
		t.Errorf("no se recuperó el texto: %q", contenido)
	}
	if strings.Count(contenido, "<p ") != 2 {
		t.Errorf("el contenido no viene en párrafos: %q", contenido)
	}
}

func TestImportPDFDetectaPorFirmaAunqueLaExtensionMienta(t *testing.T) {
	t.Parallel()
	// Un PDF llamado «.txt» leído como texto plano volcaría su fuente binaria
	// dentro del documento, que es un destrozo silencioso.
	datos := pdfConTexto(t, "soy un pdf")

	res, err := Import("disfrazado.txt", datos)
	kind, contenido := res.Kind, res.Content
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if kind != KindDocument {
		t.Fatalf("kind = %q", kind)
	}
	if strings.Contains(contenido, "%PDF") || strings.Contains(contenido, "endobj") {
		t.Error("se coló la fuente del PDF en el documento: se leyó como texto plano")
	}
	if !strings.Contains(contenido, "soy un pdf") {
		t.Errorf("no se recuperó el texto: %q", contenido)
	}
}

func TestImportPDFEscapaElHTML(t *testing.T) {
	t.Parallel()
	// El texto del PDF acaba dentro de <p>: sin escapar, un documento con
	// «<script>» se convertiría en marcado dentro del editor.
	datos := pdfConTexto(t, "a < b & c > d")

	res, err := Import("x.pdf", datos)
	contenido := res.Content
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if strings.Contains(contenido, "a < b") {
		t.Errorf("el texto no se escapó: %q", contenido)
	}
	if !strings.Contains(contenido, "&lt;") || !strings.Contains(contenido, "&amp;") {
		t.Errorf("faltan las entidades escapadas: %q", contenido)
	}
}

func TestImportPDFSeparaLasPaginas(t *testing.T) {
	t.Parallel()
	w := pdfsimple.Nuevo()
	w.Texto("página uno", "F1", 12)
	w.NuevaPagina()
	w.Texto("página dos", "F1", 12)

	res, err := Import("dos.pdf", w.Bytes())
	contenido := res.Content
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	uno, dos := strings.Index(contenido, ">página uno</p>"), strings.Index(contenido, ">página dos</p>")
	if uno < 0 || dos < uno {
		t.Errorf("no van cada una en su párrafo y en su orden: %q", contenido)
	}
}

// Lo que da «Exportar a…» llega entero al documento: el título, la letra, la tabla y la imagen.
func TestImportPDFConservaElFormato(t *testing.T) {
	t.Parallel()
	contenido := "BT /F1 24 Tf 50 740 Td (Informe) Tj ET BT /F1 11 Tf 50 700 Td (Un parrafo que llena el renglon de lado a lado y que sigue) Tj 0 -13 Td (en el de debajo, con su final.) Tj ET " +
		"50 600 200 40 re S 50 620 m 250 620 l S 150 600 m 150 640 l S BT /F1 11 Tf 55 626 Td (Que) Tj 100 0 Td (Cuanto) Tj -100 -20 Td (Pan) Tj 100 0 Td (2) Tj ET " +
		"q 60 0 0 30 50 500 cm BI /W 2 /H 1 /CS /G /BPC 8 ID \x00\x80 EI Q"
	res, err := Import("informe.pdf", pdftest.Minimo(t, `<< /Size 6 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 420 800] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>`,
		"<< /Length " + strconv.Itoa(len(contenido)) + " >>\nstream\n" + contenido + "\nendstream",
		`<< /Type /Font /Subtype /Type1 /BaseFont /Times-Roman >>`,
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, quiero := range []string{`data-width="560"`, "<h1 ", ">Informe</h1>", "lado a lado y que sigue en el de debajo", "<table", "Cuanto", `<img src="data:image/png;base64,`, "Times New Roman"} {
		if !strings.Contains(res.Content, quiero) {
			t.Errorf("falta %s en\n%s", quiero, res.Content)
		}
	}
}

func TestImportPDFSinTextoLoDiceClaro(t *testing.T) {
	t.Parallel()
	// Un PDF escaneado no es un error del fichero: es que aún no sabemos leerlo,
	// y decirlo es mejor que devolver un documento vacío que parece un fallo.
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>`,
	}
	_, err := Import("escaneo.pdf", pdftest.Minimo(t, `<< /Size 4 /Root 1 0 R >>`, objs))
	if err == nil {
		t.Fatal("un PDF sin texto debería dar error explicativo")
	}
	if !strings.Contains(err.Error(), "OCR") {
		t.Errorf("el mensaje no orienta sobre por qué: %v", err)
	}
}

// Un formulario XFA dinámico trae una hoja de «espere» sin texto: lo que se
// importa son las páginas que genera su plantilla.
func TestImportPDFXFADinamicoTraeSusPaginas(t *testing.T) {
	t.Parallel()
	plantilla := `<template xmlns="http://www.xfa.org/schema/xfa-template/3.3/"><subform name="f" layout="tb">` +
		`<draw w="3in" h="0.5in"><value><text>Solicitud de alta</text></value></draw></subform></template>`
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /NeedsRendering true /AcroForm << /Fields [] /XFA [(template) 5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		"<< /Length " + strconv.Itoa(len(plantilla)) + " >>\nstream\n" + plantilla + "\nendstream",
	}
	res, err := Import("formulario.pdf", pdftest.Minimo(t, `<< /Size 6 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if !strings.Contains(res.Content, "Solicitud de alta") {
		t.Errorf("contenido = %q", res.Content)
	}
}

func TestImportPDFCifradoDaErrorDeFormato(t *testing.T) {
	t.Parallel()
	datos := pdftest.Minimo(t, `<< /Size 5 /Root 1 0 R /Encrypt 4 0 R >>`, nil)
	if _, err := Import("protegido.pdf", datos); err == nil {
		t.Error("un PDF cifrado debería fallar al importar")
	}
}

// --- Reconstrucción de párrafos ---------------------------------------------

// --- El círculo completo -----------------------------------------------------

func TestPDFaWordCierraElCirculo(t *testing.T) {
	t.Parallel()
	// En cuanto el PDF es un documento, se exporta como cualquiera.
	datos := pdfConTexto(t, "Contenido que viaja del PDF a Word")

	res, err := Import("origen.pdf", datos)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	estado := NewState()
	if _, err := estado.Apply(Op{
		Kind:    OpSet,
		Dot:     Dot{Actor: "test", Counter: 1},
		Key:     "content",
		Value:   []byte(`"` + strings.ReplaceAll(res.Content, `"`, `\"`) + `"`),
		Lamport: 1,
	}); err != nil {
		t.Fatalf("sembrar el contenido: %v", err)
	}

	salida, contentType, ext, err := Export(res.Kind, res.Title, estado, FormatOOXML)
	if err != nil {
		t.Fatalf("Export a DOCX: %v", err)
	}
	if ext != "docx" {
		t.Errorf("extensión = %q, quería docx", ext)
	}
	if !strings.Contains(contentType, "wordprocessingml") {
		t.Errorf("content-type = %q", contentType)
	}
	// Un .docx es un ZIP: si no empieza por PK, no se ha producido un documento.
	if len(salida) < 4 || string(salida[:2]) != "PK" {
		t.Fatal("la salida no es un paquete OOXML")
	}
}

// Un PDF largo no cabe con todos sus estilos: se abre entero sin ellos, como copia aparte y dicho.
func TestImportPDFLargoSeAbreSinSusEstilos(t *testing.T) {
	t.Parallel()
	objetos := append(make([]string, 0, 3+2*40), `<< /Type /Catalog /Pages 2 0 R >>`, "", `<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`)
	en := func(n int) string { // sin cifras: serían números de página
		return string([]byte{'a' + byte(n/26), 'a' + byte(n%26)})
	}
	var hojas strings.Builder
	for h := range 40 {
		var contenido strings.Builder
		for r := range 120 {
			fmt.Fprintf(&contenido, "BT /F1 3 Tf %d %d Td (Lo que dice el %s de %s.) Tj ET\n", 40+r%5*7, 780-r*6, en(r), en(h))
		}
		n := len(objetos) + 1
		fmt.Fprintf(&hojas, "%d 0 R ", n)
		objetos = append(objetos, fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>`, n+1),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", contenido.Len(), contenido.String()))
	}
	objetos[1] = `<< /Type /Pages /Count 40 /Kids [` + hojas.String() + `] >>`
	res, err := ImportLocalized("largo.pdf", pdftest.Minimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objetos)+1), objetos), false, "es")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated || !strings.HasPrefix(res.Content, "<blockquote><p><strong>Conversión parcial") || strings.Contains(res.Content, "font-family") {
		t.Errorf("no se dice o lleva estilos: %v, %.300s", res.Truncated, res.Content)
	}
	for _, quiero := range []string{"Lo que dice el aa de aa.", "Lo que dice el ep de bn."} {
		if !strings.Contains(res.Content, quiero) {
			t.Errorf("falta %q", quiero)
		}
	}
}

func TestSinEstilos(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{`<p style="margin:0">Hola</p>`, `<p>Hola</p>`},
		{`<p><span style="color:red">a <span lang="es" style="x:y">b</span></span> c</p>`, `<p>a <span lang="es">b</span> c</p>`},
		{`<h1 id="uno" style="font-size:9pt"><strong>T</strong><br></h1>`, `<h1 id="uno"><strong>T</strong><br></h1>`},
		{`<td colspan="2" style="width:3px">a &lt; b&nbsp;&amp;</td>`, `<td colspan="2">a &lt; b&nbsp;&amp;</td>`},
		{`<img src="data:image/png;base64,AA==" style="width:9px"><div data-doc-header style="top:0">c</div>`, `<img src="data:image/png;base64,AA==" style="width:9px"><div data-doc-header style="top:0">c</div>`},
		{`<a href="https://a.es/?b=1&amp;c=2" style="color:blue">d</a>`, `<a href="https://a.es/?b=1&amp;c=2">d</a>`},
	} {
		if hay := sinEstilos(c[0]); hay != c[1] {
			t.Errorf("%s queda\n%s y tenía que ser\n%s", c[0], hay, c[1])
		}
	}
}

func TestRecortarPDF(t *testing.T) {
	t.Parallel()
	ruido := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for i := range ruido.Pix {
		ruido.Pix[i] = byte(i*i>>3 ^ i*7)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, ruido); err != nil {
		t.Fatal(err)
	}
	foto := `<p style="margin:0"><img src="data:image/png;base64,` + base64.StdEncoding.EncodeToString(b.Bytes()) + `"></p>`
	parrafos := func(n int) string {
		return strings.Repeat(`<p style="font-family:Arial;margin-bottom:0">`+strings.Repeat("letra ", 100)+`</p>`, n) + `<p style="margin:0">Fin</p>`
	}
	for _, c := range []struct {
		nombre, content string
		imagenes, fin   bool
	}{
		{"cabe sin estilos", foto + parrafos(1380), true, true},
		{"cabe sin imagenes", strings.Repeat(foto, 40) + parrafos(1380), false, true},
		{"no cabe", foto + parrafos(1600), false, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			hay, recortado, err := recortarPDF(c.content, "es")
			if err != nil || !recortado || tamanoSembrado(hay) > MaxContenidoSembrado {
				t.Fatalf("%v, %v, %d", err, recortado, tamanoSembrado(hay))
			}
			if !strings.HasPrefix(hay, avisoRecortadoHTML("es")) || strings.Contains(hay, "style=") {
				t.Errorf("sin aviso o con estilos: %.300s", hay)
			}
			if strings.Contains(hay, "<img") != c.imagenes || strings.HasSuffix(hay, "<p>Fin</p>") != c.fin {
				t.Errorf("imágenes %v, entero %v", !c.imagenes, !c.fin)
			}
		})
	}
}

// fotoRuidosa es una imagen que apenas se deja comprimir.
func fotoRuidosa(t *testing.T) string {
	t.Helper()
	ruido := image.NewNRGBA(image.Rect(0, 0, 900, 900))
	azar := uint32(1)
	for i := range ruido.Pix {
		azar = azar*1664525 + 1013904223
		if ruido.Pix[i] = byte(azar >> 24); i%4 == 3 {
			ruido.Pix[i] = 255
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, ruido); err != nil {
		t.Fatal(err)
	}
	return `<img src="data:image/jpeg;base64,` + base64.StdEncoding.EncodeToString(b.Bytes()) + `">`
}

// Las imágenes se reducen lo justo: el primer paso con el que caben, y si no caben ni las letras,
// lo más que se puede.
func TestCaberReduceLoJusto(t *testing.T) {
	t.Parallel()
	foto := fotoRuidosa(t)
	lado := func(s string) int {
		t.Helper()
		datos, err := base64.StdEncoding.DecodeString(reDataURL.FindStringSubmatch(s)[2])
		if err != nil {
			t.Fatal(err)
		}
		img, ok := decodificarAcotada(datos)
		if !ok {
			t.Fatal("no se lee la imagen")
		}
		return img.Bounds().Dx()
	}
	for _, c := range []struct {
		letras, lado int
		cabe         bool
	}{{0, 900, true}, {MaxContenidoSembrado - 400_000, 675, true}, {MaxContenidoSembrado - 100_000, 380, true}, {MaxContenidoSembrado + 1, 64, false}} {
		hay, err := caberEnElDocumento(foto + strings.Repeat("a", c.letras))
		if (err == nil) != c.cabe || (tamanoSembrado(hay) <= MaxContenidoSembrado) != c.cabe {
			t.Fatalf("con %d letras: %v, %d", c.letras, err, tamanoSembrado(hay))
		}
		if l := lado(hay); l != c.lado {
			t.Errorf("con %d letras queda de %d y tenía que ser de %d", c.letras, l, c.lado)
		}
	}
}

// Lo que cabe con las imágenes más pequeñas se abre entero, y solo lo que no cabe ni así se recorta.
func TestCaberElPDF(t *testing.T) {
	t.Parallel()
	foto := fotoRuidosa(t)
	aviso := avisoRecortadoHTML("es")
	for _, c := range []struct {
		nombre, contenido    string
		recortado, conImagen bool
	}{
		{"cabe", foto + "<p>corto</p>", false, true},
		{"cabe con la imagen reducida", foto + "<p>" + strings.Repeat("a", MaxContenidoSembrado-300_000) + "</p>", false, true},
		{"cabe sin los estilos", foto + strings.Repeat(`<p style="margin-left:12.5pt;text-indent:3.75pt">a</p>`, MaxContenidoSembrado/50), true, true},
		{"cabe sin la imagen", foto + "<p>" + strings.Repeat("a", MaxContenidoSembrado-700) + "</p>", true, false},
		{"no cabe", foto + strings.Repeat("<p>"+strings.Repeat("a", 1000)+"</p>", MaxContenidoSembrado/900), true, false},
	} {
		hay, recortado, err := caberElPDF(c.contenido, "es")
		if err != nil || recortado != c.recortado || tamanoSembrado(hay) > MaxContenidoSembrado {
			t.Errorf("%s: recortado %v, %d, %v", c.nombre, recortado, tamanoSembrado(hay), err)
			continue
		}
		if strings.HasPrefix(hay, aviso) != c.recortado || strings.Contains(hay, "<img") != c.conImagen {
			t.Errorf("%s: aviso %v, imagen %v", c.nombre, strings.HasPrefix(hay, aviso), strings.Contains(hay, "<img"))
		}
	}
}
