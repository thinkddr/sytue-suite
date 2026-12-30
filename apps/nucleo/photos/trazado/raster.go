// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"cmp"
	"image"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Cuánto tapa
//
// Cada fila se mira en dieciséis líneas, y en cada una se sabe exactamente de qué x a qué x hay relleno,
// línea o las dos cosas. Así, una línea hecha de muchos trozos que se pisan no se nota en sus bordes: un
// punto está dentro o fuera, y lo que se suma es lo que mide lo de dentro.

const lineasPorFila = 16

// Las tres clases de contorno.
const (
	esRelleno = iota
	esLinea   // la que va por el centro
	esBorde   // la de dentro o la de fuera, que va el doble de gorda y se recorta con el relleno
	clases
)

// lado es un trozo recto de un contorno, siempre hacia abajo; `sube` dice que iba al revés.
type lado struct {
	x, y, fin float64 // empieza en (x, y) y acaba en la altura `fin`
	por       float64 // lo que avanza x en cada unidad de y
	vale      int32
	clase     uint8
}

// Dibujo es una forma lista para pintarla: los contornos de su relleno y de su línea.
type Dibujo struct {
	lados []lado
	// parImpar dice que lo que se cruza un número par de veces es un agujero, y no solo lo que va al revés.
	parImpar bool
	// recorta es de qué lado del relleno se queda la línea del borde.
	recorta int
}

func (d *Dibujo) poner(clase uint8, p []Punto) {
	for i, a := range p {
		b := p[(i+1)%len(p)]
		vale := int32(1)
		if a[1] > b[1] {
			a, b, vale = b, a, -1
		}
		if b[1]-a[1] < 1e-9 {
			continue
		}
		d.lados = append(d.lados, lado{a[0], a[1], b[1], (b[0] - a[0]) / (b[1] - a[1]), vale, clase})
	}
}

// trozo pone uno de una línea, que siempre suma: da igual hacia dónde se haya dibujado.
func (d *Dibujo) trozo(clase uint8, p ...Punto) {
	area := 0.0
	for i, a := range p {
		b := p[(i+1)%len(p)]
		area += a[0]*b[1] - a[1]*b[0]
	}
	if area < 0 {
		slices.Reverse(p)
	}
	d.poner(clase, p)
}

// Caja es lo que ocupa, en píxeles enteros.
func (d *Dibujo) Caja() image.Rectangle {
	if len(d.lados) == 0 {
		return image.Rectangle{}
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := range d.lados {
		l := &d.lados[i]
		otra := l.x + (l.fin-l.y)*l.por
		x0, x1 = min(x0, l.x, otra), max(x1, l.x, otra)
		y0, y1 = min(y0, l.y), max(y1, l.fin)
	}
	const tope = 1 << 30
	entero := func(v float64) int { return int(max(-tope, min(tope, v))) }
	return image.Rect(entero(math.Floor(x0)), entero(math.Floor(y0)), entero(math.Ceil(x1)), entero(math.Ceil(y1)))
}

// Fila es lo que tapan, en cada píxel de una fila, el relleno, la línea, y las dos a la vez.
type Fila struct{ Relleno, Linea, Ambos []float32 }

// cuenta suma lo que mide cada tramo de una fila.
type cuenta struct {
	parte, lleno []float32 // lleno se acumula: +1 donde empieza un tramo de píxeles enteros y -1 donde acaba
}

func (c *cuenta) tramo(a, b float64) {
	i, j := int(a), int(b)
	if i == j {
		c.parte[i] += float32(b - a)
		return
	}
	c.parte[i] += float32(float64(i+1) - a)
	c.parte[j] += float32(b - float64(j))
	c.lleno[i+1]++
	c.lleno[j]--
}

func (c *cuenta) cerrar(en []float32) {
	var va float32
	for i := range en {
		va += c.lleno[i]
		en[i] = min(1, (c.parte[i]+va)/lineasPorFila)
	}
	clear(c.parte)
	clear(c.lleno)
}

// cruce es por dónde pasa un lado de los que hay en una línea.
type cruce struct {
	x float64
	*lado
}

// Pintor va dando las filas de un trozo del dibujo, de arriba abajo.
type Pintor struct {
	d      *Dibujo
	x0, w  int
	espera []*lado // por dónde empiezan, de arriba abajo
	vivos  []cruce
	filas  [3]cuenta
	sale   Fila
}

// Pintor prepara las filas de `trozo`. Cada gorutina, el suyo.
func (d *Dibujo) Pintor(trozo image.Rectangle) *Pintor {
	p := &Pintor{d: d, x0: trozo.Min.X, w: trozo.Dx()}
	for i := range d.lados {
		if l := &d.lados[i]; l.fin > float64(trozo.Min.Y) && l.y < float64(trozo.Max.Y) {
			p.espera = append(p.espera, l)
		}
	}
	slices.SortFunc(p.espera, func(a, b *lado) int { return cmp.Compare(a.y, b.y) })
	for i := range p.filas {
		p.filas[i] = cuenta{make([]float32, p.w+2), make([]float32, p.w+2)}
	}
	p.sale = Fila{make([]float32, p.w), make([]float32, p.w), make([]float32, p.w)}
	return p
}

// Fila es la de esa altura; hay que pedirlas hacia abajo. Sin nada, falso. Lo que devuelve vale hasta la
// siguiente.
func (p *Pintor) Fila(y int) (Fila, bool) {
	hay := false
	for i := range lineasPorFila {
		en := float64(y) + (float64(i)+0.5)/lineasPorFila
		n := 0
		for _, v := range p.vivos {
			if v.fin > en {
				p.vivos[n] = v
				n++
			}
		}
		p.vivos = p.vivos[:n]
		for len(p.espera) > 0 && p.espera[0].y <= en {
			if p.espera[0].fin > en {
				p.vivos = append(p.vivos, cruce{lado: p.espera[0]})
			}
			p.espera = p.espera[1:]
		}
		if len(p.vivos) == 0 {
			continue
		}
		hay = true
		for j := range p.vivos {
			v := &p.vivos[j]
			v.x = v.lado.x + (en-v.y)*v.por
		}
		// Casi están en orden: los de la línea de antes, un poco movidos.
		for j := 1; j < len(p.vivos); j++ {
			for k := j; k > 0 && p.vivos[k].x < p.vivos[k-1].x; k-- {
				p.vivos[k], p.vivos[k-1] = p.vivos[k-1], p.vivos[k]
			}
		}
		p.linea()
	}
	if !hay {
		return Fila{}, false
	}
	p.filas[0].cerrar(p.sale.Relleno)
	p.filas[1].cerrar(p.sale.Linea)
	p.filas[2].cerrar(p.sale.Ambos)
	return p.sale, true
}

// linea reparte una entre lo que hay a cada lado de cada cruce.
func (p *Pintor) linea() {
	var van [clases]int32
	tope := float64(p.w)
	for i := range len(p.vivos) - 1 {
		v := &p.vivos[i]
		van[v.clase] += v.vale
		a, b := max(0, v.x-float64(p.x0)), min(tope, p.vivos[i+1].x-float64(p.x0))
		if a >= b {
			continue
		}
		dentro := van[esRelleno] != 0
		if p.d.parImpar {
			dentro = van[esRelleno]&1 != 0
		}
		linea := van[esLinea] != 0 || van[esBorde] != 0 && dentro == (p.d.recorta == model.LadoDentro)
		if dentro {
			p.filas[0].tramo(a, b)
		}
		if linea {
			p.filas[1].tramo(a, b)
		}
		if dentro && linea {
			p.filas[2].tramo(a, b)
		}
	}
}
