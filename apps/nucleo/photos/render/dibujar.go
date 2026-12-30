// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los filtros que vuelven a dibujar la foto: con otros colores, a trozos o con otras luces.

// procedural pregunta a una fórmula el color de cada píxel; el que ella no da se queda como
// está, y una que no se entiende no cambia nada.
func (q *pintor) procedural(p domain.Paso) func(*image.NRGBA) *image.NRGBA {
	f, err := LeerFormula(p)
	if err != nil {
		return func(src *image.NRGBA) *image.NRGBA { return src }
	}
	largo := float64(max(q.w, q.h))
	return func(src *image.NRGBA) *image.NRGBA {
		dst := q.hoja(src.Rect)
		porFilas(q.h, func(y int) {
			m := f.Memoria()
			for x := range q.w {
				o := src.PixOffset(x, y)
				r, g, b := float64(src.Pix[o])/255, float64(src.Pix[o+1])/255, float64(src.Pix[o+2])/255
				copy(m, []float64{
					(float64(x) + 0.5) / float64(q.w), (float64(y) + 0.5) / float64(q.h), r, g, b, luminancia(r, g, b),
					float64(q.w) / largo, float64(q.h) / largo, p.Params["p1"], p.Params["p2"], p.Params["p3"],
				})
				f.Hacer(m)
				for c := range 3 {
					dst.Pix[o+c] = a8(m[2+c]) // de un número que no lo es, cero
				}
				dst.Pix[o+3] = src.Pix[o+3]
			}
		})
		return dst
	}
}

// celda es una de Voronoi: su centro y su color medio, como en una muestra (el color por su
// opacidad, y la opacidad).
type celda struct {
	x, y  float64
	color [4]float64
}

// panal son todas, a una por cuadro de `lado` píxeles, y dos de más por cada lado: la más
// cercana a un píxel del borde puede caer fuera.
type panal struct {
	lado        float64
	cols, filas int
	celdas      []celda
}

const margenDelPanal = 2

func panalDe(src *image.NRGBA, lado float64) *panal {
	const margen = margenDelPanal
	p := &panal{lado: lado, cols: int(float64(src.Rect.Dx())/lado) + 1 + 2*margen, filas: int(float64(src.Rect.Dy())/lado) + 1 + 2*margen}
	p.celdas = make([]celda, p.cols*p.filas)
	porFilas(p.filas, func(j int) {
		for i := range p.cols {
			c := &p.celdas[j*p.cols+i]
			c.x = (float64(i-margen) + azar.En(i-margen, j-margen, 1)) * lado
			c.y = (float64(j-margen) + azar.En(i-margen, j-margen, 2)) * lado
			for k := range 25 {
				var m [4]uint8
				muestra(src, c.x+float64(k%5-2)*lado/6-0.5, c.y+float64(k/5-2)*lado/6-0.5, fueraSigue, m[:])
				a := float64(m[3]) / 255
				for e := range 3 {
					c.color[e] += a * float64(m[e]) / 255
				}
				c.color[3] += a
			}
		}
	})
	return p
}

// vecinas son las que pueden ser la más cercana a un punto.
func (p *panal) vecinas(x, y float64, f func(c *celda)) {
	i0, j0 := int(x/p.lado)+margenDelPanal, int(y/p.lado)+margenDelPanal
	for j := max(0, j0-margenDelPanal); j <= min(p.filas-1, j0+margenDelPanal); j++ {
		for i := max(0, i0-margenDelPanal); i <= min(p.cols-1, i0+margenDelPanal); i++ {
			f(&p.celdas[j*p.cols+i])
		}
	}
}

// hastaElBorde es lo que falta hasta la mitad del camino a la vecina más cercana.
func (p *panal) hastaElBorde(suya *celda, x, y float64) float64 {
	borde := math.Inf(1)
	p.vecinas(x, y, func(c *celda) {
		if c != suya {
			dx, dy := c.x-suya.x, c.y-suya.y
			borde = min(borde, (((suya.x+c.x)/2-x)*dx+((suya.y+c.y)/2-y)*dy)/max(1e-6, math.Hypot(dx, dy)))
		}
	})
	return borde
}

