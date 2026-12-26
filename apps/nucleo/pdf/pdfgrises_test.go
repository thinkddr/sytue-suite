// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const tintaRoja = `<< /FunctionType 2 /Domain [0 1] /C0 [1 1 1] /C1 [1 0 0] /N 1 >>`

// pasadaAGrises la pasa a gris, dibuja las dos y comprueba que no queda un punto de color y que cada uno
// tiene la luminosidad que tenía.
func pasadaAGrises(t *testing.T, datos []byte, tolerancia int) *PDFDoc {
	t.Helper()
	antes := reabrir(t, datos)
	out, quedan, err := PasarAGrisesPDF(antes)
	if err != nil || len(quedan) != 0 {
		t.Fatalf("quedan %v, %v", quedan, err)
	}
	despues := reabrir(t, out)
	a, b := pintada(t, antes, 0), pintada(t, despues, 0)
	conColor, peor := 0, 0
	for i := 0; i < len(a.Pix); i += 4 {
		p, q := a.Pix[i:i+3], b.Pix[i:i+3]
		if q[0] != q[1] || q[1] != q[2] {
			t.Fatalf("queda color: %v en el punto %d", q, i/4)
		}
		if p[0] != p[1] || p[1] != p[2] {
			conColor++
		}
		luz := (30*int(p[0]) + 59*int(p[1]) + 11*int(p[2]) + 50) / 100
		peor = max(peor, luz-int(q[0]), int(q[0])-luz)
	}
	if conColor == 0 {
		t.Fatal("no había color que quitar")
	}
	if peor > tolerancia {
		t.Errorf("la luminosidad cambia hasta en %d", peor)
	}
	return despues
}

func TestLosOperadoresDeColorEnGris(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "", `/Resources << /ColorSpace <<
		/Rojo [/Separation /Rojo /DeviceRGB `+tintaRoja+`] /Nada [/Separation /None /DeviceRGB `+tintaRoja+`]
		/Dos [/DeviceN [/A /B] /DeviceCMYK << /FunctionType 4 /Domain [0 1 0 1] /Range [0 1 0 1 0 1 0 1] /Length 8 >>]
		/Gris [/CalGray << /WhitePoint [0.95 1 1.09] >>] /Grises [/Indexed /DeviceGray 1 <00ff>]
		/Negra [/Separation /Black /DeviceCMYK << /FunctionType 2 /Domain [0 1] /C0 [0 0 0 0] /C1 [0 0 0 1] /N 1 >>] /Trama [/Pattern /DeviceRGB] /Mal [/ICCBased 99 0 R]
		/Perfil [/ICCBased 5 0 R] >> >>`, flujoDePrueba("/N 1", string(perfilDePrueba("GRAY", "XYZ ", 0, etiquetaDePrueba{"kTRC", tablaDePrueba(func(v float64) float64 { return v }, 16)})))))
	a := &aGrises{l: &lienzo{d: d, fuentes: map[string]*fuentePDF{}}, quedan: map[int]bool{}}
	for _, c := range [][2]string{
		{"1 0 0 rg 0 1 0 RG", "0.3 g 0.59 G"},
		{"0 0 0 1 k 0 0 0 0 K", "0 g 1 G"},     // la tinta negra, negra del todo
		{"0.5 g 1 G 0.2 g", "0.5 g 1 G 0.2 g"}, // ya era gris
		{"BT (1 0 0 rg) Tj ET 0 0 1 rg % 1 0 0 rg\nf", "BT (1 0 0 rg) Tj ET 0.11 g % 1 0 0 rg\nf"},
		{"/Rojo cs 1 scn /Rojo CS 0 SCN", "/DeviceGray cs 0.3 g /DeviceGray CS 1 G"},
		{"q /DeviceRGB cs 0 1 0 sc Q 0 0 1 sc", "q /DeviceGray cs 0.59 g Q 0.11 g"}, // sin `cs`, los que lleve
		{"/Rojo cs q 0 0 0 rg Q 1 sc", "/DeviceGray cs q 0 g Q 0.3 g"},
		{"Q 0 0 0 1 sc", "Q 0 g"},
		{"/Gris cs 0.4 sc", "/Gris cs 0.4 sc"},
		{"/Grises cs 1 sc", "/Grises cs 1 sc"},
		{"/Perfil cs 0.4 sc", "/Perfil cs 0.4 sc"},
		{"/Negra cs 1 sc", "/DeviceGray cs 0 g"},
		{"/Nada cs 1 sc", "/Nada cs 1 sc"}, // no pinta, y en gris pintaría
		{"/Trama cs 1 0 0 /M scn /M scn", "/Trama cs 0.3 /M scn /M scn"},
		{"/Pattern cs /M scn", "/Pattern cs /M scn"},
		{"1 0 0 rg /Mal cs 0 1 0 sc", "0.3 g /Mal cs 0.59 g"}, // no cambia de espacio
		{"/DeviceRGB cs 0.5 0.5 sc f", "/DeviceGray cs  f"},   // le faltan números: no hace nada
		{"cs 1 0 0 rg", "cs 0.3 g"},
		{"0.123456 0.123456 0.123456 rg", "0.1235 g"},
	} {
		got, cambia := a.contenido([]byte(c[0]), d.paginas[0].dict["Resources"].(pdfDict))
		if string(got) != c[1] || cambia != (c[0] != c[1]) {
			t.Errorf("%s\n sale  %s (%v)\n quería %s", c[0], got, cambia, c[1])
		}
	}
	if v, ok := a.arrayGris(pdfArray{1.0, 0.0}, espacioRGB); ok {
		t.Errorf("un color a medias pasa a %v", v)
	}
}

