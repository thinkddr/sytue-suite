// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que cambia la foto de forma
//
// La perspectiva, la esfera y las anclas saben de dónde sale cada píxel, y se le pregunta a cada uno.
// La malla sabe lo contrario, a dónde va cada trozo: se parte en triángulos y se pone cada uno donde
// cae. En los dos casos, donde la foto encoge se mira más de un sitio por píxel.

// deDondeSi es como [deDonde], y dice además si allí hay algo.
type deDondeSi func(x, y float64) (float64, float64, bool)

// deFormaDe es lo que hace cada una de esas capas.
func (q *pintor) deFormaDe(p domain.Paso) func(*image.NRGBA) *image.NRGBA {
	w, h := float64(q.w), float64(q.h)
	quieta := func(m *image.NRGBA) *image.NRGBA { return m }
	switch p.Tipo {
	case domain.PasoMalla:
		malla := deformar.MallaDe(p)
		if malla.Quieta() {
			return quieta
		}
		return func(m *image.NRGBA) *image.NRGBA { return q.enMalla(m, malla) }
	case domain.PasoPlanos:
		z := deformar.PlanosDe(p)
		if !z.Vale() || z.Quietos() {
			return quieta
		}
		v := z.Vuelta()
		return q.traer(fueraNada, func(x, y float64) (float64, float64, bool) {
			de, sigue, hay := v.De(deformar.Punto{x / w, y / h})
			if sigue {
				return x, y, true
			}
			return de[0] * w, de[1] * h, hay
		})
	case domain.PasoEsfera:
		if p.Params["giro"] == 0 && p.Params["cabeceo"] == 0 && p.Params["alabeo"] == 0 {
			return quieta
		}
		e := deformar.EsferaDe(p.Params["giro"], p.Params["cabeceo"], p.Params["alabeo"])
		return q.traer(fueraRepite, func(x, y float64) (float64, float64, bool) {
			de := e.De(deformar.Punto{x / w, y / h})
			return de[0] * w, enElPolo(de[1]*h, h), true
		})
	}
	z := deformar.AnclasDe(p.Puntos, w/h)
	return q.traer(int(p.Params["fuera"]), func(x, y float64) (float64, float64, bool) {
		de := z.De(deformar.Punto{x / w, y / h})
		return de[0] * w, de[1] * h, true
	})
}

// enElPolo no deja que lo de arriba del todo se mezcle con lo de abajo: a lo alto, la esfera no da la
// vuelta.
func enElPolo(y, h float64) float64 { return min(h-0.5, max(0.5, y)) }

// traer pinta cada píxel con lo que hay de donde sale.
func (q *pintor) traer(fuera int, donde deDondeSi) func(*image.NRGBA) *image.NRGBA {
	return func(src *image.NRGBA) *image.NRGBA {
		dst, da := q.hoja(src.Rect), 0.0
		if fuera == fueraRepite {
			da = float64(q.w)
		}
		conTomas(dst.Rect, da, donde, func(x, y int, tomas []deformar.Punto) {
			var s promedio
			for _, t := range tomas {
				s.con(src, t, fuera)
			}
			s.en(dst.Pix[dst.PixOffset(x, y):][:4], len(tomas))
		})
		return dst
	}
}

