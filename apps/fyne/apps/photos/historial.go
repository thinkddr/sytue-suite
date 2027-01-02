// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"reflect"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/historia"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// historial es la receta que se edita con lo que se ha ido haciendo y sus capturas
// (`nucleo/photos/historia`). No cambia: cada cambio da otro.
type historial struct {
	receta api.Receta
	todo   historia.Historial
	// conHistoria es que se guarda también lo que se ha ido haciendo.
	conHistoria bool
}

// historialDe empieza con una receta guardada, que puede traer el suyo.
func historialDe(r api.Receta) historial {
	return historial{conHistoria: r.Historia != nil}.con(historia.De(model.Receta(r)))
}

func (h historial) con(todo historia.Historial) historial {
	h.todo, h.receta = todo, api.Receta(todo.Receta)
	return h
}

func enEsteMomento() int64 { return time.Now().UnixMilli() }

// editar es un cambio nuevo. Los seguidos con la misma `clave` (arrastrar la opacidad de una capa) son
// uno solo para deshacer; sin ella lo son los que mueven el mismo deslizador.
func (h historial) editar(r api.Receta, clave string) historial {
	r.Seleccion = h.receta.Seleccion // va con la foto que se edita, y no con lo que se le hace
	return h.con(h.todo.Con(model.Receta(r), clave, enEsteMomento()))
}

// editar es lo mismo con lo que arrastra cambiar una forma compuesta: lo que lleva dentro va a donde vaya ella, y
// ella se ciñe a lo que lleva dentro.
func (e *estadoEditor) editar(r api.Receta, clave string) historial {
	tam := e.mide()
	w, h := float64(tam.X), float64(tam.Y)
	r.Pasos = trazado.ConLoDeDentro(e.todo.AlEmpezar(clave).Pasos, e.receta.Pasos, r.Pasos, w, h)
	r.Pasos = trazado.Cenyidas(e.receta.Pasos, r.Pasos, w, h)
	return e.historial.editar(r, clave)
}

// seleccionar cambia lo seleccionado, que se deshace como lo demás.
func (h historial) seleccionar(k *model.Mascara, clave string) historial {
	r := h.receta
	r.Seleccion = k
	return h.con(h.todo.Con(model.Receta(r), clave, enEsteMomento()))
}

// enmarcar cambia de una vez el marco de la foto y lo seleccionado, que va a donde va ella.
func (h historial) enmarcar(r api.Receta) historial {
	return h.con(h.todo.Con(model.Receta(r), "", enEsteMomento()))
}

func (h historial) deshacible() bool    { return h.todo.Deshacible() }
func (h historial) rehacible() bool     { return h.todo.Rehacible() }
func (h historial) deshacer() historial { return h.con(h.todo.Deshacer()) }
func (h historial) rehacer() historial  { return h.con(h.todo.Rehacer()) }

func (h historial) restablecer() historial { return h.con(h.todo.Restablecer(enEsteMomento())) }

// paraGuardar es la receta con lo que va con ella.
func (h historial) paraGuardar() api.Receta {
	bytes := 0
	if h.conHistoria {
		bytes = historia.MaxBytes
	}
	return api.Receta(h.todo.ParaGuardar(bytes))
}

// igualQue dice si guardarla ahora dejaría lo mismo que hay guardado.
func (e *loEditado) igualQue(guardada api.Receta) bool {
	return e.receta.Igual(guardada) && e.conHistoria == e.conHistoriaGuardada &&
		(len(e.todo.Capturas)+len(guardada.Capturas) == 0 || reflect.DeepEqual(e.todo.Capturas, guardada.Capturas))
}
