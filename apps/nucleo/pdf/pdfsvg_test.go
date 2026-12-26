// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// helveticaSuelta es una /F1 sin incrustar.
const helveticaSuelta = `/Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >> >>`

// avanceEnSVG es lo que avanza, en milésimas de em, el glifo que pinta ese carácter.
func avanceEnSVG(t *testing.T, svg string, runa rune) float64 {
	t.Helper()
	cara, err := sfnt.Parse(extraerFontFaceSVG(t, svg))
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	gid, err := cara.GlyphIndex(&buf, runa)
	if err != nil || gid == 0 {
		t.Fatalf("sin glifo para %U: %v", runa, err)
	}
	a, err := cara.GlyphAdvance(&buf, gid, fixed.I(1000), font.HintingNone)
	if err != nil {
		t.Fatal(err)
	}
	return float64(a) / 64
}

// Un glifo con dos códigos avanza lo que mide el que se usa. El guion de casi cualquier
// documento de LaTeX está en el 45 y en el 173, y el 173 cae fuera de /Widths: su cero pisaba
// los 333 del otro, y el navegador deformaba las letras de al lado para cuadrar la línea.
func TestUnGlifoConDosCodigosConservaSuAvance(t *testing.T) {
	t.Parallel()
	otf, ok := (&fuentePDF{}).envolverCFF(cffDePrueba())
	if !ok {
		t.Fatal("envolverCFF")
	}
	svg := renderizar(t, pdfConContenido(t, "BT /F1 20 Tf 10 50 Td (A) Tj ET",
		`/Resources << /Font << /F1 5 0 R >> >>`,
		`<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+X /FirstChar 65 /LastChar 65 /Widths [333] /FontDescriptor 6 0 R /Encoding << /Type /Encoding /Differences [65 /A 173 /A] >> >>`,
		`<< /Type /FontDescriptor /FontName /ABCDEF+X /Flags 4 /FontBBox [0 0 1000 1000] /ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile3 7 0 R >>`,
		fmt.Sprintf("<< /Subtype /OpenType /Length %d >>\nstream\n%s\nendstream", len(otf), otf)))
	if a := avanceEnSVG(t, svg, primeraRunaSVG); math.Abs(a-333) > 0.2 {
		t.Errorf("avanza %v; quería 333", a)
	}
}

// La letra sin incrustar se ve con la del motor, no con la que haya en cada equipo, y lo que
// se selecciona va aparte y transparente.
func TestLaLetraDeLaPagina(t *testing.T) {
	t.Parallel()
	svg := renderizar(t, pdfConContenido(t, "1 0 0 rg BT /F1 20 Tf 10 50 Td (Hola) Tj ET", `/Resources << `+helveticaSuelta+` >>`))
	dibujo := despuesDeDefs(svg)
	visto := regexp.MustCompile(`<text aria-hidden="true" class="(sypdf-[0-9a-f]{16}-p1-)v" transform="matrix\(1 0 0 1 10 50\)" font-size="20" fill="#ff0000">([^<]*)</text>`).FindStringSubmatch(dibujo)
	if len(visto) != 3 || visto[2] != "\ue000\ue001\ue002\ue003" {
		t.Fatalf("lo que se ve no va en la letra de la página: %s", dibujo)
	}
	if !strings.Contains(svg, `@font-face{font-family:"`+visto[1]+`"`) || !strings.Contains(svg, "."+visto[1]+"t{") {
		t.Error("faltan la letra o las reglas de la página")
	}
	if i, j := strings.Index(dibujo, visto[0]), strings.Index(dibujo, `<g class="`+visto[1]+`t"`); i < 0 || j < i || !strings.Contains(dibujo[j:], ">Hola</tspan></text>") {
		t.Error("el texto que se selecciona no va encima de lo que se ve")
	}
	// Las anchuras son las del PDF: la «o» mide 556 en Helvetica.
	if a := avanceEnSVG(t, svg, primeraRunaSVG+1); math.Abs(a-556) > 0.2 {
		t.Errorf("la «o» avanza %v", a)
	}
}

