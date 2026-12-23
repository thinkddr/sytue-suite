// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestElPasoDeEtapaEsUnVerbo: el botón de la etapa siguiente dice «Pasar a Confirmado»
// y no «Confirmado» (`form.moveTo` en ErpApp.tsx). A secas, en primario junto a «Etapa:
// Borrador», se leía como el estado actual y contradecía a la barra. Las etapas de la
// barra siguen con su nombre: ahí SÍ son estados.
func TestElPasoDeEtapaEsUnVerbo(t *testing.T) {
	r := facturasArnes().Registros[1] // borrador
	f := NuevaFicha(traductor(t), facturaArnes(), &r, nil, nil)
	f.EstadoActual = "borrador"
	obj, _ := f.barraEstado(tema.Claro)
	b := obj.(*fyne.Container).Layout.(*barraEstado)
	var textos []string
	for _, p := range b.acciones {
		if bt, ok := p.obj.(*ui.Boton); ok {
			textos = append(textos, bt.Texto)
		}
	}
	if !slices.Contains(textos, "Pasar a Confirmado") {
		t.Errorf("las acciones dicen %q y el paso siguiente es «Pasar a Confirmado»", textos)
	}
	var etapas []string
	for _, p := range b.etapas {
		if e, ok := p.obj.(*Etapa); ok {
			etapas = append(etapas, e.Rotulo)
		}
	}
	if !slices.Contains(etapas, "Confirmado") {
		t.Errorf("las etapas dicen %q y siguen siendo los estados", etapas)
	}
}
