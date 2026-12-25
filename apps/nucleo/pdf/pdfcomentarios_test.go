// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"
)

// revisado es un documento de dos páginas con un comentario de cada tipo que se sabe
// poner, una respuesta y un estado.
func revisado(t *testing.T) *PDFDoc {
	t.Helper()
	d := paginasDePrueba(t, 2)
	azul := [3]float64{0, 0, 1}
	verde := [3]float64{0, 0.5, 0}
	anots := []Anotacion{
		{Tipo: AnotNota, Rect: [4]float64{10, 170, 30, 190}, Texto: "revisar\nel precio", Autor: "Ana Ruiz"},
		{Tipo: AnotResaltado, Cuadros: [][4]float64{{40, 150, 120, 162}, {40, 136, 90, 148}}, Texto: "¿seguro? Ωμέγα", Autor: "Ana Ruiz", Opacidad: 0.5},
		{Tipo: AnotOndulado, Cuadros: [][4]float64{{40, 120, 120, 132}}, Color: azul},
		{Tipo: AnotTinta, Trazos: [][][2]float64{{{10, 10}, {20, 30}, {30, 10}}, {{40, 10}, {50, 20}}}, Color: azul, Grosor: 3},
		{Tipo: AnotFlecha, Puntos: [][2]float64{{60, 20}, {120, 60}}, Color: verde, Pagina: 1},
		{Tipo: AnotPoligono, Puntos: [][2]float64{{130, 20}, {160, 60}, {180, 20}}, ColorInterior: &azul, Pagina: 1},
		{Tipo: AnotElipse, Rect: [4]float64{130, 80, 180, 110}, ColorInterior: &verde, Pagina: 1},
		{Tipo: AnotTextoLibre, Rect: [4]float64{20, 80, 120, 110}, Texto: "Pagado el día 3", Color: azul, Tamano: 9, Pagina: 1},
		{Tipo: AnotSello, Rect: [4]float64{20, 120, 120, 150}, Etiqueta: "CONFORME", Color: verde, Pagina: 1},
	}
	out, err := AnadirAnotacionesPDF(d, anots)
	if err != nil {
		t.Fatal(err)
	}
	if out, err = ResponderAAnotacionPDF(reabrir(t, out), 0, "ya está bajado", "Luis"); err != nil {
		t.Fatal(err)
	}
	if out, err = MarcarComentarioPDF(reabrir(t, out), 0, "Accepted", "Luis"); err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

func paginasDePrueba(t *testing.T, n int) *PDFDoc {
	t.Helper()
	objs := make([]string, 0, 2+n)
	objs = append(objs, `<< /Type /Catalog /Pages 2 0 R >>`, "")
	kids := make([]string, 0, n)
	for i := range n {
		kids = append(kids, fmt.Sprintf("%d 0 R", i+3))
		objs = append(objs, `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>`)
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

func traer(t *testing.T, d *PDFDoc, datos []byte) (*PDFDoc, ComentariosImportados) {
	t.Helper()
	out, hecho, err := ImportarComentariosPDF(d, datos)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out), hecho
}

func pintada(t *testing.T, d *PDFDoc, pagina int) *image.RGBA {
	t.Helper()
	raw, err := d.RenderizarPaginaPNG(pagina, OpcionesRender{Escala: 2})
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(img.Bounds())
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			out.Set(x, y, img.At(x, y))
		}
	}
	return out
}

