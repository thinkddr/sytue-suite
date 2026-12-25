// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"net/url"
	"slices"
	"strings"
)

// # Los botones de un aviso
//
// Qué botones lleva cada aviso lo decide quien avisa (`apps/fyne/ui`); aquí se dibujan y
// se devuelve el que se pulse.
//
// Dos caminos de vuelta, y la diferencia es de seguridad:
//
//   - Dentro del proceso (el delegado de macOS, la señal de D-Bus en Linux): el sistema
//     entrega el botón y lo que la persona haya escrito. Va por [pulsadoCon].
//   - Por un ENLACE (Windows y Android, y Linux por el portal): lo puede escribir
//     cualquier web. Un botón con efecto —archivar, contestar— solo se hace si la clave
//     del enlace está viva en este proceso, es decir, si el aviso lo puso él; son 12 bytes
//     al azar que valen una vez. Con la app cerrada, el botón abre el destino y nada más.

// Accion es un botón de un aviso.
type Accion struct {
	// ID vuelve tal cual a `AlActuar`; Titulo es lo que se lee, ya traducido.
	ID, Titulo string
	// Texto pide una respuesta escrita en el propio aviso, con Sugerencia de pista. Donde
	// [AccionesDeAviso] dice que no hay texto, quien llama no la pide.
	Texto      bool
	Sugerencia string
	// Abre es que hacerlo necesita la ventana —contestar en el redactor, entrar en una
	// reunión—: el sistema trae la app al frente. Los demás se hacen sin molestar.
	Abre bool
}

// maxAcciones es cuántos botones caben: Windows admite cinco, pero macOS esconde los que
// pasan de tres y GNOME los que no le caben.
const maxAcciones = 3

// parametroAccion es el del enlace de un botón.
const parametroAccion = "accion"

// AccionesDeAviso dice si los avisos de este sistema llevan botones y si en uno se puede
// escribir una respuesta. Quien llama no ofrece lo que aquí se niega.
func AccionesDeAviso() (botones, texto bool) { return accionesDeAviso() }

// EnlaceDeAccion es el enlace del botón `id` de un aviso: el suyo ([EnlaceDeAviso]) más
// `&accion=<id>`.
func EnlaceDeAccion(enlace, id string) string {
	sep := "?"
	if strings.Contains(enlace, "?") {
		sep = "&"
	}
	return enlace + sep + url.Values{parametroAccion: {id}}.Encode()
}

// accionesOfrecidas son los botones que de verdad se dibujan: con identificador y título,
// y los primeros [maxAcciones]. Es la misma cuenta para pintarlos que para atenderlos.
func accionesOfrecidas(a []Accion) []Accion {
	b := slices.DeleteFunc(slices.Clone(a), func(x Accion) bool { return x.ID == "" || x.Titulo == "" })
	return b[:min(len(b), maxAcciones)]
}

// accionDe busca el botón entre los que el aviso ofrecía.
func accionDe(a []Accion, id string) (Accion, bool) {
	i := slices.IndexFunc(a, func(x Accion) bool { return x.ID == id })
	if i < 0 || id == "" {
		return Accion{}, false
	}
	return a[i], true
}
