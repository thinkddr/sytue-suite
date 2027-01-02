// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # El cuadro de «Análisis rápido» (`sheets/CuadroAnalisis.tsx`)
//
// Cada botón manda su comando sobre lo elegido y cierra. Lo que calcula está en
// `analisis_rapido.go`.

// rotuloTotal es `ROTULO_TOTAL`: el del botón y el que se escribe al lado del total.
var rotuloTotal = map[string]string{
	"SUM": "query.agg.sum", "AVERAGE": "query.agg.avg", "COUNT": "pivot.agg.count",
	"PCT": "pivot.show.pctGrand", "RUNNING": "pivot.show.running",
}

// Las reglas y los gráficos que se ofrecen, en el orden de la web.
var (
	reglasDeNumeros = []struct {
		clave string
		regla map[string]any
	}{
		{"sheet.cond.dataBar", map[string]any{"kind": "dataBar", "color": coloresBarra[0]}},
		{"sheet.colorScale", map[string]any{"kind": "colorScale", "scale": escalasRegla[0].escala}},
		{"sheet.iconSet", map[string]any{"kind": "iconSet", "icons": "arrows"}},
		{"sheet.cond.above", map[string]any{"kind": "above", "fill": rellenosRegla[0]}},
		{"sheet.quick.top", map[string]any{"kind": "top", "rank": 10, "percent": true, "fill": rellenosRegla[0]}},
	}
	reglasDeTodo = []struct {
		clave string
		regla map[string]any
	}{
		{"sheet.cond.dup", map[string]any{"kind": "dup", "fill": rellenosRegla[0]}},
		{"sheet.cond.unique", map[string]any{"kind": "unique", "fill": rellenosRegla[0]}},
	}
	graficosRapidos = [][2]string{
		{"chart.kind.bar", "bar"},
		{"chart.kind.hbar", "hbar"},
		{"chart.kind.line", "line"},
		{"chart.kind.area", "area"},
		{"chart.kind.pie", "pie"},
		{"chart.kind.scatter", "scatter"},
	}
	minisRapidos = [][2]string{{"spark.kind.line", "line"}, {"spark.kind.column", "column"}, {"spark.kind.winloss", "winloss"}}
)

// analizar es la orden `quickanalysis` sobre lo elegido; con una celda sola, sobre todos los
// datos de la hoja.
func (c *Lienzo) analizar(valor string) {
	r, l := c.Rejilla, c.Libro
	rc := r.rect()
	if rc.C1 == rc.C2 && rc.R1 == rc.R2 {
		c1, f1, c2, f2, hay := l.usado()
		if !hay {
			c.advertir("sheet.quick", "sheet.msg.noData")
			return
		}
		rc = formula.Rect{C1: c1, R1: f1, C2: c2, R2: f2}
	}
	if valor == "" {
		r.elegir(rc)
		c.cuadroAnalisis(rc)
		return
	}
	o, ok := saneaAnalisis(valor)
	if !ok {
		return
	}
	if fallo := l.Analizar(rc, o, c.t(rotuloTotal[o.Total], nil)); fallo != "" {
		c.advertir("sheet.quick", map[string]string{
			falloVacio: "sheet.msg.noData", falloSitio: "sheet.msg.noRoom", falloOcupado: "sheet.quick.busy",
		}[fallo])
		return
	}
	c.trasCambio()
}

// dinamicaPropuesta es la tabla dinámica que se ofrece: los rótulos en filas y la suma del
// primer número. "" si no hay de qué.
func (c *Lienzo) dinamicaPropuesta(rc, cuerpo formula.Rect) string {
	valor, ok := campoDeDinamica(rc, c.Libro.lector())
	if !ok {
		return ""
	}
	b, _ := json.Marshal(map[string]any{
		"source": Ref(rc.C1, rc.R1) + ":" + Ref(cuerpo.C2, cuerpo.R2), "anchor": Ref(rc.C2+2, rc.R1),
		"rows": []any{map[string]any{"field": 0}}, "cols": []any{},
		"values": []any{map[string]any{"field": valor, "fn": "sum"}},
	})
	return string(b)
}