// Lo que se lleva en cualquiera de los dos formatos y se trae a otra copia dice lo mismo,
// con sus respuestas, sus estados y su sitio. Y en FDF se ve igual, al píxel: viaja también el dibujo.
func TestLosComentariosVanYVuelven(t *testing.T) {
	t.Parallel()
	d := revisado(t)
	quiero := d.AnotacionesDelDocumento()
	if len(quiero) != 10 || quiero[0].Estado != "Accepted" {
		t.Fatalf("de partida hay %+v", quiero)
	}
	for _, c := range []struct {
		formato  string
		exportar func(string) ([]byte, error)
	}{{"xfdf", d.ExportarComentariosXFDF}, {"fdf", d.ExportarComentariosFDF}} {
		datos, err := c.exportar("contrato.pdf")
		if err != nil {
			t.Fatal(err)
		}
		otro, hecho := traer(t, paginasDePrueba(t, 2), datos)
		if hecho != (ComentariosImportados{Nuevos: 10, Actualizados: 1}) {
			t.Errorf("%s: %+v", c.formato, hecho)
		}
		got := otro.AnotacionesDelDocumento()
		if len(got) != len(quiero) {
			t.Fatalf("%s: vuelven %d de %d", c.formato, len(got), len(quiero))
		}
		for i := range got {
			g, q := got[i], quiero[i]
			if g.Pagina != q.Pagina || g.Tipo != q.Tipo || g.Texto != q.Texto || g.Autor != q.Autor || g.Fecha != q.Fecha || g.Estado != q.Estado {
				t.Errorf("%s: vuelve %+v; era %+v", c.formato, g, q)
			}
			if (g.RespuestaA == nil) != (q.RespuestaA == nil) || g.RespuestaA != nil && *g.RespuestaA != *q.RespuestaA {
				t.Errorf("%s: %q responde a %v; respondía a %v", c.formato, g.Texto, g.RespuestaA, q.RespuestaA)
			}
			for k := range 4 {
				if d := g.Rect[k] - q.Rect[k]; d > 4 || d < -4 {
					t.Errorf("%s: %s %q va a %v; estaba en %v", c.formato, g.Tipo, g.Texto, g.Rect, q.Rect)
					break
				}
			}
		}
		if c.formato == "fdf" {
			for i := range 2 {
				if !bytes.Equal(pintada(t, d, i).Pix, pintada(t, otro, i).Pix) {
					t.Errorf("fdf: la página %d no se ve igual", i+1)
				}
			}
		}
		// Traer otra vez los mismos, a la copia o al original, no cambia nada.
		for _, a := range []*PDFDoc{otro, d} {
			out, hecho, err := ImportarComentariosPDF(a, datos)
			if err != nil || hecho != (ComentariosImportados{Iguales: 10}) || !bytes.Equal(out, a.buf) {
				t.Errorf("%s otra vez: %+v, %v", c.formato, hecho, err)
			}
		}
	}
}

// El sello viaja en XFDF con su dibujo: «CONFORME» no es ninguno de los de la norma.
func TestElSelloViajaConSuDibujoEnXFDF(t *testing.T) {
	t.Parallel()
	d := revisado(t)
	datos, err := d.ExportarComentariosXFDF("")
	if err != nil {
		t.Fatal(err)
	}
	otro, _ := traer(t, paginasDePrueba(t, 2), datos)
	if txt, _ := otro.TextoPlano(1); !strings.Contains(txt, "CONFORME") {
		t.Errorf("la página dice %q", txt)
	}
	a, b := pintada(t, d, 1), pintada(t, otro, 1)
	for y := 100; y < 160; y++ { // el sello, de 120 a 150 puntos desde abajo
		for x := 40; x < 240; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				t.Fatalf("el sello cambia en (%d, %d)", x, y)
			}
		}
	}
}

// xfdfDeAcrobat está escrito como lo escribe Acrobat 15: páginas desde 0, el texto en
// XHTML, atributos en su orden y las marcas de estado encadenadas.
const xfdfDeAcrobat = `<?xml version="1.0" encoding="UTF-8"?>
<xfdf xmlns="http://ns.adobe.com/xfdf/" xml:space="preserve"
><annots
><text color="#E52237" flags="hidden,print,nozoom,norotate" name="leido" inreplyto="decision-2" page="1" rect="100,82,118,100" state="Marked" statemodel="Marked" title="Eva"
><contents-richtext><body xmlns="http://www.w3.org/1999/xhtml"><p>Marked set by Eva</p></body></contents-richtext></text
><text color="#E52237" flags="hidden,print,nozoom,norotate" name="decision-2" inreplyto="decision-1" page="1" rect="100,82,118,100" state="Rejected" statemodel="Review" title="Eva"/><text
 color="#E52237" flags="hidden,print,nozoom,norotate" name="decision-1" inreplyto="cuadro" page="1" rect="100,82,118,100" state="Accepted" statemodel="Review" title="Eva"
/><text flags="hidden" name="suelta" page="1" rect="100,82,118,100" state="Accepted" statemodel="Review"
/><freetext width="0.000000" flags="print" intent="FreeTextTypewriter" date="D:20190531185038+03'00'" name="cuadro" page="1" rect="20,100,180,130" subject="Typewritten Text" title="Eva"
><contents-richtext
><body xmlns="http://www.w3.org/1999/xhtml" xmlns:xfa="http://www.xfa.org/schema/xfa-data/1.0/" xfa:APIVersion="Acrobat:15.6.0" style="font-size:12.0pt;color:#000000"
><p dir="ltr"><span style="font-size:20pt;color:#00C000">Conf</span><span>orme &amp; pagado</span></p
><p>ayer</p></body
></contents-richtext
><defaultappearance>16.25 TL /Cour 7 Tf</defaultappearance
></freetext
><highlight color="#FFFF00" flags="print" opacity="0.5" name="marca" page="0" coords="50,80,138,80,50,64,138,64" rect="46,63,142,81" title="Eva"
><popup flags="print,nozoom,norotate" open="no" page="0" rect="393,573,573,693"/></highlight
><polygon color="#E52237" name="nube" page="0" rect="20,20,60,60" style="cloudy" intensity="2" width="1.5" interior-color="#40AA55"><vertices>20,20;60,20;40,60</vertices></polygon
><line start="10,10" end="100,10" head="None" tail="OpenArrow" color="#0000FF" flags="print,locked" name="flecha" page="0" rect="5,5,105,15"/>
<link page="0" rect="0,0,10,10" name="enlace"><OnActivation><Action Trigger="U"><URI Name="https://example.org"/></Action></OnActivation></link
></annots><f href="a.pdf"/></xfdf>`

