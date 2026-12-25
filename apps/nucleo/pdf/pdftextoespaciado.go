// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"slices"
)

// Lo que hay entre las letras, las palabras, los renglones y los párrafos de un texto, y lo anchas
// que van sus letras.
//
// Se mide en lo que se ve, porque cada programa lo escribe a su manera: con Tc, Tw y Tz, con los
// ajustes del TJ o colocando cada palabra. Lo que no se podría volver a medir —los párrafos de un
// solo renglón, los espacios de un texto justificado— se apunta en la marca del renglón.

// EspaciadoDeTexto es lo que se cambia de él. Lo que no se dice se queda como estaba.
type EspaciadoDeTexto struct {
	// Renglones es lo que baja cada renglón, en veces el cuerpo de la letra.
	Renglones float64 `json:"renglones,omitempty"`
	// Parrafos son los puntos de más que hay delante de cada párrafo.
	Parrafos *float64 `json:"entre_parrafos,omitempty"`
	// Letras y Palabras son los puntos de más detrás de cada letra y en cada espacio.
	Letras   *float64 `json:"entre_letras,omitempty"`
	Palabras *float64 `json:"entre_palabras,omitempty"`
	// AnchoDeLetra es lo ancha que va, en tanto por ciento.
	AnchoDeLetra float64 `json:"ancho_letra,omitempty"`
}

const (
	minRenglones, maxRenglones       = 0.5, 10
	maxEntreParrafos                 = 1000
	maxEntreLetras                   = 200
	minAnchoDeLetra, maxAnchoDeLetra = 10, 500

	// Lo que se puede juntar: con menos, una letra taparía a otra o dos palabras serían una.
	emLetrasJuntas = -0.2
	emEspacioMin   = 0.1
	// letrasParaMedir son las que hacen falta para saber cuánto las separa el TJ.
	letrasParaMedir = 3
)

func (s EspaciadoDeTexto) hay() bool { return s.deRenglones() || s.deLetras() }

func (s EspaciadoDeTexto) deRenglones() bool { return s.Renglones != 0 || s.Parrafos != nil }

func (s EspaciadoDeTexto) deLetras() bool {
	return s.Letras != nil || s.Palabras != nil || s.AnchoDeLetra != 0
}

func (s EspaciadoDeTexto) validar() error {
	fuera := func(v *float64, desde, hasta float64) bool { return v != nil && !(*v >= desde && *v <= hasta) }
	if s.Renglones != 0 && fuera(&s.Renglones, minRenglones, maxRenglones) || fuera(s.Parrafos, 0, maxEntreParrafos) ||
		fuera(s.Letras, -maxEntreLetras, maxEntreLetras) || fuera(s.Palabras, -maxEntreLetras, maxEntreLetras) ||
		s.AnchoDeLetra != 0 && fuera(&s.AnchoDeLetra, minAnchoDeLetra, maxAnchoDeLetra) {
		return inputError("The spacing of the text is not valid.")
	}
	return nil
}

// --- Medirlo ----------------------------------------------------------------------

// espaciadoDeBloque es el de un bloque, en puntos.
type espaciadoDeBloque struct {
	// entre es lo que baja cada renglón, y parrafos, lo que baja de más el primero de cada párrafo.
	// Si entre es cero, cada uno está donde está.
	entre, parrafos float64
	// palabras es lo que tiene de más cada espacio. En un texto justificado solo se sabe si está
	// apuntado.
	palabras  float64
	apuntadas bool
}

// anchoDeLetra es lo ancha que va la letra respecto a como es.
func (e *estiloDeTexto) anchoDeLetra() float64 {
	v := e.emDeAncho() / e.em()
	if math.Abs(v-1) < 1e-6 {
		return 1
	}
	return v
}

// medianaDe ordena vs.
func medianaDe(vs []float64) float64 {
	if len(vs) == 0 {
		return 0
	}
	slices.Sort(vs)
	return vs[len(vs)/2]
}

