// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package consulta

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Los casos son los de `test/dataquery.test.ts` y `test/dataquery-bases.test.ts`.

// Lo que la web guarda con una tabla vuelve igual, sea cual sea su origen.
func TestLaTablaExternaVuelveComoEntro(t *testing.T) {
	for _, spec := range []string{
		`{"rest":{}}`,
		`{"rest":{"method":"POST","path":"/v1/x","query":{"desde":"2026-01-01","n":"5"},"headers":{"Accept":"text/csv"},"body":{"z":1,"a":[null,"<b>"]},"root_path":"data.items"}}`,
		`{"rest":{"body":null}}`,
		`{"postgres":{"sql":" SELECT 1 ","params":[1,"a",true,null]}}`,
		`{"mysql":{"sql":"SELECT 1","params":[1]}}`,
		`{"sqlserver":{"sql":"SELECT 1"}}`,
		`{"gateway":{"spec":{"dataset":"users","filter":"a eq 'b'","otro":{"n":[1.5]}}}}`,
		`{"bases":{}}`,
	} {
		doc := `[{"table":"Tabla1","connectionId":"c-1","anchor":"B3","spec":` + spec + `,"transform":` + todosLosPasos +
			`,"refreshedAt":"2026-01-02T03:04:05.000Z","provenance":{"source":"sytue-bases","baseName":"CRM","tableName":"Clientes",
			"viewName":"Activos","grantedBy":"Ana","grantedAt":"2026-01-01T00:00:00Z","version":3}}]`
		mismoJSON(t, SanearExternas(json.RawMessage(doc)), doc)
	}
	// Lo opcional que falta no se inventa.
	minima := `[{"table":"T","connectionId":"c","anchor":"A1","spec":{"rest":{}}}]`
	mismoJSON(t, SanearExternas(json.RawMessage(minima)), minima)
}

func TestSanearExternasDescartaLoQueNoVale(t *testing.T) {
	for _, c := range []string{
		`{"table":" ","connectionId":"c","anchor":"A1","spec":{"rest":{}}}`,
		`{"table":"T","connectionId":"","anchor":"A1","spec":{"rest":{}}}`,
		`{"table":"T","connectionId":"c","anchor":"a1","spec":{"rest":{}}}`,
		`{"table":"T","connectionId":"c","anchor":"A0","spec":{"rest":{}}}`,
		`{"table":"T","connectionId":"c","anchor":"A1:B2","spec":{"rest":{}}}`,
		`{"table":"T","connectionId":"c","anchor":"A1"}`,
		`{"table":"T","connectionId":"c","anchor":"A1","spec":{"postgres":{"sql":"  "}}}`,
		`{"table":"T","connectionId":"c","anchor":"A1","spec":{"gateway":{"spec":"x"}}}`,
		`null`, `7`,
	} {
		if got := SanearExternas(json.RawMessage("[" + c + "]")); got != nil {
			t.Errorf("%s: se queda %+v", c, got)
		}
	}
	if got := SanearExternas(json.RawMessage(`{"table":"T"}`)); got != nil {
		t.Errorf("sin lista: %+v", got)
	}
}

func TestSanearSpec(t *testing.T) {
	casos := []struct{ crudo, quiero, clase string }{
		{`{"rest":{"method":"GET","path":"","query":{"a":"1","b":2,"":"x"},"headers":{},"root_path":""}}`, `{"rest":{"query":{"a":"1"}}}`, "rest"},
		{`{"postgres":{"sql":"SELECT 1","params":[1,{"x":1},[2],"a"]}}`, `{"postgres":{"sql":"SELECT 1","params":[1,"a"]}}`, "postgres"},
		{`{"mysql":{"sql":"SELECT 1","x":2}}`, `{"mysql":{"sql":"SELECT 1"}}`, "mysql"},
		{`{"sqlserver":{"sql":"SELECT 1"}}`, `{"sqlserver":{"sql":"SELECT 1"}}`, "sqlserver"},
		{`{"postgres":{"sql":"SELECT 1","params":[{}]}}`, `{"postgres":{"sql":"SELECT 1"}}`, "postgres"},
		{`{"bases":{"base":"x"},"rest":{}}`, `{"bases":{}}`, "bases"},
		{`{"gateway":{"spec":{"jql":"a"},"x":1},"postgres":{"sql":"SELECT 1"}}`, `{"gateway":{"spec":{"jql":"a"}}}`, "gateway"},
	}
	for _, c := range casos {
		s, ok := SanearSpec(json.RawMessage(c.crudo))
		if !ok || s.Clase() != c.clase {
			t.Errorf("%s: %v, %q", c.crudo, ok, s.Clase())
		}
		mismoJSON(t, s, c.quiero)
	}
}