// Todo lo que se pinta: formularios, tramas, letras dibujadas, máscaras, curvas y una imagen
// en línea, con los recursos de quien los dibuja cuando no traen los suyos.
func TestLaPaginaEnteraEnGris(t *testing.T) {
	t.Parallel()
	despues := pasadaAGrises(t, pdfConContenido(t,
		"/G gs 1 0 0 rg 0 0 50 50 re f /F Do /Pattern cs /M scn 50 0 50 50 re f /T cs 0 0 1 /N scn 0 60 20 20 re f "+
			"BT /L 20 Tf 0 0.5 0 rg 60 60 Td (a) Tj /L2 6 Tf 24 26 Td (a) Tj ET q 20 0 0 20 40 75 cm BI /W 2 /H 1 /BPC 8 /CS /RGB /F /AHx ID ff000000ff00> EI "+
			"1 0 0 1 1 0 cm BI /W 2 /H 1 /BPC 8 /CS /RGB /F [/AHx /DCT] ID "+hex.EncodeToString([]byte(jpegDe(t, fotoDePrueba(16, 16), 95)))+"> EI Q "+
			"/Cal cs 0.9 0.2 0 sc 85 60 15 10 re f /DeviceGray cs 0.7 sc 85 72 15 10 re f /S gs 0 0.4 1 rg 0 85 30 15 re f",
		`/Annots [<< /Type /Annot /Subtype /Stamp /Rect [30 60 38 68] /AS /Si /AP << /N << /Si 13 0 R >> >> >>]
		 /Group << /S /Transparency /CS /DeviceRGB >> /Resources << /XObject << /F 5 0 R >> /Pattern << /M 6 0 R /N 7 0 R >> /Font << /L 8 0 R /L2 14 0 R >>
		 /ColorSpace << /T [/Pattern /DeviceRGB] /Tinta [/Separation /Rojo /DeviceRGB `+tintaRoja+`] /DefaultGray [/Separation /Rojo /DeviceRGB `+tintaRoja+`]
			/Cal [/CalRGB << /WhitePoint [0.95 1 1.09] /Gamma [2.2 2.2 2.2] >>] >>
		 /ExtGState << /G << /CA 1 >> /S << /SMask << /S /Luminosity /G 10 0 R /BC [1 0 0] >> >> >> >>`,
		flujoDePrueba(`/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Resources << /XObject << /G 11 0 R >> `+
			`/ColorSpace << /Tinta [/Separation /Verde /DeviceRGB << /FunctionType 2 /Domain [0 1] /C0 [1 1 1] /C1 [0 1 0] /N 1 >>] >> >>`,
			"/Tinta cs 0.8 sc 10 10 30 30 re f /G Do"),
		flujoDePrueba(`/Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 10 10] /XStep 10 /YStep 10 /Resources << >>`, "0 1 1 rg 0 0 5 5 re f 1 0 1 rg 5 5 5 5 re f"),
		flujoDePrueba(`/Type /Pattern /PatternType 1 /PaintType 2 /TilingType 1 /BBox [0 0 10 10] /XStep 10 /YStep 10 /Resources << >>`, "0 0 5 5 re f"),
		`<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1000 1000] /FontMatrix [0.001 0 0 0.001 0 0] /FirstChar 97 /LastChar 97 /Widths [1000]
		 /CharProcs << /a 9 0 R >> /Encoding << /Differences [97 /a] >> /Resources << /XObject << /X 12 0 R >> /ColorSpace <<
		 /Letra [/Separation /Azul /DeviceRGB << /FunctionType 2 /Domain [0 1] /C0 [1 1 1] /C1 [0 0 1] /N 1 >>] >> >> >>`,
		flujoDePrueba("", "1000 0 d0 /X Do"),
		flujoDePrueba(`/Type /XObject /Subtype /Form /BBox [0 0 20 100] /Group << /S /Transparency /CS /DeviceRGB >>`, "/Tinta cs 0.4 sc 0 0 20 100 re f"),
		flujoDePrueba(`/Type /XObject /Subtype /Form /BBox [0 0 100 100]`, "/Tinta cs 0.5 sc 0 0 9 9 re f"),
		flujoDePrueba(`/Type /XObject /Subtype /Form /BBox [0 0 1000 1000]`, "/Letra cs 1 sc 0 0 1000 1000 re f"),
		flujoDePrueba(`/Type /XObject /Subtype /Form /BBox [0 0 8 8]`, "/Tinta cs 1 sc 0 0 8 8 re f"),
		`<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1000 1000] /FontMatrix [0.001 0 0 0.001 0 0] /FirstChar 97 /LastChar 97 /Widths [1000]
		 /CharProcs << /a 15 0 R >> /Encoding << /Differences [97 /a] >> >>`,
		flujoDePrueba("", "1000 0 d0 /Tinta cs 0.6 sc 0 0 1000 1000 re f"),
	), 2)
	mascara := despues.resolver(despues.paginas[0].dict["Resources"].(pdfDict)["ExtGState"].(pdfDict)["S"].(pdfDict)["SMask"].(pdfDict)["G"]).(*pdfStream)
	if c, err := despues.datosDeFlujo(mascara); err != nil || !bytes.Contains(c, []byte("/DeviceGray cs 0.72 g")) {
		t.Errorf("la máscara queda %q, %v", c, err)
	}
	if bc := despues.paginas[0].dict["Resources"].(pdfDict)["ExtGState"].(pdfDict)["S"].(pdfDict)["SMask"].(pdfDict)["BC"]; !reflect.DeepEqual(bc, pdfArray{0.3}) {
		t.Errorf("su fondo queda en %v", bc)
	}
	if c, _ := despues.resolver(despues.paginas[0].dict["Contents"]).(*pdfStream); c == nil || c.Raw[0] != 0x78 {
		t.Error("el contenido no va comprimido, y dice que sí")
	}
	if g := despues.paginas[0].dict["Group"]; !strings.Contains(string(serializarObjetoPDF(despues.resolver(g))), "DeviceGray") {
		t.Errorf("el grupo de la página se queda en %v", g)
	}
}

