// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// anchoTituloGrafico es el `w-40` del campo del título.
var anchoTituloGrafico = tema.Espacio(40)

// coloresGraficoMax son las muestras de color que se enseñan.
const coloresGraficoMax = 12

// ClasesDeGrafico son los gráficos que se eligen en Diapos y en Docus, traducidos.
func ClasesDeGrafico(ctx *Contexto) []Opcion {
	ops := make([]Opcion, len(figuras.ClasesGrafico))
	for i, c := range figuras.ClasesGrafico {
		ops[i] = Opcion{Valor: c.ID, Rotulo: ctx.Traducir(c.Clave)}
	}
	return ops
}

// AspectoDeGrafico son los mandos de `AspectoDelGrafico`: título, leyenda, etiquetas y colores.
// `cambiar` recibe cada cambio y si es una tecla del título, que no rehace el panel.
func AspectoDeGrafico(ctx *Contexto, g *figuras.Grafico, cambiar func(tecleando bool, f func(*figuras.Grafico))) []fyne.CanvasObject {
	titulo := ui.NuevaEntrada("").ConPropia(CampoCelda(ui.SueloTactil(AltoSelectPanel), tema.Espacio(1)))
	titulo.Rotulo, titulo.Ancho, titulo.Radio = ctx.Traducir("chart.field.title"), anchoTituloGrafico, tema.RadioSM
	titulo.PonerTexto(g.Titulo)
	titulo.SoloLectura(ctx.SoloLectura)
	titulo.AlCambiar(func(s string) {
		r := []rune(s)
		s = string(r[:min(len(r), figuras.TituloGraficoMax)])
		cambiar(true, func(g *figuras.Grafico) { g.Titulo = s })
	})
	sitios := []Opcion{
		{Valor: "", Rotulo: ctx.Traducir("chart.legend.none")},
		{Valor: "bottom", Rotulo: ctx.Traducir("chart.legend.bottom")},
		{Valor: "right", Rotulo: ctx.Traducir("chart.legend.right")},
	}
	leyenda := NuevoSelectorCinta(ctx.Traducir("chart.legend"), AnchoNativo(sitios), sitios, g.Leyenda,
		func(v string) { cambiar(false, func(g *figuras.Grafico) { g.Leyenda = v }) })
	leyenda.Alto, leyenda.Inerte = AltoSelectPanel, ctx.SoloLectura
	etiquetas := ui.NuevaCasilla(ctx.Traducir("chart.labels"), func(v bool) {
		cambiar(false, func(g *figuras.Grafico) {
			g.Etiquetas = nil
			if v {
				g.Etiquetas = &v
			}
		})
	})
	etiquetas.Marcada, etiquetas.Escalon = g.ConEtiquetas(), tema.TextoXS
	if ctx.SoloLectura {
		etiquetas.Disable()
	}
	objs := make([]fyne.CanvasObject, 0, 3+coloresGraficoMax+1)
	objs = append(objs, CampoRotulado(ctx.Traducir("chart.field.title"), titulo), CampoRotulado(ctx.Traducir("chart.legend"), leyenda), etiquetas)

	// En un circular cada color es de una porción; en los demás, de una serie.
	nombres, series := figuras.Datos(g.Rejilla)
	if g.Tipo != "pie" {
		nombres = nil
		for _, s := range series {
			nombres = append(nombres, s.Nombre)
		}
	}
	for k, n := range nombres[:min(len(nombres), coloresGraficoMax)] {
		if n == "" {
			n = strconv.Itoa(k + 1)
		}
		m := NuevaMuestraCinta(ctx, iconos.EdRect, ctx.Traducir("chart.series.color", i18n.Vars{"name": n}),
			figuras.ColorDeSerie(g, k), PaletaContenido, func(hex string) {
				cambiar(false, func(g *figuras.Grafico) { g.PonerColor(k, hex) })
			})
		m.Inerte = ctx.SoloLectura
		objs = append(objs, m)
	}
	if len(g.Colores) > 0 {
		auto := NuevoBotonPanel(iconos.EdDeshacer, ctx.Traducir("chart.series.auto"), ctx.Traducir("chart.series.auto"),
			func() { cambiar(false, func(g *figuras.Grafico) { g.Colores = nil }) })
		auto.Inerte = ctx.SoloLectura
		objs = append(objs, auto)
	}
	return objs
}