// conTomas pregunta por los puntos de los que sale cada píxel de un rectángulo: uno, o varios si allí
// la foto encoge. A los que no salen de ninguna parte no los nombra. Si la foto da la vuelta, `da` es lo
// que mide.
func conTomas(r image.Rectangle, da float64, donde deDondeSi, una func(x, y int, tomas []deformar.Punto)) {
	w := r.Dx()
	porFilas(r.Dy(), func(fila int) {
		y := float64(r.Min.Y + fila)
		// Los centros de esta fila y de la siguiente: con ellos se sabe cuánto corre la foto por píxel. La
		// última mira la de antes, que más allá puede no haber nada parecido.
		sigue := 1.0
		if fila > 0 && fila == r.Dy()-1 {
			sigue = -1
		}
		centros := make([]origen, 2*(w+1))
		for i := range centros {
			c := &centros[i]
			c.x, c.y, c.hay = donde(float64(r.Min.X+i%(w+1))+0.5, y+0.5+sigue*float64(i/(w+1)))
		}
		tomas := make([]deformar.Punto, 0, maxTomas*maxTomas)
		for i := range w {
			c := centros[i]
			nx, ny := c.tomasHasta(centros[i+1], da), c.tomasHasta(centros[w+1+i], da)
			tomas = tomas[:0]
			if nx*ny == 1 {
				if !c.hay {
					continue
				}
				una(r.Min.X+i, r.Min.Y+fila, append(tomas, deformar.Punto{c.x, c.y}))
				continue
			}
			for k := range nx * ny {
				u, v, hay := donde(float64(r.Min.X+i)+(float64(k%nx)+0.5)/float64(nx), y+(float64(k/nx)+0.5)/float64(ny))
				if !hay {
					u = math.Inf(1) // cuenta, pero no pone nada
				}
				tomas = append(tomas, deformar.Punto{u, v})
			}
			una(r.Min.X+i, r.Min.Y+fila, tomas)
		}
	})
}

// origen es de dónde sale un punto, si es que sale de alguna parte.
type origen struct {
	x, y float64
	hay  bool
}

// tomasHasta es cuántas veces hay que mirar entre el de un píxel y el del siguiente.
func (c origen) tomasHasta(d origen, da float64) int {
	if !d.hay || !c.hay {
		return 1
	}
	dx := d.x - c.x
	if da > 0 {
		dx = math.Remainder(dx, da)
	}
	largo := math.Hypot(dx, d.y-c.y)
	if !(largo < 1<<20) { // casi en el horizonte: por mucho que se mire no se ve nada
		return 1
	}
	return tomasDe(largo)
}

// promedio junta lo que hay en varios puntos, pesando el color por lo que tapa.
type promedio [4]float64

func (s *promedio) con(src *image.NRGBA, p deformar.Punto, fuera int) {
	var c [4]uint8
	muestra(src, p[0]-0.5, p[1]-0.5, fuera, c[:])
	a := float64(c[3])
	s[0], s[1], s[2], s[3] = s[0]+a*float64(c[0]), s[1]+a*float64(c[1]), s[2]+a*float64(c[2]), s[3]+a
}

func (s *promedio) en(out []uint8, tomas int) {
	if s[3] <= 0 {
		clear(out)
		return
	}
	for j := range 3 {
		out[j] = uint8(min(255, math.Floor(s[j]/s[3]+0.5)))
	}
	out[3] = uint8(min(255, math.Floor(s[3]/float64(tomas)+0.5)))
}

// ── La malla ────────────────────────────────────────────────────────────────

const (
	// pasoDeMalla son los píxeles que mide el lado de los triángulos en los que se parte un parche, y
	// maxTrozos, en cuántos como mucho.
	pasoDeMalla = 8
	maxTrozos   = 256
	// altoDeTira son las filas que pinta cada tarea.
	altoDeTira = 32
)

// vertice es una esquina de un triángulo: dónde cae, de dónde sale, y a cuántos píxeles está de los
// bordes de la malla que tenga a los lados y encima o debajo, que es donde la foto se acaba.
type vertice struct {
	x, y, u, v   float64
	lado, encima float64
}

// lejos es la distancia de lo que no tiene un borde cerca.
const lejos = 1 << 20

