// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Los dos trazados de `icons.tsx` que el catálogo de iconos aún no trae.
const (
	TrazoListaCasillas = "M4.5 4.5h4a.5.5 0 0 1 .5.5v4a.5.5 0 0 1-.5.5h-4A.5.5 0 0 1 4 9V5a.5.5 0 0 1 .5-.5Z M5.3 7l1 1 1.6-1.9 M4.5 14.5h4a.5.5 0 0 1 .5.5v4a.5.5 0 0 1-.5.5h-4A.5.5 0 0 1 4 19v-4a.5.5 0 0 1 .5-.5Z M12 7h8 M12 17h8"
	TrazoMarkdown      = "M8 5 6.5 19 M13.5 5 12 19 M4.5 9.5h11 M4 14.5h11 M18.5 3.5v4 M16.5 5.5h4"
)

// ConTrazo cambia el icono del botón por un trazado suelto.
func (b *BotonCinta) ConTrazo(d string) *BotonCinta {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b.Glifo = iconos.TrazoDeRuta(d, IconoBotonCinta, tema.Color("text-muted", v))
	return b
}

// claveAutoformato es la de `sytue.docs.autoformato` en el almacén por persona.
const claveAutoformato = "sytue-docus-autoformato"

// autoformatoApagado manda mientras no haya dónde guardarlo.
var autoformatoApagado bool

// AutoformatoActivo dice si el autoformato Markdown al escribir está encendido. Lo está salvo
// que quien escribe lo apagara.
func AutoformatoActivo() bool {
	if Personal == nil {
		return !autoformatoApagado
	}
	return Personal.Leer(claveAutoformato) != "0"
}

// FijarAutoformato lo recuerda en este equipo.
func FijarAutoformato(activo bool) {
	autoformatoApagado = !activo
	if Personal == nil {
		return
	}
	valor := "0"
	if activo {
		valor = ""
	}
	Personal.Poner(claveAutoformato, valor)
}
