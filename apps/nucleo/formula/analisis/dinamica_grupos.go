// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Los grupos hechos a mano de una tabla dinámica desde sus rótulos: el puerto de `pivotElements`,
// `agrupar` y `desagrupar` de `sheets/pivot.ts`.

// ElementoDinamica es `PivotElement`: el eje («rows» o «cols»), el sitio del campo en él y la
// clave del elemento.
type ElementoDinamica struct {
	Eje   string `json:"axis"`
	I     int    `json:"i"`
	Clave string `json:"key"`
}

// ElementosDeTabla es `pivotElements`: de qué elemento es el rótulo de cada fila f y columna c de
// la tabla. false donde no hay uno.
func ElementosDeTabla(rejilla [][]formula.Value, def DefDinamica, r RotulosDinamica) func(f, c int) (ElementoDinamica, bool) {
	return montarDinamica(rejilla, def, r).elemento
}

// eje son los campos de «rows» o de «cols».
func (d *DefDinamica) eje(cual string) *[]CampoDinamica {
	if cual == "cols" {
		return &d.Cols
	}
	return &d.Rows
}

// Base es la de un «mostrar como» contra ese campo.
func (c CampoDinamica) Base() BaseDinamica {
	return BaseDinamica{Field: c.Field, Date: c.Date, Group: len(c.Groups) > 0}
}

func (c CampoDinamica) grupo(clave string) int {
	return slices.IndexFunc(c.Groups, func(g GrupoDinamica) bool { return "g:"+g.Name == clave })
}

// conGrupo es el campo con ese grupo más; sus elementos salen de los otros.
func (c CampoDinamica) conGrupo(nombre string, items []string) CampoDinamica {
	out := make([]GrupoDinamica, 0, len(c.Groups)+1)
	for _, g := range c.Groups {
		g.Items = slices.DeleteFunc(slices.Clone(g.Items), func(k string) bool { return slices.Contains(items, k) })
		if len(g.Items) > 0 {
			out = append(out, g)
		}
	}
	out = append(out, GrupoDinamica{Name: nombre, Items: items})
	c.Groups = out
	return c
}

// Agrupar es `agrupar`: la definición con esos elementos juntos en un grupo. El campo de los
// grupos se pone delante del suyo, o se suma al que ya hubiera; si lo elegido son grupos, se
// funden. false si el campo ya se agrupa por fechas o intervalos, o hay menos de dos elementos.
func (d DefDinamica) Agrupar(eje string, i int, claves []string, nombre string) (DefDinamica, bool) {
	l := slices.Clone(*d.eje(eje))
	if i < 0 || i >= len(l) || l[i].Date != "" || l[i].Bin != nil {
		return d, false
	}
	ref := l[i]
	var items, distintas []string
	sumar := func(l *[]string, k string) {
		if !slices.Contains(*l, k) {
			*l = append(*l, k)
		}
	}
	for _, k := range claves {
		sumar(&distintas, k)
		if g := ref.grupo(k); g >= 0 {
			for _, x := range ref.Groups[g].Items {
				sumar(&items, x)
			}
		} else {
			sumar(&items, k)
		}
	}
	if len(distintas) < 2 {
		return d, false
	}
	if ya := slices.IndexFunc(l, func(c CampoDinamica) bool { return c.Field == ref.Field && len(c.Groups) > 0 }); ya >= 0 {
		l[ya] = l[ya].conGrupo(nombre, items)
	} else {
		l = slices.Insert(l, i, CampoDinamica{Field: ref.Field}.conGrupo(nombre, items))
	}
	*d.eje(eje) = l
	return d, true
}

// Desagrupar es `desagrupar`: la definición sin ese grupo. Al irse el último, o si el campo se
// agrupaba por fechas o intervalos, vuelve a sus elementos y queda una vez en el eje.
func (d DefDinamica) Desagrupar(e ElementoDinamica) (DefDinamica, bool) {
	l := slices.Clone(*d.eje(e.Eje))
	if e.I < 0 || e.I >= len(l) {
		return d, false
	}
	ref := l[e.I]
	g := ref.grupo(e.Clave)
	if g < 0 && ref.Date == "" && ref.Bin == nil {
		return d, false
	}
	if len(ref.Groups) > 1 {
		l[e.I].Groups = slices.Delete(slices.Clone(ref.Groups), g, g+1)
		*d.eje(e.Eje) = l
		return d, true
	}
	suelto := func(c CampoDinamica) bool {
		return c.Field == ref.Field && c.Date == "" && c.Bin == nil && len(c.Groups) == 0
	}
	queda := slices.ContainsFunc(l, suelto)
	var out []CampoDinamica
	for i, c := range l {
		sale := c.Field == ref.Field && !suelto(c) && (len(ref.Groups) == 0 || i == e.I)
		if !sale {
			out = append(out, c)
		} else if !queda {
			queda = true
			out = append(out, CampoDinamica{Field: c.Field})
		}
	}
	*d.eje(e.Eje) = out
	return d, true
}
