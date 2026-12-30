// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dominio

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const (
	idTexto = "00000000-0000-0000-0000-000000000001"
	idNum   = "00000000-0000-0000-0000-000000000002"
	idFecha = "00000000-0000-0000-0000-000000000003"
	idFich  = "00000000-0000-0000-0000-000000000004"
	idOtro  = "00000000-0000-0000-0000-0000000000ff"
)

func informeCon(v VisualDeInforme) Informe {
	return Informe{Pages: []PaginaInforme{{ID: "p1", Name: "Página 1", Visuals: []VisualDeInforme{v}}}}
}

func TestValidarInforme(t *testing.T) {
	bueno := VisualDeInforme{
		ID: "v1", Type: VisualColumnas, W: 20, H: 10, Table: idOtro, Title: " Ventas\x00 ",
		Category: &Dimension{Field: idFecha, Bucket: "month"}, Values: []Medida{{Agg: "count"}},
	}
	inf, err := ValidarInforme(informeCon(bueno))
	if err != nil || inf.Pages[0].Visuals[0].Title != "Ventas" {
		t.Fatalf("%v %+v", err, inf)
	}
	for nombre, cambiar := range map[string]func(*VisualDeInforme){
		"tipo":              func(v *VisualDeInforme) { v.Type = "iframe" },
		"fuera del lienzo":  func(v *VisualDeInforme) { v.X = 50 },
		"desbordamiento":    func(v *VisualDeInforme) { v.X = 1 << 62 },
		"demasiado pequeño": func(v *VisualDeInforme) { v.W = 1 },
		"id repetido":       func(v *VisualDeInforme) { v.ID = "p1" },
		"id con espacios":   func(v *VisualDeInforme) { v.ID = "a b" },
		"campo":             func(v *VisualDeInforme) { v.Category.Field = "x' OR 1=1" },
		"tramo":             func(v *VisualDeInforme) { v.Category.Bucket = "century" },
		"agregado":          func(v *VisualDeInforme) { v.Values = []Medida{{Field: idNum, Agg: "stddev"}} },
		"suma sin campo":    func(v *VisualDeInforme) { v.Values = []Medida{{Agg: "sum"}} },
		"apilado":           func(v *VisualDeInforme) { v.Options.Stack = "url(x)" },
		"texto enorme":      func(v *VisualDeInforme) { v.Options.Text = strings.Repeat("x", MaxTextoVisual+1) },
	} {
		v := bueno
		c := *bueno.Category
		v.Category = &c
		cambiar(&v)
		if _, err := ValidarInforme(informeCon(v)); !errors.Is(err, ErrInvalido) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if _, err := ValidarInforme(Informe{}); !errors.Is(err, ErrInvalido) {
		t.Errorf("sin páginas: %v", err)
	}
}

func TestValidarPregunta(t *testing.T) {
	campos := []Campo{{ID: idTexto, Kind: TipoTexto}, {ID: idNum, Kind: TipoMoneda}, {ID: idFecha, Kind: TipoFecha}, {ID: idFich, Kind: TipoAdjunto}}
	filtro := func(campo, op, valor string) []FiltroInforme {
		return []FiltroInforme{{Filtro: Filtro{Field: campo, Op: op, Value: json.RawMessage(valor)}}}
	}
	contar := []Medida{{Agg: "count"}}
	for nombre, c := range map[string]struct {
		p      Pregunta
		quiere error
	}{
		"grupos":              {Pregunta{Group: []Dimension{{Field: idFecha, Bucket: "year"}}, Values: []Medida{{Field: idNum, Agg: "avg"}}}, nil},
		"registros":           {Pregunta{Columns: []string{idTexto}}, nil},
		"ninguna de las dos":  {Pregunta{}, ErrInvalido},
		"las dos":             {Pregunta{Columns: []string{idTexto}, Values: contar}, ErrInvalido},
		"campo borrado":       {Pregunta{Group: []Dimension{{Field: idOtro}}}, ErrNoExiste},
		"filtro de borrado":   {Pregunta{Values: contar, Filters: filtro(idOtro, "in", `["a"]`)}, ErrNoExiste},
		"sumar un texto":      {Pregunta{Values: []Medida{{Field: idTexto, Agg: "sum"}}}, ErrInvalido},
		"tramo de un texto":   {Pregunta{Group: []Dimension{{Field: idTexto, Bucket: "month"}}}, ErrInvalido},
		"agrupar por fichero": {Pregunta{Group: []Dimension{{Field: idFich}}}, ErrInvalido},
		"operador ajeno":      {Pregunta{Values: contar, Filters: filtro(idTexto, "gt", `"a"`)}, ErrInvalido},
		"lista que no lo es":  {Pregunta{Values: contar, Filters: filtro(idTexto, "in", `"a"`)}, ErrInvalido},
	} {
		if _, err := ValidarPregunta(c.p, campos); !errors.Is(err, c.quiere) {
			t.Errorf("%s: %v, quería %v", nombre, err, c.quiere)
		}
	}
	cfg, err := ValidarPregunta(Pregunta{Values: contar, Filters: append(filtro(idTexto, "in", `["a",null]`), filtro(idNum, "gt", `3`)...)}, campos)
	if err != nil || len(cfg.Filters) != 1 || len(cfg.EnLista) != 1 || !cfg.EnLista[0].Vacio || len(cfg.EnLista[0].Values) != 1 {
		t.Errorf("filtros: %+v %v", cfg, err)
	}
}
