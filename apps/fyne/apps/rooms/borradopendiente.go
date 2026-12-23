// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import "time"

// «Deshacer» un borrado, gemelo de lib/borradoPendiente.ts: el mensaje espera unos segundos
// antes de borrarse de verdad.
//
// Mientras espera, su sitio dice que SE VA A BORRAR —no que se ha borrado— y ofrece
// deshacerlo. El plazo corre aunque se cambie de canal. Si se cierra la app antes, el
// borrado se manda en ese momento (`Sala.MandarBorrados`); si ni así sale, al volver el mensaje está en
// su sitio: nunca se guarda como borrado algo que el servicio no ha borrado.

// PlazoBorrado es lo que hay para deshacer.
const PlazoBorrado = 6 * time.Second

// BorradosPendientes lleva la cuenta atrás de cada uno. Todo en el hilo de la interfaz.
type BorradosPendientes struct {
	esperar func(time.Duration, func()) func()
	borrar  func(id string)
	cambia  func()
	relojes map[string]func()
}

// NuevosBorradosPendientes: `borrar` lo manda al servicio y `cambia` repinta.
func NuevosBorradosPendientes(esperar func(time.Duration, func()) func(), borrar func(string), cambia func()) *BorradosPendientes {
	return &BorradosPendientes{esperar: esperar, borrar: borrar, cambia: cambia, relojes: map[string]func(){}}
}

// Pedir empieza la cuenta atrás de un mensaje; repetirlo no la reinicia.
func (b *BorradosPendientes) Pedir(id string) {
	if b.Espera(id) {
		return
	}
	b.relojes[id] = func() {} // con un `esperar` síncrono, el plazo ya habría pasado
	b.relojes[id] = b.esperar(PlazoBorrado, func() { b.enviar(id) })
	b.cambia()
}

// Deshacer lo deja como estaba. Devuelve false si ya había salido.
func (b *BorradosPendientes) Deshacer(id string) bool {
	parar, hay := b.relojes[id]
	if !hay {
		return false
	}
	parar()
	delete(b.relojes, id)
	b.cambia()
	return true
}

// Espera dice si ese mensaje está en su plazo.
func (b *BorradosPendientes) Espera(id string) bool {
	_, hay := b.relojes[id]
	return hay
}

// Sacar para todos los plazos y devuelve los que esperaban: quien cierra la app o cambia de
// cuenta los manda ya.
func (b *BorradosPendientes) Sacar() []string {
	ids := make([]string, 0, len(b.relojes))
	for id, parar := range b.relojes {
		parar()
		ids = append(ids, id)
	}
	clear(b.relojes)
	return ids
}

func (b *BorradosPendientes) enviar(id string) {
	parar, hay := b.relojes[id]
	if !hay {
		return
	}
	parar()
	delete(b.relojes, id)
	b.borrar(id)
	b.cambia()
}
