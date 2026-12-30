// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build race

package notes

// conRaza dice si los tests corren con `-race`. Pintar punto a punto cuesta ahí decenas de veces
// más, así que lo que tarda no dice nada de la aplicación: los correos retorcidos se leen y se
// pintan igual, y su plazo se exige sin él, en el mismo trabajo de ci-desktop.
const conRaza = true