func TestLosDegradadosEnGris(t *testing.T) {
	t.Parallel()
	const arcoiris = `<< /FunctionType 3 /Domain [0 1] /Bounds [0.5] /Encode [0 1 0 1] /Functions [
		<< /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [1 1 0] /N 1 >> << /FunctionType 2 /Domain [0 1] /C0 [0 0 1] /C1 [0 1 1] /N 2 >> ] >>`
	w := &escritorDeBits{}
	for _, v := range [][5]uint64{{10, 10, 255, 0, 0}, {240, 10, 0, 255, 0}, {125, 240, 0, 0, 255}, {250, 250, 255, 0, 255}} {
		w.poner(0, 4) // la bandera no llena el byte, y cada vértice empieza en uno
		w.vertice8(v[0], v[1], v[2], v[3], v[4])
		w.alinear()
	}
	parche := &escritorDeBits{}
	for _, v := range []uint64{
		0, 0, 0, 0, 42, 0, 85, 0, 127, 85, 127, 170, 127, 255, 127, 255, 85, 255, 42, 255, 0, 170, 0, 85, 0, 255, 0, 0, 0, 255, 0, 0, 0, 255, 255, 255, 0,
		1, 255, 170, 255, 212, 255, 255, 170, 255, 85, 255, 0, 255, 0, 212, 0, 170, 255, 0, 255, 0, 255, 255, // sigue por un lado del de antes
	} {
		parche.poner(v, 8)
	}
	red := &escritorDeBits{}
	for _, v := range [][5]uint64{{0, 0, 255, 0, 0}, {255, 0, 0, 255, 0}, {0, 255, 0, 0, 255}, {255, 255, 255, 255, 0}} {
		red.vertice8(v[0], v[1], v[2], v[3], v[4])
	}
	const malla = `/ColorSpace /DeviceRGB /BitsPerCoordinate 8 /BitsPerComponent 8 /Decode [0 100 0 100 0 1 0 1 0 1]`
	for nombre, sombreado := range map[string]string{
		"lineal":  `<< /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0] /Function ` + arcoiris + ` /Background [0 1 0] >>`,
		"radial":  `<< /ShadingType 3 /ColorSpace /DeviceRGB /Coords [50 50 0 50 50 50] /Function [` + strings.Repeat(`<< /FunctionType 2 /Domain [0 1] /N 1 >> `, 2) + `<< /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >>] /Extend [true true] >>`,
		"función": `<< /ShadingType 1 /ColorSpace /DeviceRGB /Matrix [100 0 0 100 0 0] /Function 6 0 R >>`,
		"libre":   flujoDePrueba(`/ShadingType 4 /BitsPerFlag 4 `+malla, string(w.bytes)),
		"red":     flujoDePrueba(`/ShadingType 5 /VerticesPerRow 2 `+malla, string(red.bytes)),
		"parche":  flujoDePrueba(`/ShadingType 6 /BitsPerFlag 8 `+malla, string(parche.bytes)),
		"por función": flujoDePrueba(`/ShadingType 5 /VerticesPerRow 2 /ColorSpace /DeviceRGB /BitsPerCoordinate 8 /BitsPerComponent 8 /Decode [0 100 0 100 0 1] /Function `+arcoiris,
			"\x00\x00\x00\xff\x00\x40\x00\xff\xa0\xff\xff\xff"),
	} {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			despues := pasadaAGrises(t, pdfConContenido(t, "/S sh", `/Resources << /Shading << /S 5 0 R >> >>`, sombreado,
				flujoDePrueba(`/FunctionType 4 /Domain [0 1 0 1] /Range [0 1 0 1 0 1]`, "{ 2 copy mul }")), 4)
			if s := despues.resolver(despues.paginas[0].dict["Resources"].(pdfDict)["Shading"].(pdfDict)["S"]); strings.Contains(string(serializarObjetoPDF(s)), "RGB") {
				t.Errorf("se queda en %v", s)
			}
		})
	}
}

