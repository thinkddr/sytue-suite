// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package visores

import (
	"image"
	"math"
)

// Los canales de un histograma.
const (
	Rojo = iota
	Verde
	Azul
	Luz
	cuantosCanales
)

// Cuenta es cuántos píxeles hay de cada tono en cada canal.
type Cuenta struct {
	Canales [cuantosCanales][256]int
	Pixeles int
}

// Medidas son las de un canal.
type Medidas struct {
	Media      float64 `json:"media"`
	Desviacion float64 `json:"desviacion"`
	Mediana    int     `json:"mediana"`
	Minimo     int     `json:"minimo"`
	Maximo     int     `json:"maximo"`
}

// Contar cuenta los de una foto, o los de lo que coja `coge`. Los que no se ven no cuentan.
func Contar(foto *image.NRGBA, coge *image.Alpha) *Cuenta {
	n := &Cuenta{}
	recorrer(foto, coge, func(_ float64, c rgb) {
		for i, v := range c {
			n.Canales[i][int(v)]++
		}
		n.Canales[Luz][nivelDeLuz(c)]++
		n.Pixeles++
	})
	return n
}

// Medir dice lo de un canal; de nada, ceros.
func (n *Cuenta) Medir(canal int) (m Medidas) {
	if n.Pixeles == 0 {
		return m
	}
	niveles, total := &n.Canales[canal], float64(n.Pixeles)
	m.Minimo = -1
	var suma, cuadrados float64
	for v, hay := range niveles {
		if hay == 0 {
			continue
		}
		if m.Minimo < 0 {
			m.Minimo = v
		}
		m.Maximo = v
		suma += float64(v * hay)
		cuadrados += float64(v * v * hay)
	}
	m.Media = suma / total
	m.Desviacion = math.Sqrt(max(0, cuadrados/total-m.Media*m.Media))
	for van := niveles[0]; 2*van < n.Pixeles; van += niveles[m.Mediana] {
		m.Mediana++
	}
	return m
}

// Hasta es el tanto por ciento de los píxeles que llegan, como mucho, a ese tono.
func (n *Cuenta) Hasta(canal, tono int) float64 {
	if n.Pixeles == 0 {
		return 0
	}
	suma := 0
	for _, hay := range n.Canales[canal][:tono+1] {
		suma += hay
	}
	return 100 * float64(suma) / float64(n.Pixeles)
}