// La procedencia llega del servicio en snake_case y se guarda en camelCase; solo la de Sytue
// Bases, acotada, y con su base y su tabla.
func TestSanearProcedencia(t *testing.T) {
	p := SanearProcedencia(json.RawMessage(`{"source":"sytue-bases","base_name":"CRM","table_name":"Clientes","view_name":"","granted_by":"Ana","granted_at":"2026-01-01T00:00:00Z","version":2,"extra":1}`))
	mismoJSON(t, p, `{"source":"sytue-bases","baseName":"CRM","tableName":"Clientes","grantedBy":"Ana","grantedAt":"2026-01-01T00:00:00Z","version":2}`)
	larga := SanearProcedencia(json.RawMessage(`{"source":"sytue-bases","base_name":"` + strings.Repeat("ñ", 500) + `","table_name":"T","version":"x"}`))
	if larga == nil || larga.Base != strings.Repeat("ñ", 200) || larga.Version != 1 {
		t.Errorf("sin acotar: %+v", larga)
	}
	for _, no := range []string{``, `null`, `{"source":"otra","base_name":"a","table_name":"b"}`, `{"source":"sytue-bases","base_name":"a"}`} {
		if got := SanearProcedencia(json.RawMessage(no)); got != nil {
			t.Errorf("%q: %+v", no, got)
		}
	}
}

func TestLeerResultado(t *testing.T) {
	r, ok := LeerResultado([]byte(`{"columns":[{"name":"a","type":"number"},{"name":"b"}],
		"rows":[[1,"x"],[2.50],[null,{"z":1,"a":[true,1e21],"10":"é\u2028\"","2":null}],[1,2,3]],
		"provenance":{"source":"sytue-bases","base_name":"CRM","table_name":"T"}}`))
	if !ok || r.Columnas[1].Tipo != "" || r.Procedencia == nil {
		t.Fatalf("no se lee: %+v", r)
	}
	quiero := [][]string{
		{"a", "b"},
		{"1", "x"},
		{"2.5", ""}, // la fila corta se completa
		{"", "{\"2\":null,\"10\":\"é\u2028\\\"\",\"z\":1,\"a\":[true,1e+21]}"}, // como `JSON.stringify`
		{"1", "2"}, // y la larga se recorta
	}
	for i, fila := range r.Rejilla() {
		if !slices.Equal(fila, quiero[i]) {
			t.Errorf("fila %d: %q; quiero %q", i, fila, quiero[i])
		}
	}
	for _, no := range []string{``, `null`, `[]`, `{"columns":[]}`, `{"columns":[{"type":"x"}],"rows":[]}`, `{"columns":[{"name":"a"}],"rows":[7]}`, `{"columns":null,"rows":null}`} {
		if _, ok := LeerResultado([]byte(no)); ok {
			t.Errorf("%q se da por una tabla", no)
		}
	}
	if vacia, ok := LeerResultado([]byte(`{"columns":[{"name":"a"}],"rows":[]}`)); !ok || len(vacia.Filas) != 0 {
		t.Error("sin filas sigue siendo una tabla")
	}
}

func TestTextoYLiteral(t *testing.T) {
	casos := []struct {
		v      any
		quiero string
	}{{nil, ""}, {"hola", "hola"}, {42.0, "42"}, {3.14, "3.14"}, {true, "VERDADERO"}, {false, "FALSO"}, {1e-7, "1e-7"}}
	for _, c := range casos {
		if got := Texto(c.v); got != c.quiero {
			t.Errorf("Texto(%v) = %q; quiero %q", c.v, got, c.quiero)
		}
	}
	for txt, quiero := range map[string]string{"=1+1": "'=1+1", "  =A1": "'  =A1", "a=1": "a=1", "": "", "-5": "-5"} {
		if got := Literal(txt); got != quiero {
			t.Errorf("Literal(%q) = %q; quiero %q", txt, got, quiero)
		}
	}
}

func TestDeRejilla(t *testing.T) {
	got, ok := DeRejilla([][]string{{"a", " "}, {"1", "x"}, {"2"}})
	if !ok || ver(got) != `a:text Columna 2:text | "1" "x" | "2" ""` {
		t.Errorf("sale %s", ver(got))
	}
	if _, ok := DeRejilla(nil); ok {
		t.Error("de nada sale una tabla")
	}
	if _, ok := DeRejilla([][]string{{}}); ok {
		t.Error("sin cabecera sale una tabla")
	}
}
