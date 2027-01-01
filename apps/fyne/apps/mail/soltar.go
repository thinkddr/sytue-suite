// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Soltar es soltar texto sobre el redactor abierto: entra en destinatarios (Para, Cc, Cco),
// en el asunto o en el cuerpo, por donde cae, como en la web. Sin redactor, o fuera de esos
// campos, no hace nada y devuelve false. `pos` es absoluta en el lienzo, la de `soltar.Soltado`.
func (b *Buzon) Soltar(texto string, pos fyne.Position) bool {
	rd := b.redaccion
	if !b.redactando() || rd.r == nil || rd.r.Bloqueado {
		return false
	}
	if rd.r.para.soltar(texto, pos) || (rd.r.verCc && (rd.r.cc.soltar(texto, pos) || rd.r.cco.soltar(texto, pos))) {
		return true
	}
	// El cuerpo pasado su tope se desplaza: lo que cae fuera de lo que se VE no es suyo.
	a, t := fyne.CurrentApp().Driver().AbsolutePositionForObject(rd.r.cuerpo), rd.r.cuerpo.Size()
	enCuerpo := pos.X >= a.X && pos.Y >= a.Y && pos.X < a.X+t.Width && pos.Y < a.Y+t.Height
	zona, ok := rd.r.rico.Zona().(fyne.CanvasObject)
	return (enCuerpo && ok && ui.SoltarEnCampo(zona, texto, pos)) || ui.SoltarEnCampo(rd.r.asunto, texto, pos)
}
