// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// retocar aplica los pasos de retoque, en su orden, sobre la foto tal como vino, y la cambia.
// Antes que la geometría: lo que se tapa es de la foto, no de cómo se recortó después.
func retocar(parar parada, img *image.NRGBA, r domain.Receta) *image.NRGBA {
	q := pintorDeFoto(parar, enMemoria(), nil, transformacionDe(img.Rect.Dx(), img.Rect.Dy(), domain.Receta{}), img.Rect)
	return tallerDe(q, img, true).dar(r.Pasos)
}

func copia(src *image.NRGBA) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, src.Rect.Dx(), src.Rect.Dy()))
	copy(dst.Pix, src.Pix)
	return dst
}

func opacidadDe(p domain.Paso) float64 {
	if v, ok := p.Params["opacidad"]; ok {
		return v
	}
	return 1
}

// quitarRojo mide la pupila en la foto de partida, esté donde esté ahora.
func (z *taller) quitarRojo(p domain.Paso) {
	img, t := z.img, z.q.t
	op, r := opacidadDe(p), p.Params["radio"]*t.largo
	cx, cy := p.Params["x"]*float64(t.ow), p.Params["y"]*float64(t.oh)
	caja := z.alMarco(cx-r, cy-r, cx+r, cy+r)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		for x := caja.Min.X; x < caja.Max.X; x++ {
			u, v := t.aOrigen.Aplicar(float64(x)+0.5, float64(y)+0.5)
			d := math.Hypot(u-cx, v-cy) / r
			o := img.PixOffset(x, y)
			rojo, otro := float64(img.Pix[o]), (float64(img.Pix[o+1])+float64(img.Pix[o+2]))/2
			cuanto := clamp01((rojo-otro)/max(rojo, 1)*2-0.3) * (1 - suave((d-0.7)/0.3)) * op
			img.Pix[o] = uint8(math.Floor(rojo + (otro-rojo)*cuanto + 0.5))
		}
	}
}

// tapar copia sobre lo pintado con el pincel el trozo que está a (dx, dy). Corregir suma
// además la diferencia de luz y color que hay en el borde de la zona, repartida por dentro
// como una membrana: lo copiado se queda con la textura de allí y con la luz de aquí.
func tapar(img *image.NRGBA, p domain.Paso) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	largo, op := float64(max(w, h)), opacidadDe(p)
	dx, dy := int(math.Floor(p.Params["dx"]*float64(w)+0.5)), int(math.Floor(p.Params["dy"]*float64(h)+0.5))
	b := pincelDe(p.Mascara, medioDe(w, h, laFoto, ladoPincel))
	caja, hay := b.caja()
	if !hay {
		return
	}
	escala := largo / ladoPincel
	x0, y0 := max(0, int(math.Floor(float64(caja.Min.X)*escala))), max(0, int(math.Floor(float64(caja.Min.Y)*escala)))
	x1, y1 := min(w, int(math.Ceil(float64(caja.Max.X)*escala))), min(h, int(math.Ceil(float64(caja.Max.Y)*escala)))
	if x0 >= x1 || y0 >= y1 {
		return
	}
	// Solo cambia lo de dentro de la zona: de lo demás no hace falta copia.
	zona := image.Rect(x0, y0, x1, y1)
	src := image.NewNRGBA(zona)
	for y := y0; y < y1; y++ {
		copy(src.Pix[src.PixOffset(x0, y):], img.Pix[img.PixOffset(x0, y):img.PixOffset(x1, y)])
	}
	en := func(x, y int) []uint8 {
		x, y = min(w-1, max(0, x)), min(h-1, max(0, y))
		if (image.Point{X: x, Y: y}).In(zona) {
			return src.Pix[src.PixOffset(x, y):]
		}
		return img.Pix[img.PixOffset(x, y):]
	}
	var piel *membrana
	if p.Tipo == domain.PasoCorregir {
		pintado := func(x, y float64) bool { return b.en(x/largo, y/largo) > 0.004 }
		piel = membranaDe(pintado, zona, func(x, y int, d *[3]float64) {
			aqui, alli := en(x, y), en(x+dx, y+dy)
			for c := range 3 {
				d[c] += float64(aqui[c]) - float64(alli[c])
			}
		})
	}
	porFilas(y1-y0, func(fila int) {
		y := y0 + fila
		for x := x0; x < x1; x++ {
			a := b.en((float64(x)+0.5)/largo, (float64(y)+0.5)/largo) * op
			if a <= 0 {
				continue
			}
			var d [3]float64
			if piel != nil {
				d = piel.en(float64(x)+0.5, float64(y)+0.5)
			}
			alli, o := en(x+dx, y+dy), img.PixOffset(x, y)
			for c := range 3 {
				n := min(255, max(0, float64(alli[c])+d[c]))
				img.Pix[o+c] = uint8(math.Floor(float64(img.Pix[o+c]) + (n-float64(img.Pix[o+c]))*a + 0.5))
			}
		}
	})
}