func TestImportarComentariosDeAcrobat(t *testing.T) {
	t.Parallel()
	d, hecho := traer(t, paginasDePrueba(t, 2), []byte(xfdfDeAcrobat))
	if hecho != (ComentariosImportados{Nuevos: 4, Actualizados: 3, Omitidos: 1}) {
		t.Errorf("%+v", hecho)
	}
	por := map[string]pdfDict{}
	for _, c := range d.comentariosQueViajan() {
		por[c.nombre] = c.dict
	}
	if len(por) != 7 || por["suelta"] != nil {
		t.Errorf("quedan %d comentarios; el estado de nadie no se trae", len(por))
	}
	leidas := d.AnotacionesDelDocumento()
	i := slices.IndexFunc(leidas, func(a AnotacionLeida) bool { return a.Tipo == "FreeText" })
	if i < 0 || leidas[i].Texto != "Conforme & pagado\nayer" || leidas[i].Autor != "Eva" {
		t.Fatalf("el cuadro dice %+v", leidas)
	}
	// La segunda decisión responde a la primera, y la señal de leído no es una decisión.
	if leidas[i].Estado != "Rejected" {
		t.Errorf("el estado es %q", leidas[i].Estado)
	}
	if por["flecha"]["F"] != int64(4|128) || fmt.Sprint(por["flecha"]["LE"]) != "[None OpenArrow]" || fmt.Sprint(por["flecha"]["L"]) != "[10 10 100 10]" {
		t.Errorf("la flecha: %v", por["flecha"])
	}
	if be, _ := por["nube"]["BE"].(pdfDict); be["S"] != pdfName("C") || comoReal(be["I"]) != 2 {
		t.Errorf("la nube: %v", por["nube"])
	}
	if comoReal(por["marca"]["CA"]) != 0.5 || len((&lienzo{d: d}).reales(por["marca"]["QuadPoints"])) != 8 {
		t.Errorf("la marca: %v", por["marca"])
	}
	// Todo lo que se ve trae dibujo, para que lo vea cualquier lector, y el texto sale
	// con el tamaño y el color de su formato, no con los del /DA.
	for nombre, ad := range por {
		if tiene := (&lienzo{d: d}).aparienciaNormal(ad) != nil; tiene != (ad["State"] == nil) {
			t.Errorf("%s: con dibujo, %t", nombre, tiene)
		}
	}
	verdes := 0
	img := pintada(t, d, 1)
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i] == 0 && img.Pix[i+1] == 0xC0 && img.Pix[i+2] == 0 {
			verdes++
		}
	}
	if verdes < 300 {
		t.Errorf("el texto de 20 puntos en verde solo pinta %d píxeles", verdes)
	}
}

// Un comentario que cambia se pone al día en su sitio, sin repetirse y sin perder lo que
// el fichero no dice.
func TestImportarPoneAlDiaElQueCambio(t *testing.T) {
	t.Parallel()
	d := revisado(t)
	datos, err := d.ExportarComentariosXFDF("")
	if err != nil {
		t.Fatal(err)
	}
	datos = bytes.Replace(datos, []byte("revisar\nel precio"), []byte("precio correcto"), 1)
	otro, hecho := traer(t, d, datos)
	if hecho != (ComentariosImportados{Actualizados: 1, Iguales: 9}) {
		t.Errorf("%+v", hecho)
	}
	got := otro.AnotacionesDelDocumento()
	if len(got) != 10 || got[0].Texto != "precio correcto" || got[0].Estado != "Accepted" {
		t.Errorf("queda %+v", got[0])
	}
	if i := slices.IndexFunc(got, func(a AnotacionLeida) bool { return a.Texto == "ya está bajado" }); i < 0 || got[i].RespuestaA == nil || *got[i].RespuestaA != 0 {
		t.Error("la respuesta ya no cuelga del comentario")
	}
	// Uno escrito sin nombre, por otro programa, se reconoce por lo que dice.
	sin := reabrir(t, pdfConContenido(t, "q Q", `/Annots [5 0 R << /Type /Annot /Subtype /Square /Rect [1 1 9 9] /Contents (dentro) >>]`,
		`<< /Type /Annot /Subtype /Text /Rect [10 10 28 28] /Contents (hola) /T (Eva) >>`))
	con := `<xfdf><annots><text page="0" name="n1" rect="10,10,28,28" title="Eva"><contents>hola</contents></text>` +
		`<square page="0" name="n2" rect="1,1,9,9" title="Eva"><contents>dentro</contents></square></annots></xfdf>`
	otro, hecho = traer(t, sin, []byte(con))
	if hecho != (ComentariosImportados{Nuevos: 1, Iguales: 1}) || len(otro.AnotacionesDelDocumento()) != 3 {
		t.Errorf("sin nombre: %+v", hecho)
	}
}

