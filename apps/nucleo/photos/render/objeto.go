// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"

	xdraw "golang.org/x/image/draw"
)

// # Recortar lo que hay en una foto
//
// Sin ningún modelo entrenado: se parte de lo que seguro que es y de lo que seguro que no, se
// aprende de qué colores es cada cosa y se decide el resto juntando el color con el de al lado,
// sin cruzar los bordes (la idea de GrabCut, con el filtro guiado en vez de un corte de grafo).
// Acierta cuando algo se distingue de su fondo por el color; con un perro marrón en la hojarasca,
// no, y para eso están el pincel y el lazo.

const (
	ladoDeObjeto = 320
	// colores son los grupos con los que se describe cada lado, y vueltas, las veces que se vuelve
	// a aprender con lo que ha salido.
	colores = 5
	vueltas = 3
)

// Sujeto es lo que más se separa de los bordes de la foto.
func Sujeto(foto *image.NRGBA) *image.Alpha {
	chica := aLado(foto, ladoDeObjeto)
	destaca := loQueDestaca(chica)
	corte := umbralDeOtsu(destaca.v)
	return recortada(foto, chica, func(i int) (float64, bool) {
		s := float64(destaca.v[i]) - corte
		if s < 0 {
			return 2 * s / corte, false
		}
		return 2 * s / (1 - corte), true
	})
}

// Objeto es lo que hay dentro de una caja de la foto, en sus píxeles: todo lo de fuera es fondo.
func Objeto(foto *image.NRGBA, caja image.Rectangle) *image.Alpha {
	chica := aLado(foto, ladoDeObjeto)
	kx, ky := float64(chica.Rect.Dx())/float64(foto.Rect.Dx()), float64(chica.Rect.Dy())/float64(foto.Rect.Dy())
	c := [4]float64{float64(caja.Min.X) * kx, float64(caja.Min.Y) * ky, float64(caja.Max.X) * kx, float64(caja.Max.Y) * ky}
	w := chica.Rect.Dx()
	return recortada(foto, chica, func(i int) (float64, bool) {
		x, y := float64(i%w)+0.5, float64(i/w)+0.5
		if x < c[0] || x > c[2] || y < c[1] || y > c[3] {
			return math.Inf(-1), false
		}
		// Lo del medio de la caja es más probable que lo de sus esquinas.
		u, v := (2*x-c[0]-c[2])/(c[2]-c[0]), (2*y-c[1]-c[3])/(c[3]-c[1])
		return 1.5 - 1.25*(u*u+v*v)*(u*u+v*v), true
	})
}

func aLado(foto *image.NRGBA, lado int) *image.NRGBA {
	w, h := foto.Rect.Dx(), foto.Rect.Dy()
	k := float64(lado) / float64(max(w, h))
	if k >= 1 {
		return foto
	}
	chica := image.NewNRGBA(image.Rect(0, 0, max(1, int(math.Round(float64(w)*k))), max(1, int(math.Round(float64(h)*k)))))
	xdraw.ApproxBiLinear.Scale(chica, chica.Rect, foto, foto.Rect, xdraw.Src, nil)
	return chica
}

// recortada decide qué píxeles de `chica` son, y lleva el resultado al tamaño de la foto. `antes`
// dice de cada uno lo que se sospecha sin mirar los colores, a favor (más de cero) o en contra, y
// si para empezar se da por bueno; con menos infinito no es, digan lo que digan.
func recortada(foto, chica *image.NRGBA, antes func(i int) (float64, bool)) *image.Alpha {
	w, h := chica.Rect.Dx(), chica.Rect.Dy()
	es := planoDe(chica.Rect, ladoDeObjeto)
	previo := make([]float64, w*h)
	for i := range previo {
		var hay bool
		if previo[i], hay = antes(i); hay {
			es.v[i] = 1
		}
	}
	color := make([]rgb, w*h)
	for i := range color {
		p := chica.Pix[chica.PixOffset(i%w, i/w):]
		color[i] = aLab(rgb{float64(p[0]) / 255, float64(p[1]) / 255, float64(p[2]) / 255})
		// La luz pesa menos que el color: una sombra no parte en dos lo que hay.
		color[i][0] *= 0.6
		color[i][1], color[i][2] = color[i][1]*2, color[i][2]*2
	}
	radio := 0.03 * float64(max(w, h))
	for range vueltas {
		si, no := aprender(color, es.v, false), aprender(color, es.v, true)
		if si == nil || no == nil {
			break
		}
		dice := es.como()
		porFilas(h, func(y int) {
			for i := y * w; i < (y+1)*w; i++ {
				dice.v[i] = float32(min(6, max(-6, no.lejos(color[i])-si.lejos(color[i]))) + previo[i])
			}
		})
		// Lo que dice el color, corregido por lo que dicen los de al lado que se le parecen.
		for i, v := range dice.v {
			es.v[i] = float32(sigmoide(float64(v)))
		}
		for range 3 {
			vecinos := guiado(es, chica, radio)
			nuevo := es.como()
			porFilas(h, func(y int) {
				for x := range w {
					i := y*w + x
					nuevo.v[i] = float32(sigmoide(0.6*float64(dice.v[i]) + 5*(2*vecinos(nil, x, y)-1)))
				}
			})
			es = nuevo
		}
	}
	es = soloLoGrande(es)
	grande := es
	if foto != chica {
		// La máscara pequeña, pegada a los bordes de la grande.
		m := planoDe(foto.Rect, ladoMascara)
		kx, ky := float64(w)/float64(foto.Rect.Dx()), float64(h)/float64(foto.Rect.Dy())
		m.llenar(func(i, j int) float64 { x, y := m.centro(i, j); return es.en(x*kx, y*ky) })
		pegada := guiado(m, foto, 0.006*float64(max(foto.Rect.Dx(), foto.Rect.Dy())))
		grande = &plano{w: foto.Rect.Dx(), h: foto.Rect.Dy(), v: make([]float32, foto.Rect.Dx()*foto.Rect.Dy()), caja: foto.Rect}
		grande.llenar(func(i, j int) float64 { return pegada(nil, i, j) })
	}
	sale := image.NewAlpha(foto.Rect)
	for i, a := range grande.v {
		sale.Pix[i] = a8(clamp01(float64(a)))
	}
	return sale
}

