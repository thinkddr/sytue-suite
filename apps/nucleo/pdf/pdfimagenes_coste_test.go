// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	stddraw "image/draw"
	"math/rand"
	"runtime"
	"strings"
	"testing"
)

// bytesReservados mide la memoria que reserva fn: a diferencia del tiempo, no
// depende de la máquina ni de lo cargada que esté.
func bytesReservados(fn func()) uint64 {
	var antes, despues runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&antes)
	fn()
	runtime.ReadMemStats(&despues)
	return despues.TotalAlloc - antes.TotalAlloc
}

// ceros comprime n bytes a cero: una imagen grande en un flujo pequeño.
func ceros(t *testing.T, n int) string {
	t.Helper()
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	if _, err := w.Write(make([]byte, n)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

const fuenteHelvetica = `/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> /XObject << /Im1 5 0 R >> >>`

// Extraer el texto no descodifica las imágenes de la página. Las descodificaba
// —y las volvía a codificar en PNG— para el OCR, que es el único que las usa:
// el texto de una hoja escaneada a 600 ppp tardaba lo mismo que pintarla.
// VISTO EN ROJO: sin conImagenes, el texto de esta página reservaba 25 MB.
func TestTextoSinDescodificarImagenes(t *testing.T) {
	const lado = 2000
	flujo := ceros(t, lado*lado)
	imagen := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray "+
		"/BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream", lado, lado, len(flujo), flujo)
	d, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im1 Do Q BT /F1 12 Tf 10 50 Td (Hola) Tj ET",
		fuenteHelvetica, imagen))
	if err != nil {
		t.Fatal(err)
	}
	// La primera extracción del proceso carga de una vez lo que comparten todas
	// (unos 2 MB): se paga antes, con la misma letra y sin imagen, para medir
	// solo lo que cuesta la imagen. Sin esto, el test solo pasaba dentro de la
	// suite, detrás de otro que ya lo hubiera cargado.
	calentar, err := LeerPDF(pdfConContenido(t, "BT /F1 12 Tf 10 50 Td (Hola) Tj ET", fuenteHelvetica))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = calentar.TextoPlano(0)
	var texto string
	if n := bytesReservados(func() { texto, err = d.TextoPlano(0) }); n > 2<<20 {
		t.Errorf("el texto reservó %d bytes: descodificó la imagen", n)
	}
	if err != nil || !strings.Contains(texto, "Hola") {
		t.Fatalf("texto %q, %v", texto, err)
	}
	// Saber dónde está tampoco la descodifica.
	var ims []ImagenColocada
	if n := bytesReservados(func() { ims, err = d.ImagenesColocadas(0) }); n > 2<<20 {
		t.Errorf("localizar la imagen reservó %d bytes: la descodificó", n)
	}
	if err != nil || len(ims) != 1 {
		t.Fatalf("no se encuentra la imagen: %d, %v", len(ims), err)
	}
}

// Lo mismo con una imagen en línea (BI … EI), que no pasa por `Do`.
// VISTO EN ROJO: sin mirar `recolectando` en imagenEnLinea, el texto
// descodificaba la imagen en línea.
func TestTextoSinDescodificarImagenesEnLinea(t *testing.T) {
	const lado = 1500
	flujo := ceros(t, lado*lado)
	if strings.Contains(flujo, "EI") {
		t.Skip("el flujo comprimido contiene EI")
	}
	contenido := fmt.Sprintf("q 100 0 0 100 0 0 cm BI /W %d /H %d /CS /G /BPC 8 /F /Fl ID %s EI Q "+
		"BT /F1 12 Tf 10 50 Td (Hola) Tj ET", lado, lado, flujo)
	d, err := LeerPDF(pdfConContenido(t, contenido, fuenteHelvetica))
	if err != nil {
		t.Fatal(err)
	}
	// La primera extracción del proceso carga de una vez lo que comparten todas
	// (unos 2 MB): se paga antes, con la misma letra y sin imagen, para medir
	// solo lo que cuesta la imagen. Sin esto, el test solo pasaba dentro de la
	// suite, detrás de otro que ya lo hubiera cargado.
	calentar, err := LeerPDF(pdfConContenido(t, "BT /F1 12 Tf 10 50 Td (Hola) Tj ET", fuenteHelvetica))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = calentar.TextoPlano(0)
	var texto string
	if n := bytesReservados(func() { texto, err = d.TextoPlano(0) }); n > 2<<20 {
		t.Errorf("el texto reservó %d bytes: descodificó la imagen en línea", n)
	}
	if err != nil || !strings.Contains(texto, "Hola") {
		t.Fatalf("texto %q, %v", texto, err)
	}
}