// enMalla pinta la foto doblada: fuera de la malla no queda nada.
func (q *pintor) enMalla(src *image.NRGBA, malla deformar.Malla) *image.NRGBA {
	dst := q.hoja(src.Rect)
	w, h := float64(q.w), float64(q.h)
	parches := make([]parche, 0, (malla.Columnas-1)*(malla.Filas-1))
	// Los que comparten un lado lo parten por los mismos sitios: si no, se abren rajas.
	nu, nv := make([]int, malla.Columnas-1), make([]int, malla.Filas-1)
	for j := range nv {
		for i := range nu {
			z := parche{w: w, h: h, izquierda: i == 0, derecha: i == len(nu)-1, arriba: j == 0, abajo: j == len(nv)-1}
			z.vista, z.foto = malla.Parches(i, j)
			parches = append(parches, z)
			u, v := z.trozos()
			nu[i], nv[j] = max(nu[i], u), max(nv[j], v)
		}
	}
	var triangulos [][3]vertice
	for i := range parches {
		triangulos = parches[i].enTriangulos(triangulos, nu[i%len(nu)], nv[i/len(nu)])
	}
	tiras := make([][]int32, (q.h+altoDeTira-1)/altoDeTira)
	for i, t := range triangulos {
		arriba := min(t[0].y, t[1].y, t[2].y)
		abajo := max(t[0].y, t[1].y, t[2].y)
		if !(abajo >= 0 && arriba <= h) {
			continue
		}
		for k := int(max(0, arriba)) / altoDeTira; k <= min(len(tiras)-1, int(min(h, abajo))/altoDeTira); k++ {
			tiras[k] = append(tiras[k], int32(i)) //nolint:gosec // G115: son unos millones como mucho
		}
	}
	repartir(len(tiras), len(tiras), func(k int) {
		tira := image.Rect(0, k*altoDeTira, q.w, min(q.h, (k+1)*altoDeTira))
		for _, i := range tiras[k] {
			ponerTriangulo(dst, src, &triangulos[i], tira)
		}
	})
	return dst
}

// parche es el de una casilla: por qué lados se acaba la malla, y lo que mide el marco.
type parche struct {
	vista, foto                       deformar.Parche
	izquierda, derecha, arriba, abajo bool
	w, h                              float64
}

// trozos son en cuántos hay que partir un parche a lo ancho y a lo alto.
func (z *parche) trozos() (nu, nv int) {
	largo := func(du, dv, u, v float64) (d float64) {
		antes := z.vista.En(u, v)
		for k := 1; k <= 8; k++ {
			p := z.vista.En(u+du*float64(k)/8, v+dv*float64(k)/8)
			d += math.Hypot((p[0]-antes[0])*z.w, (p[1]-antes[1])*z.h)
			antes = p
		}
		return d
	}
	en := func(largo float64) int { return min(maxTrozos, max(4, int(math.Ceil(largo/pasoDeMalla)))) }
	return en(max(largo(1, 0, 0, 0), largo(1, 0, 0, 1))), en(max(largo(0, 1, 0, 0), largo(0, 1, 1, 0)))
}

// enTriangulos lo parte. En los bordes de la malla lo alarga un píxel, para que se acabe poco a poco y
// no en escalera.
func (z *parche) enTriangulos(hay [][3]vertice, nu, nv int) [][3]vertice {
	us, vs := cortes(nu, z.izquierda, z.derecha), cortes(nv, z.arriba, z.abajo)
	puestos := make([]vertice, 0, len(us)*len(vs))
	for _, v := range vs {
		for _, u := range us {
			puestos = append(puestos, z.en(u, v))
		}
	}
	for b := range len(vs) - 1 {
		for a := range len(us) - 1 {
			o := b*len(us) + a
			uno, dos, tres, cuatro := puestos[o], puestos[o+1], puestos[o+len(us)+1], puestos[o+len(us)]
			hay = append(hay, [3]vertice{uno, dos, tres}, [3]vertice{uno, tres, cuatro})
		}
	}
	return hay
}

// cortes son por dónde se parte un lado en `n` trozos, con uno más allá si es de los de fuera.
func cortes(n int, principio, fin bool) (c []float64) {
	if principio {
		c = append(c, -1)
	}
	for i := range n + 1 {
		c = append(c, float64(i)/float64(n))
	}
	if fin {
		c = append(c, 2)
	}
	return c
}

