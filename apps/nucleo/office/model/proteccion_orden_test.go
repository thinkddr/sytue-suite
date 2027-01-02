// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"testing"
)

// ordenarT protege el libro `antes` con esos permisos e intenta guardar `despues` como
// alguien que ni es el propietario ni trae la contraseña. Las dos hojas son la activa.
func ordenarT(t *testing.T, permisos, estilosAntes, estilosDespues mj, antes, despues []mj) error {
	t.Helper()
	conProteccion := func(hojas []mj, estilos, protect mj) mj {
		out := make([]mj, len(hojas))
		copy(out, hojas)
		out[0] = maps.Clone(hojas[0])
		out[0]["protect"], out[0]["styles"] = protect, estilos
		return libroT(out...)
	}
	s := nuevaSimP(t)
	clave := Proteccion{Nuevas: map[string]string{AmbitoHoja(antes[0]["name"].(string)): "k"}}
	if err := s.escribir(conProteccion(antes, estilosAntes, permisos), false, clave); err != nil {
		t.Fatalf("proteger: %v", err)
	}
	puesta := maps.Clone(permisos)
	puesta["hasPassword"] = true
	return s.escribir(conProteccion(despues, estilosDespues, puesta), false, Proteccion{})
}

// TestOrdenarUnaHojaProtegidaSigueValiendo: con «ordenar» concedido, las fórmulas bloqueadas
// van con su fila, o con su columna, y cambian de texto (los casos comunes de
// `calcus-funciones.json`). Lo que no es una fila que cambia de sitio se sigue rechazando.
func TestOrdenarUnaHojaProtegidaSigueValiendo(t *testing.T) {
	t.Parallel()
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/calcus-funciones.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Ordenadas []struct {
			Nota  string `json:"nota"`
			Hojas []mj   `json:"hojas"`
			Cmd   string `json:"cmd"`
			Sale  mj     `json:"sale"`
		} `json:"ordenadas"`
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	probados := 0
	for _, x := range v.Ordenadas {
		if x.Cmd == "dedupe" { // con la hoja protegida no hay permiso que lo conceda
			continue
		}
		probados++
		salen := append([]mj(nil), x.Hojas...)
		salen[0] = maps.Clone(x.Hojas[0])
		salen[0]["cells"] = x.Sale
		if err := ordenarT(t, mj{"sort": true}, mj{}, mj{}, x.Hojas, salen); err != nil {
			t.Errorf("%s: %v", x.Nota, err)
		}
		if err := ordenarT(t, mj{}, mj{}, mj{}, x.Hojas, salen); !errors.Is(err, ErrProtegido) {
			t.Errorf("%s, sin el permiso: %v", x.Nota, err)
		}
	}
	if probados < 6 {
		t.Fatalf("solo hay %d casos de ordenar", probados)
	}
}

func TestOrdenarNoAbreLasFormulasBloqueadas(t *testing.T) {
	t.Parallel()
	antes := mj{"A2": "2", "B2": "10", "C2": "=B2*2", "A3": "1", "B3": "20", "C3": "=B3*3", "A4": "3", "B4": "5", "C4": "=Otra!B4"}
	orden := mj{"A2": "1", "B2": "20", "C2": "=B2*3", "A3": "2", "B3": "10", "C3": "=B3*2", "A4": "3", "B4": "5", "C4": "=Otra!B4"}
	con := func(cambios mj) mj {
		m := maps.Clone(orden)
		maps.Copy(m, cambios)
		return m
	}
	for _, x := range []struct {
		nombre                       string
		despues                      mj
		estilosAntes, estilosDespues mj
		vale                         bool
	}{
		{nombre: "ordenada", despues: orden, vale: true},
		{nombre: "como la dejaba un cliente anterior, con el texto tal cual", despues: con(mj{"C2": "=B3*3", "C3": "=B2*2"}), vale: true},
		{nombre: "otra fórmula", despues: con(mj{"C2": "=B2*4"})},
		{nombre: "una fórmula repetida en vez de la suya", despues: con(mj{"C2": "=B2*2"})},
		{nombre: "una fórmula en dos sitios a la vez", despues: con(mj{"C4": "=B4*3"})},
		{nombre: "una fórmula en una columna que no es la suya", despues: con(mj{"C2": "", "D2": "=B2*3"})},
		{nombre: "lo de otra hoja, corrido", despues: con(mj{"C4": "=Otra!B5"})},
		{nombre: "un #REF! sin que falte ninguna fórmula", despues: con(mj{"D9": "#REF!"})},
		{
			nombre: "la oculta va con su fila", despues: orden, vale: true,
			estilosAntes: mj{"C3": mj{"hidden": true}}, estilosDespues: mj{"C2": mj{"hidden": true}},
		},
		{
			nombre: "una oculta de más", despues: orden,
			estilosAntes: mj{"C3": mj{"hidden": true}}, estilosDespues: mj{"C2": mj{"hidden": true}, "C3": mj{"hidden": true}},
		},
		{
			nombre: "una desbloqueada de más", despues: orden,
			estilosAntes: mj{}, estilosDespues: mj{"C2": mj{"locked": false}},
		},
	} {
		err := ordenarT(t, mj{"sort": true}, x.estilosAntes, x.estilosDespues, []mj{hojaT("H", antes, nil)}, []mj{hojaT("H", x.despues, nil)})
		if x.vale && err != nil {
			t.Errorf("%s: %v", x.nombre, err)
		}
		if !x.vale && !errors.Is(err, ErrProtegido) {
			t.Errorf("%s: se acepta (%v)", x.nombre, err)
		}
	}
	// De izquierda a derecha: D pasa a B, y B y C corren un puesto.
	antes = mj{"B1": "3", "C1": "2", "D1": "1", "B2": "=B1*2", "C2": "=C1*3", "D2": "=B1+D1"}
	orden = mj{"B1": "1", "C1": "3", "D1": "2", "B2": "=#REF!+B1", "C2": "=C1*2", "D2": "=D1*3"}
	for _, x := range []struct {
		nombre  string
		despues mj
		vale    bool
	}{
		{"ordenada", orden, true},
		{"otra fórmula", con(mj{"C2": "=C1*4"}), false},
		{"una fórmula repetida en vez de la suya", con(mj{"C2": "=C1*3"}), false},
		{"una fórmula en una fila que no es la suya", con(mj{"C2": "", "C3": "=C2*2"}), false},
		{"un #REF! donde había otra cosa", con(mj{"B2": "=#REF!+B2"}), false},
	} {
		err := ordenarT(t, mj{"sort": true}, mj{}, mj{}, []mj{hojaT("H", antes, nil)}, []mj{hojaT("H", x.despues, nil)})
		if x.vale != (err == nil) {
			t.Errorf("de izquierda a derecha, %s: %v", x.nombre, err)
		}
	}
	// Otro permiso que mueve celdas no basta: las suyas las reescribe de otra manera.
	if err := ordenarT(t, mj{"insertRows": true, "deleteRows": true}, nil, nil, []mj{hojaT("H", antes, nil)}, []mj{hojaT("H", orden, nil)}); !errors.Is(err, ErrProtegido) {
		t.Errorf("con «insertar filas» se acepta: %v", err)
	}
}
