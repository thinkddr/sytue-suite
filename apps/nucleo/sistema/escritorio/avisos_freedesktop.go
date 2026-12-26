// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"slices"
	"strings"
)

// # Los botones de un aviso en Linux
//
// Hay tres caminos para un aviso (escritorio_avisos_linux.go) y no todos saben lo mismo:
//
//	                            botones            respuesta escrita   clic con la app cerrada
//	org.gtk.Notifications       sí                 no                  sí
//	portal de avisos            sí                 no                  sí
//	org.freedesktop…            si dice `actions`  si `inline-reply`   no
//
// La respuesta escrita solo la tiene Plasma, por el último. Un aviso que la pide va por él
// aunque pierda el clic con la app cerrada: con ella cerrada tampoco habría quien contestara.
//
// Este fichero es lo que se decide, sin D-Bus, para poder probarlo en cualquier sistema.

// caminoDeAviso es por dónde sale un aviso.
type caminoDeAviso uint8

const (
	porFreedesktop caminoDeAviso = iota
	porGtk
	porPortal
)

// escritorioDeAvisos es lo que hay en esta sesión para avisar.
type escritorioDeAvisos struct {
	// gtk es GNOME Shell; portal, que hay uno y que sabe de qué app es esta conexión.
	gtk, portal bool
	// texto es que el servidor de freedesktop deja contestar en el propio aviso.
	texto bool
}

func (e escritorioDeAvisos) camino(a []Accion) caminoDeAviso {
	switch {
	case e.texto && slices.ContainsFunc(a, conTexto):
		return porFreedesktop
	case e.gtk:
		return porGtk
	case e.portal:
		return porPortal
	}
	return porFreedesktop
}

func conTexto(a Accion) bool { return a.Texto }

// sinRespuesta quita los botones que piden escribir, para los caminos que no lo admiten:
// pulsarlos daría una respuesta vacía.
func sinRespuesta(a []Accion) []Accion {
	return slices.DeleteFunc(slices.Clone(a), conTexto)
}

// Acciones con nombre propio en `org.freedesktop.Notifications`: pulsar el aviso entero, y
// el campo de respuesta de Plasma.
const (
	accionDefecto   = "default"
	accionRespuesta = "inline-reply"
)

// accionesFreedesktop es la lista de `Notify`: identificador y rótulo, alternados. `nombre`
// es el rótulo de pulsar el aviso, que casi ningún servidor enseña.
func accionesFreedesktop(nombre string, a []Accion, botones, texto bool) []string {
	r := []string{accionDefecto, nombre}
	if !botones {
		return r
	}
	for _, x := range a {
		switch {
		case !x.Texto:
			r = append(r, x.ID, x.Titulo)
		case texto && !slices.Contains(r, accionRespuesta):
			// El campo de respuesta es uno: Plasma solo mira el primero.
			r = append(r, accionRespuesta, x.Titulo)
		}
	}
	return r
}

// accionContestada es el botón al que contesta lo escrito.
func accionContestada(a []Accion) (Accion, bool) {
	i := slices.IndexFunc(a, conTexto)
	if i < 0 {
		return Accion{}, false
	}
	return a[i], true
}

// maxRespuesta es lo que cabe en la respuesta de un aviso: por el bus puede llegar lo que
// sea, y nadie escribe más en una línea.
const maxRespuesta = 16 << 10

func respuestaAcotada(s string) string {
	if len(s) > maxRespuesta {
		s = strings.ToValidUTF8(s[:maxRespuesta], "")
	}
	return s
}
