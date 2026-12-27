// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// enElMenuDeListas abre el menú de esas opciones y da sus filas, con «*» en la que está puesta. Si se
// le dice una, la pulsa.
func enElMenuDeListas(t *testing.T, w fyne.Window, opciones fyne.CanvasObject, pulsar string) (hay []string) {
	t.Helper()
	accionCon(opciones, "Viñetas y numeración").AlPulsar()
	var esa *ui.ElementoMenu
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		e, ok := o.(*ui.ElementoMenu)
		if !ok {
			return
		}
		nombre := e.Texto
		if e.Marcada {
			nombre = "*" + nombre
		}
		if hay = append(hay, nombre); pulsar != "" && strings.HasSuffix(e.Texto, pulsar) {
			esa = e
		}
	})
	switch {
	case pulsar == "":
		tecla(w, fyne.KeyEscape)
	case esa == nil:
		t.Fatalf("«%s» no está en %q", pulsar, hay)
	default:
		esa.Tapped(nil)
	}
	return hay
}

// Las de un texto elegido las cambia el motor.
func TestLaListaDeLosElegidos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	pulsarEn(p.hojas[0], elMedio(p.hojas[0], p.bloques.de[0][laLista]), 1)
	hay := enElMenuDeListas(t, w, p.hojas[0].marco.opciones, "a) b) c)")
	if !slices.Equal(hay, []string{
		"Sin lista", "•  Punto", "◦  Círculo", "▪  Cuadrado", "–  Raya",
		"*1. 2. 3.", "1) 2) 3)", "(1) (2) (3)", "a) b) c)", "A. B. C.", "i. ii. iii.", "I. II. III.",
	}) {
		t.Errorf("se ofrece %q", hay)
	}
	trasGuardarTexto(t, p, caja, listo, 1)
	if b := p.bloques.de[0][laLista]; b.Texto != "a)\tPrimero\nb)\tSegundo" || b.Lista != "a)" || elegido(p) != b.Texto {
		t.Errorf("queda %q, de %q, y elegido %q", b.Texto, b.Lista, elegido(p))
	}
	boton := func() *Accion { return accionCon(p.hojas[0].marco.opciones, "Viñetas y numeración") }
	if b := boton(); b.IconoEd != iconos.EdListaNumeros || b.Fondo != "selected" {
		t.Errorf("el botón no dice que va numerada: %v, %q", b.IconoEd, b.Fondo)
	}
	// Con otro que no lo es, no se dice ninguna.
	p.pulsarTexto(p.hojas[0], p.bloques.de[0][elSuelto].ID, true)
	for _, x := range enElMenuDeListas(t, w, p.hojas[0].marco.opciones, "") {
		if strings.HasPrefix(x, "*") {
			t.Errorf("con dos distintos, se marca %q", x)
		}
	}
	if b := boton(); b.IconoEd != iconos.EdListaPuntos || b.Fondo != "" {
		t.Errorf("con dos distintos, el botón dice que van numerados: %v, %q", b.IconoEd, b.Fondo)
	}
	p.Trabajando = true
	boton().AlPulsar()
	if len(w.Canvas().Overlays().List()) != 0 {
		t.Error("mientras se guarda, el menú se abre")
	}
	p.Trabajando = false
	enElMenuDeListas(t, w, p.hojas[0].marco.opciones, "Sin lista")
	trasGuardarTexto(t, p, caja, listo, 2)
	if b := p.bloques.de[0][laLista]; b.Lista != "" || strings.Contains(b.Texto, ")") {
		t.Errorf("sigue siendo una lista: %q", b.Texto)
	}
}

// Escribiendo, son letras del editor: del párrafo del cursor, o de los elegidos. Se deshacen, y se
// guardan con lo demás.
func TestHacerUnaListaEscribiendo(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	e := abrirTexto(t, p, laLista)
	e.editor.PonerTexto("uno\ndos\ntres")
	esta := func(que, texto, seleccionado string, cursor int) {
		t.Helper()
		if got, sel := e.editor.Texto(), e.editor.SelectedText(); got != texto || sel != seleccionado {
			t.Errorf("%s: %q, con %q seleccionado", que, got, sel)
		}
		if a, _ := e.editor.Seleccion(); a != cursor {
			t.Errorf("%s: el cursor está en %d", que, a)
		}
	}
	e.editor.Seleccionar(5, 5)
	enElMenuDeListas(t, w, e.opciones, "Punto")
	esta("con el cursor en uno", "uno\n•\tdos\ntres", "", 7)
	if w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Error("el teclado no vuelve al texto")
	}
	if hay := enElMenuDeListas(t, w, e.opciones, ""); hay[1] != "*•  Punto" {
		t.Errorf("en el menú, %q", hay)
	}
	e.editor.Undo()
	esta("deshecho", "uno\ndos\ntres", "", 4)
	e.editor.Seleccionar(1, 9)
	enElMenuDeListas(t, w, e.opciones, "1) 2) 3)")
	esta("con los tres", "1)\tuno\n2)\tdos\n3)\ttres", "no\n2)\tdos\n3)\tt", 4)
	if p.Trabajando {
		t.Fatal("hacer la lista ya lo guarda")
	}
	// Intro sigue la cuenta, también la de los de detrás, y sustituye lo seleccionado.
	e.editor.Seleccionar(4, 6)
	tecla(w, fyne.KeyReturn)
	esta("al abrir otro", "1)\tu\n2)\t\n3)\tdos\n4)\ttres", "", 8)
	enElMenuDeListas(t, w, e.opciones, "Sin lista")
	esta("uno fuera de la lista", "1)\tu\n\n3)\tdos\n4)\ttres", "", 5)
	e.editor.PonerTexto("•\tuno\n•\tdos")
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if b := p.bloques.de[0][laLista]; b.Texto != "•\tuno\n•\tdos" || b.Lista != "•" {
		t.Errorf("queda %q, de %q", b.Texto, b.Lista)
	}
}

