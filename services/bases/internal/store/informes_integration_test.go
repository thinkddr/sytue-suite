// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/bases/internal/domain"
)

// plano escribe las filas como JSON, que es como llegan al navegador.
func plano(t *testing.T, r Respuesta) string {
	t.Helper()
	b, err := json.Marshal(r.Rows)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ventas es una tabla con un campo de cada clase por la que se agrupa.
type ventas struct {
	tabla                                         string
	zona, total, dia, etiquetas, pagado, contacto domain.Campo
}

func (e *entorno) ventas() ventas {
	e.t.Helper()
	tb, err := e.s.CrearTabla(e.ctx, ana, e.base.ID, "Ventas")
	e.ok(err)
	campo := func(in domain.EntradaCampo) domain.Campo {
		c, err := e.s.CrearCampo(e.ctx, ana, tb.ID, in)
		e.ok(err)
		return c
	}
	v := ventas{
		tabla:     tb.ID,
		zona:      campo(domain.EntradaCampo{Name: "Zona", Kind: domain.TipoSeleccion, Choices: []string{"Sur", "Norte"}}),
		total:     campo(domain.EntradaCampo{Name: "Total", Kind: domain.TipoMoneda, Currency: "EUR"}),
		dia:       campo(domain.EntradaCampo{Name: "Día", Kind: domain.TipoFecha}),
		etiquetas: campo(domain.EntradaCampo{Name: "Etiquetas", Kind: domain.TipoMultiple, Choices: []string{"a", "b"}}),
		pagado:    campo(domain.EntradaCampo{Name: "Pagado", Kind: domain.TipoCasilla}),
		contacto:  campo(domain.EntradaCampo{Name: "Contacto", Kind: domain.TipoRelacion, LinkTableID: e.tabl.ID}),
	}
	eva, err := e.s.CrearRegistro(e.ctx, ana, e.tabl.ID, dato(e.txt.ID, `"Eva"`), nil)
	e.ok(err)
	for _, f := range []struct {
		zona, total, dia, etiquetas, pagado string
		eva                                 bool
	}{
		{`"Norte"`, `0.1`, `"2026-01-31"`, `["a","b"]`, `true`, true},
		{`"Norte"`, `0.2`, `"2026-02-01"`, `["a"]`, `false`, true},
		{`"Sur"`, `10`, `"2026-04-01"`, `null`, `true`, false},
		{`null`, `null`, `null`, `null`, `false`, false},
	} {
		datos := map[string]json.RawMessage{}
		for c, x := range map[string]string{v.zona.ID: f.zona, v.total.ID: f.total, v.dia.ID: f.dia, v.etiquetas.ID: f.etiquetas, v.pagado.ID: f.pagado} {
			if x != "null" {
				datos[c] = json.RawMessage(x)
			}
		}
		var enlaces map[string][]string
		if f.eva {
			enlaces = map[string][]string{v.contacto.ID: {eva.ID}}
		}
		_, err := e.s.CrearRegistro(e.ctx, ana, tb.ID, datos, enlaces)
		e.ok(err)
	}
	return v
}

func TestPreguntasDeUnInforme(t *testing.T) {
	t.Parallel()
	e := nuevo(t)
	v := e.ventas()
	contar := []domain.Medida{{Agg: "count"}}
	suma := domain.Medida{Field: v.total.ID, Agg: "sum"}
	por := func(c domain.Campo, tramo string) []domain.Dimension {
		return []domain.Dimension{{Field: c.ID, Bucket: tramo}}
	}
	en := func(c domain.Campo, tramo, valores string) []domain.FiltroInforme {
		return []domain.FiltroInforme{{Filtro: domain.Filtro{Field: c.ID, Op: "in", Value: json.RawMessage(valores)}, Bucket: tramo}}
	}
	for nombre, c := range map[string]struct {
		p      domain.Pregunta
		quiere string
	}{
		"un número, sin perder céntimos": {domain.Pregunta{Values: []domain.Medida{suma, {Agg: "count"}}, Filters: en(v.zona, "", `["Norte"]`)}, `[[0.3,2]]`},
		"sin registros":                  {domain.Pregunta{Values: []domain.Medida{suma, {Agg: "count"}}, Filters: en(v.zona, "", `[]`)}, `[[null,0]]`},
		"selección, en su orden":         {domain.Pregunta{Group: por(v.zona, ""), Values: contar}, `[["Sur",1],["Norte",2],[null,1]]`},
		"por valor":                      {domain.Pregunta{Group: por(v.zona, ""), Values: []domain.Medida{suma}, Sort: &domain.OrdenInforme{By: "value", Dir: "asc"}}, `[["Norte",0.3],["Sur",10],[null,null]]`},
		"los primeros":                   {domain.Pregunta{Group: por(v.zona, ""), Values: contar, Limit: 1}, `[["Sur",1]]`},
		"por mes":                        {domain.Pregunta{Group: por(v.dia, "month"), Values: contar}, `[["2026-01",1],["2026-02",1],["2026-04",1],[null,1]]`},
		"por trimestre":                  {domain.Pregunta{Group: por(v.dia, "quarter"), Values: contar}, `[["2026-Q1",2],["2026-Q2",1],[null,1]]`},
		"por año, al revés":              {domain.Pregunta{Group: por(v.dia, "year"), Values: contar, Sort: &domain.OrdenInforme{By: "category", Dir: "desc"}}, `[["2026",3],[null,1]]`},
		"por número":                     {domain.Pregunta{Group: por(v.total, ""), Values: contar}, `[["0.1",1],["0.2",1],["10",1],[null,1]]`},
		"por casilla":                    {domain.Pregunta{Group: por(v.pagado, ""), Values: contar}, `[["false",2],["true",2]]`},
		"varias por registro":            {domain.Pregunta{Group: por(v.etiquetas, ""), Values: contar}, `[["a",2],["b",1],[null,2]]`},
		"con serie":                      {domain.Pregunta{Group: append(por(v.dia, "year"), por(v.zona, "")...), Values: contar}, `[["2026","Sur",1],["2026","Norte",2],[null,null,1]]`},
		"distintos":                      {domain.Pregunta{Values: []domain.Medida{{Field: v.zona.ID, Agg: "distinct"}, {Field: v.pagado.ID, Agg: "count"}}}, `[[2,2]]`},
		"filtro por trimestre":           {domain.Pregunta{Values: contar, Filters: en(v.dia, "quarter", `["2026-Q1"]`)}, `[[2]]`},
		"filtro con los vacíos":          {domain.Pregunta{Values: contar, Filters: en(v.zona, "", `["Sur",null]`)}, `[[2]]`},
		"filtro de varias con vacíos":    {domain.Pregunta{Values: contar, Filters: en(v.etiquetas, "", `["b",null]`)}, `[[3]]`},
		"filtro que intenta colarse":     {domain.Pregunta{Values: contar, Filters: en(v.zona, "", `["') OR true --"]`)}, `[[0]]`},
		"registros":                      {domain.Pregunta{Columns: []string{v.total.ID, v.contacto.ID, v.etiquetas.ID}, Sort: &domain.OrdenInforme{By: "category", Dir: "desc"}, Limit: 2}, `[[10,null,null],[0.2,"Eva","a"]]`},
	} {
		c.p.Table = v.tabla
		r, err := e.s.Preguntar(e.ctx, ana, e.base.ID, "", []domain.Pregunta{c.p})
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if got := plano(t, r[0]); got != c.quiere || r[0].Error != "" {
			t.Errorf("%s:\n  %s %s\n  quería %s", nombre, got, r[0].Error, c.quiere)
		}
		if r[0].Truncated != (c.p.Limit > 0) {
			t.Errorf("%s: truncated = %v", nombre, r[0].Truncated)
		}
	}

	// Un enlace agrupa por el registro y da su nombre aparte: dos «Eva» no se suman.
	r, err := e.s.Preguntar(e.ctx, ana, e.base.ID, "", []domain.Pregunta{{ID: "x", Table: v.tabla, Group: por(v.contacto, ""), Values: contar}})
	e.ok(err)
	if len(r[0].Rows) != 2 || len(r[0].Labels) != 1 || r[0].ID != "x" {
		t.Errorf("por enlace: %+v", r[0])
	}
	for id, nombre := range r[0].Labels {
		if nombre != "Eva" {
			t.Errorf("nombre del enlace: %s", nombre)
		}
		r, err := e.s.Preguntar(e.ctx, ana, e.base.ID, "", []domain.Pregunta{{Table: v.tabla, Values: contar, Filters: en(v.contacto, "", `["`+id+`"]`)}})
		e.ok(err)
		if got := plano(t, r[0]); got != `[[2]]` {
			t.Errorf("filtrar por el enlace pulsado: %s", got)
		}
	}
}

// Una pregunta que no se puede contestar no estropea las demás, y nadie pregunta por lo que
// no puede leer.
func TestPreguntarPermisos(t *testing.T) {
	t.Parallel()
	e := nuevo(t)
	contar := []domain.Medida{{Agg: "count"}}
	otra, err := e.s.CrearBase(e.ctx, ana, "Otra", "")
	e.ok(err)
	ajena, err := e.s.CrearTabla(e.ctx, ana, otra.ID, "Ajena")
	e.ok(err)
	ps := []domain.Pregunta{
		{Table: e.tabl.ID, Values: contar},
		{Table: ajena.ID, Values: contar},
		{Table: uuid.NewString(), Values: contar},
		{Table: "no-es-un-id", Values: contar},
		{Table: e.tabl.ID, Values: contar, Group: []domain.Dimension{{Field: uuid.NewString()}}},
		{Table: e.tabl.ID},
	}
	errores := func(a domain.Actor) []string {
		rs, err := e.s.Preguntar(e.ctx, a, e.base.ID, "", ps)
		e.ok(err)
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.Error
		}
		return out
	}
	quiere := []string{"", "missing", "missing", "missing", "missing", "invalid"}
	for i, x := range errores(ana) {
		if x != quiere[i] {
			t.Errorf("pregunta %d: %q, quería %q", i, x, quiere[i])
		}
	}
	for _, a := range []domain.Actor{bea, gus} {
		for i, x := range errores(a) {
			if x != "missing" {
				t.Errorf("%s, sin acceso, pregunta %d: %q", a.Sub, i, x)
			}
		}
	}
}