// apuntado lee en la marca de su primer renglón el espaciado del bloque.
func (b *bloqueDeTexto) apuntado() espaciadoDeBloque {
	r := b.renglones[0]
	_, props := r.apuntado()
	en := func(clave pdfName) float64 {
		if v := comoReal(props[clave]); acotados(maxEntreParrafos, v) {
			return v * r.em
		}
		return 0
	}
	e := espaciadoDeBloque{entre: max(0, en("Entre")), parrafos: max(0, en("Parrafos")), palabras: en("Palabras")}
	e.apuntadas = e.palabras != 0
	return e
}

// medir lee el espaciado de un bloque del que ya se sabe cómo se alinea y dónde acaban sus párrafos.
func (b *bloqueDeTexto) medir() {
	b.espaciado = b.apuntado()
	b.ajustes = ajustesDelTJ(b.renglones)
	if b.espaciado.entre > 0 {
		b.interlineado = b.espaciado.entre
	} else {
		b.medirRenglones()
	}
	if v, sabe := b.entrePalabras(); sabe {
		b.espaciado.palabras = v
	}
}

// medirRenglones separa lo que hay entre dos renglones de lo que hay entre dos párrafos. En un
// bloque sin apuntar es lo mismo: si no, serían dos.
func (b *bloqueDeTexto) medirRenglones() {
	b.espaciado.parrafos = 0
	if b.bloque == 0 {
		return
	}
	dentro, fuera, n := 0.0, 0.0, 0
	for i, v := range b.entreRenglones {
		if b.renglones[i].sigue == saltoDuro {
			fuera += v
		} else {
			dentro += v
			n++
		}
	}
	if n == 0 || n == len(b.entreRenglones) {
		return
	}
	b.interlineado = dentro / float64(n)
	if v := fuera/float64(len(b.entreRenglones)-n) - b.interlineado; v > 0.05*b.em {
		b.espaciado.parrafos = v
	}
}

// entrePalabras es lo que tienen de más los espacios que son letras. De los que son un hueco no se
// sabe, ni de los que llenan un renglón justificado.
func (b *bloqueDeTexto) entrePalabras() (mas float64, sabe bool) {
	if b.alinear == justificado {
		return 0, false
	}
	var sobra []float64
	for _, r := range b.renglones {
		for _, l := range r.letras {
			if l.esEspacio() && l.clase != letraHueco {
				sobra = append(sobra, b.sobra(l))
			}
		}
	}
	if mas = medianaDe(sobra); math.Abs(mas) <= 0.02*b.em {
		mas = 0
	}
	return mas, len(sobra) > 0
}

// sobra es lo que tiene de más un espacio que es una letra.
func (b *bloqueDeTexto) sobra(l letraPuesta) float64 {
	return l.ancho + l.tras - l.estilo.avance(l.mil) - b.ajustes[l.estilo]
}

// ajustesDelTJ es, de cada estilo de unos renglones, lo que separa el TJ cada letra de la siguiente,
// además de su Tc.
func ajustesDelTJ(rs []*renglonDeTexto) map[*estiloDeTexto]float64 {
	vistos := map[*estiloDeTexto][]float64{}
	for _, r := range rs {
		for i := range max(0, len(r.letras)-1) {
			l, sig := r.letras[i], r.letras[i+1]
			if l.esEspacio() || l.pegada || sig.pegada || sig.esEspacio() || l.estilo != sig.estilo {
				continue
			}
			vistos[l.estilo] = append(vistos[l.estilo], l.tras)
		}
	}
	out := map[*estiloDeTexto]float64{}
	for e, vs := range vistos {
		if len(vs) < letrasParaMedir {
			continue
		}
		if v := medianaDe(vs); math.Abs(v) > 0.005*e.em() {
			out[e] = v
		}
	}
	return out
}

// espaciadoDe es lo que separa las letras de ese estilo y lo anchas que van, como se enseña.
func (b *bloqueDeTexto) espaciadoDe(e *estiloDeTexto) (letras, ancho float64) {
	if ancho = aDosCifras(100 * e.anchoDeLetra()); ancho == 100 {
		ancho = 0
	}
	return aDosCifras(e.separacion() + b.ajustes[e]), ancho
}

// --- Ponerlo ----------------------------------------------------------------------

