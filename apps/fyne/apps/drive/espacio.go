// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"cmp"
	"slices"
	"strconv"
)

// # Qué ocupa más y qué está repetido (`lib/espacio.ts`)
//
// Se calcula en el dispositivo con los metadatos ya descifrados —el tamaño y la huella
// SHA-256—, sin bajar ni un fichero y sin que salga nada. Los casos, los de la web en
// `testdata/mejoras.json`.

// MayoresQueSeVen son los ficheros más grandes que se listan.
const MayoresQueSeVen = 50

// Reparto es lo que ocupa un tipo de fichero.
type Reparto struct {
	Tipo    FiltroTipo
	Bytes   int64
	Cuantos int
}

func porRuta(a, b Elemento) int { return cmp.Compare(a.Ruta, b.Ruta) }

// RepartoDe suma los ficheros por tipo y da los mayores, de más a menos.
func RepartoDe(ficheros []Elemento) (total int64, mayores []Elemento, tipos []Reparto) {
	porTipo := map[FiltroTipo]*Reparto{}
	for _, f := range ficheros {
		tipo, tam := FiltroDe(f), max(f.Tamano, 0)
		r := porTipo[tipo]
		if r == nil {
			r = &Reparto{Tipo: tipo}
			porTipo[tipo] = r
		}
		r.Bytes += tam
		r.Cuantos++
		total += tam
		if tam > 0 {
			mayores = append(mayores, f)
		}
	}
	slices.SortFunc(mayores, func(a, b Elemento) int { return cmp.Or(cmp.Compare(b.Tamano, a.Tamano), porRuta(a, b)) })
	mayores = mayores[:min(len(mayores), MayoresQueSeVen)]
	for _, r := range porTipo {
		tipos = append(tipos, *r)
	}
	slices.SortFunc(tipos, func(a, b Reparto) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Tipo, b.Tipo)) })
	return total, mayores, tipos
}

// DuplicadosDe son los grupos de ficheros con el MISMO contenido (misma huella y mismo
// tamaño), de más a menos espacio repetido. En cada grupo el más antiguo va primero: es el
// que se propone conservar. Los vacíos no cuentan: son todos iguales y no ocupan.
func DuplicadosDe(ficheros []Elemento) [][]Elemento {
	grupos := map[string][]Elemento{}
	for _, f := range ficheros {
		if f.Suma != "" && f.Tamano > 0 {
			k := f.Suma + ":" + strconv.FormatInt(f.Tamano, 10)
			grupos[k] = append(grupos[k], f)
		}
	}
	var out [][]Elemento
	for _, g := range grupos {
		if len(g) < 2 {
			continue
		}
		slices.SortFunc(g, func(a, b Elemento) int { return cmp.Or(a.Modificado.Compare(b.Modificado), porRuta(a, b)) })
		out = append(out, g)
	}
	slices.SortFunc(out, func(a, b []Elemento) int {
		return cmp.Or(cmp.Compare(SobraEn(b), SobraEn(a)), porRuta(a[0], b[0]))
	})
	return out
}

// SobraEn es lo que se recuperaría dejando uno solo.
func SobraEn(grupo []Elemento) int64 {
	if len(grupo) == 0 {
		return 0
	}
	return grupo[0].Tamano * int64(len(grupo)-1)
}
