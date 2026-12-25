// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !android

package ventana

import "fyne.io/fyne/v2"

// alSistema: en iOS y en el escritorio lo hace el driver de Fyne.
func alSistema(a fyne.App, si bool) { a.Driver().SetDisableScreenBlanking(si) }
