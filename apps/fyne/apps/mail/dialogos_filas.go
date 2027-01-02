// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que comparten los diálogos con filas que se editan y se borran en su sitio
// (Etiquetas, Carpetas, Plantillas, Reglas, Compartidos): se repintan enteros y ni el foco
// del teclado ni lo que se lleve escrito se pueden perder por eso.

// enfocar lleva el foco del teclado a un control del diálogo abierto.
func (b *Buzon) enfocar(f fyne.Focusable) {
	if c := b.P.Lienzo(); c != nil && f != nil {
		c.Focus(f)
	}
}

// soltarFoco va antes de quitar la fila que tiene el foco. Si no, pasaría al botón que
// ocupe su sitio, el de OTRA fila, y con Intro mantenido se borrarían una tras otra.
func (b *Buzon) soltarFoco() {
	if c := b.P.Lienzo(); c != nil {
		c.Unfocus()
	}
}

// rehacer cambia lo de dentro de una caja y deja el foco en el control nuevo que ocupa el
// sitio del que lo tenía.
func rehacer(caja *fyne.Container, dentro ...fyne.CanvasObject) {
	marca := ui.RecordarFoco(caja, caja.Objects)
	caja.Objects = dentro
	caja.Refresh()
	marca.Devolver(dentro)
}

// focoEnFila lleva el foco a un botón de una fila que se va a rehacer: se pide la fila y, al
// pintarla, ella dice cuál es el suyo.
type focoEnFila struct {
	fila string
	en   fyne.Focusable
}

func (f *focoEnFila) pedir(fila string) { f.fila = fila }

func (f *focoEnFila) aqui(fila string, en fyne.Focusable) {
	if f.fila == fila {
		f.en = en
	}
}

// dar va detrás de repintar; sin nada pedido no toca el foco.
func (f *focoEnFila) dar(b *Buzon) {
	en := f.en
	*f = focoEnFila{}
	b.enfocar(en)
}

// conTope es el `maxLength` de un campo: lo que pasa de n letras no entra.
func conTope(e *ui.Entrada, n int, alCambiar func(string)) {
	e.AlCambiar(func(s string) {
		if corto, sobra := hastaRunas(s, n); sobra {
			e.PonerTexto(corto) // vuelve por aquí, ya corto
			return
		}
		if alCambiar != nil {
			alCambiar(s)
		}
	})
}

// filaEditable son los controles de una fila de Etiquetas o de Carpetas. Se crean una vez y
// se repintan: si salir del campo —que guarda el nombre— rehiciera la fila, el clic que ha
// sacado de él caería en un botón que ya no está. Y lo escrito en otra fila se conserva.
type filaEditable struct {
	nombre *ui.Entrada
	// visto es el nombre de verdad que se pintó: el campo solo cambia si cambia él.
	visto          string
	quitar, si, no *ui.Boton
}

// nuevaFilaEditable: el nombre se guarda al salir del campo, e Intro sale de él.
func (b *Buzon) nuevaFilaEditable(tope int, alSalir func(escrito string), quitar, si, no func()) *filaEditable {
	t := b.P.T
	f := &filaEditable{nombre: ui.NuevaEntrada("")}
	conTope(f.nombre, tope, nil)
	f.nombre.AlEnfocar = func(dentro bool) {
		if !dentro {
			alSalir(strings.TrimSpace(f.nombre.Texto()))
		}
	}
	f.nombre.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		b.soltarFoco()
		return true
	}
	f.quitar = ui.NuevoBoton("", quitar).Con(ui.Fantasma, ui.TallaSM)
	f.si = ui.NuevoBoton(t.T("common.yes", nil), si).Con(ui.Peligro, ui.TallaSM)
	f.no = ui.NuevoBoton(t.T("common.no", nil), no).Con(ui.Secundario, ui.TallaSM)
	return f
}

// poner la pinta con el nombre de ahora.
func (f *filaEditable) poner(nombre, rotuloCampo, rotuloQuitar string) {
	if f.visto != nombre {
		f.visto = nombre
		f.nombre.PonerTexto(nombre)
	}
	f.nombre.Rotulo, f.quitar.Texto = rotuloCampo, rotuloQuitar
}

// restaurar deja en el campo el nombre de verdad: vacío o rechazado, no se guarda nada.
func (f *filaEditable) restaurar() {
	if f.nombre.Texto() != f.visto {
		f.nombre.PonerTexto(f.visto)
	}
}

// fin es lo del final de la fila: el aspa o, al pulsarla, la pregunta.
func (f *filaEditable) fin(t *i18n.Translator, preguntando bool, clave string) fyne.CanvasObject {
	if !preguntando {
		return f.quitar
	}
	return container.New(ui.Fila{Hueco: tema.Espacio(1.5)}, preguntaEnFila(t.T(clave, nil), tema.TextoXS), f.si, f.no)
}
