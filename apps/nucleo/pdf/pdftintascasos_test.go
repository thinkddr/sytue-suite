// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
)

func imagenLisa(w, h int, c color.RGBA) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for q := 0; q < len(m.Pix); q += 4 {
		m.Pix[q], m.Pix[q+1], m.Pix[q+2], m.Pix[q+3] = c.R, c.G, c.B, c.A
	}
	return m
}

// Las imágenes van a sus planchas, digan lo que digan y vengan como vengan.
func TestSepararImagenes(t *testing.T) {
	const deCMYK = "/Type /XObject /Subtype /Image /Width 8 /Height 8 /BitsPerComponent 8 /Filter /DCTDecode /ColorSpace "
	enCMYK := string(jpegCMYKPlano([4]byte{255, 204, 102, 0}))
	enGris := jpegDe(t, enGris(imagenLisa(8, 8, color.RGBA{A: 255, R: 128, G: 128, B: 128})), 100)
	enRojo := jpegDe(t, imagenLisa(8, 8, color.RGBA{A: 255, R: 255}), 100)
	const suelta = "/Type /XObject /Subtype /Image /Width 1 /Height 1 /BitsPerComponent 8 /ColorSpace "
	for _, c := range []struct{ dict, datos, espera string }{
		{deCMYK + "/DeviceCMYK", enCMYK, "Cyan 100 Magenta 80 Yellow 40"},
		{deCMYK + "/DeviceCMYK /Decode [1 0 1 0 1 0 1 0]", enCMYK, "Magenta 20 Yellow 60 Black 100"},
		{deCMYK + "/DeviceGray", enGris, "Black 50"},
		// El JPEG es gris y el PDF dice que no: se ve en gris.
		{deCMYK + "/DeviceRGB", enGris, "Black 50"},
		{deCMYK + "/DeviceGray", enRojo, "Magenta 96 Yellow 99 Black 1"},
		{deCMYK + "/DeviceRGB", enRojo, "Magenta 96 Yellow 99 Black 1"},
		{suelta + "/DeviceRGB", "\xff\xff\xff", ""},
		{suelta + "/DeviceRGB", "\xff\x00\x00", "Magenta 96 Yellow 99"},
		{suelta + "/DeviceCMYK", "\x33\x66\x99\xcc", "Cyan 20 Magenta 40 Yellow 60 Black 80"},
		{suelta + "[/Indexed /DeviceCMYK 1 <00000000336699CC>]", "\x01", "Cyan 20 Magenta 40 Yellow 60 Black 80"},
		{suelta + "[/Indexed [/Separation /Laca /DeviceCMYK << /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [1 0 0 0] /N 1 >>] 1 <0099>]", "\x01", "Laca 60"},
		{suelta + "[/Indexed /DeviceCMYK 1 <00000000336699CC>] /Decode [1 0]", "\x00", "Cyan 20 Magenta 40 Yellow 60 Black 80"},
		// Más allá de la paleta, el negro.
		{suelta + "[/Indexed /DeviceCMYK 1 <00000000>]", "\x01", "Black 100"},
		{suelta + "/DeviceGray /SMask 6 0 R", "\x00", "Black 50"},
		// Lo que no se puede leer se avisa en gris claro, no con las otras tintas.
		{deCMYK + "/DeviceRGB", "nada", "Black 10"},
	} {
		p := separada(t, "q 200 0 0 200 0 0 cm /Im Do Q", "/XObject << /Im 5 0 R >>", OpcionesDeTintas{},
			flujoPDF(c.dict, []byte(c.datos)), flujoPDF(suelta+"/DeviceGray", []byte{128}))
		if hay := p.enTanto(100, 100); hay != c.espera {
			t.Errorf("%s\n hay %q\n y no %q", c.dict, hay, c.espera)
		}
	}
}

