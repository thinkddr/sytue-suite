// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// formasDe son las marcas de las hojas de un libro; nil donde no hay.
func formasDe(t *testing.T, libro string) []any {
	t.Helper()
	var m struct {
		Sheets []map[string]any `json:"sheets"`
	}
	if err := json.Unmarshal([]byte(libro), &m); err != nil {
		t.Fatal(err)
	}
	out := make([]any, len(m.Sheets))
	for i, h := range m.Sheets {
		out[i] = h["forma"]
	}
	return out
}

func aplicarT(t *testing.T, libro string, cambios ...Cambio) string {
	t.Helper()
	out, err := AplicarCambios(libro, cambios)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestLaMarcaDeFormaAlJuntarParches: los casos comunes con los editores
// (`calcus-funciones.json`), con un parche que no toca nada de eso.
func TestLaMarcaDeFormaAlJuntarParches(t *testing.T) {
	t.Parallel()
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/calcus-funciones.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Formas struct {
			Casos []struct {
				Nota string          `json:"nota"`
				Hoja json.RawMessage `json:"hoja"`
				Sale float64         `json:"sale"`
			} `json:"casos"`
		} `json:"formas"`
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Formas.Casos) < 13 {
		t.Fatalf("%d casos: %v", len(v.Formas.Casos), err)
	}
	celda := Cambio{Path: ruta(t, "sheets", id("h1"), "cells", "Z9"), Value: json.RawMessage(`"x"`)}
	con := func(hoja json.RawMessage, mas string) string {
		return `{"active":0,"sheets":[{"id":"h1","name":"H",` + mas + strings.TrimPrefix(string(hoja), "{") + `]}`
	}
	for _, x := range v.Formas.Casos {
		var quiero any
		if x.Sale > 0 {
			quiero = x.Sale
		}
		if g := formasDe(t, aplicarT(t, con(x.Hoja, ""), celda))[0]; g != quiero {
			t.Errorf("%s: forma %v, quiere %v", x.Nota, g, quiero)
		}
		// La que ya hay no se quita ni se baja: la puede haber puesto una versión posterior.
		if g := formasDe(t, aplicarT(t, con(x.Hoja, `"forma":3,`), celda))[0]; g != max(3, x.Sale) {
			t.Errorf("%s: la forma 3 pasa a %v", x.Nota, g)
		}
	}
}

// TestDosPersonasNoDejanUnCampoSinSuMarca: una quita el último campo nuevo, y con él la
// marca; la otra añade uno y no la manda, porque en su libro ya estaba.
func TestDosPersonasNoDejanUnCampoSinSuMarca(t *testing.T) {
	t.Parallel()
	const base = `{"active":0,"sheets":[{"id":"h1","name":"H","cells":{},"styles":{"A1":{"rot":45}},"forma":2}]}`
	quita := []Cambio{
		{Path: ruta(t, "sheets", id("h1"), "styles"), Del: true},
		{Path: ruta(t, "sheets", id("h1"), "forma"), Del: true},
	}
	anade := []Cambio{{Path: ruta(t, "sheets", id("h1"), "styles", "B2"), Value: json.RawMessage(`{"indent":1}`)}}
	if g := formasDe(t, aplicarT(t, base, quita...))[0]; g != nil {
		t.Errorf("sin ninguno queda la marca %v", g)
	}
	for i, x := range [][2][]Cambio{{quita, anade}, {anade, quita}} {
		junto := aplicarT(t, aplicarT(t, base, x[0]...), x[1]...)
		hayCampo := strings.Contains(junto, `"indent":1`)
		if g := formasDe(t, junto)[0]; hayCampo && g != 2.0 {
			t.Errorf("orden %d: el campo queda con la marca %v: %s", i, g, junto)
		}
		if i == 0 && !hayCampo {
			t.Errorf("se pierde lo que añadió la otra: %s", junto)
		}
	}
	// Quitar solo su estilo, que es lo que manda quien no tiene el de la otra.
	suyo := []Cambio{{Path: ruta(t, "sheets", id("h1"), "styles", "A1"), Del: true}, quita[1]}
	if j := aplicarT(t, aplicarT(t, base, anade...), suyo...); formasDe(t, j)[0] != 2.0 || !strings.Contains(j, `"indent":1`) {
		t.Errorf("quitar después de que otra añada: %s", j)
	}
}

func TestUnFicheroImportadoLlevaSuMarca(t *testing.T) {
	t.Parallel()
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		data, ext := exportarHoja(t, libroConFunciones, f)
		res, err := Import("x."+ext, data)
		if err != nil {
			t.Fatal(err)
		}
		if g := formasDe(t, res.Content); len(g) != 2 || g[0] != nil || g[1] != 2.0 {
			t.Errorf(".%s: marcas %v", ext, g)
		}
	}
	res, err := Import("x.csv", []byte("a,b\n1,2\n"))
	if err != nil || formasDe(t, res.Content)[0] != nil {
		t.Errorf("un .csv sale con marca (%v): %s", err, res.Content)
	}
}

// TestLaMarcaNoCuentaComoCambioDeLoProtegido: quien puede dar formato en una hoja protegida
// pone y quita la marca, y con el libro protegido también.
func TestLaMarcaNoCuentaComoCambioDeLoProtegido(t *testing.T) {
	t.Parallel()
	hoja := func(protect, estilos mj, forma any) mj {
		h := hojaT("H", mj{"A1": "10"}, mj{"styles": estilos, "protect": protect})
		if forma != nil {
			h["forma"] = forma
		}
		return h
	}
	libro := func(protect, h mj) mj {
		l := libroT(h)
		if protect != nil {
			l["protect"] = protect
		}
		return l
	}
	s := nuevaSimP(t)
	claves := Proteccion{Nuevas: map[string]string{AmbitoHoja("H"): "k", AmbitoLibro: "k"}}
	if err := s.escribir(libro(mj{}, hoja(mj{"formatCells": true}, mj{}, nil)), false, claves); err != nil {
		t.Fatal(err)
	}
	puesta, suelta := mj{"hasPassword": true}, mj{"hasPassword": true, "formatCells": true}
	for _, x := range []struct {
		nombre string
		h      mj
	}{
		{"poner el primero", hoja(suelta, mj{"A1": mj{"rot": 45}}, 2)},
		{"quitar el último", hoja(suelta, mj{}, nil)},
		{"una marca que sobra", hoja(suelta, mj{}, 2)},
	} {
		if err := s.escribir(libro(puesta, x.h), false, Proteccion{}); err != nil {
			t.Errorf("%s: %v", x.nombre, err)
		}
	}
}
