// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package api

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

func pasoDePaginas(campos ...string) PDFCambio {
	c := PDFCambio{Op: "paginas", Campos: map[string]string{}}
	for i := 0; i < len(campos); i += 2 {
		c.Campos[campos[i]] = campos[i+1]
	}
	return c
}

func TestEncadenarPasaPorCadaPasoYCuentaPorDondeSigue(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "a.pdf", Datos: dosPaginas("Primera", "Segunda")}
	original := bytes.Clone(doc.Datos)
	e := PDFEncargo{Pasos: []PDFCambio{
		pasoDePaginas("op", "quitar-capas", "capas", "todas"), // no lleva ninguna: se sigue
		pasoDePaginas("op", "bates", "texto", "EXP-", "digitos", "3"),
		{Op: "tamano", Campos: map[string]string{"papel": "595.28,841.89", "contenido": "igual"}}, // ya miden eso
		{Op: "metadatos", Datos: map[string]string{"titulo": "Expediente"}},
	}}
	uno, err := pdf.Encadenar(t.Context(), doc, e)
	if err != nil {
		t.Fatal(err)
	}
	if texto := textoDe(t, uno.Datos); !strings.Contains(texto, "EXP-002") || uno.Hechos != 2 || uno.Numeros[1] != "3" {
		t.Fatal(texto, uno.Hechos, uno.Numeros)
	}
	if d, err := localpdf.LeerPDF(uno.Datos); err != nil || d.Huella().Titulo != "Expediente" {
		t.Fatal("el último paso parte de lo que dejó el anterior", err)
	}
	e.Numeros = uno.Numeros
	dos, err := pdf.Encadenar(t.Context(), doc, e)
	if err != nil {
		t.Fatal(err)
	}
	if texto := textoDe(t, dos.Datos); !strings.Contains(texto, "EXP-003") || !strings.Contains(texto, "EXP-004") || dos.Numeros[1] != "5" || uno.Numeros[1] != "3" {
		t.Fatal(texto, dos.Numeros, uno.Numeros)
	}
	if !bytes.Equal(doc.Datos, original) || e.Pasos[1].Campos["desde"] != "" {
		t.Fatal("ni el documento ni los pasos se tocan")
	}
	sinGuiones := PDFCambio{Op: "quitar-acciones", Datos: map[string][]string{"tipos": {"JavaScript"}}}
	e.Pasos = append(e.Pasos[:1], sinGuiones)
	if nada, err := pdf.Encadenar(t.Context(), doc, e); err != nil || nada.Hechos != 0 {
		t.Fatal("no había nada que hacer", nada.Hechos, err)
	}
}

func TestEncadenarCambiaElPapelYHaceLaCopiaParaImprenta(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "acta.pdf", Datos: dosPaginas("Primera", "Segunda")}
	r, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{
		{Op: "tamano", Campos: map[string]string{"papel": "612,792", "contenido": "ajustar"}},
		{Op: "imprenta", Campos: map[string]string{"condicion": "fogra47", "sangre": "0"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := localpdf.LeerPDF(r.Datos)
	if err != nil || r.Hechos != 2 || !bytes.Contains(r.Datos, []byte("GTS_PDFX")) || !bytes.Contains(r.Datos, []byte(">acta</rdf:li>")) {
		t.Fatal(err, r.Hechos)
	}
	p, err := d.Pagina(1)
	if err != nil {
		t.Fatal(err)
	}
	if ancho, alto := p.Caja[2]-p.Caja[0], p.Caja[3]-p.Caja[1]; math.Abs(ancho-612) > 0.01 || math.Abs(alto-792) > 0.01 {
		t.Errorf("la hoja mide %g×%g", ancho, alto)
	}
}

func TestEncadenarAcabaExportandolo(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "acta de mayo.PDF", Datos: dosPaginas("Primera", "Segunda")}
	exportar := PDFCambio{Op: "exportar", Datos: pdfoficina.Opciones{Formato: pdfoficina.HTML, Nombres: pdfoficina.Nombres{Documento: "otro"}}}
	bates := pasoDePaginas("op", "bates", "texto", "EXP-")
	r, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{bates, exportar}})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{"<title>acta de mayo</title>", "Segunda", "EXP-"} {
		if !strings.Contains(string(r.Datos), x) {
			t.Errorf("no lleva %q:\n%s", x, r.Datos)
		}
	}
	if r.Extension != "html" || exportar.Datos.(pdfoficina.Opciones).Nombres.Documento != "otro" {
		t.Errorf("sale un %q; el paso queda %+v", r.Extension, exportar.Datos)
	}
	if r, err = pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{bates}}); err != nil || r.Extension != "pdf" {
		t.Errorf("sin exportarlo sale un %q, %v", r.Extension, err)
	}
	// Varias imágenes salen en un ZIP; una, en su fichero.
	for paginas, quiero := range map[string]string{"": "zip PK\x03\x04", "2": "png \x89PNG"} {
		aImagen := PDFCambio{Op: "exportar", Campos: map[string]string{"paginas": paginas}, Datos: pdfoficina.Opciones{Formato: pdfoficina.PNG, PPP: 20}}
		if r, err = pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{bates, aImagen}}); err != nil || r.Extension+" "+string(r.Datos[:4]) != quiero {
			t.Errorf("las páginas %q en imágenes salen en un %q, %v", paginas, r.Extension, err)
		}
	}
	// Ya no es un PDF: nada que vaya detrás puede con ello.
	if _, err = pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{exportar, bates}}); err == nil {
		t.Error("numera lo exportado")
	}
}

