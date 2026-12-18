// SPDX-License-Identifier: Apache-2.0

package soltarfuente

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El aviso de la administración es otro tipo, con la marca del producto y un
// título que dice quién lo hizo: contado como el de la dueña parecería que lo
// hizo la persona.
//
// VISTO EN ROJO (2026-12-13): dejando el tipo de Aviso (TipoAviso), el aviso de
// la consola salía como «security.storage.released».
func TestAvisoDeAdministracion(t *testing.T) {
	n := AvisoDeAdministracion(storage.Scope{Tenant: "acme", Subject: "ana", Product: "drive"})
	if n.Type != TipoAvisoAdministracion || n.Params["name"] != "Sytue Drive" || n.Source != "drive" {
		t.Fatal("aviso de la administración", n)
	}
	if !strings.Contains(n.Title, "administración") || !strings.Contains(n.Title, "Sytue Drive") {
		t.Fatal("el título no dice quién lo hizo", n.Title)
	}
	if Nombre("hub") != "Sytue One" || Nombre("otro") != "otro" {
		t.Fatal("Nombre", Nombre("hub"), Nombre("otro"))
	}
}
