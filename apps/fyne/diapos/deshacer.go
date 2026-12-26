// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"reflect"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
)

// # Deshacer y rehacer la presentación entera
//
// Como en Calcus, son FOTOS del modelo y no operaciones inversas: cada cambio aceptado
// guarda cómo quedó, y deshacer vuelve a la foto anterior. Un arrastre, un «Reemplazar todo»
// o un color puesto a diez cajas es un solo cambio y, por tanto, un solo paso.
//
// La web además tiene que quitar solo lo suyo cuando otra persona edita a la vez
// (`slides/deshacer.ts`, con una fusión a tres bandas): allí lo ajeno entra en el modelo que
// se está editando. Aquí no entra nunca —la app lee la presentación al abrirla y manda sus
// cambios como parche—, así que volver a una foto propia solo quita lo propio: lo que otra
// persona haya tocado entretanto ni está en la foto ni va en el parche.

const (
	// agrupaCambios es lo que puede tardar el siguiente cambio de un grupo —teclear unas
	// notas— sin abrir otro paso (`AGRUPA_MS`).
	agrupaCambios = time.Second
	// maxPasos es el tope del historial, el de la web (`LIMITE` de @sytue/ui).
	maxPasos = 100
)

// historial son los pasos de la presentación. Las fotos no se tocan una vez guardadas.
type historial struct {
	// pasado y futuro son cómo estaba antes de cada paso y cómo quedó después de cada uno de
	// los deshechos; estable es la foto de ahora.
	pasado, futuro []*Modelo
	estable        *Modelo
	grupo          string
	hora           time.Time
}

// copiar es una copia profunda. Los textos se comparten —en Go no cambian—, así que cien
// pasos de una presentación con imágenes no son cien copias de sus imágenes.
func (m *Modelo) copiar() *Modelo {
	c, _ := copiaProfunda(reflect.ValueOf(m)).Interface().(*Modelo)
	return c
}

func copiaProfunda(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		c := reflect.New(v.Type().Elem())
		c.Elem().Set(copiaProfunda(v.Elem()))
		return c
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		c := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			c.Index(i).Set(copiaProfunda(v.Index(i)))
		}
		return c
	case reflect.Struct:
		c := reflect.New(v.Type()).Elem()
		for i := range v.NumField() {
			c.Field(i).Set(copiaProfunda(v.Field(i)))
		}
		return c
	default:
		return v
	}
}

// empezar olvida los pasos: la foto de partida es la presentación recién cargada.
func (h *historial) empezar(m *Modelo) { *h = historial{estable: m.copiar()} }

// anotar apunta que la presentación ha pasado a ser `m`. Los cambios seguidos de un mismo
// `grupo` son un solo paso; un cambio que no cambia nada no es un paso.
func (h *historial) anotar(m *Modelo, grupo string, ahora time.Time) {
	if h.estable != nil && reflect.DeepEqual(h.estable, m) {
		return
	}
	sigue := grupo != "" && grupo == h.grupo && len(h.pasado) > 0 && len(h.futuro) == 0 &&
		ahora.Sub(h.hora) < agrupaCambios
	if !sigue && h.estable != nil {
		h.pasado = append(h.pasado, h.estable)
		if len(h.pasado) > maxPasos {
			h.pasado = h.pasado[len(h.pasado)-maxPasos:]
		}
	}
	h.futuro = nil
	h.estable, h.grupo, h.hora = m.copiar(), grupo, ahora
}

// mover da la foto anterior (o, con `adelante`, la siguiente), o nil si no hay.
func (h *historial) mover(adelante bool) *Modelo {
	de, a := &h.pasado, &h.futuro
	if adelante {
		de, a = a, de
	}
	n := len(*de)
	if n == 0 {
		return nil
	}
	foto := (*de)[n-1]
	*de = (*de)[:n-1]
	*a = append(*a, h.estable)
	h.estable, h.grupo = foto, ""
	return foto.copiar()
}

// diapoDelCambio es `diapositivaDelCambio`: la que hay que enseñar para que se vea lo que ha
// cambiado, la primera distinta; si solo ha cambiado el patrón o el tema, la que se veía.
func diapoDelCambio(antes, despues *Modelo, activa int) int {
	de := make(map[string]*Diapo, len(antes.Diapos))
	for i := range antes.Diapos {
		de[antes.Diapos[i].ID] = &antes.Diapos[i]
	}
	for i := range despues.Diapos {
		if a := de[despues.Diapos[i].ID]; a == nil || !reflect.DeepEqual(*a, despues.Diapos[i]) {
			return i
		}
	}
	// Solo faltan o se han movido: la que se veía, si sigue; si no, la de su sitio.
	if antes.valida(activa) {
		for i := range despues.Diapos {
			if despues.Diapos[i].ID == antes.Diapos[activa].ID {
				return i
			}
		}
	}
	return max(0, min(activa, len(despues.Diapos)-1))
}

// PuedeDeshacer y PuedeRehacer dicen si hay un paso atrás o adelante: del texto que se
// escribe o de la presentación.
func (e *Editor) PuedeDeshacer() bool {
	if w := e.escribiendo; w != nil && w.folio.Formato().PuedeDeshacer {
		return true
	}
	return !e.ctx.SoloLectura && len(e.historial.pasado) > 0
}

// PuedeRehacer es lo mismo hacia delante.
func (e *Editor) PuedeRehacer() bool {
	if w := e.escribiendo; w != nil && w.folio.Formato().PuedeRehacer {
		return true
	}
	return !e.ctx.SoloLectura && len(e.historial.futuro) > 0
}

// Deshacer vuelve un paso atrás, o adelante con `rehacer`. Escribiendo en una caja van
// primero los pasos de lo escrito; cuando no queda ninguno, los de la presentación.
func (e *Editor) Deshacer(rehacer bool) {
	if e.ctx.SoloLectura {
		return
	}
	if w := e.escribiendo; w != nil {
		f := w.folio.Formato()
		if (rehacer && f.PuedeRehacer) || (!rehacer && f.PuedeDeshacer) {
			c := editor.Deshacer
			if rehacer {
				c = editor.Rehacer
			}
			w.folio.Mandar(c, "")
			return
		}
		e.TerminarEscritura()
	}
	e.capa.CancelarArrastre()
	antes := e.historial.estable
	foto := e.historial.mover(rehacer)
	if foto == nil {
		return
	}
	if e.base != nil && CambioProtegido(e.base, foto) {
		e.historial.mover(!rehacer) // lo bloqueado manda, y el paso no se gasta
		e.avisarProtegido()
		return
	}
	*e.m = *foto // en el sitio: el lienzo y quien guarda miran este mismo puntero
	if !e.patron {
		e.activa = diapoDelCambio(antes, foto, e.activa)
	}
	e.anotarBase()
	e.trasCambiar(true)
}
