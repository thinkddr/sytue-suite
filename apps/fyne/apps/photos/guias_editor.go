// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Poner, llevar y quitar guías con el puntero, y mover el cero de las reglas (`useGuias.ts`). Mientras se
// arrastra no se toca la receta: al soltar queda en un solo cambio, y una guía que se saca de la foto se
// quita.

// Lo que se lleva: una vertical, que se mueve a lo ancho, una horizontal o el cero de las reglas.
const (
	guiaVertical   = 0
	guiaHorizontal = 1
	elCero         = 2
	// guiaNueva es la que se está poniendo, y primeraGuia, la primera de las que se cogen, contando
	// desde cero a partir de ahí.
	guiaNueva   = -1
	primeraGuia = 2000
)

type guiaLlevada struct {
	que, i int
	en     punto
	// movida es que ya se ha ido de donde se cogió: un toque no cambia nada.
	movida bool
}

// guiaPuesta es una de las que se ven: a qué parte del ancho o del alto va, y cómo se dice.
type guiaPuesta struct {
	eje, i  int
	en      float64
	rotulo  string
	mide    string
	llevada bool
}

func deCualEje(a *model.Ayudas, eje int) *[]float64 {
	if eje == guiaVertical {
		return &a.Verticales
	}
	return &a.Horizontales
}

func fueraDeLaFoto(v float64) bool { return v < 0 || v > 1 }

// guiaEnMano es la que se está llevando, o nil.
func (t *taller) guiaEnMano() *guiaLlevada {
	if t.gesto == nil {
		return nil
	}
	return t.gesto.guia
}

// elCeroDe es dónde queda el de las reglas.
func (t *taller) elCeroDe() punto {
	if g := t.guiaEnMano(); g != nil && g.que == elCero {
		return g.en
	}
	q := t.lasAyudas().Params
	return punto{q["origenx"], q["origeny"]}
}

// lasGuias son las de la foto, con la que se está llevando en su sitio de ahora.
func (t *taller) lasGuias() (todas []guiaPuesta) {
	a, m, cero, g := t.lasAyudas(), t.enQue(), t.elCeroDe(), t.guiaEnMano()
	poner := func(eje, i int, en float64, llevada bool) {
		if fueraDeLaFoto(en) {
			return
		}
		x := guiaPuesta{eje: eje, i: i, en: en, llevada: llevada}
		x.mide = m.largo(t.a.v.T.Locale(), (en-cero[eje])*[2]float64{float64(m.hoja.X), float64(m.hoja.Y)}[eje], eje)
		x.rotulo = t.a.v.Traduce(rotuloDeGuia(eje)) + ": " + x.mide
		todas = append(todas, x)
	}
	for eje := range 2 {
		enMano := g != nil && g.que == eje && g.movida
		for i, en := range *deCualEje(&a, eje) {
			if suya := enMano && g.i == i; suya {
				poner(eje, i, g.en[eje], true)
			} else {
				poner(eje, i, en, false)
			}
		}
		if enMano && g.i == guiaNueva {
			poner(eje, guiaNueva, g.en[eje], true)
		}
	}
	return todas
}

func rotuloDeGuia(eje int) string {
	if eje == guiaVertical {
		return "editor.guideVertical"
	}
	return "editor.guideHorizontal"
}

// situarGuia pone una, o la lleva a otro sitio si ya está.
func (t *taller) situarGuia(eje, i int, en float64, clave string) {
	t.conAyudas(clave, func(a *model.Ayudas) {
		switch suyas := deCualEje(a, eje); {
		case i >= 0 && i < len(*suyas):
			(*suyas)[i] = preciso(en)
		case i == guiaNueva && len(*suyas) < model.MaxGuias:
			*suyas = append(*suyas, preciso(en))
		}
	})
}

func (t *taller) quitarGuia(eje, i int) {
	t.conAyudas("", func(a *model.Ayudas) {
		if suyas := deCualEje(a, eje); i >= 0 && i < len(*suyas) {
			*suyas = slices.Delete(*suyas, i, i+1)
		}
	})
}

