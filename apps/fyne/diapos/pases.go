// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// # Presentaciones personalizadas
//
// Son `slides/pases.ts`: listas con nombre de diapositivas de la misma presentación, en el
// orden que se quiera y repetidas si hace falta, que se presentan en vez de la entera. Un pase
// guarda ids, así que una diapositiva borrada deja de salir en él, y vuelve si se deshace.
// Los casos (`diapos-pases.json`) son los mismos que recorre la web.

// Pase es `SlideShow`.
type Pase struct {
	ID     string   `json:"id"`
	Nombre string   `json:"name"`
	Diapos []string `json:"slides"`
}

const (
	maxPases      = 100
	maxNombrePase = 200
	maxDiaposPase = 2000
)

// pasesValidos es `sanitizePases`: los que se pueden presentar y guardar.
func pasesValidos(ps []Pase) []Pase {
	vistos := map[string]bool{}
	var out []Pase
	for _, p := range ps[:min(len(ps), maxPases)] {
		p.Nombre = strings.TrimSpace(p.Nombre)
		if r := []rune(p.Nombre); len(r) > maxNombrePase {
			p.Nombre = string(r[:maxNombrePase])
		}
		p.Diapos = slices.DeleteFunc(slices.Clone(p.Diapos), func(id string) bool { return id == "" })
		p.Diapos = p.Diapos[:min(len(p.Diapos), maxDiaposPase)]
		if p.ID == "" || vistos[p.ID] || p.Nombre == "" || len(p.Diapos) == 0 {
			continue
		}
		vistos[p.ID] = true
		out = append(out, p)
	}
	return out
}

// indicesDePase son los índices de las diapositivas de un pase, sin las que ya no están.
func (m *Modelo) indicesDePase(p Pase) []int {
	var out []int
	for _, id := range p.Diapos {
		if i := slices.IndexFunc(m.Diapos, func(d Diapo) bool { return d.ID == id }); i >= 0 {
			out = append(out, i)
		}
	}
	return out
}

// DePase es `modeloDePase`: el pase como presentación. Un enlace a «la diapositiva 7» va a
// donde esté la 7 en el pase, y si no está, a ninguna parte; y los campos {n} y {total} del
// patrón siguen siendo los de la entera (Numeros y Total).
func (m *Modelo) DePase(p Pase) *Modelo {
	is := m.indicesDePase(p)
	fuera := *m
	fuera.Diapos, fuera.Numeros, fuera.Total = make([]Diapo, len(is)), make([]int, len(is)), len(m.Diapos)
	for k, i := range is {
		d := m.Diapos[i]
		d.Cajas = slices.Clone(d.Cajas)
		for j := range d.Cajas {
			var n int
			c := &d.Cajas[j]
			if len(c.Accion) == 0 || json.Unmarshal(c.Accion, &n) != nil {
				continue
			}
			c.Accion = nil
			if en := slices.Index(is, n-1); en >= 0 {
				c.Accion = json.RawMessage(strconv.Itoa(en + 1))
			}
		}
		fuera.Diapos[k], fuera.Numeros[k] = d, i+1
	}
	return &fuera
}

// nombreLibre es «Presentación personalizada 1», o el primer número que no esté puesto.
func nombreLibre(ps []Pase, nombre func(n int) string) string {
	for n := 1; ; n++ {
		s := nombre(n)
		if !slices.ContainsFunc(ps, func(p Pase) bool { return p.Nombre == s }) {
			return s
		}
	}
}

// moverEn lleva el elemento `i` a la posición de al lado; sin sitio, la misma lista.
func moverEn(ids []string, i, paso int) []string {
	out := slices.Clone(ids)
	if j := i + paso; i >= 0 && i < len(out) && j >= 0 && j < len(out) {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// PonerPases cambia las presentaciones personalizadas del documento.
func (m *Modelo) PonerPases(ps []Pase) { m.Pases = pasesValidos(ps) }

// PresentarPase presenta una, desde la primera suya que se enseña.
func (e *Editor) PresentarPase(p Pase) *Presentacion {
	m := e.m.DePase(p)
	if len(m.Diapos) == 0 {
		return nil
	}
	return e.presentar(m, m.primeraVisible(), false)
}

// EnsayarPase la cronometra: los tiempos son de sus diapositivas, en la entera también.
func (e *Editor) EnsayarPase(p Pase) *Presentacion {
	m := e.m.DePase(p)
	if len(m.Diapos) == 0 {
		return nil
	}
	return e.ensayar(m)
}
