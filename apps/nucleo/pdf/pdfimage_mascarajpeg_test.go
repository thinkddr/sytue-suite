// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/jpeg"
	"strconv"
	"testing"
)

// Una máscara suave en JPEG se aplica: la mitad izquierda (0) deja ver el papel y
// la derecha (255) pinta la imagen, que es negra. Sin leerla, la imagen entera
// salía negra, como en los planos de `22060_A1_01_Plans.pdf` de pdf.js.
func TestMascaraSuaveEnJPEG(t *testing.T) {
	gris := image.NewGray(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := 8; x < 16; x++ {
			gris.Pix[y*gris.Stride+x] = 255
		}
	}
	var mascara bytes.Buffer
	if err := jpeg.Encode(&mascara, gris, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	negro := string(make([]byte, 16*16*3))
	d, err := LeerPDF(pdfConContenido(t,
		"q 80 0 0 80 10 10 cm /Im0 Do Q",
		`/Resources << /XObject << /Im0 5 0 R >> >>`,
		"<< /Type /XObject /Subtype /Image /Width 16 /Height 16 /ColorSpace /DeviceRGB "+
			"/BitsPerComponent 8 /SMask 6 0 R /Length "+strconv.Itoa(len(negro))+" >>\nstream\n"+negro+"\nendstream",
		"<< /Type /XObject /Subtype /Image /Width 16 /Height 16 /ColorSpace /DeviceGray "+
			"/BitsPerComponent 8 /Filter /DCTDecode /Length "+strconv.Itoa(mascara.Len())+" >>\nstream\n"+
			mascara.String()+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(25, 50); p.R < 240 {
		t.Errorf("la mitad transparente salió pintada: %v", p)
	}
	if p := img.RGBAAt(75, 50); p.R > 15 {
		t.Errorf("la mitad opaca no se pintó: %v", p)
	}
}

// Un JPEG sin el marcador de fin, con metadatos de cámara detrás del barrido,
// se pinta: la biblioteca de Go lo da por roto y Poppler, Acrobat y los
// navegadores lo enseñan (issue12841_reduced.pdf de pdf.js salía en blanco).
func TestJPEGSinMarcadorDeFinSePinta(t *testing.T) {
	rojo := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for i := 0; i < len(rojo.Pix); i += 4 {
		rojo.Pix[i], rojo.Pix[i+3] = 255, 255
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, rojo, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	datos := append(bytes.TrimSuffix(buf.Bytes(), finJPEG), "SEFH\x00\x00\x00\x01SEFT"...)
	if _, err := jpeg.Decode(bytes.NewReader(datos)); err == nil {
		t.Fatal("la biblioteca ya lo lee: el test no prueba nada")
	}
	d, err := LeerPDF(pdfConContenido(t,
		"q 80 0 0 80 10 10 cm /Im0 Do Q",
		`/Resources << /XObject << /Im0 5 0 R >> >>`,
		"<< /Type /XObject /Subtype /Image /Width 16 /Height 16 /ColorSpace /DeviceRGB "+
			"/BitsPerComponent 8 /Filter /DCTDecode /Length "+strconv.Itoa(len(datos))+" >>\nstream\n"+
			string(datos)+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(50, 50); p.R < 230 || p.G > 30 || p.B > 30 {
		t.Errorf("la foto no se pintó: %v", p)
	}
	// Un barrido cortado por la mitad sigue sin leerse: eso no es un EOI perdido.
	if _, err := decodificarJPEG(buf.Bytes()[:buf.Len()/2]); err == nil {
		t.Error("un JPEG cortado por la mitad se da por bueno")
	}
}
