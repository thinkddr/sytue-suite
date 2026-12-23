// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// CatmullRom para las imágenes giradas o sesgadas bajo un recorte o con
// transparencia.
//
// Con una máscara de destino (un recorte que no es un rectángulo) o de origen
// (un alfa constante), draw.CatmullRom.Transform no tiene camino propio para
// ningún tipo de imagen y va al genérico: pide cada muestra bajo el núcleo con
// src.At(x, y).RGBA(), y cada una pasa por la interfaz color.Color, que reserva
// memoria. Las celdas de un mosaico girado con una foto dentro
// (`perf_patterns_tiling_images.pdf` de pdf.js) son eso, cientos de veces por
// página.
//
// catmullRomGirado hace la misma cuenta, píxel a píxel y en el mismo orden que
// el genérico de x/image, pero con cada fila de origen convertida a 16 bits una
// vez (lectorDeFilas, el de las dos pasadas) y leída de ahí. Da los mismos
// bytes: lo comprueba TestCatmullRomGiradoComoXImage. Sin máscaras, x/image
// tiene caminos propios para cada tipo, con otras cuentas, y se le deja a él.
package pdf

import (
	"image"
	"math"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// maxMuestrasGirado es lo más grande que se convierte entero de una vez: con
// 16 bytes por píxel, 16 MiB. Lo más grande, girado y bajo un recorte, va a
// Transform como siempre.
const maxMuestrasGirado = 1 << 20

// catmullRomGirado pinta src (sr entero) en dst con cualquier matriz s2d, como
// draw.CatmullRom.Transform con draw.Over y las mismas opciones, si estas llevan
// alguna máscara. Devuelve false sin pintar nada si no llevan ninguna, si no son
// las que pinta el rasterizador (mascarasCatmullRom), si lectorDeFilas no sabe
// leer la imagen o si pasa de maxMuestrasGirado. Con guardadas, las filas
// convertidas se quedan para la siguiente pintada de la misma imagen.
func catmullRomGirado(dst *image.RGBA, s2d f64.Aff3, img image.Image, sr image.Rectangle, opc *draw.Options, guardadas *filasGiradas) bool {
	if opc == nil || (opc.DstMask == nil && opc.SrcMask == nil) {
		return false
	}
	mascara, alfa, conAlfa, ok := mascarasCatmullRom(opc)
	if !ok || !lecturaCatmullRom(img) || !finitos(s2d[:]...) || sr.Empty() || !sr.In(img.Bounds()) ||
		sr.Dx() > maxMuestrasGirado/sr.Dy() {
		return false
	}
	dr := rectTransformado(&s2d, sr)
	adr := dst.Bounds().Intersect(dr)
	if adr.Empty() {
		return true
	}
	d2s := invertirAff(&s2d)
	bias := rectTransformado(&d2s, adr).Min
	bias.X--
	bias.Y--
	d2s[2] -= float64(bias.X)
	d2s[5] -= float64(bias.Y)

	q := draw.CatmullRom
	mitadX, argX := anchoNucleo(q, max(abs64(d2s[0]), abs64(d2s[1])))
	mitadY, argY := anchoNucleo(q, max(abs64(d2s[3]), abs64(d2s[4])))
	wx := make([]float64, 1+2*int(math.Ceil(mitadX)))
	wy := make([]float64, 1+2*int(math.Ceil(mitadY)))

	leer, opaca, _, _ := lectorConAlfa(img, sr.Min.X, sr.Max.X, alfa, conAlfa)
	filas := guardadas.de(img, sr, alfa)
	fila := func(ky int) []uint32 {
		f := filas[ky-sr.Min.Y]
		if f == nil {
			f = make([]uint32, 4*sr.Dx())
			leer(ky, f)
			filas[ky-sr.Min.Y] = f
		}
		return f
	}
	p := pasadasCatmullRom{dst: dst, mascara: mascara, over: !opaca}
	for y := adr.Min.Y; y < adr.Max.Y; y++ {
		dyf := float64(y) + 0.5
		d := (y-dst.Rect.Min.Y)*dst.Stride + (adr.Min.X-dst.Rect.Min.X)*4
		for x := adr.Min.X; x < adr.Max.X; x, d = x+1, d+4 {
			dxf := float64(x) + 0.5
			// Cada producto convertido, como en x/image, para que no se fusione
			// en una multiplicación-suma, que en arm64 redondea distinto.
			sx := float64(d2s[0]*dxf) + float64(d2s[1]*dyf) + d2s[2]
			sy := float64(d2s[3]*dxf) + float64(d2s[4]*dyf) + d2s[5]
			if !(image.Point{int(sx) + bias.X, int(sy) + bias.Y}).In(sr) {
				continue
			}
			sx += float64(bias.X)
			sx -= 0.5
			ix, jx := tramoNucleo(sx, mitadX, sr.Min.X, sr.Max.X)
			pesosX := wx[:jx-ix]
			pesosNucleo(q, sx, argX, ix, pesosX)
			sy += float64(bias.Y)
			sy -= 0.5
			iy, jy := tramoNucleo(sy, mitadY, sr.Min.Y, sr.Max.Y)
			pesosY := wy[:jy-iy]
			pesosNucleo(q, sy, argY, iy, pesosY)

			var pr, pg, pb, pa float64
			for k, wf := range pesosY {
				if wf == 0 {
					continue
				}
				f := fila(iy + k)
				o := 4 * (ix - sr.Min.X)
				for _, wc := range pesosX {
					if w := wc * wf; w != 0 {
						m := f[o : o+4 : o+4]
						pr += float64(float64(m[0]) * w)
						pg += float64(float64(m[1]) * w)
						pb += float64(float64(m[2]) * w)
						pa += float64(float64(m[3]) * w)
					}
					o += 4
				}
			}
			p.escribir(d, p.alfaDeMascara(x, y), pr, pg, pb, pa)
		}
	}
	return true
}

// filasGiradas son las filas de origen que convirtió catmullRomGirado en la
// última imagen que pintó, con lo que las identifica: la imagen, el trozo y el
// alfa de la máscara de origen (0xffff sin ella, que da las mismas filas que
// con ella entera). Un mosaico girado con una foto dentro la pinta
// en cada celda, y antes se convertía entera otra vez en cada una.
//
// Las imágenes que se pintan no cambian después (salen de la caché de
// decodificadas o se crean para esa pintada), y mientras la imagen esté aquí
// su dirección no la puede reutilizar otra.
type filasGiradas struct {
	img   image.Image
	sr    image.Rectangle
	alfa  uint32
	filas [][]uint32
}

// de da las filas guardadas de la imagen, o unas vacías que se guardan en su
// lugar si son de otra. Sin guardadas (nil), unas vacías cada vez.
func (g *filasGiradas) de(img image.Image, sr image.Rectangle, alfa uint32) [][]uint32 {
	if g == nil {
		return make([][]uint32, sr.Dy())
	}
	if g.img != img || g.sr != sr || g.alfa != alfa {
		*g = filasGiradas{img: img, sr: sr, alfa: alfa, filas: make([][]uint32, sr.Dy())}
	}
	return g.filas
}
