// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Reducción por bloques de las imágenes que se pintan mucho más pequeñas de lo
// que son.
//
// El filtro CatmullRom de x/image/draw, al reducir, recorre para cada píxel de
// destino todas las muestras que caen bajo su núcleo: el coste es el de la
// imagen de origen, no el del destino. Un escaneo de 13 Mpx dibujado en una
// esquina costaba casi tres segundos, y una figura de PowerPoint de 8 Mpx puesta
// cuarenta veces en una diapositiva, cuarenta. Antes del filtro se promedia por
// bloques enteros hasta que a cada muestra le toca al menos medio píxel de
// destino —el filtro sigue reduciendo y suavizando el resto, así que no aparece
// el muaré que daría muestrear sin más— y la reducida se guarda para la
// siguiente vez que se pinte la misma imagen al mismo tamaño.
package pdf

import (
	"encoding/binary"
	"image"
	"image/draw"
	"math"
	"math/bits"

	"golang.org/x/image/math/f64"
)

// maxReducidasGuardadas acota las imágenes reducidas que guarda la página.
const maxReducidasGuardadas = 8

// claveReducida identifica una imagen reducida: la de origen y los bloques.
type claveReducida struct {
	img    image.Image
	fx, fy int
}

// reducidaParaPintar devuelve la imagen promediada por bloques si a cada
// muestra le toca menos de medio píxel de destino en los dos ejes (`sx` y `sy`
// son los píxeles de destino por muestra), o la misma si no hace falta.
func (r *rasterizador) reducidaParaPintar(img image.Image, sx, sy float64) image.Image {
	fx, fy := bloqueDeReduccion(sx), bloqueDeReduccion(sy)
	if fx < 2 || fy < 2 {
		// Un escaneo de un bit tampoco se expande: CatmullRom lo lee fila a
		// fila, y solo se expande si lo pinta x/image (paraXImage).
		return img
	}
	if !imagenComparable(img) {
		return reducirPorBloques(img, fx, fy)
	}
	clave := claveReducida{img: img, fx: fx, fy: fy}
	if red, ok := r.reducidas[clave]; ok {
		return red
	}
	red := reducirPorBloques(img, fx, fy)
	if r.reducidas == nil || len(r.reducidas) >= maxReducidasGuardadas {
		r.reducidas = map[claveReducida]*image.RGBA{}
	}
	r.reducidas[clave] = red
	return red
}

// imagenComparable dice si la imagen puede ser clave de un mapa: las de la
// biblioteca son punteros; un tipo por valor con un slice dentro haría que el
// mapa entrara en pánico.
func imagenComparable(img image.Image) bool {
	switch img.(type) {
	case *image.RGBA, *image.NRGBA, *image.RGBA64, *image.NRGBA64, *image.Gray, *image.Gray16,
		*image.CMYK, *image.YCbCr, *image.NYCbCrA, *image.Paletted, *image.Alpha, *imagenDeUnBit:
		return true
	}
	return false
}

// bloqueDeReduccion es cuántas muestras se juntan para que a cada bloque le
// toque al menos medio píxel de destino.
func bloqueDeReduccion(porMuestra float64) int {
	if porMuestra <= 0 || math.IsNaN(porMuestra) {
		return 1
	}
	return int(min(1/(2*porMuestra), 1<<16))
}

