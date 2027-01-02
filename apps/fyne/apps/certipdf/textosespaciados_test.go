// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// cuadroDeEspaciado es el que está abierto, con sus casillas en orden.
type cuadroDeEspaciado struct {
	t       *testing.T
	raiz    fyne.CanvasObject
	campos  []*ui.Entrada
	aplicar *ui.Boton
}

// abrirEspaciado pulsa su botón de esas opciones.
func abrirEspaciado(t *testing.T, w fyne.Window, opciones fyne.CanvasObject) cuadroDeEspaciado {
	t.Helper()
	pulsarCinta(t, opciones, "Espaciado")
	d := w.Canvas().Overlays().Top()
	if d == nil {
		t.Fatal("no se abre")
	}
	c := cuadroDeEspaciado{t: t, raiz: d, aplicar: botonDeDialogo(t, d, "Aplicar")}
	for _, rotulo := range []string{"Interlineado", "Entre párrafos (pt)", "Entre letras (pt)", "Entre palabras (pt)", "Ancho de las letras (%)"} {
		e := entradaLlamada(objetosDe(d), rotulo)
		if e == nil {
			t.Fatalf("no hay casilla «%s»", rotulo)
		}
		c.campos = append(c.campos, e)
	}
	return c
}

func (c cuadroDeEspaciado) dice() string {
	out := make([]string, len(c.campos))
	for i, e := range c.campos {
		out[i] = e.Texto()
	}
	return strings.Join(out, "|")
}

func espaciadoDicho(b TextoPuesto) string {
	return fmt.Sprintf("%.4g %g %g %g %g", b.Interlineado, b.EntreParrafos, b.EntreLetras, b.EntrePalabras, b.anchura())
}

// Dice el que tiene, y lo que se cambia se guarda de una vez.
func TestElEspaciadoDeUnTexto(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	h := func() *Hoja { return p.hojas[0] }
	pulsarEn(h(), elMedio(h(), p.bloques.de[0][elSuelto]), 0)
	c := abrirEspaciado(t, w, h().marco.opciones)
	if c.dice() != "1.2|0|0|0|100" || !c.aplicar.Inerte {
		t.Fatalf("de entrada dice %q, y aplicar está inerte: %v", c.dice(), c.aplicar.Inerte)
	}
	// Lo que no vale no se aplica, ni con Intro.
	for i, vs := range [][]string{{"0.4", "10.1", "", "nada"}, {"-1", "1001"}, {"-201", "NaN"}, {"201"}, {"9", "501"}} {
		antes := c.campos[i].Texto()
		for _, v := range vs {
			c.campos[i].PonerTexto(v)
			c.campos[i].TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			if !c.aplicar.Inerte || w.Canvas().Overlays().Top() == nil || p.Trabajando {
				t.Errorf("la casilla %d deja poner %q", i, v)
			}
		}
		c.campos[i].PonerTexto(antes)
		if !c.aplicar.Inerte {
			t.Errorf("la casilla %d, como estaba, deja aplicar", i)
		}
	}
	test.Tap(botonDeDialogo(t, c.raiz, "Cancelar"))
	if w.Canvas().Overlays().Top() != nil || p.Trabajando {
		t.Fatal("cancelar no lo cierra, o guarda")
	}

	c = abrirEspaciado(t, w, h().marco.opciones)
	c.campos[0].PonerTexto("1,5")
	c.campos[2].PonerTexto("-0.5")
	c.campos[4].PonerTexto(" 80 ")
	if c.aplicar.Inerte {
		t.Fatal("no deja aplicarlo")
	}
	test.Tap(c.aplicar)
	if w.Canvas().Overlays().Top() != nil {
		t.Error("no se cierra")
	}
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := espaciadoDicho(p.bloques.de[0][elSuelto]); got != "21 0 -0.5 0 80" || elegido(p) != "Madrid, 3 de mayo" {
		t.Errorf("queda %s, y elegido %q", got, elegido(p))
	}
	// Y se vuelve a abrir con lo que tiene ahora; Intro es aplicar.
	c = abrirEspaciado(t, w, h().marco.opciones)
	if c.dice() != "1.5|0|-0.5|0|80" {
		t.Errorf("ahora dice %q", c.dice())
	}
	c.campos[3].PonerTexto("3")
	c.campos[3].TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnter})
	trasGuardarTexto(t, p, caja, listo, 2)
	if got := espaciadoDicho(p.bloques.de[0][elSuelto]); got != "21 0 -0.5 3 80" {
		t.Errorf("con Intro queda %s", got)
	}
}