// mosaico parte la foto en celdas de Voronoi, cada una de su color medio, con una línea de
// `grosor` píxeles entre ellas.
func (q *pintor) mosaico(src *image.NRGBA, lado, grosor float64, linea rgb) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	p := panalDe(src, lado)
	dst := q.hoja(src.Rect)
	porFilas(h, func(y int) {
		for x := range w {
			px, py := float64(x)+0.5, float64(y)+0.5
			cerca, d := &p.celdas[0], math.Inf(1)
			p.vecinas(px, py, func(c *celda) {
				if e := (c.x-px)*(c.x-px) + (c.y-py)*(c.y-py); e < d {
					cerca, d = c, e
				}
			})
			k := 0.0 // lo que tapa la línea del píxel
			if grosor > 0 {
				borde := p.hastaElBorde(cerca, px, py)
				k = clamp01(min(borde+0.5, grosor/2) - max(borde-0.5, -grosor/2))
			}
			o := dst.PixOffset(x, y)
			tapa := cerca.color[3] / 25
			for e := range 3 {
				v := cerca.color[e] / max(cerca.color[3], 1e-6)
				dst.Pix[o+e] = a8(v + (linea[e]-v)*k)
			}
			dst.Pix[o+3] = a8(tapa)
		}
	})
	return dst
}

// tramar deja `niveles` valores por canal y reparte lo que sobra entre los píxeles de al lado
// (Floyd y Steinberg), en cuadros de `lado` píxeles.
func (q *pintor) tramar(src *image.NRGBA, lado int, gris bool, niveles float64) *image.NRGBA {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	dst := q.hoja(src.Rect)
	cols := (w + lado - 1) / lado
	// Lo que se le debe a cada cuadro de esta fila y de la siguiente, con uno de más a los lados.
	debe, luego := make([]rgb, cols+2), make([]rgb, cols+2)
	for y0 := 0; y0 < h; y0 += lado {
		debe, luego = luego, debe
		clear(luego)
		y1 := min(h, y0+lado)
		for n := range cols {
			// Una fila a cada lado: todas al mismo, el dibujo se inclina.
			i, va := n, 1
			if y0/lado%2 == 1 {
				i, va = cols-1-n, -1
			}
			x0, x1 := i*lado, min(w, i*lado+lado)
			var c rgb
			tapa := 0.0
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					p := src.Pix[src.PixOffset(x, y):]
					a := float64(p[3])
					c[0], c[1], c[2], tapa = c[0]+a*float64(p[0]), c[1]+a*float64(p[1]), c[2]+a*float64(p[2]), tapa+a
				}
			}
			escalar(&c, 1/(255*max(1, tapa)))
			if gris {
				l := luminancia(c[0], c[1], c[2])
				c = rgb{l, l, l}
			}
			var sale [3]uint8
			for e := range c {
				v := c[e] + debe[i+1][e]
				z := clamp01(math.Floor(v*(niveles-1)+0.5) / (niveles - 1))
				sale[e] = a8(z)
				sobra := v - z
				debe[i+1+va][e] += sobra * 7 / 16
				luego[i+1-va][e] += sobra * 3 / 16
				luego[i+1][e] += sobra * 5 / 16
				luego[i+1+va][e] += sobra / 16
			}
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					o := dst.PixOffset(x, y)
					dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = sale[0], sale[1], sale[2], src.Pix[o+3]
				}
			}
		}
	}
	return dst
}

