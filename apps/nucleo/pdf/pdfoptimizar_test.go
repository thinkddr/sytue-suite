// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
)

func optimizar(t *testing.T, datos []byte, o OpcionesDeOptimizar) (*PDFDoc, []byte) {
	t.Helper()
	doc, err := LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := OptimizarPDF(doc, o)
	if err != nil {
		t.Fatal(err)
	}
	nuevo, err := LeerPDF(out)
	if err != nil {
		t.Fatal(err)
	}
	return nuevo, out
}

// tamanos son los de las imágenes del documento, por orden de objeto.
func tamanos(t *testing.T, doc *PDFDoc) (out []string) {
	t.Helper()
	nums := make([]int, 0, len(doc.xref))
	for n := range doc.xref {
		nums = append(nums, n)
	}
	slices.Sort(nums)
	for _, n := range nums {
		o, err := doc.objeto(n)
		if err != nil {
			continue
		}
		if st, ok := o.(*pdfStream); ok && doc.resolver(st.Dict["Subtype"]) == pdfName("Image") {
			f := doc.listaDeNombres(st.Dict["Filter"])
			out = append(out, fmt.Sprintf("%v×%v %v", st.Dict["Width"], st.Dict["Height"], f))
		}
	}
	return out
}

// Cada clase de imagen va con lo suyo, y se mide al tamaño al que se ve: 200 puntos de ancho.
func TestOptimizarPorClases(t *testing.T) {
	t.Parallel()
	const w, h = 1200, 1200 // a 432 ppp
	foto := fotoDePrueba(w, h)
	color := pdfConImagenEn(t, w, h, "/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode", jpegDe(t, foto, 95))
	gris := pdfConImagenEn(t, w, h, "/ColorSpace /DeviceGray /BitsPerComponent 8", crudoDe(enGris(foto), 1))
	a144 := AjusteDeImagenes{PPP: 144, Calidad: 60}
	for _, c := range []struct {
		nombre string
		datos  []byte
		o      OpcionesDeOptimizar
		quiere string
	}{
		{"color a la mitad", color, OpcionesDeOptimizar{Color: a144}, "400×400 [DCTDecode]"},
		{"la gris no la toca el color", gris, OpcionesDeOptimizar{Color: a144}, "1200×1200 [FlateDecode]"},
		{"gris", gris, OpcionesDeOptimizar{Gris: a144}, "400×400 [DCTDecode]"},
		{"el color no lo toca la gris", color, OpcionesDeOptimizar{Gris: a144}, "1200×1200 [DCTDecode]"},
		{"sin pérdida", color, OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: 36}}, "100×100 [FlateDecode]"},
		{"por debajo de vez y media no se toca", color, OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: 300}}, "1200×1200 [DCTDecode]"},
		{"con su tope", color, OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: 300, Desde: 400, Calidad: 60}}, "833×833 [DCTDecode]"},
		{"un tope menor que la meta", color, OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: 500, Desde: 100, Calidad: 60}}, "1200×1200 [DCTDecode]"},
	} {
		doc, _ := optimizar(t, c.datos, c.o)
		if got := tamanos(t, doc); len(got) != 1 || got[0] != c.quiere {
			t.Errorf("%s: %v, quería %s", c.nombre, got, c.quiere)
		}
		antes, despues := renderPagina(t, c.datos), renderPagina(t, doc.buf)
		for _, p := range [][2]int{{5, 5}, {50, 50}, {95, 20}, {30, 90}} {
			a, b := rgbDe(antes, p[0], p[1]), rgbDe(despues, p[0], p[1])
			for k := range 3 {
				if d := a[k] - b[k]; d > 8 || d < -8 {
					t.Errorf("%s: en %v había %v y sale %v", c.nombre, p, a, b)
				}
			}
		}
	}
}

// lineasDePrueba es una imagen de un bit con el fondo a `fondo` y una raya cada 50 puntos.
func lineasDePrueba(w, h int, fondo byte) string {
	porFila := (w + 7) / 8
	pix := bytes.Repeat([]byte{fondo}, porFila*h)
	for y := range h {
		for x := range w {
			if (y%50 < 6) != (x%70 < 5) {
				pix[y*porFila+x/8] ^= 1 << (7 - x%8)
			}
		}
	}
	return string(pix)
}