func sigmoide(v float64) float64 { return 1 / (1 + math.Exp(-v)) }

// deColor es un grupo de colores parecidos: su centro, lo que se separan de él los suyos y lo que pesan.
type deColor struct {
	c, ancho rgb
	peso     float64
}

// paleta son los grupos de color de un lado.
type paleta []deColor

// aprender describe los colores de lo que es (o, del revés, de lo que no); nil si no hay de dónde.
func aprender(color []rgb, es []float32, delReves bool) paleta {
	cuanto := func(i int) float64 {
		if delReves {
			return 1 - float64(es[i])
		}
		return float64(es[i])
	}
	total := 0.0
	var media rgb
	for i, c := range color {
		a := cuanto(i)
		total += a
		for j := range media {
			media[j] += a * c[j]
		}
	}
	if total < 8 {
		return nil
	}
	for j := range media {
		media[j] /= total
	}
	p := separados(color, cuanto, media)
	for range 6 {
		p.repartir(color, cuanto, total)
	}
	return p
}

// alCuadrado es lo que hay de un color a otro.
func alCuadrado(a, b rgb) float64 {
	return (a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2])
}

// separados son los centros de los que se parte: los más alejados entre sí, y siempre los mismos,
// que sin azar dos veces da lo mismo.
func separados(color []rgb, cuanto func(int) float64, media rgb) paleta {
	p := make(paleta, 0, colores)
	cerca := make([]float64, len(color))
	primero, mas := 0, -1.0
	for i, c := range color {
		cerca[i] = math.Inf(1)
		if d := cuanto(i) * alCuadrado(c, media); d > mas {
			primero, mas = i, d
		}
	}
	for len(p) < colores {
		c := color[primero]
		p = append(p, deColor{c: c})
		mas = -1
		for i := range color {
			cerca[i] = min(cerca[i], alCuadrado(color[i], c))
			if d := cerca[i] * cuanto(i); d > mas {
				primero, mas = i, d
			}
		}
	}
	return p
}

// repartir da cada color al grupo más cercano y lo rehace con los que le tocan.
func (p paleta) repartir(color []rgb, cuanto func(int) float64, total float64) {
	suma, cuadrado := make([]rgb, len(p)), make([]rgb, len(p))
	peso := make([]float64, len(p))
	for i, c := range color {
		a := cuanto(i)
		if a < 0.01 {
			continue
		}
		k, d := 0, math.Inf(1)
		for j := range p {
			if e := alCuadrado(c, p[j].c); e < d {
				k, d = j, e
			}
		}
		peso[k] += a
		for j := range c {
			suma[k][j] += a * c[j]
			cuadrado[k][j] += a * c[j] * c[j]
		}
	}
	for k := range p {
		p[k].peso = 0
		if peso[k] < 1e-6 {
			continue
		}
		p[k].peso = peso[k] / total
		for j := range p[k].c {
			p[k].c[j] = suma[k][j] / peso[k]
			p[k].ancho[j] = max(4e-4, cuadrado[k][j]/peso[k]-p[k].c[j]*p[k].c[j])
		}
	}
}

// lejos es cuánto cuesta creer que un color sea de estos: menos el logaritmo de su probabilidad.
func (p paleta) lejos(c rgb) float64 {
	suma := 1e-9
	for _, g := range p {
		if g.peso <= 0 {
			continue
		}
		e := 0.0
		for j := range c {
			e += (c[j] - g.c[j]) * (c[j] - g.c[j]) / g.ancho[j]
		}
		suma += g.peso * math.Exp(-e/2) / math.Sqrt(g.ancho[0]*g.ancho[1]*g.ancho[2])
	}
	return -math.Log(suma)
}

