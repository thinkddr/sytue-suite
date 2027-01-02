// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Mezclar pintura
//
// La brocha lleva encima lo que va cogiendo y lo deja por donde pasa. Va toque a toque: lo que coge
// en uno depende de lo que dejó antes, así que no se puede hacer por zonas.
//
// Por eso trabaja en un plano suyo, más pequeño, con los colores ya multiplicados por lo que tapan:
// posar la punta es una suma. Al acabar, lo que ha dejado cae de una vez sobre lo pintado, con su
// opacidad.

const (
	// maxLadoDeMezcla es el del plano, y maxRadioDeMezcla, el de la brocha en él: lo que se mezcla no
	// tiene detalle, y una brocha gorda costaría segundos.
	maxLadoDeMezcla  = 1536
	maxRadioDeMezcla = 96.0
	// atrasDeMezcla es lo lejos que tiene que quedar un toque para que se vuelva a coger lo que dejó,
	// en veces su tamaño: la esquina de una cuadrada llega más allá de su radio.
	atrasDeMezcla = 1.5
	// pesoDeMezcla es lo que cuesta un píxel al lado de los de un pincel.
	pesoDeMezcla = 3
)

// gota es un color por lo que tapa, y lo que tapa.
type gota [4]float32

// hacia es ir de una a otra.
func (c gota) hacia(b gota, t float32) gota {
	for j := range c {
		c[j] += (b[j] - c[j]) * t
	}
	return c
}

// pigmentos es la misma con sus colores como los mezclan los pintores.
func (c gota) pigmentos(si bool) gota {
	if !si || c[3] <= 0 {
		return c
	}
	a := c[3]
	c[0], c[1], c[2] = aPigmentos(c[0]/a, c[1]/a, c[2]/a)
	return gota{c[0] * a, c[1] * a, c[2] * a, a}
}

// color es el suyo, sin contar lo que tapa. `ryb` es que está como lo mezclan los pintores.
func (c gota) color(ryb bool) rgb {
	r, g, b := c[0]/c[3], c[1]/c[3], c[2]/c[3]
	if ryb {
		r, g, b = dePigmentos(r, g, b)
	}
	return rgb{float64(r), float64(g), float64(b)}
}

func gotaDe(q []uint8) gota {
	a := float32(q[3]) / 255
	return gota{float32(q[0]) / 255 * a, float32(q[1]) / 255 * a, float32(q[2]) / 255 * a, a}
}

// tela es el plano en el que mezcla una brocha.
type tela struct {
	image.Rectangle
	hay   []gota    // lo que se ve ahora
	antes []gota    // y lo que se veía antes de que la brocha llegara
	pasa  []float32 // cuánto de lo que se ve lo ha dejado ella
}

func (z *pintura) mezclar(t domain.Trazo, p domain.Punta, color rgb, op float64, k *capa, fija bool) {
	menor := planoDeMezcla(t, z.m)
	ristra := ristraDe(t, p, menor, 0, pasoMezcla)
	if ristra.caja.Empty() {
		return
	}
	ryb := t.Param("ryb", 0) != 0
	carga := gota{float32(color[0]), float32(color[1]), float32(color[2]), 1}
	switch t.Param("brocha", 0) {
	case 2:
		carga = gota{}
	case 3:
		carga = z.l.carga
	}
	var debajo *image.NRGBA
	if t.Param("debajo", 0) != 0 && z.debajo != nil {
		debajo = z.debajo()
	}
	era := reducidaA(z.l.NRGBA, debajo, z.m, menor, ristra.caja, ryb)
	l := &tela{Rectangle: ristra.caja, hay: era, antes: append([]gota(nil), era...), pasa: make([]float32, len(era))}
	carga = l.pasar(z.parar, t, golpeDe(p, ristra, menor), ristra, carga.pigmentos(ryb))
	if z.parar() != nil {
		return
	}
	z.l.carga = carga
	if a := carga[3]; a > 0 {
		c := carga.color(ryb)
		z.l.carga = gota{float32(c[0]) * a, float32(c[1]) * a, float32(c[2]) * a, a}
	}
	l.soloLoSuyo(reducidaA(z.l.NRGBA, debajo, z.m, menor, ristra.caja, ryb))
	l.caer(z.l.NRGBA, z.m, menor, k, op, fija, ryb)
}

func planoDeMezcla(t domain.Trazo, m medio) medio {
	return m.menor(min(m.lado, maxLadoDeMezcla, max(64, maxRadioDeMezcla/t.Radio)))
}

