// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// abrirVistaRapidaHoja es la vista rápida en el TELÉFONO, como en `EventPopover.tsx`
// (`useEnHoja`): un evento de la vista de mes mide 40 en una pantalla de 390 y el panel
// no cabe junto a él, así que se presenta como la hoja de los diálogos —el título del
// evento como título, el detalle en el cuerpo y las acciones en el pie, a todo el
// ancho—. Mismo contenido y mismas acciones que el panel de escritorio.
func (a *App) abrirVistaRapidaHoja(c fyne.Canvas, o Ocurrencia) {
	p := a.P
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var d *ui.Dialogo
	cerrar := func(despues func()) func() {
		return func() {
			d.Cerrar()
			if despues != nil {
				despues()
			}
		}
	}
	solo := o.SoloLectura
	var pieObjs []fyne.CanvasObject
	var pieLayout ui.PieAcciones
	switch {
	case solo:
		if a.Cal != nil && o.Event.ID != "" {
			pieObjs = append(pieObjs, ui.NuevoBoton(p.t("popover.downloadIcs", nil), cerrar(func() { a.descargarEventoICS(o) })).
				Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Descargar, 16))
		}
		pieObjs = append(pieObjs, ui.NuevoBoton(p.t("popover.copyToMine", nil), cerrar(func() { a.duplicar(o) })).Con(ui.Secundario, ui.TallaMD))
	default:
		// Mismo pie que `EventPopover.tsx:399-460`: Eliminar (`danger`), Descargar .ics
		// (`ghost`) si procede, Duplicar (`secondary`) y Editar (`primary`).
		pieLayout = ui.PieAcciones{Izquierda: 1}
		pieObjs = append(pieObjs, ui.NuevoBoton(p.t("common.delete", nil), cerrar(func() { a.eliminar(o) })).Con(ui.Peligro, ui.TallaMD))
		if a.Cal != nil && o.Event.ID != "" {
			pieObjs = append(pieObjs, ui.NuevoBoton(p.t("popover.downloadIcs", nil), cerrar(func() { a.descargarEventoICS(o) })).
				Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Descargar, 16))
		}
		pieObjs = append(pieObjs,
			ui.NuevoBoton(p.t("popover.duplicate", nil), cerrar(func() { a.duplicar(o) })).Con(ui.Secundario, ui.TallaMD),
			ui.NuevoBoton(p.t("common.edit", nil), cerrar(func() { a.editar(o) })).Con(ui.Primario, ui.TallaMD))
	}
	pie := container.New(pieLayout, pieObjs...)
	d = ui.NuevoDialogo(resumenDe(o, p.t("event.untitled", nil)), nil).Con(ui.DialogoSM, pie)
	ancho := ui.AnchoCuerpoDialogo(d, ui.AreaUtil(c))
	hijos := []fyne.CanvasObject{container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, p.detalleHoja(o, ancho, v)...)}
	if inv := p.seccionInvitados(o.Event, ancho, tema.TextoSM); inv != nil {
		hijos = append(hijos, inv)
		if escribir := a.escribirInvitados(o); escribir != nil {
			hijos = append(hijos, container.NewHBox(p.botonEscribir(ui.TallaMD, cerrar(escribir))))
		}
	}
	if o.Event.ConferenceURL != "" && a.AbrirEnlace != nil {
		url := o.Event.ConferenceURL
		unirse := ui.NuevoBoton(p.t("popover.join", nil), func() { a.AbrirEnlace(url) }).Con(ui.Primario, ui.TallaMD).ConIcono(iconos.Video, 16)
		hijos = append(hijos, container.NewStack(unirse))
	}
	if a.Notas != nil && o.Event.UID != "" {
		hueco := container.New(ui.Columna{})
		hijos = append(hijos, hueco)
		uid := o.Event.UID
		a.lanzar(func(vida context.Context) {
			l, err := a.notasDe(vida, uid)
			a.enUI(func() {
				if err != nil {
					return
				}
				hueco.Objects = []fyne.CanvasObject{p.seccionNotas(o, l, func(ruta string) {
					d.Cerrar()
					if a.AbrirNotas != nil {
						a.AbrirNotas(ruta)
					}
				})}
				hueco.Refresh()
				d.Recolocar()
			})
		})
	}
	if respuesta := a.miRespuesta(o); respuesta != "" {
		botones := p.botonesRespuesta(respuesta, ui.TallaMD, func(estado string) {
			cerrar(func() { a.responder(o, estado) })()
		})
		// `border-border-subtle border-t pt-3`, como en la web.
		filete := canvas.NewRectangle(tema.Color("border-subtle", v))
		hijos = append(hijos, container.New(&conFileteArriba{Pad: tema.Espacio(3)}, filete,
			container.New(ui.Columna{Hueco: espacio2},
				ui.NuevoParrafo(p.t("popover.respond", nil), tema.TextoXS, ui.Normal, "text-subtle", v).A(ancho),
				container.NewGridWithColumns(3, botones...))))
	}
	if solo {
		hijos = append(hijos, ui.NuevoParrafo(p.t("popover.readOnly", nil), tema.TextoXS, ui.Normal, "text-subtle", v).A(ancho))
	}
	// Solo «Copiar detalles» queda al final del cuerpo (`EventPopover.tsx:552-561`):
	// «Descargar .ics» y «Eliminar» viven en el pie junto a Duplicar y Editar.
	copiar := ui.NuevoBoton(p.t("popover.copyDetails", nil), func() { a.copiarDetalles(o) }).
		Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Copias, 16)
	sacar := []fyne.CanvasObject{copiar}
	if ui.PuedeCompartir() {
		sacar = append(sacar, p.botonCompartir(ui.TallaMD, func() string { return p.textoDetalles(o) })...)
	}
	hijos = append(hijos, container.New(ui.Flujo{Hueco: espacio2, Ancho: ancho}, sacar...))
	if b := a.plegadasHoja(o, ancho, func() { d.Cerrar() }, func() { d.Recolocar() }); b != nil {
		hijos = append(hijos, b)
	}
	d.CambiarCuerpo(container.New(ui.Columna{Hueco: tema.Espacio(3)}, hijos...))
	a.mostrarDialogo(d, c)
}

