// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"strings"
	"time"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

const (
	// maxPixelesDeImagen y maxLadoDeImagen son los de una imagen: 65.535 es lo que cabe en la
	// cabecera de un JPEG. La que pasaría sale a menos resolución.
	maxPixelesDeImagen = 150 << 20
	maxLadoDeImagen    = 65_000
	// pppMinimos: con todas las páginas en una imagen, por debajo ya no se leen.
	pppMinimos = 50
	// maxPixelesDeExportar y maxBytesDeImagenes acotan lo que se hace de una vez. Quien quiera más
	// lo pide por partes.
	maxPixelesDeExportar = 1 << 30
	maxBytesDeImagenes   = 128 << 20
	// maxPixelesDeBanda es lo que se pinta de cada vez: un A4 a 300 ppp cabe entero.
	maxPixelesDeBanda = 10 << 20
	// filasAtras son las que el JPEG lee a la vez, de 16 en 16.
	filasAtras = 16
)

// ErrImagenesDeMas: no caben tantas páginas a esa resolución.
var ErrImagenesDeMas = &OperationFailure{Status: 422, Code: "pdf_images_too_big", Message: "Too many pages at that resolution. Choose fewer pages or a lower resolution."}

// enImagenes saca esas páginas en imágenes, y dice de qué tipo es lo que sale: la imagen si solo es
// una, un TIFF con todas, o un ZIP con cada una en la suya.
func (d *PDFDoc) enImagenes(paginas []int, op pdfoficina.Opciones) ([]byte, string, error) {
	if op.PPP == 0 {
		op.PPP = pdfoficina.PPPDeSiempre
	}
	if op.Calidad == 0 {
		op.Calidad = pdfoficina.CalidadDeSiempre
	}
	if op.PPP < 10 || op.PPP > 1200 {
		return nil, "", inputError("The resolution must be between 10 and 1200 pixels per inch.")
	}
	if op.Calidad < 1 || op.Calidad > 100 {
		return nil, "", inputError("The quality must be between 1 and 100.")
	}
	if op.Color != "" && op.Color != pdfoficina.EnGrises && op.Color != pdfoficina.EnBlancoYNegro {
		return nil, "", inputError(`The color must be "gris", "bn" or empty.`)
	}
	if op.Desde < 0 || op.Desde > math.MaxUint32 {
		return nil, "", ErrImagenesDeMas
	}
	var grupos [][]int // las páginas de cada imagen
	vistas := map[int]bool{}
	for _, p := range paginas {
		switch {
		case vistas[p]: // repetida, es la misma imagen
		case op.Una && op.Formato != pdfoficina.TIFF && len(grupos) > 0:
			grupos[0] = append(grupos[0], p)
		default:
			grupos = append(grupos, []int{p})
		}
		vistas[p] = true
	}
	s := salidaDeImagenes{d: d, op: op, fuentes: map[string]*fuentePDF{}}
	if err := s.medir(grupos); err != nil {
		return nil, "", err
	}
	tipo := pdfoficina.TipoDe(op.Formato)
	if op.Formato == pdfoficina.TIFF {
		datos, err := s.tiff()
		return datos, tipo, err
	}
	if len(s.tiras) == 1 {
		datos, err := s.codificar(s.tiras[0])
		return datos, tipo, err
	}
	datos, err := s.zip()
	return datos, "application/zip", err
}

type salidaDeImagenes struct {
	d       *PDFDoc
	op      pdfoficina.Opciones
	fuentes map[string]*fuentePDF
	tiras   []*tira // una por imagen
}

// medir hace la tira de cada grupo de páginas, sin pintar nada todavía.
func (s *salidaDeImagenes) medir(grupos [][]int) error {
	pixeles := 0
	for _, g := range grupos {
		t, err := s.nuevaTira(g)
		if err != nil {
			return err
		}
		if pixeles += t.ancho * t.alto; pixeles > maxPixelesDeExportar {
			return ErrImagenesDeMas
		}
		s.tiras = append(s.tiras, t)
	}
	return nil
}

