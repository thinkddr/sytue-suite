// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"testing"
)

// Qué recursos ve un formulario, medido en PDFium: los suyos por categorías
// enteras, la que no declara la saca de la PÁGINA (no de quien lo pinta), y si
// no trae /Resources usa los de quien lo pinta. Una apariencia de anotación sin
// /Resources, o sin una categoría, también tira de la página. Aquí se buscaba
// cada nombre fuera, como Poppler, y form-xobjects-some-resources1 y 2 de qpdf
// pintaban imágenes que PDFium no pinta.
func TestRecursosDeFormularioComoPDFium(t *testing.T) {
	t.Parallel()
	const (
		negro    = "<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n\x00\nendstream"
		blanco   = "<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n\xff\nendstream"
		pintaImP = "q 40 0 0 40 5 30 cm /ImP Do Q"
	)
	form := func(res, contenido string) string {
		if res != "" {
			res = " /Resources " + res
		}
		return fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 100 100]%s /Length %d >>\nstream\n%s\nendstream",
			res, len(contenido), contenido)
	}
	// Objetos 5 (formulario A), 6 (formulario B), 7 (negro) y 8 (blanco). La
	// página declara /A, /B y /ImP (negro).
	pagina := `/Resources << /XObject << /A 5 0 R /B 6 0 R /ImP 7 0 R >> /ExtGState << /G0 << /ca 0.5 >> >> >>`
	pdf := func(contenido, a, b string, extra ...string) []byte {
		return pdfConContenido(t, contenido, pagina, append([]string{a, b, negro, blanco}, extra...)...)
	}
	for _, c := range []struct {
		nombre string
		pdf    []byte
		pinta  bool
	}{
		{"sin la categoría, la de la página", pdf("/A Do", form("<< /Font << >> >>", pintaImP), form("", "")), true},
		{"con la categoría, aunque le falte el nombre, no", pdf("/A Do", form("<< /XObject << /Otra 8 0 R >> >>", pintaImP), form("", "")), false},
		{"ni con la categoría vacía", pdf("/A Do", form("<< /XObject << >> >>", pintaImP), form("", "")), false},
		{"lo que declara manda", pdf("/A Do", form("<< /XObject << /ImP 8 0 R >> >>", pintaImP), form("", "")), false},
		{"sin /Resources, los de quien lo pinta", pdf("/A Do", form("", pintaImP), form("", "")), true},
		{
			"anidado: la categoría que falta es la de la página, no la del padre",
			pdf("/A Do", form("<< /XObject << /B 6 0 R /ImP 8 0 R >> >>", "/B Do"), form("<< /Font << >> >>", pintaImP)), true,
		},
		{
			"anidado sin /Resources: los del padre, sin buscar en la página",
			pdf("/A Do", form("<< /XObject << /B 6 0 R >> >>", "/B Do"), form("", pintaImP)), false,
		},
		{
			"también el estado gráfico",
			pdf("/A Do", form("<< /ExtGState << /Otro << >> >> >>", "/G0 gs 0 g 5 30 40 40 re f"), form("", "")), true,
		},
		{
			"apariencia sin /Resources: los de la página",
			pdfConContenido(t, "", pagina+` /Annots [10 0 R]`, form("", ""), form("", ""), negro, blanco,
				form("", pintaImP), `<< /Type /Annot /Subtype /Square /Rect [0 0 100 100] /AP << /N 9 0 R >> >>`), true,
		},
		{
			"apariencia sin la categoría: la de la página",
			pdfConContenido(t, "", pagina+` /Annots [10 0 R]`, form("", ""), form("", ""), negro, blanco,
				form("<< /Font << >> >>", pintaImP), `<< /Type /Annot /Subtype /Square /Rect [0 0 100 100] /AP << /N 9 0 R >> >>`), true,
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			d, err := LeerPDF(c.pdf)
			if err != nil {
				t.Fatal(err)
			}
			img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
			if err != nil {
				t.Fatal(err)
			}
			// Negro opaco si pinta /ImP o el relleno sin la transparencia de /G0;
			// blanco si no pinta nada o pinta la imagen blanca.
			p := img.RGBAAt(25, 50)
			if pinto := p.R < 30; pinto != c.pinta {
				t.Errorf("(25,50) = %v; pinta=%v", p, c.pinta)
			}
		})
	}
}
