// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestTipoDeColumna(t *testing.T) {
	for _, c := range []struct {
		nombre   string
		tipo     string
		adivinar bool
		valores  []any
		quiero   Tipo
	}{
		{"declarado", "number", false, nil, TipoNumero},
		{"fecha con hora", "timestamp", false, []any{"2026-01-02T10:00:00"}, TipoFecha},
		{"código postal de una base de datos", "text", false, []any{"28001"}, TipoTexto},
		{"número en un CSV", "text", true, []any{"1", "", "2.5"}, TipoNumero},
		{"ceros delante", "text", true, []any{"08001", "28001"}, TipoTexto},
		{"decimales con coma", "text", true, []any{"1.234,50", "3"}, TipoNumero},
		{"coma que puede ser de miles", "text", true, []any{"1,234"}, TipoTexto},
		{"día/mes", "text", true, []any{"31/12/2026", "01/02/2026"}, TipoFecha},
		{"día/mes sin saber cuál", "text", true, []any{"01/02/2026"}, TipoTexto},
		{"sí y no", "text", true, []any{"sí", "no"}, TipoCasilla},
		{"una barra suelta", "text", true, []any{"/"}, TipoTexto},
		{"mezcla", "text", true, []any{"1", "hola"}, TipoTexto},
		{"sin nada", "text", true, []any{nil, ""}, TipoTexto},
	} {
		filas := make([][]any, len(c.valores))
		for i, v := range c.valores {
			filas[i] = []any{v}
		}
		if got := TipoDeColumna(ColumnaDeOrigen{Name: "c", Type: c.tipo}, filas, 0, c.adivinar); got != c.quiero {
			t.Errorf("%s: %s, esperaba %s", c.nombre, got, c.quiero)
		}
	}
}

func TestCeldaDeOrigen(t *testing.T) {
	for _, c := range []struct {
		tipo   Tipo
		valor  any
		quiero string // "" = vacío; "!" = no cabe
	}{
		{TipoNumero, json.Number("12.50"), `12.5`},
		{TipoNumero, 3, `3`},
		{TipoNumero, "1.234,5", `1234.5`},
		{TipoNumero, "hola", `!`},
		{TipoNumero, true, `!`},
		{TipoNumero, json.Number("1e300"), `!`},
		{TipoNumero, nil, ``},
		{TipoFecha, "2026-01-02 10:00:00", `"2026-01-02"`},
		{TipoFecha, "2026-01-02T23:59:59Z", `"2026-01-02"`},
		{TipoFecha, "2026-13-02", `!`},
		{TipoFecha, "20", `!`},
		{TipoCasilla, false, `false`},
		{TipoCasilla, json.Number("1"), `true`},
		{TipoTexto, json.Number("7"), `"7"`},
		{TipoTexto, " a\x00b ", `"ab"`},
		{TipoTexto, "  ", ``},
		{TipoTexto, json.RawMessage(`{"a":[1]}`), `"{\"a\":[1]}"`},
		{TipoTexto, strings.Repeat("x", MaxLongTexto+1), `!`},
	} {
		got, ok := CeldaDeOrigen(c.tipo, c.valor)
		if ok != (c.quiero != "!") || (ok && string(got) != c.quiero) {
			t.Errorf("%s de %v: %s %v, esperaba %s", c.tipo, c.valor, got, ok, c.quiero)
		}
	}
}

func TestNombresDeColumnasYAjuste(t *testing.T) {
	got := NombresDeColumnas([]ColumnaDeOrigen{{Name: "Total"}, {Name: " total "}, {Name: ""}})
	if !slices.Equal(got, []string{"Total", "total (2)", "Columna 3"}) {
		t.Errorf("nombres: %q", got)
	}
	largo := json.RawMessage(`"` + strings.Repeat("x", MaxTamRegistro) + `"`)
	d := map[string]json.RawMessage{"a": json.RawMessage(`1`), "b": largo}
	if n := AjustarRegistro(d); n != 1 || len(d) != 1 || d["a"] == nil {
		t.Errorf("ajuste: %d %v", n, len(d))
	}
}
