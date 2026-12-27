// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de la capa de texto de un escaneo. Lo que hay que comprobar es la
// promesa entera: el documento se puede BUSCAR y se ve EXACTAMENTE IGUAL. Si
// falla la segunda mitad, la herramienta estropea el documento.
package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestCapaDeTextoSeBuscaYNoSeVe(t *testing.T) {
	// Un «escaneo»: una página con una imagen y sin nada de texto.
	origen, err := ImagenesAPDF([]ImagenAPagina{{Datos: pngDePrueba(t, 200, 100, false), Nombre: "s.png"}})
	if err != nil {
		t.Fatalf("ImagenesAPDF: %v", err)
	}
	d, err := LeerPDF(origen)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	if n := len(d.PaginasSinTexto()); n != 1 {
		t.Fatalf("páginas sin texto = %d, quería 1 (es un escaneo)", n)
	}

	salida, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{
		0: {{Texto: "FACTURA 2026-114", Rect: [4]float64{10, 60, 150, 78}}},
	})
	if err != nil {
		t.Fatalf("CapaDeTextoPDF: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF con capa no abre: %v", err)
	}

	// 1. Ahora se busca.
	texto, err := d2.TextoPlano(0)
	if err != nil {
		t.Fatalf("TextoPlano: %v", err)
	}
	if !strings.Contains(texto, "FACTURA 2026-114") {
		t.Errorf("la capa no se puede leer: %q", texto)
	}
	if len(d2.PaginasSinTexto()) != 0 {
		t.Error("la página sigue contando como sin texto")
	}

	// 2. Y no se ve: el render lo emite transparente, no con tinta.
	svg, err := d2.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(seCopia(t, svg), "FACTURA 2026-114") {
		t.Fatalf("el texto no llegó al render: %s", primerasLineas(svg))
	}
	if !strings.Contains(svg, "fill-opacity:0}") || strings.Contains(svg, "aria-hidden") {
		t.Error("la capa se está pintando con tinta: cambiaría el aspecto del escaneo")
	}
	// La imagen del escaneo sigue ahí: la capa se AÑADE, no sustituye.
	if !strings.Contains(svg, "<image ") {
		t.Errorf("se perdió la imagen escaneada: %s", primerasLineas(svg))
	}
}

func TestCapaDeTextoRespetaLasPaginasQueNoSeTocan(t *testing.T) {
	d := docDePrueba(t, "pagina uno", "pagina dos")
	salida, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{
		1: {{Texto: "anexo", Rect: [4]float64{10, 10, 60, 24}}},
	})
	if err != nil {
		t.Fatalf("CapaDeTextoPDF: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	uno, _ := d2.TextoPlano(0)
	if !strings.Contains(uno, "pagina uno") || strings.Contains(uno, "anexo") {
		t.Errorf("la primera página se tocó: %q", uno)
	}
	dos, _ := d2.TextoPlano(1)
	if !strings.Contains(dos, "anexo") {
		t.Errorf("la capa no llegó a la segunda página: %q", dos)
	}
}

func TestCapaDeTextoRechazaLoImposible(t *testing.T) {
	d := docDePrueba(t, "x")
	if _, err := CapaDeTextoPDF(d, nil); err == nil {
		t.Error("sin texto no hay capa")
	}
	if _, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{
		9: {{Texto: "y", Rect: [4]float64{0, 0, 10, 10}}},
	}); err == nil {
		t.Error("una página que no existe debe fallar")
	}
}

func TestPaginasSinTextoDistingueEscaneoDeDocumento(t *testing.T) {
	if n := len(docDePrueba(t, "con texto").PaginasSinTexto()); n != 0 {
		t.Errorf("un documento con texto no necesita OCR, dio %d páginas", n)
	}
}

// --- La vuelta de coordenadas ------------------------------------------------

// imagenDePrueba coloca una imagen de `px`×`px` píxeles con la CTM dada.
func imagenDePrueba(px int, ctm matriz) ImagenColocada {
	return ImagenColocada{Ancho: px, Alto: px, ctm: ctm}
}

