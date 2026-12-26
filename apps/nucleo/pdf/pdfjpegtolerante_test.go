// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// El decodificador de JPEG propio, el que entra cuando image/jpeg no lee.
package pdf

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"slices"
	"strconv"
	"testing"
)

// --- Un codificador de JPEG para las pruebas ---------------------------------

// compJPEGPrueba es una componente del JPEG de prueba: su identificador y su
// muestreo.
type compJPEGPrueba struct{ id, h, v int }

var (
	compsGris  = []compJPEGPrueba{{1, 1, 1}}
	compsColor = []compJPEGPrueba{{1, 1, 1}, {2, 1, 1}, {3, 1, 1}}
	comps420   = []compJPEGPrueba{{1, 2, 2}, {2, 1, 1}, {3, 1, 1}}
)

// jpegPrueba describe un JPEG de bloques planos: cada bloque de 8×8 lleva solo
// la continua, y su muestra la da valor(componente, bx, by). Basta para saber
// qué bloque llegó y cuál no, y el codificador cabe en una pantalla.
type jpegPrueba struct {
	ancho, alto int
	comps       []compJPEGPrueba
	valor       func(c, bx, by int) int
	intervalo   int  // DRI; 0, sin reinicios
	adobe       int  // la transformada de la marca de Adobe; -1, sin marca
	porSeparado bool // un barrido por componente en vez de uno con todas
	progresivo  bool // SOF2: la continua en dos pasadas, con Al=1 y su refinado
	// codigoMalo pone en ese bloque, en vez del código de su continua, 17 unos:
	// un código que no está en la tabla.
	codigoMalo func(c, bx, by int) bool
}

// jpegCodificado es el fichero y dónde empieza cada barrido (el FF del SOS) y
// cada marcador de reinicio.
type jpegCodificado struct {
	datos    []byte
	sos, rst []int
}

type escritorBitsPrueba struct {
	out []byte
	acc byte
	n   int
}

func (e *escritorBitsPrueba) poner(v, n int) {
	for i := n - 1; i >= 0; i-- {
		e.acc = e.acc<<1 | byte(v>>i&1)
		e.n++
		if e.n == 8 {
			e.out = append(e.out, e.acc)
			if e.acc == 0xFF {
				e.out = append(e.out, 0)
			}
			e.acc, e.n = 0, 0
		}
	}
}

func (e *escritorBitsPrueba) alinear() {
	for e.n != 0 {
		e.poner(1, 1)
	}
}

// categoriaJPEG da la categoría de una diferencia y sus bits (F.1.2.1).
func categoriaJPEG(d int) (int, int) {
	s := 0
	for a := max(d, -d); a > 0; a >>= 1 {
		s++
	}
	if d < 0 {
		d += 1<<s - 1
	}
	return s, d
}

