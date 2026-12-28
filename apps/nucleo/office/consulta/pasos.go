// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package consulta

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
)

// Las clases de paso (`QueryStep.kind`).
const (
	PasoFiltrar      = "filter"
	PasoElegir       = "select"
	PasoQuitar       = "removeColumns"
	PasoRenombrar    = "rename"
	PasoReordenar    = "reorder"
	PasoTipo         = "changeType"
	PasoOrdenar      = "sort"
	PasoAgrupar      = "groupBy"
	PasoAnadir       = "addColumn"
	PasoReemplazar   = "replace"
	PasoDuplicados   = "dedupe"
	PasoMantener     = "keepRows"
	PasoQuitarFilas  = "removeRows"
	PasoDespivotar   = "unpivot"
	PasoPivotar      = "pivot"
	PasoAnexar       = "append"
	PasoCombinar     = "merge"
	combinaSinPareja = "antiLeft"
)

// Clases son todas, en el orden del menú «Añadir paso» de la web.
var Clases = []string{
	PasoFiltrar, PasoElegir, PasoQuitar, PasoRenombrar, PasoReordenar, PasoTipo, PasoOrdenar,
	PasoAgrupar, PasoAnadir, PasoReemplazar, PasoDuplicados, PasoMantener, PasoQuitarFilas,
	PasoDespivotar, PasoPivotar, PasoAnexar, PasoCombinar,
}

// Los valores que admite cada lista cerrada, en el orden en que los ofrece la web.
var (
	Operadores    = []string{"eq", "neq", "contains", "gt", "lt", "between", "empty", "nonempty"}
	Tipos         = []string{"text", "number", "date", "boolean"}
	Funciones     = []string{"sum", "count", "avg", "min", "max", "first"}
	Combinaciones = []string{"inner", "left", "right", "full", combinaSinPareja}
)

// Orden es un nivel del paso de ordenar.
type Orden struct {
	Columna string `json:"column"`
	Dir     string `json:"dir"` // "asc" o "desc"
}

// Agregado es una columna de resultado al agrupar. Columna "" solo vale para contar filas.
type Agregado struct {
	Columna string `json:"column"`
	Funcion string `json:"fn"`
	Como    string `json:"as"`
}

// Par son las dos columnas clave que se emparejan al combinar.
type Par struct {
	Izquierda string `json:"left"`
	Derecha   string `json:"right"`
}

// Paso es un `QueryStep`. La web tiene un tipo por clase; aquí es uno solo con los campos
// de todas, y MarshalJSON escribe solo los de la suya.
type Paso struct {
	Clase string

	Columna  string   // filter, rename, changeType, replace
	Columnas []string // select, removeColumns, reorder, groupBy, dedupe, unpivot

	Op string // filter
	// Valor y Valor2 son del filtro; nil es «sin escribir», que no se guarda.
	Valor, Valor2 *string

	Nombre string // rename: el nuevo; addColumn: el de la columna
	Tipo   string // changeType

	Por       []Orden    // sort
	Agregados []Agregado // groupBy

	Expresion         string // addColumn
	Buscar, Reemplazo string // replace

	Extremo string // keepRows y removeRows: "first" o "last"
	Cuenta  int

	Atributo string // unpivot
	Clave    string // pivot
	// Valores es el nombre de la columna «valor» (unpivot) o la que se agrega (pivot).
	Valores string
	Funcion string // pivot

	De      string // append y merge: el nombre de la otra tabla
	Union   string // merge
	Pares   []Par
	Traer   []string // merge: vacío es todas menos las clave
	Prefijo string
}

// MarshalJSON lo escribe con la forma de la web.
//
//nolint:gocyclo // una rama por clase de paso
func (p Paso) MarshalJSON() ([]byte, error) {
	o := map[string]any{"kind": p.Clase}
	switch p.Clase {
	case PasoFiltrar:
		o["column"], o["op"] = p.Columna, p.Op
		if p.Valor != nil {
			o["value"] = *p.Valor
		}
		if p.Valor2 != nil {
			o["value2"] = *p.Valor2
		}
	case PasoElegir, PasoQuitar, PasoReordenar:
		o["columns"] = noNil(p.Columnas)
	case PasoRenombrar:
		o["column"], o["to"] = p.Columna, p.Nombre
	case PasoTipo:
		o["column"], o["type"] = p.Columna, p.Tipo
	case PasoOrdenar:
		o["by"] = noNil(p.Por)
	case PasoAgrupar:
		o["columns"], o["aggs"] = noNil(p.Columnas), noNil(p.Agregados)
	case PasoAnadir:
		o["name"], o["expr"] = p.Nombre, p.Expresion
	case PasoReemplazar:
		o["column"], o["find"], o["replace"] = p.Columna, p.Buscar, p.Reemplazo
	case PasoDuplicados:
		if len(p.Columnas) > 0 {
			o["columns"] = p.Columnas
		}
	case PasoMantener, PasoQuitarFilas:
		o["end"], o["count"] = p.Extremo, p.Cuenta
	case PasoDespivotar:
		o["columns"], o["attribute"], o["value"] = noNil(p.Columnas), p.Atributo, p.Valores
	case PasoPivotar:
		o["key"], o["value"], o["fn"] = p.Clave, p.Valores, p.Funcion
	case PasoAnexar:
		o["from"] = p.De
	case PasoCombinar:
		o["from"], o["join"], o["on"], o["bring"] = p.De, p.Union, noNil(p.Pares), noNil(p.Traer)
		if p.Prefijo != "" {
			o["prefix"] = p.Prefijo
		}
	}
	return json.Marshal(o)
}

