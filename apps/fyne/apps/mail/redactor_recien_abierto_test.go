// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Con «reducir movimiento» no hay animación de entrada que recoloque el cuerpo: salía con
// ancho 0, más abajo y sin el aro.
func TestElCuerpoRecienAbiertoOcupaSuSitio(t *testing.T) {
	ui.SinMovimiento = true
	t.Cleanup(func() { ui.SinMovimiento = false })
	b, _, _ := ventanaConTodas(t, servicioParaMirar(t))
	b.ConFormato()
	b.abrirRedactor(Borrador{Para: "ana@example.org, ", Asunto: "Obra", Cuerpo: "Hola"})
	r := b.redaccion.r
	zona, es := r.rico.Zona().(fyne.CanvasObject)
	if !es {
		t.Fatal("la zona no es un objeto")
	}
	if quiero := r.cuerpo.Size().Width - 2*anilloCuerpo; zona.Size().Width != quiero || zona.Position().Y != anilloCuerpo {
		t.Fatalf("zona en %v con %v; quería %v de ancho y %v arriba", zona.Position(), zona.Size(), quiero, anilloCuerpo)
	}
}