// Con espacio entre letras cada glifo lleva su sitio: repartirlo en su anchura los deformaba.
// Y uno de tamaño negativo va dado la vuelta.
func TestCadaGlifoEnSuSitio(t *testing.T) {
	t.Parallel()
	recursos := `/Resources << ` + helveticaSuelta + ` >>`
	sitios := func(contenido string) (xs []float64, svg string) {
		svg = renderizar(t, pdfConContenido(t, contenido, recursos))
		m := regexp.MustCompile(`aria-hidden="true"[^>]* x="([^"]*)" y="([^"]*)"`).FindStringSubmatch(despuesDeDefs(svg))
		if m == nil {
			return nil, svg
		}
		for _, s := range strings.Fields(m[1]) {
			x, _ := strconv.ParseFloat(s, 64)
			xs = append(xs, x)
		}
		return xs, svg
	}
	if xs, _ := sitios("BT /F1 10 Tf 10 50 Td (oo) Tj ET"); xs != nil {
		t.Errorf("sin espacio extra lleva sitios: %v", xs)
	}
	if xs, _ := sitios("BT /F1 10 Tf 2 Tc 10 50 Td (oo) Tj ET"); len(xs) != 2 || math.Abs(xs[1]-7.56) > 0.01 {
		t.Errorf("con dos puntos entre letras van en %v", xs)
	}
	if _, svg := sitios("BT /F1 -10 Tf 60 50 Td (oo) Tj ET"); !strings.Contains(svg, `transform="matrix(-1 0 0 -1 60 50)" font-size="10"`) {
		t.Errorf("con tamaño negativo no va dado la vuelta: %s", despuesDeDefs(svg))
	}
}

// El tamaño va en puntos de la página: Chromium no pinta una letra de 56 000 aunque la matriz
// la deje en 16.
func TestElTamanoDeLaLetraVaEnPuntosDeLaPagina(t *testing.T) {
	t.Parallel()
	svg := renderizar(t, pdfConContenido(t, "BT /F1 50000 Tf 0.0004 0 0 0.0004 10 50 Tm (oo) Tj ET", `/Resources << `+helveticaSuelta+` >>`))
	if !strings.Contains(svg, `transform="matrix(1 0 0 1 10 50)" font-size="20"`) {
		t.Error(despuesDeDefs(svg))
	}
}

// El límite de inglete de SVG es 4 y el de PDF, 10: un pico de razón 6 sale entero.
func TestElIngletePorDefectoEsElDePDF(t *testing.T) {
	t.Parallel()
	svg := renderizar(t, pdfConContenido(t, "10 w 10 10 m 90 20 l 10 30 l S", ""))
	if cabeza, _, _ := strings.Cut(svg, ">"); !strings.Contains(cabeza, ` stroke-miterlimit="10"`) {
		t.Errorf("la raíz no lo lleva: %s", cabeza)
	}
	svg = renderizar(t, pdfConContenido(t, "/G gs 10 w 10 10 m 90 20 l 10 30 l S", `/Resources << /ExtGState << /G << /ML 2 >> >> >>`))
	if !strings.Contains(despuesDeDefs(svg), ` stroke-miterlimit="2"`) {
		t.Errorf("no hace caso al /ML: %s", despuesDeDefs(svg))
	}
}

// Un subcamino que se cierra donde empieza no pinta su remate, como en PDFium
// (LineCap-Degenerate.pdf de pdf-differences); una línea de largo cero, sí.
func TestUnTrazoDeLargoCeroNoSePinta(t *testing.T) {
	t.Parallel()
	for contenido, quiero := range map[string]bool{"1 J 9 w 50 50 m h S": false, "1 J 9 w 50 50 m 50 50 l S": true} {
		datos := pdfConContenido(t, contenido, "")
		if hay := strings.Contains(despuesDeDefs(renderizar(t, datos)), "<path"); hay != quiero {
			t.Errorf("%s: en el SVG %v", contenido, hay)
		}
		if hay := pixelesOscuros(pintadaRGBA(t, datos)) > 0; hay != quiero {
			t.Errorf("%s: en el PNG %v", contenido, hay)
		}
	}
}

