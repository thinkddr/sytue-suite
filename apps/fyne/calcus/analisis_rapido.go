// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Análisis rápido (`sheets/analisisRapido.ts`)
//
// Lo que más se hace con unos datos elegidos —una regla de color, un gráfico, los totales,
// una tabla, los minigráficos— en un solo cuadro (`cuadro_analisis.go`) y sin decir otra vez
// el rango. Las reglas, los gráficos y las tablas son los comandos de siempre; aquí está lo
// que no tenía comando: los totales de todas las filas o columnas de una vez y un
// minigráfico por fila. El PLAN es el de la web, con sus mismos vectores
// (`packages/office/test/vectores/calcus-herramientas.json`).

// CmdAnalisisRapido es `quickanalysis`: con un ordenAnalisis lo hace; sin valor, el cuadro.
const CmdAnalisisRapido editor.Comando = "quickanalysis"

// TotalesRapidos son los del cuadro, en el orden de Excel: PCT es el % del total y RUNNING,
// el acumulado.
var TotalesRapidos = []string{"SUM", "AVERAGE", "COUNT", "PCT", "RUNNING"}

// ordenAnalisis es `OrdenAnalisis`: unos totales, los minigráficos o quitar las reglas.
type ordenAnalisis struct {
	Total  string `json:"total,omitempty"`
	Lado   string `json:"side,omitempty"` // "below" o "right"
	Mini   string `json:"spark,omitempty"`
	Limpia bool   `json:"clear,omitempty"`
}

// saneaAnalisis es `saneaAnalisis`: false si la orden no se entiende.
func saneaAnalisis(texto string) (ordenAnalisis, bool) {
	var o ordenAnalisis
	switch {
	case json.Unmarshal([]byte(texto), &o) != nil:
	case o.Limpia:
		return ordenAnalisis{Limpia: true}, true
	case slices.Contains([]string{"line", "column", "winloss"}, o.Mini):
		return ordenAnalisis{Mini: o.Mini}, true
	case slices.Contains(TotalesRapidos, o.Total) && (o.Lado == "below" || o.Lado == "right"):
		return ordenAnalisis{Total: o.Total, Lado: o.Lado}, true
	}
	return ordenAnalisis{}, false
}

// lectorHoja es lo que el plan necesita saber de la hoja.
type lectorHoja struct{ esNumero, vacia func(c, f int) bool }

// alguna dice si alguna celda del rectángulo cumple.
func alguna(rc formula.Rect, si func(c, f int) bool) bool {
	for f := rc.R1; f <= rc.R2; f++ {
		for c := rc.C1; c <= rc.C2; c++ {
			if si(c, f) {
				return true
			}
		}
	}
	return false
}

func unaFila(rc formula.Rect, f int) formula.Rect {
	return formula.Rect{C1: rc.C1, R1: f, C2: rc.C2, R2: f}
}

func unaColumna(rc formula.Rect, c int) formula.Rect {
	return formula.Rect{C1: c, R1: rc.R1, C2: c, R2: rc.R2}
}

// cuerpoDeNumeros es dónde están los números de lo elegido: sin la fila de encabezados ni las
// columnas de rótulos de delante, y sin lo vacío del final (que es donde irán los totales de
// quien lo eligió a propósito). false si no hay ninguno.
func cuerpoDeNumeros(rc formula.Rect, h lectorHoja) (formula.Rect, bool) {
	llena := func(c, f int) bool { return !h.vacia(c, f) }
	for rc.R2 >= rc.R1 && !alguna(unaFila(rc, rc.R2), llena) {
		rc.R2--
	}
	for rc.C2 >= rc.C1 && !alguna(unaColumna(rc, rc.C2), llena) {
		rc.C2--
	}
	for rc.R1 <= rc.R2 && !alguna(unaFila(rc, rc.R1), h.esNumero) {
		rc.R1++
	}
	for rc.C1 <= rc.C2 && !alguna(unaColumna(rc, rc.C1), h.esNumero) {
		rc.C1++
	}
	return rc, rc.R1 <= rc.R2 && rc.C1 <= rc.C2
}

// formulaEn es una fórmula del plan y su celda.
type formulaEn struct {
	celda   Celda
	formula string
}

// planTotales es lo que se va a escribir: las fórmulas y, si hay fila o columna de rótulos,
// dónde cabe el nombre del total.
type planTotales struct {
	formulas []formulaEn
	rotulo   *Celda
}

// Por qué no se puede: no hay números, no cabe en la hoja o ya hay algo ahí.
const (
	falloVacio   = "empty"
	falloSitio   = "room"
	falloOcupado = "busy"
)

// refAbs es «$B$2».
func refAbs(c, f int) string { return "$" + formula.NumToCol(c) + "$" + strconv.Itoa(f+1) }

// planDeTotales es `planDeTotales`: un total por columna debajo, o por fila a la derecha,
// solo donde hay algún número. No escribe encima de nada. `fallo` va vacío si se puede.
func planDeTotales(sel formula.Rect, total string, abajo bool, h lectorHoja, cols, filas int) (plan planTotales, fallo string) {
	b, ok := cuerpoDeNumeros(sel, h)
	if !ok {
		return plan, falloVacio
	}
	if abajo && b.R2+1 >= filas || !abajo && b.C2+1 >= cols {
		return plan, falloSitio
	}
	desde, hasta := b.R1, b.R2
	if abajo {
		desde, hasta = b.C1, b.C2
	}
	for i := desde; i <= hasta; i++ {
		r, en := unaFila(b, i), Celda{C: b.C2 + 1, F: i}
		if abajo {
			r, en = unaColumna(b, i), Celda{C: i, F: b.R2 + 1}
		}
		if !alguna(r, h.esNumero) {
			continue
		}
		if !h.vacia(en.C, en.F) {
			return planTotales{}, falloOcupado
		}
		plan.formulas = append(plan.formulas, formulaEn{en, formulaDeTotal(total, r, b)})
	}
	rotulo, hay := Celda{C: b.C2 + 1, F: b.R1 - 1}, b.R1 > sel.R1
	if abajo {
		rotulo, hay = Celda{C: b.C1 - 1, F: b.R2 + 1}, b.C1 > sel.C1
	}
	if hay && h.vacia(rotulo.C, rotulo.F) {
		plan.rotulo = &rotulo
	}
	return plan, ""
}