// plegadasHoja es «Duplicar en otro día» y «Cambiar el color»; nil sin conexión.
func (a *App) plegadasHoja(o Ocurrencia, ancho float32, cerrar, crecer func()) fyne.CanvasObject {
	if a.P.SinConexion {
		return nil
	}
	var ponerColor func(string)
	if !o.SoloLectura {
		ponerColor = func(hex string) { cerrar(); a.cambiarColor(o, hex) }
	}
	return a.P.accionesPlegadas(o, ancho, ui.TallaMD, func(dia time.Time) { cerrar(); a.duplicarEn(o, dia) }, ponerColor, crecer)
}

// detalleHoja es el `<dl>` de la hoja, en `text-sm`: cuándo con el punto, repetición,
// «Disponible», lugar, calendario y descripción.
func (p *Pantalla) detalleHoja(o Ocurrencia, ancho float32, v tema.Variante) []fyne.CanvasObject {
	parrafo := func(s, token string) *ui.Parrafo {
		return ui.NuevoParrafo(s, tema.TextoSM, ui.Normal, token, v).A(ancho)
	}
	// Lo que lleva algo en la columna del punto —el punto o un glifo— empieza su texto
	// en el mismo sitio: tras los 10 de la columna y su `gap-2`.
	columna := ancho - ladoPuntoRapida - espacio2
	conGlifo := func(i iconos.Icono, s string) fyne.CanvasObject {
		return lineaConGlifo(i, 14, parrafo(s, "text-muted").A(columna).Recortado(1), false)
	}
	var detalle []fyne.CanvasObject
	if cuando := p.cuandoDe(o); cuando != "" {
		// El punto del color del calendario delante del «cuándo»: en la hoja no hay
		// cabecera propia donde ponerlo. Va en la fila de los glifos, y no en un
		// `container.NewBorder`, cuyo hueco es el `Padding` del tema y no el `gap-2`.
		detalle = append(detalle, container.New(&filaGlifo{Lado: ladoPuntoRapida},
			puntoDe(o.Color, ladoPuntoRapida), parrafo(cuando, "text-muted").A(columna)))
	}
	if rep := p.repeticionDe(o); rep != "" {
		detalle = append(detalle, conGlifo(iconos.Rotar, rep))
	}
	if Disponible(o) {
		detalle = append(detalle, parrafo(p.t("popover.showsAsFree", nil), "text-muted"))
	}
	if o.Event.Location != "" {
		detalle = append(detalle, p.conEnlaces(parrafo(o.Event.Location, "text-muted")))
	}
	if cal := p.nombreCalendarioDe(o); cal != "" {
		detalle = append(detalle, conGlifo(iconos.Calendario, cal))
	}
	if o.Event.Description != "" {
		detalle = append(detalle, p.conEnlaces(parrafo(o.Event.Description, "text")))
	}
	return detalle
}

// notasDe pide a Notepads las notas de un evento, con el mismo plazo que el panel.
func (a *App) notasDe(vida context.Context, uid string) ([]api.Note, error) {
	ctx, parar := context.WithTimeout(vida, plazo)
	defer parar()
	return a.Notas(ctx, uid)
}