// TestRectDePDFVolteaElEje es EL check de esta pieza. Un OCR numera las filas de
// ARRIBA abajo y el PDF mide de ABAJO arriba: si el volteo falta o sobra, la capa
// de texto sale reflejada y la selección cae en la línea equivocada. No da ningún
// error — el documento se ve igual y solo falla al seleccionar.
func TestRectDePDFVolteaElEje(t *testing.T) {
	// Imagen de 100×100 píxeles ocupando el cuadrado [0,0]-[200,200] del PDF.
	im := imagenDePrueba(100, matriz{200, 0, 0, 200, 0, 0})

	// Una palabra en la esquina de ARRIBA a la izquierda de la imagen.
	arriba := im.RectDePDF(0, 0, 10, 10)
	// Y otra en la de ABAJO.
	abajo := im.RectDePDF(0, 90, 10, 10)

	if arriba[1] <= abajo[1] {
		t.Fatalf("la fila 0 de la imagen debe caer ARRIBA en el PDF: arriba=%v abajo=%v", arriba, abajo)
	}
	// La de arriba toca el borde superior del cuadrado.
	if arriba[3] < 199 {
		t.Errorf("arriba = %v, esperaba pegado a y=200", arriba)
	}
	if abajo[1] > 1 {
		t.Errorf("abajo = %v, esperaba pegado a y=0", abajo)
	}
}

func TestRectDePDFRespetaLaColocacion(t *testing.T) {
	// La misma imagen desplazada a (50,30) y de 100×100 puntos.
	im := imagenDePrueba(100, matriz{100, 0, 0, 100, 50, 30})
	r := im.RectDePDF(0, 0, 100, 100) // la imagen entera
	quiero := [4]float64{50, 30, 150, 130}
	for i := range quiero {
		if r[i] < quiero[i]-0.01 || r[i] > quiero[i]+0.01 {
			t.Fatalf("rect = %v, quería %v", r, quiero)
		}
	}
}

// TestRectDePDFConImagenGirada: una página escaneada de lado se coloca con una
// CTM que rota. Las cuatro esquinas hay que transformarlas de verdad, porque el
// envolvente NO sale de dos.
func TestRectDePDFConImagenGirada(t *testing.T) {
	// Giro de 90°: el eje X de la imagen va hacia arriba en el PDF.
	im := imagenDePrueba(100, matriz{0, 100, -100, 0, 100, 0})
	r := im.RectDePDF(0, 0, 100, 100)
	if r[2]-r[0] < 99 || r[3]-r[1] < 99 {
		t.Errorf("rect = %v: una imagen girada sigue ocupando 100×100", r)
	}
}

func TestRectDePDFSinTamanoNoRevienta(t *testing.T) {
	if r := (ImagenColocada{}).RectDePDF(0, 0, 10, 10); r != ([4]float64{}) {
		t.Errorf("una imagen sin tamaño debe dar el rectángulo vacío, dio %v", r)
	}
}

// --- Lo que se manda a reconocer ---------------------------------------------

// hojaEscaneada es una página con una imagen JPEG: media hoja oscura por arriba,
// para que se note cómo llega al reconocedor. Va tumbada en el papel y el giro la
// endereza, como la deja un escáner.
func hojaEscaneada(t *testing.T, giro, ancho, alto int, dibujo string) *PDFDoc {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			// Arriba de la hoja como se ve, con la imagen girada al revés que ella.
			u, v := float64(x)/float64(ancho), float64(y)/float64(alto)
			arriba := map[int]float64{0: v, 90: u, 180: 1 - v, 270: 1 - u}[giro]
			if img.Pix[y*img.Stride+x] = 255; arriba < 0.5 {
				img.Pix[y*img.Stride+x] = 30
			}
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	if dibujo == "" {
		dibujo = "q 100 0 0 100 0 0 cm /Im0 Do Q"
	}
	d, err := LeerPDF(pdfConContenido(t, dibujo,
		fmt.Sprintf("/Rotate %d /Resources << /XObject << /Im0 5 0 R >> /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >>", giro),
		fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray "+
			"/BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n%s\nendstream", ancho, alto, b.Len(), b.String())))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// mitadOscura dice qué borde de lo que recibe el reconocedor es el oscuro.
func mitadOscura(t *testing.T, im ImagenColocada) string {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(im.Datos))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != im.Ancho || img.Bounds().Dy() != im.Alto {
		t.Errorf("dice %d×%d y mide %v", im.Ancho, im.Alto, img.Bounds())
	}
	gris := func(u, v float64) bool {
		r, _, _, _ := img.At(int(u*float64(im.Ancho)), int(v*float64(im.Alto))).RGBA()
		return r < 0x8000
	}
	switch {
	case gris(.5, .1) && !gris(.5, .9):
		return "arriba"
	case gris(.5, .9) && !gris(.5, .1):
		return "abajo"
	case gris(.1, .5):
		return "izquierda"
	}
	return "derecha"
}