// loQueDestaca es cuánto hay que cambiar de color para llegar a cada píxel desde el borde de la
// foto (Zhang y otros, «Minimum Barrier Salient Object Detection at 80 FPS»), más en el centro. El
// de abajo no cuenta: a quien sale de medio cuerpo lo corta la foto por ahí.
func loQueDestaca(foto *image.NRGBA) *plano {
	w, h := foto.Rect.Dx(), foto.Rect.Dy()
	p := planoDe(foto.Rect, ladoDeObjeto)
	for canal := range 3 {
		color := make([]float64, w*h)
		for i := range color {
			q := foto.Pix[foto.PixOffset(i%w, i/w):]
			color[i] = aLab(rgb{float64(q[0]) / 255, float64(q[1]) / 255, float64(q[2]) / 255})[canal]
		}
		peso := 1.0
		if canal > 0 {
			peso = 2.5 // en Lab, los colores ocupan un trozo pequeño de su eje
		}
		for i, b := range barreras(color, w, h) {
			p.v[i] += float32(peso * b)
		}
	}
	mayor := float32(1e-6)
	for i, v := range p.v {
		x, y := (float64(i%w)+0.5)/float64(w)-0.5, (float64(i/w)+0.5)/float64(h)-0.5
		p.v[i] = v * float32(math.Exp(-2.5*(x*x+y*y)))
		mayor = max(mayor, p.v[i])
	}
	for i := range p.v {
		p.v[i] /= mayor
	}
	return p
}

// barreras es, de cada píxel, lo menos que varía un color por el camino que lo une al borde: se
// barre de ida y de vuelta, y con tres veces basta.
func barreras(color []float64, w, h int) []float64 {
	alto, bajo, barrera := slices.Clone(color), slices.Clone(color), make([]float64, w*h)
	for i := range barrera {
		if x, y := i%w, i/w; x > 0 && y > 0 && x < w-1 {
			barrera[i] = math.Inf(1)
		}
	}
	prueba := func(i, j int) {
		if math.IsInf(barrera[j], 1) {
			return
		}
		a, b := max(alto[j], color[i]), min(bajo[j], color[i])
		if a-b < barrera[i] {
			barrera[i], alto[i], bajo[i] = a-b, a, b
		}
	}
	for range 3 {
		for i := range color {
			if x, y := i%w, i/w; x > 0 && y > 0 {
				prueba(i, i-1)
				prueba(i, i-w)
			}
		}
		for i := len(color) - 1; i >= 0; i-- {
			if i%w == w-1 {
				continue
			}
			prueba(i, i+1)
			if i/w < h-1 {
				prueba(i, i+w)
			}
		}
	}
	return barrera
}

// umbralDeOtsu es el que mejor separa en dos unos valores de 0 a 1.
func umbralDeOtsu(v []float32) float64 {
	var cuantos [256]float64
	total := 0.0
	for _, x := range v {
		k := int(a8(float64(x)))
		cuantos[k]++
		total += float64(k)
	}
	n, suma, mejor, corte := 0.0, 0.0, -1.0, 0
	for k := range cuantos {
		c := cuantos[k]
		n += c
		suma += float64(k) * c
		resto := float64(len(v)) - n
		if n == 0 || resto == 0 {
			continue
		}
		d := suma/n - (total-suma)/resto
		if e := n * resto * d * d; e > mejor {
			mejor, corte = e, k
		}
	}
	return (float64(corte) + 0.5) / 255
}

// soloLoGrande quita las motas y tapa los agujeros: deja los trozos de una vigésima parte del
// mayor en adelante.
func soloLoGrande(p *plano) *plano {
	sale := p.como()
	copy(sale.v, p.v)
	for _, hueco := range []bool{false, true} {
		trozo, mide := trozos(sale, hueco)
		mayor := 0
		for _, n := range mide {
			mayor = max(mayor, n)
		}
		for i, t := range trozo {
			if t != 0 && 20*mide[t-1] < mayor {
				sale.v[i] = 0
				if hueco {
					sale.v[i] = 1
				}
			}
		}
	}
	return sale
}

// trozos numera desde uno los que están sueltos entre lo que es, o entre sus huecos, y dice lo que
// mide cada uno.
func trozos(p *plano, hueco bool) (trozo []int32, mide []int) {
	trozo = make([]int32, len(p.v))
	suyo := func(i int) bool { return trozo[i] == 0 && (p.v[i] >= 0.5) != hueco }
	for i := range p.v {
		if !suyo(i) {
			continue
		}
		mide = append(mide, 0)
		este := int32(len(mide)) //nolint:gosec // hay menos trozos que píxeles
		trozo[i] = este
		for cola := []int{i}; len(cola) > 0; {
			k := cola[len(cola)-1]
			cola = cola[:len(cola)-1]
			mide[este-1]++
			for _, v := range vecinosDe(k, p.w, len(p.v)) {
				if v >= 0 && suyo(v) {
					trozo[v] = este
					cola = append(cola, v)
				}
			}
		}
	}
	return trozo, mide
}

func vecinosDe(k, w, n int) [4]int {
	v := [4]int{-1, -1, k - w, k + w}
	if k%w > 0 {
		v[0] = k - 1
	}
	if k%w < w-1 {
		v[1] = k + 1
	}
	if v[3] >= n {
		v[3] = -1
	}
	return v
}
