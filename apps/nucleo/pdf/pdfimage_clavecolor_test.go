// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"strconv"
	"testing"
)

// Una clave de color en /Mask vuelve transparentes los píxeles cuyas muestras
// caen en el rango: la mitad izquierda (120, 100, 50) deja ver el rojo de
// debajo y la derecha (10, 10, 10) se pinta.
func TestMascaraPorClaveDeColor(t *testing.T) {
	t.Parallel()
	muestras := string([]byte{120, 100, 50, 10, 10, 10})
	d, err := LeerPDF(pdfConContenido(t,
		"1 0 0 rg 0 0 100 100 re f q 100 0 0 100 0 0 cm /Im0 Do Q",
		`/Resources << /XObject << /Im0 5 0 R >> >>`,
		"<< /Type /XObject /Subtype /Image /Width 2 /Height 1 /ColorSpace /DeviceRGB /BitsPerComponent 8 "+
			"/Mask [100 180 60 255 0 255] /Length "+strconv.Itoa(len(muestras))+" >>\nstream\n"+muestras+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(20, 50); p.R < 240 || p.G > 15 {
		t.Errorf("el píxel dentro de la clave tapa el fondo: %v", p)
	}
	if p := img.RGBAAt(80, 50); p.R > 30 {
		t.Errorf("el píxel fuera de la clave no se pintó: %v", p)
	}
}

// Un JPEG que no puede servirse tal cual pasa por el camino de las muestras:
// con /Decode [1 0 1 0 1 0] un JPEG blanco sale negro, y con una clave de color
// que lo abarca, transparente.
func TestJPEGConDecodeOClaveDeColor(t *testing.T) {
	t.Parallel()
	blanco := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for i := range blanco.Pix {
		blanco.Pix[i] = 255
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, blanco, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	pintar := func(extra string) color.RGBA {
		t.Helper()
		d, err := LeerPDF(pdfConContenido(t,
			"0 0 1 rg 0 0 100 100 re f q 80 0 0 80 10 10 cm /Im0 Do Q",
			`/Resources << /XObject << /Im0 5 0 R >> >>`,
			"<< /Type /XObject /Subtype /Image /Width 16 /Height 16 /ColorSpace /DeviceRGB /BitsPerComponent 8 "+
				extra+" /Filter /DCTDecode /Length "+strconv.Itoa(buf.Len())+" >>\nstream\n"+buf.String()+"\nendstream"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		return img.RGBAAt(50, 50)
	}
	if p := pintar("/Decode [1 0 1 0 1 0]"); p.R > 15 || p.G > 15 || p.B > 15 {
		t.Errorf("con /Decode invertido: %v; quiero negro", p)
	}
	if p := pintar("/Mask [240 255 240 255 240 255]"); p.R > 15 || p.B < 240 {
		t.Errorf("con la clave de color: %v; quiero el azul de debajo", p)
	}
	if p := pintar(""); p.R < 240 || p.G < 240 || p.B < 240 {
		t.Errorf("sin nada: %v; quiero blanco", p)
	}
}
