// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Ir a especial (`sheets/especial.ts`)
//
// Las celdas vacías, con fórmula, con error, con un dato escrito a mano, con comentarios, formato
// condicional o validación, las que no la cumplen, las que se apartan de las de su fila o su
// columna, las fórmulas distintas de sus vecinas y la última celda. La selección de la rejilla es un único
// rectángulo, así que no se eligen todas a la vez: se recorren una a una, como en «Buscar».

// ClasesEspecial son las de CLASES_ESPECIAL, en su orden.
var ClasesEspecial = []string{
	"blank", "formula", "error", "constant", "note", "cond", "validation", "invalid", "rowdiff", "coldiff", "inconsistent", especialUltima,
}

// especialUltima es «Última celda», que no es de las que se recorren.
const especialUltima = "last"

// ultimaCelda es la última fila y la última columna que se ven con algo escrito, un formato o una
// combinada, aunque en su cruce no haya nada. En una hoja en blanco, A1.
func (h *hojaLibro) ultimaCelda(colOculta, filaOculta func(int) bool) Celda {
	var u Celda
	hasta := func(c, f int) { u.C, u.F = max(u.C, c), max(u.F, f) }
	for k, html := range h.celdas {
		if html != "" {
			hasta(k.C, k.F)
		}
	}
	for k := range h.formatos {
		hasta(k.C, k.F)
	}
	for k := range h.estilos {
		hasta(k.C, k.F)
	}
	for _, x := range h.fusiones {
		if r, ok := formula.ParseRangeRef(x); ok {
			hasta(r.C2, r.R2)
		}
	}
	for u.C > 0 && colOculta(u.C) {
		u.C--
	}
	for u.F > 0 && filaOculta(u.F) {
		u.F--
	}
	return u
}

// limiteEspecial son las que se recorren como mucho: a partir de ahí ya no se van mirando
// una a una.
const limiteEspecial = 1000

// miradaEspecial es lo que hay que preguntarle a la hoja (`MiradaEspecial`).
type miradaEspecial struct {
	esError func(c, f int) bool
	// saltar son las que no se ven, y las de fórmula oculta: que ahí hay una fórmula es justo lo
	// que la protección esconde.
	saltar func(c, f int) bool
	// zonas son las celdas con comentario y los rangos del formato condicional o la validación.
	zonas []formula.Rect
	// noValida dice si un dato no cumple su validación.
	noValida func(c, f int) bool
	// activa es la celda con la que se comparan las demás de su fila o de su columna.
	activa Celda
}

// celdasEspeciales son las celdas de esa clase dentro del rango, por filas.
func celdasEspeciales(celdas map[Celda]string, rc formula.Rect, clase string, mira miradaEspecial) []Celda {
	if vale := mira.porSitio(celdas, rc, clase); vale != nil {
		return recorrerRango(rc, func(k Celda) bool { return vale(k) && !mira.saltar(k.C, k.F) })
	}
	out := []Celda{}
	esError, saltar := mira.esError, mira.saltar
	for k, html := range celdas {
		if k.C < rc.C1 || k.C > rc.C2 || k.F < rc.R1 || k.F > rc.R2 || textoPlano(html) == "" || saltar(k.C, k.F) {
			continue
		}
		vale := false
		switch clase {
		case "formula":
			vale = esFormula(html)
		case "constant":
			vale = !esFormula(html)
		case "error":
			vale = esError(k.C, k.F)
		case "invalid":
			vale = mira.noValida(k.C, k.F)
		case "inconsistent":
			vale = esFormula(html) && incoherente(celdas, k)
		}
		if vale {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, compararCeldas)
	return out[:min(len(out), limiteEspecial)]
}

// porSitio es la condición de las clases que también valen para una celda vacía; nil en las demás.
func (m miradaEspecial) porSitio(celdas map[Celda]string, rc formula.Rect, clase string) func(Celda) bool {
	switch clase {
	case "blank":
		return func(k Celda) bool { return textoPlano(celdas[k]) == "" }
	case "note", "cond", "validation":
		return func(k Celda) bool {
			return slices.ContainsFunc(m.zonas, func(z formula.Rect) bool { return cubre(z, k) })
		}
	case "rowdiff":
		c0 := rc.C1
		if m.activa.C >= rc.C1 && m.activa.C <= rc.C2 {
			c0 = m.activa.C
		}
		return func(k Celda) bool { return !igualQue(celdas, Celda{C: c0, F: k.F}, k) }
	case "coldiff":
		f0 := rc.R1
		if m.activa.F >= rc.R1 && m.activa.F <= rc.R2 {
			f0 = m.activa.F
		}
		return func(k Celda) bool { return !igualQue(celdas, Celda{C: k.C, F: f0}, k) }
	}
	return nil
}

func cubre(z formula.Rect, k Celda) bool {
	return k.C >= z.C1 && k.C <= z.C2 && k.F >= z.R1 && k.F <= z.R2
}

func recorrerRango(rc formula.Rect, vale func(Celda) bool) []Celda {
	out := []Celda{}
	for f := rc.R1; f <= rc.R2; f++ {
		for c := rc.C1; c <= rc.C2; c++ {
			if k := (Celda{C: c, F: f}); vale(k) {
				if out = append(out, k); len(out) >= limiteEspecial {
					return out
				}
			}
		}
	}
	return out
}

// igualQue: ¿dice lo mismo la celda `b` que la `a`? Dos fórmulas, si una es la otra copiada allí.
func igualQue(celdas map[Celda]string, a, b Celda) bool {
	x, y := textoPlano(celdas[a]), textoPlano(celdas[b])
	if strings.HasPrefix(x, "=") {
		x = formula.ShiftRefs(x, b.C-a.C, b.F-a.F)
	}
	return x == y
}

// incoherente es una fórmula entre dos iguales entre sí (a los lados, o encima y debajo) que no es
// como ellas ni como ninguna otra de al lado.
func incoherente(celdas map[Celda]string, k Celda) bool {
	como := func(a, b Celda) bool { return esFormula(celdas[a]) && igualQue(celdas, a, b) }
	entre := false
	for _, d := range []Celda{{C: 1}, {F: 1}} {
		a, b := Celda{C: k.C - d.C, F: k.F - d.F}, Celda{C: k.C + d.C, F: k.F + d.F}
		if como(a, k) || como(b, k) {
			return false
		}
		entre = entre || como(a, b)
	}
	return entre
}

// compararCeldas las ordena por filas.
func compararCeldas(a, b Celda) int { return cmp.Or(a.F-b.F, a.C-b.C) }

// vecinaEspecial es la siguiente (dir 1) o la anterior (-1) a la celda `desde`, dando la
// vuelta; -1 si no hay ninguna.
func vecinaEspecial(celdas []Celda, desde Celda, dir int) int {
	if len(celdas) == 0 {
		return -1
	}
	if dir > 0 {
		return max(0, slices.IndexFunc(celdas, func(x Celda) bool { return compararCeldas(x, desde) > 0 }))
	}
	for i := len(celdas) - 1; i >= 0; i-- {
		if compararCeldas(celdas[i], desde) < 0 {
			return i
		}
	}
	return len(celdas) - 1
}
