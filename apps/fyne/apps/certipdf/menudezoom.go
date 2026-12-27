// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// El tanto por ciento de la cinta, que al pulsarlo da a elegir otro o un ajuste: `MenuDeZoom.tsx`.

// zoomsOfrecidos es `ZOOMS`, en tanto por ciento.
var zoomsOfrecidos = []int{50, 75, 100, 125, 150, 200, 400, 800, 1600, 3200, 6400}

// porCiento es ese zoom, que va en píxeles por punto, respecto del tamaño real.
func porCiento(zoom float64) int { return int(math.Round(zoom / pixelesPorPunto * 100)) }

// zoomDe es el de ese tanto por ciento.
func zoomDe(porCiento float64) float64 { return porCiento / 100 * pixelesPorPunto }

func acotarZoom(z float64) float64 { return min(max(z, zoomMinimo), zoomMaximo) }

// ajustesDelMenu son los tres que se ofrecen.
var ajustesDelMenu = []struct {
	cual  Ajuste
	clave string
}{{AjusteAncho, "pdf.zoom.width"}, {AjustePagina, "pdf.zoom.page"}, {AjusteContenido, "pdf.zoom.visible"}}

// menuDeZoom es `h-7 min-w-12 px-1 text-xs text-text-muted`. Leyendo en una columna solo lo dice.
func (b *Barra) menuDeZoom() fyne.CanvasObject {
	var a *Accion
	a = NuevaAccion("", func() {
		soltarFoco(a)
		m := b.zoomsQueHay()
		m.Mostrar(a)
	})
	a.Peso, a.Tinta, a.Ancho, a.Alto, a.PX, a.Radio = ui.Normal, "text-muted", tema.Espacio(12), tema.Espacio(7), tema.Espacio(1), tema.Forma("radius-control")
	b.porciento = a
	if b.EnColumna {
		a.Inerte, a.Opacidad = true, 1
		b.ponerPorciento(int(math.Round(b.Zoom * 100)))
		return a
	}
	b.ponerPorciento(porCiento(b.Zoom))
	return b.pista(a, b.t("pdf.ribbon.group.zoom"))
}

func (b *Barra) ponerPorciento(n int) {
	b.porciento.Texto = strconv.Itoa(n) + "%"
	b.porciento.Nombre = b.t("pdf.ribbon.group.zoom") + ": " + b.porciento.Texto
	b.porciento.Refresh()
}

func (b *Barra) zoomsQueHay() *ui.Menu {
	filas := make([]fyne.CanvasObject, 0, len(zoomsOfrecidos)+1+len(ajustesDelMenu))
	fila := func(texto string, puesto bool, hacer func()) {
		e := ui.NuevoElementoMenu(texto, iconos.Ninguno, hacer)
		e.Denso, e.Marcada, e.TamTic = true, puesto, 14
		filas = append(filas, e)
	}
	for _, n := range zoomsOfrecidos {
		texto := strconv.Itoa(n) + " %"
		if n == 100 {
			texto += " · " + b.t("pdf.initial.actual")
		}
		fila(texto, b.Ajuste == AjusteLibre && porCiento(b.Zoom) == n, func() {
			if b.AlPonerZoom != nil {
				b.AlPonerZoom(zoomDe(float64(n)))
			}
		})
	}
	filas = append(filas, ui.NuevoSeparadorMenu())
	for _, x := range ajustesDelMenu {
		fila(b.t(x.clave), b.Ajuste == x.cual, func() { b.ajuste(x.cual) })
	}
	m := ui.NuevoMenu(filas...)
	m.Rotulo = b.t("pdf.ribbon.group.zoom")
	return m
}