// De varios se dice lo que comparten, y lo que no se toca no cambia.
func TestElEspaciadoDeVariosTextos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	p.elegirTextos(elegidos{pagina: 0, ids: []string{p.bloques.de[0][laLista].ID}})
	sola := abrirEspaciado(t, w, p.hojas[0].marco.opciones)
	if sola.dice() != "1.33|0|0|0|100" { // cada 16, con letra de 12
		t.Errorf("de la lista dice %q", sola.dice())
	}
	test.Tap(botonDeDialogo(t, sola.raiz, "Cancelar"))
	p.elegirTextos(elegidos{pagina: 0, ids: []string{p.bloques.de[0][elSuelto].ID, p.bloques.de[0][laLista].ID}})
	c := abrirEspaciado(t, w, p.hojas[0].marco.opciones)
	if c.dice() != "|0|0|0|100" { // cada 14·1,2 y cada 16
		t.Errorf("dice %q", c.dice())
	}
	c.campos[2].PonerTexto("1")
	test.Tap(c.aplicar)
	trasGuardarTexto(t, p, caja, listo, 1)
	for k, quiere := range map[int]string{elSuelto: "16.8 0 1 0 100", laLista: "16 0 1 0 100"} {
		if got := espaciadoDicho(p.bloques.de[0][k]); got != quiere {
			t.Errorf("el %d queda %s, y no %s", k, got, quiere)
		}
	}
}

// Escribiendo, las letras son las seleccionadas; los renglones y las palabras, del texto entero.
func TestElEspaciadoMientrasSeEscribe(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, elSuelto)
	seleccionar(e, 0, 6)
	c := abrirEspaciado(t, w, e.opciones)
	c.campos[0].PonerTexto("2")
	c.campos[2].PonerTexto("2")
	c.campos[3].PonerTexto("4")
	test.Tap(c.aplicar)
	esperarQue(t, listo, "guardar las dos cosas", func() bool {
		return caja.guardados.Load() == 2 && !p.Trabajando && p.bloques.alLeer == nil
	})
	b := p.bloques.de[0][elSuelto]
	if b.Interlineado != 28 || b.EntrePalabras != 4 || b.letraDe(0, 6).EntreLetras != 2 || b.letraDe(8, 17).EntreLetras != 0 {
		t.Errorf("queda %s, con %+v", espaciadoDicho(b), b.Tramos)
	}
	if p.escribe != e || w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Error("deja de escribirse")
	}
	// Solo del texto entero, con algo seleccionado, es una vez.
	seleccionar(e, 0, 6)
	c = abrirEspaciado(t, w, e.opciones)
	if c.dice() != "2|0|2|4|100" {
		t.Errorf("de lo seleccionado dice %q", c.dice())
	}
	c.campos[3].PonerTexto("0")
	test.Tap(c.aplicar)
	trasGuardarTexto(t, p, caja, listo, 3)
	if b := p.bloques.de[0][elSuelto]; b.EntrePalabras != 0 {
		t.Errorf("las palabras quedan a %v", b.EntrePalabras)
	}
	// De todo lo escrito, lo que no va igual no se dice.
	e.editor.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if c = abrirEspaciado(t, w, e.opciones); c.dice() != "2|0||0|100" {
		t.Errorf("de todo dice %q", c.dice())
	}
	test.Tap(botonDeDialogo(t, c.raiz, "Cancelar"))
}

