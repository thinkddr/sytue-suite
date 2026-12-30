// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build race

package mail

// conRaza dice si los tests corren con `-race`, como en Photos y Cast: pintar una pantalla entera
// cuesta ahí unas diez veces más. Con él, el barrido de capturas abre todas las pantallas pero
// solo en el teléfono y en claro; entero corre sin él, en el mismo trabajo de ci-desktop.
const conRaza = true
