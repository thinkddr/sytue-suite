// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/jpeg"
	"strconv"
	"strings"
	"testing"
)

// Una imagen cuyo /ColorSpace es un nombre que no existe (`/XeviceGray`, de
// qpdf) no se lee como gris: va por el camino de la que no se puede
// decodificar, como en Poppler, PDFium y pdf.js. Con el nombre en los
// recursos, el mismo flujo se pinta.
func TestImagenConEspacioDeColorDesconocidoNoSePinta(t *testing.T) {
	t.Parallel()
	pintar := func(espacio, recursos string) [3]uint8 {
		t.Helper()
		d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
			`/Resources << /XObject << /Im0 5 0 R >> `+recursos+` >>`,
			"<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace "+espacio+
				" /BitsPerComponent 8 /Length 1 >>\nstream\n\x00\nendstream"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		p := img.RGBAAt(50, 50)
		return [3]uint8{p.R, p.G, p.B}
	}
	if p := pintar("/XeviceGray", ""); p[0] < 200 {
		t.Errorf("la imagen con /XeviceGray se pintó como gris: %v", p)
	}
	if p := pintar("/CS0", "/ColorSpace << /CS0 /DeviceGray >>"); p != [3]uint8{0, 0, 0} {
		t.Errorf("la imagen con el espacio en los recursos no se pintó: %v", p)
	}
}

// Las muestras que el flujo no trae cuentan como cero, como en PDFium: pasan
// por /Decode y por el espacio de color igual que una muestra 0 de verdad.
// Negro en gris, blanco con /Decode [1 0], el primer color de una paleta, y
// negro en CMYK, donde cuatro ceros serían blanco. Antes salían en blanco, que
// es lo que hace Poppler; medido con PDFium, nueve páginas de los
// png-filters-*.pdf de qpdf pasaron de graves a iguales.
func TestMuestrasQueFaltanCuentanComoCero(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		nombre, dict, datos string
		arriba, abajo       [3]uint8
	}{
		{
			"gris de un bit", "/Width 8 /Height 4 /ColorSpace /DeviceGray /BitsPerComponent 1",
			"\xff\xff",
			[3]uint8{255, 255, 255},
			[3]uint8{0, 0, 0},
		},
		{
			"gris invertido", "/Width 8 /Height 4 /ColorSpace /DeviceGray /BitsPerComponent 1 /Decode [1 0]",
			"\xff\xff",
			[3]uint8{0, 0, 0},
			[3]uint8{255, 255, 255},
		},
		{
			"paleta", "/Width 1 /Height 2 /ColorSpace [/Indexed /DeviceRGB 1 <FF0000 00FF00>] /BitsPerComponent 8",
			"\x01",
			[3]uint8{0, 255, 0},
			[3]uint8{255, 0, 0},
		},
		{
			"CMYK", "/Width 1 /Height 2 /ColorSpace /DeviceCMYK /BitsPerComponent 8",
			"\x00\x00\x00\x00",
			[3]uint8{255, 255, 255},
			[3]uint8{0, 0, 0},
		},
	} {
		datos := tc.datos
		d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
			`/Resources << /XObject << /Im0 5 0 R >> >>`,
			"<< /Type /XObject /Subtype /Image "+tc.dict+" /Length "+strconv.Itoa(len(datos))+
				" >>\nstream\n"+datos+"\nendstream"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			y      int
			quiero [3]uint8
		}{{20, tc.arriba}, {80, tc.abajo}} {
			p := img.RGBAAt(50, c.y)
			if got := [3]uint8{p.R, p.G, p.B}; !rgbCercanos(got, c.quiero) {
				t.Errorf("%s: en y=%d sale %v, no %v", tc.nombre, c.y, got, c.quiero)
			}
		}
	}
}

func rgbCercanos(a, b [3]uint8) bool {
	for i := range a {
		if d := int(a[i]) - int(b[i]); d < -3 || d > 3 {
			return false
		}
	}
	return true
}

// Un Flate dañado a mitad deja lo que salió antes del daño, como en PDFium:
// la mitad de arriba de la imagen y el resto en negro. Antes la imagen entera
// iba al recuadro de lo ilegible (damaged-inline-image.pdf de qpdf).
func TestFlateDanadoAMitadPintaLoQueSalio(t *testing.T) {
	t.Parallel()
	// Un bloque sin comprimir con cuatro filas de gris medio y detrás un
	// bloque de tipo 3, que no existe.
	filas := bytes.Repeat([]byte{128}, 32)
	flujo := append([]byte{0x78, 0x01, 0x00, 32, 0, 0xff - 32, 0xff}, filas...)
	flujo = append(flujo, 0x07, 0, 0, 0)
	d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
		`/Resources << /XObject << /Im0 5 0 R >> >>`,
		"<< /Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceGray"+
			" /BitsPerComponent 8 /Filter /FlateDecode /Length "+strconv.Itoa(len(flujo))+
			" >>\nstream\n"+string(flujo)+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p := img.RGBAAt(50, 20); p.R < 120 || p.R > 136 {
		t.Errorf("las filas que salieron no se pintan: %v", p)
	}
	if p := img.RGBAAt(50, 80); p.R > 10 {
		t.Errorf("lo que falta no sale negro: %v", p)
	}
}

