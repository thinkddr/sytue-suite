// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"errors"
	"maps"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Renombrar «Ventas», sin proteger, hace que las fórmulas bloqueadas de «Resumen» que la
// citan digan el nombre nuevo: es seguir a la hoja, no editarlas. Lo que no sea exactamente
// eso se rechaza como siempre.
func TestFormulasBloqueadasSiguenALaHojaRenombrada(t *testing.T) {
	t.Parallel()
	resumen := mj{"A1": "=Ventas!B4", "A2": "<b>=SUM(ventas!B4:B5)*A9</b>", "A3": "suelta", "A4": "=Hoja2!B4"}
	libro := func(nombre, id string, protVentas, celdas, extra mj) mj {
		v := mj{"id": id}
		if protVentas != nil {
			v["protect"] = protVentas
		}
		r := mj{"id": "r", "protect": mj{"hasPassword": true}, "styles": mj{"A3": mj{"locked": false}}}
		maps.Copy(r, extra)
		return libroT(hojaT(nombre, ventasT, v), hojaT("Resumen", celdas, r))
	}
	regla := func(hoja string) mj {
		return mj{
			"validations": []any{mj{"range": "C1", "type": "formula", "formula": "=" + formula.PrefijoHoja(hoja) + "$B$4>0"}},
			"pivots": []any{mj{
				"name": "TD1", "source": "A1:B5", "sourceSheet": hoja, "anchor": "E1",
				"rows": []any{mj{"field": 0}}, "cols": []any{}, "values": []any{mj{"field": 1, "fn": "sum"}},
			}},
			"charts": []any{mj{"id": "g", "type": "bar", "range": "A1:B5", "sheet": hoja}},
		}
	}
	bien := mj{"A1": "='Año 1'!B4", "A2": "<b>=SUM('Año 1'!B4:B5)*A9</b>", "A3": "suelta", "A4": "=Hoja2!B4"}
	con := func(ref, v string) mj {
		m := maps.Clone(bien)
		m[ref] = v
		return m
	}
	for _, c := range []struct {
		nombre     string
		nuevo      mj
		protVentas mj
		vale       bool
	}{
		{"todo la sigue", libro("Año 1", "v", nil, bien, regla("Año 1")), nil, true},
		{"y además una celda suelta", libro("Año 1", "v", nil, con("A3", "otra"), regla("Año 1")), nil, true},
		{"una bloqueada se queda con el nombre viejo", libro("Año 1", "v", nil, con("A1", "=Ventas!B4"), regla("Año 1")), nil, false},
		{"una bloqueada cambia de celda de paso", libro("Año 1", "v", nil, con("A1", "='Año 1'!B5"), regla("Año 1")), nil, false},
		{"la que no la cita cambia", libro("Año 1", "v", nil, con("A4", "='Año 1'!B4"), regla("Año 1")), nil, false},
		{"la tabla dinámica pasa a leer de otra", libro("Año 1", "v", nil, bien, regla("Resumen")), nil, false},
		{"no es la misma hoja", libro("Año 1", "otra", nil, bien, regla("Año 1")), nil, false},
		{"la renombrada está protegida", libro("Año 1", "v", mj{}, bien, regla("Año 1")), mj{}, false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s := nuevaSimP(t)
			antes := libro("Ventas", "v", c.protVentas, resumen, regla("Ventas"))
			if err := s.escribir(antes, false, Proteccion{Nuevas: map[string]string{AmbitoHoja("Resumen"): "k"}}); err != nil {
				t.Fatalf("proteger: %v", err)
			}
			err := s.escribir(c.nuevo, false, Proteccion{})
			if c.vale && err != nil {
				t.Errorf("se rechaza: %v", err)
			}
			if !c.vale && !errors.Is(err, ErrProtegido) {
				t.Errorf("se acepta: %v", err)
			}
		})
	}
}