// Al reconocedor le llega la hoja como se ve. Un escaneo que /Rotate endereza se
// mandaba tumbado, y Tesseract leía basura.
func TestPaginaParaOCRComoSeVe(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90, 180, 270} {
		im, ok := hojaEscaneada(t, giro, 60, 40, "").PaginaParaOCR(0)
		if !ok {
			t.Fatalf("girada %d: no hay nada que reconocer", giro)
		}
		if lado := mitadOscura(t, im); lado != "arriba" {
			t.Errorf("girada %d: lo de arriba le llega %s", giro, lado)
		}
		// Y lo que se lea arriba vuelve a la parte de arriba de la hoja.
		r := im.RectDePDF(0, 0, im.Ancho, im.Alto/2)
		quiero := map[int][4]float64{0: {0, 50, 100, 100}, 90: {0, 0, 50, 100}, 180: {0, 0, 100, 50}, 270: {50, 0, 100, 100}}[giro]
		for k := range r {
			if math.Abs(r[k]-quiero[k]) > 0.5 {
				t.Errorf("girada %d: la mitad de arriba cae en %v, no en %v", giro, r, quiero)
				break
			}
		}
	}
}

// Un escaneo corriente va con sus bytes; con poca resolución, o a trozos, se pinta.
func TestPaginaParaOCRTalCualOSePinta(t *testing.T) {
	t.Parallel()
	original := hojaEscaneada(t, 0, 400, 400, "")
	im, ok := original.PaginaParaOCR(0)
	if !ok || im.Ancho != 400 || im.Tipo != "image/jpeg" {
		t.Fatalf("un JPEG derecho a 288 ppp va tal cual: %d×%d, %v", im.Ancho, im.Alto, ok)
	}
	if !bytes.Contains(original.buf, im.Datos) {
		t.Error("los bytes no son los del documento")
	}
	for que, c := range map[string]struct {
		dibujo   string
		px       int // de la imagen
		desde, a int // de lo que se manda
	}{
		"poca resolución":   {"", 60, 120, 121},
		"tres bandas":       {"q 100 0 0 30 0 0 cm /Im0 Do Q q 100 0 0 30 0 35 cm /Im0 Do Q q 100 0 0 30 0 70 cm /Im0 Do Q", 400, 416, 556},
		"trazos sin imagen": {"0 g 10 60 80 30 re f", 4, 416, 418},
	} {
		im, ok := hojaEscaneada(t, 0, c.px, c.px, c.dibujo).PaginaParaOCR(0)
		if !ok || im.Ancho < c.desde || im.Ancho > c.a {
			t.Errorf("%s: se manda la hoja pintada, no una imagen de %d×%d (%v)", que, im.Ancho, im.Alto, ok)
		}
	}
}

// Un cartel de poca resolución se amplía al doble, no a 300 ppp: con letras de medio
// palmo, Tesseract no leía nada.
func TestEscalaParaOCR(t *testing.T) {
	t.Parallel()
	hoja := PDFPagina{Caja: [4]float64{0, 0, 720, 720}, Ancho: 720, Alto: 720}
	for _, c := range []struct{ px, ppp int }{{500, 100}, {1200, 240}, {2000, 300}, {3500, 350}, {6000, 400}} {
		im := ImagenColocada{Ancho: c.px, Alto: c.px, ctm: matriz{720, 0, 0, 720, 0, 0}}
		logo := ImagenColocada{Ancho: 900, Alto: 900, ctm: matriz{36, 0, 0, 36, 0, 0}}
		if got := escalaParaOCR(hoja, []ImagenColocada{logo, im}) * 72; math.Abs(got-float64(c.ppp)) > 0.01 {
			t.Errorf("un escaneo de %d ppp se pinta a %g, no a %d", c.px/10, got, c.ppp)
		}
	}
	if got := escalaParaOCR(hoja, nil) * 72; math.Abs(got-300) > 0.01 {
		t.Errorf("sin imágenes se pinta a %g ppp", got)
	}
}

// En una hoja en blanco no hay nada que reconocer, y el texto que ya se lee no se
// vuelve a leer.
func TestPaginaParaOCRSinNadaQueReconocer(t *testing.T) {
	t.Parallel()
	for que, dibujo := range map[string]string{
		"en blanco":      "1 g 0 0 100 100 re f",
		"con texto suyo": "BT /F1 20 Tf 10 50 Td (Hola) Tj ET",
	} {
		if im, ok := hojaEscaneada(t, 0, 4, 4, dibujo).PaginaParaOCR(0); ok {
			t.Errorf("%s: se manda a reconocer una imagen de %d×%d", que, im.Ancho, im.Alto)
		}
	}
}