// nombre es el de una imagen dentro del ZIP: el del documento y el número de la página.
func (s *salidaDeImagenes) nombre(pagina int) string {
	base := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '-'
		}
		return r
	}, s.op.Nombres.Documento))
	if base = strings.TrimLeft(base, "."); base != "" {
		base += "-"
	}
	total := s.d.NumPaginas()
	return fmt.Sprintf("%s%0*d.%s", base, len(fmt.Sprint(total)), pagina+1, s.op.Formato)
}

func (s *salidaDeImagenes) zip() ([]byte, error) {
	var b bytes.Buffer
	z, ahora := zip.NewWriter(&b), time.Now()
	for _, t := range s.tiras {
		datos, err := s.codificar(t)
		if err != nil {
			return nil, err
		}
		if b.Len()+len(datos) > maxBytesDeImagenes {
			return nil, ErrImagenesDeMas
		}
		// Ya van comprimidas; y con el tamaño delante, que hay quien no las abre si va detrás.
		h := &zip.FileHeader{
			Name: s.nombre(t.hojas[0].pagina), Method: zip.Store, CRC32: crc32.ChecksumIEEE(datos),
			CompressedSize64: uint64(len(datos)), UncompressedSize64: uint64(len(datos)),
		}
		h.SetModTime(ahora) //nolint:staticcheck // SA1019: CreateRaw no mira Modified.
		w, err := z.CreateRaw(h)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(datos); err != nil {
			return nil, err
		}
	}
	err := z.Close()
	return b.Bytes(), err
}

// codificar da la imagen en PNG o en JPEG, con su resolución: así mide lo que la hoja al imprimirla.
func (s *salidaDeImagenes) codificar(t *tira) ([]byte, error) {
	if s.op.Formato == pdfoficina.PNG {
		if s.op.Entrelazado {
			return s.codificarPNGEntrelazado(t)
		}
		porMetro := binary.BigEndian.AppendUint32(nil, uint32(math.Round(t.ppp/0.0254)))
		trozo := append(append(append([]byte("pHYs"), porMetro...), porMetro...), 1)
		trozo = binary.BigEndian.AppendUint32(trozo, crc32.ChecksumIEEE(trozo))
		w := escritorDeImagen{donde: 33, algo: append([]byte{0, 0, 0, 9}, trozo...)}
		err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&w, t)
		return w.b.Bytes(), cmp.Or(t.err, err)
	}
	var im image.Image = t
	if t.color != tiraEnColor { // el JPEG solo sale en gris si se le da así
		gris := image.NewGray(t.Bounds())
		for y := range t.alto {
			copy(gris.Pix[y*gris.Stride:], t.fila(y))
		}
		im = gris
	}
	densidad := binary.BigEndian.AppendUint16(nil, uint16(math.Round(t.ppp)))
	jfif := append([]byte{0xFF, 0xE0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 2, 1}, densidad...)
	w := escritorDeImagen{donde: 2, algo: append(append(jfif, densidad...), 0, 0)}
	err := jpeg.Encode(&w, im, &jpeg.Options{Quality: s.op.Calidad})
	return w.b.Bytes(), cmp.Or(t.err, err)
}

// escritorDeImagen guarda lo que se escribe, hasta [maxBytesDeImagenes], y mete algo en su sitio.
type escritorDeImagen struct {
	b     bytes.Buffer
	donde int
	algo  []byte
}

func (w *escritorDeImagen) Write(p []byte) (int, error) {
	if w.b.Len()+len(p) > maxBytesDeImagenes {
		return 0, ErrImagenesDeMas
	}
	resto := p
	if antes := w.donde - w.b.Len(); w.algo != nil && antes <= len(p) {
		w.b.Write(p[:antes])
		w.b.Write(w.algo)
		w.algo, resto = nil, p[antes:]
	}
	w.b.Write(resto)
	return len(p), nil
}

// --- La tira ------------------------------------------------------------------------

type colorDeImagen int

const (
	tiraEnColor colorDeImagen = iota
	tiraEnGrises
	tiraEnTinta
)

// hojaDeTira es una página en su sitio de la imagen.
type hojaDeTira struct{ pagina, x, y, ancho, alto int }

