// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Cómo se recorre la línea de tiempo: saltar a una fecha y los grupos de «Vista» del «…».

// unaPagina es lo que cabe en la primera página: con menos, y de un solo año, no hay
// adónde saltar.
const unaPagina = 100

// haySaltos dice si hay adónde saltar: sin eso, el menú no lo ofrece.
func haySaltos(anyos []api.TimelineYear) bool {
	return len(anyos) > 1 || len(anyos) == 1 && anyos[0].Count > unaPagina
}

// SaltosDeFecha es `BarraDeAnyos.tsx`: «Recientes», un botón por año, con uno elegido sus
// doce meses, y el campo de fecha para ir a un día suelto. El elegido va en secundario y
// los demás de fantasma. Va en el diálogo «Saltar a una fecha» (App.abrirSaltos).
func SaltosDeFecha(v Vista, anyos []api.TimelineYear, activo string, alElegir func(desde string)) *fyne.Container {
	boton := func(texto, desde string, puesto bool) *ui.Boton {
		variante := ui.Fantasma
		if puesto {
			variante = ui.Secundario
		}
		return ui.NuevoBoton(texto, func() { alElegir(desde) }).Con(variante, ui.TallaSM)
	}
	anyo := activo[:min(len(activo), 4)]
	hijos := append(make([]fyne.CanvasObject, 0, 1+len(anyos)), boton(v.Traduce("gallery.latest"), "", activo == ""))
	for _, a := range anyos {
		n := strconv.Itoa(a.Year)
		hijos = append(hijos, boton(n, n, n == anyo))
	}
	hueco := tema.Espacio(3)
	bloques := []ui.Bloque{{Obj: container.New(ui.Flujo{Hueco: tema.Espacio(1)}, hijos...), Margen: hueco}}
	if anyo != "" {
		meses := make([]fyne.CanvasObject, 12)
		for i := range meses {
			desde := fmt.Sprintf("%s-%02d", anyo, i+1)
			nombre := conInicial(i18n.FormatMonthShort(v.T.Locale(), time.Date(2001, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)))
			meses[i] = boton(nombre, desde, activo[:min(len(activo), 7)] == desde)
		}
		bloques = append(bloques,
			ui.Bloque{Obj: container.New(fijo{alto: tema.Borde}, canvas.NewRectangle(tema.Color("border", v.Variante))), Margen: hueco},
			ui.Bloque{Obj: container.New(ui.Rejilla{Fijas: 4, Hueco: tema.Espacio(1)}, meses...), Margen: hueco})
	}
	return ui.PilaBloques(append(bloques, ui.Bloque{Obj: campoDeDia(v, activo, alElegir)})...)
}

// abrirSaltos abre «Saltar a una fecha» desde el «…» de la galería. Era una fila encima de
// las fotos, siempre a la vista para algo que se hace de vez en cuando.
func (a *App) abrirSaltos() {
	if a.w == nil {
		return
	}
	var d *ui.Dialogo
	var cuerpo func() fyne.CanvasObject
	cuerpo = func() fyne.CanvasObject {
		return SaltosDeFecha(a.v, a.anyos, a.g.desde, func(desde string) {
			a.saltarA(desde)
			// Con el año solo se sigue: falta elegir el mes, si se quiere.
			if len(desde) != 4 {
				d.Cerrar()
				return
			}
			d.CambiarCuerpo(cuerpo())
		})
	}
	d = ui.NuevoDialogo(a.v.Traduce("gallery.jumpToDate"), cuerpo()).Con(ui.DialogoSM, nil)
	d.RotuloCerrar = a.v.Traduce("ui.close")
	d.Mostrar(a.w.Canvas())
}

// campoDeDia lleva a un día. Salta al completarlo, tecleado o elegido en el calendario: a
// medio teclear, «LeerFecha» no da ninguna, y un año de antes de la fotografía es una
// fecha a medias.
func campoDeDia(v Vista, activo string, elegir func(string)) fyne.CanvasObject {
	campo := ui.ConCalendario(ui.CampoFecha(ui.CampoSM), v.T.Locale(), time.UTC)
	campo.Rotulo = v.Traduce("gallery.jumpToDate")
	if t, err := time.Parse(time.DateOnly, activo); err == nil {
		campo.PonerTexto(ui.EscribirFecha(t))
	}
	campo.AlCambiar(func(s string) {
		t, vacia, ok := ui.LeerFecha(s, time.UTC)
		if desde := t.Format(time.DateOnly); ok && !vacia && t.Year() >= 1826 && t.Year() <= time.Now().Year() && desde != activo {
			elegir(desde)
		}
	})
	return campo
}

// rotuloDeMenu es el `<p class="px-3 py-1 text-xs font-medium text-text-muted">` que
// encabeza un grupo de opciones.
func rotuloDeMenu(v Vista, clave string) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
		ParrafoEn(v.Traduce(clave), tema.TextoXS, ui.Medio, "text-muted", v.Variante))
}

// gruposDeVista son los del «…» de la galería: el tamaño de las fotos y por qué se agrupan.
func gruposDeVista(v Vista, d Galeria) (tamanyo, agrupar []fyne.CanvasObject) {
	if d.AlVer == nil {
		return nil, nil
	}
	grupo := func(rotulo string, opciones []opcionVista, puesta string, poner func(*ComoSeVe, string)) []fyne.CanvasObject {
		marcables := make([]opcionDeMenu, len(opciones))
		for i, o := range opciones {
			marcables[i] = opcionDeMenu{v.Traduce(o.clave), o.id == puesta, func() { d.AlVer(func(c *ComoSeVe) { poner(c, o.id) }) }}
		}
		return grupoDeMenu(v, rotulo, marcables...)
	}
	return grupo("gallery.tileSize", tamanyos, d.Ver.Tamanyo, func(c *ComoSeVe, id string) { c.Tamanyo = id }),
		grupo("gallery.groupBy", agrupaciones, d.Ver.Agrupar, func(c *ComoSeVe, id string) { c.Agrupar = id })
}