// Las firmas del documento siguen valiendo si admiten comentarios, y si no, se pregunta.
func TestImportarComentariosEnUnDocumentoFirmado(t *testing.T) {
	t.Parallel()
	leer := func(nombre string) *PDFDoc {
		raw, err := os.ReadFile("testdata/pdf/" + nombre)
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, raw)
	}
	nota := []byte(`<xfdf><annots><text page="0" name="n1" rect="10,10,28,28"><contents>hola</contents></text></annots></xfdf>`)
	texto := []byte(`<xfdf><annots><freetext page="0" name="n1" rect="10,10,128,28"><contents>1000 euros</contents></freetext></annots></xfdf>`)
	d := leer("certificacion-p3-con-comentario.pdf")
	out, _, err := ImportarComentariosPDF(d, nota)
	if err != nil || !bytes.HasPrefix(out, d.buf) {
		t.Fatalf("tras /P 3 una nota se anexa: %v", err)
	}
	antes, despues := d.VerificarFirmas(OpcionesVerificacion{}), reabrir(t, out).VerificarFirmas(OpcionesVerificacion{})
	if len(antes) == 0 || antes[0].Veredicto != despues[0].Veredicto || despues[0].Cambios.Alcance != AlcancePermitidos {
		t.Errorf("la firma, tras traer la nota: %+v", despues[0])
	}
	if _, _, err := ImportarComentariosPDF(d, texto); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("tras /P 3 un texto libre tapa: %v", err)
	}
	cambiada := bytes.Replace(nota, []byte("hola"), []byte("adiós"), 1)
	if _, _, err := ImportarComentariosPDF(reabrir(t, out), cambiada); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("cambiar un comentario ya firmado se pregunta: %v", err)
	}
	p1 := leer("certificacion-p1.pdf")
	if _, _, err := ImportarComentariosPDF(p1, nota); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("tras /P 1 se pregunta: %v", err)
	}
	p1.PermitirInvalidarFirmas()
	if _, _, err := ImportarComentariosPDF(p1, nota); err != nil {
		t.Errorf("con permiso: %v", err)
	}
}

// Un fichero ajeno solo trae comentarios: ni acciones, ni campos, ni ficheros de otro
// ordenador. Y uno roto o enorme se dice, sin gastar la memoria.
func TestImportarComentariosNoSeFia(t *testing.T) {
	t.Parallel()
	fdf := "%FDF-1.2\n1 0 obj\n<< /FDF << /Annots [2 0 R 3 0 R 4 0 R 5 0 R 6 0 R 7 0 R] >> >>\nendobj\n" +
		"2 0 obj\n<< /Type /Annot /Subtype /Text /Page 0 /Rect [1 1 9 9] /NM (uno) /Contents (a) /A << /S /JavaScript /JS (app.alert(1)) >> /AA << /E << /S /Launch >> >> >>\nendobj\n" +
		"3 0 obj\n<< /Type /Annot /Subtype /Text /Page 0 /Rect [1 1 9 9] /NM (dos) /IRT (uno) /Contents (b) >>\nendobj\n" +
		"4 0 obj\n<< /Type /Annot /Subtype /Widget /FT /Tx /Page 0 /Rect [1 1 9 9] >>\nendobj\n" +
		"5 0 obj\n<< /Type /Annot /Subtype /Link /Page 0 /Rect [1 1 9 9] /A << /S /URI /URI (https://example.org) >> >>\nendobj\n" +
		"6 0 obj\n<< /Type /Annot /Subtype /FileAttachment /Page 0 /Rect [1 1 9 9] /FS << /F (\\\\\\\\servidor\\\\nomina.xls) >> >>\nendobj\n" +
		"7 0 obj\n<< /Type /Annot /Subtype /Text /Page 9 /Rect [1 1 9 9] >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n"
	d, hecho := traer(t, paginasDePrueba(t, 2), []byte(fdf))
	if hecho != (ComentariosImportados{Nuevos: 2, Omitidos: 4}) {
		t.Errorf("%+v", hecho)
	}
	if bytes.Contains(d.buf, []byte("JavaScript")) || bytes.Contains(d.buf, []byte("Launch")) || bytes.Contains(d.buf, []byte("example.org")) {
		t.Error("se ha traído una acción")
	}
	if a := d.AnotacionesDelDocumento(); len(a) != 2 || a[1].RespuestaA == nil || *a[1].RespuestaA != 0 {
		t.Errorf("la respuesta por nombre no se une: %+v", a)
	}
	for nombre, malo := range map[string]string{
		"vacío":            "",
		"otra cosa":        "hola",
		"sin comentarios":  `<xfdf><fields><field name="a"><value>1</value></field></fields></xfdf>`,
		"xml que no acaba": `<xfdf><annots><text page="0"`,
		"muy hondo":        "<xfdf>" + strings.Repeat("<a>", 100_000),
		"FDF sin nada":     "%FDF-1.2\n1 0 obj\n<< /FDF << >> >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n",
		"demasiado grande": strings.Repeat(" ", maxBytesComentarios+1),
	} {
		if _, _, err := ImportarComentariosPDF(paginasDePrueba(t, 1), []byte(malo)); err == nil {
			t.Errorf("%s: no da error", nombre)
		}
	}
	if _, err := paginasDePrueba(t, 1).ExportarComentariosXFDF(""); err == nil {
		t.Error("un documento sin comentarios no tiene nada que llevar")
	}
}