// Una en blanco y negro va a fax sin perder un punto, y se reduce solo si se pide.
func TestOptimizarLasDeLineas(t *testing.T) {
	t.Parallel()
	const w, h = 1203, 1200
	for _, c := range []struct {
		nombre, extra string
		fondo         byte
	}{
		{"blanco de fondo", "/ColorSpace /DeviceGray /BitsPerComponent 1", 0xFF},
		{"negro de fondo", "/ColorSpace /DeviceGray /BitsPerComponent 1", 0},
		{"invertida", "/ColorSpace /DeviceGray /BitsPerComponent 1 /Decode [1 0]", 0},
		{"estarcido", "/ImageMask true /BitsPerComponent 1", 0xFF},
		{"paleta de dos", "/ColorSpace [/Indexed /DeviceRGB 1 <FF000000FF00>] /BitsPerComponent 1", 0},
	} {
		orig := pdfConImagenEn(t, w, h, c.extra, lineasDePrueba(w, h, c.fondo))
		igual, _ := optimizar(t, orig, OpcionesDeOptimizar{})
		if got := tamanos(t, igual); len(got) != 1 || got[0] != "1203×1200 [CCITTFaxDecode]" {
			t.Errorf("%s: %v", c.nombre, got)
		}
		antes := renderPagina(t, orig)
		if !mismaImagen(antes, renderPagina(t, igual.buf)) {
			t.Errorf("%s: en fax no se ve igual", c.nombre)
		}
		menor, _ := optimizar(t, orig, OpcionesDeOptimizar{Lineas: AjusteDeImagenes{PPP: 144, Desde: 200}})
		if got := tamanos(t, menor); len(got) != 1 || got[0] != "401×400 [CCITTFaxDecode]" {
			t.Errorf("%s, reducida: %v", c.nombre, got)
		}
		if d := diferenciaMedia(antes, renderPagina(t, menor.buf)); d > 25 {
			t.Errorf("%s, reducida: se aleja %v niveles de media", c.nombre, d)
		}
	}
}

func mismaImagen(a, b image.Image) bool { return diferenciaMedia(a, b) == 0 }

func diferenciaMedia(a, b image.Image) float64 {
	if a.Bounds() != b.Bounds() {
		return math.Inf(1)
	}
	suma := 0
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			p, q := rgbDe(a, x, y), rgbDe(b, x, y)
			for k := range 3 {
				suma += max(p[k]-q[k], q[k]-p[k])
			}
		}
	}
	return float64(suma) / float64(3*a.Bounds().Dx()*a.Bounds().Dy())
}

// Una línea fina de un escaneo no desaparece al reducirlo.
func TestReducirUnBitNoPierdeLasLineasFinas(t *testing.T) {
	t.Parallel()
	const w, h = 160, 40
	for _, fondo := range []byte{0xFF, 0} {
		pix := bytes.Repeat([]byte{fondo}, w/8*h)
		for y := range h {
			pix[y*w/8+10] ^= 0xC0 // dos puntos de ancho, en la mitad de una celda de cuatro
		}
		out := reducirUnBit(pix, w, h, w/4, h/4)
		if n := unosDe(out, w/4, h/4); n != h/4 && n != w/4*h/4-h/4 {
			t.Errorf("fondo %x: %d unos de %d", fondo, n, w/4*h/4)
		}
	}
}

// Un JPEG de cuatro tintas dice lo mismo que las muestras de las que sale.
func TestJPEGDeCuatroTintas(t *testing.T) {
	t.Parallel()
	const w, h = 61, 43
	pix := make([]byte, 0, w*h*4)
	for y := range h {
		for x := range w {
			pix = append(pix, byte(4*x), byte(5*y), byte(2*(x+y)), byte(200-3*x))
		}
	}
	for _, c := range []struct{ calidad, margen int }{{100, 3}, {90, 8}, {30, 40}} {
		datos := codificarTintas(pix, w, h, c.calidad)
		st := &pdfStream{Num: 9, Dict: pdfDict{
			"Width": int64(w), "Height": int64(h), "BitsPerComponent": int64(8), "ColorSpace": pdfName("DeviceCMYK"),
			"Filter": pdfName("DCTDecode"),
		}, Raw: datos}
		l := &lienzo{d: &PDFDoc{}, fuentes: map[string]*fuentePDF{}}
		got, nc, deJPEG, ok := l.muestrasDeTintas(st)
		if !ok || nc != 4 || !deJPEG || len(got) != len(pix) {
			t.Fatalf("calidad %d: %d componentes, %d muestras, %v", c.calidad, nc, len(got), ok)
		}
		for i := range pix {
			if d := int(pix[i]) - int(got[i]); d > c.margen || d < -c.margen {
				t.Fatalf("calidad %d, muestra %d: %d, quería %d", c.calidad, i, got[i], pix[i])
			}
		}
	}
	if a, b := codificarTintas(pix, w, h, 90), codificarTintas(pix, w, h, 30); len(b) >= len(a) {
		t.Errorf("con menos calidad ocupa %d, y con más %d", len(b), len(a))
	}
}

