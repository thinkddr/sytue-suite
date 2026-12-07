// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build !(darwin && tienda)

package sesion

// vueltaPorEsquema: fuera de la Mac App Store el escritorio vuelve al servidor efímero de
// loopback (vuelta_tienda.go cuenta por qué la tienda no) y el móvil, por su esquema.
const vueltaPorEsquema = false
