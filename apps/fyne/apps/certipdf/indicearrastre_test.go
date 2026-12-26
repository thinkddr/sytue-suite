// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func (e *editorDePrueba) asa(titulo string) *ui.AsaArrastre {
	e.t.Helper()
	return e.mando(titulo, "asa").(*ui.AsaArrastre)
}

func (e *editorDePrueba) fila(titulo string) *filaDelIndice {
	e.t.Helper()
	x := e.p.panel.indiceP
	i := slices.IndexFunc(x.arrastre.filas, func(f *filaDelIndice) bool { return x.borrador[x.donde(f.clave)].Titulo == titulo })
	if i < 0 {
		e.t.Fatalf("no se ve «%s»", titulo)
	}
	return x.arrastre.filas[i]
}

// llevar lo coge por su asa y lo deja, sin soltarlo, a esa altura de esa fila, de 0 a 1.
func (e *editorDePrueba) llevar(titulo, a string, alto, deLado float32) *ui.AsaArrastre {
	e.t.Helper()
	asa := e.asa(titulo)
	de := absoluta(asa).AddXY(10, 10)
	f := e.fila(a)
	en := fyne.NewPos(de.X+deLado, absoluta(f.linea).Y+alto*f.linea.Size().Height)
	fyne.DoAndWait(func() {
		asa.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: de}})
		asa.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{AbsolutePosition: en}})
	})
	return asa
}

// senal es dónde dice que caería: la fila, la parte y, si es una raya, a qué sangría.
func (e *editorDePrueba) senal() string {
	hay := ""
	x := e.p.panel.indiceP
	for _, f := range x.arrastre.filas {
		if !f.senal.Hidden {
			hay += fmt.Sprintf("%s %s %g,%g", x.borrador[x.donde(f.clave)].Titulo, f.parte, f.senal.Position().X, f.senal.Position().Y)
		}
	}
	return hay
}

func TestUnMarcadorSeArrastraConLoQueCuelgaDeEl(t *testing.T) {
	e := editarIndice(t)
	senala := func(quiere string) {
		t.Helper()
		if hay := e.senal(); hay != quiere {
			t.Errorf("señala %q; quería %q", hay, quiere)
		}
	}
	suelta := func(a *ui.AsaArrastre) { fyne.DoAndWait(a.DragEnd) }
	a := e.llevar("Dos", "Uno", 0.1, 0)
	senala("Uno antes 0,-3")
	e.seVen("sin soltarlo", "Uno Dos Web Correo Fuera Nada")
	suelta(a)
	senala("")
	e.seVen("delante", "Dos Web Correo Fuera Uno Nada")
	if !e.enfocado("Dos", "asa") {
		t.Error("al soltarlo se pierde el teclado")
	}

	// Dentro de uno plegado, que se despliega.
	a = e.llevar("Nada", "Uno", 0.5, 0)
	senala("Uno dentro 0,0")
	suelta(a)
	e.seVen("dentro", "Dos Web Correo Fuera Uno Uno.a Uno.b Nada")

	// Detrás del último de una rama: en ella o, yendo a la izquierda, fuera.
	e.llevar("Web", "Nada", 0.9, 0)
	debajo := e.fila("Nada").caja.Size().Height + 1
	senala(fmt.Sprintf("Nada detras %g,%g", sangriaIndice(1), debajo))
	suelta(e.llevar("Web", "Nada", 0.9, -sangriaIndice(1)))

	ms := e.guardado()
	if hay := comoLista(ms, false); hay != "Dos+ .Correo .Fuera Uno+ .Uno.a .Uno.b .Nada Web" {
		t.Errorf("queda %q", hay)
	}
	if hay := porTitulo(ms); hay["Web"].Web != "https://example.org/a" || hay["Uno"].Altura == nil || hay["Uno"].Color == "" {
		t.Errorf("lo que no se toca no se conserva: %+v", hay)
	}
}

func TestUnMarcadorNoSeMeteDentroDeSiMismo(t *testing.T) {
	e := editarIndice(t)
	nada := func(cuando string) {
		t.Helper()
		if hay := e.senal(); hay != "" {
			t.Errorf("%s señala %q", cuando, hay)
		}
		fyne.DoAndWait(e.asa("Dos").DragEnd)
		e.seVen(cuando, "Uno Dos Web Correo Fuera Nada")
	}
	e.llevar("Dos", "Correo", 0.5, 0)
	nada("en uno de los suyos")
	e.llevar("Dos", "Uno", 0.1, 600)
	nada("fuera del panel")
	e.llevar("Dos", "Uno", 0.1, 0)
	if e.senal() == "" {
		t.Error("no señala")
	}
	fyne.DoAndWait(func() { e.asa("Dos").TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape}) })
	nada("con Escape")
}

func TestElAsaDeUnMarcadorAtiendeALasFlechas(t *testing.T) {
	e := editarIndice(t)
	for _, x := range []struct {
		tecla  fyne.KeyName
		quiere string
	}{
		{fyne.KeyUp, "Uno Nada Dos Web Correo Fuera"},
		{fyne.KeyRight, "Uno Uno.a Uno.b Nada Dos Web Correo Fuera"},
		{fyne.KeyLeft, "Uno Uno.a Uno.b Nada Dos Web Correo Fuera"},
		{fyne.KeyDown, "Uno Uno.a Uno.b Dos Web Correo Fuera Nada"},
	} {
		fyne.DoAndWait(func() {
			e.w.Canvas().Focus(e.asa("Nada"))
			e.asa("Nada").TypedKey(&fyne.KeyEvent{Name: x.tecla})
		})
		e.seVen(string(x.tecla), x.quiere)
		if !e.enfocado("Nada", "asa") {
			t.Errorf("con %s se pierde el teclado", x.tecla)
		}
	}
	if hay := comoLista(e.guardado(), false); hay != "Uno+ .Uno.a .Uno.b Dos+ .Web .Correo .Fuera Nada" {
		t.Errorf("queda %q", hay)
	}
}
