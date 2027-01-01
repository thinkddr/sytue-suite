// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Adjuntos de la conversación
//
// Los de todos los mensajes del hilo en un sitio, del más reciente al más antiguo: «el PDF
// que mandó Ana» suele estar tres respuestas más arriba.

// adjuntoDelHilo es uno con el mensaje que lo trae.
type adjuntoDelHilo struct {
	mensaje Mensaje
	adjunto AdjuntoVisible
}

// adjuntosVistos son los de un mensaje leído que se enseñan: sin las firmas de sobre ni las
// imágenes que ya se ven en su cuerpo (`partesALaVista`).
func adjuntosVistos(c Cuerpo, conFormato bool) []AdjuntoVisible {
	if conFormato && c.HTML != "" {
		return VisiblesEnHTML(c.Adjuntos, c.tal())
	}
	return slices.DeleteFunc(Visibles(c.Adjuntos), func(a AdjuntoVisible) bool {
		return conFormato && c.Texto != "" && esFotoEnLinea(a.Adjunto)
	})
}

// verAdjuntosDelHilo abre el diálogo y lee los mensajes que falten.
func (b *Buzon) verAdjuntosDelHilo() {
	t, c := b.P.T, b.P.Lector.Conversacion
	todos := ui.NuevoBoton(t.T("reader.downloadAll", nil), nil).Con(ui.Primario, ui.TallaMD)
	todos.Inerte = true
	d := b.dialogoQueLee(t.T("reader.allAttachments", nil), todos)
	if d == nil {
		return
	}
	con := slices.DeleteFunc(slices.Clone(c.Mensajes), func(m Mensaje) bool { return !m.ConAdjunto })
	var leer func()
	leer = func() {
		b.leerAdjuntosDelHilo(con, func(faltan bool) { b.pintarAdjuntosDelHilo(d, todos, c.Ultimo, con, faltan, leer) })
	}
	leer()
}

// leerAdjuntosDelHilo lee todos aunque alguno falle, y dice si falta alguno.
func (b *Buzon) leerAdjuntosDelHilo(ms []Mensaje, luego func(faltan bool)) {
	var paso func(i int, faltan bool)
	paso = func(i int, faltan bool) {
		if i == len(ms) {
			luego(faltan)
			return
		}
		b.conCuerpos([]string{ms[i].ID}, func(ok bool) { paso(i+1, faltan || !ok) })
	}
	paso(0, false)
}

func (b *Buzon) pintarAdjuntosDelHilo(d *ui.Dialogo, todos *ui.Boton, ultimo Mensaje, ms []Mensaje, faltan bool, repetir func()) {
	lienzo := b.P.Lienzo()
	if !d.Abierto() || lienzo == nil {
		return
	}
	t := b.P.T
	ancho := AnchoCuerpoDialogo(ui.DialogoXL, lienzo.Size().Width)
	var lista []adjuntoDelHilo
	for _, m := range ms {
		for _, a := range adjuntosVistos(b.cuerpos[m.ID], b.fmto != nil) {
			lista = append(lista, adjuntoDelHilo{m, a})
		}
	}
	filas := make([]fyne.CanvasObject, 0, len(lista))
	for i := range lista {
		filas = append(filas, b.filaAdjuntoDelHilo(d, lista, i, ancho))
	}
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(4)})
	if faltan {
		cuerpo.Add(b.franjaReintentar("reader.attachmentsFailed", repetir))
	}
	switch {
	case len(filas) > 0:
		cuerpo.Add(enCajaConFiletes(filas))
	case !faltan:
		cuerpo.Add(b.noSeVe(t.T("reader.allAttachmentsEmpty", nil)))
	}
	// «Descargar todo» solo tiene sentido con 2 o más adjuntos (`DescargarTodo` de AccionesDelMensaje.tsx).
	ocupado := b.P.Lector.DescargandoTodo[ultimo.ID]
	todos.Cargando = ocupado
	todos.Inerte = len(lista) < 2 || ocupado
	todos.AlPulsar = func() {
		adjuntos := make([]AdjuntoVisible, 0, len(lista))
		for _, x := range lista {
			adjuntos = append(adjuntos, x.adjunto)
		}
		b.descargarTodoCon(ultimo, adjuntos, func(enCurso bool) {
			todos.Cargando = enCurso
			todos.Inerte = enCurso || len(lista) < 2
			todos.Refresh()
		})
	}
	todos.Refresh()
	d.CambiarCuerpo(cuerpo)
}

