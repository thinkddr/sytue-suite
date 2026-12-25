// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// deImprenta es una hoja de 240×340 que se corta a 200×300, con 20 puntos de más alrededor.
// Lleva los espacios /Plana (una tinta), /Dos (dos), /Cuatro (ICC de cuatro componentes) y
// /Paleta; los estados /Sobre (sobreimprime, /OPM 1), /Sobre0 (/OPM 0) y /Claro (al 50 %); y las
// letras /F1 (de dibujos, siempre dentro) y /F2 (sin incrustar). El primero de `extra` es /Otro,
// un dibujo; el segundo, una capa que no se ve, /Oculta; y el tercero, el espacio /Suyo.
func deImprenta(t *testing.T, contenido, pagina string, extra ...string) *PDFDoc {
	t.Helper()
	const tinta = "<< /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [0 1 0.5 0] /N 1 >>"
	objs := append([]string{
		"<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [13 0 R] /D << /OFF [13 0 R] >> >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 340] ` + pagina + ` /Contents 4 0 R /Resources <<
			/ColorSpace << /Plana [/Separation /Rojo /DeviceCMYK ` + tinta + `] /Dos [/DeviceN [/Oro /Black] /DeviceCMYK << /FunctionType 4 /Domain [0 1 0 1] /Range [0 1 0 1 0 1 0 1] /Length 0 >>]
				/Cuatro [/ICCBased 5 0 R] /Paleta [/Indexed /DeviceCMYK 1 <00000000FFFFFF80>] /Todas [/Separation /All /DeviceCMYK ` + tinta + `] /ConTinta [/Pattern /DeviceCMYK]
				/Suyo 14 0 R /Sola [/DeviceCMYK] /Vacia [] /Luz [/CalGray << /WhitePoint [0.95 1 1.09] >>] /DePantalla [/Indexed /DeviceRGB 1 <FFFFFFFF0000>] >>
			/Properties << /Oculta 13 0 R >>
			/ExtGState << /Sobre << /OP true /OPM 1 >> /Sobre0 << /OP true >> /Relleno << /OP true /op false /OPM 1 >> /Claro << /ca 0.5 >> /Curva << /TR << /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >> >> /Recta << /TR /Identity >>
				/ClaroTrazo << /CA 0.5 >> /Nada << /ca 0 >> /Mezcla << /BM /Multiply >> /Normal << /BM /Normal /ca 1 >> /Mascara << /SMask << /S /Luminosity /G 9 0 R >> >> >>
			/Font << /F1 6 0 R /F2 << /Type /Font /Subtype /Type1 /BaseFont /Futura >> >>
			/XObject << /Im 8 0 R /Fm 9 0 R /Otro 12 0 R >>
			/Pattern << /Trama 10 0 R /Hueca 11 0 R /Fundido << /PatternType 2 /Shading << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 1 0] /Function << /FunctionType 2 /Domain [0 1] /C0 [0 0 0] /C1 [1 1 1] /N 1 >> >> >> >>
			/Shading << /Sh << /ShadingType 2 /ColorSpace /DeviceCMYK /Coords [0 0 1 0] /Extend [true true] /Function ` + tinta + ` >> /Malla 12 0 R >>
		>> >>`,
		flujoPDF("", []byte(contenido)),
		flujoPDF("/N 4", []byte("no es un perfil")),
		"<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1000 1000] /FontMatrix [0.001 0 0 0.001 0 0] /FirstChar 65 /LastChar 65 /Widths [600] /Encoding << /Differences [65 /A] >> /CharProcs << /A 7 0 R >> >>",
		flujoPDF("", []byte("600 0 0 0 600 600 d1 0 0 600 600 re f")),
		flujoPDF("/Type /XObject /Subtype /Image /Width 20 /Height 20 /ColorSpace /DeviceCMYK /BitsPerComponent 8 /Filter /ASCIIHexDecode", []byte(strings.Repeat("FFFFFF80", 40)+strings.Repeat("00", 4*360)+">")),
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Resources << /Font << /F2 << /Type /Font /Subtype /TrueType /BaseFont /Webdings >> >> >>", []byte("1 0 0 rg 0 0 20 20 re f BT /F2 12 Tf 5 5 Td (A) Tj ET")),
		flujoPDF("/PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 5 5] /XStep 5 /YStep 5 /Resources << /Font << /F9 << /Type /Font /Subtype /Type1 /BaseFont /Optima >> >> >>", []byte("0 0 1 rg 0 0 2 2 re f BT /F9 2 Tf (a) Tj ET")),
		flujoPDF("/PatternType 1 /PaintType 2 /TilingType 1 /BBox [0 0 5 5] /XStep 5 /YStep 5 /Resources << >>", []byte("0 0 2 2 re f 0 4 m 4 4 l S")),
	}, extra...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
}

const corteDePrueba = "/TrimBox [20 20 220 320]"

// comoSeImprime resume el informe: cada problema, las veces que sale y el detalle y el valor
// de sus sitios.
func comoSeImprime(inf InformeDeImprenta) string { return strings.Join(problemasDeImprenta(inf), "; ") }

func problemasDeImprenta(inf InformeDeImprenta) []string {
	var out []string
	for _, p := range inf.Problemas {
		if p.Codigo == imprentaSinIntencion {
			continue
		}
		s := p.Codigo
		if p.Veces > 1 {
			s += fmt.Sprintf("×%d", p.Veces)
		}
		var donde []string
		for _, x := range p.Sitios {
			y := strings.TrimSpace(x.Detalle)
			if x.Valor != 0 {
				y = strings.TrimSpace(fmt.Sprintf("%s %g", y, x.Valor))
			}
			if y != "" {
				donde = append(donde, y)
			}
		}
		if len(donde) > 0 {
			s += "(" + strings.Join(donde, ", ") + ")"
		}
		out = append(out, s)
	}
	slices.Sort(out)
	return out
}

func TestRevisarImprenta(t *testing.T) {
	letra := func(color string, tam float64) string {
		return fmt.Sprintf("BT %s /F1 %g Tf 100 100 Td (A) Tj ET", color, tam)
	}
	for _, c := range []struct{ nombre, contenido, quiero string }{
		{"nada que decir", "0 0 0 1 k 50 50 20 20 re f " + letra("0 0 0 1 k", 8), ""},
		{"negro y gris", "0.5 g 50 50 20 20 re f 1 g 50 50 20 20 re f", ""},
		{"rojo de pantalla", "1 0 0 rg 50 50 20 20 re f 0 1 0 RG 50 50 20 20 re S", "colorDePantalla×2(forma)"},
		{"blanco de pantalla", "1 1 1 rg 50 50 20 20 re f", ""},
		{"letra de pantalla", letra("0 0 1 rg", 12), "colorDePantalla(texto)"},
		{"lo de fuera del corte", "1 0 0 rg 2 2 5 5 re f 0 0 15 340 re f BT /F2 5 Tf 2 330 Td (A) Tj ET", "letraParecida(Futura)"},
		{"lo que restaura el estado", "q 1 0 0 rg Q 50 50 20 20 re f", ""},

		{"mucha tinta", "1 1 1 0.5 k 50 50 20 20 re f", "tintaExcesiva(forma 350)"},
		{"la justa", "1 1 1 0 k 50 50 20 20 re f", ""},
		{"de varias, la que más", "1 1 1 0.5 k 50 50 9 9 re f 1 1 1 0.9 k 70 50 9 9 re f 1 1 1 0.6 k 90 50 9 9 re f", "tintaExcesiva×3(forma 390)"},
		{"un trazado que no se pinta", "1 0 0 rg 50 50 20 20 re n f S", ""},
		{"el gris pone el suyo", "1 0 0 rg 0 g 50 50 20 20 re f 0 1 0 RG 0 G 50 50 20 20 re S", ""},
		{"el color de registro", "/Todas cs 1 scn 50 50 20 20 re f", "tintaExcesiva(forma 400)"},
		{"de una paleta", "/Paleta cs 1 sc 50 50 20 20 re f 0 sc 50 90 20 20 re f", "tintaExcesiva(forma 350)"},
		{"de una paleta que no llega", "/Paleta cs 9 sc 50 50 20 20 re f", ""},
		{"de una paleta de pantalla", "/DePantalla cs 0 sc 50 50 20 20 re f 1 sc 50 90 20 20 re f", "colorDePantalla(forma)"},
		{"un espacio entre corchetes", "/Sola cs 1 1 1 1 sc 50 50 20 20 re f", "tintaExcesiva(forma 400)"},
		{"unos corchetes vacíos", "/Vacia cs 0 sc 50 50 20 20 re f", "colorDePantalla(forma)"},
		{"gris calibrado", "/Luz cs 0 sc 50 50 20 20 re f", ""},
		{"el primer color de cuatro es el negro", "/Cuatro cs 50 50 20 20 re f", ""},
		{"el trazo", "1 1 1 0.9 K 50 50 20 20 re S", "tintaExcesiva(forma 390)"},

		{"una raya fina", "0.1 w 50 50 m 90 50 l S", "rayaFina(0.1)"},
		{"la más fina de la máquina", "0 w 50 50 m 90 50 l S", "rayaFina"},
		{"un cuarto de punto", "0.25 w 50 50 m 90 50 l S", ""},
		{"la que deja el estado guardado", "q 0.1 w Q 50 50 m 90 50 l S q 0.1 0 0 0.1 0 0 cm Q 50 90 m 90 90 l S", ""},
		{"un recuadro fino con su borde", "0 G 1 w 50 50 40 0.1 re B", ""},
		{"escalada", "q 0.1 0 0 0.1 0 0 cm 1 w 500 500 m 900 500 l S Q", "rayaFina(0.1)"},
		{"un recuadro relleno que es una raya", "50 50 40 0.1 re f", "rayaFina(0.1)"},
		{"y en blanco", "1 g 50 50 40 0.1 re f", ""},
		{"una raya blanca", "1 G 0.1 w 50 50 m 90 50 l S", ""},

		{"letra pequeña en tres tintas", letra("0.5 0.5 0.5 0 k", 8), "letraEnVariasTintas(8)"},
		{"grande", letra("0.5 0.5 0.5 0 k", 10), ""},
		{"en dos tintas", letra("0.5 0.5 0 0 k", 8), ""},
		{"solo el borde", "BT 1 Tr 0.5 0.5 0.5 0 k 0 0 1 RG /F1 8 Tf 100 100 Td (A) Tj ET", "colorDePantalla(texto)"},
		{"el relleno y el borde", "BT 2 Tr 0 0 0 1 k 0 0 1 RG /F1 8 Tf 100 100 Td (A) Tj ET", "colorDePantalla(texto)"},
		{"el borde, y para recortar", "BT 5 Tr 0.5 0.5 0.5 0 k 0 0 1 RG /F1 8 Tf 100 100 Td (A) Tj ET", "colorDePantalla(texto)"},
		{"solo el relleno", "BT 0 0 0 1 k 0 0 1 RG /F1 8 Tf 100 100 Td (A) Tj ET", ""},
		{"solo para recortar", "BT 7 Tr 0 0 1 rg 0 0 1 RG /F1 8 Tf 100 100 Td (A) Tj ET", ""},
		{"una fila de una vez", "BT /F1 10 Tf 22 100 Td [(A) -6000 (A) -6000 (A)] TJ ET", "cercaDelCorte"},
		{"del todo transparente", "/Nada gs BT 0 0 1 rg /F1 8 Tf 100 100 Td (A) Tj ET", "transparencia"},
		{"menos el borde", "/Nada gs BT 1 Tr 0 0 1 RG /F1 8 Tf 100 100 Td (A) Tj ET", "colorDePantalla(texto); transparencia"},
		{"invisible", "BT 3 Tr 0 0 1 rg /F2 8 Tf 100 100 Td (A) Tj ET", ""},

		{"blanco sobreimpreso", "/Sobre gs 0 0 0 0 k 50 50 20 20 re f", "blancoSobreimpreso(forma)"},
		{"sin el modo", "/Sobre0 gs 0 0 0 0 k 50 50 20 20 re f", ""},
		{"en gris tapa", "/Sobre gs 1 g 50 50 20 20 re f", ""},
		{"en cuatro con perfil tapa", "/Sobre gs /Cuatro cs 0 0 0 0 sc 50 50 20 20 re f", ""},
		{"en una tinta plana", "/Sobre0 gs /Plana cs 0 scn 50 50 20 20 re f", "blancoSobreimpreso(forma)"},
		{"en negro es lo normal", "/Sobre gs 0 0 0 1 k 50 50 20 20 re f", ""},
		{"con otro estado que no lo quita", "/Sobre gs /Claro gs 0 0 0 0 k 50 50 20 20 re f", "blancoSobreimpreso(forma); transparencia"},
		{"solo sobreimprime el trazo", "/Relleno gs 0 0 0 0 k 50 50 20 20 re f 0 0 0 0 K 50 50 20 20 re S", "blancoSobreimpreso(forma)"},
		{"la letra", "/Sobre gs " + letra("0 0 0 0 k", 12), "blancoSobreimpreso(texto)"},

		{"hasta el corte justo", "0.5 g 20 50 20 20 re f", "sinSangre(forma)"},
		{"con su sangre", "0.5 g 11 50 40 20 re f", ""},
		{"con menos", "0.5 g 15 50 40 20 re f", "sinSangre(forma)"},
		{"casi al corte", "0.5 g 22 50 40 20 re f", ""},
		{"por la derecha", "0.5 g 200 50 20 20 re f", "sinSangre(forma)"},
		{"por arriba", "0.5 g 50 300 20 20 re f", "sinSangre(forma)"},
		{"por abajo", "0.5 g 50 20 20 20 re f", "sinSangre(forma)"},
		{"por los cuatro lados", "0.5 g 20 20 200 300 re f", "sinSangre(forma)"},
		{"en blanco", "1 g 20 20 200 300 re f", ""},
		{"recortada", "11 50 40 20 re W n 0.5 g 0 0 240 340 re f", ""},
		{"un degradado", "q 20 50 40 20 re W n /Sh sh Q", "sinSangre(degradado)"},
		{"una raya", "1 w 20 50 m 90 50 l S", "sinSangre(forma)"},

		{"letra pegada al corte", "BT /F1 10 Tf 22 100 Td (A) Tj ET", "cercaDelCorte"},
		{"por la derecha", "BT /F1 10 Tf 208 100 Td (A) Tj ET", "cercaDelCorte"},
		{"por arriba", "BT /F1 10 Tf 100 309 Td (A) Tj ET", "cercaDelCorte"},
		{"por abajo", "BT /F1 10 Tf 100 22 Td (A) Tj ET", "cercaDelCorte"},
		{"letra a cinco milímetros", "BT /F1 10 Tf 35 100 Td (A) Tj ET", ""},

		{"fuente de fuera", "BT /F2 10 Tf 100 100 Td (A) Tj (B) Tj ET", "letraParecida(Futura)"},
		{"en un formulario", "q 1 0 0 1 60 60 cm /Fm Do Q", "colorDePantalla×2(forma, texto); fuenteSinIncrustar(Webdings)"},
		{"en un motivo", "/Pattern cs /Trama scn 50 50 40 40 re f", "colorDePantalla(forma); letraParecida(Optima)"},
		{"un motivo sin su color", "/ConTinta cs 1 1 1 1 /Hueca scn 50 50 40 40 re f", "tintaExcesiva×2(forma 400)"},
		{"un motivo con el suyo", "/ConTinta cs 1 1 1 1 /Trama scn 50 50 40 40 re f", "colorDePantalla(forma); letraParecida(Optima)"},
		{"un motivo sin color ninguno", "/Pattern cs /Hueca scn 50 50 40 40 re f", ""},
		{"un motivo hasta el corte", "/Pattern cs /Trama scn 20 50 40 40 re f", "colorDePantalla(forma); letraParecida(Optima); sinSangre(forma)"},
		{"un degradado de motivo", "/Pattern cs /Fundido scn 50 50 40 40 re f", "colorDePantalla(degradado)"},

		{"transparencia", "/Claro gs 0.5 g 50 50 20 20 re f", "transparencia"},
		{"y otra vez", "/Claro gs 0.5 g 50 50 20 20 re f /Mezcla gs", "transparencia×2"},
		{"en el trazo", "/ClaroTrazo gs 0.5 g 50 50 20 20 re f", "transparencia"},
		{"mezclar", "/Mezcla gs 0.5 g 50 50 20 20 re f", "transparencia"},
		{"con una máscara", "/Mascara gs 0.5 g 50 50 20 20 re f", "transparencia"},
		{"ni mezcla ni deja ver", "/Normal gs 0.5 g 50 50 20 20 re f", ""},
		{"operadores a los que les falta algo", "Q gs cs Tr sh Do /Ninguno Do /Ninguno sh /Ninguno gs 0.5 g 50 50 20 20 re f", ""},
		{"una capa que no se ve", "/OC /Oculta BDC 1 0 0 rg 50 50 20 20 re f BT /F2 10 Tf 100 100 Td (A) Tj ET EMC 0 0 1 rg", ""},
		{"curvas de otra máquina", "/Curva gs 0.5 g 50 50 20 20 re f", "curvas"},
		{"curvas que no cambian nada", "/Recta gs 0.5 g 50 50 20 20 re f", ""},
		{"imagen grande y cargada", "q 20 0 0 20 50 50 cm /Im Do Q", "imagenBorrosa(72); tintaExcesiva(imagen 350)"},
		{"imagen casi", "q 7 0 0 7 50 50 cm /Im Do Q", "imagenJusta(206); tintaExcesiva(imagen 350)"},
		{"imagen bien", "q 6 0 0 6 50 50 cm /Im Do Q", "tintaExcesiva(imagen 350)"},
		{"imagen estirada", "q 6 0 0 60 50 50 cm /Im Do Q", "imagenBorrosa(24); tintaExcesiva(imagen 350)"},
		{"en línea y de un bit", "q 4 0 0 4 50 50 cm BI /W 16 /H 16 /BPC 1 /CS /G /F /AHx ID " + strings.Repeat("00", 32) + "> EI Q", "imagenBorrosa(288)"},
		{"un estarcido, que siempre es de un bit", "q 4 0 0 4 50 50 cm BI /W 16 /H 16 /IM true /F /AHx ID " + strings.Repeat("00", 32) + "> EI Q", "imagenBorrosa(288)"},
		{"una imagen de un color", "q 60 0 0 60 50 50 cm BI /W 1 /H 1 /BPC 8 /CS /G /F /AHx ID 00> EI Q", ""},
		{"imagen de pantalla", "q 1 0 0 1 50 50 cm BI /W 9 /H 9 /BPC 8 /CS /RGB /F /AHx ID " + strings.Repeat("00", 243) + "> EI Q", "colorDePantalla(imagen)"},
		{"imagen hasta el corte", "q 6 0 0 6 20 50 cm /Im Do Q", "sinSangre(imagen); tintaExcesiva(imagen 350)"},
		{"imagen de fuera del corte", "q 9 0 0 9 5 5 cm /Im Do Q", ""},
	} {
		if hay := comoSeImprime(RevisarImprentaPDF(deImprenta(t, c.contenido, corteDePrueba), OpcionesDeImprenta{})); hay != c.quiero {
			t.Errorf("%s: %q", c.nombre, hay)
		}
	}
}

// Lo que lleva cada imagen, en el color en que esté y con lo que ocupe cada muestra.
func TestRevisarImprentaDibujos(t *testing.T) {
	imagen := func(dict string, datos ...byte) string {
		return flujoPDF("/Type /XObject /Subtype /Image "+dict, datos)
	}
	de := func(ancho, alto int, mas string) string {
		return fmt.Sprintf("/Width %d /Height %d %s", ancho, alto, mas)
	}
	const cuatro = "/BitsPerComponent 8 /ColorSpace /DeviceCMYK "
	const paleta = "[/Indexed /DeviceCMYK 3 <00000000 FF000000 FFFF0000 FFFFFF80>]"
	cmyk := fixtureJPX(t, "rgba.j2k") // cuatro canales sin decir cuáles
	cdef := []byte{0, 4, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 2, 0, 2, 0, 0, 0, 3, 0, 3, 0, 1, 0, 0}
	formulario := func(dict, contenido string) string {
		return flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 240 340] "+dict, []byte(contenido))
	}
	for _, c := range []struct{ nombre, contenido, otro, quiero string }{
		{"cuatro tintas en un JPEG", "", imagen(de(8, 8, cuatro+"/Filter /DCTDecode"), jpegCMYKPlano([4]byte{255, 255, 255, 128})...), "tintaExcesiva(imagen 350)"},
		{"y al revés", "", imagen(de(8, 8, cuatro+"/Filter /DCTDecode /Decode [1 0 1 0 1 0 1 0]"), jpegCMYKPlano([4]byte{0, 0, 0, 26})...), "tintaExcesiva(imagen 390)"},
		{"un JPEG que no se lee", "", imagen(de(8, 8, cuatro+"/Filter /DCTDecode"), 1, 2, 3), ""},
		{"un JPEG que no es de cuatro", "", imagen(de(8, 8, cuatro+"/Filter /DCTDecode"), jpegDePrueba(t, 8, 8)...), ""},
		{"de dieciséis bits", "", imagen(de(1, 1, "/BitsPerComponent 16 /ColorSpace /DeviceCMYK"), 255, 0, 255, 0, 255, 0, 128, 0), "tintaExcesiva(imagen 350)"},
		{"de cuatro", "", imagen(de(1, 1, "/BitsPerComponent 4 /ColorSpace /DeviceCMYK"), 255, 255), ""},
		{"sin datos", "", imagen(de(8, 8, cuatro)), ""},
		{"solo un punto de mil", "", imagen(de(8, 125, cuatro), append(make([]byte, 3996), 255, 255, 255, 255)...), ""},
		{"dos", "", imagen(de(8, 125, cuatro), append(make([]byte, 3992), 255, 255, 255, 255, 255, 255, 255, 255)...), "tintaExcesiva(imagen 400)"},
		// Una de paleta lleva en cada punto el número de un color, no la tinta.
		{"de paleta", "", imagen(de(4, 2, "/BitsPerComponent 8 /ColorSpace "+paleta), 0, 1, 2, 2, 1, 1, 1, 2), ""},
		{"de paleta, con la más cargada", "", imagen(de(4, 1, "/BitsPerComponent 8 /ColorSpace "+paleta), 0, 1, 2, 3), "tintaExcesiva(imagen 350)"},
		{"de dos bits, y cada fila en su byte", "", imagen(de(3, 2, "/BitsPerComponent 2 /ColorSpace "+paleta), 0b00_01_10_11, 0b00_01_10_00), ""},
		{"de dos bits, con la más cargada", "", imagen(de(3, 2, "/BitsPerComponent 2 /ColorSpace "+paleta), 0b00_01_10_00, 0b00_01_11_00), "tintaExcesiva(imagen 350)"},
		{"de paleta al revés", "", imagen(de(4, 1, "/BitsPerComponent 2 /Decode [3 0] /ColorSpace "+paleta), 0b11_10_01_01), ""},
		{"de paleta al revés, con la más cargada", "", imagen(de(4, 1, "/BitsPerComponent 2 /Decode [3 0] /ColorSpace "+paleta), 0b11_10_01_00), "tintaExcesiva(imagen 350)"},
		{"de paleta con unos bits que no hay", "", imagen(de(1, 1, "/BitsPerComponent 3 /ColorSpace "+paleta), 255), ""},
		{"de paleta en pantalla", "", imagen(de(1, 1, "/BitsPerComponent 8 /ColorSpace [/Indexed /DeviceRGB 0 <000000>]"), 0), "colorDePantalla(imagen)"},
		{"JPEG 2000 que se ve en pantalla", "", imagen(de(21, 15, "/Filter /JPXDecode"), envolverJP2(cmyk, cajaColr(16), caja("cdef", cdef))...), "colorDePantalla(imagen)"},
		{"JPEG 2000 en cuatro", "", imagen(de(21, 15, "/Filter /JPXDecode"), cmyk...), ""},
		{"JPEG 2000 de un canal", "", imagen(de(21, 15, "/Filter /JPXDecode"), fixtureJPX(t, "estilos-bypass.j2k")...), ""},
		{"JPEG 2000 roto", "", imagen(de(21, 15, "/Filter /JPXDecode /ColorSpace /DeviceCMYK"), cmyk[:60]...), ""},
		{"con un filtro que no hay", "", imagen(de(1, 1, cuatro+"/Filter /JBIG2Decode"), 255, 255, 255, 255), ""},
		{"con una máscara", "", imagen(de(1, 1, "/BitsPerComponent 8 /ColorSpace /DeviceGray /SMask 8 0 R"), 0), "transparencia"},
		{"un estarcido, con el color de la hoja", "1 1 1 1 k", imagen(de(1, 1, "/ImageMask true /BitsPerComponent 1"), 0), "tintaExcesiva(imagen 400)"},
		{"un estarcido en blanco sobreimpreso", "/Sobre gs 0 0 0 0 k", imagen(de(1, 1, "/ImageMask true /BitsPerComponent 1"), 0), "blancoSobreimpreso(imagen)"},

		{"un formulario que se llama a sí mismo", "", formulario("/Resources << /XObject << /Yo 12 0 R >> >>", "1 0 0 rg 50 50 20 20 re f /Yo Do"), "colorDePantalla(forma)"},
		{"uno de una capa que no se ve", "", formulario("/OC 13 0 R", "1 0 0 rg 50 50 20 20 re f"), ""},
		{"un motivo que se llama a sí mismo", "/Pattern cs /Yo scn 50 50 20 20 re f", flujoPDF("/PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 5 5] /XStep 5 /YStep 5 /Resources << /Pattern << /Yo 12 0 R >> >>", []byte("1 0 0 rg 0 0 2 2 re f /Pattern cs /Yo scn 0 0 2 2 re f")), "colorDePantalla(forma)"},
		{"un degradado de malla", "/Malla sh", flujoPDF("/ShadingType 4 /ColorSpace /DeviceRGB /BitsPerCoordinate 8 /BitsPerComponent 8 /BitsPerFlag 8 /Decode [0 240 0 340 0 1 0 1 0 1]", nil), "colorDePantalla(degradado)"},
	} {
		contenido := c.contenido
		if !strings.HasSuffix(contenido, "sh") && !strings.HasSuffix(contenido, "re f") {
			contenido += " q 1 0 0 1 50 50 cm /Otro Do Q"
		}
		d := deImprenta(t, contenido, corteDePrueba, c.otro, "<< /Type /OCG /Name (Oculta) >>")
		if c.nombre == "un motivo que se llama a sí mismo" {
			recursos, _ := d.resolver(d.paginas[0].dict["Resources"]).(pdfDict)
			recursos["Pattern"].(pdfDict)["Yo"] = pdfRef{Num: 12}
		}
		if hay := comoSeImprime(RevisarImprentaPDF(d, OpcionesDeImprenta{})); hay != c.quiero {
			t.Errorf("%s: %q", c.nombre, hay)
		}
	}
	enCuatro := deImprenta(t, "q 1 0 0 1 50 50 cm /Otro Do Q", corteDePrueba, imagen(de(21, 15, "/Filter /JPXDecode"), cmyk...), "<< /Type /OCG /Name (Oculta) >>")
	if hay := comoSeImprime(RevisarImprentaPDF(enCuatro, OpcionesDeImprenta{Tinta: 250})); hay != "tintaExcesiva(imagen 282)" {
		t.Errorf("JPEG 2000 en cuatro: %q", hay)
	}
	for suyo, quiero := range map[string]string{
		"[/Pattern 14 0 R]":              "", // uno que se nombra a sí mismo no se sigue sin fin
		"[/I /DeviceCMYK 0 <FFFFFFFF>]":  "tintaExcesiva(forma 400)",
		"[/Indexed /DeviceCMYK 1]":       "colorDePantalla(forma)",
		"[/Separation /Verde null null]": "",
	} {
		d := deImprenta(t, "/Suyo cs 0 sc 50 50 20 20 re f", corteDePrueba, "null", "<< /Type /OCG /Name (Oculta) >>", suyo)
		if hay := comoSeImprime(RevisarImprentaPDF(d, OpcionesDeImprenta{})); hay != quiero {
			t.Errorf("con %s: %q", suyo, hay)
		}
	}
}

// Cada sitio dice dónde está; lo que se repite en una hoja se junta en uno que lo abarca, y de
// las listas largas se cuentan todas y se enseñan las primeras. Lo grave va delante.
func TestRevisarImprentaSitios(t *testing.T) {
	rayas := strings.Repeat("0.1 w 50 50 m 90 50 l S ", maxSitiosPorPagina+5)
	contenido := "1 0 0 rg 50 60 20 20 re f 90 100 10 20 re f 1 1 1 0.5 k 50 50 5 5 re f 1 1 1 0.9 k 70 70 5 5 re f " + rayas +
		"/Pattern cs /Fundido scn 120 60 5 6 re f 0 g BT /F2 10 Tf 100 200 Td (A) Tj ET /Sobre gs 0 0 0 0 k 50 50 20 20 re f"
	inf := RevisarImprentaPDF(deImprenta(t, contenido, corteDePrueba), OpcionesDeImprenta{})
	var hay []string
	for _, p := range inf.Problemas {
		s := fmt.Sprintf("%s %s %d/%d", p.Nivel, p.Codigo, p.Veces, len(p.Sitios))
		if len(p.Sitios) > 0 && p.Sitios[0].Rect != nil {
			for _, x := range p.Sitios[:min(2, len(p.Sitios))] {
				s += fmt.Sprintf(" %.0f", *x.Rect)
			}
		}
		hay = append(hay, s)
	}
	quiero := []string{
		"error blancoSobreimpreso 1/1 [50 50 70 70]",
		"aviso colorDePantalla 3/2 [50 60 100 120] [120 60 125 66]",
		"aviso tintaExcesiva 2/1 [50 50 75 75]",
		"aviso rayaFina 25/20 [50 50 90 50] [50 50 90 50]",
		"aviso letraParecida 1/1 [100 198 107 209]",
		"nota sinIntencion 1/1",
	}
	if inf.Paginas != 1 || !slices.Equal(hay, quiero) {
		t.Errorf("%d páginas:\n%s", inf.Paginas, strings.Join(hay, "\n"))
	}

	// Lo de un dibujo repetido está donde se ve, sin salirse de la hoja.
	inf = RevisarImprentaPDF(deImprenta(t, "/Pattern cs /Trama scn 200 60 90 40 re f", corteDePrueba), OpcionesDeImprenta{})
	if r := inf.Problemas[0].Sitios[0].Rect; r == nil || *r != [4]float64{200, 60, 240, 100} {
		t.Errorf("%s está en %v", inf.Problemas[0].Codigo, r)
	}

	protegido, err := ProtegerPDF(deImprenta(t, "", corteDePrueba), OpcionesProteccion{ContrasenaDueno: "x", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	if hay := comoSeImprime(RevisarImprentaPDF(reabrir(t, protegido), OpcionesDeImprenta{})); hay != "cifrado" {
		t.Errorf("con contraseña: %q", hay)
	}

	// Un trozo que no se puede leer se dice, y se mira el resto.
	trozos := reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 340] " + corteDePrueba + " /Contents [4 0 R 5 0 R] >>",
		flujoPDF("/Filter /FlateDecode", []byte{1, 2, 3, 4, 5, 6}), flujoPDF("", []byte("1 0 0 rg 50 50 20 20 re f")),
	}))
	if hay := comoSeImprime(RevisarImprentaPDF(trozos, OpcionesDeImprenta{})); hay != "colorDePantalla(forma); paginaIlegible" {
		t.Errorf("con un trozo ilegible: %q", hay)
	}

	// Con muchas páginas, los primeros trescientos de cada cosa.
	n := maxSitiosPorCodigo + 5
	objs := append(make([]string, 0, n+3), "<< /Type /Catalog /Pages 2 0 R >>", "", flujoPDF("", []byte("1 0 0 rg 50 50 9 9 re f 70 50 9 9 re f 0.1 w 0 G 50 90 m 90 90 l S")))
	hijos := ""
	for i := range n {
		hijos += fmt.Sprintf("%d 0 R ", i+4)
		objs = append(objs, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 340] "+corteDePrueba+" /Contents 3 0 R >>")
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", hijos, n)
	inf = RevisarImprentaPDF(reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs)), OpcionesDeImprenta{})
	for _, p := range inf.Problemas {
		veces := map[string]int{imprentaEnPantalla: 2 * n, imprentaRayaFina: n}[p.Codigo]
		if veces == 0 {
			continue
		}
		if ultimo := p.Sitios[len(p.Sitios)-1]; p.Veces != veces || len(p.Sitios) != maxSitiosPorCodigo || ultimo.Pagina != maxSitiosPorCodigo-1 {
			t.Errorf("%s: %d veces, %d sitios, el último en la página %d", p.Codigo, p.Veces, len(p.Sitios), ultimo.Pagina)
		}
	}
	if x := inf.Tintas; len(x) != 1 || x[0].Paginas != n {
		t.Errorf("las tintas son %v", x)
	}
}

func TestRevisarImprentaDeLaPagina(t *testing.T) {
	nota := func(sub string, f int) string {
		return fmt.Sprintf("<< /Type /Annot /Subtype /%s /F %d /Rect [50 50 90 90] >>", sub, f)
	}
	for _, c := range []struct{ nombre, pagina, quiero string }{
		{"sin decir el corte", "", "sinCorte"},
		{"con su /ArtBox", "/ArtBox [20 20 220 320]", ""},
		{"un corte imposible", "/TrimBox [300 0 400 100]", "sinCorte"},
		{"en unidades grandes", corteDePrueba + " /UserUnit 10", ""},
		{"comentarios que se imprimen", corteDePrueba + " /Annots [" + nota("Square", 4) + nota("Text", 4) + "]", "comentarios×2"},
		{"que no", corteDePrueba + " /Annots [" + nota("Square", 0) + nota("Text", 6) + nota("Link", 4) + nota("Popup", 4) + "]", ""},
		{"campos", corteDePrueba + " /Annots [" + nota("Widget", 4) + "]", "campos"},
		{"fuera del corte", corteDePrueba + " /Annots [<< /Subtype /PrinterMark /F 4 /Rect [0 0 10 10] >>]", ""},
	} {
		if hay := comoSeImprime(RevisarImprentaPDF(deImprenta(t, "0.5 g 50 50 20 20 re f", c.pagina), OpcionesDeImprenta{})); hay != c.quiero {
			t.Errorf("%s: %q", c.nombre, hay)
		}
	}
	// Con /UserUnit, una raya de una décima mide un punto, y tres milímetros son menos unidades.
	grande := RevisarImprentaPDF(deImprenta(t, "0.1 w 50 50 m 90 50 l S BT /F1 10 Tf 22 100 Td (A) Tj ET 19 200 40 9 re f", corteDePrueba+" /UserUnit 10"), OpcionesDeImprenta{})
	if hay := comoSeImprime(grande); hay != "" || grande.Ancho != 706 || grande.Alto != 1058 {
		t.Errorf("con /UserUnit: %q, %g×%g", hay, grande.Ancho, grande.Alto)
	}
}

func TestRevisarImprentaTintas(t *testing.T) {
	d := deImprenta(t, "0 1 0 0.001 k 50 50 9 9 re f 50 70 9 9 re f /Plana cs 0.5 scn 70 50 9 9 re f /Dos cs 1 0 scn 90 50 9 9 re f 0 G 50 90 9 9 re S /Todas cs 0.1 scn 90 90 9 9 re f", corteDePrueba)
	tintas := RevisarImprentaPDF(d, OpcionesDeImprenta{}).Tintas
	hay := make([]string, 0, len(tintas))
	for _, x := range tintas {
		hay = append(hay, fmt.Sprintf("%s %v %d %v", x.Nombre, x.Plana, x.Paginas, x.Color != ""))
	}
	if quiero := []string{"Magenta false 1 false", "Black false 1 false", "Oro true 1 false", "Rojo true 1 true"}; !slices.Equal(hay, quiero) {
		t.Errorf("las planchas son %q", hay)
	}
	// Una imagen y un degradado son de todas las suyas; la que se llama /None no es ninguna.
	for contenido, quiero := range map[string]int{
		"q 6 0 0 6 50 50 cm /Im Do Q": 4, "/Sh sh": 4, "/Pattern cs /Fundido scn 50 50 9 9 re f": 0, "/Suyo cs 1 scn 50 50 9 9 re f": 0,
		"/Dos cs 50 50 9 9 re f": 2, // sin decir cuánto, del todo
	} {
		d := deImprenta(t, contenido, corteDePrueba, "null", "<< /Type /OCG /Name (Oculta) >>", "[/Separation /None /DeviceCMYK << /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [0 1 0 0] /N 1 >>]")
		if x := RevisarImprentaPDF(d, OpcionesDeImprenta{}).Tintas; len(x) != quiero {
			t.Errorf("%s: %v", contenido, x)
		}
	}
}

// Sin nada que decir, la lista va vacía y no a null, que es lo que espera la pantalla.
func TestRevisarImprentaSinProblemas(t *testing.T) {
	d, _ := imprentaDePrueba(t, deImprenta(t, "0.5 g 50 50 20 20 re f", corteDePrueba), OpcionesDePDFX{})
	if inf := RevisarImprentaPDF(d, OpcionesDeImprenta{}); inf.Problemas == nil || len(inf.Problemas) != 0 {
		t.Errorf("%+v", inf.Problemas)
	}
}

func TestRevisarImprentaTamanos(t *testing.T) {
	corto := func(alto int) string {
		return fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 %d] /TrimBox [0 0 595 %d] >>", alto, alto)
	}
	estrecha := []string{
		"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R 4 0 R 3 0 R] /Count 3 >>", corto(842),
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 580 842] /TrimBox [0 0 580 842] >>",
	}
	inf := RevisarImprentaPDF(reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", estrecha)), OpcionesDeImprenta{})
	if hay := comoSeImprime(inf); hay != "otroTamano(205 × 297 mm)" || inf.Problemas[0].Sitios[0].Pagina != 1 {
		t.Errorf("más estrecha: %q %+v", hay, inf.Problemas)
	}
	for alto, quiero := range map[int]string{837: "otroTamano(210 × 295 mm)", 840: ""} { // el que baila un milímetro es el mismo
		casi := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R 3 0 R 4 0 R] /Count 3 >>", corto(842), corto(alto)}
		if hay := comoSeImprime(RevisarImprentaPDF(reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", casi)), OpcionesDeImprenta{})); hay != quiero {
			t.Errorf("con %d de alto: %q", alto, hay)
		}
	}
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R /OutputIntents [<< /S /GTS_PDFA1 >> << /S /GTS_PDFX /OutputConditionIdentifier (IFRA26) >>] >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R] /Count 3 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /TrimBox [0 0 595 842] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 842 595] /TrimBox [0 0 842 595] /Rotate 90 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 842 595] /TrimBox [0 0 842 595] >>",
	}
	inf = RevisarImprentaPDF(reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", objs)), OpcionesDeImprenta{})
	if hay := comoSeImprime(inf); hay != "otroTamano(297 × 210 mm)" || inf.Problemas[0].Sitios[0].Pagina != 2 || inf.Ancho != 210 || inf.Alto != 297 {
		t.Errorf("%q: %+v", hay, inf)
	}
	// Se llama por su identificador y, si no lo trae, por lo que diga.
	for trae, quiero := range map[string]string{"/OutputConditionIdentifier (A) /OutputCondition (B) /Info (C)": "A", "/OutputConditionIdentifier () /OutputCondition (B) /Info (C)": "B", "/Info (C)": "C", "": ""} {
		suyos := slices.Clone(objs)
		suyos[0] = strings.Replace(objs[0], "/OutputConditionIdentifier (IFRA26)", trae, 1)
		if inf := RevisarImprentaPDF(reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", suyos)), OpcionesDeImprenta{}); inf.Condicion != quiero {
			t.Errorf("con %s es %q", trae, inf.Condicion)
		}
	}
	// La tinta que aguanta es la de la impresión que declara; sin ninguna, la de la copia, que
	// sale para FOGRA39; y si es otra que no conocemos, la prudente.
	for declara, quiero := range map[string]float64{"IFRA26": 240, "": 330, "OTRA": 300} {
		suyos := slices.Clone(objs)
		suyos[0] = strings.Replace(objs[0], "IFRA26", declara, 1)
		inf := RevisarImprentaPDF(reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", suyos)), OpcionesDeImprenta{})
		if inf.Condicion != declara || inf.Limites.Tinta != quiero {
			t.Errorf("para %q aguanta %g", inf.Condicion, inf.Limites.Tinta)
		}
	}
}
