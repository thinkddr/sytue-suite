// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactshttp

import (
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/auditlog"
)

// ReglasDeTraza son los accesos que deja la traza de Contacts (docs/security.md
// §1.7, platform/pkg/auditlog): exportar la libreta (vCard o CSV) y bajar la
// ficha de un contacto. El objetivo es el id del contacto; nunca sus datos.
//
// La sincronización CardDAV del teléfono o de la libreta de escritorio se anota
// una vez al día por ruta y por equipo (auditlog.Regla.UnaVezAlDia): petición a
// petición enterraría lo que importa bajo un sondeo de cada pocos minutos, y sin
// anotarla, otro equipo sincronizando la libreta con las mismas credenciales no
// dejaba rastro. El objetivo es la ruta DAV (la libreta o la ficha), nunca sus
// datos. TestReglasDeTrazaExisten comprueba que cada regla sigue casando con una
// ruta.
var ReglasDeTraza = []auditlog.Regla{
	{Metodo: http.MethodGet, Ruta: "/api/v1/export", Accion: "export"},
	{Metodo: http.MethodGet, Ruta: "/api/v1/export-csv", Accion: "contacts.export.csv"},
	{Metodo: http.MethodGet, Ruta: "/api/v1/contacts/{id}/vcard", Accion: "contacts.contact.export", Param: "id"},
	{Metodo: "PROPFIND", Ruta: "/dav/*", Accion: "contacts.dav.list", Param: "*", UnaVezAlDia: true},
	{Metodo: "REPORT", Ruta: "/dav/*", Accion: "contacts.dav.sync", Param: "*", UnaVezAlDia: true},
	{Metodo: http.MethodGet, Ruta: "/dav/*", Accion: "contacts.dav.download", Param: "*", UnaVezAlDia: true},
}