// La función de cada color puede ser cosida con saltos: al muestrearla entera el salto se
// volvería una rampa.
func TestElSaltoDeUnDegradadoSigueSiendoSalto(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "/S sh", `/Resources << /Shading << /S << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0]
		/Function << /FunctionType 3 /Domain [0 1] /Bounds [0.5] /Encode [0 1 0 1] /Functions [
		<< /FunctionType 2 /Domain [0 1] /C0 [1 1 0] /C1 [1 1 0] /N 1 >> << /FunctionType 2 /Domain [0 1] /C0 [0 0 1] /C1 [0 0 1] /N 1 >>] >> >> >> >>`))
	out, _, err := PasarAGrisesPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	despues := reabrir(t, out)
	f := (&lienzo{d: despues}).funcion(despues.paginas[0].dict["Resources"].(pdfDict)["Shading"].(pdfDict)["S"].(pdfDict)["Function"], 0)
	if a, b := f.evaluar(0.4999)[0], f.evaluar(0.5001)[0]; a < 0.88 || b > 0.12 {
		t.Errorf("a los lados del salto da %v y %v", a, b)
	}
}

// Una franja fina de una función muestreada no se pierde al volver a muestrearla, ni el final.
func TestLasMuestrasDeUnaFuncion(t *testing.T) {
	t.Parallel()
	muestras := bytes.Repeat([]byte{255}, 3*1000)
	for _, i := range []int{401, 999} {
		copy(muestras[3*i:], []byte{255, 0, 0})
	}
	d := reabrir(t, pdfConContenido(t, "/S sh", `/Resources << /Shading << /S << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0] /Function 5 0 R >> >> >>`,
		flujoDePrueba(`/FunctionType 0 /Domain [0 1] /Range [0 1 0 1 0 1] /Size [1000] /BitsPerSample 8`, string(muestras))))
	out, _, err := PasarAGrisesPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	despues := reabrir(t, out)
	f := (&lienzo{d: despues}).funcion(despues.paginas[0].dict["Resources"].(pdfDict)["Shading"].(pdfDict)["S"].(pdfDict)["Function"], 0)
	for _, x := range []float64{401.0 / 999, 1} {
		if v := f.evaluar(x)[0]; v < 0.29 || v > 0.31 {
			t.Errorf("en %v da %v", x, v)
		}
	}
}

