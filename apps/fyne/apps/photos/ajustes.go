// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Lo que los mandos del editor hacen con la receta
//
// Enderezar, filtros, deshacer y rehacer, copiar y pegar ajustes, y el lote que se puede
// repetir. Todo son recetas que entran y salen, sin tocar ni una foto. La web hace lo
// mismo en `editor/ajustes.ts` y `lib/recetasEnLote.ts`, con los mismos casos
// (`testdata/edicion.json`).

// gradosDe son los grados que se ha enderezado la foto, o 0.
func gradosDe(r api.Receta) float64 {
	for _, p := range slices.Backward(r.Pasos) {
		if p.Tipo == api.PasoEnderezar {
			return p.Params["grados"]
		}
	}
	return 0
}

// conGrados endereza `grados`. El paso cambia EN SU SITIO y no pasa al final como los de
// color: si después se recortó, moverlo cambiaría qué trozo queda dentro del recorte. A 0
// se quita.
func conGrados(r api.Receta, grados float64) api.Receta {
	c := r.Clonar()
	es := func(p api.PasoReceta) bool { return p.Tipo == api.PasoEnderezar }
	donde := slices.IndexFunc(c.Pasos, es)
	c.Pasos = slices.DeleteFunc(c.Pasos, es)
	if grados == 0 {
		return c
	}
	if donde < 0 {
		donde = len(c.Pasos)
	}
	c.Pasos = slices.Insert(c.Pasos, donde, api.PasoReceta{Tipo: api.PasoEnderezar, Params: map[string]float64{"grados": grados}})
	return c
}

// Filtro es uno de los de un toque: los valores de los cuatro [Deslizadores], que se
// pueden retocar después.
type Filtro struct {
	ID      string
	Clave   string
	Valores [len(Deslizadores)]float64
}

// Filtros son los que ofrece el editor, en su orden.
var Filtros = [...]Filtro{
	{"calido", "editor.filter_calido", [4]float64{0.1, 0.05, 0.1, 0.5}},
	{"frio", "editor.filter_frio", [4]float64{0, 0.05, 0, -0.5}},
	{"byn", "editor.filter_byn", [4]float64{0, 0.15, -1, 0}},
	{"vivido", "editor.filter_vivido", [4]float64{0.1, 0.2, 0.35, 0}},
	{"suave", "editor.filter_suave", [4]float64{0.15, -0.2, -0.15, 0.1}},
}

// puesto dice si los cuatro valores de la receta son justo los del filtro.
func (f Filtro) puesto(r api.Receta) bool {
	for i, tipo := range Deslizadores {
		if valorDe(r, tipo) != f.Valores[i] {
			return false
		}
	}
	return true
}

// conFiltro lo pone en los deslizadores; el que ya está puesto se quita.
func conFiltro(r api.Receta, f Filtro) api.Receta {
	valores := f.Valores
	if f.puesto(r) {
		valores = [len(Deslizadores)]float64{}
	}
	for i, tipo := range Deslizadores {
		r = conValor(r, tipo, valores[i])
	}
	return r
}

// historial es la receta que se edita y lo deshecho, que es lo que se puede rehacer.
type historial struct {
	receta    api.Receta
	deshechos []deshecho
	// juntos son los cambios de varios pasos (un filtro, el ajuste automático, Sytue AI):
	// se deshacen de una vez.
	juntos []cambioJunto
}

// deshecho es un paso o, si se deshizo un cambio de varios a la vez, la receta que dejaba.
type deshecho struct {
	paso   api.PasoReceta
	entera *api.Receta
}

type cambioJunto struct{ antes, despues api.Receta }

// pasosDeMas son cuántos pasos de `a` no están en `b`.
func pasosDeMas(a, b api.Receta) (n int) {
	for _, p := range a.Pasos {
		if !slices.ContainsFunc(b.Pasos, func(q api.PasoReceta) bool {
			return p.Tipo == q.Tipo && p.Eje == q.Eje && maps.Equal(p.Params, q.Params)
		}) {
			n++
		}
	}
	return n
}

