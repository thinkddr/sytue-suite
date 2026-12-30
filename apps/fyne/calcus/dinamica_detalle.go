// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los REGISTROS que resume una casilla de una tabla dinámica (`pivotdetail`, el doble clic de
// Excel), en una hoja nueva y como una tabla. Es `pivotDetailSheet` (`sheets/pivot-hoja.ts`).

// hojaDetalle es la hoja con los registros de esa celda, sin nombre: una copia de sus valores
// con su formato. false si ahí no hay un valor de una tabla dinámica.
func (l *Libro) hojaDetalle(k Celda, t func(string, i18n.Vars) string) (hojaLibro, bool) {
	for _, d := range l.Dinamicas() {
		rr, ok := formula.ParseRangeRef(d.Range)
		if !ok || k.C < rr.C1 || k.C > rr.C2 || k.F < rr.R1 || k.F > rr.R2 {
			continue
		}
		rejilla, formatoCampo, ok := l.origenDinamica(d)
		if !ok || len(rejilla) == 0 {
			return hojaLibro{}, false
		}
		rotulos := rotulosConFormato(t, formatoCampo)
		registros, ok := analisis.DetalleDinamica(rejilla, d.DefDinamica, rotulos, k.F-rr.R1, k.C-rr.C1)
		if !ok {
			return hojaLibro{}, false
		}
		return l.hojaRegistros(d, rejilla, registros, rotulos), true
	}
	return hojaLibro{}, false
}

// hojaRegistros escribe esas filas de la rejilla, con su encabezado, como la tabla de una hoja.
func (l *Libro) hojaRegistros(d analisis.Dinamica, rejilla [][]formula.Value, registros []int, rotulos analisis.RotulosDinamica) hojaLibro {
	h, fuente := nuevaHoja(""), l.hojaOrigen(d)
	origen, _ := formula.ParseRangeRef(d.Source)
	nombres := make([]string, len(rejilla[0]))
	for i, v := range rejilla[0] {
		nombres[i] = rotulos.Show(v, -1)
	}
	for i, n := range nombresCabecera(nombres) {
		h.celdas[Celda{C: i}] = "<b>" + escaparHTML(formula.TextoForzado(n)) + "</b>"
	}
	for i, fila := range registros {
		for j, v := range rejilla[fila] {
			crudo := crudoCasilla(&analisis.CasillaDinamica{V: v})
			if crudo == "" {
				continue
			}
			k := Celda{C: j, F: i + 1}
			h.celdas[k] = escaparHTML(crudo)
			if fm, ok := fuente.formatos[Celda{C: origen.C1 + j, F: origen.R1 + fila}]; ok {
				h.formatos[k] = fm
			}
		}
	}
	c2 := len(nombres) - 1
	h.tablas = []TablaFmt{{Name: l.tablaLibre(), Range: "A1:" + Ref(c2, len(registros))}}
	h.filtro = &Autofiltro{C2: c2}
	return h
}

// verDetalle abre los registros de esa celda en una hoja nueva. false si no resume ninguno; con
// la hoja o el libro protegidos no se crea nada.
func (c *Lienzo) verDetalle(k Celda) bool {
	l := c.Libro
	if c.Rejilla.SoloLectura || l.vetado(CmdDinamicaDetalle) {
		return false
	}
	h, ok := l.hojaDetalle(k, c.t)
	if !ok {
		return false
	}
	if !c.estructura() {
		return true
	}
	h.nombre = l.NombreLibre(func(n int) string { return c.t("pivot.detail.sheet", i18n.Vars{"n": n}) }, 1)
	l.anadirHoja(h)
	c.trasCambiarHoja()
	return true
}

// pedirDetalle es «Mostrar detalles» en la celda activa, que avisa si no resume registros.
func (c *Lienzo) pedirDetalle() {
	if !c.verDetalle(c.Rejilla.sel) && c.AlAviso != nil {
		c.AlAviso(ui.AvisoInfo, c.t("pivot.detail.none", nil), "")
	}
}