// en es un punto del parche, en píxeles. Más allá de sus lados, a un píxel de ellos.
func (z *parche) en(u, v float64) vertice {
	enPixeles := func(p deformar.Punto) deformar.Punto { return deformar.Punto{p[0] * z.w, p[1] * z.h} }
	a, b := clamp01(u), clamp01(v)
	p, f := enPixeles(z.vista.En(a, b)), enPixeles(z.foto.En(a, b))
	s := vertice{p[0], p[1], f[0], f[1], lejos, lejos}
	for _, l := range []struct {
		si, fuera, deLado bool
		u, v, dentro      float64
	}{
		{z.izquierda, u < 0, true, 0, b, 1},
		{z.derecha, u > 1, true, 1, b, -1},
		{z.arriba, v < 0, false, a, 0, 1},
		{z.abajo, v > 1, false, a, 1, -1},
	} {
		if !l.si {
			continue
		}
		q := enPixeles(z.vista.En(l.u, l.v))
		borde := &s.lado
		dentro, sigue := z.vista.Cuestas(l.u, l.v)
		if !l.deLado {
			borde, dentro, sigue = &s.encima, sigue, dentro
		}
		dentro, sigue = enPixeles(dentro), enPixeles(sigue)
		largo := math.Hypot(sigue[0], sigue[1])
		if largo < 1e-9 {
			*borde = min(*borde, math.Hypot(p[0]-q[0], p[1]-q[1]))
			continue
		}
		*borde = min(*borde, math.Abs((p[0]-q[0])*sigue[1]-(p[1]-q[1])*sigue[0])/largo)
		if l.fuera {
			// Hacia fuera es a escuadra del lado, por donde no está el parche.
			x, y := sigue[1]/largo, -sigue[0]/largo
			if (x*dentro[0]+y*dentro[1])*l.dentro > 0 {
				x, y = -x, -y
			}
			s.x, s.y = s.x+x, s.y+y
			du, dv := z.alMoverse(a, b, x, y)
			s.u, s.v, *borde = s.u+du, s.v+dv, -1
		}
	}
	return s
}

// alMoverse es lo que corre la foto al moverse unos píxeles por lo que se ve.
func (z *parche) alMoverse(u, v, x, y float64) (float64, float64) {
	du, dv := z.vista.Cuestas(u, v)
	fu, fv := z.foto.Cuestas(u, v)
	x, y = x/z.w, y/z.h
	det := du[0]*dv[1] - du[1]*dv[0]
	if math.Abs(det) < 1e-9 {
		return 0, 0
	}
	a, b := (x*dv[1]-y*dv[0])/det, (du[0]*y-du[1]*x)/det
	return (fu[0]*a + fv[0]*b) * z.w, (fu[1]*a + fv[1]*b) * z.h
}

// finos son las partes de un píxel a las que se redondea una esquina para saber de quién es cada uno:
// con números enteros no hay ruido, y la cuenta de los dos que comparten un lado es la misma.
const finos = 512

type punto64 struct{ x, y int64 }

func enFinos(x, y float64) punto64 {
	const tope = 1 << 20 // de lejos no se ve nada, y las cuentas caben
	en := func(v float64) int64 { return int64(math.Round(min(tope, max(-tope, v)) * finos)) }
	return punto64{en(x), en(y)}
}

// lado dice de qué lado de una recta está un punto, y si está justo en ella, si es suyo: de los dos
// triángulos que la comparten, que la recorren al revés, solo lo es de uno.
func lado(a, b, p punto64) bool {
	e := (b.x-a.x)*(p.y-a.y) - (b.y-a.y)*(p.x-a.x)
	return e > 0 || e == 0 && (b.y > a.y || b.y == a.y && b.x < a.x)
}

