// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package historia es lo que se va haciendo al editar una foto, con sus vueltas atrás: deshacer, rehacer,
// ir a cualquier momento y volver a lo que se había deshecho antes de cambiar de idea. También las
// capturas, que son ediciones enteras a las que volver.
//
// Es un árbol: deshacer no tira nada, y un cambio nuevo hecho desde atrás abre otro futuro al lado del
// que había. La web lo tiene igual en `editor/historial.ts`, con los mismos casos (`testdata/casos.json`),
// porque se escribe en él a cada movimiento de un mando.
package historia

import (
	"cmp"
	"reflect"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Momento es la receta después de un cambio.
type Momento struct {
	// ID lo distingue mientras se edita: desde 1, y cada uno mayor que los de antes.
	ID int
	// Antes es el que se cambió, y Sigue, el que se rehace desde él; cero, ninguno.
	Antes, Sigue int
	// Receta es la que quedó, con lo que hubiera seleccionado.
	Receta model.Receta
	// Clave es la del mando que lo hizo: los cambios seguidos de uno son el mismo momento.
	Clave string
	// Cuando, en milisegundos; cero, no se sabe.
	Cuando int64
	// Captura es cómo se llama la que se restauró, si fue eso.
	Captura string
}

// Historial es la receta que se edita y por dónde ha pasado. No cambia: cada cambio da otro.
type Historial struct {
	Receta   model.Receta
	Capturas []model.Captura

	momentos []Momento // por su ID
	ahora    int
}

// De empieza con una receta guardada. Si traía su historial, sigue donde estaba; si no, cada uno de sus
// pasos es un momento, para poder quitarlos de uno en uno.
func De(r model.Receta) Historial {
	capturas, guardada := r.Capturas, r.Historia
	r.Capturas, r.Historia = nil, nil
	if r.Pasos == nil {
		r.Pasos = []model.Paso{}
	}
	if guardada != nil && len(guardada.Momentos) > 0 {
		h := desplegada(guardada)
		h.Capturas = capturas
		h.Receta.Seleccion = r.Seleccion
		// La foto se pudo cambiar desde la galería, que no lo apunta.
		return h.Con(r, "", 0)
	}
	h := Historial{Receta: r, Capturas: capturas, momentos: make([]Momento, len(r.Pasos)+1), ahora: len(r.Pasos) + 1}
	for i := range h.momentos {
		hasta := r
		hasta.Pasos = r.Pasos[:i:i] // sin sitio detrás: añadirle uno no pisa el siguiente
		h.momentos[i] = Momento{ID: i + 1, Antes: i, Sigue: i + 2, Receta: hasta}
	}
	h.momentos[len(r.Pasos)].Sigue = 0
	h.Receta = h.momentos[len(r.Pasos)].Receta
	return h
}

// LaMisma dice si son la misma receta con lo mismo seleccionado.
func LaMisma(a, b model.Receta) bool {
	return reflect.DeepEqual(a.Seleccion, b.Seleccion) && (reflect.DeepEqual(a, b) || a.Canonica() == b.Canonica())
}

func (h Historial) sitio(id int) int {
	i, ok := slices.BinarySearchFunc(h.momentos, id, func(m Momento, id int) int { return cmp.Compare(m.ID, id) })
	if !ok {
		return -1
	}
	return i
}

// Momento es el de ese ID, o nil.
func (h Historial) Momento(id int) *Momento {
	if i := h.sitio(id); i >= 0 {
		m := h.momentos[i]
		return &m
	}
	return nil
}

// Ahora es el ID del momento en el que se está.
func (h Historial) Ahora() int { return h.ahora }

// deDeslizador dice si se mueve con uno, y entonces se deshace de una vez por mucho que se mueva. Dos
// recortes, aunque en la receta queden en uno, son dos cambios.
func deDeslizador(p model.Paso) bool {
	return arbol.EsAjuste(p) || p.Tipo == model.PasoEnderezar || p.Tipo == model.PasoPerspectiva
}

// deMas son los sitios de `a` cuyos pasos no están en `b`.
func deMas(a, b []model.Paso) (sitios []int) {
	for i, p := range a {
		if !slices.ContainsFunc(b, func(q model.Paso) bool { return p.Tipo == q.Tipo && reflect.DeepEqual(p, q) }) {
			sitios = append(sitios, i)
		}
	}
	return sitios
}

// claveDe es la del deslizador que se ha movido, si es lo único que cambia; ponerlo y quitarlo del todo
// también es moverlo.
func claveDe(antes, ahora model.Receta) string {
	nuevos, quitados := deMas(ahora.Pasos, antes.Pasos), deMas(antes.Pasos, ahora.Pasos)
	if len(nuevos) > 1 || len(quitados) > 1 || len(nuevos)+len(quitados) == 0 {
		return ""
	}
	var p model.Paso
	var n int
	if len(nuevos) > 0 {
		n = nuevos[0]
		p = ahora.Pasos[n]
	} else {
		n = quitados[0]
		p = antes.Pasos[n]
	}
	if !deDeslizador(p) || (len(quitados) > 0 && antes.Pasos[quitados[0]].Tipo != p.Tipo) {
		return ""
	}
	return p.Tipo + ":" + strconv.Itoa(n)
}

// AlEmpezar es lo que había antes de lo que se está haciendo con esa clave: el principio de lo que se arrastra.
func (h Historial) AlEmpezar(clave string) model.Receta {
	if m := h.Momento(h.ahora); clave != "" && m.Clave == clave && m.Sigue == 0 {
		return h.Momento(m.Antes).Receta
	}
	return h.Receta
}

// Con es un cambio nuevo. Los seguidos con la misma `clave` son uno solo; sin ella lo son los que mueven
// el mismo deslizador. Volver justo a lo de antes es no haberlo hecho.
func (h Historial) Con(r model.Receta, clave string, cuando int64) Historial {
	if LaMisma(r, h.Receta) {
		return h
	}
	clave = cmp.Or(clave, claveDe(h.Receta, r))
	h.momentos = slices.Clone(h.momentos)
	n := h.sitio(h.ahora)
	m := &h.momentos[n]
	h.Receta = r
	if clave != "" && m.Clave == clave && m.Sigue == 0 {
		if antes := h.sitio(m.Antes); LaMisma(r, h.momentos[antes].Receta) {
			h.ahora = m.Antes
			h.momentos = slices.Delete(h.momentos, n, n+1)
			h.momentos[antes].Sigue = 0
			if otros := h.futuros(h.ahora); len(otros) > 0 {
				h.momentos[antes].Sigue = otros[len(otros)-1]
			}
			return h
		}
		m.Receta, m.Cuando = r, cuando
		return h
	}
	id := h.momentos[len(h.momentos)-1].ID + 1
	m.Sigue = id
	h.momentos = append(h.momentos, Momento{ID: id, Antes: h.ahora, Receta: r, Clave: clave, Cuando: cuando})
	h.ahora = id
	for len(h.momentos) > model.MaxMomentos {
		h = h.podado()
	}
	return h
}

// podado olvida el principio, y los futuros que no son el de ahora.
func (h Historial) podado() Historial {
	raiz := h.momentos[0].ID
	if h.ahora == raiz {
		m := h.momentos[0]
		m.Sigue = 0
		h.momentos = []Momento{m}
		return h
	}
	nueva := h.ahora
	for m := h.Momento(nueva); m.Antes != raiz; m = h.Momento(nueva) {
		nueva = m.Antes
	}
	// Cada uno va detrás del suyo, así que con una pasada basta.
	quedan := map[int]bool{nueva: true}
	h.momentos = slices.DeleteFunc(slices.Clone(h.momentos), func(m Momento) bool {
		quedan[m.ID] = quedan[m.ID] || quedan[m.Antes]
		return !quedan[m.ID]
	})
	h.momentos[0].Antes = 0
	return h
}

func (h Historial) en(id int) Historial {
	h.ahora = id
	h.Receta = h.Momento(id).Receta
	return h
}

// Deshacible dice si queda algo antes, y Rehacible, si hay algo después.
func (h Historial) Deshacible() bool { return h.Momento(h.ahora).Antes != 0 }

// Rehacible dice si se puede volver a lo deshecho.
func (h Historial) Rehacible() bool { return h.Momento(h.ahora).Sigue != 0 }

// Deshacer vuelve al momento de antes.
func (h Historial) Deshacer() Historial {
	if !h.Deshacible() {
		return h
	}
	return h.IrA(h.Momento(h.ahora).Antes)
}

// Rehacer va al que sigue.
func (h Historial) Rehacer() Historial {
	if !h.Rehacible() {
		return h
	}
	return h.IrA(h.Momento(h.ahora).Sigue)
}

// IrA va a cualquiera. Si es de otro futuro, pasa a ser el que se ve.
func (h Historial) IrA(id int) Historial {
	if h.sitio(id) < 0 || id == h.ahora {
		return h
	}
	h.momentos = slices.Clone(h.momentos)
	for m := h.Momento(id); m.Antes != 0; m = h.Momento(m.Antes) {
		h.momentos[h.sitio(m.Antes)].Sigue = m.ID
	}
	return h.en(id)
}

// Restablecer deja la foto sin nada. Es un cambio como los demás: se deshace de una vez.
func (h Historial) Restablecer(cuando int64) Historial {
	vacia := model.RecetaVacia()
	vacia.Seleccion = h.Receta.Seleccion
	return h.Con(vacia, "", cuando)
}

// Linea son los momentos que se ven, del principio al último que se puede rehacer.
func (h Historial) Linea() []Momento {
	var linea []Momento
	for id := h.ahora; id != 0; {
		m := h.Momento(id)
		linea = append(linea, *m)
		id = m.Antes
	}
	slices.Reverse(linea)
	for id := linea[len(linea)-1].Sigue; id != 0; {
		m := h.Momento(id)
		linea = append(linea, *m)
		id = m.Sigue
	}
	return linea
}

// futuros son los que salen de uno, del más viejo al más nuevo.
func (h Historial) futuros(id int) (hijos []int) {
	for _, m := range h.momentos {
		if m.Antes == id && id != 0 {
			hijos = append(hijos, m.ID)
		}
	}
	return hijos
}

// Futuros es cuántos salen de cada momento que tiene más de uno.
func (h Historial) Futuros() map[int]int {
	cuantos := map[int]int{}
	for _, m := range h.momentos {
		if m.Antes != 0 {
			cuantos[m.Antes]++
		}
	}
	for id, n := range cuantos {
		if n < 2 {
			delete(cuantos, id)
		}
	}
	return cuantos
}

// OtroFuturo cambia el que se ve desde un momento por el siguiente de los que hay. Si se estaba más allá,
// se va al final del nuevo.
func (h Historial) OtroFuturo(id int) Historial {
	hijos := h.futuros(id)
	if len(hijos) < 2 {
		return h
	}
	n := h.sitio(id)
	h.momentos = slices.Clone(h.momentos)
	h.momentos[n].Sigue = hijos[(slices.Index(hijos, h.momentos[n].Sigue)+1)%len(hijos)]
	for m := h.Momento(h.ahora); m.Antes != 0; m = h.Momento(m.Antes) {
		if m.Antes == id {
			linea := h.en(id).Linea()
			return h.en(linea[len(linea)-1].ID)
		}
	}
	return h
}