// reducidaA es un trozo de lo pintado en `grande`, sobre la foto si la hay, en un plano más pequeño:
// cada píxel es la media de los que caen en él.
func reducidaA(l, debajo *image.NRGBA, grande, m medio, caja image.Rectangle, ryb bool) []gota {
	sale := make([]gota, caja.Dx()*caja.Dy())
	porFilas(caja.Dy(), func(i int) {
		y0, y1 := trozoDe(caja.Min.Y+i, m.y0, m.fh, grande.y0, grande.fh, grande.h)
		for k := range caja.Dx() {
			x0, x1 := trozoDe(caja.Min.X+k, m.x0, m.fw, grande.x0, grande.fw, grande.w)
			var c gota
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					este := gotaDe(l.Pix[l.PixOffset(x, y):])
					if debajo != nil && este[3] < 1 {
						foto := gotaDe(debajo.Pix[debajo.PixOffset(x, y):])
						for j := range este {
							este[j] += foto[j] * (1 - este[3])
						}
					}
					for j := range c {
						c[j] += este[j]
					}
				}
			}
			n := float32((y1 - y0) * (x1 - x0))
			sale[i*caja.Dx()+k] = gota{c[0] / n, c[1] / n, c[2] / n, c[3] / n}.pigmentos(ryb)
		}
	})
	return sale
}

// trozoDe son los píxeles de un lado, de los `n` de uno grande, que caen en el `i` de uno más pequeño.
// De cada uno, dónde empieza la foto y lo que mide.
func trozoDe(i int, desde, mide, grande0, grande float64, n int) (a, b int) {
	en := func(i int) int { return int(math.Floor((float64(i)-desde)*grande/mide + grande0)) }
	a = min(n-1, max(0, en(i)))
	return a, min(n, max(a+1, en(i+1)))
}

// brocha es lo que lleva pegado en cada punto de su cuadrado, que mide 2r+1.
type brocha struct {
	r    int
	pega []gota
}

// pasar da todos los toques, y devuelve lo que la brocha lleva al acabar.
func (l *tela) pasar(parar parada, t domain.Trazo, g *golpe, ristra ristra, carga gota) gota {
	brochas := make([]brocha, copiasDe(t))
	r := 0
	for _, d := range ristra.toques {
		r = max(r, int(math.Ceil(d.r*math.Sqrt2))+1)
	}
	lado := 2*r + 1
	for i := range brochas {
		b := brocha{r: r, pega: make([]gota, lado*lado)}
		for k := range b.pega {
			b.pega[k] = carga
		}
		brochas[i] = b
	}
	// Lo que se guarda de un toque a otro, en potencias: así da igual cada cuánto se pose.
	coge := float32(1)
	if arrastra := t.Param("arrastra", 0.5); arrastra > 0 {
		coge = float32(1 - math.Pow(arrastra, 4*pasoMezcla))
	}
	atras := (int(atrasDeMezcla/pasoMezcla) + 1) * len(brochas)
	for i := range ristra.toques {
		if i&63 == 0 && parar() != nil {
			return carga
		}
		if k := i - atras; k >= 0 {
			l.alDia(ristra.toques[k].caja())
		}
		l.toque(g, i, &ristra.toques[i], brochas[i%len(brochas)], coge)
	}
	return brochas[0].media()
}

// alDia deja que se vuelva a coger lo que hay en un trozo. Hasta entonces se coge lo de antes de
// pasar: lo que la brocha acaba de dejar sigue debajo de ella, y se mezclaría consigo misma.
func (l *tela) alDia(caja image.Rectangle) {
	caja = caja.Intersect(l.Rectangle)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		o := (y-l.Min.Y)*l.Dx() + caja.Min.X - l.Min.X
		copy(l.antes[o:o+caja.Dx()], l.hay[o:])
	}
}

func (l *tela) toque(g *golpe, i int, d *toque, b brocha, coge float32) {
	deja := float32((1 - math.Pow(1-d.flujo, pasoMezcla/flujoDe)) * d.tope)
	lado := 2*b.r + 1
	x0, y0 := int(math.Floor(d.x))-b.r, int(math.Floor(d.y))-b.r
	caja := image.Rect(x0, y0, x0+lado, y0+lado).Intersect(l.Rectangle)
	ancho := caja.Dx()
	tapado := make([]float32, ancho*caja.Dy())
	porFilas(caja.Dy(), func(fila int) {
		y := caja.Min.Y + fila
		tapa := tapado[fila*ancho : (fila+1)*ancho]
		de, a := g.fila(i, d, y, caja.Min.X, caja.Max.X, tapa, nil)
		if de >= a {
			return
		}
		if g.papel != nil {
			g.papel.quitar(tapa[de:a], caja.Min.X+de, y)
		}
		o := (y-l.Min.Y)*l.Dx() + caja.Min.X - l.Min.X
		hay, antes, pasa := l.hay[o:o+ancho], l.antes[o:o+ancho], l.pasa[o:o+ancho]
		pega := b.pega[(y-y0)*lado+caja.Min.X-x0:][:ancho]
		for k := de; k < a; k++ {
			w := tapa[k]
			if w <= 0 {
				continue
			}
			// De donde no hay nada no se coge nada, y la brocha sigue como iba.
			c := pega[k].hacia(antes[k], coge*antes[k][3])
			pega[k] = c
			w *= deja
			tapa := w * c[3]
			q := &hay[k]
			for j := range q {
				q[j] += c[j]*w - q[j]*tapa
			}
			pasa[k] += (1 - pasa[k]) * tapa
		}
	})
}

