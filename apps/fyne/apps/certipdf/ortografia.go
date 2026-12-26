// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fyne.io/fyne/v2/lang"

	"git.sytue.eu/sytue/one/apps/fyne/ortografia"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// revision es con lo que se revisa la ortografía de lo que se escribe en el documento: se prueba en
// su idioma, en el de la interfaz y en el del sistema.
func (p *Pantalla) revision() ui.Revision {
	r := ui.Revision{Anadir: p.t("pdf.spell.learn"), Nada: p.t("pdf.spell.none")}
	suyo := ""
	if p.Contenido != nil {
		suyo = p.Contenido.Huella.Idioma
	}
	r.Idiomas = ortografia.Idiomas(suyo, p.Idioma, lang.SystemLocale().String())
	return r
}

// revisar señala las faltas de lo que se escribe en el campo.
func (p *Pantalla) revisar(e *ui.Entrada) {
	if p != nil {
		e.RevisarOrtografia(p.revision())
	}
}

// revisarCampo es revisar, salvo donde no se escriben palabras o quien hizo el formulario no quiere.
func (p *Pantalla) revisarCampo(e *ui.Entrada, x Campo) {
	if !x.SinCorrector && !x.Contrasena && x.Formato == nil && !x.Peine && !x.SoloLectura && !x.Calculado {
		p.revisar(e)
	}
}