// Las tintas de una foto se reducen y se quedan en sus tintas, sueltas o en JPEG.
func TestOptimizarLasTintas(t *testing.T) {
	t.Parallel()
	const w, h = 1200, 1200
	pix := make([]byte, 0, w*h*4)
	for y := range h {
		for x := range w {
			pix = append(pix, byte(x/6), byte(y/6), byte((x+y)/12), byte(40+(x*7+y*13)%9))
		}
	}
	const cmyk = "/ColorSpace /DeviceCMYK /BitsPerComponent 8"
	for _, orig := range [][]byte{
		pdfConImagenEn(t, w, h, cmyk, string(pix)),
		pdfConImagenEn(t, w, h, cmyk+" /Filter /DCTDecode", string(codificarTintas(pix, w, h, 95))),
	} {
		antes := renderPagina(t, orig)
		for _, c := range []struct {
			o      AjusteDeImagenes
			quiere string
		}{
			{AjusteDeImagenes{PPP: 144, Calidad: 75}, "400×400 [DCTDecode]"},
			{AjusteDeImagenes{Calidad: 60}, "1200×1200 [DCTDecode]"},
		} {
			doc, _ := optimizar(t, orig, OpcionesDeOptimizar{Color: c.o})
			if got := tamanos(t, doc); len(got) != 1 || got[0] != c.quiere {
				t.Errorf("%v, quería %s", got, c.quiere)
			}
			if d := diferenciaMedia(antes, renderPagina(t, doc.buf)); d > 3 {
				t.Errorf("%s: se aleja %v niveles de media", c.quiere, d)
			}
		}
	}
}

// Lo que nadie dibuja no viaja; lo que usa una letra de tipo 3, un campo o un icono, sí.
func TestOptimizarQuitaLosRecursosQueNadieUsa(t *testing.T) {
	t.Parallel()
	img := func(tono byte) string {
		return fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 64 >>\nstream\n%s\nendstream",
			strings.Repeat(string(rune(tono)), 64))
	}
	orig := pdfConContenido(t, "q 50 0 0 50 0 0 cm /Im#30 Do Q BT /T3 10 Tf (a) Tj ET",
		"/Resources << /XObject << /Im0 5 0 R /Sobra 6 0 R /DeLetra 7 0 R >> /Font << /T3 8 0 R >> >>",
		img('A'), img('B'), img('C'),
		`<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1 1] /FontMatrix [1 0 0 1 0 0] /FirstChar 97 /LastChar 97 /Widths [1] /Encoding << /Differences [97 /a] >> /CharProcs << /a 9 0 R >> /Resources << /XObject << /DeLetra 7 0 R >> >> >>`,
		"<< /Length 30 >>\nstream\n1 0 d0 q 1 0 0 1 0 0 cm Q     \nendstream")
	doc, out := optimizar(t, orig, OpcionesDeOptimizar{})
	res, _ := doc.resolver(doc.paginas[0].dict["Resources"]).(pdfDict)
	xo, _ := doc.resolver(res["XObject"]).(pdfDict)
	if xo["Im0"] == nil || xo["Sobra"] != nil {
		t.Errorf("quedan %v", clavesOrdenadas(xo))
	}
	if n := len(tamanos(t, doc)); n != 2 {
		t.Errorf("quedan %d imágenes, quería la que se ve y la de la letra", n)
	}
	if !mismaImagen(renderPagina(t, orig), renderPagina(t, out)) {
		t.Error("no se ve igual")
	}
}

