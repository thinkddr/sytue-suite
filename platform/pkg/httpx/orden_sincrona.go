// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package httpx

import "net/http"

// CabeceraOrdenSincrona marca una orden de servicio a servicio que quien la manda
// todavía no ha decidido: espera la respuesta y, si no llega un sí, no cambia nada
// por su lado y lo compensa. Quien la recibe puede deshacer entonces lo que dejó a
// medias, porque nadie va a reintentar esa orden.
//
// Quien la manda solo la pone cuando de verdad compensa un fallo: Sytue ID, en la
// revocación de una cuenta, solo si está activa (store.suspendExternalAccount).
// Y quien la recibe no deshace lo que una orden decidida dio por hecho mientras
// tanto: Rooms no deshace una marca sobre la que cedió una retirada del outbox
// (store.cedeSobreMarca).
//
// Sin ella, la orden ya está decidida —sale de un outbox y se reintentará hasta
// que se confirme— y lo dejado a medias se mantiene. También es lo que llega de un
// llamante anterior a la cabecera: así, en un despliegue gradual, ninguno de los
// dos lados abre nada que antes no abriera.
//
// Va en una cabecera y no en el cuerpo porque los receptores decodifican el cuerpo
// con DecodeJSON, que rechaza los campos que no conoce: un receptor anterior
// contestaría 400 a todas las órdenes de un llamante nuevo.
//
// La usa Sytue ID al revocar el acceso a Matrix (store.applyExternalRevocation y
// http.RoomsAccessGuard), y Rooms al recibirla (store.OrdenSincrona).
const CabeceraOrdenSincrona = "X-Sytue-Orden-Sincrona"

// valorOrdenSincrona es el único valor que cuenta: cualquier otro se lee como una
// orden decidida, que es lo seguro.
const valorOrdenSincrona = "1"

// MarcarOrdenSincrona pone la cabecera en una petición que se va a mandar.
func MarcarOrdenSincrona(r *http.Request) {
	r.Header.Set(CabeceraOrdenSincrona, valorOrdenSincrona)
}

// EsOrdenSincrona dice si una petición recibida es una orden sin decidir.
func EsOrdenSincrona(r *http.Request) bool {
	return r.Header.Get(CabeceraOrdenSincrona) == valorOrdenSincrona
}