// cuadroAnalisis abre el cuadro para `rc`.
func (c *Lienzo) cuadroAnalisis(rc formula.Rect) {
	l, v := c.Libro, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	rango := Ref(rc.C1, rc.R1) + ":" + Ref(rc.C2, rc.R2)
	cuerpo, numeros := cuerpoDeNumeros(rc, l.lector())
	cabecera := cuerpo.R1 > rc.R1
	if !numeros {
		cabecera = pareceCabecera(rc, l.Valor)
	}
	var q *cuadro
	boton := func(clave string, cmd editor.Comando, valor any) fyne.CanvasObject {
		return ui.NuevoBoton(c.t(clave, nil), func() {
			if q != nil {
				q.d.Cerrar()
			}
			c.mandar(cmd, valor)
		}).Con(ui.Secundario, ui.TallaSM)
	}
	bloque := func(clave string, botones ...fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Columna{Hueco: tema.Espacio(2)},
			ui.NuevoRotulo(c.t(clave, nil), tema.TextoSM, ui.SemiNegrita, "text"),
			container.New(ui.Flujo{Hueco: tema.Espacio(2)}, botones...))
	}
	totales := func(lado string) []fyne.CanvasObject {
		out := make([]fyne.CanvasObject, len(TotalesRapidos))
		for i, t := range TotalesRapidos {
			out[i] = boton(rotuloTotal[t], CmdAnalisisRapido, ordenAnalisis{Total: t, Lado: lado})
		}
		return out
	}
	var reglas, tablas []fyne.CanvasObject
	lista := reglasDeTodo
	if numeros {
		lista = append(append(lista[:0:0], reglasDeNumeros...), reglasDeTodo...)
	}
	for _, x := range lista {
		regla := map[string]any{"range": rango}
		for k, y := range x.regla {
			regla[k] = y
		}
		reglas = append(reglas, boton(x.clave, CmdCondAnadir, regla))
	}
	if suyas, _ := l.reglasDentro(rc); len(suyas) > 0 {
		reglas = append(reglas, boton("sheet.quick.clear", CmdAnalisisRapido, ordenAnalisis{Limpia: true}))
	}
	tablas = append(tablas, boton("data.table.format", CmdTablaAnadir, map[string]any{"range": rango, "headers": cabecera}))
	if d := c.dinamicaPropuesta(rc, cuerpo); d != "" {
		tablas = append(tablas, boton("data.pivot", CmdDinamica, d))
	}
	filas := []fyne.CanvasObject{
		ui.NuevoParrafo(rango, tema.TextoSM, ui.Normal, "text-muted", v),
		bloque("cf.title", reglas...),
	}
	if numeros {
		graficos, minis := make([]fyne.CanvasObject, 0, len(graficosRapidos)), make([]fyne.CanvasObject, 0, len(minisRapidos))
		for _, g := range graficosRapidos {
			graficos = append(graficos, boton(g[0], CmdGrafico, map[string]any{"type": g[1], "range": rango}))
		}
		for _, m := range minisRapidos {
			minis = append(minis, boton(m[0], CmdAnalisisRapido, ordenAnalisis{Mini: m[1]}))
		}
		filas = append(filas, bloque("slides.box.chart", graficos...),
			bloque("sheet.quick.below", totales("below")...), bloque("sheet.quick.right", totales("right")...),
			bloque("settings.table", tablas...), bloque("data.sparkline.title", minis...))
	} else {
		filas = append(filas, bloque("settings.table", tablas...))
	}
	if q = c.abrirCuadroDe(ui.DialogoMD, "sheet.quick", "", nil, filas...); q != nil {
		q.cerrar.Con(ui.Fantasma, ui.TallaMD) // lo que se hace son los botones de dentro
	}
}
