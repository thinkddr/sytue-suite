// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestElTituloDeDocumentosVuelveAlEnsanchar: la cabecera de «Documentos» recortaba
// desde lo que había pintado. Colocada primero estrecha —el tamaño de arranque de la
// ventana—, el título se quedaba en «» y a 1280 seguía sin él (auditoría del
// 2026-12-20, documentos-1280).
// VISTO EN ROJO (2026-12-20) con `ui.Truncar(c.titulo, c.titulo.Text, …)`.
func TestElTituloDeDocumentosVuelveAlEnsanchar(t *testing.T) {
	test.NewTempApp(t)
	tr := traductor(t)
	d := NuevaVistaDocumentos(tr)
	d.Fase, d.Ventana = Exito, 1280
	cab := d.cabecera(tema.Claro).(*fyne.Container)
	cab.Resize(fyne.NewSize(60, cab.MinSize().Height))
	cab.Resize(fyne.NewSize(1280, cab.MinSize().Height))
	quiero := map[string]bool{tr.T("docs.title", nil): false, tr.T("docs.subtitle", nil): false}
	for _, o := range cab.Objects {
		if tx, ok := o.(*canvas.Text); ok {
			if _, esta := quiero[tx.Text]; esta {
				quiero[tx.Text] = true
			}
		}
	}
	for texto, visto := range quiero {
		if !visto {
			t.Errorf("a 1280, tras pasar por 60, la cabecera no dice %q entero", texto)
		}
	}
}