// Una raya discontinua curva conserva sus huecos con unión redonda: cada quiebro rellena su
// cuña y no un disco.
func TestUnaCurvaDiscontinuaConservaSusHuecos(t *testing.T) {
	t.Parallel()
	pinta := func(union string) int {
		return pixelesOscuros(pintadaRGBA(t, pdfConContenido(t, union+" j 10 w [4 3] 0 d 10 10 m 10 60 40 90 90 90 c S", "")))
	}
	if inglete, redonda := pinta("0"), pinta("1"); redonda > inglete*11/10 {
		t.Errorf("con unión redonda pinta %d; en inglete, %d", redonda, inglete)
	}
}

// Una línea que vuelve sobre sí misma acaba en redondo con unión redonda, aunque no lleve remate.
func TestLaMediaVueltaAcabaEnRedondo(t *testing.T) {
	t.Parallel()
	img := pintadaRGBA(t, pdfConContenido(t, "1 j 20 w 20 50 m 60 50 l 20 50 l S", ""))
	if c := img.RGBAAt(65*img.Rect.Dx()/100, img.Rect.Dy()/2); c.R > 40 {
		t.Errorf("la punta sale %v", c)
	}
}

// Un contorno y un patrón van como trazados: el grosor es de la página y no lo escala la
// matriz de texto.
func TestTextoConContornoVaComoTrazado(t *testing.T) {
	t.Parallel()
	svg := renderizar(t, pdfConContenido(t, "2 w 1 0 0 RG BT 1 Tr /F1 1 Tf 40 0 0 40 10 30 Tm (o) Tj ET", `/Resources << `+helveticaSuelta+` >>`))
	if !regexp.MustCompile(`<path aria-hidden="true" d="M[^"]*Z"[^>]* fill="none" stroke="#ff0000" stroke-width="2"`).MatchString(svg) {
		t.Errorf("el contorno no es de dos puntos: %s", despuesDeDefs(svg))
	}
}

// Lo que se funde sale de sus recortes, que en SVG aíslan: un resaltado «Multiply» dentro de
// uno tapaba el texto. Los recortes van dentro de su grupo y se vuelven a abrir detrás.
func TestLoQueSeFundeSaleDeSusRecortes(t *testing.T) {
	t.Parallel()
	dibujo := despuesDeDefs(renderizar(t, pdfConContenido(t,
		"q 0 0 90 90 re W n 0 0 80 80 re W n /M gs 1 1 0 rg 10 10 50 20 re f 0 0 1 rg /N gs 5 5 9 9 re f Q",
		`/Resources << /ExtGState << /M << /BM /Multiply >> /N << /BM /Normal >> >> >>`)))
	forma := regexp.MustCompile(`url\(#[^)]*rec(\d+)\)|<path [^>]*>|\s+`).ReplaceAllStringFunc(dibujo, func(s string) string {
		switch {
		case strings.HasPrefix(s, "<path"):
			return "P"
		case strings.HasPrefix(s, "url"):
			return s[strings.Index(s, "rec")+3 : len(s)-1]
		}
		return " "
	})
	quiero := `<g style="isolation:isolate"><g clip-path="1"><g clip-path="2"></g></g>` +
		`<g style="mix-blend-mode:multiply"><g clip-path="1"><g clip-path="2">P </g></g></g> ` +
		`<g clip-path="1"><g clip-path="2">P </g></g></g></svg>`
	if forma = strings.TrimSpace(forma); forma != quiero {
		t.Errorf("sale\n%s\nquería\n%s", forma, quiero)
	}
}