// tira es una imagen con una página, o varias una debajo de otra, que se pinta por bandas según se
// lee, de arriba abajo: un A3 a 600 ppp entero serían 280 MiB. Se puede volver a leer
// [filasAtras] filas atrás.
type tira struct {
	d     *PDFDoc
	opts  OpcionesRender
	hojas []hojaDeTira
	ancho int
	alto  int
	ppp   float64
	color colorDeImagen

	banda        int    // los píxeles que se pintan de cada vez
	filas        []byte // de la desde a la hasta, a muestras bytes por píxel
	desde, hasta int
	tinta        tramadoDeTinta
	err          error
}

// ResolucionDeImagen es a cuántos píxeles por pulgada cabe una imagen con esas páginas, que miden eso
// en puntos, una debajo de otra. No pasa de la que se quiere.
func ResolucionDeImagen(medidas [][2]float64, quiere float64) float64 {
	var ancho, alto float64
	for _, m := range medidas {
		ancho, alto = max(ancho, m[0]), alto+m[1]
	}
	return min(quiere, 72*maxLadoDeImagen/ancho, 72*maxLadoDeImagen/alto, 72*math.Sqrt(maxPixelesDeImagen/(ancho*alto)))
}

func (s *salidaDeImagenes) nuevaTira(paginas []int) (*tira, error) {
	t := &tira{d: s.d, banda: maxPixelesDeBanda}
	switch s.op.Color {
	case pdfoficina.EnGrises:
		t.color = tiraEnGrises
	case pdfoficina.EnBlancoYNegro:
		t.color = tiraEnTinta
	}
	medidas := make([][2]float64, len(paginas))
	for i, n := range paginas {
		p, err := s.d.Pagina(n)
		if err != nil {
			return nil, err
		}
		medidas[i] = [2]float64{p.Ancho, p.Alto}
	}
	quiere := float64(s.op.PPP)
	if t.ppp = ResolucionDeImagen(medidas, quiere); len(paginas) > 1 && t.ppp < min(quiere, pppMinimos) {
		return nil, ErrImagenesDeMas
	}
	escala := t.ppp / 72
	t.opts = OpcionesRender{Escala: escala, fuentes: s.fuentes}
	for _, m := range medidas {
		t.ancho = max(t.ancho, pixelesDe(m[0], escala))
	}
	for i, m := range medidas {
		h := hojaDeTira{pagina: paginas[i], y: t.alto, ancho: pixelesDe(m[0], escala), alto: pixelesDe(m[1], escala)}
		h.x = (t.ancho - h.ancho) / 2
		t.hojas = append(t.hojas, h)
		t.alto += h.alto
	}
	return t, nil
}

func (t *tira) muestras() int {
	if t.color == tiraEnColor {
		return 4
	}
	return 1
}

// fila da los bytes de una: cuatro por píxel a todo color —el último no dice nada— y si no, uno; en
// blanco y negro, 0 o 255.
func (t *tira) fila(y int) []byte {
	for y >= t.hasta {
		t.avanzar()
	}
	largo := t.ancho * t.muestras()
	return t.filas[(y-t.desde)*largo:][:largo]
}

// avanzar pinta la banda siguiente.
func (t *tira) avanzar() {
	h := t.hojas[0]
	for h.y+h.alto <= t.hasta {
		t.hojas = t.hojas[1:]
		h = t.hojas[0]
	}
	n := t.ancho * t.muestras()
	quedan := min(filasAtras, t.hasta-t.desde)
	copy(t.filas, t.filas[(t.hasta-t.desde-quedan)*n:])
	local := t.hasta - h.y
	alto := min(h.alto-local, max(filasAtras, t.banda/h.ancho))
	largo := (quedan + alto) * n
	if cap(t.filas) < largo {
		t.filas = append(make([]byte, 0, largo), t.filas[:quedan*n]...)
	}
	t.filas = t.filas[:largo]
	t.desde, t.hasta = t.hasta-quedan, t.hasta+alto
	nuevas := t.filas[quedan*n:]
	for i := range nuevas {
		nuevas[i] = 255
	}
	banda := t.pintar(h, local, alto)
	for y := range alto {
		if banda != nil {
			t.poner(nuevas[y*n+h.x*t.muestras():], banda.Pix[y*banda.Stride:][:4*h.ancho])
		}
		if t.color == tiraEnTinta {
			t.tinta.fila(nuevas[y*n:][:n])
		}
	}
}