func TestInformes(t *testing.T) {
	t.Parallel()
	e := nuevo(t)
	for sub, rol := range map[string]domain.Rol{"bea": domain.RolEditor, "cleo": domain.RolLector} {
		_, err := e.s.ConcederPermiso(e.ctx, ana, e.base.ID, domain.Permiso{PrincipalKind: domain.PrincipalUsuario, PrincipalID: sub, Role: rol})
		e.ok(err)
	}
	contenido := domain.Informe{Pages: []domain.PaginaInforme{{ID: "p", Name: "Resumen", Visuals: []domain.VisualDeInforme{
		{ID: "v", Type: "card", W: 16, H: 8, Table: e.tabl.ID, Values: []domain.Medida{{Agg: "count"}}},
	}}}}
	i, err := e.s.CrearInforme(e.ctx, bea, e.base.ID, "Ventas", contenido)
	e.ok(err)
	_, err = e.s.CrearInforme(e.ctx, cleo, e.base.ID, "Ventas", contenido)
	esperar(t, err, domain.ErrSinPermiso, "lectora crea")
	leido, err := e.s.ObtenerInforme(e.ctx, cleo, e.base.ID, i.ID)
	if err != nil || leido.Rev != 1 || len(leido.Content.Pages) != 1 || leido.Content.Pages[0].Visuals[0].Table != e.tabl.ID {
		t.Fatalf("lectora abre: %+v %v", leido, err)
	}
	_, err = e.s.ObtenerInforme(e.ctx, gus, e.base.ID, i.ID)
	esperar(t, err, domain.ErrNoExiste, "otra organización")

	nombre := "Ventas 2026"
	f, err := e.s.ActualizarInforme(e.ctx, ana, e.base.ID, i.ID, CambioDeInforme{Rev: 1, Name: &nombre})
	if err != nil || f.Rev != 2 || f.Name != nombre || f.UpdatedBy != "ana" {
		t.Errorf("renombrar: %+v %v", f, err)
	}
	_, err = e.s.ActualizarInforme(e.ctx, bea, e.base.ID, i.ID, CambioDeInforme{Rev: 1, Content: &contenido})
	esperar(t, err, domain.ErrConflicto, "guardar sobre una versión vieja")
	_, err = e.s.ActualizarInforme(e.ctx, bea, e.base.ID, i.ID, CambioDeInforme{Rev: 2, Content: &domain.Informe{}})
	esperar(t, err, domain.ErrInvalido, "informe sin páginas")

	esperar(t, e.s.BorrarInforme(e.ctx, cleo, e.base.ID, i.ID), domain.ErrSinPermiso, "lectora borra")
	e.ok(e.s.BorrarInforme(e.ctx, bea, e.base.ID, i.ID))
	is, err := e.s.ListarInformes(e.ctx, ana, e.base.ID)
	if err != nil || len(is) != 0 {
		t.Errorf("tras borrar: %+v %v", is, err)
	}
}