// Una imagen en línea JPEG en un contenido con fin de línea CRLF: tras `ID\r\n`
// la norma pide un solo byte de separación y el `\n` queda delante del SOI.
// Poppler lo salta; sin saltarlo, ni el navegador ni image/jpeg la leían y la
// página de bug1065245.pdf salía en blanco.
func TestJPEGEnLineaTrasCRLF(t *testing.T) {
	t.Parallel()
	rojo := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := 0; i < len(rojo.Pix); i += 4 {
		rojo.Pix[i], rojo.Pix[i+3] = 255, 255
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, rojo, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	contenido := "q\r\n100 0 0 100 0 0 cm\r\nBI\r\n/W 8\r\n/H 8\r\n/CS /RGB\r\n/BPC 8\r\n/F [/DCT]\r\nID\r\n" +
		buf.String() + "\r\nEI\r\nQ\r\n"
	d, err := LeerPDF(pdfConContenido(t, contenido, ""))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	cercaDe(t, img, 50, 50, 254, 0, 0, "la imagen en línea tras ID\\r\\n")
}

// Un JPEG que image/jpeg no lee se sirve tal cual al SVG, por si el navegador
// sí; en el PNG sale el recuadro gris de lo ilegible, no un hueco en blanco.
func TestJPEGIlegibleDejaElRecuadroEnPNG(t *testing.T) {
	t.Parallel()
	roto := "\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00\xff\xd9"
	d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
		`/Resources << /XObject << /Im0 5 0 R >> >>`,
		"<< /Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceRGB /BitsPerComponent 8"+
			" /Filter /DCTDecode /Length "+strconv.Itoa(len(roto))+" >>\nstream\n"+roto+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	cercaDe(t, img, 50, 50, 0xe5, 0xe5, 0xe5, "el JPEG ilegible")
}

// Un JPEG válido cuyo tamaño no coincide con lo que dice el diccionario del PDF
// no se pinta (queda blanco, como en PDFium en bug_603518), en vez de sacar el
// recuadro gris de lo ilegible. Si el tamaño sí coincide pero /ColorSpace dice
// otro número de componentes, sigue pintándose con los propios colores del JPEG.
func TestJPEGTamanoQueNoCuadraDejaBlanco(t *testing.T) {
	t.Parallel()
	rojo := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := 0; i < len(rojo.Pix); i += 4 {
		rojo.Pix[i], rojo.Pix[i+3] = 255, 255
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, rojo, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	jpg := buf.String()
	for _, c := range []struct{ nombre, dict string }{
		{"tamaño mayor que el JPEG", "/Width 32 /Height 32 /ColorSpace /DeviceRGB"},
		{"alto mayor que el JPEG", "/Width 8 /Height 20 /ColorSpace /DeviceRGB"},
		{"ancho mayor que el JPEG", "/Width 20 /Height 8 /ColorSpace /DeviceRGB"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
				`/Resources << /XObject << /Im0 5 0 R >> >>`,
				"<< /Type /XObject /Subtype /Image "+c.dict+" /BitsPerComponent 8"+
					" /Filter /DCTDecode /Length "+strconv.Itoa(len(jpg))+" >>\nstream\n"+jpg+"\nendstream"))
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			cercaDe(t, img, 50, 50, 255, 255, 255, c.nombre)
			svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(svg, "#e5e5e5") || strings.Contains(svg, "<image") {
				t.Errorf("%s: el SVG no debía pintar ni recuadro gris ni imagen", c.nombre)
			}
		})
	}
	t.Run("mismo tamaño con /ColorSpace distinto se pinta", func(t *testing.T) {
		t.Parallel()
		d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
			`/Resources << /XObject << /Im0 5 0 R >> >>`,
			"<< /Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceGray /BitsPerComponent 8"+
				" /Filter /DCTDecode /Length "+strconv.Itoa(len(jpg))+" >>\nstream\n"+jpg+"\nendstream"))
		if err != nil {
			t.Fatal(err)
		}
		img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		cercaDe(t, img, 50, 50, 254, 0, 0, "JPEG RGB declarado como DeviceGray")
	})
}
