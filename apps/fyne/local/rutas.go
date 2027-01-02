// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"net/url"
	"path"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

// # Las direcciones de la suite, sin cuenta
//
// Las filas y los botones del widget nativo, los accesos del icono del teléfono y los avisos
// abren la app con las rutas de la suite, que son las de su web (`/contacts/<id>`,
// `/?preview=<ruta>`, `/?action=create`; widgets/fuentes/rutas.go). Están compiladas en el
// paquete y valen con cuenta y sin ella. Sin cuenta se traducen aquí, en un solo sitio, al
// elemento que la app ya sabe abrir (AlAbrirElemento), y la clase es la de siempre.

// ClaseAccion es una acción rápida, con la acción por identificador. Como con cuenta, abre un
// formulario, una pregunta o el selector: el enlace lo puede abrir cualquiera y nunca escribe
// nada solo.
const ClaseAccion = "accion"

// Acciones rápidas.
const (
	AccionCrear  = "create"
	AccionSubir  = "upload"
	AccionBuscar = "search"
)

// ClaseDia es un día (AAAA-MM-DD) de la agenda: la fila de «Hoy» del widget de One.
const ClaseDia = "dia"

// elementoDeRuta es el elemento al que lleva una dirección de la suite que ya viene con el
// esquema de aquí (espacio.DeEntrada). false si no es una: Mail, Calendar y Notepads leen las
// suyas del enlace (AlAbrirEnlace), que trae más que un identificador.
func elementoDeRuta(u *url.URL) (clase, id string, ok bool) {
	producto, ok := strings.CutPrefix(u.Scheme, espacio.PrefijoEsquema)
	if !ok {
		return "", "", false
	}
	// Los lectores de `api` comparan el esquema de la suite.
	v := *u
	v.Scheme = api.Esquema(producto)
	if a := api.LeerAccion(producto, &v); a != "" && producto != "mail" && producto != "calendar" {
		return ClaseAccion, a, true
	}
	clase, id = elementoDeProducto(producto, &v)
	return clase, id, id != ""
}

func elementoDeProducto(producto string, u *url.URL) (clase, id string) {
	q := u.Query()
	switch producto {
	case "bases":
		return "base", trasCamino(u, "/base/")
	case "cast":
		return "video", trasCamino(u, "/watch/")
	case "contacts":
		return "contacto", trasCamino(u, "/contacts/")
	case "docs", "sheets", "slides":
		return "documento", api.IDDeEdicion(producto, u)
	case "drive":
		if strings.Trim(u.Path, "/") != "" {
			return "", ""
		}
		if f := q.Get("preview"); f != "" {
			return "fichero", path.Clean("/" + f)
		}
		if c := q.Get("path"); c != "" {
			return "carpeta", path.Clean("/" + c)
		}
	case "erp":
		vista, _ := api.LeerVista(u)
		return "vista", vista
	case "mail":
		hilo, _ := api.LeerHilo(u)
		return "hilo", hilo
	case "one":
		if dia, err := time.Parse(time.DateOnly, q.Get("date")); err == nil && u.Path == "/agenda" {
			return ClaseDia, dia.Format(time.DateOnly)
		}
	case "pdf":
		ap, _ := api.LeerApertura(producto, u)
		return "fichero", ap.Ref.Ruta
	case "photos":
		if album, ok := api.LeerAlbum(u); ok {
			return "album", album
		}
		ap, _ := api.LeerApertura(producto, u)
		return "foto", ap.Ref.ID
	case "rooms":
		// El identificador de un canal lleva su cuenta y puede llevar barras (Google Chat).
		return "canal", trasCamino(u, "/channels/")
	}
	return "", ""
}

// AlAbrirDocumento es AlAbrirElemento de una app de documentos: `crear` pregunta por uno
// nuevo y `abrir` abre el que llega por enlace (el Hub: `?clase=documento&id=…`).
func (l *App) AlAbrirDocumento(crear func(), abrir func(id string)) {
	l.AlAbrirElemento(func(clase, id string) {
		switch {
		case clase != ClaseAccion:
			abrir(id)
		case id == AccionCrear:
			crear()
		}
	})
}

func trasCamino(u *url.URL, camino string) string {
	id, _ := strings.CutPrefix(u.Path, camino)
	if id == u.Path {
		return ""
	}
	return id
}