func (b *Buzon) filaAdjuntoDelHilo(d *ui.Dialogo, lista []adjuntoDelHilo, en int, ancho float32) fyne.CanvasObject {
	t, l := b.P.T, b.P.Locale
	x := lista[en]
	nombre := nombreAdjunto(x.adjunto.Adjunto)
	sub := i18n.FormatBytes(l, float64(len(x.adjunto.Datos))) + " · " + NombreVisible(t, x.mensaje.De) + " · " +
		FechaLarga(l, x.mensaje.Recibido)
	var botones []*ui.Boton
	if adjuntoSeVe(nombre, x.adjunto.Tipo) {
		ver := ui.NuevoBoton(t.T("reader.preview", nil), func() { b.verAdjuntoEnLista(lista, en) }).Con(ui.Fantasma, ui.TallaSM)
		ver.Rotulo = t.T("reader.previewNamed", i18n.Vars{"name": nombre})
		botones = append(botones, ver)
	}
	bajar := ui.NuevoBoton(t.T("settings.download", nil), func() { b.descargarAdjunto(x.mensaje, x.adjunto) }).Con(ui.Fantasma, ui.TallaSM)
	bajar.Rotulo = t.T("reader.download", i18n.Vars{"name": nombre})
	ir := ui.NuevoBoton(t.T("reader.goToMessage", nil), func() {
		d.AlCerrar()
		b.P.Lector.IrAlMensaje(x.mensaje.ID)
	}).Con(ui.Fantasma, ui.TallaSM)
	return filaDeDialogo(ancho, nombre, sub, append(botones, bajar, ir)...)
}

// ---- Piezas de los diálogos con lista ----

// filaDeDialogo es una fila de una lista dentro de un diálogo: un título, una línea debajo y
// sus botones, a la derecha si caben o en otra línea si no.
func filaDeDialogo(ancho float32, titulo, sub string, botones ...*ui.Boton) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	hueco := tema.Espacio(1)
	util := ancho - 2*tema.Borde - 2*tema.Espacio(3)
	acciones := container.New(ui.Flujo{Hueco: hueco})
	var w float32
	for _, b := range botones {
		w += b.MinSize().Width + hueco
		acciones.Add(b)
	}
	enUna := util-w >= 12*tema.Rem
	texto := util
	if enUna {
		texto = util - w - tema.Espacio(3)
	}
	columna := container.New(ui.Columna{},
		ui.NuevoParrafo(titulo, tema.TextoSM, ui.SemiNegrita, "text", v).A(texto).Recortado(1),
		ui.NuevoParrafo(sub, tema.TextoXS, ui.Normal, "text-subtle", v).A(texto).Recortado(2))
	margen := ui.MargenXY(tema.Espacio(3), tema.Espacio(2))
	if enUna {
		return container.New(margen, container.New(extremos{centro: true}, columna, acciones))
	}
	return container.New(margen, container.New(ui.Columna{Hueco: tema.Espacio(1)}, columna, acciones))
}

// franjaReintentar es un aviso con «Reintentar» dentro de un diálogo.
func (b *Buzon) franjaReintentar(clave string, repetir func()) fyne.CanvasObject {
	t := b.P.T
	return container.New(franjaDeDialogo{},
		ui.NuevaAyudaEnLinea(t.T(clave, nil)).ConTono(ui.AyudaAviso),
		ui.NuevoBoton(t.T("common.retry", nil), repetir).Con(ui.Secundario, ui.TallaSM))
}

// franjaDeDialogo es franjaLayout con un alto que sabe contar `ui.AltoA`.
type franjaDeDialogo struct{ franjaLayout }

// AltoCon es el alto a ese ancho.
func (f franjaDeDialogo) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return f.alto(objs, ancho)
}