// media es lo que lleva en conjunto, contando solo lo de dentro de la punta.
func (b brocha) media() (c gota) {
	n := float32(0)
	lado := 2*b.r + 1
	for i, p := range b.pega {
		if math.Hypot(float64(i%lado-b.r), float64(i/lado-b.r)) > float64(b.r)/2 {
			continue
		}
		for j := range c {
			c[j] += p[j]
		}
		n++
	}
	for j := range c {
		c[j] /= max(1, n)
	}
	return c
}

// soloLoSuyo deja en `hay` lo que ha puesto la brocha, sin lo que había.
func (l *tela) soloLoSuyo(era []gota) {
	for i := range l.hay {
		for j := range l.hay[i] {
			l.hay[i][j] = max(0, l.hay[i][j]-era[i][j]*(1-l.pasa[i]))
		}
		l.hay[i][3] = l.pasa[i]
	}
}

// caer lo pone sobre lo pintado, que es más grande.
func (l *tela) caer(img *image.NRGBA, grande, m medio, k *capa, op float64, fija, ryb bool) {
	kx, ky := m.fw/grande.fw, m.fh/grande.fh
	x0, y0 := grande.x0-m.x0/kx, grande.y0-m.y0/ky
	caja := image.Rect(
		int(float64(l.Min.X-1)/kx+x0), int(float64(l.Min.Y-1)/ky+y0), int(float64(l.Max.X+1)/kx+x0)+1, int(float64(l.Max.Y+1)/ky+y0)+1,
	).Intersect(img.Rect)
	liso := k.clase == pone && k.mezcla == nil && !fija
	porFilas(caja.Dy(), func(i int) {
		y := caja.Min.Y + i
		v := (float64(y)-y0+0.5)*ky - 0.5
		for x := caja.Min.X; x < caja.Max.X; x++ {
			c := l.en((float64(x)-x0+0.5)*kx-0.5, v)
			if c[3] < 1.0/1024 {
				continue
			}
			q := img.Pix[img.PixOffset(x, y):][:4:4]
			if ryb && k.mezcla == nil {
				c.juntar(q, float32(op), fija)
				continue
			}
			fundirEn(q, c.color(ryb), float64(c[3])*op, k, liso, fija)
		}
	})
}

// en es lo suyo entre cuatro de sus píxeles.
func (l *tela) en(u, v float64) (c gota) {
	x0, y0 := math.Floor(u), math.Floor(v)
	fx, fy := float32(u-x0), float32(v-y0)
	for i, peso := range [4]float32{(1 - fx) * (1 - fy), fx * (1 - fy), (1 - fx) * fy, fx * fy} {
		x, y := int(x0)+i&1-l.Min.X, int(y0)+i>>1-l.Min.Y
		if peso == 0 || x < 0 || y < 0 || x >= l.Dx() || y >= l.Dy() {
			continue
		}
		for j, q := range l.hay[y*l.Dx()+x] {
			c[j] += q * peso
		}
	}
	return c
}

// juntar lo pone sobre un píxel mezclándolo también con lo que queda de él, y no delante.
func (c gota) juntar(q []uint8, op float32, fija bool) {
	de := gotaDe(q)
	if fija {
		if de[3] <= 0 {
			return
		}
		de = gota{de[0] / de[3], de[1] / de[3], de[2] / de[3], 1}
	}
	de = de.pigmentos(true)
	for j := range de {
		de[j] = de[j]*(1-c[3]*op) + c[j]*op
	}
	va := de.color(true)
	q[0], q[1], q[2] = a8(va[0]), a8(va[1]), a8(va[2])
	if !fija {
		q[3] = a8(float64(de[3]))
	}
}

// aPigmentos y dePigmentos son la conversión de Sugita y Takahashi («RYB Color Compositing»): lo que
// hay de blanco y de negro va aparte, y se hace a la inversa sin perder nada.
func aPigmentos(r, g, b float32) (rojo, amarillo, azul float32) {
	blanco := min(r, g, b)
	negro := min(1-r, 1-g, 1-b)
	r, g, b = r-blanco, g-blanco, b-blanco
	igual := min(r, g)
	rojo, amarillo, azul = r-igual, (g+igual)/2, (b+g-igual)/2
	if n := max(rojo, amarillo, azul); n > 0 {
		k := max(r, g, b) / n
		rojo, amarillo, azul = rojo*k, amarillo*k, azul*k
	}
	return rojo + negro, amarillo + negro, azul + negro
}

func dePigmentos(rojo, amarillo, azul float32) (r, g, b float32) {
	negro := min(rojo, amarillo, azul)
	blanco := min(1-rojo, 1-amarillo, 1-azul)
	rojo, amarillo, azul = rojo-negro, amarillo-negro, azul-negro
	igual := min(amarillo, azul)
	r, g, b = rojo+amarillo-igual, amarillo+igual, 2*(azul-igual)
	if n := max(r, g, b); n > 0 {
		k := max(rojo, amarillo, azul) / n
		r, g, b = r*k, g*k, b*k
	}
	return r + blanco, g + blanco, b + blanco
}
