// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import "math"

// Recorte es `ImageCrop`: qué fracción de la imagen se quita por cada lado (0..0,9).
type Recorte struct {
	T float64 `json:"t"`
	R float64 `json:"r"`
	B float64 `json:"b"`
	L float64 `json:"l"`
}

// SanearRecorte es `clampCrop`: cada lado entre 0 y 0,9, y entre los dos de un eje no más
// de 0,9.
func SanearRecorte(r Recorte) Recorte {
	lado := func(v float64) float64 {
		if math.IsNaN(v) {
			return 0
		}
		return min(max(v, 0), 0.9)
	}
	eje := func(a, z float64) (float64, float64) {
		if s := a + z; s > 0.9 {
			return a * 0.9 / s, z * 0.9 / s
		}
		return a, z
	}
	t, b := eje(lado(r.T), lado(r.B))
	l, d := eje(lado(r.L), lado(r.R))
	return Recorte{T: milesimas(t), R: milesimas(d), B: milesimas(b), L: milesimas(l)}
}

// Limpio es el recorte saneado, o nil si no quita nada.
func (r *Recorte) Limpio() *Recorte {
	if r == nil {
		return nil
	}
	if s := SanearRecorte(*r); s != (Recorte{}) {
		return &s
	}
	return nil
}

// Rect es un rectángulo en px.
type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// Encuadre es dónde se pinta una imagen de nw×nh px dentro de una caja de w×h: `ventana` es
// lo que se ve (el trozo recortado, entero y centrado, como `object-fit: contain`) e `imagen`
// la imagen completa respecto a la ventana, que la recorta.
func Encuadre(nw, nh, w, h float64, r *Recorte) (ventana, imagen Rect) {
	var c Recorte
	if r != nil {
		c = *r
	}
	nw, nh = max(1, nw), max(1, nh)
	vw, vh := nw*(1-c.L-c.R), nh*(1-c.T-c.B)
	k := min(w/vw, h/vh)
	return Rect{X: centesimas((w - vw*k) / 2), Y: centesimas((h - vh*k) / 2), W: centesimas(vw * k), H: centesimas(vh * k)},
		Rect{X: centesimas(-c.L * nw * k), Y: centesimas(-c.T * nh * k), W: centesimas(nw * k), H: centesimas(nh * k)}
}

// centesimas y milesimas redondean como la web: la mitad, hacia arriba también con negativos.
func centesimas(v float64) float64 { return math.Floor(v*100+0.5) / 100 }
func milesimas(v float64) float64  { return math.Floor(v*1000+0.5) / 1000 }

// Caben son los renglones de un texto que entran en el alto de su caja, uno siempre, y dónde
// empieza el primero, según vaya arriba («top»), abajo («bottom») o en medio.
func Caben(renglones []string, alto, linea float64, vertical string) (visibles []string, y float64) {
	n := len(renglones)
	sobran := max(n-max(int(alto/linea), 1), 0)
	libre := alto - float64(n-sobran)*linea
	switch vertical {
	case "top":
		return renglones[:n-sobran], 0
	case "bottom":
		return renglones[sobran:], libre
	}
	return renglones[sobran/2 : n-(sobran-sobran/2)], libre / 2
}
