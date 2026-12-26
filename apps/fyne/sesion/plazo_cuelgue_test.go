// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import "time"

// plazoCuelgue es cuánto espera una prueba a algo que, si falla, no ocurre NUNCA
// (un cerrojo que nadie suelta, una gorrutina que no para). No mide rapidez: solo
// evita que la prueba se quede colgada, así que va holgado. Con 1 s,
// TestPrivateWorkLeasePreservesRefreshAndRejectsAnotherAccount cayó el 21-12-2026
// en un runner con el disco cargado, donde el paquete tardó 334 s: guardar la
// sesión escribe a disco y aquí lleva milisegundos.
const plazoCuelgue = 30 * time.Second
