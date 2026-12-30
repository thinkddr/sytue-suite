// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/bases/copiatabla"
)

// El rango de celdas de la rejilla: marcarlo con Mayús (flechas o clic), copiarlo, vaciarlo
// y rellenarlo hacia abajo. Las cuentas, en rango.go.

// rango es lo marcado: desde el ancla hasta la celda con el foco, o solo esta.
func (g *rejilla) rango() rango {
	if g.ancla == nil {
		return rangoEntre(g.foco, g.foco)
	}
	return rangoEntre(*g.ancla, g.foco)
}

// mover lleva el foco a una celda. Con `extender`, lo que quede entre la de partida y ella
// queda marcado; sin él, se deja de marcar.
func (g *rejilla) mover(c celda, extender bool) {
	antes := g.rango().celdas()
	switch {
	case !extender:
		g.ancla = nil
	case g.ancla == nil:
		desde := g.foco
		g.ancla = &desde
	}
	g.enfocar(c)
	if g.AlRango != nil && g.rango().celdas() != antes {
		g.AlRango()
	}
}

// escribirRango rellena hacia abajo o vacía lo marcado.
func (g *rejilla) escribirRango(plan func([]api.BasesField, []api.BasesRecord, rango) []cambioDeFila) {
	if !g.PuedeEditar || g.AlEscribir == nil {
		return
	}
	if cambios := plan(g.Campos, g.Registros, g.rango()); len(cambios) > 0 {
		g.AlEscribir(cambios)
	}
}

// textoMarcado es lo que se copia: el rango marcado, o la celda con el foco.
func (g *rejilla) textoMarcado() string { return textoDeRango(g.rango(), g.textoParaCopiar) }

// textoParaCopiar es el texto de una celda como se escribiría en ella al pegarlo.
func (g *rejilla) textoParaCopiar(c celda) string {
	if c.fila >= len(g.Registros) || c.col >= len(g.Campos) {
		return ""
	}
	r, campo := g.Registros[c.fila], g.Campos[c.col]
	switch campo.Kind {
	case api.BasesKindLink:
		return strings.Join(nombresDeEnlace(r, campo, g.Etiquetas), ", ")
	case api.BasesKindAttachment:
		return strings.Join(nombresDeAdjuntos(r, campo), ", ")
	case api.BasesKindMultiselect:
		return strings.Join(copiatabla.Cadenas(r.Data[campo.ID]), ", ")
	}
	return textoDeValor(r.Data[campo.ID])
}

// enlaceEn es el registro enlazado cuyo nombre se pulsa en una celda de enlace.
func (g *rejilla) enlaceEn(p fyne.Position, c celda) (campo api.BasesField, id string, ok bool) {
	campo = g.Campos[c.col]
	if campo.Kind != api.BasesKindLink || g.AlAbrirEnlazado == nil {
		return campo, "", false
	}
	ids := g.Registros[c.fila].Links[campo.ID]
	for i, x := range g.r.chips[c] {
		pos, tam := x.Position(), x.Size()
		if x.Visible() && i < len(ids) && p.X >= pos.X && p.X < pos.X+tam.Width && p.Y >= pos.Y && p.Y < pos.Y+tam.Height {
			return campo, ids[i], true
		}
	}
	return campo, "", false
}