func (p jpegPrueba) codificar() jpegCodificado {
	var r jpegCodificado
	e := &escritorBitsPrueba{out: []byte{0xFF, 0xD8}}
	seg := func(m byte, cuerpo ...byte) {
		e.out = append(e.out, 0xFF, m, byte((len(cuerpo)+2)>>8), byte(len(cuerpo)+2))
		e.out = append(e.out, cuerpo...)
	}
	if p.adobe >= 0 {
		seg(0xEE, 'A', 'd', 'o', 'b', 'e', 0, 100, 0, 0, 0, 0, byte(p.adobe))
	}
	// Cuantificación 8 en todo: la muestra de un bloque es su continua + 128.
	seg(0xDB, append([]byte{0}, bytes.Repeat([]byte{8}, 64)...)...)
	hmax, vmax := 1, 1
	for _, c := range p.comps {
		hmax, vmax = max(hmax, c.h), max(vmax, c.v)
	}
	sof := append(make([]byte, 0, 6+3*len(p.comps)),
		8, byte(p.alto>>8), byte(p.alto), byte(p.ancho>>8), byte(p.ancho), byte(len(p.comps)))
	for _, c := range p.comps {
		sof = append(sof, byte(c.id), byte(c.h<<4|c.v), 0)
	}
	seg(map[bool]byte{false: 0xC0, true: 0xC2}[p.progresivo], sof...)
	// Continua: las categorías 0..11 con códigos de 4 bits, el código es la
	// categoría. Alterna: un solo código, «0», el fin de bloque.
	seg(0xC4,
		0x00, 0, 0, 0, 12, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11,
		0x10, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x00)
	if p.intervalo > 0 {
		seg(0xDD, byte(p.intervalo>>8), byte(p.intervalo))
	}
	mcux, mcuy := (p.ancho+8*hmax-1)/(8*hmax), (p.alto+8*vmax-1)/(8*vmax)

	type pasada struct{ ss, se, ah, al int }
	pasadas := []pasada{{0, 63, 0, 0}}
	if p.progresivo {
		pasadas = []pasada{{0, 0, 0, 1}, {0, 0, 1, 0}}
	}
	grupos := [][]int{}
	if p.porSeparado {
		for i := range p.comps {
			grupos = append(grupos, []int{i})
		}
	} else {
		grupos = append(grupos, []int{})
		for i := range p.comps {
			grupos[0] = append(grupos[0], i)
		}
	}
	for _, ps := range pasadas {
		for _, g := range grupos {
			r.sos = append(r.sos, len(e.out))
			sos := []byte{byte(len(g))}
			for _, i := range g {
				sos = append(sos, byte(p.comps[i].id), 0x00)
			}
			seg(0xDA, append(sos, byte(ps.ss), byte(ps.se), byte(ps.ah<<4|ps.al))...)
			pred := make([]int, len(p.comps))
			reinicios := 0 // la cuenta de los RSTn empieza en cada barrido
			bloque := func(i, bx, by int) {
				dc := p.valor(i, bx, by) - 128
				switch {
				case ps.ah > 0: // refinado: un bit
					e.poner(dc&1, 1)
					return
				case p.codigoMalo != nil && p.codigoMalo(i, bx, by):
					e.poner(1<<17-1, 17)
				default:
					s, bits := categoriaJPEG(dc>>ps.al - pred[i])
					e.poner(s, 4)
					e.poner(bits, s)
				}
				pred[i] = dc >> ps.al
				if !p.progresivo {
					e.poner(0, 1) // fin de bloque
				}
			}
			// Las unidades: bloques de la componente si va sola; si no, MCU.
			var unidades [][3]int // componente, bx, by; varias por MCU
			var porUnidad int
			if len(g) == 1 {
				c := p.comps[g[0]]
				ca, cl := (p.ancho*c.h+hmax-1)/hmax, (p.alto*c.v+vmax-1)/vmax
				for by := range (cl + 7) / 8 {
					for bx := range (ca + 7) / 8 {
						unidades = append(unidades, [3]int{g[0], bx, by})
					}
				}
				porUnidad = 1
			} else {
				for my := range mcuy {
					for mx := range mcux {
						for _, i := range g {
							c := p.comps[i]
							for by := range c.v {
								for bx := range c.h {
									unidades = append(unidades, [3]int{i, mx*c.h + bx, my*c.v + by})
								}
							}
						}
					}
				}
				for _, i := range g {
					porUnidad += p.comps[i].h * p.comps[i].v
				}
			}
			for k := 0; k < len(unidades); k += porUnidad {
				if m := k / porUnidad; p.intervalo > 0 && m > 0 && m%p.intervalo == 0 {
					e.alinear()
					r.rst = append(r.rst, len(e.out))
					e.out = append(e.out, 0xFF, byte(0xD0+reinicios&7))
					reinicios++
					clear(pred)
				}
				for _, u := range unidades[k : k+porUnidad] {
					bloque(u[0], u[1], u[2])
				}
			}
			e.alinear()
		}
	}
	e.out = append(e.out, finJPEG...)
	r.datos = e.out
	return r
}

// sinFin quita el EOI: un JPEG cortado.
func (j jpegCodificado) sinFin() []byte { return j.datos[:len(j.datos)-2] }

// muestraGris es la luminancia de un píxel de una imagen de gris.
func muestraGris(t *testing.T, img image.Image, x, y int) int {
	t.Helper()
	g, ok := img.(*image.Gray)
	if !ok {
		t.Fatalf("debería salir en gris: %T", img)
	}
	return int(g.GrayAt(x, y).Y)
}

func rgbDe(img image.Image, x, y int) [3]int {
	c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
	return [3]int{int(c.R), int(c.G), int(c.B)}
}

// valorEscalonado da a cada bloque de una imagen de 8 bloques de ancho un valor
// distinto, ni negro ni gris 128.
func valorEscalonado(_, bx, by int) int { return 20 + (3*(by*8+bx))%100 }

// --- Lo que Go no lee y libjpeg sí -------------------------------------------