func TestLasImagenesEnGris(t *testing.T) {
	t.Parallel()
	const tinta = `[/Separation /Rojo /DeviceRGB ` + tintaRoja + `]`
	const paleta = `[/Indexed /DeviceRGB 3 <ff0000 00ff00 0000ff ffff00>]`
	rampa := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i * 7)
		}
		return string(b)
	}
	unGris := image.NewGray(image.Rect(0, 0, 32, 32))
	for i := range unGris.Pix {
		unGris.Pix[i] = byte(i / 4)
	}
	rgb := pixelesRGB8()
	lado := 0
	for lado*lado*3 < len(rgb) {
		lado++
	}
	for _, c := range []struct {
		nombre, dict, datos string
		igual               bool // las muestras, sin tocar
		filtro              string
		tolerancia          int
	}{
		{"rgb", fmt.Sprintf(`/Width %d /Height %d /BitsPerComponent 8 /ColorSpace /DeviceRGB`, lado, len(rgb)/3/lado), string(rgb), false, "FlateDecode", 1},
		{"rgb al revés", `/Width 8 /Height 8 /BitsPerComponent 8 /ColorSpace /DeviceRGB /Decode [1 0 0 1 0 1]`, rampa(192), false, "FlateDecode", 1},
		{"rgb con color transparente", `/Width 8 /Height 8 /BitsPerComponent 8 /ColorSpace /DeviceRGB /Mask [0 100 0 255 0 255]`, rampa(192), false, "FlateDecode", 1},
		{"paleta", `/Width 16 /Height 16 /BitsPerComponent 2 /ColorSpace ` + paleta, rampa(64), true, "", 1},
		{"paleta al revés", `/Width 16 /Height 16 /BitsPerComponent 2 /Decode [3 0] /ColorSpace ` + paleta, rampa(64), true, "", 1},
		{"tinta", `/Width 16 /Height 16 /BitsPerComponent 8 /ColorSpace ` + tinta, rampa(256), true, "", 1},
		{"tinta al revés", `/Width 16 /Height 16 /BitsPerComponent 4 /Decode [1 0] /ColorSpace ` + tinta, rampa(128), true, "", 1},
		{"tinta en jpeg", `/Width 32 /Height 32 /BitsPerComponent 8 /Filter /DCTDecode /ColorSpace ` + tinta, jpegDe(t, unGris, 95), true, "DCTDecode", 1},
		{"tinta de 16 bits", `/Width 8 /Height 16 /BitsPerComponent 16 /ColorSpace ` + tinta, rampa(256), false, "FlateDecode", 1},
		{"jpx", `/Width 37 /Height 29 /Filter /JPXDecode`, string(fixtureJPX(t, "teselas-lrcp.j2k")), false, "FlateDecode", 1},
		{"foto", `/Width 32 /Height 32 /BitsPerComponent 8 /Filter /DCTDecode /ColorSpace /DeviceRGB`, jpegDe(t, fotoDePrueba(32, 32), 90), false, "DCTDecode", 6},
		{"foto al revés", `/Width 32 /Height 32 /BitsPerComponent 8 /Filter /DCTDecode /ColorSpace /DeviceRGB /Decode [1 0 1 0 1 0]`, jpegDe(t, fotoDePrueba(32, 32), 90), false, "DCTDecode", 6},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			despues := pasadaAGrises(t, pdfConContenido(t, "0.7 g 0 0 100 100 re f q 90 0 0 90 5 5 cm /I Do Q", `/Resources << /XObject << /I 5 0 R >> >>`,
				flujoDePrueba(`/Type /XObject /Subtype /Image `+c.dict, c.datos)), c.tolerancia)
			st := despues.resolver(despues.paginas[0].dict["Resources"].(pdfDict)["XObject"].(pdfDict)["I"]).(*pdfStream)
			if igual := string(st.Raw) == c.datos; igual != c.igual {
				t.Errorf("las muestras siguen igual: %v", igual)
			}
			if st.Dict["Mask"] != nil {
				t.Error("queda el color transparente, que ya está en su máscara")
			}
			if f, _ := st.Dict["Filter"].(pdfName); string(f) != c.filtro {
				t.Errorf("sale con filtro %q", f)
			}
		})
	}
}