// --- La capa -----------------------------------------------------------------

// La capa dice las palabras en cualquier alfabeto de la UE, separadas, en su sitio
// y derechas como se ve la hoja. Con la Helvetica de antes, el griego y el búlgaro
// eran interrogantes, y dos palabras seguidas se pegaban.
func TestCapaDeTextoEnCadaAlfabetoYGiro(t *testing.T) {
	t.Parallel()
	for giro, caja := range hojasGiradas {
		d := paginaEnBlanco(t, caja, giro)
		palabra := func(txt string, x0, y0, x1, y1 float64) TextoReconocido {
			return TextoReconocido{Texto: txt, Rect: enPagina(t, d, [4]float64{x0, y0, x1, y1})}
		}
		out, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{0: {
			// La «j» baja del renglón y la «z» no llega arriba: una línea, no cuatro.
			palabra("Umowa", 40, 200, 90, 212), palabra("najmu", 94, 196, 140, 210),
			palabra("Łódź", 144, 200, 180, 216), palabra("złoty", 184, 196, 230, 212),
			palabra("Παπαδόπουλος", 40, 160, 160, 174), palabra("µίσθωση", 164, 160, 230, 174),
			palabra("Наемател", 40, 120, 130, 134),
			palabra("oﬁcina", 40, 80, 100, 94), palabra("25µm", 104, 80, 140, 94),
		}})
		if err != nil {
			t.Fatal(err)
		}
		d2 := reabrir(t, out)
		if got, _ := d2.TextoPlano(0); got != "Umowa najmu Łódź złoty\nΠαπαδόπουλος μίσθωση\nНаемател\noficina 25µm" && giro == 0 {
			t.Errorf("la capa dice %q", got)
		}
		frags, err := d2.TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		dichos := map[string][2]float64{}
		for _, f := range frags {
			dichos[f.Texto] = [2]float64{f.X, f.Y}
		}
		sitio := enPagina(t, d, [4]float64{40, 196, 40, 196})
		if p, ok := dichos["Umowa najmu Łódź złoty"]; !ok || math.Abs(p[0]-sitio[0]) > 0.1 || math.Abs(p[1]-sitio[1]) > 0.1 {
			t.Errorf("girada %d: la primera línea está en %v, no en %v (%v)", giro, p, sitio, dichos)
		}
		mismaHoja(t, "con capa", pintadaRGBA(t, out), pintadaRGBA(t, d.buf))
	}
}

// Un papel que entró de lado en el escáner, sin /Rotate: el reconocedor lo endereza
// y da las cajas de lado, y la capa sigue la dirección de los renglones.
func TestCapaDeTextoDeUnPapelDeLado(t *testing.T) {
	t.Parallel()
	const ancho, alto = 400, 300
	palabras := []TextoReconocido{
		{Texto: "Umowa", Rect: [4]float64{40, 200, 90, 212}},
		{Texto: "najmu", Rect: [4]float64{94, 196, 140, 210}},
		{Texto: "lokalu", Rect: [4]float64{40, 160, 90, 174}},
		{Texto: "oraz", Rect: [4]float64{94, 160, 124, 170}},
		{Texto: "garażu", Rect: [4]float64{128, 156, 180, 172}},
	}
	for que, gira := range map[string]func(x, y float64) (float64, float64){
		"derecho":      func(x, y float64) (float64, float64) { return x, y },
		"hacia abajo":  func(x, y float64) (float64, float64) { return y, ancho - x },
		"del revés":    func(x, y float64) (float64, float64) { return ancho - x, alto - y },
		"hacia arriba": func(x, y float64) (float64, float64) { return alto - y, x },
	} {
		textos := make([]TextoReconocido, len(palabras))
		for i, w := range palabras {
			x0, y0 := gira(w.Rect[0], w.Rect[1])
			x1, y1 := gira(w.Rect[2], w.Rect[3])
			textos[i] = TextoReconocido{Texto: w.Texto, Rect: [4]float64{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)}}
		}
		out, err := CapaDeTextoPDF(paginaEnBlanco(t, "0 0 400 400", 0), map[int][]TextoReconocido{0: textos})
		if err != nil {
			t.Fatal(err)
		}
		frags, err := reabrir(t, out).TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		x, y := gira(40, 156)
		if len(frags) != 2 || frags[0].Texto != "Umowa najmu" || frags[1].Texto != "lokalu oraz garażu" ||
			math.Abs(frags[1].X-x) > 0.1 || math.Abs(frags[1].Y-y) > 0.1 {
			t.Errorf("%s: la capa es %+v; la segunda línea empieza en (%g, %g)", que, frags, x, y)
		}
	}
}

