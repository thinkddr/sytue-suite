// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/json"
	"log/slog"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Los mandos de las herramientas de retocar
//
// Clonar, corregir, el dedo y licuar (`OpcionesDeHerramienta.tsx`).

// deRetoque es el principio del nombre de los suyos.
const deRetoque = "retoque:"

// topeDeMalla es lo que se lee de un fichero de malla: una receta no pesa más.
const topeDeMalla = 1 << 20

// correctorPuesto es el de la herramienta de corregir.
func (t *taller) correctorPuesto() corrector {
	todos := catalogo().Retoque.Correctores
	for _, c := range todos {
		if c.ID == t.op.corrector {
			return c
		}
	}
	return todos[0]
}

// pistaDe es lo que hay que saber de la que está puesta, según cómo se vaya a usar.
func (t *taller) pistaDe(h herramienta) string {
	uso := t.usoDePintar()
	switch {
	case uso != nil:
		return uso.Pista
	case h.id == herramientaMedir && t.ayuda.medir.modo == medirArea:
		return "editor.measureAreaHint"
	case t.corrigiendo(correctorParche) && t.op.parche == parcheCopiar:
		return "editor.patchCopyHint"
	case t.deUnSitio():
		return "editor.cloneHint"
	case h.id == herramientaCorregir:
		return t.correctorPuesto().Pista
	}
	return h.pista
}

// deRetocar son los de la que está puesta, hasta el tamaño del pincel.
func (t *taller) deRetocar(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	switch t.puesta {
	case herramientaCorregir:
		todos := catalogo().Retoque.Correctores
		opciones := make([]conRotulo, len(todos))
		for i, c := range todos {
			opciones[i] = conRotulo{ID: c.ID, Rotulo: c.Rotulo}
		}
		poner(listaDe(v, d, "editor.mode", opciones, t.op.corrector, t.otroCorrector))
	case herramientaLicuar:
		poner(lista(v, d, v.Traduce("editor.mode"), rotulosDe(v, catalogo().Licuar), t.modo, func(i int) {
			t.ajustar(func() { t.modo = i })
		}))
	}
	if t.puesta == herramientaLicuar || t.puesta == herramientaDedo {
		poner(t.deslizador(v, d, "fuerza", v.Traduce("editor.strength"),
			escalaDe{limites: [2]float64{0.05, 1}, paso: 0.05, neutro: 0.8, valor: t.fuerza, formato: "porciento"},
			func(x float64) { t.ajustar(func() { t.fuerza = redondeado(x) }) }))
	} else if !t.corrigiendo(correctorRellenar) {
		poner(t.deCopiar(v, d)...)
	}
	if t.deUnSitio() && t.origen != nil {
		poner(enFlujo(0, fantasma(d, v.Traduce("editor.cloneSource"), func() { t.ajustar(t.olvidarOrigen) })))
	}
	return mandos
}

// otroCorrector cambia de manera de corregir. Lo elegido se suelta, salvo la capa en la que se está
// retocando.
func (t *taller) otroCorrector(id string) {
	if t.editor() == nil {
		return
	}
	t.op.corrector = id
	t.olvidarOrigen()
	if e := t.a.ed; !arbol.EnRetoque(model.Receta(e.receta), e.capaElegida) {
		e.elegir()
	}
	t.a.pintarEditor()
}

