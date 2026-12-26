// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"image"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLosCuerposRepartidosSeGuardanSinQuedarseViejos: maquetadorDe guarda lo repartido
// (maquetaciones), pero un `:nombre:` que el catálogo de la organización acaba de dar de
// alta sale como su imagen y no como el texto de antes, y el emoji solo, que mide cero
// hasta que llega su imagen, crece al llegar.
// VISTO EN ROJO sin guardar nada, quitando olvidarMaquetaciones de PonerCatalogoOrg y
// guardando también el maquetador del emoji solo.
func TestLosCuerposRepartidosSeGuardanSinQuedarseViejos(t *testing.T) {
	lista, imagen := catalogoOrg.lista, catalogoOrg.imagen
	t.Cleanup(func() { PonerCatalogoOrg(lista); catalogoOrg.imagen = imagen })
	PonerCatalogoOrg(nil)
	var llegada image.Image
	catalogoOrg.imagen = func(string) image.Image { return llegada }
	esEmoji := func(p pieza) bool { return p.estilo == estEmojiPropio }

	const cuerpo = "hola :loro:"
	antes := maquetadorDe(cuerpo, "", nil, nil, 300)
	if maquetadorDe(cuerpo, "", nil, nil, 300) != antes {
		t.Error("el mismo cuerpo al mismo ancho se vuelve a repartir")
	}
	if slices.ContainsFunc(antes.piezas, esEmoji) {
		t.Fatal("sin catálogo, «:loro:» ya es un emoji")
	}
	PonerCatalogoOrg([]api.RoomsCustomEmoji{{Name: "loro", FileID: "f1", ContentType: "image/png"}})
	if !slices.ContainsFunc(maquetadorDe(cuerpo, "", nil, nil, 300).piezas, esEmoji) {
		t.Error("con «loro» en el catálogo, «:loro:» sigue repartido como texto")
	}

	if m := maquetadorDe(":loro:", "", nil, nil, 300); m.solo == "" || m.tamSolo.Height != 0 {
		t.Fatalf("el emoji solo sin imagen: %q, %v", m.solo, m.tamSolo)
	}
	llegada = image.NewNRGBA(image.Rect(0, 0, 64, 64))
	if m := maquetadorDe(":loro:", "", nil, nil, 300); m.tamSolo.Height == 0 {
		t.Error("el emoji solo sigue midiendo cero con su imagen ya llegada")
	}
}
