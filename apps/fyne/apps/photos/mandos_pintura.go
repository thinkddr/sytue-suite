// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
)

// Los mandos de las herramientas que pintan (`OpcionesDePintar.tsx`): el modo, los colores, el pincel
// y lo que diga el catálogo de cada uno.

// deHerramienta es el principio del nombre de los grupos que son de la herramienta: al estrenar una
// capa, que es lo que hace el primer trazo, siguen como estaban.
const deHerramienta = "herramienta:"

// dePintar son los de la que está puesta. suyos son los que solo tiene ella.
func (t *taller) dePintar(v Vista, d Editor, uso *modoDePintar, suyos []fyne.CanvasObject) (mandos []fyne.CanvasObject) {
	op := t.pintura.op[t.puesta]
	if usos := catalogo().Pintar.Usos[t.puesta]; len(usos) > 1 {
		modos := make([]string, len(usos))
		for i, u := range usos {
			modos[i] = v.Traduce(u.Rotulo)
		}
		mandos = append(mandos, lista(v, d, v.Traduce("editor.mode"), modos, int(op["modo"]), func(i int) {
			t.ajustar(func() { t.conOpciones(map[string]float64{"modo": float64(i)}) })
		}))
	}
	mandos = append(mandos, suyos...)
	if uso.Color {
		mandos = append(mandos, t.losDosColores(v, d))
	}
	if uso.Punta {
		mandos = append(mandos, t.pinceles(v, d))
	}
	mandos = append(mandos, t.medidasDelPincel(v, d)...)
	de := mandosDeAlgo{
		id: deHerramienta, params: op, siFalta: pintando.DeEntrada(),
		al: func(params map[string]float64, _ string) { t.ajustar(func() { t.conOpciones(params) }) },
	}
	for _, g := range uso.Grupos {
		if g.Rotulo != "" {
			mandos = append(mandos, t.grupoDicho(v, deHerramienta+g.Rotulo, v.Traduce(g.Rotulo), false, func() []fyne.CanvasObject { return t.mandos(v, d, g.Mandos, de) }))
			continue
		}
		mandos = append(mandos, t.mandos(v, d, g.Mandos, de)...)
		if op["antes"] == pintando.AntesFijada && slices.ContainsFunc(g.Mandos, func(m mandoDeCapa) bool { return m.P == "antes" }) {
			mandos = append(mandos, enFlujo(0, fantasma(d, v.Traduce("editor.undoSaveNow"), func() { t.ajustar(t.fijarAhora) })))
		}
	}
	return mandos
}

// losDosColores son el de pintar y el de fondo, que se cambian uno por otro.
func (t *taller) losDosColores(v Vista, d Editor) fyne.CanvasObject {
	alReves := botonChico(iconos.Intercambiar, v.Traduce("editor.colorSwap"), t.coloresAlReves)
	alReves.Inerte = d.apagado()
	return container.NewBorder(nil, nil, nil, enMedio(alReves), ui.PilaBloques(
		ui.Bloque{Obj: t.colores(v, d, "color", v.Traduce("editor.color"), t.color, func(c [3]float64) { t.ajustar(func() { t.color = c }) }), Margen: tema.Espacio(2)},
		ui.Bloque{Obj: t.colores(v, d, "otro", v.Traduce("editor.colorBack"), t.pintura.otro, func(c [3]float64) { t.ajustar(func() { t.pintura.otro = c }) })},
	))
}

// medidasDelPincel son lo que mide y lo duro que es, si se trabaja con uno.
func (t *taller) medidasDelPincel(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	if !t.conBrocha() {
		return nil
	}
	mandos = append(mandos, t.mandoDeTamanyo(v, d))
	if t.herramienta().pinta {
		mandos = append(mandos, t.deslizador(v, d, "dureza", v.Traduce("editor.hardness"),
			escalaDe{limites: [2]float64{0, 1}, paso: 0.05, neutro: 0.4, valor: t.dureza, formato: "porciento"},
			func(x float64) { t.ajustar(func() { t.dureza = redondeado(x) }) }))
	}
	if t.herramienta().retoca && t.a != nil && t.a.lapiz.mide { // las que pintan llevan el suyo en el catálogo
		b := opcionDelEditor(textosDeLapiz.En(v.T.Locale(), textoPresion), !t.a.lapiz.igual, d.apagado(), func() {
			t.ajustar(func() { t.a.lapiz.igual = !t.a.lapiz.igual })
		})
		b.Debajo = "bg-subtle"
		mandos = append(mandos, enFlujo(0, b))
	}
	return mandos
}