// El adjunto de un clip viaja entero, y las páginas contadas desde 1, como las cuenta
// iText, van a su sitio.
func TestImportarUnAdjuntoYPaginasDesdeUno(t *testing.T) {
	t.Parallel()
	raw, err := AdjuntarFicheroEnPaginaPDF(paginasDePrueba(t, 2), "precios ñ.txt", []byte("pan 1,20"), "", AdjuntoEnPagina{Pagina: 1, X: 50, Y: 50})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, raw)
	for _, exportar := range []func(string) ([]byte, error){d.ExportarComentariosXFDF, d.ExportarComentariosFDF} {
		datos, err := exportar("")
		if err != nil {
			t.Fatal(err)
		}
		otro, _ := traer(t, paginasDePrueba(t, 2), datos)
		if got, err := otro.ExtraerAdjunto("precios ñ.txt", 0); err != nil || string(got) != "pan 1,20" {
			t.Errorf("el adjunto dice %q, %v", got, err)
		}
	}
	otro, hecho := traer(t, paginasDePrueba(t, 2), []byte(`<xfdf><annots><text page="1" rect="1,1,9,9"/><text page="2" rect="1,1,9,9"/></annots></xfdf>`))
	if a := otro.AnotacionesDelDocumento(); hecho.Nuevos != 2 || a[0].Pagina != 0 || a[1].Pagina != 1 {
		t.Errorf("%+v %+v", hecho, a)
	}
}

// Dos páginas iguales tienen comentarios con el mismo nombre, y son dos.
func TestComentariosConElMismoNombreEnDosPaginas(t *testing.T) {
	t.Parallel()
	x := `<xfdf><annots><text page="0" name="n" rect="1,1,9,9"><contents>a</contents></text><text page="1" name="n" rect="1,1,9,9"><contents>a</contents></text>` +
		`<text page="1" name="r" inreplyto="n" rect="1,1,9,9"><contents>b</contents></text><text page="1" name="n" rect="50,50,59,59"><contents>c</contents></text></annots></xfdf>`
	d, hecho := traer(t, paginasDePrueba(t, 2), []byte(x))
	a := d.AnotacionesDelDocumento()
	if hecho.Nuevos != 4 || len(a) != 4 || a[2].RespuestaA == nil || *a[2].RespuestaA != 1 {
		t.Errorf("%+v %+v", hecho, a)
	}
	datos, err := d.ExportarComentariosXFDF("")
	if err != nil {
		t.Fatal(err)
	}
	if _, hecho = traer(t, d, datos); hecho != (ComentariosImportados{Iguales: 4}) {
		t.Errorf("de vuelta: %+v", hecho)
	}
}

// Borrar un comentario se lleva su ventana y sus marcas de revisión, y lo que decía no
// se queda en el fichero aunque otra anotación apunte a él.
func TestBorrarUnComentarioSeLoLlevaTodo(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "q Q", `/Annots [5 0 R 6 0 R 7 0 R 8 0 R 9 0 R]`,
		`<< /Type /Annot /Subtype /Text /Rect [10 10 28 28] /Contents (secreto) /Popup 6 0 R >>`,
		`<< /Type /Annot /Subtype /Popup /Rect [10 10 28 28] /Parent 5 0 R >>`,
		`<< /Type /Annot /Subtype /Text /Rect [0 0 0 0] /IRT 5 0 R /State (Accepted) /StateModel (Review) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [0 0 0 0] /IRT 7 0 R /State (Rejected) /StateModel (Review) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [10 10 28 28] /IRT 5 0 R /Contents (respuesta) >>`))
	if a := d.AnotacionesDelDocumento(); len(a) != 2 || a[0].Estado != "Rejected" {
		t.Fatalf("de partida: %+v", a)
	}
	out, err := BorrarAnotacionesPDF(d, []int{0})
	if err != nil {
		t.Fatal(err)
	}
	limpio := reabrir(t, out)
	for num := 1; num <= limpio.maxObjeto(); num++ {
		if o := fmt.Sprint(limpio.resolver(pdfRef{Num: num})); strings.Contains(o, "secreto") {
			t.Errorf("el objeto %d sigue diciendo %s", num, o)
		}
	}
	anots := arrayResuelto(limpio, limpio.paginas[0].dict["Annots"])
	if a := limpio.AnotacionesDelDocumento(); len(anots) != 1 || len(a) != 1 || a[0].Texto != "respuesta" || a[0].RespuestaA != nil {
		t.Errorf("quedan %d anotaciones: %+v", len(anots), a)
	}
}