func TestSepararDegradadosYMosaicos(t *testing.T) {
	const (
		aLaca  = "[/Separation /Laca /DeviceCMYK << /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [1 0 0 0] /N 1 >>]"
		rampa  = "<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"
		de     = "<< /ShadingType 2 /Coords [0 0 200 0] /ColorSpace " + aLaca + " /Function " + rampa + " >>"
		enCMYK = "<< /ShadingType 2 /Coords [0 0 200 0] /ColorSpace /DeviceCMYK /Function << /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0.5] /C1 [0 0 0 0.5] /N 1 >> >>"
	)
	recursos := "/Shading << /De " + de + " /Cuatro " + enCMYK + " >> /Pattern << /De << /PatternType 2 /Shading " + de + " >> /Suyos 5 0 R /DeOtro 6 0 R >>" +
		" "
	mosaico := func(tipo int, contenido string) string {
		return flujoPDF(fmt.Sprintf("/PatternType 1 /PaintType %d /TilingType 1 /BBox [0 0 50 50] /XStep 50 /YStep 50 /Resources << /ExtGState << /Si << /OP true /OPM 1 >> >> >>", tipo), []byte(contenido))
	}
	extra := []string{mosaico(1, "0 1 0 0 k 0 0 50 50 re f /Si gs 0 0 0.5 0 k 0 0 50 50 re f"), mosaico(2, "0 0 50 50 re f")}
	for contenido, espera := range map[string]string{
		fondoCian + "/De sh":                              "Laca 50",
		fondoCian + "/Si gs /De sh":                       "Cyan 100 Laca 50",
		fondoCian + "/Si1 gs /Cuatro sh":                  "Black 50", // /OPM no vale para un degradado
		fondoOro + "/Si gs /Cuatro sh":                    "Black 50 Oro 100",
		fondoCian + "/Si gs /Pattern cs /De scn" + encima: "Cyan 100 Laca 50",
		fondoCian + "/Pattern cs /De scn" + encima:        "Laca 50",
		fondoCian + "/Pattern cs /Suyos scn" + encima:     "Magenta 100 Yellow 50",
		// Un mosaico con sus colores decide él, aunque quien lo usa sobreimprima.
		fondoCian + "/Si gs /Pattern cs /Suyos scn" + encima:                      "Magenta 100 Yellow 50",
		fondoCian + "/PatOro cs 0.4 /DeOtro scn" + encima:                         "Oro 40",
		fondoCian + "/Si gs /PatOro cs 0.4 /DeOtro scn" + encima:                  "Cyan 100 Oro 40",
		fondoCian + "/Si1 gs /PatCMYK cs 0 0 0.4 0 /DeOtro scn" + encima:          "Cyan 100 Yellow 40",
		fondoCian + "/Si gs /PatCMYK cs 0 0 0.4 0 /DeOtro scn" + encima:           "Yellow 40",
		fondoCian + "/Si gs /PatOro CS 0.4 /DeOtro SCN 120 w 0 100 m 200 100 l S": "Cyan 100 Oro 40",
	} {
		p := separada(t, contenido, recursos, OpcionesDeTintas{}, extra...)
		if hay := p.enTanto(100, 100); hay != espera {
			t.Errorf("%s\n hay %q\n y no %q", contenido, hay, espera)
		}
	}
}