// Una letra de tipo 3 sin recursos propios pinta con los de la página, aunque la página no nombre
// lo suyo.
func TestOptimizarDejaLoDeUnaLetraSinRecursos(t *testing.T) {
	t.Parallel()
	const letra = "8 0 d0 q 8 0 0 8 0 0 cm /DeLetra Do Q"
	orig := pdfConContenido(t, "BT /T3 10 Tf 1 0 0 1 20 20 Tm (a) Tj ET",
		"/Resources << /XObject << /DeLetra 5 0 R >> /Font << /T3 6 0 R >> >>",
		"<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 4 >>\nstream\nA0A0\nendstream",
		`<< /Type /Font /Subtype /Type3 /FontBBox [0 0 8 8] /FontMatrix [1 0 0 1 0 0] /FirstChar 97 /LastChar 97 /Widths [8] /Encoding << /Differences [97 /a] >> /CharProcs << /a 7 0 R >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(letra), letra))
	doc, out := optimizar(t, orig, OpcionesDeOptimizar{})
	if n := len(tamanos(t, doc)); n != 1 {
		t.Errorf("quedan %d imágenes", n)
	}
	antes := renderPagina(t, orig)
	if !mismaImagen(antes, renderPagina(t, out)) || mismaImagen(antes, renderPagina(t, pdfConContenido(t, "", ""))) {
		t.Error("no se ve igual, o no se ve nada")
	}
}

// Un operador sin operandos no nombra nada, y el recorrido no se cae con él.
func TestOptimizarConOperadoresSinOperandos(t *testing.T) {
	t.Parallel()
	doc, _ := optimizar(t, pdfConContenido(t, "Do gs scn cm Q Q q /P gs Tf 1 0 0 1 cm Do", ""), OpcionesDeOptimizar{Color: AjusteDeImagenes{PPP: 72}})
	if doc.NumPaginas() != 1 {
		t.Error("falta la página")
	}
}

func TestOptimizarComprueba(t *testing.T) {
	t.Parallel()
	doc, err := LeerPDF(pdfConContenido(t, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range []OpcionesDeOptimizar{
		{Color: AjusteDeImagenes{PPP: 8}},
		{Gris: AjusteDeImagenes{PPP: 2401}},
		{Lineas: AjusteDeImagenes{PPP: math.NaN()}},
		{Color: AjusteDeImagenes{PPP: -1}},
		{Color: AjusteDeImagenes{Desde: -1}},
		{Color: AjusteDeImagenes{PPP: 72, Desde: math.Inf(1)}},
		{Gris: AjusteDeImagenes{Calidad: 101}},
		{Color: AjusteDeImagenes{Calidad: -1}},
		{Quitar: []string{"todo"}},
	} {
		if _, _, err := OptimizarPDF(doc, o); err == nil {
			t.Errorf("%+v debería rechazarse", o)
		}
	}
}

// pdfConDeTodo lleva una cosa de cada una de las que se pueden descartar, cada una con una marca.
func pdfConDeTodo(t *testing.T) []byte {
	t.Helper()
	flujo := func(dict, datos string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(datos), datos)
	}
	contenido := "/P << /MCID 0 >> BDC BT /F1 12 Tf 10 80 Td (TEXTO) Tj ET EMC " +
		"/OC /Apagada BDC BT /F1 12 Tf 10 60 Td (CAPA-APAGADA) Tj ET EMC " +
		"/OC /Vista BDC BT /F1 12 Tf 10 40 Td (CAPA-VISTA) Tj ET EMC q 10 0 0 10 80 80 cm /Im0 Do Q"
	const media = "/Type /XObject /Subtype /Image /Width 9 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8"
	objs := []string{
		/* 1 */ "<< /Type /Catalog /Pages 2 0 R /Outlines 10 0 R /PageMode /UseOutlines /Names 11 0 R /AcroForm << /Fields [12 0 R] /DR << /Font << /Helv 5 0 R >> >> /DA (/Helv 0 Tf) >>" +
			" /StructTreeRoot 13 0 R /MarkInfo << /Marked true >> /OCProperties << /OCGs [14 0 R 15 0 R] /D << /OFF [14 0 R] >> >> /Dests << /viejo-usado [3 0 R /Fit] /viejo-sin-uso [3 0 R /Fit] >> >>",
		/* 2 */ "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		/* 3 */ "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Thumb 16 0 R /StructParents 0 /Annots [12 0 R 17 0 R 18 0 R 19 0 R 20 0 R 21 0 R 22 0 R 23 0 R]" +
			" /Resources << /Font << /F1 5 0 R >> /XObject << /Im0 6 0 R >> /Properties << /Apagada 14 0 R /Vista 15 0 R >> >> >>",
		/* 4 */ flujo("", contenido),
		/* 5 */ "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		/* 6 */ flujo(media+" /Alternates [<< /Image 7 0 R >>]", "IMAGEN-SI"),
		/* 7 */ flujo(media, "ALTERNATI"),
		/* 8 */ flujo("/Type /EmbeddedFile", "FICHERO-ADJUNTO"),
		/* 9 */ flujo("/Type /EmbeddedFile", "FICHERO-DE-PAGINA"),
		/* 10 */ "<< /Type /Outlines /First 24 0 R /Last 24 0 R /Count 1 >>",
		/* 11 */ "<< /EmbeddedFiles << /Names [(a) << /Type /Filespec /F (a.txt) /EF << /F 8 0 R >> >>] >> /JavaScript << /Names [(j) << /S /JavaScript /JS (GUION) >>] >>" +
			" /Dests << /Names [(sin-uso) [3 0 R /Fit] (usado) [3 0 R /Fit]] >> >>",
		/* 12 */ "<< /Type /Annot /Subtype /Widget /FT /Tx /T (NOMBRE-DE-CAMPO) /V (VALOR) /DA (/Helv 8 Tf 0 g) /Rect [10 10 60 20] /StructParent 1 /F 4 >>",
		/* 13 */ "<< /Type /StructTreeRoot /K [25 0 R 26 0 R 27 0 R] /ParentTree << /Nums [0 [25 0 R] 1 26 0 R 2 27 0 R] >> >>",
		/* 14 */ "<< /Type /OCG /Name (NOMBRE-CAPA-UNO) >>",
		/* 15 */ "<< /Type /OCG /Name (NOMBRE-CAPA-DOS) >>",
		/* 16 */ flujo(media, "MINIATURA"),
		/* 17 */ "<< /Type /Annot /Subtype /Text /Rect [0 0 9 9] /Contents (NOTA) /Popup 18 0 R /StructParent 2 >>",
		/* 18 */ "<< /Type /Annot /Subtype /Popup /Rect [0 0 9 9] /Parent 17 0 R /Contents (VENTANA) >>",
		/* 19 */ "<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] /A << /S /URI /URI (http://ENLACE/) >> >>",
		/* 20 */ "<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] /Contents (SALTO) /Dest (usado) >>",
		/* 21 */ "<< /Type /Annot /Subtype /FileAttachment /Rect [0 0 9 9] /FS << /Type /Filespec /F (b.txt) /EF << /F 9 0 R >> >> >>",
		/* 22 */ "<< /Type /Annot /Subtype /Screen /Rect [0 0 9 9] /T (PELICULA) >>",
		/* 23 */ "<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] /Contents (OTRO-SALTO) /Dest /viejo-usado >>",
		/* 24 */ "<< /Title (MARCADOR) /Parent 10 0 R /Dest [3 0 R /Fit] >>",
		/* 25 */ "<< /Type /StructElem /S /P /P 13 0 R /Pg 3 0 R /K 0 /T (ETIQUETA) >>",
		/* 26 */ "<< /Type /StructElem /S /Form /P 13 0 R /Pg 3 0 R /T (ETIQUETA-DEL-CAMPO) /K << /Type /OBJR /Obj 12 0 R >> >>",
		/* 27 */ "<< /Type /StructElem /S /Annot /P 13 0 R /Pg 3 0 R /Alt (ALT-DE-NOTA) /K << /Type /OBJR /Obj 17 0 R >> >>",
	}
	return pdfMinimo(t, "/Root 1 0 R", objs)
}

// todoLoQueLleva es el fichero en claro: cada objeto y cada flujo deshecho.
func todoLoQueLleva(t *testing.T, doc *PDFDoc) string {
	t.Helper()
	var b strings.Builder
	for num := range doc.xref {
		o, err := doc.objeto(num)
		if err != nil {
			continue
		}
		if st, ok := o.(*pdfStream); ok {
			if tipo := doc.resolver(st.Dict["Type"]); tipo == pdfName("ObjStm") || tipo == pdfName("XRef") {
				continue
			}
			datos, err := doc.datosDeFlujo(st)
			if err != nil {
				t.Fatal(err)
			}
			b.Write(datos)
			o = st.Dict
		}
		b.Write(serializarObjetoPDF(o))
		b.WriteByte('\n')
	}
	return b.String()
}

// Cada cosa que se descarta se va del fichero, no solo de la vista, y las demás se quedan.
func TestOptimizarDescartaSoloLoPedido(t *testing.T) {
	t.Parallel()
	orig := pdfConDeTodo(t)
	marcas := []string{
		"(TEXTO)", "CAPA-APAGADA", "CAPA-VISTA", "NOMBRE-CAPA-UNO", "NOMBRE-CAPA-DOS", "IMAGEN-SI", "ALTERNATI", "MINIATURA", "FICHERO-ADJUNTO",
		"FICHERO-DE-PAGINA", "GUION", "sin-uso)", "(usado)", "viejo-usado", "viejo-sin-uso", "NOMBRE-DE-CAMPO", "VALOR", "NOTA", "VENTANA", "ENLACE",
		"(SALTO)", "OTRO-SALTO", "PELICULA", "MARCADOR", "(ETIQUETA)", "ETIQUETA-DEL-CAMPO", "ALT-DE-NOTA", "/AcroForm", "/UseOutlines", "/MarkInfo", "/OCProperties",
	}
	for _, c := range []struct {
		quitar []string
		sin    []string
	}{
		{nil, nil},
		{[]string{descarteMiniaturas}, []string{"ALTERNATI", "MINIATURA"}},
		{[]string{descarteDestinos}, []string{"sin-uso)", "viejo-sin-uso"}},
		{[]string{descarteComentarios}, []string{"NOTA", "VENTANA", "ALT-DE-NOTA", "FICHERO-DE-PAGINA"}},
		{[]string{descarteAdjuntos}, []string{"FICHERO-ADJUNTO", "FICHERO-DE-PAGINA"}},
		{[]string{descarteEnlaces}, []string{"ENLACE", "(SALTO)", "OTRO-SALTO"}},
		{[]string{descarteMultimedia}, []string{"PELICULA"}},
		{[]string{descarteMarcadores}, []string{"MARCADOR", "/UseOutlines"}},
		{[]string{descarteEtiquetas}, []string{"(ETIQUETA)", "ETIQUETA-DEL-CAMPO", "ALT-DE-NOTA", "/MarkInfo"}},
		{[]string{descarteFormulario}, []string{"NOMBRE-DE-CAMPO", "ETIQUETA-DEL-CAMPO", "/AcroForm", "(VALOR)"}},
		{[]string{descarteAcciones}, []string{"GUION", "ENLACE"}},
		{[]string{descarteCapas}, []string{"MINIATURA", "CAPA-APAGADA", "NOMBRE-CAPA-UNO", "NOMBRE-CAPA-DOS", "/OCProperties"}},
		{[]string{descarteEnlaces, descarteDestinos}, []string{"ENLACE", "(SALTO)", "OTRO-SALTO", "sin-uso)", "viejo-sin-uso", "(usado)", "viejo-usado"}},
	} {
		doc, out := optimizar(t, orig, OpcionesDeOptimizar{Quitar: c.quitar})
		lleva := todoLoQueLleva(t, doc)
		for _, m := range marcas {
			if m == "VALOR" && slices.Contains(c.quitar, descarteFormulario) {
				continue // pasa a ser dibujo
			}
			if hay := strings.Contains(lleva, m); hay == slices.Contains(c.sin, m) {
				t.Errorf("%v: %s: está %v", c.quitar, m, hay)
			}
		}
		quitaDibujo := slices.ContainsFunc(c.quitar, func(q string) bool {
			return q == descarteComentarios || q == descarteAdjuntos || q == descarteMultimedia
		})
		if !quitaDibujo && !mismaImagen(renderPagina(t, orig), renderPagina(t, out)) {
			t.Errorf("%v: no se ve igual", c.quitar)
		}
	}
	// Y todo a la vez.
	doc, _ := optimizar(t, orig, OpcionesDeOptimizar{Quitar: QueSeDescarta})
	lleva := todoLoQueLleva(t, doc)
	for _, m := range marcas {
		quiere := slices.Contains([]string{"(TEXTO)", "CAPA-VISTA", "IMAGEN-SI", "VALOR"}, m)
		if hay := strings.Contains(lleva, m); hay != quiere && m != "VALOR" {
			t.Errorf("todo: %s: está %v", m, hay)
		}
	}
}