// noNil es la lista, o una vacía: la web escribe `[]`, no null.
func noNil[T any](l []T) []T {
	if l == nil {
		return []T{}
	}
	return l
}

// SanearPasos es `sanitizeTransform`: los pasos que valen; lo mal formado, fuera.
func SanearPasos(crudo json.RawMessage) []Paso {
	lista, _ := listaDe(crudo)
	var out []Paso
	for _, c := range lista {
		if p, ok := sanearPaso(objetoDe(c)); ok {
			out = append(out, p)
		}
	}
	return out
}

// Vale dice si al paso no le falta nada para guardarse; es el mismo filtro con el que se
// leerá después, o se perdería al volver a abrir el documento.
func (p Paso) Vale() bool {
	b, err := json.Marshal(p)
	if err != nil {
		return false
	}
	_, ok := sanearPaso(objetoDe(b))
	return ok
}

// sanearPaso es `sanitizeStep`.
//
//nolint:gocyclo,gocognit // una rama por clase de paso, como en la web
func sanearPaso(o map[string]json.RawMessage) (Paso, bool) {
	clase, _ := textoDe(o["kind"])
	p := Paso{Clase: clase}
	txt := func(k string) string { s, _ := textoDe(o[k]); return s }
	hay := func(k string) bool { _, ok := textoDe(o[k]); return ok }
	switch clase {
	case PasoFiltrar:
		p.Columna, p.Op = txt("column"), txt("op")
		if hay("value") {
			s := txt("value")
			p.Valor = &s
		}
		if hay("value2") {
			s := txt("value2")
			p.Valor2 = &s
		}
		return p, p.Columna != "" && slices.Contains(Operadores, p.Op)
	case PasoElegir, PasoQuitar, PasoReordenar:
		p.Columnas = columnasDe(o["columns"])
		return p, len(p.Columnas) > 0
	case PasoRenombrar:
		p.Columna, p.Nombre = txt("column"), txt("to")
		return p, p.Columna != "" && !blanco(p.Nombre)
	case PasoTipo:
		p.Columna, p.Tipo = txt("column"), txt("type")
		return p, p.Columna != "" && slices.Contains(Tipos, p.Tipo)
	case PasoOrdenar:
		lista, _ := listaDe(o["by"])
		for _, c := range lista {
			k := objetoDe(c)
			col, _ := textoDe(k["column"])
			if dir, _ := textoDe(k["dir"]); col != "" && dir == "desc" {
				p.Por = append(p.Por, Orden{Columna: col, Dir: "desc"})
			} else if col != "" {
				p.Por = append(p.Por, Orden{Columna: col, Dir: "asc"})
			}
		}
		return p, len(p.Por) > 0
	case PasoAgrupar:
		p.Columnas = columnasDe(o["columns"])
		lista, _ := listaDe(o["aggs"])
		for _, c := range lista {
			k := objetoDe(c)
			col, _ := textoDe(k["column"])
			fn, _ := textoDe(k["fn"])
			como, _ := textoDe(k["as"])
			if slices.Contains(Funciones, fn) && !blanco(como) {
				p.Agregados = append(p.Agregados, Agregado{Columna: col, Funcion: fn, Como: como})
			}
		}
		return p, len(p.Columnas) > 0 && len(p.Agregados) > 0
	case PasoAnadir:
		p.Nombre, p.Expresion = txt("name"), txt("expr")
		return p, !blanco(p.Nombre) && hay("expr")
	case PasoReemplazar:
		p.Columna, p.Buscar, p.Reemplazo = txt("column"), txt("find"), txt("replace")
		return p, p.Columna != "" && hay("find") && hay("replace")
	case PasoDuplicados:
		p.Columnas = columnasDe(o["columns"])
		return p, true
	case PasoMantener, PasoQuitarFilas:
		var n *float64
		if len(o["count"]) == 0 || json.Unmarshal(o["count"], &n) != nil || n == nil {
			return p, false
		}
		p.Cuenta = int(min(max(0, math.Trunc(*n)), math.MaxInt32))
		p.Extremo = "first"
		if txt("end") == "last" {
			p.Extremo = "last"
		}
		return p, true
	case PasoDespivotar:
		p.Columnas, p.Atributo, p.Valores = columnasDe(o["columns"]), txt("attribute"), txt("value")
		return p, len(p.Columnas) > 0 && !blanco(p.Atributo) && !blanco(p.Valores)
	case PasoPivotar:
		p.Clave, p.Valores, p.Funcion = txt("key"), txt("value"), txt("fn")
		return p, p.Clave != "" && p.Valores != "" && slices.Contains(Funciones, p.Funcion)
	case PasoAnexar:
		p.De = strings.TrimSpace(txt("from"))
		return p, p.De != ""
	case PasoCombinar:
		p.De, p.Union, p.Prefijo = strings.TrimSpace(txt("from")), txt("join"), txt("prefix")
		p.Traer = columnasDe(o["bring"])
		lista, _ := listaDe(o["on"])
		for _, c := range lista {
			k := objetoDe(c)
			izq, _ := textoDe(k["left"])
			der, _ := textoDe(k["right"])
			if izq != "" && der != "" {
				p.Pares = append(p.Pares, Par{Izquierda: izq, Derecha: der})
			}
		}
		return p, p.De != "" && slices.Contains(Combinaciones, p.Union) && len(p.Pares) > 0
	}
	return Paso{}, false
}

// columnasDe es `asColumnList`: los textos no vacíos de una lista.
func columnasDe(crudo json.RawMessage) []string {
	lista, _ := listaDe(crudo)
	var out []string
	for _, c := range lista {
		if s, ok := textoDe(c); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

func blanco(s string) bool { return strings.TrimSpace(s) == "" }