// ponerTriangulo lo pinta en una tira. Cada píxel de la malla es de un triángulo, y de uno solo.
func ponerTriangulo(dst, src *image.NRGBA, t *[3]vertice, tira image.Rectangle) {
	a, b, c := &t[0], &t[1], &t[2]
	pa, pb, pc := enFinos(a.x, a.y), enFinos(b.x, b.y), enFinos(c.x, c.y)
	area := (pb.x-pa.x)*(pc.y-pa.y) - (pb.y-pa.y)*(pc.x-pa.x)
	if area == 0 {
		return
	}
	if area < 0 {
		b, c, pb, pc = c, b, pc, pb
	}
	det := (b.x-a.x)*(c.y-a.y) - (b.y-a.y)*(c.x-a.x)
	if !(det > 0) {
		return
	}
	x0, x1 := int(math.Floor(max(0, min(a.x, b.x, c.x)-1))), int(math.Ceil(min(float64(tira.Max.X), max(a.x, b.x, c.x)+1)))
	y0, y1 := max(tira.Min.Y, int(math.Floor(max(0, min(a.y, b.y, c.y)-1)))), min(tira.Max.Y, int(math.Ceil(min(float64(tira.Max.Y), max(a.y, b.y, c.y)+1))))
	// Lo que corre la foto por cada píxel que se pinta es igual en todo el triángulo.
	por := func(k1, k2, k3 float64) (dx, dy float64) {
		return ((k2-k1)*(c.y-a.y) - (k3-k1)*(b.y-a.y)) / det, ((k3-k1)*(b.x-a.x) - (k2-k1)*(c.x-a.x)) / det
	}
	ux, uy := por(a.u, b.u, c.u)
	vx, vy := por(a.v, b.v, c.v)
	lx, ly := por(a.lado, b.lado, c.lado)
	ex, ey := por(a.encima, b.encima, c.encima)
	nx, ny := tomasDe(math.Hypot(ux, vx)), tomasDe(math.Hypot(uy, vy))
	w, h := float64(src.Rect.Dx()), float64(src.Rect.Dy())
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := punto64{int64(x)*finos + finos/2, int64(y)*finos + finos/2}
			if !lado(pa, pb, p) || !lado(pb, pc, p) || !lado(pc, pa, p) {
				continue
			}
			px, py := float64(x)+0.5-a.x, float64(y)+0.5-a.y
			tapa := clamp01(min(a.lado+lx*px+ly*py, a.encima+ex*px+ey*py) + 0.5)
			if tapa <= 0 {
				continue
			}
			var s promedio
			for k := range nx * ny {
				dx, dy := px+(float64(k%nx)+0.5)/float64(nx)-0.5, py+(float64(k/nx)+0.5)/float64(ny)-0.5
				s.con(src, deformar.Punto{enElBorde(a.u+ux*dx+uy*dy, w), enElBorde(a.v+vx*dx+vy*dy, h)}, fueraNada)
			}
			var suyo [4]uint8
			s.en(suyo[:], nx*ny)
			encima(dst.Pix[dst.PixOffset(x, y):][:4], suyo, tapa)
		}
	}
}

// enElBorde deja entero el último píxel de la foto, también en la mitad de fuera: lo que se acaba poco a
// poco es la malla.
func enElBorde(v, largo float64) float64 {
	if v >= -0.5 && v <= largo+0.5 {
		return min(largo-0.5, max(0.5, v))
	}
	return v
}

// encima pone un color que tapa `tapa` sobre el que hay.
func encima(out []uint8, c [4]uint8, tapa float64) {
	if tapa >= 1 {
		copy(out, c[:])
		return
	}
	a, hay := float64(c[3])/255*tapa, float64(out[3])/255
	queda := a + hay*(1-a)
	if queda <= 0 {
		return
	}
	for i := range 3 {
		out[i] = uint8(math.Floor((float64(c[i])*a+float64(out[i])*hay*(1-a))/queda + 0.5))
	}
	out[3] = uint8(math.Floor(255*queda + 0.5))
}

// ── Las proyecciones ────────────────────────────────────────────────────────

