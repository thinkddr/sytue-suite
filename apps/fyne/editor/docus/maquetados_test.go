// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
)

// olvidarMaquetados vacía lo guardado: para medir y comparar contra maquetar de cero.
func olvidarMaquetados() {
	maquetados.Lock()
	maquetados.hechos = nil
	maquetados.Unlock()
}

// TestLosParrafosGuardadosSonLosDeMaquetarDeNuevo: con lo ya maquetado guardado, cada
// cambio da las mismas líneas que maquetar de cero, incluso cuando el texto no cambia. Los
// casos son una cursiva que pasa a negrita, otro ancho, y una imagen que flota y aparta a
// un párrafo que no se ha tocado. El párrafo intacto se reutiliza, sin rehacerlo.
// VISTO EN ROJO comparando solo el texto en `es` (la negrita salía con las piezas en
// cursiva), sin mirar lo que flota (el párrafo de al lado de la imagen salía a todo el
// ancho) y sin guardar nada (el párrafo intacto se rehacía).
func TestLosParrafosGuardadosSonLosDeMaquetarDeNuevo(t *testing.T) {
	t.Cleanup(olvidarMaquetados)
	src := pngLleno(t, 10, 5, color.NRGBA{R: 200, A: 255})
	img := `<img src="` + src + `" data-wrap="square" data-w="100" data-h="50" data-sytue-image="">`
	antes := `<p>Uno</p><p>` + largo + `</p><p>Tres con <em>cursiva</em></p>`

	olvidarMaquetados()
	primera, _ := maquetar(rico.Parse(antes).Bloques(), 600)
	otra, _ := maquetar(rico.Parse(antes).Bloques(), 600)
	if len(primera[1].lineas) < 2 || &primera[1].lineas[0] != &otra[1].lineas[0] {
		t.Fatalf("el párrafo intacto se ha vuelto a maquetar (%d líneas)", len(primera[1].lineas))
	}

	type lineas struct {
		y, alto, izq, ancho float32
		largo               int
		lineas              []linea
	}
	de := func(c caja) lineas { return lineas{c.y, c.alto, c.izq, c.ancho, c.largo, c.lineas} }
	for _, caso := range []struct {
		nombre, html string
		ancho        float32
	}{
		{"igual", antes, 600},
		{"negrita", `<p>Uno</p><p>` + largo + `</p><p>Tres con <strong>cursiva</strong></p>`, 600},
		{"otro ancho", antes, 420},
		{"flota", `<p>` + img + `</p><p>` + largo + `</p><p>Tres con <em>cursiva</em></p>`, 600},
	} {
		// Lo guardado es lo de antes del cambio, como al escribir.
		olvidarMaquetados()
		maquetar(rico.Parse(antes).Bloques(), 600)
		bloques := rico.Parse(caso.html).Bloques()
		guardadas, altoG := maquetar(bloques, caso.ancho)
		olvidarMaquetados()
		nuevas, altoN := maquetar(bloques, caso.ancho)
		if altoG != altoN {
			t.Errorf("%s: mide %g con lo guardado y %g de cero", caso.nombre, altoG, altoN)
		}
		for i := range nuevas {
			if !guardable(bloques[i]) {
				continue
			}
			if g, n := de(guardadas[i]), de(nuevas[i]); !reflect.DeepEqual(g, n) {
				t.Errorf("%s: el bloque %d con lo guardado es\n%+v\ny de cero\n%+v", caso.nombre, i, g, n)
			}
		}
	}
}
