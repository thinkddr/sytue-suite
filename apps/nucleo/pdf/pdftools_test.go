// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de comprimir, imágenes↔PDF y recortar. Todos van de ida y vuelta: se
// produce el fichero, se vuelve a abrir y se comprueba que lo que tenía que
// quedar dentro está — que es la única forma de saber que una optimización
// optimizó y no rompió.
package pdf

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"testing"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"

	model "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// pngDePrueba genera un PNG con un degradado, para que comprimir tenga algo que
// hacer y no sea un bloque de color que cabe en nada.
func pngDePrueba(t *testing.T, ancho, alto int, conAlfa bool) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			a := byte(255)
			if conAlfa && x < ancho/2 {
				a = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: byte(x * 255 / max(ancho-1, 1)),
				G: byte(y * 255 / max(alto-1, 1)),
				B: 128, A: a,
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

func jpegDePrueba(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			img.SetRGBA(x, y, color.RGBA{R: byte(x), G: byte(y), B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("jpeg.Encode: %v", err)
	}
	return buf.Bytes()
}

func TestImagenDeMuestrasRechazaBitsPorComponenteFueraDeRango(t *testing.T) {
	l := &lienzo{d: &PDFDoc{}}
	st := &pdfStream{Dict: pdfDict{
		"Width":  int64(1),
		"Height": int64(1),
		"BPC":    int64(1<<32 + 8),
	}}
	if _, ok := l.imagenDeMuestras(st, []byte{0}); ok {
		t.Fatal("se aceptó un valor /BPC fuera de rango")
	}
}

// --- Imágenes a PDF ----------------------------------------------------------

func TestImagenesAPDFUnaPaginaPorImagen(t *testing.T) {
	salida, err := ImagenesAPDF([]ImagenAPagina{
		{Datos: jpegDePrueba(t, 40, 30), Nombre: "uno.jpg"},
		{Datos: pngDePrueba(t, 20, 60, false), Nombre: "dos.png"},
	})
	if err != nil {
		t.Fatalf("ImagenesAPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF generado no abre: %v", err)
	}
	if d.NumPaginas() != 2 {
		t.Fatalf("NumPaginas = %d, quería 2", d.NumPaginas())
	}
	// Cada página mide lo que la imagen a 72 ppp.
	p0, _ := d.Pagina(0)
	if p0.Ancho != 40 || p0.Alto != 30 {
		t.Errorf("página 1 = %.0f×%.0f, quería 40×30", p0.Ancho, p0.Alto)
	}
	p1, _ := d.Pagina(1)
	if p1.Ancho != 20 || p1.Alto != 60 {
		t.Errorf("página 2 = %.0f×%.0f, quería 20×60", p1.Ancho, p1.Alto)
	}
	// Y se tienen que VER: una página con la imagen mal referenciada abre igual.
	svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(svg, "<image ") {
		t.Errorf("la imagen no llegó a la página: %s", primerasLineas(svg))
	}
}

// TestJPEGEntraSinRecomprimir comprueba lo que separa esta herramienta de una
// mala: un JPEG se guarda TAL CUAL. Pasarlo por PNG lo engordaría y volver a
// pasarlo por JPEG lo degradaría, y las dos cosas son gratis de evitar.
func TestJPEGEntraSinRecomprimir(t *testing.T) {
	origen := jpegDePrueba(t, 64, 64)
	salida, err := ImagenesAPDF([]ImagenAPagina{{Datos: origen, Nombre: "foto.jpg"}})
	if err != nil {
		t.Fatalf("ImagenesAPDF: %v", err)
	}
	if !bytes.Contains(salida, origen) {
		t.Error("el JPEG no viajó intacto dentro del PDF")
	}
	if !bytes.Contains(salida, []byte("/DCTDecode")) {
		t.Error("no se declaró como DCTDecode")
	}
}

// TestJPEGEnGrisYEnCMYKConSusComponentes: el JPEG va tal cual, pero el PDF
// tiene que decir cuántas tintas trae. Declarado RGB, un JPEG en gris —lo que
// sale de un escáner— era una página en blanco en PDFium, y uno CMYK de Adobe
// sin /Decode, casi negra.
func TestJPEGEnGrisYEnCMYKConSusComponentes(t *testing.T) {
	gris := image.NewGray(image.Rect(0, 0, 16, 8))
	for i := range gris.Pix {
		gris.Pix[i] = 90
	}
	var bufGris bytes.Buffer
	if err := jpeg.Encode(&bufGris, gris, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	cmyk, err := os.ReadFile("testdata/jpeg/cmyk-adobe.jpg")
	if err != nil {
		t.Fatal(err)
	}
	// El mismo JPEG sin su marca APP14: las tintas ya no se leen invertidas.
	i := bytes.Index(cmyk, []byte{0xFF, 0xEE})
	if i < 0 {
		t.Fatal("testdata/jpeg/cmyk-adobe.jpg no trae la marca de Adobe")
	}
	largo := int(cmyk[i+2])<<8 | int(cmyk[i+3])
	sinMarca := append(append([]byte{}, cmyk[:i]...), cmyk[i+2+largo:]...)

	casos := []struct {
		nombre  string
		datos   []byte
		espacio pdfName
		decode  bool
	}{
		{"gris", bufGris.Bytes(), "DeviceGray", false},
		{"cmyk de Adobe", cmyk, "DeviceCMYK", true},
		{"cmyk sin marca", sinMarca, "DeviceCMYK", false},
	}
	for _, c := range casos {
		salida, err := ImagenesAPDF([]ImagenAPagina{{Datos: c.datos, Nombre: c.nombre + ".jpg"}})
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if !bytes.Contains(salida, c.datos) {
			t.Errorf("%s: el JPEG no viajó intacto", c.nombre)
		}
		d, err := LeerPDF(salida)
		if err != nil {
			t.Fatal(err)
		}
		recursos, _ := d.resolver(d.paginas[0].dict["Resources"]).(pdfDict)
		xo, _ := d.resolver(recursos["XObject"]).(pdfDict)
		im, _ := d.resolver(xo["Im0"]).(*pdfStream)
		if im == nil {
			t.Fatalf("%s: la imagen no llegó a la página", c.nombre)
		}
		if got := im.Dict["ColorSpace"]; got != c.espacio {
			t.Errorf("%s: /ColorSpace = %v, quería %s", c.nombre, got, c.espacio)
		}
		if _, hay := im.Dict["Decode"]; hay != c.decode {
			t.Errorf("%s: /Decode presente = %v, quería %v", c.nombre, hay, c.decode)
		}
	}

	// Y la franja roja del CMYK de Adobe se pinta roja, no casi negra.
	salida, err := ImagenesAPDF([]ImagenAPagina{{Datos: cmyk, Nombre: "cmyk.jpg"}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	rgba, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if px := rgba.RGBAAt(3, 4); px.R < 150 || px.G > 100 || px.B > 100 {
		t.Errorf("la franja roja salió %v", px)
	}
}

// TestFotoConOrientacionEXIFSaleDerecha: un móvil guarda la foto como salió del
// sensor y dice en el EXIF cómo girarla. La página la tiene que enseñar como
// cualquier visor de fotos, en las ocho orientaciones, y lo que manda es
// photos/render.Orientar, que está probado sobre píxeles.
func TestFotoConOrientacionEXIFSaleDerecha(t *testing.T) {
	// Cuatro cuadrantes de colores distintos y una foto más ancha que alta: así
	// cada una de las ocho sale distinta y un giro con los lados sin cambiar se ve.
	const ancho, alto = 40, 20
	colores := [4]color.RGBA{{220, 30, 30, 255}, {30, 180, 60, 255}, {30, 50, 210, 255}, {230, 200, 30, 255}}
	src := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			src.SetRGBA(x, y, colores[2*(y*2/alto)+x*2/ancho])
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	cerca := func(a, b color.RGBA) bool {
		d := func(x, y uint8) int { return max(int(x), int(y)) - min(int(x), int(y)) }
		return d(a.R, b.R) < 40 && d(a.G, b.G) < 40 && d(a.B, b.B) < 40
	}
	for o := uint16(1); o <= 8; o++ {
		foto := conOrientacionEXIF(buf.Bytes(), o)
		salida, err := ImagenesAPDF([]ImagenAPagina{{Datos: foto, Nombre: "foto.jpg"}})
		if err != nil {
			t.Fatalf("orientación %d: %v", o, err)
		}
		d, err := LeerPDF(salida)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(salida, foto) {
			t.Errorf("orientación %d: el JPEG no viajó intacto", o)
		}
		got, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		decodificada, err := jpeg.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		want := render.Orientar(decodificada, model.Orientacion(o))
		wb, gb := want.Bounds(), got.Bounds()
		if wb.Dx() != gb.Dx() || wb.Dy() != gb.Dy() {
			t.Errorf("orientación %d: página de %d×%d, quería %d×%d", o, gb.Dx(), gb.Dy(), wb.Dx(), wb.Dy())
			continue
		}
		for _, f := range [][2]int{{1, 1}, {3, 1}, {1, 3}, {3, 3}} {
			x, y := f[0]*wb.Dx()/4, f[1]*wb.Dy()/4
			w := color.RGBAModel.Convert(want.At(wb.Min.X+x, wb.Min.Y+y)).(color.RGBA)
			if g := got.RGBAAt(gb.Min.X+x, gb.Min.Y+y); !cerca(g, w) {
				t.Errorf("orientación %d, punto (%d,%d): %v, quería %v", o, x, y, g, w)
			}
		}
	}
}

// conOrientacionEXIF mete en un JPEG un APP1 con la etiqueta 0x0112 y nada más.
// photos/contrato.ConExif lo hace completo, pero importa este paquete.
func conOrientacionEXIF(jpg []byte, o uint16) []byte {
	bloque := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, byte(o >> 8), byte(o), 0, 0, 0, 0, 0, 0}
	cuerpo := append([]byte("Exif\x00\x00"), bloque...)
	out := append([]byte{}, jpg[:2]...)
	out = append(out, 0xFF, 0xE1, byte((len(cuerpo)+2)>>8), byte(len(cuerpo)+2))
	out = append(out, cuerpo...)
	return append(out, jpg[2:]...)
}

// TestImagenesAPDFBMPYTIFF: Drive deja combinar con un PDF un BMP o un TIFF
// (docs_pdf_motor.go), y aquí no se sabían leer.
func TestImagenesAPDFBMPYTIFF(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 4))
	for i := range src.Pix {
		src.Pix[i] = [4]uint8{200, 30, 30, 255}[i%4]
	}
	var conBMP, conTIFF bytes.Buffer
	if err := bmp.Encode(&conBMP, src); err != nil {
		t.Fatal(err)
	}
	if err := tiff.Encode(&conTIFF, src, &tiff.Options{Compression: tiff.Deflate}); err != nil {
		t.Fatal(err)
	}
	for nombre, datos := range map[string][]byte{"a.bmp": conBMP.Bytes(), "a.tiff": conTIFF.Bytes()} {
		paginas := paginasDeImagenes(t, ImagenAPagina{Datos: datos, Nombre: nombre})
		if len(paginas) != 1 {
			t.Fatalf("%s: %d páginas", nombre, len(paginas))
		}
		if c := paginas[0].RGBAAt(4, 2); c.R < 180 || c.G > 60 || c.B > 60 {
			t.Errorf("%s: sale %v, quería rojo", nombre, c)
		}
	}
}

// TestTIFFDeVariasHojasUnaPaginaPorHoja: un TIFF de escáner trae todas las
// hojas en un fichero, y salía solo la primera.
func TestTIFFDeVariasHojasUnaPaginaPorHoja(t *testing.T) {
	datos, err := os.ReadFile("testdata/tiff/tres-hojas.tiff")
	if err != nil {
		t.Fatal(err)
	}
	paginas := paginasDeImagenes(t, ImagenAPagina{Datos: datos, Nombre: "escaneo.tiff"})
	quiero := []struct {
		ancho, alto int
		color       color.RGBA
	}{
		{8, 4, color.RGBA{200, 30, 30, 255}},
		{6, 6, color.RGBA{30, 50, 210, 255}},
		{4, 4, color.RGBA{128, 128, 128, 255}},
	}
	if len(paginas) != len(quiero) {
		t.Fatalf("%d páginas, quería %d", len(paginas), len(quiero))
	}
	for i, q := range quiero {
		b := paginas[i].Bounds()
		if b.Dx() != q.ancho || b.Dy() != q.alto {
			t.Errorf("hoja %d: %d×%d, quería %d×%d", i+1, b.Dx(), b.Dy(), q.ancho, q.alto)
			continue
		}
		if c := paginas[i].RGBAAt(q.ancho/2, q.alto/2); !cercaRGBA(c, q.color) {
			t.Errorf("hoja %d: %v, quería %v", i+1, c, q.color)
		}
	}
}

// TestTIFFDeFaxConSuPolaridad: golang.org/x/image/tiff lee el fax CCITT como
// si el cero fuera siempre blanco. Los dos ficheros llevan los mismos datos y
// solo cambia /PhotometricInterpretation; libtiff los lee al revés uno de otro.
func TestTIFFDeFaxConSuPolaridad(t *testing.T) {
	for fichero, izquierdaNegra := range map[string]bool{
		"testdata/tiff/fax-g4-negro-es-cero.tiff":  true,
		"testdata/tiff/fax-g4-blanco-es-cero.tiff": false,
	} {
		datos, err := os.ReadFile(fichero)
		if err != nil {
			t.Fatal(err)
		}
		pag := paginasDeImagenes(t, ImagenAPagina{Datos: datos, Nombre: "fax.tiff"})[0]
		izquierda, derecha := pag.RGBAAt(3, 4).R, pag.RGBAAt(12, 4).R
		if (izquierda < 128) != izquierdaNegra || (derecha < 128) == izquierdaNegra {
			t.Errorf("%s: izquierda %d, derecha %d; la izquierda negra: %v", fichero, izquierda, derecha, izquierdaNegra)
		}
	}
}

// TestTIFFConLasHojasEnCirculoOSinFin: la cadena de hojas la escribe quien hizo
// el fichero. Una que vuelve sobre sí misma se corta ahí, y una de más hojas de
// las que se admiten es un error, no medio millar de páginas.
func TestTIFFConLasHojasEnCirculoOSinFin(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	if err := tiff.Encode(&buf, src, nil); err != nil {
		t.Fatal(err)
	}
	una := buf.Bytes()
	ifd := binary.LittleEndian.Uint32(una[4:8])
	n := int(binary.LittleEndian.Uint16(una[ifd:]))
	tam := 2 + 12*n

	circular := bytes.Clone(una)
	binary.LittleEndian.PutUint32(circular[int(ifd)+tam:], ifd)
	if _, hojas := hojasTIFF(circular); len(hojas) != 1 {
		t.Errorf("una hoja que apunta a sí misma da %d hojas", len(hojas))
	}
	if got := paginasDeImagenes(t, ImagenAPagina{Datos: circular, Nombre: "c.tiff"}); len(got) != 1 {
		t.Errorf("una hoja que apunta a sí misma da %d páginas", len(got))
	}

	// La misma hoja repetida: cada copia de la IFD apunta a los mismos datos,
	// que van por desplazamiento absoluto, y encadena con la siguiente.
	sinFin := bytes.Clone(una)
	anterior := int(ifd) + tam
	for range maxImagenesPorPDF + 10 {
		nueva := uint32(len(sinFin)) //nolint:gosec // G115: el fichero de prueba mide unos KiB
		binary.LittleEndian.PutUint32(sinFin[anterior:], nueva)
		sinFin = append(sinFin, una[ifd:int(ifd)+tam]...)
		anterior = len(sinFin)
		sinFin = append(sinFin, 0, 0, 0, 0)
	}
	if _, hojas := hojasTIFF(sinFin); len(hojas) != maxImagenesPorPDF+1 {
		t.Errorf("hojasTIFF siguió hasta %d hojas", len(hojas))
	}
	if _, err := ImagenesAPDF([]ImagenAPagina{{Datos: sinFin, Nombre: "s.tiff"}}); err == nil {
		t.Error("un TIFF de más hojas de las que se admiten dio un PDF")
	}
}

// TestEscaneoEnGrisYEnBlancoYNegro: la hoja de un escáner va en gris o a un bit
// por píxel, no en RGB de 8 bits, que la hacía veinte veces más pesada que el
// fichero de origen. 13 de ancho: cada fila se completa hasta el byte.
func TestEscaneoEnGrisYEnBlancoYNegro(t *testing.T) {
	const ancho, alto = 13, 6
	byn := image.NewGray(image.Rect(0, 0, ancho, alto))
	gris := image.NewGray(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			if (x+y)%3 != 0 {
				byn.SetGray(x, y, color.Gray{Y: 255})
			}
			gris.SetGray(x, y, color.Gray{Y: uint8(x * 19)})
		}
	}
	casos := []struct {
		nombre string
		img    *image.Gray
		bits   int64
	}{{"blanco y negro", byn, 1}, {"gris", gris, 8}}
	for _, c := range casos {
		var buf bytes.Buffer
		if err := png.Encode(&buf, c.img); err != nil {
			t.Fatal(err)
		}
		salida, err := ImagenesAPDF([]ImagenAPagina{{Datos: buf.Bytes(), Nombre: c.nombre + ".png"}})
		if err != nil {
			t.Fatal(err)
		}
		d, err := LeerPDF(salida)
		if err != nil {
			t.Fatal(err)
		}
		recursos, _ := d.resolver(d.paginas[0].dict["Resources"]).(pdfDict)
		xo, _ := d.resolver(recursos["XObject"]).(pdfDict)
		im, _ := d.resolver(xo["Im0"]).(*pdfStream)
		if im == nil {
			t.Fatalf("%s: la imagen no llegó a la página", c.nombre)
		}
		if im.Dict["ColorSpace"] != pdfName("DeviceGray") || im.Dict["BitsPerComponent"] != c.bits {
			t.Errorf("%s: %v de %v bits, quería DeviceGray de %d", c.nombre, im.Dict["ColorSpace"], im.Dict["BitsPerComponent"], c.bits)
		}
		pag, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		for y := range alto {
			for x := range ancho {
				quiero := c.img.GrayAt(x, y).Y
				if got := pag.RGBAAt(x, y); max(got.R, quiero)-min(got.R, quiero) > 3 {
					t.Fatalf("%s: (%d,%d) = %v, quería %d", c.nombre, x, y, got, quiero)
				}
			}
		}
	}
}

// paginasDeImagenes convierte las imágenes y pinta cada página a 72 ppp.
func paginasDeImagenes(t *testing.T, imagenes ...ImagenAPagina) []*image.RGBA {
	t.Helper()
	salida, err := ImagenesAPDF(imagenes)
	if err != nil {
		t.Fatalf("ImagenesAPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]*image.RGBA, d.NumPaginas())
	for i := range out {
		if out[i], err = d.RenderizarPaginaRGBA(i, OpcionesRender{Escala: 1}); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// TestPNGConTransparenciaConservaElRecorte: sin /SMask, un logotipo con fondo
// recortado sale sobre un rectángulo, que es el fallo más visible de esta
// conversión.
func TestPNGConTransparenciaConservaElRecorte(t *testing.T) {
	salida, err := ImagenesAPDF([]ImagenAPagina{{Datos: pngDePrueba(t, 32, 32, true), Nombre: "logo.png"}})
	if err != nil {
		t.Fatalf("ImagenesAPDF: %v", err)
	}
	if !bytes.Contains(salida, []byte("/SMask")) {
		t.Error("se perdió la transparencia del PNG")
	}
}

func TestImagenesAPDFRechazaLoQueNoEsImagen(t *testing.T) {
	_, err := ImagenesAPDF([]ImagenAPagina{{Datos: []byte("esto no es una imagen"), Nombre: "x.txt"}})
	if err == nil {
		t.Error("un fichero que no es imagen debe fallar con un mensaje, no colarse")
	}
	if _, err := ImagenesAPDF(nil); err == nil {
		t.Error("sin imágenes no hay PDF")
	}
}

// --- Comprimir ---------------------------------------------------------------

func TestComprimirRecomprimeLosFlujosSueltos(t *testing.T) {
	// El escritor de la casa emite el contenido SIN comprimir, así que este
	// documento es justo el caso que la compresión sin pérdida resuelve.
	d := docDePrueba(t, strings.Repeat("una linea de texto que se repite mucho. ", 40))
	salida, res, err := ComprimirPDF(d, CompresionSinPerdida)
	if err != nil {
		t.Fatalf("ComprimirPDF: %v", err)
	}
	if res.FlujosRecomprimidos == 0 {
		t.Error("no se recomprimió ningún flujo y había contenido sin comprimir")
	}
	if res.Despues >= res.Antes {
		t.Errorf("no bajó de tamaño: %d → %d", res.Antes, res.Despues)
	}
	// Sin pérdida quiere decir SIN PÉRDIDA: el texto tiene que seguir ahí.
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF comprimido no abre: %v", err)
	}
	texto, err := d2.TextoPlano(0)
	if err != nil {
		t.Fatalf("TextoPlano: %v", err)
	}
	if !strings.Contains(texto, "una linea de texto") {
		t.Errorf("comprimir se llevó el contenido: %q", texto)
	}
}

// TestComprimirNoDevuelveAlgoMasGordo es la garantía que hace usable la
// herramienta: sobre un documento ya optimizado, «comprimir» no puede empeorarlo.
func TestComprimirNoDevuelveAlgoMasGordo(t *testing.T) {
	d := docDePrueba(t, "x")
	salida, res, err := ComprimirPDF(d, CompresionEquilibrada)
	if err != nil {
		t.Fatalf("ComprimirPDF: %v", err)
	}
	if len(salida) > res.Antes {
		t.Errorf("el resultado (%d) es mayor que el original (%d)", len(salida), res.Antes)
	}
	if res.Ahorro() < 0 {
		t.Errorf("ahorro negativo: %d %%", res.Ahorro())
	}
}

// Salvo si el original está roto: lo que se reparó al abrirlo sale reparado,
// aunque pese más. Devolver el original era devolver un fichero que PDFium no
// abre (56 de los 1780 dañados a propósito).
func TestComprimirUnFicheroReparadoNoDevuelveElRoto(t *testing.T) {
	// Ya comprimido, para que la copia no pueda pesar menos que el original.
	sano, err := LeerPDF(docDosHojas(t, "Uno", "Dos"))
	if err != nil {
		t.Fatal(err)
	}
	comprimido, _, err := ComprimirPDF(sano, CompresionSinPerdida)
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDF(startxrefACero(t, comprimido))
	if err != nil {
		t.Fatal(err)
	}
	if !d.EstabaDanado() {
		t.Fatal("el fichero de prueba no está roto")
	}
	salida, _, err := ComprimirPDF(d, CompresionSinPerdida)
	if err != nil {
		t.Fatalf("ComprimirPDF: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	if d2.EstabaDanado() {
		t.Error("comprimir devolvió el fichero roto")
	}
	if got := textoDeTodo(t, d2); got != "Uno\nDos" {
		t.Errorf("texto %q", got)
	}
}

func TestComprimirRecodificaLasImagenes(t *testing.T) {
	// Un PDF con una imagen PNG grande dentro: al comprimir se recodifica a JPEG.
	origen, err := ImagenesAPDF([]ImagenAPagina{{Datos: pngDePrueba(t, 300, 300, false), Nombre: "f.png"}})
	if err != nil {
		t.Fatalf("ImagenesAPDF: %v", err)
	}
	d, err := LeerPDF(origen)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	salida, res, err := ComprimirPDF(d, CompresionEquilibrada)
	if err != nil {
		t.Fatalf("ComprimirPDF: %v", err)
	}
	if res.ImagenesTocadas == 0 {
		t.Fatal("no se recodificó ninguna imagen")
	}
	if res.Despues >= res.Antes {
		t.Errorf("no bajó: %d → %d", res.Antes, res.Despues)
	}
	// Y la página tiene que seguir enseñando la foto.
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el comprimido no abre: %v", err)
	}
	svg, err := d2.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(svg, "<image ") {
		t.Errorf("la imagen desapareció al comprimir: %s", primerasLineas(svg))
	}
}

func TestAhorroRedondeado(t *testing.T) {
	if got := (ResultadoCompresion{Antes: 1000, Despues: 250}).Ahorro(); got != 75 {
		t.Errorf("ahorro = %d, quería 75", got)
	}
	if got := (ResultadoCompresion{}).Ahorro(); got != 0 {
		t.Errorf("sin datos el ahorro es 0, dio %d", got)
	}
}

// --- Recortar ----------------------------------------------------------------

func TestRecortarFijaLaCajaVisible(t *testing.T) {
	salida, err := RecortarPDF(docDePrueba(t, "con margenes"), [4]float64{20, 30, 20, 30})
	if err != nil {
		t.Fatalf("RecortarPDF: %v", err)
	}
	if !bytes.Contains(salida, []byte("/CropBox")) {
		t.Fatal("no se escribió /CropBox")
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el recortado no abre: %v", err)
	}
	// El contenido NO se toca: recortar es decir qué se enseña, no destruir.
	texto, err := d.TextoPlano(0)
	if err != nil {
		t.Fatalf("TextoPlano: %v", err)
	}
	if !strings.Contains(texto, "con margenes") {
		t.Errorf("recortar se llevó el texto: %q", texto)
	}
}

func TestRecortarRechazaMargenesImposibles(t *testing.T) {
	d := docDePrueba(t, "x")
	if _, err := RecortarPDF(d, [4]float64{5000, 0, 5000, 0}); err == nil {
		t.Error("unos márgenes que dejan la página sin contenido deben fallar")
	}
	if _, err := RecortarPDF(d, [4]float64{-5, 0, 0, 0}); err == nil {
		t.Error("un margen negativo no tiene sentido")
	}
}

// FuzzImagenesAPDF: ningún fichero tumba «imágenes a PDF», ni un TIFF con la
// cadena de hojas rota, ni la cabecera de un JPEG o un BMP a medias. Lo que
// sale, si sale, se vuelve a abrir.
func FuzzImagenesAPDF(f *testing.F) {
	for _, nombre := range []string{"fax-g4-negro-es-cero.tiff", "tres-hojas.tiff"} {
		datos, err := os.ReadFile("testdata/tiff/" + nombre)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(datos)
	}
	if datos, err := os.ReadFile("testdata/jpeg/cmyk-adobe.jpg"); err == nil {
		f.Add(datos)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	img.Pix[3] = 0x80
	var conJPEG, conPNG, conBMP bytes.Buffer
	if jpeg.Encode(&conJPEG, img, nil) != nil || png.Encode(&conPNG, img) != nil ||
		bmp.Encode(&conBMP, image.NewGray(img.Rect)) != nil {
		f.Fatal("no se pudieron generar las semillas")
	}
	f.Add(conOrientacionEXIF(conJPEG.Bytes(), 6))
	f.Add(conPNG.Bytes())
	f.Add(conBMP.Bytes())
	f.Fuzz(func(_ *testing.T, datos []byte) {
		if len(datos) > 1<<16 {
			return
		}
		salida, err := ImagenesAPDF([]ImagenAPagina{{Datos: datos, Nombre: "f"}})
		if err != nil {
			return
		}
		if _, err := LeerPDF(salida); err != nil {
			panic("lo que sale de «imágenes a PDF» no se abre: " + err.Error())
		}
	})
}