// proyectada pinta en `img` una capa de [domain.PasoProyeccion]: la lleva a su vista, le da sus pasos
// como si fuera una foto, y devuelve a su sitio solo lo que ha cambiado.
func (q *pintor) proyectada(img *image.NRGBA, p domain.Paso) {
	z, vale := q.planoDe(p)
	if !vale || len(p.Pasos) == 0 {
		return
	}
	antes, soltar := q.lienzos.nuevo(z.rect())
	defer soltar()
	z.deFrente(img, antes)
	despues, soltarla := q.lienzos.copia(antes, antes.Rect)
	defer soltarla()
	q.deVista(&vista{z, antes}, despues, p.Pasos)
	if q.parar() != nil {
		return
	}
	cambia := loCambiado(antes, despues)
	if cambia == nil {
		return
	}
	w, h := float64(q.w), float64(q.h)
	fw, fh := float64(z.ancho), float64(z.alto)
	conTomas(img.Rect, 0, func(x, y float64) (float64, float64, bool) {
		en, hay := z.AlPlano(deformar.Punto{x / w, y / h})
		return en[0] * fw, en[1] * fh, hay
	}, func(x, y int, tomas []deformar.Punto) {
		k := 0.0
		for _, t := range tomas {
			k += entreGrises(cambia, t[0]-0.5, t[1]-0.5)
		}
		if k = k / 255 / float64(len(tomas)); k <= 0 {
			return
		}
		var s promedio
		for _, t := range tomas {
			t[0], t[1] = enElBorde(t[0], fw), enElBorde(t[1], fh)
			s.con(despues, t, fueraNada)
		}
		var suyo [4]uint8
		s.en(suyo[:], len(tomas))
		cambiarPor(img.Pix[img.PixOffset(x, y):][:4], suyo, k)
	})
}

// cambiarPor va de un color a otro, también en lo que tapan.
func cambiarPor(out []uint8, c [4]uint8, k float64) {
	a, b := float64(out[3])*(1-k), float64(c[3])*k
	if a+b <= 0 {
		clear(out)
		return
	}
	for i := range 3 {
		out[i] = uint8(math.Floor((float64(out[i])*a+float64(c[i])*b)/(a+b) + 0.5))
	}
	out[3] = uint8(min(255, math.Floor(a+b+0.5)))
}

// planoEn es el de una proyección, a la medida del marco que se está pintando.
type planoEn struct {
	deformar.Plano
	ancho, alto int
}

// vista es la foto de una proyección, sin nada hecho.
type vista struct {
	*planoEn
	foto *image.NRGBA
}

func (z *planoEn) rect() image.Rectangle { return image.Rect(0, 0, z.ancho, z.alto) }

// planoEnMarco es el de un paso, en un marco que mide `marco` y se pinta con `ancho` píxeles de ancho.
func planoEnMarco(p domain.Paso, marco image.Point, ancho int) (*planoEn, bool) {
	z, vale := deformar.PlanoDe(p, marco)
	k := float64(ancho) / float64(marco.X)
	return &planoEn{z, max(1, int(math.Round(float64(z.Ancho)*k))), max(1, int(math.Round(float64(z.Alto)*k)))}, vale
}

func (q *pintor) planoDe(p domain.Paso) (*planoEn, bool) {
	return planoEnMarco(p, image.Pt(q.t.w, q.t.h), q.w)
}

// marco es el de su vista, como si fuera el de una foto.
func (z *planoEn) marco() transformacion {
	return transformacionDe(z.Ancho, z.Alto, domain.Receta{}).enTamanyo(z.ancho)
}

// deFrente deja en `dst` lo que se ve del marco.
func (z *planoEn) deFrente(marco, dst *image.NRGBA) {
	w, h := float64(marco.Rect.Dx()), float64(marco.Rect.Dy())
	fuera, da := fueraNada, 0.0
	if z.Redonda() {
		fuera, da = fueraRepite, w
	}
	conTomas(dst.Rect, da, func(x, y float64) (float64, float64, bool) {
		en, hay := z.AlMarco(deformar.Punto{x / float64(z.ancho), y / float64(z.alto)})
		return en[0] * w, en[1] * h, hay
	}, func(x, y int, tomas []deformar.Punto) {
		var s promedio
		for _, t := range tomas {
			if z.Redonda() {
				t[1] = enElPolo(t[1], h)
			}
			s.con(marco, t, fuera)
		}
		s.en(dst.Pix[dst.PixOffset(x, y):][:4], len(tomas))
	})
}