// tintaEn es la caja, en puntos, de lo pintado del color dado (o de cualquiera, si es nil).
func tintaEn(img *image.RGBA, color *[3]uint8) (caja [4]float64, hay bool) {
	alto := img.Rect.Dy()
	for y := range alto {
		for x := range img.Rect.Dx() {
			c := img.RGBAAt(x, y)
			if color == nil && (c.R > 200 && c.G > 200 && c.B > 200) || color != nil && (c.R != color[0] || c.G != color[1] || c.B != color[2]) {
				continue
			}
			p := [4]float64{float64(x) / 2, float64(alto-y-1) / 2, float64(x+1) / 2, float64(alto-y) / 2}
			if !hay {
				caja, hay = p, true
			}
			caja = unirCajas(caja, p)
		}
	}
	return caja, hay
}

// El texto libre que viene sin dibujo se dibuja como lo haría su lector.
func TestElTextoLibreAjenoSeDibuja(t *testing.T) {
	t.Parallel()
	const cuadro = `<freetext page="0" width="0" name="n" rect="20,100,120,130" `
	rojo := "<defaultappearance>1 0 0 rg /Helv 10 Tf</defaultappearance>"
	pinta := func(x string) (*PDFDoc, [4]float64) {
		t.Helper()
		d, _ := traer(t, paginasDePrueba(t, 1), []byte("<xfdf><annots>"+x+"</annots></xfdf>"))
		c, _ := tintaEn(pintada(t, d, 0), nil)
		return d, c
	}
	_, izquierda := pinta(cuadro + `><contents>Hola</contents>` + rojo + `</freetext>`)
	_, derecha := pinta(cuadro + `justification="right"><contents>Hola</contents>` + rojo + `</freetext>`)
	if izquierda[0] > 25 || derecha[2] < 115 || derecha[2] > 120 {
		t.Errorf("a la izquierda %.1f; a la derecha %.1f", izquierda, derecha)
	}
	// Uno que no cabe por poco se aprieta en su renglón; una palabra larguísima se parte.
	_, justo := pinta(cuadro + `><contents>Hola a todo el mundo !!</contents>` + rojo + `</freetext>`)
	_, haches := pinta(cuadro + `><contents>HHHHHHHHHHHHHH</contents>` + rojo + `</freetext>`)
	if justo[1] < 118 || haches[1] < 118 || haches[2] > 118.5 {
		t.Errorf("los que caben por poco ocupan %.1f y %.1f", justo, haches)
	}
	_, larga := pinta(cuadro + `><contents>https://example.org/una/direccion/larga</contents>` + rojo + `</freetext>`)
	if larga[2] > 120.5 || larga[1] > 112 {
		t.Errorf("la dirección ocupa %.1f; tenía que seguir en otro renglón", larga)
	}
	// Con línea de llamada: el cuadro es lo que deja /RD y la línea acaba en punta.
	d, caja := pinta(`<freetext page="0" name="n" rect="20,40,180,130" fringe="80,60,0,0" color="#00FFFF" callout="25,45,60,110,100,110" head="ClosedArrow" width="2"><contents>Aquí</contents>` + rojo + `</freetext>`)
	if ad := d.comentariosQueViajan()[0].dict; ad["LE"] != pdfName("ClosedArrow") {
		t.Errorf("la punta: %v", ad["LE"])
	}
	img := pintada(t, d, 0)
	if caja[0] > 30 || caja[1] > 50 {
		t.Errorf("la llamada no llega a lo que señala: %.1f", caja)
	}
	if c := img.RGBAAt(2*50, 2*(200-125)); c.R != 255 {
		t.Errorf("el cuadro ocupa también el sitio de la línea: %v", c)
	}
	// En una página girada se lee derecho.
	girada := reabrir(t, pdfMinimo(t, `<< /Size 4 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Rotate 90 >>`,
	}))
	for _, x := range []string{cuadro + `><contents>Hola</contents></freetext>`, `<stamp page="0" name="n" icon="Final" rect="20,100,120,130"/>`} {
		d, _ = traer(t, girada, []byte("<xfdf><annots>"+x+"</annots></xfdf>"))
		if ap := (&lienzo{d: d}).aparienciaNormal(d.comentariosQueViajan()[0].dict); ap == nil || ap.Dict["Matrix"] == nil {
			t.Errorf("%.30s: sale tumbado", x)
		}
	}
	// Lo que nuestra letra no sabe escribir no se dibuja con cuadros.
	d, _ = pinta(cuadro + `><contents>你好</contents>` + rojo + `</freetext>`)
	if (&lienzo{d: d}).aparienciaNormal(d.comentariosQueViajan()[0].dict) != nil {
		t.Error("un texto en chino se dibuja con la Liberation")
	}
}

