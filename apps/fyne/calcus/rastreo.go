// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Rastrear precedentes y dependientes (`sheets/rastreo.ts`)
//
// De qué celdas sale una fórmula y qué fórmulas usan una celda, un solo nivel. Puro: la
// rejilla pinta los marcos y las flechas. Lo que cae en otra hoja solo se cuenta.

// rastro es lo rastreado de una celda: lo de esta hoja y cuánto hay en otras.
type rastro struct {
	dependientes bool // si no, son sus precedentes
	de           Celda
	aqui         []formula.Rect
	fuera        int
}

// limiteRastro son las flechas que caben antes de que tapen la hoja.
const limiteRastro = 200

// libroIrA es `LibroIrA`: el libro como lo pide «Ir a».
type libroIrA struct {
	hojas   []string
	activa  int
	nombres []Nombre
}

type rangoDeHoja struct {
	hoja int // -1 = otro libro
	rect formula.Rect
}

// rangosDeFormula son los rangos que lee una fórmula de la hoja `l.activa`, con la hoja de
// cada uno. Incluye los nombres definidos, que ExtractRefs no resuelve.
func rangosDeFormula(f string, l libroIrA, tablas formula.ResolutorEstructurada) []rangoDeHoja {
	var out []rangoDeHoja
	poner := func(hoja int, r formula.Rect) {
		r.C2, r.R2 = min(r.C2, MaxColumnas-1), min(r.R2, MaxFilas-1)
		if x := (rangoDeHoja{hoja, r}); !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	refs := formula.ExtractRefsCon(f, tablas)
	for _, r := range refs {
		switch {
		case r.Hoja == "":
			poner(l.activa, r.Rect)
		case formula.EsDeOtroLibro(r.Hoja):
			poner(-1, r.Rect)
		default:
			if h := indiceHoja(l.hojas, r.Hoja); h >= 0 {
				poner(h, r.Rect)
			}
		}
	}
	if len(l.nombres) == 0 {
		return out
	}
	toks := formula.TokenizeFx(f)
	es := func(i int, t formula.TipoFx) bool { return i >= 0 && i < len(toks) && toks[i].T == t }
	for i, tk := range toks {
		if tk.T != formula.FxWord || es(i+1, formula.FxLParen) || es(i+1, formula.FxBang) ||
			slices.ContainsFunc(refs, func(r formula.Referencia) bool { return tk.Inicio >= r.Inicio && tk.Fin <= r.Fin }) {
			continue
		}
		desde := tk.Inicio
		if es(i-1, formula.FxBang) && i >= 2 {
			desde = toks[i-2].Inicio
		}
		if d, codigo := irA(f[desde:tk.Fin], l.hojas, l.activa, l.nombres); codigo == "" {
			poner(d.Hoja, formula.Rect{C1: d.C1, R1: d.R1, C2: d.C2, R2: d.R2})
		}
	}
	return out
}

// precedentes es de qué celdas sale la fórmula de `de`.
func precedentes(f string, de Celda, l libroIrA, tablas formula.ResolutorEstructurada) rastro {
	r := rastro{de: de}
	for _, x := range rangosDeFormula(f, l, tablas) {
		if x.hoja == l.activa {
			r.aqui = append(r.aqui, x.rect)
		} else {
			r.fuera++
		}
	}
	return r
}

// dependientes es qué fórmulas del libro usan la celda `de` de la hoja activa. `oculta` dice
// las que la protección esconde: enseñar que dependen de esta sería enseñar parte de ellas.
func dependientes(hojas []map[Celda]string, de Celda, l libroIrA, oculta func(hoja int, k Celda) bool,
	tablas func(hoja int, k Celda) formula.ResolutorEstructurada,
) rastro {
	out := rastro{dependientes: true, de: de}
	for i, celdas := range hojas {
		enHoja := l
		enHoja.activa = i
		for k, html := range celdas {
			// El «=» se busca antes de analizar nada: casi todas las celdas son datos.
			if !strings.Contains(html, "=") || !esFormula(html) || oculta(i, k) {
				continue
			}
			var resolver formula.ResolutorEstructurada
			if tablas != nil {
				resolver = tablas(i, k)
			}
			lee := slices.ContainsFunc(rangosDeFormula(textoPlano(html), enHoja, resolver), func(x rangoDeHoja) bool {
				return x.hoja == l.activa && de.C >= x.rect.C1 && de.C <= x.rect.C2 && de.F >= x.rect.R1 && de.F <= x.rect.R2
			})
			switch {
			case !lee:
			case i == l.activa:
				out.aqui = append(out.aqui, formula.Rect{C1: k.C, R1: k.F, C2: k.C, R2: k.F})
			default:
				out.fuera++
			}
		}
	}
	slices.SortFunc(out.aqui, func(a, b formula.Rect) int {
		return compararCeldas(Celda{C: a.C1, F: a.R1}, Celda{C: b.C1, F: b.R1})
	})
	out.aqui = out.aqui[:min(len(out.aqui), limiteRastro)]
	return out
}
