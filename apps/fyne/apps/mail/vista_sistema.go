// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"bytes"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// Las puertas al sistema, para que una prueba las sustituya.
var (
	hayVistaRapida = escritorio.HayVistaRapida
	vistaRapida    = escritorio.VistaRapida
)

// adjuntoSeVe dice si un adjunto lleva «Ver»: los de aquí y, donde hay Vista rápida, todos.
func adjuntoSeVe(nombre, tipo string) bool {
	return tipoDeVista(nombre, tipo) != vistaNinguna || hayVistaRapida()
}

// verEnElSistema enseña con la Vista rápida lo que Mail no sabe dibujar (un .docx, un
// .pages): el sistema lo pinta, no lo ejecuta. Necesita un fichero: es una copia temporal, que
// se borra al cerrarla.
func (b *Buzon) verEnElSistema(a AdjuntoVisible) {
	b.Lanzar(func() {
		ruta, borrar, err := ficheros.Temporal(nombreAdjunto(a.Adjunto), bytes.NewReader(a.Datos))
		if err == nil {
			if err = vistaRapida([]string{ruta}, 0, borrar); err != nil {
				borrar()
			}
		}
		if err != nil {
			fyne.Do(func() { b.avisar(ui.AvisoPeligro, "reader.previewFailed", nil) })
		}
	})
}