// iluminar pone unas luces delante de la foto, que hace de relieve: lo claro sobresale.
func (q *pintor) iluminar(src *image.NRGBA, p domain.Paso, largo float64) *image.NRGBA {
	v := p.Params
	type luz struct {
		clase         int
		x, y, z       float64
		mira          rgb // hacia dónde, de largo uno
		alcance       float64
		abierta, toda float64 // el coseno de donde se acaba y el de donde está entera
		color         rgb
	}
	w, h := float64(q.w), float64(q.h)
	var luces []luz
	for i := 0; i+domain.NumerosPorLuz <= len(p.Puntos); i += domain.NumerosPorLuz {
		n := p.Puntos[i : i+domain.NumerosPorLuz]
		l := luz{clase: int(n[0]), x: n[1] * w, y: n[2] * h, z: n[5] * largo}
		dx, dy := n[3]*w-l.x, n[4]*h-l.y
		l.alcance = max(1, math.Hypot(dx, dy))
		k := 1 / math.Hypot(math.Hypot(dx, dy), l.z)
		l.mira = rgb{dx * k, dy * k, -l.z * k}
		medio := n[6] * math.Pi / 180
		l.abierta, l.toda = math.Cos(medio), math.Cos(medio*(1-n[7]))
		l.color = rgb{n[8] * n[11], n[9] * n[11], n[10] * n[11]}
		luces = append(luces, l)
	}
	ambiente := rgb{v["ra"] * v["ambiente"], v["ga"] * v["ambiente"], v["ba"] * v["ambiente"]}
	brilla := rgb{v["rs"] * v["especular"], v["gs"] * v["especular"], v["bs"] * v["especular"]}
	paso := max(1, 0.0015*largo)
	relieve := v["textura"] * 0.02 * largo / (2 * paso)
	return q.deCada(src, func(x, y float64, c *rgb) {
		normal := rgb{0, 0, 1}
		if relieve > 0 {
			normal[0] = -(luzEn(src, x+paso, y) - luzEn(src, x-paso, y)) * relieve
			normal[1] = -(luzEn(src, x, y+paso) - luzEn(src, x, y-paso)) * relieve
			escalar(&normal, 1/math.Hypot(math.Hypot(normal[0], normal[1]), 1))
		}
		suma, reflejo := ambiente, rgb{}
		for i := range luces {
			l := &luces[i]
			a := rgb{-l.mira[0], -l.mira[1], -l.mira[2]} // hacia la luz
			fuerza := 1.0
			if l.clase < 2 {
				a = rgb{l.x - x - 0.5, l.y - y - 0.5, l.z}
				lejos := math.Sqrt(a[0]*a[0] + a[1]*a[1] + a[2]*a[2])
				escalar(&a, 1/lejos)
				if l.clase == 0 {
					hacia := -(a[0]*l.mira[0] + a[1]*l.mira[1] + a[2]*l.mira[2])
					fuerza = suave((hacia - l.abierta) / max(1e-4, l.toda-l.abierta))
				} else {
					fuerza = 1 - suave(math.Hypot(l.x-x-0.5, l.y-y-0.5)/(2*l.alcance))
				}
			}
			da := a[0]*normal[0] + a[1]*normal[1] + a[2]*normal[2]
			if fuerza <= 0 || da <= 0 {
				continue
			}
			// Lo que vuelve de frente, que es de donde se mira.
			espejo := math.Pow(max(0, 2*da*normal[2]-a[2]), v["brillo"])
			for e := range c {
				suma[e] += l.color[e] * fuerza * da * v["difusa"]
				reflejo[e] += l.color[e] * fuerza * espejo * brilla[e]
			}
		}
		pix := src.Pix[src.PixOffset(int(x), int(y)):]
		for e := range c {
			c[e] = float64(pix[e])*suma[e] + 255*reflejo[e]
		}
	})
}

