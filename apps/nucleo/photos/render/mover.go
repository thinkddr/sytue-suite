// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/azar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/formula"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Los filtros que llevan los píxeles a otro sitio. Cada uno dice, para un punto del marco, de
// qué otro sale su color; `fuera`, qué hay más allá del borde.
const (
	fueraSigue  = iota // el último píxel
	fueraRepite        // la foto otra vez
	fueraEspejo        // del revés
	fueraNada
)

// deDonde da de dónde sale un punto; las dos coordenadas, en píxeles del marco, y el centro del
// primero en medio.
type deDonde func(x, y float64) (float64, float64)

func (q *pintor) mover(fuera int, donde deDonde) func(*image.NRGBA) *image.NRGBA {
	return q.moverPorFilas(fuera, func() deDonde { return donde })
}

// moverPorFilas es para el que necesita su sitio donde hacer cuentas: pide uno por fila.
func (q *pintor) moverPorFilas(fuera int, uno func() deDonde) func(*image.NRGBA) *image.NRGBA {
	return func(src *image.NRGBA) *image.NRGBA {
		dst := q.hoja(src.Rect)
		porFilas(dst.Rect.Dy(), func(y int) {
			donde := uno()
			for x := range dst.Rect.Dx() {
				sx, sy := donde(float64(x)+0.5, float64(y)+0.5)
				muestra(src, sx-0.5, sy-0.5, fuera, dst.Pix[dst.PixOffset(x, y):][:4])
			}
		})
		return dst
	}
}

// muestra lee la imagen entre píxeles, también más allá de su borde, y con su transparencia.
func muestra(src *image.NRGBA, x, y float64, fuera int, out []uint8) {
	// Más lejos no hay nada que ver, y pasar a entero un infinito da lo que quiera cada máquina.
	if !(math.Abs(x) < 1<<30 && math.Abs(y) < 1<<30) {
		clear(out)
		return
	}
	fx, fy := math.Floor(x), math.Floor(y)
	x0, y0 := int(fx), int(fy)
	fx, fy = x-fx, y-fy
	var s [4]float64
	for i := range 4 {
		px, dentroX := sitio(x0+i&1, src.Rect.Dx(), fuera)
		py, dentroY := sitio(y0+i>>1, src.Rect.Dy(), fuera)
		if !dentroX || !dentroY {
			continue
		}
		peso := (1 - fx) * float64(1-i&1)
		if i&1 == 1 {
			peso = fx
		}
		if i>>1 == 1 {
			peso *= fy
		} else {
			peso *= 1 - fy
		}
		p := src.Pix[src.PixOffset(px, py):][:4]
		a := peso * float64(p[3])
		s[0], s[1], s[2], s[3] = s[0]+a*float64(p[0]), s[1]+a*float64(p[1]), s[2]+a*float64(p[2]), s[3]+a
	}
	if s[3] < 0.5 {
		clear(out)
		return
	}
	for c := range 3 {
		out[c] = uint8(min(255, math.Floor(s[c]/s[3]+0.5)))
	}
	out[3] = uint8(min(255, math.Floor(s[3]+0.5)))
}

// sitio es qué píxel de los `n` de una línea hace de ese otro, y si hay alguno.
func sitio(i, n, fuera int) (int, bool) {
	if i >= 0 && i < n {
		return i, true
	}
	switch fuera {
	case fueraRepite:
		return (i%n + n) % n, true
	case fueraEspejo:
		i = (i%(2*n) + 2*n) % (2 * n)
		return min(i, 2*n-1-i), true
	case fueraNada:
		return 0, false
	}
	return min(n-1, max(0, i)), true
}

// afin lleva, estira y gira la foto alrededor de su centro.
func (q *pintor) afin(v map[string]float64) deDonde {
	w, h := float64(q.w), float64(q.h)
	sen, cos := math.Sincos(v["angulo"] * math.Pi / 180)
	return func(x, y float64) (float64, float64) {
		x, y = x-w/2-v["dx"]*w, y-h/2-v["dy"]*h
		return (x*cos+y*sen)/v["escala"] + w/2, (y*cos-x*sen)/v["escalay"] + h/2
	}
}

// cizalla corre cada fila a un lado y cada columna arriba o abajo, según lo lejos que estén del
// centro; con una curva, según lo que diga ella.
func (q *pintor) cizalla(p domain.Paso) deDonde {
	w, h := float64(q.w), float64(q.h)
	en := func(t float64) float64 { return t - 0.5 }
	if len(p.Puntos) > 0 {
		tabla := TablaDeCurva(p.Puntos)
		en = func(t float64) float64 { return enTabla(tabla, t) - 0.5 }
	}
	dx, dy := p.Params["horizontal"]*w, p.Params["vertical"]*h
	return func(x, y float64) (float64, float64) { return x + dx*en(y/h), y + dy*en(x/w) }
}

// polar enrolla la foto alrededor de su centro (modo 0) o la desenrolla (1): lo que da la vuelta
// pasa a ir de lado a lado, y al revés.
func (q *pintor) polar(modo int) deDonde {
	w, h := float64(q.w), float64(q.h)
	if modo == 0 {
		return func(x, y float64) (float64, float64) {
			x, y = 2*x/w-1, 2*y/h-1
			t := math.Atan2(x, -y) / (2 * math.Pi)
			return (t - math.Floor(t)) * w, math.Hypot(x, y) * h
		}
	}
	return func(x, y float64) (float64, float64) {
		sen, cos := math.Sincos(2 * math.Pi * x / w)
		r := y / h
		return (1 + r*sen) * w / 2, (1 - r*cos) * h / 2
	}
}