// deCopiar es de dónde copian clonar y corregir, y cómo llega lo copiado.
func (t *taller) deCopiar(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	switch {
	case t.corrigiendo(correctorPincel):
		cual := 0
		if t.op.aMano {
			cual = 1
		}
		poner(lista(v, d, v.Traduce("editor.copySource"), rotulosDe(v, []string{"editor.sourceAuto", "editor.sourcePicked"}), cual, func(i int) {
			t.ajustar(func() {
				t.olvidarOrigen()
				t.op.aMano = i == 1
			})
		}))
	case t.corrigiendo(correctorParche):
		parches := catalogo().Retoque.Parches
		rotulos, elegido := make([]string, len(parches)), 0
		for i, p := range parches {
			if rotulos[i] = v.Traduce(p.Rotulo); p.ID == t.op.parche {
				elegido = i
			}
		}
		s := ui.NuevoSegmentado(v.Traduce("editor.patch"), rotulos, func(i int) { t.ajustar(func() { t.op.parche = parches[i].ID }) })
		s.Rejilla, s.Elegida = len(parches), elegido
		poner(s)
	}
	if t.deUnSitio() {
		poner(enFlujo(0, t.opcion(v, d, "editor.sourceAligned", &t.op.alineado)))
	}
	suyos := catalogo().Retoque.Corregir
	if t.puesta == herramientaClonar {
		suyos = catalogo().Retoque.Clonar
	}
	poner(t.grupo(v, "editor.copiedLook", false, func() []fyne.CanvasObject {
		return t.mandos(v, d, suyos, mandosDeAlgo{id: deRetoque, params: t.op.mandos, siFalta: catalogo().DeOficio, al: t.ponerMandos})
	}))
	if t.puesta == herramientaClonar {
		b := ui.NuevoBoton(v.Traduce("editor.cloneFromPhoto"), func() { t.elegirFoto(paraClonar) }).
			Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Imagen, 0)
		b.Inerte = d.apagado()
		poner(enFlujo(0, b))
	}
	return mandos
}

// ---- La malla ----

// deLaMalla es lo que es de toda ella: cómo empuja el pincel, verla, lo congelado, cuánta queda y
// guardarla.
func (t *taller) deLaMalla(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	var pasos []api.PasoReceta
	if !d.apagado() && t.a != nil && t.a.ed != nil {
		pasos, _ = t.tanda()
	}
	conMalla := func(rotulo string, al func()) fyne.CanvasObject {
		b := ui.NuevoBoton(v.Traduce(rotulo), al).Con(ui.Fantasma, ui.TallaSM)
		b.Inerte = d.apagado() || len(pasos) == 0
		return b
	}
	for _, m := range catalogo().Mandos[model.PasoLicuar] {
		if m.P == "perfil" {
			mandos = append(mandos, t.mandoDe(v, d, m, mandosDeAlgo{id: deRetoque, params: t.op.mandos, al: t.ponerMandos}))
		}
	}
	mandos = append(mandos, enFlujo(tema.Espacio(1), t.opcion(v, d, "editor.meshShow", &t.verMalla),
		fantasma(d, v.Traduce("editor.freezeAll"), func() { t.alHielo(model.LicuarCongelarTodo) }),
		conMalla("editor.freezeInvert", func() { t.alHielo(model.LicuarInvertirHielo) })))
	if len(pasos) > 0 {
		mandos = append(mandos, t.mandoDe(v, d, catalogo().Malla, mandosDeAlgo{
			id: deRetoque, params: map[string]float64{"malla": cuantaMalla(pasos)}, siFalta: map[string]float64{"malla": 1},
			al: func(x map[string]float64, _ string) { t.conMalla(redondeado(x["malla"])) },
		}))
	}
	return append(mandos, enFlujo(tema.Espacio(1),
		conMalla("editor.meshSave", func() { t.guardarMalla(pasos) }),
		fantasma(d, v.Traduce("editor.meshLoad"), t.abrirMalla)))
}

// Una malla en un fichero es una receta con sus pasos solos: valen las mismas reglas.

func (t *taller) guardarMalla(pasos []api.PasoReceta) {
	datos, err := json.MarshalIndent(model.Receta{Version: model.VersionReceta, Pasos: pasos}, "", " ")
	if err != nil {
		slog.Error("photos: la malla no se deja escribir", "error", err)
		return
	}
	t.aUnFichero(t.a.v.Traduce("editor.meshSave"), t.a.v.Traduce("editor.liquify"), datos)
}

func (t *taller) abrirMalla() {
	t.delFichero(func(ruta string) func() {
		pasos := mallaDeFichero(ruta)
		return func() {
			if pasos == nil {
				t.avisar("editor.meshBad")
				return
			}
			t.a.ed.aviso = ""
			t.otraMalla(pasos)
		}
	})
}

// mallaDeFichero son sus pasos; nil si no es una.
func mallaDeFichero(ruta string) []api.PasoReceta {
	datos, vale := leerHasta(ruta, topeDeMalla)
	if !vale {
		return nil
	}
	var r model.Receta
	if err := json.Unmarshal(datos, &r); err != nil || r.Valida() != nil {
		return nil
	}
	for _, p := range r.Pasos {
		if p.Tipo != model.PasoLicuar {
			return nil
		}
	}
	return r.Pasos
}
