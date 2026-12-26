// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

// Cada hoja es una sola imagen de su mismo tamaño, y se ve igual: girada, con su caja y a color.
func TestImprimirComoImagen(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90} {
		d := cuadros(t, giro)
		r := disponer(t, PagePrint, map[string]string{"imagen": "1"}, d)
		p, err := r.Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		if r.NumPaginas() != 1 || p.Ancho != 200 || p.Alto != 100 {
			t.Fatalf("%d hojas de %v×%v", r.NumPaginas(), p.Ancho, p.Alto)
		}
		quiero, sale := pintada(t, d, 0), pintada(t, r, 0)
		for y := 10; y < 200; y += 40 {
			for x := 10; x < 400; x += 40 {
				if a, b := quiero.RGBAAt(x, y), sale.RGBAAt(x, y); !cerca([3]uint8{a.R, a.G, a.B}, [3]uint8{b.R, b.G, b.B}) {
					t.Fatalf("con giro %d, en %d,%d: %v; quería %v", giro, x, y, b, a)
				}
			}
		}
		img := laImagenDe(t, r)
		if ancho, _ := img["Width"].(int64); ancho != 834 || img["ColorSpace"] != pdfName("DeviceRGB") { // 200 pt a 300 ppp
			t.Errorf("la imagen es %v", img)
		}
	}

	// Sin su texto, y en gris si no lleva color.
	d := reabrir(t, pdfConContenido(t, "BT /F1 30 Tf 10 50 Td (Hola) Tj ET", "/Resources << "+helveticaSuelta+" >>"))
	r := disponer(t, PagePrint, map[string]string{"imagen": "1"}, d)
	if txt, _ := r.TextoPlano(0); strings.TrimSpace(txt) != "" {
		t.Errorf("queda el texto: %q", txt)
	}
	if img := laImagenDe(t, r); img["ColorSpace"] != pdfName("DeviceGray") || img["Filter"] != pdfName("FlateDecode") {
		t.Errorf("la imagen es %v", img)
	}
	negro := func(d *PDFDoc) (suma float64) {
		img := pintada(t, d, 0)
		for i := 0; i < len(img.Pix); i += 4 {
			suma += 255 - float64(img.Pix[i])
		}
		return suma
	}
	if quiero, sale := negro(d), negro(r); quiero == 0 || math.Abs(sale/quiero-1) > 0.05 {
		t.Errorf("la tinta es %v; quería %v", sale, quiero)
	}

	// Un formulario XFA dinámico, con sus páginas y no con la de «espere».
	x := conPlantillaXFA(t, plantillaDeXFA(dibujoXFA("Solicitud de alta", "0.5in")), "")
	r = disponer(t, PagePrint, map[string]string{"imagen": "1"}, x)
	if quiero, sale := negro(x.Vista()), negro(r); r.NumPaginas() != x.Vista().NumPaginas() || quiero == 0 || math.Abs(sale/quiero-1) > 0.1 {
		t.Errorf("la tinta del XFA es %v en %d hojas; quería %v", sale, r.NumPaginas(), quiero)
	}

	// Las elegidas.
	if n := disponer(t, PagePrint, map[string]string{"imagen": "1", "paginas": "3,1"}, paginasDePrueba(t, 4)).NumPaginas(); n != 2 {
		t.Errorf("de cuatro páginas, dos elegidas, salen %d", n)
	}
}

func laImagenDe(t *testing.T, d *PDFDoc) pdfDict {
	t.Helper()
	recursos, _ := d.resolver(d.paginas[0].dict["Resources"]).(pdfDict)
	xs, _ := d.resolver(recursos["XObject"]).(pdfDict)
	st, ok := d.resolver(xs["Im0"]).(*pdfStream)
	if !ok || len(xs) != 1 {
		t.Fatalf("la página lleva %v", xs)
	}
	return st.Dict
}

