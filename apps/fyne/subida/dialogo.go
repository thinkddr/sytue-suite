// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subida

import (
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

var propiosSubida = i18n.Propios{Base: textosSubida, Traducciones: traduccionesSubida}

// Texto es el de clave en ese idioma.
func Texto(idioma i18n.Locale, clave string) string { return propiosSubida.En(idioma, clave) }

// conValores pone cada valor en su hueco (%s), en orden.
func conValores(texto string, valores ...string) string {
	for _, v := range valores {
		texto = strings.Replace(texto, "%s", v, 1)
	}
	return texto
}

// paso es por dónde va la copia.
type paso struct {
	hechos, total int
	nombre        string
}

// avance es el diálogo de la copia en marcha: se puede cerrar y volver a abrir.
type avance struct {
	o      *oferta
	parar  func()
	total  int
	paso   *paso
	cuenta *ui.Parrafo
	barra  *ui.BarraProgreso
}

// poner pinta un paso, si se está viendo.
func (a *avance) poner(p paso) {
	a.paso = &p
	if a.barra == nil || a.o == nil || a.o.d == nil || !a.o.d.Abierto() {
		return
	}
	a.cuenta.Texto, a.barra.Fraccion = a.textos()
	a.cuenta.Refresh()
	a.barra.Refresh()
}

// textos es lo que dicen la línea y la barra. Hasta el primer paso se está leyendo la cuenta.
func (a *avance) textos() (linea string, fraccion float64) {
	if a.paso == nil {
		return a.o.tx("leyendo"), -1
	}
	return conValores(a.o.tx("avance"), strconv.Itoa(a.paso.hechos), strconv.Itoa(a.paso.total)), float64(a.paso.hechos) / float64(max(a.paso.total, 1))
}

func (o *oferta) enseñarAvance() {
	a := &o.avance
	linea, fraccion := a.textos()
	a.cuenta = parrafo(linea)
	a.barra = ui.NuevaBarraProgreso(o.tx("copiando"), fraccion)
	seguir := ui.NuevoBoton(o.tx("seguir"), o.cerrarDialogo).Con(ui.Secundario, ui.TallaMD)
	var cancelar *ui.Boton
	cancelar = ui.NuevoBoton(o.tx("cancelar"), func() {
		cancelar.Inerte = true // lo que está a medias tarda en parar
		cancelar.Refresh()
		a.parar()
	}).Con(ui.Fantasma, ui.TallaMD)
	o.d = ui.NuevoDialogo(o.tx("copiando"), container.New(ui.Columna{Hueco: tema.Espacio(3)}, a.cuenta, a.barra, parrafo(o.tx("mientras")))).
		Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, seguir))
	o.d.AlCerrar = o.cerrarDialogo
	o.d.RotuloCerrar = o.tx("seguir")
	o.mostrar()
}

// enseñar dice algo, con «Reintentar» si otra no es nil.
func (o *oferta) enseñar(titulo string, lineas []string, otra func()) {
	pie := []fyne.CanvasObject{ui.NuevoBoton(o.tx("cerrar"), o.cerrarDialogo).Con(ui.Primario, ui.TallaMD)}
	if otra != nil {
		pie = append([]fyne.CanvasObject{ui.NuevoBoton(o.tx("reintentar"), func() {
			o.cerrarDialogo()
			otra()
		}).Con(ui.Secundario, ui.TallaMD)}, pie...)
	}
	o.d = ui.NuevoDialogo(titulo, parrafos(lineas...)).Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, pie...))
	o.d.AlCerrar = o.cerrarDialogo
	o.d.RotuloCerrar = o.tx("cerrar")
	o.mostrar()
}

func (o *oferta) mostrar() { o.d.Mostrar(o.Ventana.Canvas()) }

func (o *oferta) cerrarDialogo() {
	if o.d != nil {
		o.d.Cerrar()
		o.d = nil
	}
}

func parrafo(texto string) *ui.Parrafo {
	return ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

func parrafos(textos ...string) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(textos))
	for i, t := range textos {
		objs[i] = parrafo(t)
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, objs...)
}