// espejos es un caleidoscopio: `numero` gajos alrededor de un punto, cada uno con su reflejo.
func (q *pintor) espejos(v map[string]float64) deDonde {
	cx, cy := v["x"]*float64(q.w), v["y"]*float64(q.h)
	gajo := 2 * math.Pi / v["numero"]
	sale, entra := v["angulo"]*math.Pi/180, v["giro"]*math.Pi/180
	return func(x, y float64) (float64, float64) {
		x, y = x-cx, y-cy
		t := (math.Atan2(y, x) - sale) / gajo
		t = (t - math.Floor(t)) * gajo
		sen, cos := math.Sincos(min(t, gajo-t) + entra)
		r := math.Hypot(x, y)
		return cx + r*cos, cy + r*sen
	}
}

// desplazar empuja cada píxel lo que diga un mapa: la luz de la misma foto o de otra (modo 0), su
// rojo a lo ancho y su verde a lo alto (1), o unas nubes (2). Lo gris no se mueve.
func (q *pintor) desplazar(p domain.Paso, largo float64) func(*image.NRGBA) *image.NRGBA {
	v := p.Params
	dx, dy, fuera := v["dx"]*largo, v["dy"]*largo, int(v["fuera"])
	if v["modo"] == 2 {
		celda := max(1, v["radio"]*largo)
		return q.mover(fuera, func(x, y float64) (float64, float64) {
			u := azar.Nubes(x/celda, y/celda, 3, 0.5, 1)
			w := azar.Nubes(x/celda, y/celda, 3, 0.5, 2)
			return x + (2*u-1)*dx, y + (2*w-1)*dy
		})
	}
	return func(src *image.NRGBA) *image.NRGBA {
		mapa := src
		if p.Foto != "" {
			if mapa = q.enElMarco(p, 0); mapa == nil {
				return src
			}
		}
		mapa = q.desenfocada(mapa, v["radio"]/2*largo)
		return q.mover(fuera, func(x, y float64) (float64, float64) {
			c := mapa.Pix[mapa.PixOffset(int(x), int(y)):]
			u, w := float64(c[0]), float64(c[1])
			if v["modo"] == 0 {
				u = luminancia(u, w, float64(c[2]))
				w = u
			}
			if p.Foto != "" { // donde la otra no tapa, no empuja
				hay := float64(c[3]) / 255
				u, w = 127.5+(u-127.5)*hay, 127.5+(w-127.5)*hay
			}
			return x + (2*u/255-1)*dx, y + (2*w/255-1)*dy
		})(src)
	}
}

// difundir cambia cada píxel por otro de los de alrededor, al azar.
func difundir(radio float64) deDonde {
	return func(x, y float64) (float64, float64) {
		i, j := int(x), int(y)
		sen, cos := math.Sincos(2 * math.Pi * azar.En(i, j, 1))
		r := radio * math.Sqrt(azar.En(i, j, 2))
		return x + r*cos, y + r*sen
	}
}

// VariablesDeEcuaciones y VariablesDeProcedural es lo que puede usar cada fórmula: dónde está
// el punto, de 0 a 1 y, en polares, desde el centro; lo que mide la foto, con 1 su lado largo;
// el color que hay, y los tres mandos de la capa.
var (
	VariablesDeEcuaciones = []string{"x", "y", "r", "t", "w", "h", "p1", "p2", "p3"}
	VariablesDeProcedural = []string{"x", "y", "r", "g", "b", "l", "w", "h", "p1", "p2", "p3"}
)

// LeerFormula lee la de una capa que la lleve.
func LeerFormula(p domain.Paso) (*formula.Programa, error) {
	switch p.Tipo {
	case domain.PasoProcedural:
		return formula.Leer(p.Texto, VariablesDeProcedural...)
	case domain.PasoAplicar:
		return formula.Leer(p.Texto, VariablesDeAplicar(int(p.Params["espacio"]))...)
	}
	return formula.Leer(p.Texto, VariablesDeEcuaciones...)
}

// ecuaciones pregunta a la fórmula de dónde sale cada punto; una que no se entiende lo deja todo
// donde está. Si da el radio o el ángulo, se le hace caso en polares.
func (q *pintor) ecuaciones(p domain.Paso) func() deDonde {
	f, err := LeerFormula(p)
	if err != nil {
		return func() deDonde { return func(x, y float64) (float64, float64) { return x, y } }
	}
	w, h := float64(q.w), float64(q.h)
	medio := max(w, h) / 2
	polares := f.Da("r") || f.Da("t")
	return func() deDonde {
		m := f.Memoria()
		return func(x, y float64) (float64, float64) {
			dx, dy := (x-w/2)/medio, (y-h/2)/medio
			copy(m, []float64{
				x / w, y / h, math.Hypot(dx, dy), math.Atan2(dy, dx), w / (2 * medio), h / (2 * medio),
				p.Params["p1"], p.Params["p2"], p.Params["p3"],
			})
			f.Hacer(m)
			if polares {
				sen, cos := math.Sincos(m[3])
				return w/2 + m[2]*medio*cos, h/2 + m[2]*medio*sen
			}
			return m[0] * w, m[1] * h
		}
	}
}