// Un JPEG cortado se pinta como lo pinta PDFium: lo que llegó, y el resto en
// gris 128, que es lo que da un bloque a cero. Antes salía el recuadro de lo
// ilegible.
func TestJPEGCortadoPintaLoQueLlego(t *testing.T) {
	t.Parallel()
	j := jpegPrueba{ancho: 64, alto: 128, comps: compsGris, valor: valorEscalonado, adobe: -1}.codificar()
	d := j.sinFin()
	d = d[:j.sos[0]+(len(d)-j.sos[0])/2]
	if _, err := decodificarJPEGEstricto(d); err == nil {
		t.Fatal("Go ya lee el JPEG cortado: la prueba no prueba nada")
	}
	img, err := decodificarJPEG(d)
	if err != nil {
		t.Fatalf("el JPEG cortado debe leerse: %v", err)
	}
	for by := range 5 {
		for bx := range 8 {
			if g, w := muestraGris(t, img, 8*bx+3, 8*by+3), valorEscalonado(0, bx, by); g != w {
				t.Fatalf("bloque (%d, %d), de lo que llegó: %d, debería ser %d", bx, by, g, w)
			}
		}
	}
	for bx := range 8 {
		if g := muestraGris(t, img, 8*bx+3, 127); g != 128 {
			t.Fatalf("bloque (%d, 15), de lo que no llegó: %d, debería ser gris 128", bx, g)
		}
	}
}

// PDFium lee un JPEG que no acaba en EOI como si le faltaran los dos últimos
// bytes (medido: cortado a cualquier altura, coincide píxel a píxel).
func TestJPEGSinFinPierdeLosDosUltimosBytes(t *testing.T) {
	t.Parallel()
	j := jpegPrueba{ancho: 64, alto: 128, comps: compsGris, valor: valorEscalonado, adobe: -1}.codificar()
	d := j.sinFin()
	d = d[:j.sos[0]+(len(d)-j.sos[0])/2]
	leer := func(d []byte) *image.Gray {
		img, err := jpegTolerante(d)
		if err != nil {
			t.Fatal(err)
		}
		return img.(*image.Gray)
	}
	cortado := leer(d)
	sinDos := leer(append(slices.Clone(d[:len(d)-2]), 0xFF, 0xD9))
	entero := leer(append(slices.Clone(d), 0xFF, 0xD9))
	if !bytes.Equal(cortado.Pix, sinDos.Pix) {
		t.Error("sin EOI debe leerse como si faltaran los dos últimos bytes")
	}
	if bytes.Equal(cortado.Pix, entero.Pix) {
		t.Error("con los dos últimos bytes sale lo mismo: la prueba no prueba nada")
	}
}

// Un marcador de reinicio que falta o no es el que toca: libjpeg se
// resincroniza, PDFium deja de leer, y desde la fila de MCU en que paró la
// imagen sale negra (medido con uno de cada).
func TestJPEGReinicioQueNoCuadraParaLaLectura(t *testing.T) {
	t.Parallel()
	j := jpegPrueba{ancho: 64, alto: 64, comps: compsGris, valor: valorEscalonado, intervalo: 8, adobe: -1}.codificar()
	r := j.rst[2] // el que va antes de la fila de bloques 3
	cambiar := func(b byte) []byte {
		d := slices.Clone(j.datos)
		d[r+1] = b
		return d
	}
	casos := map[string][]byte{
		"otro reinicio":    cambiar(0xD0 + (j.datos[r+1]+3)&7),
		"el anterior":      cambiar(0xD0 + (j.datos[r+1]-1)&7),
		"otro marcador":    cambiar(0xFE),
		"un marcador raro": cambiar(0x12),
		"falta":            slices.Concat(j.datos[:r], j.datos[r+2:]),
		"se acaba":         j.datos[:r+2], // sin EOI: los dos bytes del RST no cuentan
	}
	for nombre, d := range casos {
		img, err := jpegTolerante(d)
		if err != nil {
			t.Fatalf("%s: un solo barrido se lee hasta donde para: %v", nombre, err)
		}
		for by := range 8 {
			for bx := range 8 {
				w := valorEscalonado(0, bx, by)
				if by >= 3 {
					w = 0
				}
				if g := muestraGris(t, img, 8*bx+3, 8*by+3); g != w {
					t.Fatalf("%s: bloque (%d, %d): %d, debería ser %d", nombre, bx, by, g, w)
				}
			}
		}
	}

	// Lo que haya antes del marcador sin leer se salta, como en libjpeg, y si es
	// el que toca la lectura sigue.
	d := slices.Concat(j.datos[:r], []byte{0x12, 0x34, 0xFF, 0x00}, j.datos[r:])
	img, err := jpegTolerante(d)
	if err != nil {
		t.Fatal(err)
	}
	if g := muestraGris(t, img, 63, 63); g != valorEscalonado(0, 7, 7) {
		t.Errorf("con basura antes del reinicio correcto, el último bloque: %d", g)
	}
}