// Al poner al día un comentario se queda lo que el fichero no dice: su sitio en /Annots si
// iba escrito dentro, su capa y el dibujo de un sello propio.
func TestPonerAlDiaConservaLoQueNoViaja(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "q Q", `/Annots [<< /Type /Annot /Subtype /Square /NM (a) /Rect [1 1 9 9] >> 5 0 R]`,
		`<< /Type /Annot /Subtype /Stamp /NM (b) /Name /Propio /Rect [20 20 60 40] /OC 7 0 R /AP << /N 6 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 40 20] /Length 21 >>\nstream\n1 0 0 rg 0 0 40 20 re f\nendstream",
		`<< /Type /OCG /Name (Sellos) >>`))
	otro, hecho := traer(t, d, []byte(`<xfdf><annots><square page="0" name="a" rect="1,1,19,19"/><stamp page="0" name="b" icon="Propio" title="Eva" rect="20,20,60,40"/></annots></xfdf>`))
	c := otro.comentariosQueViajan()
	if hecho != (ComentariosImportados{Actualizados: 2}) || len(c) != 2 {
		t.Fatalf("%+v, quedan %d", hecho, len(c))
	}
	if r := (&lienzo{d: otro}).reales(c[0].dict["Rect"]); r[2] != 19 {
		t.Errorf("el cuadrado escrito dentro de /Annots sigue en %v", r)
	}
	if (&lienzo{d: otro}).aparienciaNormal(c[1].dict) == nil || c[1].dict["OC"] == nil || otro.textoDe(c[1].dict["T"]) != "Eva" {
		t.Errorf("el sello: %v", c[1].dict)
	}
}

// La última decisión es la de fecha posterior, esté donde esté.
func TestElEstadoQueValeEsElUltimo(t *testing.T) {
	t.Parallel()
	marca := func(estado, fecha string) string {
		return `<< /Type /Annot /Subtype /Text /Rect [0 0 0 0] /IRT 5 0 R /State (` + estado + `) /StateModel (Review) /M (` + fecha + `) >>`
	}
	d := reabrir(t, pdfConContenido(t, "q Q", `/Annots [5 0 R 6 0 R 7 0 R]`, `<< /Type /Annot /Subtype /Text /Rect [10 10 28 28] >>`,
		marca("Completed", "D:20260302100000Z"), marca("Rejected", "D:20260301100000Z")))
	if a := d.AnotacionesDelDocumento(); len(a) != 1 || a[0].Estado != "Completed" {
		t.Errorf("%+v", a)
	}
}

// La marca de visto es de cada uno: no quita la decisión de nadie ni la marca de otro. Y un estado
// que no lo es no se cuenta.
func TestLaMarcaDeVisto(t *testing.T) {
	t.Parallel()
	d := docConAnotaciones(t, `<< /Type /Annot /Subtype /Text /Rect [10 10 30 30] /Contents (Uno) /M (D:20260302101500+02'00') >>`,
		`<< /Type /Annot /Subtype /Text /Rect [10 50 30 70] /Contents (Dos) /M (ayer) >>`)
	visto := func(quiero string) {
		t.Helper()
		a := d.AnotacionesDelDocumento()
		if hay := fmt.Sprintf("%d %s %v %s %v", len(a), a[0].Estado, a[0].VistoPor, a[1].Estado, a[1].VistoPor); hay != quiero {
			t.Errorf("%s; quería %s", hay, quiero)
		}
	}
	if a := d.AnotacionesDelDocumento(); a[0].Cuando != "2026-03-02T10:15:00+02:00" || a[1].Cuando != "" || a[1].Fecha != "ayer" {
		t.Errorf("fechas: %+v", a)
	}
	for _, paso := range []struct{ quien, estado, queda string }{
		{"Luis", "Marked", "2  [Luis]  []"},
		{"Ana", "Accepted", "2 Accepted [Luis]  []"},
		{"Ana", "Marked", "2 Accepted [Ana Luis]  []"},
		{"Luis", "Unmarked", "2 Accepted [Ana]  []"},
		{"Luis", "Marked", "2 Accepted [Ana Luis]  []"},
		{"Ana", "None", "2 None [Ana Luis]  []"},
	} {
		out, err := MarcarComentarioPDF(d, 0, paso.estado, paso.quien)
		if err != nil {
			t.Fatal(err)
		}
		d = reabrir(t, out)
		visto(paso.queda)
	}
	if n := bytes.Count(d.buf, []byte("/StateModel (Marked)")); n != 4 {
		t.Errorf("%d marcas de visto, quería 4", n)
	}
	d = reabrir(t, pdfConContenido(t, "q Q", `/Annots [5 0 R 6 0 R 7 0 R]`, `<< /Type /Annot /Subtype /Text /Rect [10 10 28 28] >>`,
		`<< /Type /Annot /Subtype /Text /Rect [0 0 0 0] /IRT 5 0 R /State (Quizas) /StateModel (Review) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [0 0 0 0] /T (Ana) /IRT 9 0 R /State (Marked) /StateModel (Marked) >>`))
	if a := d.AnotacionesDelDocumento(); len(a) != 1 || a[0].Estado != "" || a[0].VistoPor != nil {
		t.Errorf("un estado inventado, o de otro comentario: %+v", a)
	}
}

// Lo que un XFDF no puede llevar no lo rompe: un texto con formato mal escrito y un dibujo
// que se incluye a sí mismo. Y una apariencia «filtered» viene ya descomprimida.
func TestXFDFSiempreBienFormado(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "q Q", `/Annots [5 0 R 6 0 R]`,
		`<< /Type /Annot /Subtype /Text /NM (a) /Rect [1 1 9 9] /Contents (hola) /RC (<body><p xfa:x="1">hola</p></body>) >>`,
		`<< /Type /Annot /Subtype /Stamp /NM (b) /Rect [20 20 60 40] /AP << /N 7 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 40 20] /Resources << /XObject << /X 7 0 R >> >> /Length 3 >>\nstream\nq Q\nendstream"))
	datos, err := d.ExportarComentariosXFDF(`a"<&.pdf`)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(datos, []byte("xfa:")) || bytes.Contains(datos, []byte("<appearance>")) || !bytes.Contains(datos, []byte("<contents>hola</contents>")) {
		t.Errorf("sale %s", datos)
	}
	if _, hecho := traer(t, d, datos); hecho.Iguales != 2 {
		t.Errorf("de vuelta: %+v", hecho)
	}
	ap := `<DICT KEY="AP"><STREAM KEY="N"><ARRAY KEY="BBox"><INT VAL="0"/><INT VAL="0"/><FIXED VAL="40.0"/><INT VAL="20"/></ARRAY>` +
		`<NAME KEY="Filter" VAL="FlateDecode"/><NAME KEY="Subtype" VAL="Form"/><DATA MODE="FILTERED" ENCODING="ASCII">1 0 0 rg 0 0 40 20 re f</DATA></STREAM></DICT>`
	d, _ = traer(t, paginasDePrueba(t, 1), []byte(`<xfdf><annots><stamp page="0" rect="20,20,60,40"><appearance>`+
		base64.StdEncoding.EncodeToString([]byte(ap))+`</appearance></stamp></annots></xfdf>`))
	if c, hay := tintaEn(pintada(t, d, 0), &[3]uint8{255, 0, 0}); !hay || c != [4]float64{20, 20, 60, 40} {
		t.Errorf("el sello pinta %v", c)
	}
	if n := (&lienzo{d: d}).aparienciaNormal(d.comentariosQueViajan()[0].dict); n == nil || n.Dict["Filter"] != nil {
		t.Error("lo descomprimido sigue diciendo que va comprimido")
	}
}

// Una página de otra generación no se puede cambiar anexando: se escribe entera, sin
// preguntar por unas firmas que no hay.
func TestImportarEnUnaPaginaDeOtraGeneracion(t *testing.T) {
	t.Parallel()
	pdf := bytes.Replace(paginasDePrueba(t, 1).buf, []byte("3 0 obj"), []byte("3 2 obj"), 1)
	pdf = bytes.Replace(pdf, []byte("/Kids [3 0 R]"), []byte("/Kids [3 2 R]"), 1)
	i := bytes.LastIndex(pdf, []byte(" 00000 n"))
	pdf = append(append(slices.Clone(pdf[:i]), " 00002 n"...), pdf[i+8:]...)
	d := reabrir(t, pdf)
	if d.reparado || d.generacion(d.paginas[0].num) != 2 {
		t.Fatalf("la página no es de la generación 2: %v", d.generacion(d.paginas[0].num))
	}
	otro, hecho := traer(t, d, []byte(`<xfdf><annots><text page="0" rect="1,1,9,9"/></annots></xfdf>`))
	if hecho.Nuevos != 1 || len(otro.AnotacionesDelDocumento()) != 1 {
		t.Errorf("%+v", hecho)
	}
}
