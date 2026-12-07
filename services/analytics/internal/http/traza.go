// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analyticshttp

import (
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/auditlog"
)

// ReglasDeTraza son los accesos que deja la traza de Analytics (docs/security.md
// §1.7, platform/pkg/auditlog): retirar un sitio o cambiar los eventos que mide
// —que es como se apaga la medición— y consultar sus cifras. El objetivo es el id
// del sitio; nunca un host ni una cifra. Dar de alta un sitio lo anota su handler,
// porque el id nace en él.
//
// Las consultas, una vez al día por sitio y por equipo (auditlog.Regla.UnaVezAlDia):
// el panel pide el resumen, la serie y los desgloses en cada vista, y lo que
// importa es quién miró las cifras de qué sitio y cuándo, no cuántas gráficas.
// TestReglasDeTrazaExisten comprueba que cada regla sigue casando con una ruta.
var ReglasDeTraza = []auditlog.Regla{
	{Metodo: http.MethodDelete, Ruta: "/api/v1/sites/{id}", Accion: "analytics.site.delete", Param: "id"},
	{Metodo: http.MethodPut, Ruta: "/api/v1/sites/{id}/events", Accion: "analytics.site.events.set", Param: "id"},
	{Metodo: http.MethodGet, Ruta: "/api/v1/sites/{id}/summary", Accion: "analytics.report.read", Param: "id", UnaVezAlDia: true},
	{Metodo: http.MethodGet, Ruta: "/api/v1/sites/{id}/timeseries", Accion: "analytics.report.read", Param: "id", UnaVezAlDia: true},
	{Metodo: http.MethodGet, Ruta: "/api/v1/sites/{id}/breakdown", Accion: "analytics.report.read", Param: "id", UnaVezAlDia: true},
}