// La que lleva una foto va en JPEG: sin él pesaría varias veces más.
func TestUnaHojaConFotoVaEnJPEG(t *testing.T) {
	t.Parallel()
	for _, enColor := range []bool{true, false} {
		img, r := image.NewRGBA(image.Rect(0, 0, 2000, 2000)), rand.New(rand.NewPCG(1, 2)) //nolint:gosec // el grano de la foto
		for y := range 2000 {
			for x := range 2000 {
				v := uint8(120 + 60*math.Sin(float64(x)/90) + 40*math.Cos(float64(y)/70) + float64(r.IntN(4))) //nolint:gosec // entre 20 y 225
				c := color.RGBA{v, v, v, 255}
				if enColor {
					c.B = 255 - v
				}
				img.SetRGBA(x, y, c)
			}
		}
		o := imagenDeHoja(img)
		dict, _ := o.valor.(pdfDict)
		quiere := pdfName("DeviceGray")
		if enColor {
			quiere = "DeviceRGB"
		}
		jpg, err := jpeg.DecodeConfig(bytes.NewReader(o.flujo))
		if dict["Filter"] != pdfName("DCTDecode") || dict["ColorSpace"] != quiere || err != nil {
			t.Fatalf("a color %v: %v (%v)", enColor, dict, err)
		}
		if gris := jpg.ColorModel == color.GrayModel; gris == enColor {
			t.Errorf("a color %v: en el JPEG va en gris %v", enColor, gris)
		}
	}
	// Si no ahorra la mitad, sin pérdida.
	ruido, r := image.NewRGBA(image.Rect(0, 0, 1500, 1500)), rand.New(rand.NewPCG(1, 2)) //nolint:gosec // solo ruido
	for i := 0; i < len(ruido.Pix); i += 4 {
		v := uint8(r.UintN(256)) //nolint:gosec // cabe
		copy(ruido.Pix[i:], []uint8{v, v, v, 255})
	}
	if dict, _ := imagenDeHoja(ruido).valor.(pdfDict); dict["Filter"] != pdfName("FlateDecode") {
		t.Errorf("lo que no se deja comprimir: %v", dict)
	}
}

// Si no caben todas a 300 por pulgada van a menos; y si ni así, se dice.
func TestDensidadDeLoQueSeImprimeComoImagen(t *testing.T) {
	t.Parallel()
	const a4 = 595.0 * 842
	for paginas, ppp := range map[float64]float64{1: 300, 120: 300, 200: 235.7, 490: 150.6, 520: 0} {
		densidad, err := densidadPara(paginas * a4)
		if (ppp == 0) != errors.Is(err, ErrImagenesDeMas) || math.Abs(densidad*72-ppp) > 0.1 {
			t.Errorf("%v páginas: %v por pulgada, %v; quería %v", paginas, densidad*72, err, ppp)
		}
	}
	d := paginaEnBlanco(t, "0 0 14400 14400", 0)
	if _, err := ComoImagenParaImprimirPDF(d, []int{0, 0}, ""); !errors.Is(err, ErrImagenesDeMas) {
		t.Errorf("dos carteles de cinco metros: %v", err)
	}
}

// Para el navegador, cada una como una sola imagen, sin el texto que se elige encima.
func TestDibujarPintada(t *testing.T) {
	t.Parallel()
	d := paginasDePrueba(t, 1)
	for pintada, quiere := range map[string]bool{"1": true, "": false} {
		r, err := RenderView(t.Context(), d, map[string]string{"pagina": "1", "escala": "2", "pintada": pintada})
		if err != nil {
			t.Fatal(err)
		}
		svg := string(r.Data)
		if got := strings.Contains(svg, `<image data-mapa="4"`) && !strings.Contains(svg, "<text"); got != quiere || !strings.HasSuffix(svg, "</svg>") {
			t.Errorf("con %q: %.200s", pintada, svg)
		}
	}
	if _, err := d.RenderizarPaginaSVG(7, OpcionesRender{Pintada: true}); err == nil {
		t.Error("una página que no hay no da error")
	}
}