// Con el idioma equivocado sale un texto plausible y mal. Reconocer otra vez CAMBIA la
// capa: antes la herramienta dejaba de ofrecerse —la página «ya tenía texto»— y, por
// su número, ponía una segunda encima de la mala.
func TestReconocerOtraVezSustituyeLaCapa(t *testing.T) {
	t.Parallel()
	capa := func(d *PDFDoc, txt string) *PDFDoc {
		out, err := CapaDeTextoPDF(d, map[int][]TextoReconocido{0: {{Texto: txt, Rect: [4]float64{10, 60, 90, 78}}}})
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, out)
	}
	limpio := docDePrueba(t, "membrete", "otra")
	if n := limpio.PaginasReconocidas(); len(n) != 0 {
		t.Errorf("un documento sin capa dice que se reconocieron %v", n)
	}
	mal := capa(limpio, "Eupaon")
	if n := mal.PaginasReconocidas(); !slices.Equal(n, []int{0}) {
		t.Fatalf("páginas reconocidas = %v", n)
	}
	bien := capa(mal, "Σύμβαση")
	texto, err := bien.TextoPlano(0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(texto, "membrete") || !strings.Contains(texto, "Σύμβαση") || strings.Contains(texto, "Eupaon") {
		t.Errorf("tras reconocer otra vez, la página dice %q", texto)
	}
	// La mala no se queda dentro del fichero.
	capas := 0
	for num := 1; num <= bien.maxObjeto(); num++ {
		if st, ok := bien.resolver(pdfRef{Num: num}).(*pdfStream); ok {
			if datos, err := bien.datosDeFlujo(st); err == nil && bytes.HasPrefix(datos, []byte(comienzoDeCapa)) {
				capas++
			}
		}
	}
	if capas != 1 {
		t.Errorf("el fichero lleva %d capas de texto", capas)
	}
}

// Un escaneo que solo lleva texto en la cabecera o en el pie (numeración de página,
// membrete) se sigue ofreciendo para reconocer; con texto en el cuerpo, capa invisible
// de OCR o sin imagen de escaneo, no.
func TestPaginasSinTextoConCabeceraONumeracion(t *testing.T) {
	t.Parallel()
	const foto = "<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 4 >>\nstream\n\x00\xff\xff\x00\nendstream"
	const escaneo = "q 600 0 0 800 0 0 cm /Im Do Q\n"
	hoja := func(rot int, contenido string) *PDFDoc {
		extra := ""
		if rot != 0 {
			extra = fmt.Sprintf("/Rotate %d", rot)
		}
		return hojaCon(t, "", contenido, "/XObject << /Im 9 0 R >>", extra, foto)
	}
	for _, c := range []struct {
		nombre    string
		rot       int
		contenido string
		ofrecer   bool
	}{
		{"solo número al pie", 0, escaneo + "BT /F1 10 Tf 290 30 Td (Pagina 3 de 10) Tj ET", true},
		{"solo encabezado arriba", 0, escaneo + "BT /F1 10 Tf 50 760 Td (Expediente 2026) Tj ET", true},
		{"cabecera y pie a la vez", 0, escaneo + "BT /F1 10 Tf 50 760 Td (Contrato) Tj 240 -730 Td (3) Tj ET", true},
		{"girada 90 con encabezado visual arriba", 90, escaneo + "BT /F1 10 Tf 0 1 -1 0 40 300 Tm (Cabecera) Tj ET", true},
		{"escaneo con texto en el cuerpo", 0, escaneo + "BT /F1 10 Tf 50 400 Td (Clausula primera) Tj ET", false},
		{"escaneo con capa OCR invisible en el margen", 0, escaneo + "BT 3 Tr /F1 10 Tf 50 760 Td (Texto OCR) Tj ET", false},
		{"página sin imagen con solo cabecera", 0, "BT /F1 10 Tf 50 760 Td (Cabecera) Tj ET", false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			t.Parallel()
			sin := hoja(c.rot, c.contenido).PaginasSinTexto()
			if c.ofrecer && !slices.Equal(sin, []int{0}) {
				t.Errorf("debía ofrecerse para OCR, dio %v", sin)
			}
			if !c.ofrecer && len(sin) != 0 {
				t.Errorf("no debía ofrecerse para OCR, dio %v", sin)
			}
		})
	}
}
