// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Lo de leer, en «Más acciones»
//
// Nada de esto mueve ni marca el correo: vale también en un buzón que solo se lee.

func elementoIcono(texto string, i iconos.Icono, f func()) *ui.ElementoMenu {
	e := ui.NuevoElementoMenu(texto, i, f)
	e.TamIcono = TallaGlifoLector
	return e
}

// elementosDeLectura son imprimir la conversación, buscar en ella, sus adjuntos, copiarla como
// texto y el tamaño del cuerpo de los mensajes.
func (x *Lector) elementosDeLectura() []fyne.CanvasObject {
	t := x.T
	var els []fyne.CanvasObject
	if x.AlImprimir != nil {
		els = append(els, elementoGlifo(t.T("reader.print", nil), ImprimirD, false, x.AlImprimir))
	}
	els = append(els, elementoIcono(t.T("find.action", nil), iconos.Buscar, func() { x.AbrirBusqueda() }))
	if x.AlAdjuntosDelHilo != nil &&
		slices.ContainsFunc(x.Conversacion.Mensajes, func(m Mensaje) bool { return m.ConAdjunto }) {
		els = append(els, elementoGlifo(t.T("reader.allAttachments", nil), ClipD, false, x.AlAdjuntosDelHilo))
	}
	if x.AlCopiarConversacion != nil {
		els = append(els, elementoIcono(t.T("reader.copyConversation", nil), iconos.Copias, x.AlCopiarConversacion))
	}
	if x.AlTamano != nil {
		i := slices.Index(TamanosTexto, normalizarTamanoTexto(float64(x.Tamano)))
		mas := elementoIcono(t.T("reader.textLarger", nil), iconos.Mas, func() { x.AlTamano(TamanosTexto[i+1]) })
		mas.Inerte = i == len(TamanosTexto)-1
		menos := elementoIcono(t.T("reader.textSmaller", nil), iconos.Menos, func() { x.AlTamano(TamanosTexto[i-1]) })
		menos.Inerte = i == 0
		els = append(els, mas, menos)
	}
	return els
}

// botonLectura es el «⋯» de un buzón que solo se lee; nil si no hay hilo.
func (x *Lector) botonLectura() *ui.Boton {
	rotulo := x.T.T("reader.moreActions", nil)
	b := ui.NuevoBoton(rotulo, nil).Con(ui.Fantasma, ui.TallaSM)
	b.Rotulo, b.SoloIcono, b.Icono, b.TamIcono = rotulo, true, iconos.Puntos, TallaGlifoLector
	b.AlPulsar = func() {
		els := x.elementosDeLectura()
		if e, hay := x.elementoCopiarDireccion(); hay {
			els = append(els, e)
		}
		m := ui.NuevoMenu(els...)
		m.Rotulo = rotulo
		m.Mostrar(b)
	}
	x.botonMas = b
	return b
}

// elementosDeImportante son «Marcar remitente como importante» y «Limpiar lo de este
// remitente…», junto a buscar sus correos.
func (x *Lector) elementosDeImportante() []fyne.CanvasObject {
	remitente := remitenteDe(x.Conversacion)
	if remitente == "" {
		return nil
	}
	var els []fyne.CanvasObject
	if x.AlImportante != nil && x.Importante != nil {
		clave, si := "vip.add", !x.Importante(remitente)
		if !si {
			clave = "vip.remove"
		}
		els = append(els, elementoIcono(x.T.T(clave, nil), iconos.UsuarioVisto, func() { x.AlImportante(remitente, si) }))
	}
	if x.AlLimpiar != nil && !esExterno(x.Conversacion.Ultimo.ID) {
		els = append(els, elementoGlifo(x.T.T("cleanup.action", nil), ArchivarD, false,
			func() { x.AlLimpiar(x.Conversacion.Ultimo.De[0]) }))
	}
	return els
}

// elementoRecordar es «Recordármelo» o, con uno puesto, quitarlo; nil, no se ofrece.
func (x *Lector) elementoRecordar() fyne.CanvasObject {
	switch {
	case x.AlRecordar == nil:
		return nil
	case !x.RecordarEl.IsZero():
		return elementoGlifo(x.T.T("remind.remove", nil), RelojD, false, x.AlNoRecordar)
	}
	return elementoGlifo(x.T.T("remind.action", nil), RelojD, false, x.pedirRecordatorio)
}

// pedirRecordatorio pregunta qué día, con las fechas de posponer. Es un diálogo y no otro
// menú porque hay que decir que la conversación no se mueve y dónde saldrá.
func (x *Lector) pedirRecordatorio() {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(x)
	if lienzo == nil {
		return
	}
	t := x.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width)
	var d *ui.Dialogo
	fechas := []fyne.CanvasObject{}
	fecha := func(texto string, pulsar func()) {
		b := ui.NuevoBoton(texto, func() { d.Cerrar(); pulsar() }).Con(ui.Secundario, ui.TallaMD)
		b.Ancho, b.AlInicio = ancho, true
		fechas = append(fechas, b)
	}
	ahora := time.Now()
	if x.Ahora != nil {
		ahora = x.Ahora()
	}
	for _, o := range OpcionesDePosponer(ahora.In(time.Local)) {
		fecha(t.T(o.Clave, nil)+" · "+FechaDeOpcion(x.Locale, o.Cuando), func() { x.AlRecordar(o.Cuando) })
	}
	fecha(t.T("snooze.custom", nil), func() { x.elegirFecha("remind.action", "common.save", "", x.AlRecordar) })
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(4)},
		ui.NuevoParrafo(t.T("remind.body", nil), tema.TextoSM, ui.Normal, "text-muted", v).A(ancho),
		container.New(ui.Columna{Hueco: tema.Espacio(2)}, fechas...))
	d = ui.NuevoDialogo(t.T("remind.action", nil), cuerpo).Con(ui.DialogoSM, nil)
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
}