// editar es un cambio nuevo: lo deshecho antes ya no se puede rehacer.
func (h historial) editar(r api.Receta) historial {
	if r.Igual(h.receta) {
		return h
	}
	juntos := h.juntos
	if pasosDeMas(r, h.receta) > 1 || pasosDeMas(h.receta, r) > 1 {
		juntos = append(slices.Clone(juntos), cambioJunto{antes: h.receta, despues: r})
	}
	return historial{receta: r, juntos: juntos}
}

// deshacer quita lo último —un paso, o los de un cambio de varios— y lo guarda para
// rehacerlo.
func (h historial) deshacer() historial {
	for _, j := range slices.Backward(h.juntos) {
		if j.despues.Igual(h.receta) {
			entera := j.despues
			return historial{receta: j.antes, deshechos: append(slices.Clone(h.deshechos), deshecho{entera: &entera}), juntos: h.juntos}
		}
	}
	n := len(h.receta.Pasos)
	if n == 0 {
		return h
	}
	r := h.receta.Clonar()
	paso := r.Pasos[n-1]
	r.Pasos = r.Pasos[:n-1]
	return historial{receta: r, deshechos: append(slices.Clone(h.deshechos), deshecho{paso: paso}), juntos: h.juntos}
}

func (h historial) rehacer() historial {
	n := len(h.deshechos)
	if n == 0 {
		return h
	}
	d, r := h.deshechos[n-1], h.receta
	if d.entera != nil {
		r = *d.entera
	} else {
		r = conPaso(r, d.paso)
	}
	return historial{receta: r, deshechos: slices.Clone(h.deshechos[:n-1]), juntos: h.juntos}
}

// restablecer quita todos los pasos, que también se pueden rehacer uno a uno.
func (h historial) restablecer() historial {
	deshechos := slices.Clone(h.deshechos)
	for _, p := range slices.Backward(h.receta.Clonar().Pasos) {
		deshechos = append(deshechos, deshecho{paso: p})
	}
	return historial{receta: api.RecetaVacia(), deshechos: deshechos, juntos: h.juntos}
}

// pegarAjustes pega en `destino` los de `copiada`. Solo el color: el recorte, el giro, el
// espejo y el enderezado son de cada foto y se quedan los que tenía. Con `todo`, la
// receta copiada entera.
func pegarAjustes(destino, copiada api.Receta, todo bool) api.Receta {
	if todo {
		return copiada.Clonar()
	}
	c := destino.Clonar()
	c.Pasos = slices.DeleteFunc(c.Pasos, func(p api.PasoReceta) bool { return !p.EsDeGeometria() })
	for _, p := range copiada.Clonar().Pasos {
		if !p.EsDeGeometria() {
			c.Pasos = append(c.Pasos, p)
		}
	}
	return c
}

// girada añade un giro de 90° en el sentido del reloj.
func girada(r api.Receta) api.Receta {
	return conPaso(r, api.PasoReceta{Tipo: api.PasoGiro, Params: map[string]float64{"grados": 90}})
}

// intento es lo que se quiso guardar en una foto, por si hay que repetirlo: la receta que
// tenía y la que se mandó.
type intento struct{ base, objetivo api.Receta }

// recetaPendiente es qué hay que guardar en una foto cuya receta es `actual`, o nil si ya
// está.
//
// REPETIR NO PUEDE GIRAR DOS VECES. Cuando un guardado falla no se sabe si llegó: la
// respuesta pudo perderse a la vuelta. Por eso el reintento no vuelve a calcular el
// cambio sobre lo que haya, sino que compara con el intento anterior: si la foto ya tiene
// su objetivo, no hay nada que hacer; si sigue como estaba, se manda el MISMO objetivo.
func recetaPendiente(actual api.Receta, cambio func(api.Receta) api.Receta, previo *intento) *intento {
	switch {
	case previo != nil && actual.Igual(previo.objetivo):
		return nil
	case previo != nil && actual.Igual(previo.base):
		return previo
	}
	objetivo := cambio(actual)
	if objetivo.Igual(actual) {
		return nil
	}
	return &intento{base: actual, objetivo: objetivo}
}

// puertoDeRecetas es lo que el lote pide del servicio. *api.Photos lo cumple.
type puertoDeRecetas interface {
	LeerReceta(ctx context.Context, id string) (api.Receta, error)
	GuardarReceta(ctx context.Context, id string, r api.Receta) (string, error)
}