// En color, las filas que no llegaron son negras; y con la croma a 2×2 también
// la última franja de la fila de MCU anterior, que libjpeg guarda para
// ampliarla con la siguiente (medido: dos líneas antes en 4:2:0, ninguna en
// 4:4:4).
func TestJPEGReinicioQueNoCuadraEnColor(t *testing.T) {
	t.Parallel()
	valor := func(c, bx, by int) int {
		if c > 0 {
			return 128
		}
		return 60 + 10*by + bx
	}
	for _, caso := range []struct {
		nombre string
		comps  []compJPEGPrueba
		mcux   int // MCU por fila: un reinicio por fila de MCU
		rst    int // el que se estropea: el de antes de la fila rst+1
		negra  int // primera línea negra
	}{
		{"4:2:0", comps420, 2, 1, 2*16 - 2},
		{"4:4:0", []compJPEGPrueba{{1, 1, 2}, {2, 1, 1}, {3, 1, 1}}, 4, 1, 2*16 - 2},
		{"4:2:2", []compJPEGPrueba{{1, 2, 1}, {2, 1, 1}, {3, 1, 1}}, 2, 3, 4 * 8},
		{"4:4:4", compsColor, 4, 3, 4 * 8},
	} {
		j := jpegPrueba{ancho: 32, alto: 64, comps: caso.comps, valor: valor, intervalo: caso.mcux, adobe: -1}.codificar()
		d := slices.Clone(j.datos)
		d[j.rst[caso.rst]+1] = 0xFE
		img, err := jpegTolerante(d)
		if err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		if c := rgbDe(img, 5, caso.negra-1); c[0] < 40 {
			t.Errorf("%s: la línea %d sí llegó y salió %v", caso.nombre, caso.negra-1, c)
		}
		for _, y := range []int{caso.negra, 63} {
			if c := rgbDe(img, 5, y); c != [3]int{} {
				t.Errorf("%s: la línea %d no llegó y salió %v, no negra", caso.nombre, y, c)
			}
		}
	}
}

// En CMYK, el negro de lo que no llegó es en la convención de Go la tinta a
// tope invertida: 0 en los cuatro canales, que el lector lee como tinta 1.
func TestJPEGReinicioQueNoCuadraEnCMYK(t *testing.T) {
	t.Parallel()
	comps := []compJPEGPrueba{{1, 1, 1}, {2, 1, 1}, {3, 1, 1}, {4, 1, 1}}
	valor := func(c, _, _ int) int { return 40 + 50*c }
	for _, adobe := range []int{0, 2} {
		j := jpegPrueba{ancho: 16, alto: 16, comps: comps, valor: valor, intervalo: 2, adobe: adobe}.codificar()
		d := slices.Clone(j.datos)
		d[j.rst[0]+1] = 0xFE
		img, err := jpegTolerante(d)
		if err != nil {
			t.Fatal(err)
		}
		c, ok := img.(*image.CMYK)
		if !ok {
			t.Fatalf("debería salir en CMYK: %T", img)
		}
		if p := c.CMYKAt(3, 12); p != (color.CMYK{}) {
			t.Errorf("transformada %d: lo que no llegó salió %v", adobe, p)
		}
	}
}

// Un código que no está en la tabla: libjpeg consume 17 bits y lo lee como 0,
// y el resto del segmento sale desplazado hasta el siguiente reinicio.
func TestJPEGCodigoHuffmanQueNoExiste(t *testing.T) {
	t.Parallel()
	valor := func(_, bx, _ int) int { return 40 + 10*bx }
	j := jpegPrueba{
		ancho: 64, alto: 8, comps: compsGris, valor: valor, intervalo: 4, adobe: -1,
		codigoMalo: func(_, bx, _ int) bool { return bx == 1 },
	}.codificar()
	if _, err := decodificarJPEGEstricto(j.datos); err == nil {
		t.Fatal("Go ya lo lee: la prueba no prueba nada")
	}
	img, err := decodificarJPEG(j.datos)
	if err != nil {
		t.Fatal(err)
	}
	for bx, w := range []int{40, 40, 50, 60, 80, 90, 100, 110} {
		if g := muestraGris(t, img, 8*bx+3, 3); g != w {
			t.Errorf("bloque %d: %d, debería ser %d", bx, g, w)
		}
	}
}

