// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/json"
	"slices"
	"strconv"
)

// # «Deshacer el envío» y «Lectura», en este dispositivo
//
// En la web sin la bóveda son de la cuenta y viven en el servicio de correo
// (`/api/v1/undo-send`, `/api/v1/reading-prefs`). Con el correo en la bóveda el servicio
// contesta «congelado» a todo lo del buzón personal (`guardLegacyPrivateMail`), y
// guardarlas cifradas en el núcleo pediría un tipo de documento nuevo: su lista es
// cerrada (`decodeHeader`, apps/nucleo/mail/mail.go) y una app más vieja que se
// encontrase uno que no conoce dejaría de leer el buzón ENTERO. Por eso se quedan en el
// dispositivo (decidido el 2026-12-06), como en la web con la bóveda
// (`ajustesDelDispositivo.ts`): mismas claves, mismos valores y la misma normalización.
// Sincronizarlas espera a que el núcleo sepa versionar sus tipos (docs/roadmap.md).
//
// El almacén es el POR PERSONA de la sesión (`sesion.PorPersona`), que ya separa cuenta
// y organización: la clave es la de la web sin el sufijo de persona, que allí hace falta
// porque `localStorage` es de todo el origen.

// Las claves, las de la web (`CLAVE_UNDO_SEND`, `CLAVE_LECTURA`).
const (
	ClaveDeshacerEnvio = "sytue.mail.undoSend"
	ClaveLectura       = "sytue.mail.lectura"
)

// OpcionesDeshacer son `UNDO_SEND_OPTIONS`: las cuatro ventanas que se pueden elegir, en
// segundos, ni una más (el servicio sin bóveda tampoco acepta otras).
var OpcionesDeshacer = []int{5, 10, 20, 30}

// Los modos del auto-avance (`AUTO_ADVANCE_OPTIONS`): abrir la más antigua (la de debajo
// en la lista), la más reciente (la de encima) o volver a la lista.
const (
	AvanceMasAntigua  = "older"
	AvanceMasReciente = "newer"
	AvanceALista      = "list"
)

// ModosAvance son los tres, en el orden del selector de la web.
var ModosAvance = []string{AvanceMasAntigua, AvanceMasReciente, AvanceALista}

// Lo que hace deslizar una fila (`SWIPE_OPTIONS`), en el orden de su desplegable.
var accionesDeslizar = []string{"archive", "trash", "read", "none"}

// AlmacenAjustes es donde se guardan; lo cumple `sesion.PorPersona` (y `local.Personal`
// en la edición local). Sin él, valen lo que dure la ventana.
type AlmacenAjustes interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// lecturaGuardada es `ReadingPrefs`, con los nombres de la web.
type lecturaGuardada struct {
	AutoAdvance string `json:"autoAdvance"` //nolint:tagliatelle // Clave persistida compartida con la web.
	SwipeRight  string `json:"swipeRight"`  //nolint:tagliatelle // Clave persistida compartida con la web.
	SwipeLeft   string `json:"swipeLeft"`   //nolint:tagliatelle // Clave persistida compartida con la web.
}

// normalizar es `normalizarReadingPrefs`: lo que no es una opción válida (un valor viejo,
// tocado a mano o que no se pudo leer) se queda en el de por defecto, nunca en uno que el
// selector no sabe enseñar.
func (l lecturaGuardada) normalizar() lecturaGuardada {
	de := func(opciones []string, v, def string) string {
		if slices.Contains(opciones, v) {
			return v
		}
		return def
	}
	return lecturaGuardada{
		AutoAdvance: de(ModosAvance, l.AutoAdvance, AvanceMasAntigua),
		SwipeRight:  de(accionesDeslizar, l.SwipeRight, "archive"),
		SwipeLeft:   de(accionesDeslizar, l.SwipeLeft, "trash"),
	}
}

// ventanaDeshacer es la ventana de deshacer, en segundos: la guardada en este dispositivo
// si es una de las cuatro, o la de por defecto (`VentanaDeshacer`, la de siempre).
func (b *Buzon) ventanaDeshacer() int {
	guardada := b.deshacerSinAlmacen
	if b.Preferencias != nil {
		guardada, _ = strconv.Atoi(b.Preferencias.Leer(ClaveDeshacerEnvio))
	}
	if slices.Contains(OpcionesDeshacer, guardada) {
		return guardada
	}
	return VentanaDeshacer
}

// ponerVentanaDeshacer guarda la ventana elegida. Una que no es de las cuatro no se
// guarda: el selector solo ofrece esas.
func (b *Buzon) ponerVentanaDeshacer(segundos int) {
	if !slices.Contains(OpcionesDeshacer, segundos) {
		return
	}
	if b.Preferencias == nil {
		b.deshacerSinAlmacen = segundos
		return
	}
	b.Preferencias.Poner(ClaveDeshacerEnvio, strconv.Itoa(segundos))
}

// lectura es la lectura guardada en este dispositivo, normalizada.
func (b *Buzon) lectura() lecturaGuardada {
	l := b.lecturaSinAlmacen
	if b.Preferencias != nil {
		l = lecturaGuardada{}
		_ = json.Unmarshal([]byte(b.Preferencias.Leer(ClaveLectura)), &l)
	}
	return l.normalizar()
}

// modoAvance es a dónde se va al quitar de la vista la conversación abierta.
func (b *Buzon) modoAvance() string { return b.lectura().AutoAdvance }

// ponerModoAvance guarda el modo del auto-avance y deja como estaban los gestos.
func (b *Buzon) ponerModoAvance(modo string) {
	if !slices.Contains(ModosAvance, modo) {
		return
	}
	l := b.lectura()
	l.AutoAdvance = modo
	b.guardarLectura(l)
}

// ponerGesto guarda lo que hace deslizar una fila hacia un lado y lo aplica a la lista.
func (b *Buzon) ponerGesto(derecha bool, accion string) {
	if !slices.Contains(accionesDeslizar, accion) {
		return
	}
	l := b.lectura()
	if derecha {
		l.SwipeRight = accion
	} else {
		l.SwipeLeft = accion
	}
	b.guardarLectura(l)
	b.ponerGestos()
}

func (b *Buzon) guardarLectura(l lecturaGuardada) {
	if b.Preferencias == nil {
		b.lecturaSinAlmacen = l
		return
	}
	datos, _ := json.Marshal(l)
	b.Preferencias.Poner(ClaveLectura, string(datos))
}
