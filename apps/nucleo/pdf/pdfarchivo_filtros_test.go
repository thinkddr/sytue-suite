// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"testing"

	"github.com/andybalholm/brotli"
)

// PDF/A no admite LZWDecode ni filtros fuera de la norma, como BrotliDecode (ISO 19005-2
// §6.1.7.2). Archivar los copiaba tal cual y declaraba PDF/A un fichero que no lo era.
// Ahora salen con FlateDecode, y lo que va detrás —el JPEG de una imagen— con sus
// mismos bytes y parámetros.
func TestArchivarRehaceLosFiltrosQuePDFANoAdmite(t *testing.T) {
	var foto bytes.Buffer
	if err := jpeg.Encode(&foto, image.NewGray(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	contenido := comprimirBrotli(t, []byte("q 50 0 0 50 0 0 cm /Im1 Do Q 0 0 10 10 re f"), brotli.DefaultCompression)
	imagen := comprimirBrotli(t, foto.Bytes(), brotli.DefaultCompression)
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Resources << /XObject << /Im1 5 0 R >> >> >>`,
		fmt.Sprintf("<< /Filter /BrotliDecode /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 4 /Height 4 /ColorSpace /DeviceGray /BitsPerComponent 8 "+
			"/Filter [/BrotliDecode /DCTDecode] /DecodeParms [null << /ColorTransform 0 >>] /Length %d >>\nstream\n%s\nendstream", len(imagen), imagen),
	}
	doc, err := LeerPDF(pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	out, err := PrepararArchivoPDF(doc, OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("BrotliDecode")) {
		t.Fatal("el archivo sigue llevando BrotliDecode")
	}
	d, err := LeerPDF(out)
	if err != nil {
		t.Fatal(err)
	}
	pag := d.paginas[0]
	recursos, _ := d.resolver(pag.dict["Resources"]).(pdfDict)
	xo, _ := d.resolver(recursos["XObject"]).(pdfDict)
	im, _ := d.resolver(xo["Im1"]).(*pdfStream)
	if im == nil {
		t.Fatal("la imagen no llegó al archivo")
	}
	jpg, terminal, err := d.datosDeFlujoHasta(im)
	if err != nil || terminal != "DCTDecode" || !bytes.Equal(jpg, foto.Bytes()) {
		t.Errorf("la imagen: terminal %q, mismos bytes %v, %v", terminal, bytes.Equal(jpg, foto.Bytes()), err)
	}
	if p := d.parmsDeFiltro(im, 1); p == nil || p["ColorTransform"] == nil {
		t.Errorf("los parámetros del DCT se perdieron: %v", d.resolver(im.Dict["DecodeParms"]))
	}
	if f := d.listaDeNombres(im.Dict["Filter"]); len(f) != 2 || f[0] != "FlateDecode" {
		t.Errorf("filtros de la imagen: %v", f)
	}

	// Lo que no se puede deshacer no se archiva: un filtro desconocido falla con su nombre.
	objs[3] = "<< /Filter /PlateDecode /Length 3 >>\nstream\nabc\nendstream"
	doc, err = LeerPDF(pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PrepararArchivoPDF(doc, OpcionesArchivo{}); err == nil {
		t.Error("un flujo con /PlateDecode se archivó como PDF/A")
	}
}
