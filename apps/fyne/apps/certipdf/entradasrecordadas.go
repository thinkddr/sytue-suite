// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// entradasRecordadas es, en el panel, recordar lo que se escribe en los formularios: encenderlo, ver
// lo que hay y quitarlo (el `EntradasRecordadas.tsx` de la web).
type entradasRecordadas struct {
	c     *panelCampos
	p     *Pantalla
	ancho float32

	vista              *fyne.Container
	encendida, numeros *casillaNativa
	lista              *detalles
	aspas              []*ui.BotonIcono
}

func (c *panelCampos) recordadas(p *Pantalla, ancho float32) fyne.CanvasObject {
	x := &entradasRecordadas{c: c, p: p, ancho: ancho, vista: container.New(ui.Columna{Hueco: tema.Espacio(1)})}
	x.encendida = casillaDeFirma(c.t("pdf.fields.remember"), false, func(si bool) {
		if si {
			x.poner(&entradas{Lista: []entrada{}})
		} else {
			x.poner(nil)
		}
	})
	x.encendida.Nombre += ". " + c.t("pdf.fields.remember.note")
	x.numeros = casillaDeFirma(c.t("pdf.fields.remember.numbers"), false, func(si bool) {
		if e := p.entradas(); e != nil {
			x.poner(e.conNumeros(si))
		}
	})
	x.lista = nuevoDetalles("", c.verRecordadas, func(si bool) {
		c.verRecordadas = si
		x.alDia()
		c.vista.Refresh()
	})
	x.lista.peso = ui.Medio
	x.alDia()
	return x.vista
}

func (x *entradasRecordadas) poner(e *entradas) {
	x.p.ponerEntradas(e)
	x.alDia()
	x.c.vista.Refresh()
}

// alDia lo rehace con lo que haya: los mandos son los mismos, y no pierden el foco.
func (x *entradasRecordadas) alDia() {
	e := x.p.entradas()
	x.encendida.marcada = e != nil
	sangria := tema.Espacio(6)
	dentro := x.ancho - sangria
	nota := ui.NuevoParrafo(x.c.t("pdf.fields.remember.note"), tema.Texto2XS, ui.Normal, "text-muted", varianteDeAhora()).A(dentro)
	bajo := container.New(ui.Columna{Hueco: tema.Espacio(1)}, nota)
	if e != nil {
		x.numeros.marcada = e.Numeros
		bajo.Add(x.casilla(x.numeros, dentro))
		bajo.Add(x.loQueHay(e, dentro))
	}
	x.vista.Objects = []fyne.CanvasObject{x.casilla(x.encendida, x.ancho), container.New(ui.Margen{Izq: sangria}, bajo)}
	x.vista.Refresh()
}

func (x *entradasRecordadas) casilla(c *casillaNativa, ancho float32) fyne.CanvasObject {
	o := enDialogo(c, ancho)
	c.tinta = "text"
	c.Refresh()
	return o
}

// loQueHay es el `<details>` con cada una y su aspa.
func (x *entradasRecordadas) loQueHay(e *entradas, ancho float32) fyne.CanvasObject {
	x.lista.resumen = x.c.t("pdf.fields.remember.list") + " · " + strconv.Itoa(len(e.Lista))
	x.lista.Nombre = x.lista.resumen
	x.lista.Refresh()
	x.aspas = nil
	partes := []fyne.CanvasObject{x.lista}
	if x.c.verRecordadas && len(e.Lista) > 0 {
		filas := container.New(ui.Columna{})
		for i, q := range e.Lista {
			aspa := botonBarra(iconos.Cerrar, x.c.l.t("pdf.stamp.forget", i18n.Vars{"name": q.Texto}), tema.Espacio(8), 14, func() { x.quitar(q.Texto, i) })
			x.aspas = append(x.aspas, aspa)
			cabe := ancho - 2*tema.Borde - 2*tema.Espacio(2) - aspa.MinSize().Width - tema.Espacio(1)
			filas.Add(container.New(aLosLados{}, rotuloRecortado(q.Texto, tema.TextoXS, ui.Normal, "text", cabe), aspa))
		}
		partes = append(partes, container.New(topeAlto{alto: tema.Espacio(48)}, container.NewVScroll(filas)))
	}
	return nuevoRecuadroDe(container.New(ui.Columna{}, partes...), ancho)
}

// quitar olvida una. Su aspa se va: el teclado sigue en la de al lado.
func (x *entradasRecordadas) quitar(texto string, i int) {
	if e := x.p.entradas(); e != nil {
		x.poner(e.sin(texto))
	}
	var sigue fyne.Focusable = x.lista
	if n := len(x.aspas); n > 0 {
		sigue = x.aspas[min(i, n-1)]
	}
	ui.Enfocar(fyne.CurrentApp().Driver().CanvasForObject(x.vista), sigue)
}
