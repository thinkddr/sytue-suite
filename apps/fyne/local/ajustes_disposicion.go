// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// El mínimo de AppTabs es el mayor de TODAS sus pestañas. Una ruta o una
// dirección larga en una pestaña oculta no debe ensanchar las demás. El
// desplazador mide las filas al ancho actual, también al girar el teléfono.
type cuerpoFluido struct {
	desplaza *container.Scroll
}

func (cuerpoFluido) Layout(objetos []fyne.CanvasObject, tam fyne.Size) {
	layout.NewStackLayout().Layout(objetos, tam)
}

func (c cuerpoFluido) MinSize(objetos []fyne.CanvasObject) fyne.Size {
	ancho := c.desplaza.Size().Width
	if ancho <= 0 {
		ancho = ui.AnchoLecturaAjustes
	}
	return fyne.NewSize(0, ui.AltoA(objetos[0], ancho))
}

// DesplazarColumna mide párrafos y rejillas al ancho del desplazador
// sin imponer el ancho de sus hijos como mínimo de la ventana.
func DesplazarColumna(contenido fyne.CanvasObject) *container.Scroll {
	s := container.NewVScroll(contenido)
	s.Content = container.New(cuerpoFluido{desplaza: s}, contenido)
	return s
}

func pestanaAjustes(titulo string, contenido fyne.CanvasObject) *container.TabItem {
	s := DesplazarColumna(contenido)
	s.SetMinSize(fyne.NewSize(0, 24*tema.Rem))
	return container.NewTabItem(titulo, s)
}

func columnaAjustes(objetos ...fyne.CanvasObject) *fyne.Container {
	return container.New(ui.Columna{Hueco: ui.HuecoSeccionPlana}, objetos...)
}

func accionesAjustes(botones ...fyne.CanvasObject) *fyne.Container {
	return container.New(ui.FilaAuto{
		Hueco: ui.HuecoAccionesAjustes, SaltoFila: ui.HuecoAccionesAjustes,
		Partir: true, Derecha: len(botones),
	}, botones...)
}

func botonAjustes(texto string, accion func()) *ui.Boton {
	return ui.NuevoBoton(texto, accion).Con(ui.Secundario, ui.TallaMD)
}

// Una sola columna de campos alinea los controles de formularios distintos
// sin reservar sitio a la izquierda para la etiqueta más larga.
func formularioAjustes(campos ...*widget.FormItem) *widget.Form {
	f := widget.NewForm(campos...)
	f.Orientation = widget.Vertical
	return f
}

// Nombres, correos y rutas pueden no tener espacios. Se leen enteros incluso
// con letra grande y las acciones empiezan debajo de la última línea.
func filaAjustes(titulo, detalle string, acciones ...fyne.CanvasObject) *fyne.Container {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	nombre := ui.NuevoParrafo(titulo, tema.TextoBase, ui.SemiNegrita, "text", v)
	nombre.PartirPalabras = true
	fila := container.New(ui.Columna{Hueco: ui.MargenDescSeccionAjustes}, nombre)
	if detalle != "" {
		descripcion := ui.NuevoParrafo(detalle, tema.TextoSM, ui.Normal, "text-muted", v)
		descripcion.PartirPalabras = true
		fila.Add(descripcion)
	}
	for _, accion := range acciones {
		fila.Add(accion)
	}
	return fila
}

func proveedoresAjustes(botones ...fyne.CanvasObject) *fyne.Container {
	ancho := float32(14 * tema.Rem)
	for _, b := range botones {
		ancho = max(ancho, b.MinSize().Width)
	}
	return container.New(ui.Rejilla{Min: ancho, Hueco: ui.HuecoAccionesAjustes}, botones...)
}
