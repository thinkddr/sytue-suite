// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "slices"

// # Archivo de una edición
//
// Lo que se guarda con la foto y no es cómo se ve: las capturas, que son ediciones enteras a las que se
// quiere poder volver, y, si se pide, todo lo que se fue haciendo. No cuenta para la huella: poner una
// captura no cambia la foto, y sus derivadas valen las mismas.

// Captura es la edición como estaba en un momento. Sin nombre se la llama por la fecha.
type Captura struct {
	Nombre string `json:"nombre,omitempty"`
	// Cuando es el momento, en milisegundos, y lo que distingue a una de otra.
	Cuando int64  `json:"cuando"`
	Pasos  []Paso `json:"pasos"`
}

// Historia es lo que se fue haciendo, con lo que se deshizo. Cada paso distinto está una vez en Pasos, y
// los momentos los nombran por su sitio.
type Historia struct {
	Pasos []Paso `json:"pasos,omitempty"`
	// Restos es lo de la receta que no son pasos: estados, selecciones guardadas y ayudas.
	Restos   []Receta  `json:"restos,omitempty"`
	Momentos []Momento `json:"momentos"`
	// Ahora es en cuál se estaba al guardar.
	Ahora int `json:"ahora,omitempty"`
}

// Momento es la receta después de un cambio. El primero es el principio; de los demás, Antes es el que se
// cambió, y va delante. Los que comparten Antes son futuros distintos.
type Momento struct {
	Antes int `json:"antes,omitempty"`
	// Sigue es el que se rehace desde él; cero, ninguno.
	Sigue int   `json:"sigue,omitempty"`
	Pasos []int `json:"pasos,omitempty"`
	Resto int   `json:"resto,omitempty"`
	// Cuando se hizo, en milisegundos; cero, no se sabe.
	Cuando int64 `json:"cuando,omitempty"`
	// Captura es el nombre de la que se restauró, si fue eso lo que se hizo.
	Captura string `json:"captura,omitempty"`
}

const (
	MaxCapturas = 16
	MaxMomentos = 500
	// MaxPasosDeHistoria son los distintos que caben en una.
	MaxPasosDeHistoria = 4096
	// maxCuando es el último instante que sabe decir un navegador.
	maxCuando = 8_640_000_000_000_000
)

func instante(que string, v int64) error {
	if v < 0 || v > maxCuando {
		return invalido("%s: %d no es un momento", que, v)
	}
	return nil
}

func (c Captura) valida() error {
	if err := letrero("una captura", c.Nombre); err != nil {
		return err
	}
	if err := instante("una captura", c.Cuando); err != nil {
		return err
	}
	return Receta{Version: VersionReceta, Pasos: c.Pasos}.Valida()
}

func (r Receta) validaArchivo() error {
	if len(r.Capturas) > MaxCapturas {
		return invalido("%d capturas; el máximo es %d", len(r.Capturas), MaxCapturas)
	}
	for _, c := range r.Capturas {
		if err := c.valida(); err != nil {
			return err
		}
	}
	return r.Historia.valida()
}

func (h *Historia) valida() error {
	if h == nil {
		return nil
	}
	n := len(h.Momentos)
	if n == 0 || n > MaxMomentos || len(h.Restos) > n || len(h.Pasos) > MaxPasosDeHistoria {
		return invalido("un historial lleva de 1 a %d momentos, y hasta %d pasos distintos", MaxMomentos, MaxPasosDeHistoria)
	}
	if h.Ahora < 0 || h.Ahora >= n {
		return invalido("el historial está en un momento que no lleva")
	}
	for i, p := range h.Pasos {
		if err := p.Valida(); err != nil {
			return invalido("paso %d del historial: %w", i, err)
		}
	}
	for _, r := range h.Restos {
		if len(r.Pasos)+len(r.Capturas) > 0 || r.Historia != nil {
			return invalido("los pasos de un historial van aparte")
		}
		if err := r.Valida(); err != nil {
			return err
		}
	}
	for i := range h.Momentos {
		if err := h.validaMomento(i); err != nil {
			return err
		}
	}
	return nil
}

func (h *Historia) validaMomento(i int) error {
	m := &h.Momentos[i]
	if m.Antes < 0 || (i > 0 && m.Antes >= i) || (i == 0 && m.Antes != 0) {
		return invalido("el momento %d no va detrás del %d", i, m.Antes)
	}
	if m.Sigue != 0 && (m.Sigue <= i || m.Sigue >= len(h.Momentos) || h.Momentos[m.Sigue].Antes != i) {
		return invalido("al momento %d no le sigue el %d", i, m.Sigue)
	}
	if m.Resto < 0 || (m.Resto != 0 && m.Resto >= len(h.Restos)) {
		return invalido("el momento %d lleva un resto que no está", i)
	}
	if len(m.Pasos) > MaxPasos || slices.ContainsFunc(m.Pasos, func(k int) bool { return k < 0 || k >= len(h.Pasos) }) {
		return invalido("el momento %d lleva pasos que no están", i)
	}
	if err := instante("un momento", m.Cuando); err != nil {
		return err
	}
	return letrero("una captura", m.Captura)
}

// RecetaDe es la del momento `i`.
func (h *Historia) RecetaDe(i int) Receta {
	m, r := h.Momentos[i], RecetaVacia()
	if m.Resto < len(h.Restos) {
		resto := h.Restos[m.Resto]
		r.Estados, r.Selecciones, r.Ayudas = resto.Estados, resto.Selecciones, resto.Ayudas
	}
	for _, k := range m.Pasos {
		r.Pasos = append(r.Pasos, h.Pasos[k])
	}
	return r
}

// Clonar la copia, si la hay.
func (h *Historia) Clonar() *Historia {
	if h == nil {
		return nil
	}
	c := *h
	c.Pasos, c.Restos, c.Momentos = clonarPasos(h.Pasos), slices.Clone(h.Restos), slices.Clone(h.Momentos)
	for i, r := range h.Restos {
		c.Restos[i] = r.Clonar()
	}
	for i, m := range h.Momentos {
		c.Momentos[i].Pasos = slices.Clone(m.Pasos)
	}
	return &c
}

// ClonarCapturas las copia.
func ClonarCapturas(de []Captura) []Captura {
	c := slices.Clone(de)
	for i, x := range de {
		c[i].Pasos = clonarPasos(x.Pasos)
	}
	return c
}
