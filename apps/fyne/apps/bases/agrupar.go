// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Las filas de la rejilla agrupadas por un campo de selección (el `group_by` de la vista) y
// lo que cada cual ajusta de una columna en su dispositivo. Los grupos son los de las filas
// CARGADAS: con más por cargar, se dice.

// grupoDeFilas es la cabecera de un grupo de la rejilla.
type grupoDeFilas struct {
	// valor es el de la opción ("" = sin valor) y rotulo, cómo se lee.
	valor, rotulo string
	tono          ui.Tono
	// n es cuántas filas tiene, y antes cuántas se ven por encima de él.
	n, antes int
	plegado  bool
}

// altoGrupo es la cabecera de un grupo: `py-1` y el botón, o 44 donde se pulsa con el dedo.
func altoGrupo() float32 { return ui.SueloTactil(tema.Espacio(9)) }

// campoDeGrupos es el campo de selección por el que agrupa sus filas la vista que se mira,
// si es una rejilla.
func (b *Base) campoDeGrupos() (api.BasesField, bool) {
	v := b.vista()
	if v == nil || v.Kind != api.BasesGrid {
		return api.BasesField{}, false
	}
	i := indiceDe(b.Campos, v.Config.GroupBy)
	if i < 0 || b.Campos[i].Kind != api.BasesKindSelect {
		return api.BasesField{}, false
	}
	return b.Campos[i], true
}

// agruparFilas pone las filas en el orden de sus grupos, sin las de los plegados. Un grupo
// vacío no sale: aquí no se arrastra nada a él, como en el tablero. `numeros` es el puesto
// de cada fila entre las cargadas, que es el que se enseña: agrupar no renumera.
func agruparFilas(campo api.BasesField, registros []api.BasesRecord, plegadas []string, sinValor string) (filas []api.BasesRecord, numeros []int, grupos []grupoDeFilas) {
	puesto := make(map[string]int, len(registros))
	for i, r := range registros {
		puesto[r.ID] = i
	}
	filas = []api.BasesRecord{}
	for _, c := range columnasDeTablero(campo, registros) {
		if len(c.registros) == 0 {
			continue
		}
		g := grupoDeFilas{
			valor: c.valor, rotulo: c.valor, tono: tonoDeOpcion(campo, c.valor),
			n: len(c.registros), antes: len(filas), plegado: slices.Contains(plegadas, c.valor),
		}
		if c.valor == "" {
			g.rotulo = sinValor
		}
		grupos = append(grupos, g)
		if g.plegado {
			continue
		}
		for _, r := range c.registros {
			filas, numeros = append(filas, r), append(numeros, puesto[r.ID])
		}
	}
	return filas, numeros, grupos
}

// numeroDe es el de una fila, desde 1.
func (g *rejilla) numeroDe(fila int) int {
	if fila < len(g.Numeros) {
		fila = g.Numeros[fila]
	}
	return g.Desde + fila + 1
}

// yDe es dónde empieza una fila, con las cabeceras de grupo que tiene por encima.
func (g *rejilla) yDe(fila int) float32 {
	y := g.altoCab() + float32(fila)*g.r.alto
	for _, x := range g.Grupos {
		if x.antes <= fila {
			y += altoGrupo()
		}
	}
	return y
}

// yDeGrupo es dónde empieza la cabecera de un grupo.
func (g *rejilla) yDeGrupo(i int) float32 {
	return g.altoCab() + float32(g.Grupos[i].antes)*g.r.alto + float32(i)*altoGrupo()
}

// enY es lo que hay a esa altura: una fila, la cabecera de un grupo, o nada (-1 los dos).
func (g *rejilla) enY(y float32) (fila, grupo int) {
	if g.r == nil || g.r.alto <= 0 || y < g.fijas.Y+g.altoCab() {
		return -1, -1
	}
	cabeceras := 0
	for i := range g.Grupos {
		if arriba := g.yDeGrupo(i); y >= arriba+altoGrupo() {
			cabeceras = i + 1
		} else if y >= arriba {
			return -1, i
		}
	}
	if fila = int((y - g.altoCab() - float32(cabeceras)*altoGrupo()) / g.r.alto); fila < len(g.Registros) {
		return fila, -1
	}
	return -1, -1
}

// ajustesDeColumna es lo que se ajusta desde el menú ▾ de una columna y solo vale en este
// dispositivo.
type ajustesDeColumna struct {
	// alAncho pone el ancho de una columna; 0, el suyo de siempre.
	alAncho func(campo string, px int)
	// alColor da color a las filas por ese campo, o deja de darlo con "".
	alColor func(campo string)
	// alCalculo elige lo que se calcula al pie de una columna. Nil: los totales no se ven.
	alCalculo func(campo, calculo string)
	calculos  map[string]string
}

// pasoAncho es lo que ensancha o estrecha el menú, y anchoDePartida de dónde sale una
// columna sin ajustar.
const (
	pasoAncho      = 40
	anchoDePartida = 160
)

func (a *ajustesDeColumna) menu(g *rejilla, col int, c api.BasesField) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	if c.Kind == api.BasesKindSelect {
		rotulo, nuevo := g.t("grid.colorBy"), c.ID
		if g.Color != nil && g.Color.ID == c.ID {
			rotulo, nuevo = g.t("grid.colorOff"), ""
		}
		out = append(out, ui.NuevoElementoMenu(rotulo, iconos.Rotulador, func() { a.alColor(nuevo) }))
	}
	paso := func(d int) func() {
		return func() {
			de, hay := g.Anchos[c.ID]
			if !hay {
				de = anchoDePartida
			}
			a.alAncho(c.ID, acotarAncho(float64(de+d)))
		}
	}
	mas := ui.NuevoElementoMenu(g.t("grid.wider"), iconos.Mas, paso(pasoAncho))
	menos := ui.NuevoElementoMenu(g.t("grid.narrower"), iconos.Menos, paso(-pasoAncho))
	mas.MantieneAbierto, menos.MantieneAbierto = true, true // se pulsan varias veces seguidas
	out = append(out, mas, menos)
	if _, hay := g.Anchos[c.ID]; hay {
		out = append(out, ui.NuevoElementoMenu(g.t("grid.autoWidth"), iconos.AjustarAncho, func() { a.alAncho(c.ID, 0) }))
	}
	if a.alCalculo != nil {
		rotulo := g.t("summary.calcOf", i18n.Vars{"name": c.Name})
		out = append(out, ui.NuevoElementoMenu(rotulo, iconos.Grafico, func() { a.menuCalculo(g, col, c, rotulo) }))
	}
	return out
}

// menuCalculo es la segunda lista: lo que se puede calcular de esa columna.
func (a *ajustesDeColumna) menuCalculo(g *rejilla, col int, c api.BasesField, rotulo string) {
	if g.r == nil || col >= len(g.r.menus) {
		return
	}
	posibles := calculosDe(c)
	elegido := a.calculos[c.ID]
	if !slices.Contains(posibles, elegido) {
		elegido = posibles[0]
	}
	elementos := make([]fyne.CanvasObject, len(posibles))
	for i, x := range posibles {
		e := ui.NuevoElementoMenu(g.t("summary.calc."+x), iconos.Ninguno, func() { a.alCalculo(c.ID, x) })
		e.Marcada = x == elegido
		elementos[i] = e
	}
	g.mostrarMenu(col, rotulo, elementos)
}