// La luminosidad de una máscara es la del color que se ve: con las planchas, un gris del 50 %
// no taparía lo mismo en la del cian que en la del negro.
func TestSepararConMascaraSuave(t *testing.T) {
	grupo := func(contenido string) string {
		return flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 200 200] /Group << /S /Transparency /CS /DeviceGray >>", []byte(contenido))
	}
	const conMascara = "/ConMascara gs 0.6 0.4 0.2 0.8 k 0 0 200 200 re f"
	const recursos = "/ExtGState << /ConMascara << /SMask << /S /Luminosity /G 5 0 R >> >> >>"
	b := pdfDe200(t, conMascara, recursos, "", grupo("0.5 g 0 0 100 200 re f 1 0 0 rg 100 0 100 200 re f"))
	d, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	p, err := SepararTintasPDF(d, 0, OpcionesDeTintas{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if izda, dcha := p.enTanto(50, 100), p.enTanto(150, 100); izda != "Cyan 30 Magenta 20 Yellow 10 Black 40" || dcha != "Cyan 18 Magenta 12 Yellow 6 Black 24" {
		t.Error(izda, "|", dcha)
	}
}

// Cada plancha tiene su curva, y las directas ninguna.
func TestSepararConTransferencia(t *testing.T) {
	const a, nada = "<< /FunctionType 2 /Domain [0 1] /C0 [%g] /C1 [1] /N 1 >>", "/Identity"
	b := pdfDe200(t, "/Curvas gs 1 1 1 1 k 0 0 200 200 re f /Si gs /Oro cs 1 sc 0 0 200 200 re f",
		"/ColorSpace << /Oro [/Separation /Oro /DeviceCMYK << /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [0 0 1 0] /N 1 >>] >> /ExtGState << /Si << /OP true >> /Curvas << /TR ["+
			fmt.Sprintf(a, 0.1)+nada+fmt.Sprintf(a, 0.3)+fmt.Sprintf(a, 0.4)+"] >> >>", "")
	d, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	p, err := SepararTintasPDF(d, 0, OpcionesDeTintas{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if hay := p.enTanto(100, 100); hay != "Cyan 90 Magenta 100 Yellow 70 Black 60 Oro 100" {
		t.Error(hay)
	}
}

func TestSepararLetras(t *testing.T) {
	const letras = "BT /F1 200 Tf %d Tr 30 30 Td (A) Tj ET"
	fuente := "/Font << /F1 << /Type /Font /Subtype /Type3 /FontBBox [0 0 1000 1000] /FontMatrix [0.001 0 0 0.001 0 0] /FirstChar 65 /LastChar 65 /Widths [700]" +
		" /Encoding << /Differences [65 /A] >> /CharProcs << /A 5 0 R >> >> /F2 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >> >>"
	letra := flujoPDF("", []byte("700 0 0 0 700 700 d1 0 0 700 700 re f"))
	if hay := separada(t, fondoCian+"/Si1 gs 0 0 0.5 0 k "+fmt.Sprintf(letras, 0), fuente, OpcionesDeTintas{}, letra).enTanto(100, 100); hay != "Cyan 100 Yellow 50" {
		t.Error("Type 3:", hay)
	}
	// La I de palo seco, rellena, trazada y las dos cosas: dentro y en el borde.
	for modo, espera := range map[int][2]string{
		0: {"Cyan 100 Yellow 50", "Cyan 100"},
		1: {"Cyan 100", "Black 100"},
		2: {"Cyan 100 Yellow 50", "Black 100"},
		3: {"Cyan 100", "Cyan 100"},
		4: {"Cyan 100 Yellow 50", "Cyan 100"},
		6: {"Cyan 100 Yellow 50", "Black 100"},
	} {
		contenido := fondoCian + "/SoloRelleno gs 0 0 0.5 0 k 0 0 0 1 K 12 w BT /F2 300 Tf 60 -10 Td " + fmt.Sprint(modo) + " Tr (I) Tj ET"
		p := separada(t, contenido, fuente, OpcionesDeTintas{}, letra)
		dentro, borde := "", ""
		for x := 60; x < 140; x++ { // el centro es el punto del medio de lo que cambia
			if h := p.enTanto(x, 100); h == espera[0] {
				dentro = h
			} else if h == espera[1] {
				borde = h
			}
		}
		if espera[0] == espera[1] {
			borde = espera[1]
		}
		if dentro != espera[0] || borde != espera[1] {
			t.Errorf("modo %d: %q, %q", modo, dentro, borde)
		}
	}
}

// Los comentarios salen, o no, como al imprimir.
func TestSepararSinComentarios(t *testing.T) {
	sello := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100]", []byte("0 1 0 0 k 0 0 100 100 re f"))
	b := pdfDe200(t, fondoCian, "", "/Annots [<< /Type /Annot /Subtype /Stamp /F 4 /Rect [50 50 150 150] /AP << /N 5 0 R >> >>]", sello)
	d, err := LeerPDF(b)
	if err != nil {
		t.Fatal(err)
	}
	for ver, espera := range map[QueSeImprime]string{"": "Magenta 100", SinComentarios: "Cyan 100"} {
		p, err := SepararTintasPDF(d, 0, OpcionesDeTintas{Escala: 1, Ver: ver})
		if err != nil {
			t.Fatal(err)
		}
		if hay := p.enTanto(100, 100); hay != espera {
			t.Errorf("%q: %q", ver, hay)
		}
	}
}

// Las tintas directas que pasan del tope van con su color en cuatricromía.
func TestSepararMuchasTintas(t *testing.T) {
	var espacios, contenido strings.Builder
	for i := range maxTintasDirectas + 1 {
		fmt.Fprintf(&espacios, "/T%d [/Separation /Tinta%d /DeviceCMYK << /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [0 1 0 0] /N 1 >>] ", i, i)
		fmt.Fprintf(&contenido, "/T%d cs 0.5 sc %d 0 8 200 re f ", i, 8*i)
	}
	d, err := LeerPDF(pdfDe200(t, contenido.String(), "/ColorSpace << "+espacios.String()+">>", ""))
	if err != nil {
		t.Fatal(err)
	}
	p, err := SepararTintasPDF(d, 0, OpcionesDeTintas{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Planchas) != primeraDirecta+maxTintasDirectas {
		t.Fatal(len(p.Planchas))
	}
	for i := range maxTintasDirectas + 1 {
		espera := fmt.Sprintf("Tinta%d 50", i)
		if i == maxTintasDirectas {
			espera = "Magenta 50"
		}
		if hay := p.enTanto(8*i+4, 100); hay != espera {
			t.Errorf("%d: %q", i, hay)
		}
	}
}

// Un color de pantalla que la imprenta puede dar vuelve casi igual del papel, y la tabla que se
// manda es la del perfil.
func TestPrensaIdaYVuelta(t *testing.T) {
	for _, c := range condicionesDeImprenta {
		p, tope, err := (&PDFDoc{}).prensaPara(nil, c.clave)
		if err != nil || tope != c.tinta {
			t.Fatal(tope, err)
		}
		hoja := &PaginaEnTintas{Papel: p.papel()}
		peor := 0.0
		for _, rgb := range [][3]float64{{0.6, 0.6, 0.6}, {0.7, 0.55, 0.5}, {0.5, 0.6, 0.7}, {0.6, 0.65, 0.5}, {0.8, 0.8, 0.7}, {0.45, 0.45, 0.45}} {
			tintas := p.deRGB(rgb[0], rgb[1], rgb[2])
			var enBytes []byte
			for _, v := range tintas {
				enBytes = append(enBytes, byteDe(v))
			}
			vuelve := hoja.color(enBytes)
			for k := range 3 {
				peor = max(peor, math.Abs(float64(vuelve[k])-255*rgb[k]))
			}
		}
		if peor > 7 {
			t.Errorf("%s: %.1f", c.clave, peor)
		}
		if blanco := p.deRGB(1, 1, 1); blanco[0]+blanco[1]+blanco[2]+blanco[3] > 1e-6 {
			t.Error(c.clave, blanco)
		}
		if negro := p.deRGB(0, 0, 0); negro[0]+negro[1]+negro[2]+negro[3] > tope/100+0.05 || negro[3] < 0.7 {
			t.Error(c.clave, negro)
		}
	}
}
