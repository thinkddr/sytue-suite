// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// # Los grupos hechos a mano de una tabla dinámica, hacia Excel y Calc y de vuelta
//
// En Excel son otro campo de la caché, como las demás agrupaciones (sheet_dinamica_grupos.go), pero
// con un `<discretePr>`: a qué elemento de `groupItems` va cada uno de los del campo del origen. Los
// que no están en ningún grupo tienen el suyo, con su mismo valor. El campo del origen cita al nuevo
// con `par`. En OpenDocument, el nuevo dice qué miembros lleva cada `table:data-pilot-group`.
//
// ponytail: un campo tiene en Excel una sola clase de agrupación, y aquí un solo juego de grupos a
// mano. El que se agrupe a la vez por fechas o intervalos sale con esos, y de dos juegos distintos
// sale el primero. En la extensión de Sytue viaja todo.

const nivelAMano = "mano"

// base es la de un «mostrar como» contra ese campo.
func (f pivotFieldSpec) base() pivotBase {
	return pivotBase{Field: f.Field, Date: f.Date, Group: len(f.Groups) > 0}
}

// mismoUso dice si los dos son el mismo campo con la misma clase de agrupación.
func (f pivotFieldSpec) mismoUso(x pivotFieldSpec) bool { return f.base() == x.base() }

// porTramos dice si el campo agrupa fechas o números: sus grupos no salen de los valores.
func (c campoXlsx) porTramos() bool { return c.nivel != "" && c.nivel != nivelAMano }

// agruparAMano saca de los usos de un campo los que llevan grupos hechos a mano, que pasan a citar un
// campo nuevo, y devuelve los demás. El que no se puede decir se queda sin campo (−1).
func agruparAMano(campos []campoXlsx, refs []*pivotFieldSpec, items []pivotItem) ([]campoXlsx, []*pivotFieldSpec) {
	var mano, otros []*pivotFieldSpec
	porTramos := false
	for _, r := range refs {
		if len(r.Groups) > 0 {
			mano = append(mano, r)
			continue
		}
		otros = append(otros, r)
		porTramos = porTramos || r.Bin != nil || nivelXlsx(r.Date) > 0
	}
	if len(mano) == 0 {
		return campos, refs
	}
	f, nuevo := mano[0].Field, len(campos)
	for _, r := range mano {
		if porTramos || !reflect.DeepEqual(r.Groups, mano[0].Groups) {
			r.Field = -1
		} else {
			r.Field = nuevo
		}
	}
	if porTramos {
		return campos, otros
	}
	c := campoXlsx{nombre: nombreLibre(campos[f].nombre+"2", campos), base: f, nivel: nivelAMano}
	c.juntar(campos[f].claves, items, mano[0].Groups)
	campos[f].par = nuevo
	return append(campos, c), otros
}

// juntar reparte los elementos del campo del origen en esos grupos.
func (c *campoXlsx) juntar(claves []string, items []pivotItem, grupos []analisis.GrupoDinamica) {
	de := make([]int, len(claves))
	sueltos, sitio := map[string]bool{}, map[string]int{}
	for i, k := range claves {
		de[i] = slices.IndexFunc(grupos, func(g analisis.GrupoDinamica) bool { return slices.Contains(g.Items, k) })
		if de[i] < 0 {
			sueltos[strings.ToUpper(k)] = true
		}
	}
	for i, k := range claves {
		it, clave := items[i], k
		if de[i] >= 0 {
			clave = "g:" + grupos[de[i]].Name
		}
		n, ya := sitio[clave]
		if !ya {
			n = len(c.claves)
			sitio[clave] = n
			if de[i] >= 0 { // Excel no distinguiría un grupo de un elemento que se llame igual
				it = pivotItem{text: unico(grupos[de[i]].Name, sueltos, " ")}
				k = it.text
			}
			c.claves, c.rotulos, c.items = append(c.claves, clave), append(c.rotulos, k), append(c.items, it)
			c.miembros = append(c.miembros, nil)
		}
		c.deGrupo = append(c.deGrupo, n)
		if de[i] >= 0 {
			c.miembros[n] = append(c.miembros[n], claves[i])
		}
	}
}

// ---- OOXML ----

