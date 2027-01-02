// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// alPasar es el `title=` que la web pone en las piezas de la rejilla: lo que sale al dejar
// el ratón encima. Los eventos solo lo enseñan cuando el rótulo va CORTADO, que es cuando
// dice algo que no se está leyendo ya; con 300 ms de espera y no el segundo largo del
// navegador, repetir cada título al cruzar el mes estorbaba.
//
// La pista nace la primera vez que hace falta —un mes lleva más de cien piezas— y va en una
// caja de alto CERO pegada al borde: así el puntero no la encuentra y el `:hover` sigue
// siendo de la pieza (lo mismo que hace `ui.FilaLateral` con el menú plegado).
type alPasar struct {
	// Abajo la pone debajo: lo de la cabecera, que arriba taparía la barra de la suite.
	Abajo bool

	pista  *ui.Pista
	dentro bool
}

// poner se llama en cada Refresh de la pieza con si el puntero está encima y lo que hay que
// enseñar («» si nada). Devuelve los objetos de la pieza, con la pista la primera vez.
func (a *alPasar) poner(objs []fyne.CanvasObject, encima bool, texto string, t fyne.Size) []fyne.CanvasObject {
	if encima == a.dentro {
		return objs
	}
	a.dentro = encima
	if !encima {
		a.cerrar()
		return objs
	}
	if texto == "" || ui.EsTactil() {
		return objs
	}
	if a.pista == nil {
		a.pista = ui.NuevaPista(texto, canvas.NewRectangle(color.NRGBA{}))
		a.pista.Abajo = a.Abajo
		objs = append(objs, a.pista)
	}
	a.pista.Rotulo = texto
	y := float32(0)
	if a.Abajo {
		y = t.Height
	}
	a.pista.Move(fyne.NewPos(0, y))
	a.pista.Resize(fyne.NewSize(t.Width, 0))
	a.pista.MouseIn(nil)
	return objs
}

// cerrar la quita: al salir, al pulsar y al empezar a arrastrar, que si no se queda encima
// de la vista rápida o en el sitio de donde salió el evento.
func (a *alPasar) cerrar() {
	if a.pista != nil {
		a.pista.Cerrar()
	}
}

// siCortado es `rotulo` si lo que se ve no lo dice entero, y «» si ya se lee.
func siCortado(rotulo string, visto ...string) string {
	if strings.Join(strings.Fields(rotulo), " ") == strings.Join(strings.Fields(strings.Join(visto, " ")), " ") {
		return ""
	}
	return rotulo
}

// conTecla es «Buscar eventos (/)»: el rótulo con su atajo, para la pista de un botón. En
// el nombre accesible no va, como en la web.
func (p *Pantalla) conTecla(rotulo, tecla string) string {
	return p.t("header.shortcut", i18n.Vars{"label": rotulo, "key": tecla})
}

// tituloDeFila es lo que dice una fila de «Compartidos conmigo» al pasar: quién lo
// comparte. El servicio guarda en `created_by` a quién lo creó, y no siempre es un correo:
// un identificador interno no le dice nada a nadie, así que ahí queda el nombre.
func (p *Pantalla) tituloDeFila(c api.Calendar) string {
	if strings.Contains(c.SharedBy, "@") {
		return p.t("nav.sharedBy", i18n.Vars{"name": c.SharedBy})
	}
	return ""
}