// Las rayas son de todo o de lo seleccionado, y los índices, solo de lo seleccionado.
func TestSubrayarTacharYLosIndices(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	pulsarEn(p.hojas[0], elMedio(p.hojas[0], p.bloques.de[0][elSuelto]), 1)
	todos(p.hojas[0].marco.opciones, func(o fyne.CanvasObject) {
		if b, ok := o.(*editor.BotonCinta); ok && (b.Rotulo == "Superíndice" || b.Rotulo == "Subíndice") {
			t.Errorf("sin escribir se ofrece «%s»", b.Rotulo)
		}
	})
	pulsarCinta(t, p.hojas[0].marco.opciones, "Tachado")
	trasGuardarTexto(t, p, caja, listo, 1)
	if b := p.bloques.de[0][elSuelto]; !b.Tachado || b.Subrayado || !conCintaActiva(t, p.hojas[0].marco.opciones, "Tachado") {
		t.Fatalf("queda %+v", b.letra)
	}
	e := abrirTexto(t, p, elSuelto)
	indice := func(rotulo string) *editor.BotonCinta {
		return unoDe(t, e.opciones, func(b *editor.BotonCinta) bool { return b.Rotulo == rotulo })
	}
	if !indice("Superíndice").Inerte || !indice("Subíndice").Inerte {
		t.Error("sin nada seleccionado se puede hacer un índice")
	}
	seleccionar(e, 0, 6)
	atajoDe(e, fyne.KeyU)
	trasGuardarTexto(t, p, caja, listo, 2)
	if b := p.bloques.de[0][elSuelto]; !b.letraDe(0, 6).Subrayado || b.letraDe(0, 7).Subrayado || !b.letraDe(0, 17).Tachado {
		t.Errorf("subrayar deja %+v", b.Tramos)
	}
	if indice("Superíndice").Inerte || !conCintaActiva(t, e.opciones, "Subrayado") {
		t.Error("los botones no dicen cómo está lo seleccionado")
	}
	atajoDe(e, fyne.KeyU)
	trasGuardarTexto(t, p, caja, listo, 3)
	if b := p.bloques.de[0][elSuelto]; b.letraDe(0, 6).Subrayado || !b.Tachado {
		t.Errorf("otra vez, deja %+v", b.Tramos)
	}
	e.editor.Seleccionar(8, 9)
	tamano := e.de.Tamano
	pulsarCinta(t, e.opciones, "Superíndice")
	trasGuardarTexto(t, p, caja, listo, 4)
	if l := p.bloques.de[0][elSuelto].letraDe(8, 9); l.Subida <= 0 || l.Tamano > 0.7*tamano {
		t.Fatalf("el superíndice queda %+v, de %q", l, losTextos(p))
	}
	if !conCintaActiva(t, e.opciones, "Superíndice") || conCintaActiva(t, e.opciones, "Subíndice") {
		t.Error("el botón no dice que es un superíndice")
	}
	e.editor.Seleccionar(7, 9)
	e.alMoverElCursor()
	if conCintaActiva(t, e.opciones, "Superíndice") {
		t.Error("con una letra que no lo es, el botón dice que es un superíndice")
	}
	e.editor.Seleccionar(8, 9)
	pulsarCinta(t, e.opciones, "Subíndice")
	trasGuardarTexto(t, p, caja, listo, 5)
	if l := p.bloques.de[0][elSuelto].letraDe(8, 9); l.Subida >= 0 {
		t.Errorf("el subíndice queda %+v", l)
	}
	pulsarCinta(t, e.opciones, "Subíndice")
	trasGuardarTexto(t, p, caja, listo, 6)
	if l := p.bloques.de[0][elSuelto].letraDe(8, 9); l.Subida != 0 || l.Tamano < 0.95*tamano {
		t.Errorf("al dejar de serlo queda %+v", l)
	}
	if w.Canvas().Focused() != fyne.Focusable(e.editor) {
		t.Error("el teclado no vuelve al texto")
	}
}