// reducirPorBloques promedia bloques de fx × fy muestras con el alfa
// premultiplicado, que es como se mezclan colores con transparencia sin que el
// borde de una silueta se oscurezca.
func reducirPorBloques(img image.Image, fx, fy int) *image.RGBA {
	if u, ok := img.(*imagenDeUnBit); ok {
		return u.reducidaPorBloques(fx, fy)
	}
	b := img.Bounds()
	src, ok := img.(*image.RGBA)
	if n, esN := img.(*image.NRGBA); esN && n.Opaque() {
		// Sin transparencia, NRGBA y RGBA son los mismos bytes: copiar una hoja
		// escaneada a 600 ppp para premultiplicar por 1 eran 132 MB y un cuarto
		// de segundo.
		src, ok = &image.RGBA{Pix: n.Pix, Stride: n.Stride, Rect: n.Rect}, true
	}
	ancho, alto := b.Dx(), b.Dy()
	// Lo que no es RGBA (el YCbCr de un JPEG, un NRGBA con transparencia) se
	// convierte fila a fila: una foto de 12 Mpx entera eran 48 MB más.
	var fila *image.RGBA
	var jpg *filasJPEG
	if !ok {
		fila = image.NewRGBA(image.Rect(0, 0, ancho, 1))
		if m, esJPEG := img.(*image.YCbCr); esJPEG {
			jpg = filasDeJPEG(m)
		}
	}
	oa, oh := ceilDiv(ancho, fx), ceilDiv(alto, fy)
	out := image.NewRGBA(image.Rect(0, 0, oa, oh))
	// En 64 bits: una imagen de 40 Mpx pintada en medio píxel es un solo
	// bloque, y 40 M × 255 no cabe en 32.
	suma := make([]uint64, oa*4)
	for oy := 0; oy < oh; oy++ {
		clear(suma)
		y0 := oy * fy
		y1 := min(y0+fy, alto)
		for y := y0; y < y1; y++ {
			if ok {
				sumarPorBloques(suma, src.Pix[y*src.Stride:y*src.Stride+ancho*4], fx)
				continue
			}
			switch s := img.(type) {
			case *image.NRGBA:
				i := s.PixOffset(b.Min.X, b.Min.Y+y)
				premultiplicarFilaNRGBA(fila.Pix, s.Pix[i:i+4*ancho])
			case *image.YCbCr:
				jpg.rgba(fila.Pix, b.Min.X, b.Max.X, b.Min.Y+y)
			default:
				draw.Draw(fila, fila.Rect, img, image.Pt(b.Min.X, b.Min.Y+y), draw.Src)
			}
			sumarPorBloques(suma, fila.Pix, fx)
		}
		for ox := 0; ox < oa; ox++ {
			n := uint64(min(fx, ancho-ox*fx) * (y1 - y0)) //nolint:gosec // G115: positivo, un bloque de una imagen que cabe en memoria
			o := oy*out.Stride + ox*4
			// Casi siempre son bloques de 2×2 o 4×4: dividir por una potencia de
			// dos es desplazar, y da lo mismo.
			if n&(n-1) == 0 {
				k := uint(bits.TrailingZeros64(n))
				for c := 0; c < 4; c++ {
					out.Pix[o+c] = uint8((suma[ox*4+c] + n/2) >> k) //nolint:gosec // G115: media de bytes, cabe en un byte
				}
				continue
			}
			for c := 0; c < 4; c++ {
				out.Pix[o+c] = uint8((suma[ox*4+c] + n/2) / n) //nolint:gosec // G115: media de bytes, cabe en un byte
			}
		}
	}
	return out
}

// premultiplicarFilaNRGBA deja en dst la fila NRGBA src premultiplicada con la
// cuenta de draw.Draw (drawNRGBASrc): cada canal por el alfa en 16 bits, entre
// 0xff, y su byte alto. Con alfa 255 eso deja cada byte como estaba y con alfa
// 0 lo pone a cero, que es lo que tiene en cada píxel una máscara de estarcido:
// ahí se copia sin la cuenta. Las tiras de 4958 píxeles de un escaneo en
// bug1815476.pdf (pdf.js) pasaban por draw.Draw fila a fila.
func premultiplicarFilaNRGBA(dst, src []byte) {
	for i := 0; i+4 <= len(src) && i+4 <= len(dst); i += 4 {
		s, d := src[i:i+4:i+4], dst[i:i+4:i+4]
		switch s[3] {
		case 0xff:
			d[0], d[1], d[2], d[3] = s[0], s[1], s[2], 0xff
		case 0:
			d[0], d[1], d[2], d[3] = 0, 0, 0, 0
		default:
			sa := uint32(s[3]) * 0x101
			d[0] = uint8(uint32(s[0]) * sa / 0xff >> 8) //nolint:gosec // G115: byte alto de 16 bits
			d[1] = uint8(uint32(s[1]) * sa / 0xff >> 8) //nolint:gosec // G115: byte alto de 16 bits
			d[2] = uint8(uint32(s[2]) * sa / 0xff >> 8) //nolint:gosec // G115: byte alto de 16 bits
			d[3] = uint8(sa >> 8)                       //nolint:gosec // G115: byte alto de 16 bits
		}
	}
}