// pixelesDeMuestras da el mismo color que pasar cada píxel por su cadena CSS,
// en todos los tamaños de muestra y espacios, recuerde o no la combinación.
// VISTO EN ROJO: con la clave sin desplazar cada componente, dos colores RGB
// distintos compartían recuerdo. Guarda también los atajos que no pasan por CSS
// (RGB de 8 bits copiado tal cual, y gris y CMYK de dispositivo en rgb): vistos
// en rojo cruzando dos bytes y quitando la tabla de CMYK.
func TestPixelesDeMuestrasComoElCSS(t *testing.T) {
	paleta := &espacioColor{clase: "Indexed", n: 1, base: espacioRGB, tabla: []byte{255, 0, 0, 0, 0, 255, 9, 99, 199}, maxIdx: 2}
	// Nueve muestras no caben en la clave de los recordados, y las nueve cuentan: el gris es su media.
	media := &funcionPDF{tipo: 4, nSalida: 1, psTokens: tokenizarPS([]byte("{ add add add add add add add add 9 div }"))}
	muchas := &espacioColor{clase: "Sep", n: 9, base: espacioGris, fn: media}
	casos := []struct {
		nombre string
		ec     *espacioColor
		decode []float64
		bpc    int
	}{
		{"gris de 1 bit", espacioGris, nil, 1},
		{"gris de 1 bit invertido", espacioGris, []float64{1, 0}, 1},
		{"gris de 4 bits", espacioGris, nil, 4},
		{"gris de 16 bits", espacioGris, nil, 16},
		{"RGB de 8 bits", espacioRGB, nil, 8},
		{"RGB de 16 bits", espacioRGB, nil, 16},
		{"CMYK de 8 bits", espacioCMYK, nil, 8},
		{"paleta de 2 bits", paleta, nil, 2},
		{"paleta con /Decode", paleta, []float64{2, 0}, 2},
		{"nueve tintas", muchas, nil, 8},
		{"nueve tintas de 16 bits", muchas, nil, 16},
		{"nueve tintas con /Decode", muchas, []float64{1, 0, 1, 0, 1, 0, 1, 0}, 8},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			nc := c.ec.componentes()
			px := nuevosPixelesDeMuestras(c.ec, c.decode, nc, c.bpc, 1<<20)
			maxVal := float64(int(1)<<uint(c.bpc) - 1)
			comp := make([]float64, nc)
			paso := nc * c.bpc
			// Cada píxel de ocho bits o más va repetido tres veces, y solo cambia una muestra del
			// uno al otro: el atajo del píxel de al lado tiene que mirarlas todas.
			datos := make([]byte, 4099)
			for i := range datos {
				datos[i] = byte(i*131 + i/7)
				if n := paso / 8; n > 0 {
					k, j := i/n/3, i%n
					datos[i] = byte(j*29 + (k+n-1-j)/n*53)
				}
			}
			datos[len(datos)-1] = 200 // un píxel a medias no es uno que falta
			// Dos vueltas: la segunda sale de lo recordado. Y se lee más allá del final: lo que el
			// flujo no trae son ceros.
			for vuelta := range 2 {
				for bit := 0; bit <= len(datos)*8+3*paso; bit += paso {
					for k := range nc {
						comp[k] = componenteDeMuestra(c.ec, c.decode, k, float64(leerBits(datos, bit+k*c.bpc, c.bpc)), maxVal)
					}
					r0, g0, b0 := desdeCSS(c.ec.css(comp))
					if r, g, b := px.color(datos, bit); r != r0 || g != g0 || b != b0 {
						t.Fatalf("vuelta %d, bit %d: %d %d %d, se esperaba %d %d %d", vuelta, bit, r, g, b, r0, g0, b0)
					}
				}
			}
		})
	}
}