func (t *tira) pintar(h hojaDeTira, desde, alto int) *image.RGBA {
	if t.err != nil {
		return nil
	}
	p, err := t.d.Pagina(h.pagina)
	if err == nil {
		opts := t.opts
		opts.trozo = image.Rect(0, desde, h.ancho, desde+alto)
		var banda *image.RGBA
		if banda, err = t.d.pintarPagina(h.pagina, p, opts.Escala, opts); err == nil {
			return banda
		}
	}
	t.err = err
	return nil
}

// poner deja en la tira una fila de la página, en el color que se quiere.
func (t *tira) poner(donde, pix []byte) {
	if t.color == tiraEnColor {
		copy(donde, pix)
		return
	}
	for x := range len(pix) / 4 {
		donde[x] = luz(pix[4*x], pix[4*x+1], pix[4*x+2])
	}
}

// La tira como image.Image, que es como la quieren los codificadores.

func (t *tira) Bounds() image.Rectangle { return image.Rect(0, 0, t.ancho, t.alto) }

func (t *tira) Opaque() bool { return true }

var blancoYNegro = color.Palette{color.Gray{}, color.Gray{Y: 255}}

func (t *tira) ColorModel() color.Model {
	switch t.color {
	case tiraEnGrises:
		return color.GrayModel
	case tiraEnTinta:
		return blancoYNegro
	case tiraEnColor:
	}
	return color.RGBAModel
}

// colorDeTira señala los cuatro bytes de un píxel, para no reservar memoria con cada uno.
type colorDeTira [4]byte

func (c *colorDeTira) RGBA() (r, g, b, a uint32) {
	return uint32(c[0]) * 0x101, uint32(c[1]) * 0x101, uint32(c[2]) * 0x101, 0xFFFF
}

func (t *tira) At(x, y int) color.Color {
	fila := t.fila(y)
	if t.color == tiraEnColor {
		return (*colorDeTira)(fila[4*x:])
	}
	return color.Gray{Y: fila[x]}
}

// ColorIndexAt es el de [blancoYNegro].
func (t *tira) ColorIndexAt(x, y int) uint8 { return t.fila(y)[x] & 1 }

// --- Blanco y negro -----------------------------------------------------------------

// tramadoDeTinta pasa los grises a tinta o papel, fila a fila. Lo que cambia de golpe —una letra, una
// raya— se corta por la mitad, y queda limpio; en lo demás —una foto, un fondo gris— cada píxel
// reparte lo que le sobra a los de al lado (Floyd y Steinberg), y de lejos se sigue viendo su gris.
type tramadoDeTinta struct {
	arriba      []byte // la fila anterior, como era
	debe, luego []int32
}

// contrasteDeTrazo es lo que cambia en un píxel lo que se corta por la mitad.
const contrasteDeTrazo = 128

func (t *tramadoDeTinta) fila(f []byte) {
	n := len(f)
	if t.arriba == nil {
		t.arriba = bytes.Repeat([]byte{255}, n)
		t.debe, t.luego = make([]int32, n+2), make([]int32, n+2)
	}
	izquierda := f[0]
	for x, v := range f {
		derecha := f[min(x+1, n-1)]
		if max(v, izquierda, derecha, t.arriba[x])-min(v, izquierda, derecha, t.arriba[x]) >= contrasteDeTrazo {
			f[x] = 0
			if v >= 128 {
				f[x] = 255
			}
		} else {
			// Lo que se debe va en dieciseisavos.
			quiere := int32(v) + t.debe[x+1]/16
			f[x] = 0
			if quiere >= 128 {
				f[x] = 255
			}
			resto := quiere - int32(f[x])
			t.debe[x+2] += 7 * resto
			t.luego[x] += 3 * resto
			t.luego[x+1] += 5 * resto
			t.luego[x+2] += resto
		}
		izquierda, t.arriba[x] = v, v
	}
	t.debe, t.luego = t.luego, t.debe
	clear(t.luego)
}
