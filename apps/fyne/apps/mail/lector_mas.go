// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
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
		mas := elementoIcono(t.T("reader.textLarger", nil), iconos.Mas, nil)
		menos := elementoIcono(t.T("reader.textSmaller", nil), iconos.Menos, nil)
		// Dejan el menú abierto: el tamaño se elige viendo el correo cambiar, y a menudo son
		// varios pasos.
		mas.MantieneAbierto, menos.MantieneAbierto = true, true
		paso := func() int { return slices.Index(TamanosTexto, normalizarTamanoTexto(float64(x.Tamano))) }
		topes := func() {
			mas.Inerte, menos.Inerte = paso() == len(TamanosTexto)-1, paso() == 0
			mas.Refresh()
			menos.Refresh()
		}
		mover := func(n int) func() {
			return func() {
				x.AlTamano(TamanosTexto[paso()+n])
				topes()
			}
		}
		mas.AlPulsar, menos.AlPulsar = mover(1), mover(-1)
		topes()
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
// remitente…», junto a buscar sus correos. De lo que se escribe uno mismo, ninguno.
func (x *Lector) elementosDeImportante() []fyne.CanvasObject {
	remitente := remitenteDe(x.Conversacion)
	if remitente == "" || x.EsPropia != nil && x.EsPropia(remitente) {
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
		return elementoIcono(x.T.T("remind.remove", nil), iconos.Campana, x.AlNoRecordar)
	}
	return elementoIcono(x.T.T("remind.action", nil), iconos.Campana, x.pedirRecordatorio)
}

// pedirRecordatorio es DialogoRecordatorio de DialogosDelLector.tsx: qué día, con las fechas de
// posponer, o la que se escriba. Es un diálogo y no otro menú porque hay que decir que la
// conversación no se mueve y dónde saldrá.
func (x *Lector) pedirRecordatorio() {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(x)
	if lienzo == nil {
		return
	}
	t := x.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width)
	ahora := time.Now()
	if x.Ahora != nil {
		ahora = x.Ahora()
	}
	x.elegirFecha("remind.action", "common.save", "snooze.custom", func(cerrar func()) []fyne.CanvasObject {
		opciones := OpcionesDePosponer(ahora.In(time.Local))
		fechas := make([]fyne.CanvasObject, 0, len(opciones))
		for _, o := range opciones {
			rotulo, fecha := t.T(o.Clave, nil), FechaDeOpcion(x.Locale, o.Cuando)
			b := ui.NuevoBoton(rotulo, func() { cerrar(); x.AlRecordar(o.Cuando) }).Con(ui.Secundario, ui.TallaMD)
			b.Ancho, b.AlInicio, b.Rotulo = ancho, true, rotulo+", "+fecha
			fechas = append(fechas, container.New(fechaALaDerecha{}, b, ui.Texto(fecha, tema.TextoSM, ui.SemiNegrita, tema.Color("text-subtle", v))))
		}
		return []fyne.CanvasObject{
			ui.NuevoParrafo(t.T("remind.body", nil), tema.TextoSM, ui.Normal, "text-muted", v).A(ancho),
			container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, fechas...),
		}
	}, x.AlRecordar)
}

// fechaALaDerecha es el `justify-between` de dentro de cada botón de «Recordármelo»: el botón y,
// sobre su final, la fecha.
type fechaALaDerecha struct{}

func (fechaALaDerecha) MinSize(o []fyne.CanvasObject) fyne.Size { return o[0].MinSize() }

func (fechaALaDerecha) Layout(o []fyne.CanvasObject, t fyne.Size) {
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(t)
	if fecha, es := o[1].(*canvas.Text); es {
		ancho := ui.Medir(fecha.Text, tema.TextoSM, ui.SemiNegrita).Width
		ui.ColocarTexto(fecha, tema.TextoSM, t.Width-tema.Borde-tema.Espacio(4)-ancho, (t.Height-tema.TextoSM.Linea)/2)
	}
}