// sumarPorBloques suma una fila RGBA a los acumulados de cada bloque de fx
// píxeles, bloque a bloque y no dividiendo la columna de cada píxel.
func sumarPorBloques(suma []uint64, px []byte, fx int) {
	for o := 0; len(px) > 0; o += 4 {
		n := min(4*fx, len(px))
		var r, g, b, a uint64
		for i := 0; i+3 < n; i += 4 {
			r += uint64(px[i])
			g += uint64(px[i+1])
			b += uint64(px[i+2])
			a += uint64(px[i+3])
		}
		s := suma[o : o+4 : o+4]
		s[0] += r
		s[1] += g
		s[2] += b
		s[3] += a
		px = px[n:]
	}
}

// reducidaPorBloques es reducirPorBloques de la imagen sin expandirla. Un
// bloque solo tiene dos colores, y su media depende únicamente de cuántos de
// sus píxeles son el de los unos: se cuentan bits por bloque y se pasa a color
// una vez, al final, con una tabla para los bloques enteros. Una hoja a 600 ppp
// reducida a la pantalla eran 135 MB de píxeles escritos para sumarlos al
// momento, canal a canal.
func (m *imagenDeUnBit) reducidaPorBloques(fx, fy int) *image.RGBA {
	oa, oh := ceilDiv(m.ancho, fx), ceilDiv(m.alto, fy)
	out := image.NewRGBA(image.Rect(0, 0, oa, oh))
	unos := make([]int, oa)
	var tabla [][4]byte
	// Sin multiplicar antes de comparar: en 32 bits, dos bloques de 1<<16 dan 0.
	if fx <= 1<<16/fy {
		lleno := fx * fy
		tabla = make([][4]byte, lleno+1)
		for u := range tabla {
			tabla[u] = m.mediaDeBloque(u, lleno)
		}
	}
	for oy := range oh {
		clear(unos)
		y0 := oy * fy
		y1 := min(y0+fy, m.alto)
		for y := y0; y < y1; y++ {
			base := y * m.porFila
			if 8%fx == 0 {
				sumarUnosAlineados(unos, m.datos[min(base, len(m.datos)):], fx, m.ancho)
				continue
			}
			for ox := range unos {
				x0 := ox * fx
				unos[ox] += m.unosEntre(base, x0, min(x0+fx, m.ancho))
			}
		}
		fila := out.Pix[oy*out.Stride : oy*out.Stride+4*oa]
		for ox, u := range unos {
			n := min(fx, m.ancho-ox*fx) * (y1 - y0)
			var c [4]byte
			if tabla != nil && n == fx*fy {
				c = tabla[u]
			} else {
				c = m.mediaDeBloque(u, n)
			}
			copy(fila[4*ox:4*ox+4], c[:])
		}
	}
	return out
}

