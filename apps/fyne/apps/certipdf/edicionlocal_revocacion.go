// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// AjusteRevocacion es si la persona quiere que, al verificar, la revocación que el PDF no
// trae se pregunte en línea a quien emitió el certificado (OCSP, CRL; ADR 0093). Apagado
// mientras no lo encienda: verificar no sale a la red sin que ella lo pida.
type AjusteRevocacion struct {
	Leer  func() bool
	Poner func(bool)
}

// revocacionEncendida dice si la persona encendió la consulta en línea.
func (p *Pantalla) revocacionEncendida() bool {
	return p.Revocacion != nil && p.Revocacion.Leer()
}

// notaRevocacion es lo que el panel «Firmas» dice de la revocación antes de verificar:
// que no se consulta, o que se pregunta en línea si el documento no la trae.
func (p *Pantalla) notaRevocacion() string {
	if p.revocacionEncendida() {
		return p.propio("revocaActiva")
	}
	return p.propio("revocacion")
}

// ajustesRevocacion es el apartado de la revocación en línea en los Ajustes: la casilla,
// y qué viaja y qué pasa si no contesta nadie.
func (p *Pantalla) ajustesRevocacion(aj *AjusteRevocacion) []fyne.CanvasObject {
	casilla := widget.NewCheck(p.propio("revocaLinea"), nil)
	casilla.SetChecked(aj.Leer())
	// Después de SetChecked: poner el estado guardado no es un cambio de la persona.
	casilla.OnChanged = aj.Poner
	return []fyne.CanvasObject{
		tituloAjustes(p.propio("revocaTitulo")),
		casilla,
		notaAjustes(p.propio("revocaAyuda")),
	}
}
