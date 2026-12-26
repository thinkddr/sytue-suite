// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Las viñetas y la numeración de un texto, y sus índices (`ListaDeTextos.tsx` de la web). De un texto
elegido las cambia el motor; mientras se escribe, son letras del propio editor, y se guardan con él.
*/

const (
	sinLista = "no"
	// listasDistintas: de varios textos, cada uno va de una manera.
	listasDistintas = "?"
)

// vinetas son las que se ofrecen, y cómo se llaman.
var vinetas = []struct{ punto, clave string }{
	{"•", "pdf.mark.dot"},
	{"◦", "pdf.mark.circle"},
	{"▪", "pdf.ending.Square"},
	{"–", "pdf.mark.line"},
}

// numeraciones, por su primer número.
var numeraciones = []string{"1.", "1)", "(1)", "a)", "A.", "i.", "I."}

// losPrimeros enseña cómo sigue una numeración: «a) b) c)».
func losPrimeros(numeracion string) string {
	texto, _, _ := pdf.PonerEnLista("-\n-\n-", numeracion, 0, 0)
	return strings.NewReplacer("\t-\n", " ", "\t-", "").Replace(texto)
}

// menuDeListas es el botón con las listas que hay; marca la que es.
func (p *Pantalla) menuDeListas(es string, poner func(lista string)) fyne.CanvasObject {
	var a *Accion
	a = NuevaAccion("", func() {
		if p.Trabajando && p.escribe == nil {
			return
		}
		m := ui.NuevoMenu(p.listasQueHay(es, poner)...)
		m.Rotulo, m.AlInicio = p.t("pdf.block.list"), true
		m.Mostrar(a)
	})
	a.IconoEd, a.TamIcono, a.Despliega, a.Nombre = iconos.EdListaPuntos, editor.IconoBotonCinta, true, p.t("pdf.block.list")
	a.PX, a.PY, a.Alto = tema.Espacio(1.5), 0, editor.MedidaBotonCinta().Height
	if es != "" && es != listasDistintas {
		a.Fondo, a.FondoEncima = "selected", ""
	}
	if strings.HasSuffix(es, ".") || strings.HasSuffix(es, ")") {
		a.IconoEd = iconos.EdListaNumeros
	}
	return a
}

func (p *Pantalla) listasQueHay(es string, poner func(lista string)) []fyne.CanvasObject {
	punto := func(lista, texto string, esta bool) fyne.CanvasObject {
		e := ui.NuevoElementoMenu(texto, iconos.Ninguno, func() { poner(lista) })
		e.Denso, e.Marcada = true, esta
		return e
	}
	out := make([]fyne.CanvasObject, 0, 3+len(vinetas)+len(numeraciones))
	out = append(out, punto(sinLista, p.t("pdf.block.list.none"), es == ""), ui.NuevoSeparadorMenu())
	for _, v := range vinetas {
		out = append(out, punto(v.punto, v.punto+"  "+p.t(v.clave), es == v.punto))
	}
	out = append(out, ui.NuevoSeparadorMenu())
	for _, n := range numeraciones {
		out = append(out, punto(n, losPrimeros(n), es == n))
	}
	return out
}

// indicesDeTexto son los botones de superíndice y subíndice, para lo seleccionado; pulsado el que ya
// es, deja de serlo.
func (p *Pantalla) indicesDeTexto(l letra, hay bool, cambiar func(map[string]any)) []fyne.CanvasObject {
	boton := func(i iconos.Ed, clave, posicion string, es bool) fyne.CanvasObject {
		if es {
			posicion = "normal"
		}
		b := editor.NuevoBotonCinta(i, p.t(clave), func() { cambiar(map[string]any{"posicion": posicion}) })
		b.Activo, b.Inerte = es, !hay
		return b
	}
	return []fyne.CanvasObject{
		boton(iconos.EdSuperindice, "format.superscript", "superindice", hay && l.Subida > 0),
		boton(iconos.EdSubindice, "format.subscript", "subindice", hay && l.Subida < 0),
	}
}

// --- Escribiendo -------------------------------------------------------------------

// reescribir deja el editor con ese texto y con eso seleccionado. Toca solo lo que cambia, para que
// se pueda deshacer.
func (e *escritura) reescribir(texto string, desde, hasta int) {
	antes, ahora := []rune(e.editor.Texto()), []rune(texto)
	igual, cola := loIgual(antes, ahora)
	e.editor.Sustituir(igual, len(antes)-cola, string(ahora[igual:len(ahora)-cola]))
	e.editor.Seleccionar(desde, hasta)
	e.alMoverElCursor()
}

// enLista hace una lista de los párrafos seleccionados, o del que tiene el cursor.
func (e *escritura) enLista(lista string) {
	desde, hasta := e.editor.Seleccion()
	texto, queda, sigue := pdf.PonerEnLista(e.editor.Texto(), lista, desde, max(hasta, desde+1))
	if hasta == desde {
		sigue = queda
	}
	e.reescribir(texto, queda, sigue)
}

// otroPunto: Intro en una lista empieza el siguiente elemento, y en uno vacío la acaba.
func (e *escritura) otroPunto() bool {
	desde, hasta := e.editor.Seleccion()
	rs := []rune(e.editor.Texto())
	texto, en, sigue := pdf.SeguirLaLista(string(rs[:desde])+string(rs[hasta:]), desde)
	if sigue {
		e.reescribir(texto, en, en)
	}
	return sigue
}
