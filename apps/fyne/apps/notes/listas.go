// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
)

// ORDENAR UNA LISTA: de la A a la Z, las tareas hechas al final, o desmarcarlas todas (la
// lista de la compra de cada semana). Cada elemento se mueve con lo que cuelga de él. Espejo
// de `client/listas.ts`, con los mismos casos (`testdata/listas.json`).

// Las acciones, que son también el valor de la orden «ordenarLista» del editor.
const (
	listaAZ        = "az"
	listaHechas    = "hechas"
	listaDesmarcar = "desmarcar"
)

func esDeLista(b Bloque) bool { return b.Tipo == Vineta || b.Tipo == Numerada }

// listaEn son los elementos de la lista (o de las tareas seguidas) del bloque `b`, cada uno
// los bloques [desde, hasta) que se mueven con él. Vacío si no es de una lista.
func (d *Documento) listaEn(b int) (elementos [][2]int, tareas bool) {
	if b < 0 || b >= len(d.Bloques) {
		return nil, false
	}
	yo := d.Bloques[b]
	tareas = yo.Tipo == Tarea
	if !tareas && !esDeLista(yo) {
		return nil, false
	}
	// dentro dice si el bloque es de la misma lista: otro elemento, o algo que cuelga de uno.
	dentro := func(x Bloque) bool {
		if x.Celda != yo.Celda || x.Caja != yo.Caja {
			return false
		}
		if tareas {
			return x.Tipo == Tarea
		}
		return esDeLista(x) && (x.Nivel > yo.Nivel || x.Nivel == yo.Nivel && x.Tipo == yo.Tipo && x.Lista == yo.Lista)
	}
	i := b
	for i > 0 && dentro(d.Bloques[i-1]) {
		i--
	}
	for ; i < len(d.Bloques) && dentro(d.Bloques[i]); i++ {
		if n := len(elementos); n > 0 && !tareas && d.Bloques[i].Nivel > yo.Nivel {
			elementos[n-1][1] = i + 1
			continue
		}
		elementos = append(elementos, [2]int{i, i + 1})
	}
	return elementos, tareas
}

// OrdenarLista aplica una acción a la lista del bloque del cursor y devuelve dónde queda, que
// va con su elemento.
func (d *Documento) OrdenarLista(p Pos, accion string, comparar func(a, b string) int) Pos {
	elementos, _ := d.listaEn(p.B)
	if len(elementos) == 0 {
		return p
	}
	if accion == listaDesmarcar {
		for _, e := range elementos {
			d.Bloques[e[0]].Marcada = false
		}
		return p
	}
	orden := slices.Clone(elementos)
	slices.SortStableFunc(orden, func(a, b [2]int) int {
		x, y := d.Bloques[a[0]], d.Bloques[b[0]]
		if accion == listaHechas {
			return cmp.Compare(btoi(x.Marcada), btoi(y.Marcada))
		}
		tx, ty := unBlanco(x.Texto()), unBlanco(y.Texto())
		if tx == "" || ty == "" {
			return cmp.Compare(btoi(tx == ""), btoi(ty == "")) // lo vacío, al final
		}
		return comparar(tx, ty)
	})
	desde, hasta := elementos[0][0], elementos[len(elementos)-1][1]
	nuevos := make([]Bloque, 0, hasta-desde)
	cursor := p
	for _, e := range orden {
		if p.B >= e[0] && p.B < e[1] {
			cursor.B = desde + len(nuevos) + p.B - e[0]
		}
		nuevos = append(nuevos, d.Bloques[e[0]:e[1]]...)
	}
	copy(d.Bloques[desde:hasta], nuevos)
	return cursor
}