// sumarUnosAlineados suma a cada bloque de fx píxeles de una fila sus bits a
// uno cuando fx divide a 8, con lo que ningún bloque cruza de un byte a otro:
// basta contar los de cada trozo de byte. Se leen los bytes del ancho desde el
// principio de fila, o los que queden si el flujo se corta antes; los bits de
// pasado el ancho no cuentan.
func sumarUnosAlineados(unos []int, fila []byte, fx, ancho int) {
	porByte := 8 / fx
	for j, v := range fila[:min(len(fila), ceilDiv(ancho, 8))] {
		if resto := ancho - 8*j; resto < 8 {
			v &= 0xFF << (8 - resto)
		}
		o := j * porByte
		for k := range min(porByte, len(unos)-o) {
			unos[o+k] += bits.OnesCount8(v << (k * fx) >> (8 - fx))
		}
	}
}

// mediaDeBloque es la media redondeada, como en reducirPorBloques, de un
// bloque de n píxeles con unos de ellos del color de los unos.
func (m *imagenDeUnBit) mediaDeBloque(unos, n int) [4]byte {
	u, z, total := uint64(unos), uint64(n-unos), uint64(n) //nolint:gosec // G115: recuentos, positivos
	media := func(c0, c1 uint8) byte {
		return byte((u*uint64(c1) + z*uint64(c0) + total/2) / total) //nolint:gosec // G115: media de bytes, cabe en un byte
	}
	a, b := m.colores[0], m.colores[1]
	return [4]byte{media(a.R, b.R), media(a.G, b.G), media(a.B, b.B), media(a.A, b.A)}
}

// unosEntre cuenta los bits a uno de los píxeles x0..x1-1 de la fila que
// empieza en el byte base; lo que el flujo no trae cuenta como cero. Lee de
// ocho en ocho bytes mientras quedan: lo que pasa de x1 se descarta.
func (m *imagenDeUnBit) unosEntre(base, x0, x1 int) int {
	n := 0
	for x0 < x1 {
		i := base + x0>>3
		if i+8 <= len(m.datos) {
			c := min(x1-x0, 57)
			w := binary.BigEndian.Uint64(m.datos[i:]) << (x0 & 7)
			n += bits.OnesCount64(w >> (64 - c))
			x0 += c
			continue
		}
		fin := min(x1, x0&^7+8)
		if i < len(m.datos) {
			// Fuera los bits de antes de x0 y luego los de fin en adelante.
			v := m.datos[i] << (x0 & 7)
			n += bits.OnesCount8(v >> (8 - (fin - x0)))
		}
		x0 = fin
	}
	return n
}

// paraXImage es la imagen como se le da a x/image, y su rectángulo. Un escaneo
// de un bit va expandido, porque lo leería píxel a píxel con At, sin sus caminos
// rápidos; un JPEG en color, en RGBA, porque repetiría la croma y la convertiría
// con otras cuentas (pdfjpegcroma.go). Del JPEG solo se convierte lo que cae en
// `visible`, el destino: al ampliar una foto grande se ve un trozo, y entera
// serían 160 MB.
func paraXImage(img image.Image, s2d f64.Aff3, visible image.Rectangle) (image.Image, image.Rectangle) {
	switch m := img.(type) {
	case *imagenDeUnBit:
		return m.expandida(), m.Bounds()
	case *image.YCbCr:
		r := m.Rect
		if d2s := invertirAff(&s2d); finitos(d2s[:]...) {
			// Lo que alcanza el núcleo desde el borde, de dos muestras como mucho
			// y ensanchado al reducir, y una de margen.
			mas := func(a, b float64) int { return int(math.Ceil(2*max(math.Abs(a), math.Abs(b), 1))) + 2 }
			mx, my := mas(d2s[0], d2s[1]), mas(d2s[3], d2s[4])
			v := rectTransformado(&d2s, visible)
			r = image.Rect(v.Min.X-mx, v.Min.Y-my, v.Max.X+mx, v.Max.Y+my).Intersect(r)
		}
		if r.Empty() {
			r = image.Rectangle{Min: m.Rect.Min, Max: m.Rect.Min.Add(image.Pt(1, 1))}
		}
		t := trozoRGBA(m, r)
		return t, t.Rect
	}
	return img, img.Bounds()
}