func (t *taller) quitarGuias() {
	t.conAyudas("", func(a *model.Ayudas) { a.Verticales, a.Horizontales = nil, nil })
}

func (t *taller) ponerElCero(en punto) {
	t.sinCeros("", map[string]float64{"origenx": preciso(en[0]), "origeny": preciso(en[1])})
}

// ---- Con el puntero ----

// cogerGuia es pulsar en una: con Alt se quita, y con Ctrl o Cmd se deja otra donde se suelte.
func (t *taller) cogerGuia(g *gesto, cual int) bool {
	puestas := t.lasGuias()
	if cual < 0 || cual >= len(puestas) {
		return false
	}
	x := puestas[cual]
	if altPulsada() {
		t.quitarGuia(x.eje, x.i)
		return false
	}
	g.guia = &guiaLlevada{que: x.eje, i: x.i}
	if conCtrl() {
		g.guia.i = guiaNueva
	}
	t.gesto = g
	return true
}

// empezarEnLaRegla es sacar de una regla una guía, o de su esquina, el cero.
func (t *taller) empezarEnLaRegla(que int) bool {
	e := t.editor()
	if e == nil || t.gesto != nil {
		return false
	}
	t.gesto = &gesto{antes: e.receta, elegida: e.elegidas(), n: -1, guia: &guiaLlevada{que: que, i: guiaNueva}}
	return true
}

func (t *taller) llevarGuia(g *guiaLlevada, p punto) {
	g.movida = true
	switch {
	case g.que == elCero:
		g.en = t.punto(p, comoVa{sinCero: true})
	case mayusPulsada(): // a las marcas de su regla
		m, cero, escala := t.enQue(), t.elCeroDe(), t.escala()
		lado := [2]float64{float64(m.hoja.X), float64(m.hoja.Y)}[g.que]
		g.en[g.que] = ayudas.ALaMarca(p[g.que]*lado, cero[g.que]*lado, m.unidadEn(g.que), m.compas(g.que, escala)) / lado
	default:
		g.en = t.punto(p, comoVa{ejes: &[2]bool{g.que == guiaVertical, g.que == guiaHorizontal}, sinGuias: true})
	}
	t.a.pintarEncima()
}

// dejarGuia es soltarla: fuera de la foto se quita, si estaba.
func (t *taller) dejarGuia(g *guiaLlevada) {
	switch {
	case !g.movida:
	case g.que == elCero:
		t.ponerElCero(g.en)
	case !fueraDeLaFoto(g.en[g.que]):
		t.situarGuia(g.que, g.i, g.en[g.que], "")
	default:
		t.quitarGuia(g.que, g.i)
	}
}

// ---- Con el teclado ----

// teclaEnGuia es de la que tiene el foco: las flechas la mueven un píxel —diez, a zancadas— por donde se
// mueve, y Suprimir la quita.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay seis con sentido.
func (t *taller) teclaEnGuia(cual int, k fyne.KeyName, deLargo bool) {
	puestas := t.lasGuias()
	if t.editor() == nil || cual >= len(puestas) {
		return
	}
	x, m := puestas[cual], t.enQue()
	paso := 1.0
	if deLargo {
		paso = 10
	}
	lleva := func(eje int, cuanto float64) {
		if eje == x.eje {
			lado := [2]int{m.hoja.X, m.hoja.Y}[eje]
			t.situarGuia(eje, x.i, acotado(x.en+cuanto/float64(lado), 0, 1), "guia")
		}
	}
	switch k {
	case fyne.KeyLeft:
		lleva(guiaVertical, -paso)
	case fyne.KeyRight:
		lleva(guiaVertical, paso)
	case fyne.KeyUp:
		lleva(guiaHorizontal, -paso)
	case fyne.KeyDown:
		lleva(guiaHorizontal, paso)
	case fyne.KeyDelete, fyne.KeyBackspace:
		t.quitarGuia(x.eje, x.i)
	}
}