func TestEncadenarLlevaLaContrasenaPuesta(t *testing.T) {
	pdf := motorLocal(t)
	doc := PDFFichero{Nombre: "a.pdf", Datos: dosPaginas("Primera", "Segunda")}
	proteger := PDFCambio{Op: "proteger", Campos: map[string]string{"usuario": "uno", "permisos": "imprimir"}}
	girar := pasoDePaginas("op", "rotar", "grados", "90")
	r, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Clave: "no hace falta", Pasos: []PDFCambio{proteger, girar}})
	if err != nil {
		t.Fatal(err)
	}
	doc.Datos = r.Datos
	quitar := PDFEncargo{Clave: "uno", Pasos: []PDFCambio{{Op: "sanear"}, {Op: "desproteger"}, girar}}
	if r, err = pdf.Encadenar(t.Context(), doc, quitar); err != nil || !strings.Contains(textoDe(t, r.Datos), "Primera") {
		t.Fatal(err)
	}
	quitar.Clave = "otra"
	if _, err = pdf.Encadenar(t.Context(), doc, quitar); !PDFPideClave(err) {
		t.Fatal(err)
	}
}

func TestEncadenarDiceQuePasoNoSeHaPodidoHacer(t *testing.T) {
	pdf := motorLocal(t)
	firmado, err := os.ReadFile(filepath.Join("..", "pdf", "testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	doc := PDFFichero{Nombre: "firmado.pdf", Datos: firmado}
	e := PDFEncargo{Pasos: []PDFCambio{{Op: "metadatos", Datos: localpdf.Metadatos{}}, {Op: "grises"}}} // sin nada escrito, no cambia nada
	_, err = pdf.Encadenar(t.Context(), doc, e)
	var cual *PDFPasoError
	if !errors.As(err, &cual) || cual.Paso != 1 || !errorCon(err, "pdf_invalidates_signatures") {
		t.Fatal(cual, err)
	}
	e.Firmados = true
	if r, err := pdf.Encadenar(t.Context(), doc, e); err != nil || r.Hechos != 1 {
		t.Fatal(r.Hechos, err)
	}
	if _, err := pdf.Encadenar(t.Context(), doc, PDFEncargo{Pasos: []PDFCambio{{Op: "no está"}}}); err == nil {
		t.Fatal("una operación que no existe")
	}
}

// Una hoja escaneada por las dos caras lleva las traseras en blanco: una tanda entera sin nada
// que leer no puede dejar sin reconocer las siguientes.
func TestEncadenarReconoceTodasLasTandas(t *testing.T) {
	pdf := motorLocal(t)
	hojas := make([]PDFFichero, 0, maxPaginasOCRLocal+2)
	for i := range maxPaginasOCRLocal + 2 {
		var foto bytes.Buffer
		hoja := image.NewRGBA(image.Rect(0, 0, 200, 150))
		draw.Draw(hoja, hoja.Bounds(), image.White, image.Point{}, draw.Src)
		if i > maxPaginasOCRLocal {
			draw.Draw(hoja, image.Rect(20, 20, 120, 60), image.Black, image.Point{}, draw.Src)
		}
		if err := png.Encode(&foto, hoja); err != nil {
			t.Fatal(err)
		}
		hojas = append(hojas, PDFFichero{Nombre: "hoja.png", Datos: foto.Bytes()})
	}
	escaneo, err := pdf.Motor(t.Context(), "/pdf/tools", map[string]string{"op": "imagenes-a-pdf"}, nil, hojas...)
	if err != nil {
		t.Fatal(err)
	}
	rec := &reconocedorFalso{}
	pdf.ConLocal(PDFLocal{Reconocedor: rec})
	e := PDFEncargo{Pasos: []PDFCambio{{Op: "reconocer-texto", Campos: map[string]string{"idiomas": "spa"}}}}
	r, err := pdf.Encadenar(t.Context(), PDFFichero{Nombre: "a.pdf", Datos: escaneo.Datos}, e)
	if err != nil || r.Hechos != 1 || rec.idiomas != "spa" || !strings.Contains(textoDe(t, r.Datos), "Escaneado") {
		t.Fatal(r.Hechos, rec, err)
	}
	// Reconocido ya, y con texto propio en todas: nada que hacer.
	con := PDFFichero{Nombre: "b.pdf", Datos: dosPaginas("Primera", "Segunda")}
	if r, err = pdf.Encadenar(t.Context(), con, e); err != nil || r.Hechos != 0 {
		t.Fatal(r.Hechos, err)
	}
}
