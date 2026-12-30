// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"cmp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// rotulosDeHallazgo son las claves de cada tipo, en el orden en que se enseñan; la de la ayuda
// es la misma con «.help».
var rotulosDeHallazgo = []struct {
	tipo  rico.TipoDeHallazgo
	clave string
}{
	{rico.SinAlternativa, "accessibility.alt"},
	{rico.SaltoDeNivel, "accessibility.level"},
	{rico.TituloVacio, "accessibility.emptyHeading"},
	{rico.TablaSinCabecera, "accessibility.table"},
	{rico.EnlaceSinTexto, "accessibility.link"},
	{rico.Contraste, "accessibility.contrast"},
}

// FilaDeAccesibilidad es una cosa por revisar: de qué clase, con qué se reconoce, cómo se llega y,
// si se arregla sin preguntar nada, cómo.
type FilaDeAccesibilidad struct {
	// Clave es la del título de su clase; la de la ayuda es la misma con «.help».
	Clave, Texto string
	Ir           func()
	// Rotulo es el nombre del botón que la arregla; sin Corregir no hay botón.
	Rotulo   string
	Corregir func()
}

// ListaDeAccesibilidad es la de `AccesibilidadPanel.tsx`, la misma en Docus y en Diapos: cuántas
// hay y, clase a clase en el orden de `claves`, sus filas. Devuelve también los botones que
// arreglan algo, para llevar el foco de uno a otro.
func ListaDeAccesibilidad(t func(string, ...i18n.Vars) string, claves []string, todas []FilaDeAccesibilidad) (fyne.CanvasObject, []*editor.BotonPanel) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	margen := func(arr, x float32, o fyne.CanvasObject) fyne.CanvasObject {
		return container.New(layout.NewCustomPaddedLayout(arr, 0, x, x), o)
	}
	parrafo := func(texto string, e tema.Escalon, p ui.Peso, token string) fyne.CanvasObject {
		return margen(0, MargenCuerpo, ui.NuevoParrafo(texto, e, p, token, v))
	}
	if len(todas) == 0 {
		return margen(MargenCuerpo, 0, parrafo(t("accessibility.ok"), tema.TextoSM, ui.Normal, "text-muted")), nil
	}
	bloques := []fyne.CanvasObject{
		parrafo(t("accessibility.count", i18n.Vars{"count": len(todas)}), tema.TextoSM, ui.Normal, "text-muted"),
	}
	var arreglos []*editor.BotonPanel
	for _, clave := range claves {
		var filas []fyne.CanvasObject
		for _, h := range todas {
			if h.Clave != clave {
				continue
			}
			var fila fyne.CanvasObject = nuevaFilaEsquema(cmp.Or(h.Texto, t("pdf.comments.goto")), 2, h.Ir)
			if h.Corregir != nil {
				b := editor.NuevoBotonPanel(iconos.EdTic, "", h.Rotulo, h.Corregir)
				arreglos = append(arreglos, b)
				fila = container.NewBorder(nil, nil, nil, b, fila)
			}
			filas = append(filas, fila)
		}
		if len(filas) == 0 {
			continue
		}
		bloques = append(bloques, container.New(ui.Columna{},
			parrafo(t(clave), tema.TextoSM, ui.SemiNegrita, "text"),
			parrafo(t(clave+".help"), tema.TextoXS, ui.Normal, "text-muted"),
			margen(tema.Espacio(1), tema.Espacio(2), container.New(ui.Columna{}, filas...))))
	}
	return container.NewVScroll(container.New(layout.NewCustomPaddedLayout(MargenCuerpo, MargenCuerpo, 0, 0),
		container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloques...))), arreglos
}

// PanelAccesibilidad es `AccesibilidadPanel.tsx`: lo que alguien con lector de pantalla o con
// baja visión se encontraría mal en el documento, y un clic para ir a cada sitio.
func (f *Folio) PanelAccesibilidad() fyne.CanvasObject {
	claves := make([]string, len(rotulosDeHallazgo))
	var filas []FilaDeAccesibilidad
	hallazgos := f.doc.RevisarAccesibilidad()
	for i, r := range rotulosDeHallazgo {
		claves[i] = r.clave
		for _, h := range hallazgos {
			if h.Tipo != r.tipo {
				continue
			}
			filas = append(filas, FilaDeAccesibilidad{Clave: r.clave, Texto: h.Texto, Ir: func() {
				if l, p, ok := h.Lugar(f.doc); ok {
					f.saltarA(l, p)
				}
			}})
		}
	}
	o, _ := ListaDeAccesibilidad(f.ctx.Traducir, claves, filas)
	return o
}