// El negro de imprenta de una imagen, negro del todo; el papel, blanco.
func TestElNegroDeUnaImagenDeImprenta(t *testing.T) {
	t.Parallel()
	d := reabrir(t, pdfConContenido(t, "/I Do", `/Resources << /XObject << /I 5 0 R >> >>`,
		flujoDePrueba(`/Type /XObject /Subtype /Image /Width 2 /Height 1 /BitsPerComponent 8 /ColorSpace /DeviceCMYK`, "\x00\x00\x00\xff\x00\x00\x00\x00")))
	out, _, err := PasarAGrisesPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	despues := reabrir(t, out)
	datos, err := despues.datosDeFlujo(despues.resolver(despues.paginas[0].dict["Resources"].(pdfDict)["XObject"].(pdfDict)["I"]).(*pdfStream))
	if err != nil || !bytes.Equal(datos, []byte{0, 255}) {
		t.Errorf("sale %v, %v", datos, err)
	}
}

// Una foto vuelta a guardar no pesa el triple ni se ve peor: con la calidad que traía.
func TestLaCalidadDeUnaFoto(t *testing.T) {
	t.Parallel()
	for _, q := range []int{30, 50, 75, 90, 95} {
		if got := calidadDeJPEG([]byte(jpegDe(t, fotoDePrueba(32, 32), q))); got < q-2 || got > q+2 {
			t.Errorf("guardada con %d se lee %d", q, got)
		}
	}
	if got := calidadDeJPEG([]byte("nada")); got != 90 {
		t.Errorf("sin tabla, %d", got)
	}
}

func TestLaMateDeUnaMascara(t *testing.T) {
	t.Parallel()
	datos := string(bytes.Repeat([]byte{200, 0, 0}, 16))
	d := reabrir(t, pdfConContenido(t, "90 0 0 90 5 5 cm /I Do", `/Resources << /XObject << /I 5 0 R >> >>`,
		flujoDePrueba(`/Type /XObject /Subtype /Image /Width 4 /Height 4 /BitsPerComponent 8 /ColorSpace /DeviceRGB /SMask 6 0 R`, datos),
		flujoDePrueba(`/Type /XObject /Subtype /Image /Width 4 /Height 4 /BitsPerComponent 8 /ColorSpace /DeviceGray /Matte [1 0 0]`, string(bytes.Repeat([]byte{128}, 16)))))
	out, _, err := PasarAGrisesPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	despues := reabrir(t, out)
	img := despues.resolver(despues.paginas[0].dict["Resources"].(pdfDict)["XObject"].(pdfDict)["I"]).(*pdfStream)
	mascara := despues.resolver(img.Dict["SMask"]).(*pdfStream)
	if m := (&lienzo{d: despues}).reales(mascara.Dict["Matte"]); !slices.Equal(m, []float64{0.3}) || len(mascara.Raw) != 16 {
		t.Errorf("la mate queda %v, y la máscara con %d bytes", m, len(mascara.Raw))
	}
}