// con es el de un bloque que crece eso, con lo que cambia de él.
func (e espaciadoDeBloque) con(s EspaciadoDeTexto, b *bloqueDeTexto, escala float64, entero bool) espaciadoDeBloque {
	if e.entre == 0 && s.deRenglones() {
		e.entre = b.interlineado
	}
	e.entre, e.parrafos, e.palabras = e.entre*escala, e.parrafos*escala, e.palabras*escala
	if s.Renglones != 0 {
		e.entre = s.Renglones * b.em * escala
	}
	if s.Parrafos != nil {
		e.parrafos = *s.Parrafos
	}
	if s.Palabras != nil && entero {
		e.palabras, e.apuntadas = *s.Palabras, *s.Palabras != 0
	}
	return e
}

// espaciar prepara el del bloque que se compone. Se numera, si cambia: con los renglones o las
// palabras tan separados ya no se vería que es uno.
func (c *compositor) espaciar(s EspaciadoDeTexto, numero func() int64) {
	b := c.b
	c.palabras = b.espaciado.palabras
	c.espaciado = b.espaciado.con(s, b, c.escala, c.entero)
	if b.bloque == 0 && s.hay() {
		b.bloque = numero()
	}
}

// suyo es el espaciado del bloque en que va ese renglón.
func (c *compositor) suyo(r renglonNuevo) espaciadoDeBloque {
	if c.cajas != nil {
		return c.cajas[r.caja].espaciado
	}
	return c.espaciado
}

// ajuste es lo que separa el TJ las letras de ese estilo, sea de antes o cambiado.
func (c *compositor) ajuste(e *estiloDeTexto) float64 {
	if v, ok := c.cambio.ajustados[e]; ok {
		return v
	}
	return c.b.ajustes[e]
}

// conHueco deja en un espacio lo suyo y esos puntos más.
func (c *compositor) conHueco(l letraPuesta, mas float64) letraPuesta {
	natural := max(c.b.hueco, 0.2*c.b.em) * l.estilo.emDeAncho() / c.b.em
	if l.clase != letraHueco {
		natural = l.estilo.avance(l.mil) + c.ajuste(l.estilo)
	}
	l.ancho, l.tras = max(natural+mas, emEspacioMin*l.estilo.emDeAncho()), 0
	return l
}

// cambiada es una letra de antes con el estilo nuevo. Un espacio con las letras más anchas tiene los
// mismos puntos de más.
func (c *compositor) cambiada(l letraPuesta, conOtra bool) letraPuesta {
	otra := c.cambio.letra(l, conOtra)
	switch {
	case !l.esEspacio():
	case c.cambio.palabras != nil:
		return c.conHueco(otra, *c.cambio.palabras)
	case c.cambio.ancho != 0 && l.clase != letraHueco:
		return c.conHueco(otra, c.b.sobra(l)*c.cambio.factor(l.estilo))
	}
	return otra
}

// espacioNuevo es uno que no estaba, como los demás del bloque.
func (c *compositor) espacioNuevo(l letraPuesta, cambia bool) letraPuesta {
	switch {
	case cambia && c.cambio.palabras != nil:
		return c.conHueco(l, *c.cambio.palabras)
	case c.palabras != 0 || c.ajuste(l.estilo) != 0:
		return c.conHueco(l, c.palabras*l.estilo.em()/c.b.em)
	}
	return c.espacio(l, l.estilo)
}

// estira es lo que crece a lo ancho una letra de ese estilo, además de lo que crece entera.
func (c *cambioDeEstilo) estira(e *estiloDeTexto) float64 {
	if c.ancho == 0 {
		return 1
	}
	return c.ancho / 100 / e.anchoDeLetra()
}

// separar le pone a otro, que es e cambiado, lo anchas que van sus letras y lo que las separa.
func (c *cambioDeEstilo) separar(e, otro *estiloDeTexto) {
	f, h := c.factor(e), c.estira(e)
	ajuste := c.ajustes[e] * f * h
	if c.ajustados == nil {
		c.ajustados = map[*estiloDeTexto]float64{}
	}
	c.ajustados[otro] = ajuste
	separa := (e.separacion() + c.ajustes[e]) * f
	if c.letras != nil {
		separa = max(*c.letras, emLetrasJuntas*e.emDeAncho()*f*h)
	}
	otro.th = e.th * h
	otro.tc = (separa - ajuste) / (otro.th * otro.lin[0])
}