// Reducir una imagen sin transparencia no la copia antes: NRGBA y RGBA son ahí
// los mismos bytes.
// VISTO EN ROJO: copiándola, reducir 4 MB reservaba 4 MB.
func TestReducirNRGBAOpacaSinCopiarla(t *testing.T) {
	const lado = 1000
	src := image.NewNRGBA(image.Rect(0, 0, lado, lado))
	for i := range src.Pix {
		src.Pix[i] = 255
	}
	src.SetNRGBA(5, 5, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
	var out *image.RGBA
	if n := bytesReservados(func() { out = reducirPorBloques(src, 10, 10) }); n > 1<<20 {
		t.Errorf("reducir reservó %d bytes", n)
	}
	if c := out.RGBAAt(0, 0); c.R != 252 || c.A != 255 {
		t.Errorf("el bloque con un píxel negro de cien: %v", c)
	}
	// Con transparencia sí hay que premultiplicar.
	src.SetNRGBA(50, 50, color.NRGBA{R: 255, G: 255, B: 255, A: 0})
	if c := reducirPorBloques(src, 10, 10).RGBAAt(5, 5); c.A != 252 || c.R != 252 {
		t.Errorf("el bloque con un píxel transparente: %v", c)
	}
}

// Saber cuánto va a salir de un FlateDecode evita crecer duplicando: llegar a
// 1 MiB desde 32 KiB reservaba unos 4 MiB entre copias, y con la previsión
// exacta se reserva una vez. Lo previsto solo da sitio: con cualquier valor sale
// lo mismo.
// VISTO EN ROJO: sin usar lo previsto, 4 MiB.
func TestInflarConPrevisionReservaUnaVez(t *testing.T) {
	const n = 1 << 20
	datos := []byte(ceros(t, n))
	quiero, err := inflar(datos)
	if err != nil || len(quiero) != n {
		t.Fatalf("inflar: %d bytes, %v", len(quiero), err)
	}
	for _, previsto := range []int{0, 1, n - 1, n, n + 1, 1 << 30} {
		if got, err := inflarPrevisto(datos, previsto); err != nil || !bytes.Equal(got, quiero) {
			t.Errorf("previsto %d: %d bytes, %v; quería los mismos %d", previsto, len(got), err, n)
		}
	}
	if r := bytesReservados(func() { _, _ = inflarPrevisto(datos, n) }); r > n+n/2 {
		t.Errorf("con la previsión exacta se reservaron %d bytes, quería menos de %d", r, n+n/2)
	}
}

// Una imagen que se declara enorme en un flujo de pocos bytes no reserva por
// ello: lo previsto no pasa de lo que deflate puede dar, 1032 veces lo
// comprimido.
// VISTO EN ROJO: sin ese tope, diez ceros comprimidos que se declaraban de
// 100 MiB los reservaban.
func TestInflarConPrevisionNoSeFiaDeLaCabecera(t *testing.T) {
	poco := []byte(ceros(t, 10))
	got, err := inflarPrevisto(poco, 100<<20)
	if err != nil || len(got) != 10 {
		t.Fatalf("inflarPrevisto: %d bytes, %v", len(got), err)
	}
	if tope := max(32<<10, 1032*len(poco)+1); cap(got) > tope {
		t.Errorf("reservó %d bytes para 10, quería como mucho %d", cap(got), tope)
	}
}

func TestBytesDeMuestras(t *testing.T) {
	d := &PDFDoc{}
	icc := &pdfStream{Dict: pdfDict{"N": int64(4)}}
	casos := []struct {
		nombre string
		dict   pdfDict
		quiero int
	}{
		{"RGB de 8 bits", pdfDict{"Width": int64(10), "Height": int64(5), "ColorSpace": pdfName("DeviceRGB")}, 150},
		{"gris de 1 bit", pdfDict{"Width": int64(10), "Height": int64(5), "BitsPerComponent": int64(1), "ColorSpace": pdfName("DeviceGray")}, 10},
		{"estarcido", pdfDict{"Width": int64(10), "Height": int64(5), "ImageMask": true}, 10},
		{"ICC de cuatro", pdfDict{"Width": int64(10), "Height": int64(5), "ColorSpace": pdfArray{pdfName("ICCBased"), icc}}, 200},
		{"paleta", pdfDict{"Width": int64(10), "Height": int64(5), "ColorSpace": pdfArray{pdfName("Indexed"), pdfName("DeviceRGB"), int64(1), pdfString("abcdef")}}, 50},
		{"predictor PNG", pdfDict{
			"Width": int64(10), "Height": int64(5), "ColorSpace": pdfName("DeviceRGB"), "Filter": pdfName("FlateDecode"),
			"DecodeParms": pdfDict{"Predictor": int64(15), "Colors": int64(3), "Columns": int64(10)},
		}, 155},
		{"en línea", pdfDict{"W": int64(10), "H": int64(5), "CS": pdfName("RGB"), "BPC": int64(8)}, 150},
		{"espacio por nombre de recurso", pdfDict{"Width": int64(10), "Height": int64(5), "ColorSpace": pdfName("CS0")}, 0},
		{"sin tamaño", pdfDict{"ColorSpace": pdfName("DeviceRGB")}, 0},
		{"de 2³² × 2³²", pdfDict{"Width": int64(1 << 32), "Height": int64(1 << 32), "ColorSpace": pdfName("DeviceRGB")}, 0},
	}
	for _, c := range casos {
		if got := d.bytesDeMuestras(&pdfStream{Dict: c.dict}, 0); got != c.quiero {
			t.Errorf("%s: %d, quería %d", c.nombre, got, c.quiero)
		}
	}
}

// reducirPorBloquesDirecto es la reducción contada de la forma más simple: la
// imagen entera pasada a RGBA y cada píxel sumado al bloque de su columna.
func reducirPorBloquesDirecto(img image.Image, fx, fy int) *image.RGBA {
	b := img.Bounds()
	src := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	stddraw.Draw(src, src.Bounds(), paraXImageEntera(img), b.Min, stddraw.Src)
	oa, oh := ceilDiv(b.Dx(), fx), ceilDiv(b.Dy(), fy)
	out := image.NewRGBA(image.Rect(0, 0, oa, oh))
	for oy := range oh {
		for ox := range oa {
			var s [4]uint64
			n := uint64(0)
			for y := oy * fy; y < min(oy*fy+fy, b.Dy()); y++ {
				for x := ox * fx; x < min(ox*fx+fx, b.Dx()); x++ {
					for c := range 4 {
						s[c] += uint64(src.Pix[y*src.Stride+x*4+c])
					}
					n++
				}
			}
			for c := range 4 {
				out.Pix[oy*out.Stride+ox*4+c] = uint8((s[c] + n/2) / n) //nolint:gosec // G115: media de bytes
			}
		}
	}
	return out
}

// Sumar por bloques y convertir fila a fila da lo mismo que la cuenta directa,
// con cualquier tipo de imagen, bloques que no dividen el tamaño y una imagen
// que no empieza en (0, 0); y un JPEG no se copia entero a RGBA para reducirlo.
// VISTO EN ROJO: leyendo entero el último bloque de una fila que acaba antes, y
// copiando el JPEG entero (5 MB en la prueba).
func TestReducirPorBloquesComoLaCuentaDirecta(t *testing.T) {
	rnd := rand.New(rand.NewSource(3))
	const w, h = 103, 77
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	nrgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	opaca := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(rgba.Pix); i += 4 {
		a := byte(rnd.Intn(256))
		rgba.Pix[i+3], nrgba.Pix[i+3], opaca.Pix[i+3] = a, a, 255
		for c := range 3 {
			rgba.Pix[i+c] = byte(rnd.Intn(int(a) + 1))
			nrgba.Pix[i+c], opaca.Pix[i+c] = byte(rnd.Intn(256)), byte(rnd.Intn(256))
		}
	}
	ycc := image.NewYCbCr(image.Rect(0, 0, w, h), image.YCbCrSubsampleRatio420)
	for _, p := range [][]byte{ycc.Y, ycc.Cb, ycc.Cr} {
		for i := range p {
			p[i] = byte(rnd.Intn(256))
		}
	}
	gris := image.NewGray(image.Rect(0, 0, w, h))
	for i := range gris.Pix {
		gris.Pix[i] = byte(rnd.Intn(256))
	}
	imagenes := map[string]image.Image{
		"RGBA": rgba, "NRGBA": nrgba, "NRGBA opaca": opaca, "YCbCr": ycc, "gris": gris,
		"trozo de RGBA":  rgba.SubImage(image.Rect(9, 5, 90, 70)),
		"trozo de YCbCr": ycc.SubImage(image.Rect(9, 5, 90, 70)),
	}
	for nombre, img := range imagenes {
		for _, f := range [][2]int{{2, 2}, {3, 5}, {7, 1}, {1, 4}, {200, 200}} {
			got, quiero := reducirPorBloques(img, f[0], f[1]), reducirPorBloquesDirecto(img, f[0], f[1])
			if got.Rect != quiero.Rect || !bytes.Equal(got.Pix, quiero.Pix) {
				t.Errorf("%s en bloques de %d×%d: distinto de la cuenta directa", nombre, f[0], f[1])
			}
		}
	}

	grande := image.NewYCbCr(image.Rect(0, 0, 1200, 1000), image.YCbCrSubsampleRatio420)
	if n := bytesReservados(func() { reducirPorBloques(grande, 4, 4) }); n > 1<<20 {
		t.Errorf("reducir un JPEG de 1,2 Mpx reservó %d bytes, quería menos de 1 MiB", n)
	}
}