// formulaDeTotal es la de la fila o la columna `r` de los números `todo`.
func formulaDeTotal(total string, r, todo formula.Rect) string {
	switch total {
	case "PCT":
		return formulaDeAutosuma("SUM", r.C1, r.R1, r.C2, r.R2) +
			"/SUM(" + refAbs(todo.C1, todo.R1) + ":" + refAbs(todo.C2, todo.R2) + ")"
	case "RUNNING":
		return "=SUM(" + refAbs(todo.C1, todo.R1) + ":" + Ref(r.C2, r.R2) + ")"
	}
	return formulaDeAutosuma(total, r.C1, r.R1, r.C2, r.R2)
}

// planDeMinigraficos es `planDeMinigraficos`: uno por fila con números, en la columna de la
// derecha; la celda y su rango.
func planDeMinigraficos(sel formula.Rect, h lectorHoja, cols int) (plan [][2]string, fallo string) {
	b, ok := cuerpoDeNumeros(sel, h)
	if !ok {
		return nil, falloVacio
	}
	c := b.C2 + 1
	if c >= cols {
		return nil, falloSitio
	}
	for f := b.R1; f <= b.R2; f++ {
		if !alguna(unaFila(b, f), h.esNumero) {
			continue
		}
		if !h.vacia(c, f) {
			return nil, falloOcupado
		}
		plan = append(plan, [2]string{Ref(c, f), Ref(b.C1, f) + ":" + Ref(b.C2, f)})
	}
	return plan, ""
}

// campoDeDinamica es `campoDeDinamica`: el que suma una tabla dinámica propuesta (el de sus
// filas es siempre el primero). false si no hay encabezados o falta una de las dos columnas.
func campoDeDinamica(sel formula.Rect, h lectorHoja) (valor int, ok bool) {
	b, hay := cuerpoDeNumeros(sel, h)
	if !hay || b.R1 == sel.R1 || b.C1 == sel.C1 ||
		alguna(formula.Rect{C1: sel.C1, R1: sel.R1, C2: b.C2, R2: sel.R1}, h.vacia) {
		return 0, false
	}
	return b.C1 - sel.C1, true
}

// lector es el de la hoja activa.
func (l *Libro) lector() lectorHoja {
	return lectorHoja{
		esNumero: func(c, f int) bool { _, ok := l.Valor(c, f).(float64); return ok },
		vacia:    func(c, f int) bool { return l.HTML(c, f) == "" },
	}
}

// reglasDentro son las reglas de formato condicional que son solo de esas celdas, y las demás.
func (l *Libro) reglasDentro(rc formula.Rect) (suyas, otras []ReglaCond) {
	for _, r := range l.h().condiciones {
		x, ok := formula.ParseRangeRef(r.Rango)
		if ok && x.C1 >= rc.C1 && x.C2 <= rc.C2 && x.R1 >= rc.R1 && x.R2 <= rc.R2 {
			suyas = append(suyas, r)
		} else {
			otras = append(otras, r)
		}
	}
	return suyas, otras
}

// Analizar hace la orden sobre `rc` en UN paso de deshacer; `rotulo` es el nombre del total,
// que se escribe a su lado. Devuelve por qué no se puede, o "".
func (l *Libro) Analizar(rc formula.Rect, o ordenAnalisis, rotulo string) string {
	switch {
	case o.Limpia:
		if suyas, otras := l.reglasDentro(rc); len(suyas) > 0 {
			l.cambiarCondiciones(otras)
		}
		return ""
	case o.Mini != "":
		plan, fallo := planDeMinigraficos(rc, l.lector(), MaxColumnas)
		for i, x := range plan {
			if l.AnadirMinigrafico(minigraficoCrudo{Cell: x[0], Range: x[1], Type: o.Mini}) && i > 0 {
				l.unirPaso()
			}
		}
		return fallo
	}
	abajo := o.Lado == "below"
	plan, fallo := planDeTotales(rc, o.Total, abajo, l.lector(), MaxColumnas, MaxFilas)
	if fallo != "" {
		return fallo
	}
	b := nuevoBorrador()
	for _, x := range plan.formulas {
		k, lado := x.celda, Celda{C: x.celda.C - 1, F: x.celda.F}
		if abajo {
			lado = Celda{C: k.C, F: k.F - 1}
		}
		b.celdas[k] = conTexto(l.HTML(k.C, k.F), x.formula)
		// El total de unos importes se lee como importe: el formato de la celda de al lado.
		if suyo := l.formatoDe(lado); o.Total == "PCT" {
			dos := 2
			b.formatos[k] = &FormatoNum{ID: "percent", Decimales: &dos}
		} else if o.Total != "COUNT" && suyo != nil && l.formatoDe(k) == nil {
			b.formatos[k] = suyo
		}
	}
	if k := plan.rotulo; k != nil {
		b.celdas[*k] = conTexto(l.HTML(k.C, k.F), rotulo)
	}
	l.aplicar(b)
	return ""
}
