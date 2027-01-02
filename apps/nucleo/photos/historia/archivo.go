// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package historia

import (
	"encoding/json"
	"reflect"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// MaxBytes es lo que ocupa como mucho el historial que se guarda con una foto.
const MaxBytes = 256 << 10

// desplegada es la que venía con la foto.
func desplegada(g *model.Historia) Historial {
	h := Historial{momentos: make([]Momento, len(g.Momentos)), ahora: g.Ahora + 1}
	for i, m := range g.Momentos {
		h.momentos[i] = Momento{ID: i + 1, Receta: g.RecetaDe(i), Cuando: m.Cuando, Captura: m.Captura}
		if i > 0 {
			h.momentos[i].Antes = m.Antes + 1
		}
		if m.Sigue > 0 {
			h.momentos[i].Sigue = m.Sigue + 1
		}
	}
	h.Receta = h.momentos[g.Ahora].Receta
	return h
}

// ParaGuardar es la receta con sus capturas y, con sitio para él, su historial: hasta `bytes`, y lo más
// viejo es lo que se queda fuera. Lo que solo cambió de selección no se guarda.
func (h Historial) ParaGuardar(bytes int) model.Receta {
	r := h.Receta
	r.Capturas = h.Capturas
	if bytes > 0 {
		r.Historia = h.plegada(bytes)
	}
	return r
}

func (h Historial) plegada(bytes int) *model.Historia {
	for h = h.sinSelecciones(); ; {
		g := h.enTablas()
		if crudo, err := json.Marshal(g); err == nil && len(crudo) <= bytes && len(g.Pasos) <= model.MaxPasosDeHistoria {
			return g
		}
		if len(h.momentos) == 1 {
			return nil
		}
		for quitar := (len(h.momentos) + 3) / 4; quitar > 0 && len(h.momentos) > 1; quitar-- {
			h = h.podado()
		}
	}
}

// sinSelecciones junta con el de antes cada momento en el que solo cambió la selección.
func (h Historial) sinSelecciones() Historial {
	es := map[int]int{0: 0}
	quedan := make([]Momento, 0, len(h.momentos))
	for _, m := range h.momentos {
		m.Receta.Seleccion, m.Antes = nil, es[m.Antes]
		if m.Antes != 0 {
			antes, _ := slices.BinarySearchFunc(quedan, m.Antes, func(q Momento, id int) int { return q.ID - id })
			if LaMisma(quedan[antes].Receta, m.Receta) {
				es[m.ID] = m.Antes
				continue
			}
		}
		es[m.ID] = m.ID
		quedan = append(quedan, m)
	}
	for i, m := range quedan {
		sigue := m.Sigue
		for sigue != 0 && es[sigue] == m.ID {
			sigue = h.Momento(sigue).Sigue
		}
		quedan[i].Sigue = sigue
	}
	h.momentos, h.ahora = quedan, es[h.ahora]
	return h
}

// enTablas lo escribe con cada paso una vez.
func (h Historial) enTablas() *model.Historia {
	g := &model.Historia{Momentos: make([]model.Momento, len(h.momentos)), Ahora: h.sitio(h.ahora)}
	dePasos, deRestos := map[string]int{}, map[string]int{}
	for i, m := range h.momentos {
		q := model.Momento{Cuando: m.Cuando, Captura: m.Captura, Pasos: make([]int, len(m.Receta.Pasos))}
		var antes []model.Paso
		if m.Antes != 0 {
			q.Antes = h.sitio(m.Antes)
			antes = h.momentos[q.Antes].Receta.Pasos
		}
		if m.Sigue != 0 {
			q.Sigue = h.sitio(m.Sigue)
		}
		for k, p := range m.Receta.Pasos {
			// Casi todos son los de antes, y escribir uno para buscarlo cuesta mucho más que mirarlo.
			if k < len(antes) && reflect.DeepEqual(p, antes[k]) {
				q.Pasos[k] = g.Momentos[q.Antes].Pasos[k]
				continue
			}
			q.Pasos[k] = enTabla(dePasos, p, &g.Pasos)
		}
		resto := model.RecetaVacia()
		resto.Estados, resto.Selecciones, resto.Ayudas = m.Receta.Estados, m.Receta.Selecciones, m.Receta.Ayudas
		q.Resto = enTabla(deRestos, resto, &g.Restos)
		g.Momentos[i] = q
	}
	if len(g.Restos) == 1 && reflect.DeepEqual(g.Restos[0], model.RecetaVacia()) {
		g.Restos = nil
	}
	return g
}

func enTabla[T any](tabla map[string]int, x T, donde *[]T) int {
	crudo, _ := json.Marshal(x)
	n, hay := tabla[string(crudo)]
	if !hay {
		n = len(*donde)
		tabla[string(crudo)] = n
		*donde = append(*donde, x)
	}
	return n
}