// Dos que Go rechaza: un muestreo que no es de los corrientes (bug_1646.pdf de
// PDFium, con el cian a 2×2) y cuatro componentes sin la marca de Adobe, que
// libjpeg lee como CMYK.
func TestJPEGMuestreoRaroYCMYKSinAdobe(t *testing.T) {
	t.Parallel()
	valor := func(c, bx, by int) int {
		if c == 0 {
			return 10 + 60*by + 20*bx
		}
		return 40 + 50*c
	}
	for _, caso := range []struct {
		nombre        string
		comps         []compJPEGPrueba
		adobe         int
		goLeeCabecera bool
	}{
		{"cian a 2×2", []compJPEGPrueba{{1, 2, 2}, {2, 1, 1}, {3, 1, 1}, {4, 1, 1}}, 0, false},
		{"sin Adobe", []compJPEGPrueba{{1, 1, 1}, {2, 1, 1}, {3, 1, 1}, {4, 1, 1}}, -1, true},
	} {
		j := jpegPrueba{ancho: 16, alto: 16, comps: caso.comps, valor: valor, adobe: caso.adobe}.codificar()
		if _, err := jpeg.Decode(bytes.NewReader(j.datos)); err == nil {
			t.Fatalf("%s: Go ya lo lee: la prueba no prueba nada", caso.nombre)
		}
		if _, err := jpeg.DecodeConfig(bytes.NewReader(j.datos)); (err == nil) != caso.goLeeCabecera {
			t.Fatalf("%s: Go lee la cabecera: %v", caso.nombre, err)
		}
		cfg, err := configJPEG(j.datos)
		if err != nil || cfg.Width != 16 || cfg.Height != 16 || cfg.ColorModel != color.CMYKModel {
			t.Fatalf("%s: la cabecera: %+v, %v", caso.nombre, cfg, err)
		}
		img, err := decodificarJPEG(j.datos)
		if err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		c := img.(*image.CMYK)
		for _, p := range [][2]int{{0, 0}, {9, 2}, {3, 13}, {15, 15}} {
			x, y := p[0], p[1]
			// En los dos, cada bloque del cian cubre 8×8 píxeles; los de las
			// demás, 16×16 en el primero, pero valen lo mismo en toda la imagen.
			w := color.CMYK{C: uint8(255 - valor(0, x/8, y/8)), M: 255 - 90, Y: 255 - 140, K: 255 - 190}
			if g := c.CMYKAt(x, y); g != w {
				t.Errorf("%s: (%d, %d) = %v, debería ser %v", caso.nombre, x, y, g, w)
			}
		}
	}
}