// caja es el rectángulo, en píxeles del pincel, en el que hay algo pintado.
func (b *pincel) caja() (image.Rectangle, bool) {
	r := image.Rect(b.w, b.h, 0, 0)
	hay := false
	for y := range b.h {
		for x := range b.w {
			if b.pix[y*b.w+x] != 0 {
				hay = true
				r.Min.X, r.Min.Y = min(r.Min.X, x), min(r.Min.Y, y)
				r.Max.X, r.Max.Y = max(r.Max.X, x+1), max(r.Max.Y, y+1)
			}
		}
	}
	return r, hay
}

// membrana es una diferencia de color conocida fuera de la zona y repartida por dentro.
type membrana struct {
	x0, y0, paso float64
	nx, ny       int
	v            [][3]float64
}

// membranaDe resuelve la membrana en una rejilla de unos cuarenta nodos: es una función
// suave, y con más no se nota. Los de fuera de lo pintado valen lo que se ve; los de
// dentro, la media de sus vecinos.
//
//nolint:gocognit // la relajación entera en un sitio: se lee contra `retoque.ts`
func membranaDe(pintado func(x, y float64) bool, caja image.Rectangle, sumar func(x, y int, d *[3]float64)) *membrana {
	paso := max(1, float64(max(caja.Dx(), caja.Dy()))/40)
	m := &membrana{x0: float64(caja.Min.X) - 2*paso, y0: float64(caja.Min.Y) - 2*paso, paso: paso}
	m.nx, m.ny = int(math.Ceil(float64(caja.Dx())/paso))+5, int(math.Ceil(float64(caja.Dy())/paso))+5
	m.v = make([][3]float64, m.nx*m.ny)
	dentro := make([]bool, len(m.v))
	var media [3]float64
	fuera := 0.0
	for j := range m.ny {
		for i := range m.nx {
			x, y := m.x0+float64(i)*paso, m.y0+float64(j)*paso
			if pintado(x, y) {
				dentro[j*m.nx+i] = true
				continue
			}
			var d [3]float64
			for k := range 16 {
				sumar(int(math.Floor(x+(float64(k%4)-1.5)*paso/4)), int(math.Floor(y+(float64(k/4)-1.5)*paso/4)), &d)
			}
			for c := range 3 {
				d[c] /= 16
				media[c] += d[c]
			}
			fuera++
			m.v[j*m.nx+i] = d
		}
	}
	for i := range m.v {
		if dentro[i] {
			for c := range 3 {
				m.v[i][c] = media[c] / max(1, fuera)
			}
		}
	}
	for range 200 {
		for j := 1; j < m.ny-1; j++ {
			for i := 1; i < m.nx-1; i++ {
				k := j*m.nx + i
				if !dentro[k] {
					continue
				}
				for c := range 3 {
					m.v[k][c] = (m.v[k-1][c] + m.v[k+1][c] + m.v[k-m.nx][c] + m.v[k+m.nx][c]) / 4
				}
			}
		}
	}
	return m
}

func (m *membrana) en(x, y float64) (d [3]float64) {
	u := min(max((x-m.x0)/m.paso, 0), float64(m.nx-1))
	v := min(max((y-m.y0)/m.paso, 0), float64(m.ny-1))
	i, j := min(int(u), m.nx-2), min(int(v), m.ny-2)
	fu, fv := u-float64(i), v-float64(j)
	k := j*m.nx + i
	for c := range 3 {
		arriba := m.v[k][c] + (m.v[k+1][c]-m.v[k][c])*fu
		abajo := m.v[k+m.nx][c] + (m.v[k+m.nx+1][c]-m.v[k+m.nx][c])*fu
		d[c] = arriba + (abajo-arriba)*fv
	}
	return d
}