// DeFrente es lo que se edita en una capa de proyección: la vista que enseña de `debajo`, que es todo lo
// que tiene por debajo con la geometría de `r`, y lo que mide entera. Con `lado`, no más larga que eso.
func DeFrente(debajo *image.NRGBA, r domain.Receta, p domain.Paso, origen image.Point, lado int) (img *image.NRGBA, mide image.Point, vale bool) {
	t := transformacionDe(origen.X, origen.Y, r)
	z, vale := planoEnMarco(p, image.Pt(t.w, t.h), debajo.Rect.Dx())
	if !vale {
		return nil, mide, false
	}
	if largo := max(z.ancho, z.alto); lado > 0 && largo > lado {
		k := float64(lado) / float64(largo)
		z.ancho, z.alto = max(1, int(math.Round(float64(z.ancho)*k))), max(1, int(math.Round(float64(z.alto)*k)))
	}
	img = image.NewNRGBA(z.rect())
	z.deFrente(debajo, img)
	return img, image.Pt(z.Ancho, z.Alto), true
}

// deVista le da a `m`, que es una copia de una vista, unos pasos.
func (q *pintor) deVista(z *vista, m *image.NRGBA, pasos []domain.Paso) {
	suyo := pintorDeFoto(q.parar, q.lienzos, q.otras, z.marco(), m.Rect)
	suyo.vista = z
	tallerDe(suyo, m, false).dar(pasos)
	suyo.soltarHojas()
	if (domain.Receta{Pasos: pasos}).MiraOriginal() {
		foto, soltar := q.lienzos.copia(m, m.Rect)
		defer soltar()
		suyo.foto = foto
	}
	suyo.lista(m, pasos, false)
}

// loCambiado es dónde no son iguales dos imágenes, con un píxel más alrededor; nil si no cambia nada.
func loCambiado(a, b *image.NRGBA) *image.Alpha {
	r := a.Rect
	toca, m := image.NewAlpha(r), image.NewAlpha(r)
	alguno := make([]bool, r.Dy())
	porFilas(r.Dy(), func(y int) {
		for x := range r.Dx() {
			o := y*a.Stride + 4*x
			if [4]uint8(a.Pix[o:o+4]) != [4]uint8(b.Pix[o:o+4]) {
				toca.Pix[y*toca.Stride+x], alguno[y] = 255, true
			}
		}
	})
	hay := false
	for _, si := range alguno {
		hay = hay || si
	}
	if !hay {
		return nil
	}
	porFilas(r.Dy(), func(y int) {
		for x := range r.Dx() {
			v := uint8(0)
			for j := max(0, y-1); j <= min(r.Dy()-1, y+1); j++ {
				for i := max(0, x-1); i <= min(r.Dx()-1, x+1); i++ {
					v |= toca.Pix[j*toca.Stride+i]
				}
			}
			m.Pix[y*m.Stride+x] = v
		}
	})
	return m
}

// entreGrises lee una máscara entre píxeles, de 0 a 255; fuera de ella no hay nada.
func entreGrises(m *image.Alpha, x, y float64) float64 {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	if !(x > -1 && y > -1 && x < float64(w) && y < float64(h)) {
		return 0
	}
	fx, fy := math.Floor(x), math.Floor(y)
	x0, y0 := int(fx), int(fy)
	en := func(i, j int) float64 {
		if i < 0 || j < 0 || i >= w || j >= h {
			return 0
		}
		return float64(m.Pix[j*m.Stride+i])
	}
	fx, fy = x-fx, y-fy
	return (en(x0, y0)*(1-fx)+en(x0+1, y0)*fx)*(1-fy) + (en(x0, y0+1)*(1-fx)+en(x0+1, y0+1)*fx)*fy
}