// El de uno nuevo se guarda con él, y el siguiente empieza como siempre.
func TestElEspaciadoDeUnTextoNuevo(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	nuevo := func(y float64, texto string) TextoPuesto {
		t.Helper()
		pulsarEn(p.hojas[0], enHoja(p, 80, y), 0)
		teclear(w, texto)
		return p.escribe.de
	}
	nuevo(250, "Uno y dos")
	c := abrirEspaciado(t, w, p.escribe.opciones)
	for i, v := range []string{"2", "6", "1", "3", "90"} {
		c.campos[i].PonerTexto(v)
	}
	test.Tap(c.aplicar)
	if p.Trabajando || p.escribe.de.Interlineado != 24 {
		t.Fatalf("lo guarda ya, o los renglones van cada %v", p.escribe.de.Interlineado)
	}
	// Más grande, crece con él.
	p.escribe.cambiar(map[string]any{"tamano": 24.0})
	if got := espaciadoDicho(p.escribe.de); got != "48 12 2 6 90" {
		t.Errorf("a 24, %s", got)
	}
	p.escribe.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if got := espaciadoDicho(p.bloques.de[0][6]); got != "48 12 2 6 90" {
		t.Errorf("guardado queda %s", got)
	}
	p.elegirTextos(elegidos{})
	if got := espaciadoDicho(nuevo(120, "otro")); got != "28.8 0 0 0 100" {
		t.Errorf("el siguiente empieza con %s", got)
	}
	if n := len(p.escribe.de.espaciado()); n != 0 {
		t.Errorf("y manda %d cosas de más", n)
	}
	p.escribe.cerrar()
}

func TestLoQueTienenEnComunDeEspaciado(t *testing.T) {
	t.Parallel()
	a := TextoPuesto{letra: letra{Tamano: 10, EntreLetras: 1}, Interlineado: 12, EntreParrafos: 3, EntrePalabras: 2}
	b := TextoPuesto{letra: letra{Tamano: 20, EntreLetras: 1, AnchoLetra: 100}, Interlineado: 24.002, EntreParrafos: 3, EntrePalabras: 2}
	for que, x := range map[string]struct {
		cambia func(*TextoPuesto)
		campo  string
	}{
		"nada":     {func(*TextoPuesto) {}, ""},
		"renglon":  {func(t *TextoPuesto) { t.Interlineado = 25 }, "renglones"},
		"parrafos": {func(t *TextoPuesto) { t.EntreParrafos = 0 }, "entre_parrafos"},
		"letras":   {func(t *TextoPuesto) { t.EntreLetras = 0 }, "entre_letras"},
		"palabras": {func(t *TextoPuesto) { t.EntrePalabras = 0 }, "entre_palabras"},
		"ancho":    {func(t *TextoPuesto) { t.AnchoLetra = 90 }, "ancho_letra"},
	} {
		c := b
		x.cambia(&c)
		hay := espaciadoDe([]TextoPuesto{a, c, a}, a.comun(c.letra).comun(a.letra))
		for campo, v := range hay {
			if math.IsInf(v, 1) != (campo == x.campo) {
				t.Errorf("%s: %s es %v", que, campo, v)
			}
		}
	}
	entero, letras := porPartes(map[string]any{"renglones": 1.0, "entre_letras": 2.0, "ancho_letra": 3.0, "entre_palabras": 4.0, "entre_parrafos": 5.0, "negrita": true})
	if got := slices.Sorted(maps.Keys(entero)); !slices.Equal(got, []string{"entre_palabras", "entre_parrafos", "renglones"}) {
		t.Errorf("del texto entero son %q", got)
	}
	if got := slices.Sorted(maps.Keys(letras)); !slices.Equal(got, []string{"ancho_letra", "entre_letras", "negrita"}) {
		t.Errorf("de las letras son %q", got)
	}
	// Lo que hay de más entre dos párrafos no es otro renglón.
	dos := TextoPuesto{letra: letra{Tamano: 10}, Texto: "uno\ndos", Alto: 11.5 + 12 + 20, Interlineado: 12, EntreParrafos: 20}
	if dos.seReparte() {
		t.Error("dos párrafos separados se tienen por uno partido")
	}
}
