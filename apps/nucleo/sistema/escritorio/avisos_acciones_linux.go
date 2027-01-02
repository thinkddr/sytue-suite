// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"slices"

	"github.com/godbus/dbus/v5"
)

// accionesDeAviso pregunta al servidor de avisos, cada vez: se puede cambiar de uno a otro
// con la app abierta, y al iniciar sesión la app puede llegar antes que él.
func accionesDeAviso() (botones, texto bool) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return false, false
	}
	return capacidades(conn)
}

func capacidades(conn *dbus.Conn) (botones, texto bool) {
	var c []string
	if llamar(conn.Object(avisosNombre, avisosRuta), avisosNombre+".GetCapabilities").Store(&c) != nil {
		return false, false
	}
	botones = slices.Contains(c, "actions")
	return botones, botones && slices.Contains(c, accionRespuesta)
}

// botonesGtk son los `buttons` de `org.gtk.Notifications` y del portal, que los escriben
// igual: la acción de seguir el aviso, con el enlace que dice qué botón es.
func botonesGtk(enlace string, a []Accion) []map[string]dbus.Variant {
	a = sinRespuesta(accionesOfrecidas(a))
	r := make([]map[string]dbus.Variant, 0, len(a))
	for _, x := range a {
		r = append(r, map[string]dbus.Variant{
			"label":  dbus.MakeVariant(x.Titulo),
			"action": dbus.MakeVariant("app." + accionAviso),
			"target": dbus.MakeVariant(EnlaceDeAccion(enlace, x.ID)),
		})
	}
	return r
}

// avisoGtk es el aviso entero, que es el mismo para los dos.
func avisoGtk(a Aviso, clave string) map[string]dbus.Variant {
	enlace := EnlaceDeAviso(a.Esquema, clave, a.Destino)
	r := map[string]dbus.Variant{
		"title":                 dbus.MakeVariant(a.Titulo),
		"body":                  dbus.MakeVariant(a.Cuerpo),
		"default-action":        dbus.MakeVariant("app." + accionAviso),
		"default-action-target": dbus.MakeVariant(enlace),
	}
	if a.Canal.Alta {
		r["priority"] = dbus.MakeVariant("high")
	}
	if b := botonesGtk(enlace, a.Acciones); len(b) > 0 {
		r["buttons"] = dbus.MakeVariant(b)
	}
	return r
}
