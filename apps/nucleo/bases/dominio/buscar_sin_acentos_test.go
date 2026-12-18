// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// La búsqueda y el filtro «contiene» de una vista en memoria siguen la regla de
// apps/nucleo/buscar: «reunion» encuentra «Reunión» y «MULLER» encuentra «Müller».
func TestLaVistaBuscaSinAcentosNiMayusculas(t *testing.T) {
	campos := []Campo{{ID: "t", Kind: TipoTexto}}
	regs := []Registro{
		{ID: "1", Data: map[string]json.RawMessage{"t": json.RawMessage(`"Reunión de equipo"`)}},
		{ID: "2", Data: map[string]json.RawMessage{"t": json.RawMessage(`"Frau Müller"`)}},
		{ID: "3", Data: map[string]json.RawMessage{"t": json.RawMessage(`"Otra cosa"`)}},
	}
	if got := FiltrarYOrdenar(campos, regs, ConfigVista{Search: "reunion"}); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("búsqueda «reunion»: %+v", got)
	}
	filtro := Filtro{Field: "t", Op: "contains", Value: json.RawMessage(`"MULLER"`)}
	if got := FiltrarYOrdenar(campos, regs, ConfigVista{Filters: []Filtro{filtro}}); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("filtro contiene «MULLER»: %+v", got)
	}
}

// VISTO EN ROJO con TextoBuscable sin plegar: «"ana": con los que casan con
// TextoBuscable, []; con todos, [0 15 16 23 …]»; y dejando fuera lo que no es texto:
// «"12": con los que casan con TextoBuscable, []; con todos, [1 11 16 21 …]».
//
// Buscar en los registros cuyo TextoBuscable lleva la aguja da lo mismo que buscar en
// todos: no se deja fuera ninguno que case, con acentos, mayúsculas, números, listas,
// casillas, nulos, campos que faltan y fórmulas.
func TestTextoBuscableNoDejaFueraNadaQueCase(t *testing.T) {
	campos := []Campo{
		{ID: "t", Kind: TipoTexto},
		{ID: "n", Kind: TipoNumero},
		{ID: "s", Kind: TipoSeleccion},
		{ID: "m", Kind: TipoMultiple},
		{ID: "c", Kind: TipoCasilla},
		{ID: "u", Kind: TipoURL},
		{ID: "f", Kind: TipoFormula, Result: TipoNumero, Formula: "{n}*2"},
	}
	valores := map[string][]string{
		"t": {`"Ana Núñez"`, `"ANA nuñez"`, `"José Ñandú"`, `""`, `null`, `"  espacios  "`, `"straße"`, `"İstanbul"`},
		"n": {`12`, `-3.5`, `0`, `null`, `1e3`},
		"s": {`"nuevo"`, `"Hecho"`, `null`},
		"m": {`["a","Ñ"]`, `[]`, `null`, `["núñez"]`},
		"c": {`true`, `false`},
		"u": {`"https://ejemplo.org/Núñez"`, `null`},
		"f": {`24`, `null`, `"7"`},
	}
	regs := make([]Registro, 0, 60)
	for i := range 60 {
		r := Registro{ID: fmt.Sprint(i), Data: map[string]json.RawMessage{}}
		for j, c := range campos {
			vs := valores[c.ID]
			if (i+j)%5 == 4 {
				continue // el campo falta
			}
			r.Data[c.ID] = json.RawMessage(vs[(i*7+j*3)%len(vs)])
		}
		regs = append(regs, r)
	}
	agujas := []string{
		"ana", "NÚÑEZ", "núñez", "nunez", "12", "-3", "1e3", "24", "nuevo", "hecho", "ñ", "a\",\"ñ", "true",
		"https", "ejemplo.org/n", "strasse", "straße", "istanbul", "i̇stanbul", "́", "espacios", "  ana  ", "null", "[", "nada de esto",
	}
	ids := func(rs []Registro) []string {
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.ID
		}
		return out
	}
	for _, q := range agujas {
		cfg := ConfigVista{Search: q}
		aguja := AgujaDe(q)
		var candidatos []Registro
		for _, r := range regs {
			if strings.Contains(TextoBuscable(r), aguja) {
				candidatos = append(candidatos, r)
			}
		}
		todos, conCandidatos := ids(FiltrarYOrdenar(campos, regs, cfg)), ids(FiltrarYOrdenar(campos, candidatos, cfg))
		if !slices.Equal(todos, conCandidatos) {
			t.Errorf("%q: con los que casan con TextoBuscable, %v; con todos, %v", q, conCandidatos, todos)
		}
	}
}