// Un progresivo se absorbe entero antes de entregar nada: cortado en el
// refinado, lo que no llegó se queda con la primera pasada, sin su último bit.
func TestJPEGProgresivoCortado(t *testing.T) {
	t.Parallel()
	// La paridad alterna en cada fila: los bits del refinado no forman un FF.
	valor := func(_, bx, by int) int { return 31 + bx + 8*by }
	p := jpegPrueba{ancho: 64, alto: 64, comps: compsGris, valor: valor, progresivo: true, adobe: -1}
	j := p.codificar()
	goImg, err := jpeg.Decode(bytes.NewReader(j.datos))
	if err != nil {
		t.Fatal(err)
	}
	entero, err := jpegTolerante(j.datos)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(entero.(*image.Gray).Pix, goImg.(*image.Gray).Pix) {
		t.Error("entero debe salir como lo lee Go")
	}
	// Los datos del refinado son un bit por bloque: 8 bytes. Se corta a los 4,
	// y sin EOI cuentan 2: llegan los 16 primeros bloques.
	d := j.datos[:j.sos[1]+10+4]
	if _, err := decodificarJPEGEstricto(d); err == nil {
		t.Fatal("Go ya lee el progresivo cortado: la prueba no prueba nada")
	}
	img, err := decodificarJPEG(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []int{0, 14, 16, 62} { // los de continua impar
		bx, by := b%8, b/8
		w := valor(0, bx, by)
		if b >= 16 {
			w = 128 + (w-128)>>1<<1
		}
		if g := muestraGris(t, img, 8*bx+3, 8*by+3); g != w {
			t.Errorf("bloque %d: %d, debería ser %d", b, g, w)
		}
	}
}

// progresivoConAlterna es un JPEG progresivo de gris de 40×24 hecho con Pillow:
// las bandas de alterna, en dos pasadas y su refinado.
const progresivoConAlterna = "" +
	`/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwg` +
	`IyYnKSopGR8tMC0oMCUoKSj/wgALCAAYACgBAREA/8QAGAABAQEBAQAAAAAAAAAAAAAABQQDAQL/2gAIAQEAAAABlXAbg09d` +
	`n3nSNSP/AP/EABsQAAMBAAMBAAAAAAAAAAAAAAIDBAEAERMi/9oACAEBAAEFAkQbLNRUkYpkPNShVLAFdDT8PMFM64CzZxGp` +
	`yjBP1V8s6aKtICxonzGLxv8A/8QALBAAAgEEAAMHAwUAAAAAAAAAAQIDABESIQQxURMjMkFxkcEiYbFDUoGh4v/aAAgBAQAG` +
	`PwJhOcR4svKlEDs79mbGM+E2/qoMx3MYKoAN7NzTPmsq5W7og76VxmMYdWQRg8sV37nZqQyRTMgbLOR8bt1t81IIzwqj9SwL` +
	`EX/NduH4l35LHuO38jXlStGICvIBnGZ19tCgw4t8lJLJCht6dPelZNhVJviu/toEfO/So2BcR2u3iBt62HuaJaOOWRP3by5d` +
	`GJpinK30kf4HzS5WMl7d49yG8yPq1+a//8QAIRABAQACAQQDAQEAAAAAAAAAAREhMQBBUWGBcaGxkcH/2gAIAQEAAT8hISZS` +
	`0P241xobEayRc39Y55rdIoP8+jzxCMANXDDO5mduCTSoY9J9hLqnBsTMVTBfvds5cYnH0LCP9I2IrYY6hwYimUGt6A2haz1X` +
	`XppkNyQ3sfmpxG2iS3wo2FTzzHlvuVGV0D/Bw5mIcM2Dpyzu/vAEYLG9GdCdvfcywoIEt7qsz0Mj55YJydjOWIswzT1//9oA` +
	`CAEBAAAAEP2X/8QAGRABAQEBAQEAAAAAAAAAAAAAAREhADFB/9oACAEBAAE/EN22PiTHKTABVQKvNnB1kCy90oCsE49bKSKj` +
	`fVY9gYVSUoFqzogSFeovE0XIlrOxJUDaicgUXoNIojBnOxCgm8HRoFoBxDAQyMhCCjNYUVBRReOZwWtRgPFAyQAN9E7QCpNo` +
	`QsWwr0DpQ7tIUEQEVfUMlMsSiSnTQXVPTZasGgHTMhCSxJyja8vLzCraVDUO6mqT7A+Q84/W9//Z`

// Las bandas de alterna de un progresivo, con sus rachas de fin de bloque y sus
// refinados, salen como las lee Go.
func TestJPEGProgresivoConAlterna(t *testing.T) {
	t.Parallel()
	d, err := base64.StdEncoding.DecodeString(progresivoConAlterna)
	if err != nil {
		t.Fatal(err)
	}
	deGo, err := jpeg.Decode(bytes.NewReader(d))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpegTolerante(d)
	if err != nil {
		t.Fatal(err)
	}
	for y := range 24 {
		for x := range 40 {
			a, b := muestraGris(t, img, x, y), muestraGris(t, deGo, x, y)
			if a-b > 1 || b-a > 1 {
				t.Fatalf("(%d, %d): %d frente a %d de Go", x, y, a, b)
			}
		}
	}
}

// Lo que libjpeg tiene por un error fatal no deja imagen. Y en un JPEG de
// varios barridos, que libjpeg absorbe entero antes de entregar nada, también
// un segmento cortado o un reinicio que no cuadra (PDFium pinta un rectángulo
// negro; aquí queda el recuadro de lo ilegible).
func TestJPEGFatalNoDaImagen(t *testing.T) {
	t.Parallel()
	base := jpegPrueba{ancho: 16, alto: 16, comps: compsGris, valor: valorEscalonado, adobe: -1}.codificar().datos
	// sustituir cambia la primera aparición de viejo.
	sustituir := func(viejo, nuevo []byte) []byte {
		i := bytes.Index(base, viejo)
		if i < 0 {
			t.Fatalf("no está %x", viejo)
		}
		return slices.Concat(base[:i], nuevo, base[i+len(viejo):])
	}
	sos := bytes.Index(base, []byte{0xFF, 0xDA})
	antesDelSOS := func(seg ...byte) []byte { return slices.Concat(base[:sos], seg, base[sos:]) }
	sof := bytes.Index(base, []byte{0xFF, 0xC0})
	dht := bytes.Index(base, []byte{0xFF, 0xC4})
	largoDHT := int(base[dht+2])<<8 | int(base[dht+3])
	noCabe := slices.Clone(base)
	noCabe[dht+5+3] = 250 // códigos de 4 bits: más de los que trae el segmento

	varios := jpegPrueba{
		ancho: 16, alto: 16, comps: compsColor, valor: valorEscalonado, adobe: -1,
		porSeparado: true, intervalo: 1,
	}.codificar()
	rstSegundo := slices.IndexFunc(varios.rst, func(r int) bool { return r > varios.sos[1] })
	reinicioMalo := slices.Clone(varios.datos)
	reinicioMalo[varios.rst[rstSegundo]+1] = 0xFE

	// El refinado repetido: cada barrido recorre la imagen entera por unos bytes.
	muchos := jpegPrueba{ancho: 16, alto: 16, comps: compsGris, valor: valorEscalonado, progresivo: true, adobe: -1}.codificar()
	refinado := muchos.sinFin()[muchos.sos[1]:]
	repetido := func(veces int) []byte {
		return slices.Concat(muchos.datos[:muchos.sos[1]], bytes.Repeat(refinado, veces), finJPEG)
	}

	for nombre, d := range map[string][]byte{
		"demasiados barridos":          repetido(maxBarridosJPEG),
		"sin SOI":                      base[2:],
		"sin pérdida (SOF3)":           sustituir([]byte{0xFF, 0xC0}, []byte{0xFF, 0xC3}),
		"dos SOF":                      antesDelSOS(base[sof : sof+2+11]...),
		"tabla de cuantificación 4":    sustituir([]byte{0xFF, 0xDB, 0, 67, 0}, []byte{0xFF, 0xDB, 0, 67, 4}),
		"tabla de Huffman 4":           sustituir([]byte{0xFF, 0xC4, 0, byte(largoDHT), 0x00}, []byte{0xFF, 0xC4, 0, byte(largoDHT), 0x04}),
		"Huffman que no cabe":          noCabe,
		"sin tablas de Huffman":        slices.Concat(base[:dht], base[dht+2+largoDHT:]),
		"barrido de otra componente":   sustituir([]byte{0xFF, 0xDA, 0, 8, 1, 1}, []byte{0xFF, 0xDA, 0, 8, 1, 9}),
		"DAC con índice 40":            antesDelSOS(0xFF, 0xCC, 0, 4, 40, 0),
		"DAC de continua con L > U":    antesDelSOS(0xFF, 0xCC, 0, 4, 0, 0x0F),
		"DAC de largo impar":           antesDelSOS(0xFF, 0xCC, 0, 5, 0, 0x10, 0),
		"marcador reservado":           antesDelSOS(0xFF, 0xF0, 0, 2),
		"DRI de otro largo":            antesDelSOS(0xFF, 0xDD, 0, 3, 0),
		"varios: SOS cortado":          varios.datos[:varios.sos[1]+6],
		"varios: reinicio que no toca": reinicioMalo,
	} {
		if img, err := jpegTolerante(d); !errors.Is(err, errJPEGIlegible) {
			t.Errorf("%s: debería ser ilegible y salió %v, %v", nombre, img, err)
		}
	}

	// Y lo que no es fatal.
	sinReinicios := jpegPrueba{
		ancho: 16, alto: 16, comps: compsColor, valor: valorEscalonado, adobe: -1,
		porSeparado: true,
	}.codificar()
	for nombre, d := range map[string][]byte{
		"DAC válido":                   antesDelSOS(0xFF, 0xCC, 0, 6, 0, 0x10, 17, 5),
		"comentario y APP2":            antesDelSOS(0xFF, 0xFE, 0, 4, 'h', 'i', 0xFF, 0xE2, 0, 2),
		"varios: cortado en los datos": sinReinicios.datos[:sinReinicios.sos[2]+13],
		"varios: entero":               varios.datos,
		"varios: hasta el tope":        repetido(maxBarridosJPEG - 1),
	} {
		if _, err := jpegTolerante(d); err != nil {
			t.Errorf("%s: debería leerse: %v", nombre, err)
		}
	}
}

// Lo que Go sí lee sale igual por los dos caminos, salvo el redondeo de la IDCT.
func TestJPEGToleranteComoGo(t *testing.T) {
	t.Parallel()
	gris := image.NewGray(image.Rect(0, 0, 37, 29))
	rgb := image.NewRGBA(image.Rect(0, 0, 37, 29))
	for y := range 29 {
		for x := range 37 {
			v := uint8(x*7 + y*3)
			if (x-18)*(x-18)+(y-14)*(y-14) < 80 {
				v = 230
			}
			gris.Pix[y*gris.Stride+x] = v
			copy(rgb.Pix[y*rgb.Stride+4*x:], []byte{v, 255 - v, uint8(x * 6), 255})
		}
	}
	for _, src := range []image.Image{gris, rgb} {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 90}); err != nil {
			t.Fatal(err)
		}
		deGo, err := jpeg.Decode(bytes.NewReader(buf.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		nuestro, err := jpegTolerante(buf.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		if nuestro.Bounds() != deGo.Bounds() {
			t.Fatalf("tamaño: %v frente a %v", nuestro.Bounds(), deGo.Bounds())
		}
		for y := range 29 {
			for x := range 37 {
				a, b := rgbDe(nuestro, x, y), rgbDe(deGo, x, y)
				for i := range 3 {
					if d := a[i] - b[i]; d > 3 || d < -3 {
						t.Fatalf("%T (%d, %d): %v frente a %v de Go", src, x, y, a, b)
					}
				}
			}
		}
	}
}

// En la página: lo que llegó de un JPEG cortado, no el recuadro gris claro de
// lo ilegible.
func TestJPEGCortadoSePintaEnLaPagina(t *testing.T) {
	t.Parallel()
	valor := func(_, _, by int) int { return map[bool]int{true: 30, false: 200}[by < 4] }
	j := jpegPrueba{ancho: 64, alto: 64, comps: compsGris, valor: valor, adobe: -1}.codificar()
	d := j.sinFin()[:j.sos[0]+30]
	doc, err := LeerPDF(pdfConContenido(t, "q 100 0 0 100 0 0 cm /Im0 Do Q",
		`/Resources << /XObject << /Im0 5 0 R >> >>`,
		"<< /Type /XObject /Subtype /Image /Width 64 /Height 64 /ColorSpace /DeviceGray /BitsPerComponent 8"+
			" /Filter /DCTDecode /Length "+strconv.Itoa(len(d))+" >>\nstream\n"+string(d)+"\nendstream"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := doc.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	cercaDe(t, img, 20, b.Dy()-95, 30, 30, 30, "lo que llegó")
	cercaDe(t, img, 20, b.Dy()-5, 128, 128, 128, "lo que no llegó")
}

// La censura de un JPEG cortado ya no pide quitarlo entero: se censura lo que
// se pinta, y se vuelve a codificar, sin nada del flujo original.
func TestRedactarJPEGCortadoSinConfirmacion(t *testing.T) {
	t.Parallel()
	valor := func(_, _, by int) int { return map[bool]int{true: 30, false: 200}[by < 4] }
	j := jpegPrueba{ancho: 64, alto: 64, comps: compsGris, valor: valor, adobe: -1}.codificar()
	const secreto = "EL-SECRETO-DEL-COMENTARIO"
	com := slices.Concat([]byte{0xFF, 0xFE, 0, byte(len(secreto) + 2)}, []byte(secreto))
	d := slices.Concat(j.datos[:2], com, j.sinFin()[2:j.sos[0]+30])
	orig := pdfConJPEG(t, 64, 64, "DeviceGray", d)
	doc, err := LeerPDF(orig)
	if err != nil {
		t.Fatal(err)
	}
	out, err := RedactarPDF(doc, []AreaRedaccion{zonaDeNueve})
	if err != nil {
		t.Fatalf("el JPEG cortado debe censurarse sin preguntar: %v", err)
	}
	if bytes.Contains(todoElFichero(t, out), []byte(secreto)) {
		t.Error("el flujo original sigue en el fichero")
	}
	_, img := unicoJPEG(t, out)
	if g := rgbDe(img, 50, 5); g[0] > 45 {
		t.Errorf("lo que llegó debe seguir: %v", g)
	}
	if g := rgbDe(img, 50, 60); g[0] < 115 || g[0] > 141 {
		t.Errorf("lo que no llegó debe seguir gris: %v", g)
	}
}

// Uno cuya cabecera Go no entiende (el cian a 2×2 de bug_1646.pdf): la censura
// mira el tamaño con la del decodificador propio, no con la de Go.
func TestRedactarJPEGQueGoNoLee(t *testing.T) {
	t.Parallel()
	j := jpegPrueba{
		ancho: 16, alto: 16, comps: []compJPEGPrueba{{1, 2, 2}, {2, 1, 1}, {3, 1, 1}, {4, 1, 1}},
		valor: func(c, _, _ int) int { return 40 + 50*c }, adobe: 0,
	}.codificar()
	doc, err := LeerPDF(pdfConJPEG(t, 16, 16, "DeviceCMYK", j.datos))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RedactarPDF(doc, []AreaRedaccion{zonaDeNueve}); err != nil {
		t.Fatalf("debe censurarse sin preguntar: %v", err)
	}
}
