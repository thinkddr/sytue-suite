// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"math"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

// Dónde cae un cuadro de texto que se suelta en un punto de la página: las cuentas de
// `canvas/sitioDeCuadro.ts`, con los mismos vectores. Las flechas del teclado solo son de la web.

const (
	// imanCuadro: a menos px de eso de un margen o del principio de un párrafo, se pega a él.
	imanCuadro = 8
	// Lo que el texto deja a los lados de uno, y lo que mide un renglón: lo que crece el que lo rodea.
	aireVecino, renglonVecino = 16, 24
	// aireMaxCuadro es el mayor margen de encima con el que un título se separa de lo de antes.
	aireMaxCuadro = 60
)

// vecinoCuadro es algo que cuelga del folio, en px suyos.
type vecinoCuadro struct {
	i             int // su puesto entre los elementos del folio, contando el cuadro
	arriba, abajo float32
	aire          float32 // el margen que lo separa de lo de antes, si es más que el de aquello
	conTexto      bool    // el cuadro que baja va al lado de sus renglones; una tabla no se rodea
	x, ancho      float32 // dónde empieza el texto de su sección y lo que mide
}

// hojaTexto es una página: dónde empieza la hoja y de dónde a dónde va su texto.
type hojaTexto struct{ y, arriba, abajo float32 }

type sueltaCuadro struct {
	vecinos           []vecinoCuadro
	paginas           []hojaTexto
	ancho, alto, x, y float32
}

func (s *sueltaCuadro) paginaDe(y float32) int {
	k := 0
	for i, p := range s.paginas {
		if p.y <= y {
			k = i
		}
	}
	return k
}

// elegir es el sitio del cuadro; false si no hay al lado de qué ponerlo.
func (s *sueltaCuadro) elegir() (rico.SitioDeCuadro, bool) {
	if len(s.vecinos) == 0 {
		return rico.SitioDeCuadro{}, false
	}
	k := s.paginaDe(s.y)
	p := s.paginas[k]
	y := min(max(s.y, p.arriba), max(p.arriba, p.abajo-s.alto)) // entero en el texto de su página
	n, baja := s.vecino(k, y)
	v := s.vecinos[n]
	separa := min(max(s.x-v.x, 0), max(v.ancho-s.ancho, 0))
	sitio := rico.SitioDeCuadro{Ante: v.i, Lado: rico.CuadroIzquierda}
	if separa+s.ancho/2 > v.ancho/2 {
		sitio.Lado, separa = rico.CuadroDerecha, v.ancho-s.ancho-separa
	}
	sitio.Separa, sitio.Baja = conIman(separa, rico.AnchoMaxCuadro), conIman(baja, rico.BajadaMaxCuadro)
	return sitio, true
}

func conIman(n float32, tope int) int {
	v := min(max(int(math.Round(float64(n))), 0), tope)
	if v <= imanCuadro {
		return 0
	}
	return v
}

// vecino dice al lado de cuál va y cuánto baja.
func (s *sueltaCuadro) vecino(k int, y float32) (n int, baja float32) {
	p := s.paginas[k]
	for j, v := range s.vecinos {
		if v.arriba <= y+imanCuadro {
			n = j
		}
	}
	v := s.vecinos[n]
	aqui := func(j int) bool { return j >= 0 && j < len(s.vecinos) && s.paginaDe(s.vecinos[j].arriba) == k }
	conBajada := func(j int) (int, float32) { return j, y - s.vecinos[j].arriba + s.vecinos[j].aire }
	sigue := aqui(n + 1)
	switch {
	case !v.conTexto:
		if sigue && (!aqui(n) || y > (v.arriba+s.vecinos[n+1].arriba)/2) {
			n++
		}
		return n, 0
	case !aqui(n):
		// Viene de la página de antes: con el cuadro se vendrá entero, si cabe en una.
		suya := s.paginas[s.paginaDe(v.arriba)]
		if sigue && suya.abajo-v.arriba+v.abajo-p.arriba+s.crece(v) > p.abajo-p.arriba {
			return n + 1, 0
		}
		return n, y - p.arriba
	case y < v.abajo:
		if !s.cabe(v, p) && aqui(n-1) && s.vecinos[n-1].conTexto {
			return conBajada(n - 1)
		}
	case sigue && s.cabe(s.vecinos[n+1], p): // entre dos, el de debajo
		return n + 1, 0
	}
	return conBajada(n)
}

func (s *sueltaCuadro) crece(v vecinoCuadro) float32 {
	return s.alto*(s.ancho+aireVecino)/v.ancho + renglonVecino
}

// cabe dice si con el cuadro sigue en su página: el que rodea uno no se parte entre dos.
func (s *sueltaCuadro) cabe(v vecinoCuadro, p hojaTexto) bool {
	return !v.conTexto || v.arriba <= p.arriba+1 || v.abajo+s.crece(v) <= p.abajo
}

// sitioDeCuadro es a dónde va el del cursor si su esquina se suelta en ese punto del folio.
func (f *Folio) sitioDeCuadro(x, y float32) (rico.SitioDeCuadro, bool) {
	q := f.cuadroAMover()
	if q == nil {
		return rico.SitioDeCuadro{}, false
	}
	s := sueltaCuadro{vecinos: f.vecinosDeCuadro(), paginas: f.hojasDeTexto(), ancho: q.ancho, alto: q.alto, x: x, y: y}
	return s.elegir()
}

// hojasDeTexto son las páginas; de corrido, una sin fin.
func (f *Folio) hojasDeTexto() []hojaTexto {
	if !f.conHojas() || len(f.hojas) == 0 {
		return []hojaTexto{{abajo: math.MaxFloat32}}
	}
	m0 := f.papeles[0].m[0]
	out := make([]hojaTexto, 0, len(f.hojas))
	for _, h := range f.hojas {
		if h.Blanca {
			continue
		}
		abajo := h.Y + h.Alto - h.Abajo
		if len(h.Notas) > 0 {
			abajo = h.YNotas
		}
		out = append(out, hojaTexto{y: float32(h.Y) - m0, arriba: float32(h.Y+h.Arriba) - m0, abajo: float32(abajo) - m0})
	}
	return out
}

func (f *Folio) vecinosDeCuadro() []vecinoCuadro {
	var out []vecinoCuadro
	for b := range f.bloques {
		if f.bloques[b].Marco != nil || f.bloques[b].Region != "" || f.cajas[b].aparte {
			continue
		}
		i, conTexto, ok := f.doc.AnclaDeCuadro(f.bloques, b)
		if !ok {
			continue
		}
		c := &f.cajas[b]
		arriba, abajo := c.y, c.y+c.alto
		if c.tabla != nil {
			arriba, abajo = c.tabla.y, c.tabla.y+c.tabla.alto
		}
		if n := len(out); n > 0 && out[n-1].i == i {
			out[n-1].abajo = max(out[n-1].abajo, abajo)
			continue
		}
		p := f.papelDe(b)
		out = append(out, vecinoCuadro{i: i, arriba: arriba, abajo: abajo, aire: f.aireDeVecino(b), conTexto: conTexto, x: p.dx, ancho: p.texto})
	}
	return out
}

func (f *Folio) aireDeVecino(b int) float32 {
	if b == 0 {
		return 0
	}
	if de := max(f.bloques[b].Arriba-f.bloques[b-1].Abajo, 0); de < aireMaxCuadro {
		return de
	}
	return 0
}
