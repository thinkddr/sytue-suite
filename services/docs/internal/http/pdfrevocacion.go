// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/ssrfhttp"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// plazoRevocacion es el del cliente; el motor acota además cada petición (5 s) y
// el documento entero (15 s).
const plazoRevocacion = 5 * time.Second

// NuevaRevocacionEnLinea monta la consulta de revocación en línea del servicio
// (SYTUE_DOCS_FIRMA_REVOCACION_EN_LINEA, ADR 0093). Las direcciones las pone el
// PDF, es decir, quien lo sube, así que va detrás de la barrera SSRF de la suite:
// ssrfhttp.ValidateURL resuelve el host y exige IP públicas antes de cada petición
// y de cada salto, y su dialer las vuelve a validar al conectar, sin volver a
// resolver (cierra el rebinding). El motor añade http(s), puertos 80 y 443, dos
// saltos, plazos, tamaños y presupuesto por documento.
func NuevaRevocacionEnLinea() *domain.RevocacionEnLinea {
	return revocacionEnLinea(nil)
}

// revocacionEnLinea admite otros puertos: los de httptest en las pruebas.
func revocacionEnLinea(puertos []int) *domain.RevocacionEnLinea {
	return domain.NuevaRevocacionEnLinea(domain.OpcionesRevocacionEnLinea{
		// ssrfhttp cuenta peticiones (tres = dos saltos); el tope de verdad lo pone
		// el motor, que además repasa sus reglas y la barrera en cada salto.
		Cliente:    ssrfhttp.NewClient(plazoRevocacion, 3),
		ValidarURL: ssrfhttp.ValidateURL,
		Puertos:    puertos,
	})
}
