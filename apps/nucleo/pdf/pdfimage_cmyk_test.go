// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image/color"
	"strconv"
	"strings"
	"testing"
)

// jpegCMYKPlano escribe un JPEG de 8×8 en CMYK de un solo color, con la marca de
// Adobe sin transformación (los valores se guardan tal cual). Solo coeficientes
// DC: un bloque plano no necesita más, y así la tabla de Huffman cabe en una
// línea. El encoder de Go no escribe CMYK, y un fichero de muestra no se puede
// incrustar sin traer su licencia.
func jpegCMYKPlano(muestras [4]byte) []byte {
	var b bytes.Buffer
	seg := func(marca byte, datos ...byte) {
		b.Write([]byte{0xFF, marca, byte((len(datos) + 2) >> 8), byte(len(datos) + 2)})
		b.Write(datos)
	}
	b.Write([]byte{0xFF, 0xD8})
	seg(0xEE, 'A', 'd', 'o', 'b', 'e', 0, 100, 0, 0, 0, 0, 0)
	seg(0xDB, append([]byte{0}, bytes.Repeat([]byte{1}, 64)...)...)
	sof := []byte{8, 0, 8, 0, 8, 4}
	sos := []byte{4}
	for id := byte(1); id <= 4; id++ {
		sof = append(sof, id, 0x11, 0)
		sos = append(sos, id, 0)
	}
	seg(0xC0, sof...)
	// DC: las categorías 0 a 11, cada una con el código de 4 bits de su número.
	dc := append([]byte{0x00, 0, 0, 0, 12}, make([]byte, 12)...)
	dc = append(dc, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)
	seg(0xC4, dc...)
	// AC: solo el fin de bloque, con el código «0».
	seg(0xC4, append(append([]byte{0x10, 1}, make([]byte, 15)...), 0x00)...)
	seg(0xDA, append(sos, 0, 63, 0)...)

	var bits []bool
	poner := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, v>>i&1 == 1)
		}
	}
	for _, s := range muestras {
		dcv := 8 * (int(s) - 128) // un bloque plano: DC = 8·(s − 128) con cuantización 1
		cat, mag := 0, dcv
		if mag < 0 {
			mag = -mag
		}
		for mag>>cat != 0 {
			cat++
		}
		poner(cat, 4)
		if dcv < 0 {
			dcv += 1<<cat - 1
		}
		poner(dcv, cat)
		poner(0, 1) // fin de bloque
	}
	for len(bits)%8 != 0 {
		bits = append(bits, true)
	}
	for i := 0; i < len(bits); i += 8 {
		var v byte
		for j := range 8 {
			if bits[i+j] {
				v |= 0x80 >> j
			}
		}
		b.WriteByte(v)
		if v == 0xFF {
			b.WriteByte(0)
		}
	}
	b.Write([]byte{0xFF, 0xD9})
	return b.Bytes()
}

// Un JPEG CMYK en un PDF se lee con los valores tal cual, y /Decode es quien
// invierte: sin /Decode, (255, 0, 0, 0) es cian; con /Decode [1 0 1 0 1 0 1 0],
// lo es (0, 255, 255, 255). Antes se invertía siempre, como hace un visor de
// fotos al ver la marca de Adobe, y cmykjpeg.pdf de pdf.js salía en negativo.
func TestJPEGCMYKRespetaDecode(t *testing.T) {
	cian := color.RGBA{0, 174, 239, 255}
	casos := []struct {
		nombre   string
		muestras [4]byte
		decode   string
	}{
		{"sin /Decode", [4]byte{255, 0, 0, 0}, ""},
		{"invertido con /Decode", [4]byte{0, 255, 255, 255}, "/Decode [1 0 1 0 1 0 1 0]"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			jpg := jpegCMYKPlano(c.muestras)
			d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
				"/Resources << /XObject << /Im0 5 0 R >> >>",
				"<< /Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceCMYK "+
					"/BitsPerComponent 8 /Filter /DCTDecode "+c.decode+" /Length "+strconv.Itoa(len(jpg))+
					" >>\nstream\n"+string(jpg)+"\nendstream"))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(50, 50); !cercaRGBA(got, cian) {
				t.Errorf("PNG: %v, se esperaba el cian de imprenta %v", got, cian)
			}
			// En el SVG va como PNG: el navegador lo invertiría como un visor de fotos.
			svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(svg, "data:image/jpeg") || !strings.Contains(svg, "data:image/png") {
				t.Error("el JPEG CMYK no se pasó a PNG en el SVG")
			}
		})
	}
}