// recetaCambiada es una foto cuya receta cambió: con qué huella se pide ahora y cómo
// deshacerlo.
type recetaCambiada struct {
	id, huella     string
	antes, despues api.Receta
}

// giro dice si con el cambio el ancho y el alto se han cambiado entre sí.
func (c recetaCambiada) giro() bool {
	cuartos := func(r api.Receta) (n int) {
		for _, p := range r.Pasos {
			if p.Tipo == api.PasoGiro {
				n += int(p.Params["grados"]) / 90
			}
		}
		return n
	}
	return (cuartos(c.antes)-cuartos(c.despues))%2 != 0
}

// errRecetaCambiada: alguien ha vuelto a editar la foto desde el lote, y deshacer no
// puede llevarse esa edición.
var errRecetaCambiada = errors.New("photos: la receta ha cambiado desde entonces")

// recetasEnLote cambia la receta de varias fotos. El servicio no tiene un lote: es leer y
// guardar cada una, unas pocas a la vez. Guarda lo que se intentó y no se sabe si llegó,
// por acción y foto: repetir «girar» no es el reintento de «pegar».
type recetasEnLote struct {
	mu       sync.Mutex
	intentos map[string]*intento
}

func (l *recetasEnLote) previo(clave string) *intento {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.intentos[clave]
}

func (l *recetasEnLote) anotar(clave string, i *intento) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if i == nil {
		delete(l.intentos, clave)
		return
	}
	if l.intentos == nil {
		l.intentos = map[string]*intento{}
	}
	l.intentos[clave] = i
}

// olvidar es salir de la selección: lo siguiente que se pida es un cambio nuevo.
func (l *recetasEnLote) olvidar() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.intentos = nil
}

// una cambia la receta de una foto, o devuelve nil si ya estaba así. Va desde varias
// goroutines, una por foto.
func (l *recetasEnLote) una(c context.Context, p puertoDeRecetas, accion, id string, cambio func(api.Receta) api.Receta) (*recetaCambiada, error) {
	clave := accion + ":" + id
	actual, err := p.LeerReceta(c, id)
	if err != nil {
		return nil, err
	}
	previo := l.previo(clave)
	i := recetaPendiente(actual, cambio, previo)
	if i == nil {
		l.anotar(clave, nil)
		if previo == nil {
			return nil, nil //nolint:nilnil // Ya estaba así: ni cambio ni fallo.
		}
		// El intento anterior sí llegó: se cuenta y se puede deshacer igual.
		return &recetaCambiada{id: id, huella: actual.Huella(), antes: previo.base, despues: actual}, nil
	}
	l.anotar(clave, i)
	huella, err := p.GuardarReceta(c, id, i.objetivo)
	if err != nil {
		return nil, err
	}
	l.anotar(clave, nil)
	return &recetaCambiada{id: id, huella: huella, antes: actual, despues: i.objetivo}, nil
}

// hechasDeReceta junta, desde varias goroutines, las fotos que han cambiado.
type hechasDeReceta struct {
	mu    sync.Mutex
	lista []recetaCambiada
}

func (h *hechasDeReceta) poner(c *recetaCambiada) {
	if c == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lista = append(h.lista, *c)
}

// deshacerRecetas devuelve cada foto a la receta que tenía, salvo las que alguien ha
// vuelto a editar desde entonces.
func deshacerRecetas(c context.Context, p puertoDeRecetas, hechas []recetaCambiada) (devueltas []recetaCambiada, fallidas int) {
	var vueltas hechasDeReceta
	_, malas := ui.EnTandas(hechas, func(h recetaCambiada) error {
		ahora, err := p.LeerReceta(c, h.id)
		if err != nil {
			return err
		}
		if !ahora.Igual(h.despues) {
			return errRecetaCambiada
		}
		huella, err := p.GuardarReceta(c, h.id, h.antes)
		if err != nil {
			return err
		}
		vueltas.poner(&recetaCambiada{id: h.id, huella: huella, antes: h.despues, despues: h.antes})
		return nil
	}, ui.EnParalelo)
	return vueltas.lista, len(malas)
}