// Uno que se añade lleva lo que se le ponga; un índice de todo él se pone al guardarlo.
func TestUnTextoNuevoSubrayadoYEnLista(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	pulsarEn(p.hojas[0], enHoja(p, 80, 250), 0)
	e := p.escribe
	atajoDe(e, fyne.KeyU)
	pulsarCinta(t, e.opciones, "Tachado")
	enElMenuDeListas(t, w, e.opciones, "Punto")
	if e.editor.Texto() != "•\t" {
		t.Fatalf("vacío, la lista empieza con %q", e.editor.Texto())
	}
	teclear(w, "uno")
	tecla(w, fyne.KeyEnter)
	teclear(w, "dos")
	if p.Trabajando {
		t.Fatal("se guarda antes de acabar")
	}
	e.salir(nil)
	trasGuardarTexto(t, p, caja, listo, 1)
	if b := p.bloques.de[0][6]; b.Texto != "•\tuno\n•\tdos" || !b.Subrayado || !b.Tachado || b.Lista != "•" {
		t.Errorf("queda %q con %+v", b.Texto, b.letra)
	}
	pulsarEn(p.hojas[0], enHoja(p, 300, 250), 0)
	e = p.escribe
	if !e.de.Subrayado || !e.de.Tachado || e.de.Lista != "" {
		t.Errorf("el siguiente empieza con %+v", e.de.letra)
	}
	teclear(w, "20 m2")
	e.editor.Seleccionar(4, 5)
	pulsarCinta(t, e.opciones, "Superíndice")
	esperarQue(t, listo, "guardarlo y subirlo", func() bool {
		return caja.guardados.Load() == 3 && !p.Trabajando && p.bloques.alLeer == nil
	})
	if e.de.Texto != "20 m2" || e.de.letraDe(4, 5).Subida <= 0 || e.de.letraDe(0, 4).Subida != 0 || !e.de.letraDe(0, 5).Tachado {
		t.Errorf("queda %q con %+v", e.de.Texto, e.de.letra)
	}
	e.salir(nil)
	pulsarEn(p.hojas[0], enHoja(p, 300, 300), 0)
	e = p.escribe
	tamano := e.de.Tamano
	teclear(w, "2")
	e.editor.Seleccionar(0, 1)
	pulsarCinta(t, e.opciones, "Superíndice")
	esperarQue(t, listo, "guardarlo y subirlo entero", func() bool {
		return caja.guardados.Load() == 5 && !p.Trabajando && p.bloques.alLeer == nil
	})
	if l := e.de.letraDe(0, 1); e.de.Texto != "2" || l.Subida <= 0 || l.Tamano > 0.7*tamano {
		t.Errorf("todo él, queda %q a %+v, de %g", e.de.Texto, l, tamano)
	}
}

// Mientras se escribe, el subrayado y la sangría de lista se ven en la hoja al instante.
func TestSubrayadoYSangriaDeListaMientrasSeEscribe(t *testing.T) {
	p, w, caja, listo := conHerramientaDeTexto(t)
	// Bloque nuevo: Ctrl+U enseña la raya al escribir, sin guardar todavía, y al volver a pulsarlo desaparece.
	pulsarEn(p.hojas[0], enHoja(p, 80, 250), 0)
	e := p.escribe
	teclear(w, "Hola mundo")
	if len(e.rayas.Objects) != 0 {
		t.Fatalf("sin subrayado hay %d rayas", len(e.rayas.Objects))
	}
	atajoDe(e, fyne.KeyU)
	if len(e.rayas.Objects) == 0 {
		t.Fatal("subrayado mientras se escribe no dibuja ninguna raya")
	}
	atajoDe(e, fyne.KeyU)
	if len(e.rayas.Objects) != 0 {
		t.Fatalf("al quitar subrayado quedan %d rayas", len(e.rayas.Objects))
	}
	// Sangría de lista en vivo: al convertir en lista el editor entra hacia la derecha y vuelve al quitarla.
	xSinLista := e.editor.Objeto().Position().X
	enElMenuDeListas(t, w, e.opciones, "Punto")
	xConLista := e.editor.Objeto().Position().X
	if xConLista <= xSinLista+float32(e.de.Tamano*p.hojas[0].zoom) {
		t.Errorf("en lista no sangra el editor: antes=%v, en lista=%v", xSinLista, xConLista)
	}
	enElMenuDeListas(t, w, e.opciones, "Sin lista")
	if xVuelta := e.editor.Objeto().Position().X; xVuelta != xSinLista {
		t.Errorf("al quitar la lista queda en %v, quería %v", xVuelta, xSinLista)
	}
	e.cerrar()

	// Bloque ya guardado con subrayado parcial: la raya cubre solo el tramo subrayado.
	e = abrirTexto(t, p, elSuelto)
	seleccionar(e, 0, 6)
	atajoDe(e, fyne.KeyU)
	trasGuardarTexto(t, p, caja, listo, 1)
	if len(e.rayas.Objects) != 1 {
		t.Fatalf("tramo subrayado dibuja %d rayas, quería 1", len(e.rayas.Objects))
	}
	rParcial := e.rayas.Objects[0].Size().Width
	if rParcial <= 0 || rParcial >= e.editor.Objeto().Size().Width*0.8 {
		t.Errorf("raya parcial mide %v frente al editor %v", rParcial, e.editor.Objeto().Size().Width)
	}
	e.cerrar()
}
