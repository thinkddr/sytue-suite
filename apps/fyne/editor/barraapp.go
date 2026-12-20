// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # El armazón del editor
//
// En la web (`EditorLayout.tsx` + `EditorHeader.tsx`), por debajo de `md` (768 px) el
// propio editor mantiene su cabecera compacta de 52 px con volver, título editable y las
// acciones rápidas del producto, mientras la cinta y el carril se esconden. Por eso el
// armazón se monta con `SinBarraMovil = true` y nunca añade una segunda barra encima.

// Montado es lo que la app pone en su ventana: el marco dentro del armazón sin barra
// móvil duplicada. Siempre el mismo objeto, para que la app lo pueda comparar con lo que
// enseña.
func (m *Marco) Montado() fyne.CanvasObject {
	if m.arm == nil {
		m.arm = ui.NuevoArmazon(m)
		m.arm.SinBarraMovil = true
	}
	return m.arm
}