func TestLosComentariosYCamposEnGris(t *testing.T) {
	t.Parallel()
	apariencia := flujoDePrueba(`/Type /XObject /Subtype /Form /BBox [0 0 20 20]`, "1 0 0 rg 0 0 20 20 re f")
	datos := pdfConCatalogo(t, `/AcroForm << /Fields [7 0 R] /DA (/Helv 0 Tf 0 0 1 rg) >>`, "", `/Annots [5 0 R 7 0 R 8 0 R 9 0 R 10 0 R]`,
		`<< /Type /Annot /Subtype /Square /Rect [10 10 30 30] /C [1 0 0] /IC [0 1 0] /AP << /N 6 0 R >> /DS (font: 9pt; color:#FF0000)
		 /RC (<p style="color:#00ff00">hola</p>) >>`,
		apariencia,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (a) /Rect [40 10 60 30] /MK << /BC [0 0 1] /BG [0 0 0 1] /CA (x) >> /DA (/Helv 9 Tf 0 1 0 rg) /AP << /N << /Si 6 0 R >> >> /AS /Si >>`,
		`<< /Type /Annot /Subtype /Highlight /Rect [70 10 90 30] /QuadPoints [70 30 90 30 70 10 90 10] >>`,
		`<< /Type /Annot /Subtype /Link /Rect [70 50 90 70] /C [] /Border [0 0 0] >>`,
		`<< /Type /Annot /Subtype /Highlight /Rect [70 10 90 30] /C [0 1 0] /QuadPoints [70 30 90 30 70 10 90 10] >>`)
	d := reabrir(t, datos)
	out, quedan, err := PasarAGrisesPDF(d)
	if err != nil || len(quedan) > 0 {
		t.Fatal(quedan, err)
	}
	despues := reabrir(t, out)
	texto := func(i int) string {
		return string(serializarObjetoPDF(despues.resolver(despues.paginas[0].dict["Annots"].(pdfArray)[i])))
	}
	for i, quiero := range [][]string{
		{"/C [0.3]", "/IC [0.59]", "color:#4d4d4d)", "color:#969696"},
		{"/BC [0.11]", "/BG [0]", "/CA (x)", "0.59 g"},
		{"/C [0.89]"},
		{"/C []"},
		{"/C [0.59]"},
	} {
		for _, q := range quiero {
			if !strings.Contains(texto(i), q) {
				t.Errorf("la %d no lleva %q: %s", i, q, texto(i))
			}
		}
	}
	if f := string(serializarObjetoPDF(despues.resolver(despues.catalogo()["AcroForm"]))); !strings.Contains(f, "0.11 g") {
		t.Errorf("el formulario queda %s", f)
	}
	for i := range 4 {
		p := pintada(t, despues, 0)
		if c := p.RGBAAt(40+60*(i%2), 160); c.R != c.G || c.R > 90 {
			t.Errorf("la apariencia se ve %v", c)
		}
	}
}

// Una curva de transferencia por tinta tiñe hasta el gris: queda una sola.
func TestLasCurvasPorTinta(t *testing.T) {
	t.Parallel()
	const recta, alReves = `<< /FunctionType 2 /Domain [0 1] /N 1 >>`, `<< /FunctionType 2 /Domain [0 1] /C0 [1] /C1 [0] /N 1 >>`
	d := reabrir(t, pdfConContenido(t, "/G gs", `/Resources << /ExtGState << /G << /TR2 [`+alReves+recta+recta+recta+`] /TR /Identity >> >> >>`))
	out, quedan, err := PasarAGrisesPDF(d)
	if err != nil || len(quedan) > 0 {
		t.Fatal(quedan, err)
	}
	despues := reabrir(t, out)
	g := despues.paginas[0].dict["Resources"].(pdfDict)["ExtGState"].(pdfDict)["G"].(pdfDict)
	f := (&lienzo{d: despues}).funcion(g["TR2"], 0)
	if f == nil || f.tipo != 0 || f.evaluar(1)[0] < 0.69 || f.evaluar(1)[0] > 0.71 || g["TR"] != pdfName("Identity") {
		t.Errorf("queda %v", g)
	}
}

// Lo que no se sabe convertir se dice, con su página, y se deja como estaba.
func TestLoQueNoSePasaAGrises(t *testing.T) {
	t.Parallel()
	rota := flujoDePrueba(`/Type /XObject /Subtype /Image /Width 8 /Height 8 /BitsPerComponent 8 /ColorSpace /DeviceRGB /Filter /DCTDecode`, "esto no es un jpeg")
	con := func(recursos string) string { return `/Resources << ` + recursos + ` >>` }
	for nombre, c := range map[string][]string{
		"imagen rota":      {"/I Do", con(`/XObject << /I 5 0 R >>`), rota},
		"en un formulario": {"/F Do", con(`/XObject << /F 6 0 R >>`), rota, flujoDePrueba(`/Subtype /Form /BBox [0 0 9 9] /Resources << /XObject << /I 5 0 R >> >>`, "/I Do")},
		"degradado":        {"/S sh", con(`/Shading << /S << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 9 9] /Function [<< /FunctionType 2 /Domain [0 1] /N 1 >>] >> >>`)},
		"cosida":           {"/S sh", con(`/Shading << /S << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 9 9] /Function << /FunctionType 3 /Domain [0 1] /Bounds [0.5] /Encode [0 1 0 1] /Functions [` + tintaRoja + ` null] >> >> >>`)},
		"malla":            {"/S sh", con(`/Shading << /S 5 0 R >>`), flujoDePrueba(`/ShadingType 4 /ColorSpace /DeviceRGB /BitsPerCoordinate 8`, "x")},
		"en línea":         {"BI /W 1 /H 1 /CS /RGB /BPC 8 /F /DCT ID nada EI", ""},
		"transparente":     {"BI /W 2 /H 1 /CS /RGB /BPC 8 /Mask [0 9 0 9 0 9] /F /AHx ID 000000ff0000> EI", ""},
		"otra medida":      {"/I Do", con(`/XObject << /I 5 0 R >>`), flujoDePrueba(`/Subtype /Image /Width 74 /Height 58 /Filter /JPXDecode`, string(fixtureJPX(t, "teselas-lrcp.j2k")))},
		"tres dimensiones": {"", `/Annots [<< /Type /Annot /Subtype /3D /Rect [0 0 9 9] >>]`},
		"curvas":           {"/G gs", con(`/ExtGState << /G << /TR [<< /FunctionType 2 /Domain [0 1] /N 1 >> null null null] >> >>`)},
		"contenido":        {"", `/Contents 5 0 R`, flujoDePrueba(`/Filter /Inventado`, "1 0 0 rg")},
	} {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			d := reabrir(t, pdfConContenido(t, c[0], c[1], c[2:]...))
			out, quedan, err := PasarAGrisesPDF(d)
			if err != nil || !slices.Equal(quedan, []int{0}) {
				t.Fatalf("quedan %v, %v", quedan, err)
			}
			reabrir(t, out)
		})
	}
	d := xfaDinamico(t, `[(template) 5 0 R]`, flujoDe(`<template xmlns="http://www.xfa.org/schema/xfa-template/3.3/"><subform name="f"><field name="a"><ui><textEdit/></ui></field></subform></template>`))
	out, quedan, err := PasarAGrisesPDF(d)
	if err != nil || !slices.Equal(quedan, []int{0}) || reabrir(t, out).FormularioXFA() != XFADinamico {
		t.Errorf("de un XFA dinámico quedan %v, %v", quedan, err)
	}
}

func TestPasarAGrisesUnFirmado(t *testing.T) {
	e := nuevoEscenario(t)
	ana := e.firmantes.emitir(t, "Ana Pérez", time.Now().Add(-time.Hour), time.Now().Add(365*24*time.Hour))
	d := reabrir(t, firmarPara(t, docDePrueba(t, "contrato"), ana, nil))
	if _, _, err := PasarAGrisesPDF(d); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("sin preguntar da %v", err)
	}
	d.PermitirInvalidarFirmas()
	if _, _, err := PasarAGrisesPDF(d); err != nil {
		t.Error(err)
	}
}

// Lo que ya era gris no se toca, ni sus imágenes ni su letra.
func TestLoGrisSeQuedaComoEstaba(t *testing.T) {
	t.Parallel()
	const contenido = "0.3 g 0 0 10 10 re f 0.5 G /I Do /M Do" // la máscara lleva un espacio que no le toca
	muestras := hex.EncodeToString([]byte("0123456789abcdef"))
	d := reabrir(t, pdfConContenido(t, contenido, `/Resources << /XObject << /I 5 0 R /M 6 0 R >> /ColorSpace << /DefaultGray [/CalGray << /WhitePoint [0.95 1 1.09] >>] >> >>`,
		flujoDePrueba(`/Type /XObject /Subtype /Image /Width 4 /Height 8 /BitsPerComponent 8 /ColorSpace /DeviceGray`, muestras),
		flujoDePrueba(`/Type /XObject /Subtype /Image /Width 8 /Height 32 /ImageMask true /ColorSpace /DeviceRGB`, muestras)))
	out, quedan, err := PasarAGrisesPDF(d)
	if err != nil || len(quedan) > 0 {
		t.Fatal(quedan, err)
	}
	despues := reabrir(t, out)
	if c, _ := despues.contenidoDePagina(despues.paginas[0]); strings.TrimSpace(string(c)) != contenido {
		t.Errorf("el contenido sale %q", c)
	}
	if n := bytes.Count(out, []byte(muestras)); n != 2 {
		t.Errorf("salen %d de las 2 imágenes sin tocar", n)
	}
	if bytes.Contains(out, []byte("Indexed")) {
		t.Error("una imagen gris sale con una paleta")
	}
	if !bytes.Contains(out, []byte("DefaultGray")) {
		t.Error("se ha quitado el gris por defecto, que no tiñe")
	}
}