// sinFrecuencias quita de la foto unos dibujos que se repiten: la trama de un escaneo, el muaré
// de una tela. Cada uno es una onda —cuántas veces cabe a lo ancho y a lo alto en el lado
// largo— y las que se le parecen. No hace falta la transformada de toda la foto: se baja esa
// onda a frecuencia cero, se mide cuánta hay en cada zona y se le resta.
func (q *pintor) sinFrecuencias(src *image.NRGBA, ondas []float64, cantidad, largo float64) *image.NRGBA {
	dst := q.hoja(src.Rect)
	copy(dst.Pix, src.Pix)
	for i := 0; i+domain.NumerosPorFrecuencia <= len(ondas); i += domain.NumerosPorFrecuencia {
		if math.Hypot(ondas[i], ondas[i+1]) < 1 {
			continue // la de cero es la luz de la foto
		}
		o := onda{u: 2 * math.Pi * ondas[i] / largo, v: 2 * math.Pi * ondas[i+1] / largo}
		hay := o.cuanta(dst, largo/(2*math.Pi*ondas[i+2]))
		porFilas(q.h, func(y int) {
			o.alPasar(0, q.w, y, func(x int, sen, cos float64) {
				px, py := float64(x)+0.5, float64(y)+0.5
				pix := dst.Pix[dst.PixOffset(x, y):][:3]
				for c, v := range pix {
					v := float64(v) - 2*cantidad*(hay[c][0].en(px, py)*cos+hay[c][1].en(px, py)*sen)
					pix[c] = uint8(min(255, max(0, math.Floor(v+0.5))))
				}
			})
		})
	}
	return dst
}

// onda es una de las que caben en una foto: lo que avanza con cada píxel, a lo ancho y a lo
// alto.
type onda struct{ u, v float64 }

// alPasar da su seno y su coseno a lo largo de una fila, girando un poco los de antes: se
// ahorra calcularlos en cada píxel.
func (o onda) alPasar(x0, x1, y int, f func(x int, sen, cos float64)) {
	sen, cos := math.Sincos(o.u*float64(x0) + o.v*float64(y))
	s, c := math.Sincos(o.u)
	for x := x0; x < x1; x++ {
		f(x, sen, cos)
		sen, cos = sen*c+cos*s, cos*c-sen*s
	}
}

// cuanta hay en cada zona de la foto, canal a canal: la parte que va con el coseno y la que va
// con el seno.
func (o onda) cuanta(m *image.NRGBA, sigma float64) (hay [3][2]*plano) {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	lado := min(1024, max(1, int(2*float64(max(w, h))/sigma)))
	for c := range hay {
		hay[c] = [2]*plano{planoDe(m.Rect, lado), planoDe(m.Rect, lado)}
	}
	p := hay[0][0]
	porFilas(p.h, func(j int) {
		for i := range p.w {
			x0, x1 := i*w/p.w, max(i*w/p.w+1, (i+1)*w/p.w)
			y0, y1 := j*h/p.h, max(j*h/p.h+1, (j+1)*h/p.h)
			var suma [3][2]float64
			for y := y0; y < y1; y++ {
				o.alPasar(x0, x1, y, func(x int, sen, cos float64) {
					for c, v := range m.Pix[m.PixOffset(x, y):][:3] {
						suma[c][0] += float64(v) * cos
						suma[c][1] += float64(v) * sen
					}
				})
			}
			for c := range hay {
				for e, v := range suma[c] {
					hay[c][e].v[j*p.w+i] = float32(v / float64((x1-x0)*(y1-y0)))
				}
			}
		}
	})
	for c := range hay {
		for e, p := range hay[c] {
			hay[c][e] = p.desenfocado(sigma)
		}
	}
	return hay
}

// desentrelazar guarda la mitad de las líneas de una imagen de vídeo, y rehace las otras con
// las de al lado.
func (q *pintor) desentrelazar(src *image.NRGBA, primera int) *image.NRGBA {
	return q.deCada(src, func(x, y float64, c *rgb) {
		i, j := int(x), int(y)
		en := func(y int) []uint8 { return src.Pix[src.PixOffset(i, y):][:4] }
		a, b := en(j), en(j)
		if j%2 != primera {
			arriba, abajo := j-1, j+1
			if arriba < 0 {
				arriba = min(abajo, q.h-1)
			}
			if abajo >= q.h {
				abajo = arriba
			}
			a, b = en(arriba), en(abajo)
		}
		pesa, pesb := float64(a[3]), float64(b[3])
		for e := range c {
			c[e] = (float64(a[e])*pesa + float64(b[e])*pesb) / max(1, pesa+pesb)
		}
	})
}