// aManoXlsx es el `<fieldGroup>` de un campo con grupos hechos a mano.
func (c campoXlsx) aManoXlsx(fechas bool) string {
	var b strings.Builder
	b.WriteString(`<fieldGroup base="` + strconv.Itoa(c.base) + `"><discretePr count="` + strconv.Itoa(len(c.deGrupo)) + `">`)
	for _, n := range c.deGrupo {
		b.WriteString(`<x v="` + strconv.Itoa(n) + `"/>`)
	}
	b.WriteString(`</discretePr><groupItems count="` + strconv.Itoa(len(c.items)) + `">`)
	for _, it := range c.items {
		b.WriteString(it.xlsx(fechas))
	}
	b.WriteString(`</groupItems></fieldGroup>`)
	return b.String()
}

// renombrar pone a los elementos de los campos agrupados a mano el nombre que les dio la persona, que
// Excel guarda en la tabla.
func (c xlsxCacheXML) renombrar(t xlsxPivotXML) {
	for f, x := range c.Fields {
		if f >= len(t.PivotFields) || len(x.Group.Discretos) == 0 {
			continue
		}
		for _, it := range t.PivotFields[f].Items {
			if it.N != "" && it.T == "" && it.X >= 0 && it.X < len(x.Group.Lista.Items) {
				x.Group.Lista.Items[it.X].V = it.N
			}
		}
	}
}

// maxGruposDeGrupos es cuántas veces se puede agrupar lo ya agrupado; Excel no pone tope, y un
// fichero mal hecho podría citarse a sí mismo.
const maxGruposDeGrupos = 32

// repartoAMano es, en un campo agrupado a mano, el del origen y a qué grupo va cada uno de sus
// elementos. Un grupo de grupos se resuelve hasta los elementos.
func (c xlsxCacheXML) repartoAMano(f, hondo int) (origen int, de []int, ok bool) {
	x := c.Fields[f].Group
	if x.Base == nil || *x.Base < 0 || *x.Base >= len(c.Fields) || hondo > maxGruposDeGrupos {
		return 0, nil, false
	}
	for _, d := range x.Discretos {
		de = append(de, d.V)
	}
	switch b := c.Fields[*x.Base].Group; {
	case b.Range != nil:
		return 0, nil, false // meses juntos en temporadas: aquí no se agrupa lo agrupado por tramos
	case len(b.Discretos) == 0:
		return *x.Base, de, true
	}
	origen, antes, ok := c.repartoAMano(*x.Base, hondo+1)
	for i, n := range antes {
		if antes[i] = -1; n >= 0 && n < len(de) {
			antes[i] = de[n]
		}
	}
	return origen, antes, ok
}

// campoAMano es el uso de un campo agrupado a mano. Un «grupo» de un solo elemento con su mismo
// nombre es el elemento suelto.
func (c xlsxCacheXML) campoAMano(f int, ocultos []int) (pivotFieldSpec, bool) {
	raiz, de, ok := c.repartoAMano(f, 0)
	if !ok || c.delOrigen(raiz) < 0 {
		return pivotFieldSpec{}, false
	}
	out := pivotFieldSpec{Field: c.delOrigen(raiz)}
	items, grupos := c.Fields[raiz].Shared.Items, c.Fields[f].Group.Lista.Items
	miembros := make([][]string, len(grupos))
	for i, n := range de {
		if i < len(items) && n >= 0 && n < len(grupos) {
			miembros[n] = append(miembros[n], items[i].clave())
		}
	}
	for n, m := range miembros {
		clave := grupos[n].clave()
		if len(m) > 1 || len(m) == 1 && m[0] != clave {
			nombre := strings.TrimSpace(grupos[n].V)
			out.Groups = append(out.Groups, analisis.GrupoDinamica{Name: nombre, Items: m})
			clave = "g:" + nombre
		}
		if slices.Contains(ocultos, n) {
			out.Hidden = append(out.Hidden, clave)
		}
	}
	return out, true
}

// ---- ODF ----

// aManoOds son los `<table:data-pilot-group>` de un campo con grupos hechos a mano.
func (c campoXlsx) aManoOds() string {
	var b strings.Builder
	for n, m := range c.miembros {
		if len(m) == 0 {
			continue
		}
		b.WriteString(`<table:data-pilot-group table:name="` + xmlEscape(c.rotulos[n]) + `">`)
		for _, k := range m {
			b.WriteString(`<table:data-pilot-group-member table:name="` + xmlEscape(k) + `"/>`)
		}
		b.WriteString(`</table:data-pilot-group>`)
	}
	return b.String()
}