// Un grupo de transparencia con modo hace lo mismo, y deja los recortes como estaban.
func TestUnGrupoQueSeFundeSaleDeSusRecortes(t *testing.T) {
	t.Parallel()
	contenido := "1 0 0 rg 0 0 60 100 re f"
	dibujo := despuesDeDefs(renderizar(t, pdfConContenido(t, "q 0 0 90 90 re W n /M gs /F0 Do /N gs 5 5 9 9 re f Q",
		`/Resources << /XObject << /F0 5 0 R >> /ExtGState << /M << /BM /Multiply >> /N << /BM /Normal >> >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /I true >> /Length "+
			strconv.Itoa(len(contenido))+" >>\nstream\n"+contenido+"\nendstream")))
	i := strings.Index(dibujo, "mix-blend-mode:multiply")
	if i < 0 {
		t.Fatalf("no se funde: %s", dibujo)
	}
	if antes := dibujo[:i]; strings.Count(antes, "<g ")-strings.Count(antes, "</g>") != 2 {
		// El grupo de la página y él: ningún recorte lo envuelve.
		t.Errorf("va dentro de un recorte: %s", dibujo)
	}
	grupo, despues, _ := strings.Cut(dibujo[i:], "</g></g>")
	if !strings.Contains(grupo, "clip-path=") || !strings.Contains(despues, "clip-path=") {
		t.Errorf("dentro o después de él se pierde el recorte: %s", dibujo)
	}
	if strings.Count(dibujo, "<g ") != strings.Count(dibujo, "</g>") {
		t.Errorf("quedan grupos abiertos: %s", dibujo)
	}
}

// Lo que SVG no sabe pintar igual va pintado por el motor, con su texto encima.
func TestPaginaPintada(t *testing.T) {
	t.Parallel()
	axial := func(extra string) string {
		return `/Shading << /S << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [0 0 100 0] ` + extra +
			` /Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> >> >>`
	}
	radial := func(coords string) string {
		return `/Shading << /S << /ShadingType 3 /ColorSpace /DeviceRGB /Coords [` + coords + `] /Extend [true true]` +
			` /Function << /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >> >> >>`
	}
	for _, c := range []struct {
		nombre, contenido, recursos string
		pintada                     bool
	}{
		{"liso", "1 0 0 rg 0 0 50 50 re f", "", false},
		{"axial sin función", "/S sh", strings.Replace(axial("/Extend [true true]"), "/Function ", "/Nada ", 1), true},
		{"axial entero", "/S sh", axial("/Extend [true true]"), false},
		{"axial sin extender", "/S sh", axial(""), true},
		{"axial con caja", "/S sh", axial("/Extend [true true] /BBox [0 0 50 50]"), true},
		{"radial con uno dentro de otro", "/S sh", radial("50 50 0 50 50 40"), false},
		{"radial hacia dentro", "/S sh", radial("50 50 40 50 50 0"), true},
		{"máscara suave", "/G gs 0 0 50 50 re f", `/ExtGState << /G << /SMask << /S /Luminosity /G 5 0 R >> >> >>`, true},
		{"sin máscara", "/G gs 0 0 50 50 re f", `/ExtGState << /G << /SMask /None >> >>`, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			svg := renderizar(t, pdfConContenido(t, c.contenido+" BT /F1 10 Tf 10 50 Td (Hola) Tj ET", `/Resources << `+helveticaSuelta+c.recursos+` >>`,
				"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /CS /DeviceGray >> /Length 0 >>\nstream\n\nendstream"))
			if p := strings.Contains(svg, "data-mapa="); p != c.pintada {
				t.Errorf("pintada: %v; quería %v", p, c.pintada)
			}
			if !strings.Contains(seCopia(t, svg), "Hola") {
				t.Error("el texto no se puede seleccionar")
			}
			if c.pintada && strings.Contains(despuesDeDefs(svg), "aria-hidden") {
				t.Error("además de pintada lleva el dibujo")
			}
			if hay := strings.Contains(svg, "@font-face"); hay == c.pintada {
				t.Errorf("lleva la fuente: %v", hay)
			}
		})
	}
	// La escala que pide quien la enseña es la del mapa: el doble de píxeles por punto.
	d, err := LeerPDF(pdfConContenido(t, "/S sh", `/Resources << `+axial("")+` >>`))
	if err != nil {
		t.Fatal(err)
	}
	svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{Escala: 1.5})
	if err != nil {
		t.Fatal(err)
	}
	if b := mapaDelSVG(t, svg).Bounds(); b.Dx() != 300 || !strings.Contains(svg, `data-mapa="3"`) {
		t.Errorf("a 1,5 mide %d; quería 300", b.Dx())
	}
}

// Una página pintada con una foto grande va en JPEG; un dibujo, en PNG aunque sea grande.
func TestMosaicosYExtraccionVanPintados(t *testing.T) {
	t.Parallel()
	flujo := func(dict, contenido string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(contenido), contenido)
	}
	for _, c := range []struct {
		nombre, contenido, objeto string
		pintada                   bool
	}{
		{"plantilla de un color", "50 0 0 50 0 0 cm BI /IM true /W 8 /H 1 /BPC 1 ID U EI", "null", false},
		{
			"plantilla con mosaico", "/Pattern cs /P scn 50 0 0 50 0 0 cm BI /IM true /W 8 /H 1 /BPC 1 ID U EI",
			flujo("/Type /Pattern /PatternType 1 /PaintType 1 /TilingType 1 /BBox [0 0 4 4] /XStep 4 /YStep 4 /Resources << >>", "1 0 0 rg 0 0 2 4 re f"), true,
		},
		{"grupo", "/G gs /F0 Do", flujo("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency >>", "0 0 9 9 re f"), false},
		{"grupo de extracción", "/G gs /F0 Do", flujo("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Group << /S /Transparency /K true >>", "0 0 9 9 re f"), true},
	} {
		svg := renderizar(t, pdfConContenido(t, c.contenido, `/Resources << /Pattern << /P 5 0 R >> /XObject << /F0 5 0 R >> /ExtGState << /G << /ca .5 >> >> >>`, c.objeto))
		if p := strings.Contains(svg, "data-mapa="); p != c.pintada {
			t.Errorf("%s: pintada %v; quería %v", c.nombre, p, c.pintada)
		}
	}
}

func TestLaPaginaPintadaPesaPoco(t *testing.T) {
	t.Parallel()
	foto := image.NewRGBA(image.Rect(0, 0, 1000, 1000))
	x := uint32(1)
	for i := range foto.Pix {
		x = x*1664525 + 1013904223
		foto.Pix[i] = uint8(i/4000%256) ^ uint8(x>>28) //nolint:gosec // G115: a propósito
		if i%4 == 3 {
			foto.Pix[i] = 255
		}
	}
	if tipo, datos, err := comoImagenLigera(foto); err != nil || tipo != "jpeg" || len(datos) > 1<<20 {
		t.Errorf("la foto va en %s de %d bytes (%v)", tipo, len(datos), err)
	}
	if tipo, _, err := comoImagenLigera(image.NewRGBA(image.Rect(0, 0, 3000, 3000))); err != nil || tipo != "png" {
		t.Errorf("la hoja lisa va en %s (%v)", tipo, err)
	}
}

// Un degradado a franjas lleva las paradas que hacen falta, y uno liso, solo las suyas.
func TestLasParadasDeUnDegradado(t *testing.T) {
	t.Parallel()
	paradas := func(funcion string) int {
		return strings.Count(renderizar(t, pdfConContenido(t, "/S sh", `/Resources << /Shading << /S << /ShadingType 2 /ColorSpace /DeviceGray /Coords [0 0 100 0] /Extend [true true] /Function `+funcion+` >> >> >>`,
			"<< /FunctionType 4 /Domain [0 1] /Range [0 1] /Length 33 >>\nstream\n{ 7200 mul sin 2 div 0.5 add }    \nendstream")), "<stop ")
	}
	if n := paradas("<< /FunctionType 2 /Domain [0 1] /C0 [0] /C1 [1] /N 1 >>"); n != 2 {
		t.Errorf("uno liso lleva %d paradas", n)
	}
	if n := paradas("5 0 R"); n < 80 {
		t.Errorf("veinte ondas llevan %d paradas", n)
	}
}

// El navegador lee el JPEG sin lo que lo cambiaría —el perfil de color y la orientación de la
// cámara—, y uno que no leería va decodificado.
func TestJPEGParaElNavegador(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	dibujo := image.NewGray(image.Rect(0, 0, 40, 40))
	for i := range dibujo.Pix {
		dibujo.Pix[i] = uint8(i * i % 251) //nolint:gosec // G115: < 251
	}
	if err := jpeg.Encode(&b, dibujo, nil); err != nil {
		t.Fatal(err)
	}
	foto := b.Bytes()
	conMeta := slices.Concat(foto[:2], []byte("\xFF\xE1\x00\x08Exif\x00\x00"), foto[2:])
	if limpio, sano := jpegParaNavegador(conMeta); !sano || !bytes.Equal(limpio, foto) {
		t.Errorf("sano %v; quedan %d bytes de %d", sano, len(limpio), len(foto))
	}
	for nombre, danado := range map[string][]byte{
		"cortado": foto[:len(foto)-40], "con basura delante": append([]byte("xx"), foto...),
		"con una marca en los datos": slices.Concat(foto[:len(foto)-20], []byte{0xFF, 0x01}, foto[len(foto)-20:]),
	} {
		if _, sano := jpegParaNavegador(danado); sano {
			t.Errorf("%s se da por sano", nombre)
		}
	}
	svg := renderizar(t, pdfConContenido(t, "80 0 0 80 10 10 cm /I Do", `/Resources << /XObject << /I 5 0 R >> >>`,
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 40 /Height 40 /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n%s\nendstream", len(foto)-40, foto[:len(foto)-40])))
	if strings.Contains(svg, "image/jpeg") || !strings.Contains(svg, "image/png") {
		t.Error("un JPEG cortado va tal cual al navegador")
	}
}

// Una línea fina no baja de un píxel, esté a la escala que esté.
func TestUnaLineaFinaNoBajaDeUnPixel(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ contenido, regla string }{
		{"0.25 w 10 10 m 90 10 l S", "stroke-width:max(0.25px,calc(var(--sypdf-px,.5px)/1))"},
		{"0.01 0 0 0.01 0 0 cm 25 w 1000 1000 m 9000 1000 l S", "stroke-width:max(25px,calc(var(--sypdf-px,.5px)/0.01))"},
		{"2 w 10 10 m 90 10 l S", ""},
	} {
		svg := renderizar(t, pdfConContenido(t, c.contenido, ""))
		if c.regla == "" && strings.Contains(svg, "stroke-width:") || !strings.Contains(svg, c.regla) {
			t.Errorf("%s: %s", c.contenido, svg)
		}
	}
}

// Con las líneas finas, los trazos de la página miden un píxel a cualquier ampliación; los de una
// letra dibujada —aquí, el grosor que lleva la página— y los de un comentario, lo suyo.
func TestLasLineasFinasSonDeUnPixel(t *testing.T) {
	t.Parallel()
	flujo := func(entradas, dibujo string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", entradas, len(dibujo), dibujo)
	}
	d := reabrir(t, pdfConContenido(t,
		"8 w 10 80 m 30 80 l S 1 0 0 RG 40 70 20 20 re B 0 0 0 RG BT /T 1 Tf 70 80 Td (a) Tj ET 10 50 m 30 50 l S",
		`/Annots [5 0 R] /Resources << /Font << /T 7 0 R >> >>`,
		`<< /Type /Annot /Subtype /Square /Rect [70 10 90 30] /AP << /N 6 0 R >> >>`,
		flujo("/Type /XObject /Subtype /Form /BBox [0 0 20 20]", "8 w 0 10 m 20 10 l S"),
		"<< /Type /Font /Subtype /Type3 /FontBBox [0 0 20 20] /FontMatrix [1 0 0 1 0 0] /CharProcs << /a 8 0 R >> "+
			"/Encoding << /Differences [97 /a] >> /FirstChar 97 /LastChar 97 /Widths [20] >>",
		flujo("", "20 0 d0 0 0 m 20 0 l S")))
	for _, c := range []struct {
		lineas string
		escala int
		mide   [5]int
	}{{"", 1, [5]int{8, 8, 8, 8, 8}}, {"", 4, [5]int{32, 32, 32, 32, 32}}, {"finas", 1, [5]int{1, 1, 8, 1, 8}}, {"finas", 4, [5]int{1, 1, 32, 1, 32}}} {
		campos := map[string]string{"formato": "png", "escala": strconv.Itoa(c.escala), "lineas": c.lineas}
		v, err := RenderView(t.Context(), d, campos)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(v.Data))
		if err != nil {
			t.Fatal(err)
		}
		// La línea, el borde de abajo del recuadro, la letra, otra línea tras ella y el comentario.
		for i, en := range [5][3]int{{20, 10, 30}, {50, 20, 40}, {80, 10, 30}, {20, 40, 60}, {80, 70, 90}} {
			tinta := 0. // entre dos píxeles, medio en cada uno
			for y := en[1] * c.escala; y < en[2]*c.escala; y++ {
				r, g, _, _ := img.At(en[0]*c.escala, y).RGBA()
				if i == 1 {
					tinta += float64(r) - float64(g)
				} else {
					tinta += 0xFFFF - float64(r)
				}
			}
			if mide := int(math.Round(tinta / 0xFFFF)); mide != c.mide[i] {
				t.Errorf("lineas=%q a ×%d: la %d mide %d y no %d", c.lineas, c.escala, i, mide, c.mide[i])
			}
		}
	}
	v, err := RenderView(t.Context(), d, map[string]string{"lineas": "finas"})
	if err != nil {
		t.Fatal(err)
	}
	if svg := string(v.Data); strings.Count(svg, `stroke-width="0"`) != 3 || strings.Count(svg, `stroke-width="8"`) != 2 || strings.Count(svg, "max(0px,calc(var(--sypdf-px,.5px)/1))") != 1 {
		t.Errorf("el SVG: %s", despuesDeDefs(svg))
	}
	if _, err := RenderView(t.Context(), d, map[string]string{"lineas": "gruesas"}); err == nil {
		t.Error("vale cualquier cosa")
	}
}

// Un dibujo hecho en el cuadrado unidad conserva sus milésimas de punto, y una matriz muy
// pequeña, sus cifras.
func TestLasCoordenadasGuardanSuPrecision(t *testing.T) {
	t.Parallel()
	svg := renderizar(t, pdfConContenido(t, "q 600 0 0 600 0 0 cm 0.12345 0.5 m 0.2 0.6 l 0.3 0.1 l f Q q 0.01234 0 0 0.01234 0 0 cm 0 0 900 900 re f Q", ""))
	if enorme := renderizar(t, pdfConContenido(t, "0 0 m 340000000000000000000000000000000000000.0 50 l 50 50 l f", "")); !strings.Contains(enorme, "L16777216 50") {
		t.Errorf("una coordenada enorme no va al borde: %s", despuesDeDefs(enorme))
	}
	for _, quiero := range []string{"M0.12345 ", "matrix(0.01234 0 0 -0.01234 "} {
		if !strings.Contains(svg, quiero) {
			t.Errorf("falta %q: %s", quiero, despuesDeDefs(svg))
		}
	}
}

// Un QR a un píxel por módulo se amplía sin emborronar; una foto, suavizada.
func TestImagenAmpliadaNitida(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lado   int
		extra  string
		nitida bool
	}{{4, "", true}, {60, "", false}, {4, "/Interpolate true", false}} {
		lado, nitida := c.lado, c.nitida
		datos := strings.Repeat("\x80", lado*lado)
		svg := renderizar(t, pdfConContenido(t, "80 0 0 80 10 10 cm /I Do", `/Resources << /XObject << /I 5 0 R >> >>`,
			fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 %s /Length %d >>\nstream\n%s\nendstream", lado, lado, c.extra, len(datos), datos)))
		if strings.Contains(svg, "image-rendering:pixelated") != nitida {
			t.Errorf("de %d píxeles de lado %s, nítida: %v", lado, c.extra, !nitida)
		}
	}
}

// Los glifos de una fuente del sistema van como dibujos sueltos: se pinta con ella, no se
// reparte.
func TestGlifosDelSistemaComoDibujos(t *testing.T) {
	conDirectoriosFuentes(t, carpetaConFuentes(t, map[string][]byte{"zq.ttf": conTablaName(t, goregular.TTF, "Zq", "Regular")}))
	svg := renderizar(t, pdfFuenteSimple(t, "Zq", "", nil))
	id := regexp.MustCompile(`<path id="([^"]+g\d+)" d="M`).FindStringSubmatch(svg)
	if len(id) != 2 || !strings.Contains(despuesDeDefs(svg), `<use href="#`+id[1]+`" transform="matrix(`) {
		t.Errorf("no van como dibujos: %s", despuesDeDefs(svg))
	}
}
