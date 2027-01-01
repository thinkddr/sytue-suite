// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build race

package ui

// conRaza dice si los tests corren con `-race`, como en Cast, Notes y Photos: los
// barridos puros de píxeles y desenfoque gaussiano sin concurrencia se ejecutan en
// la pasada sin `-race` de `validar-fyne-ui` para no multiplicar por diez el rasterizador.
const conRaza = true
