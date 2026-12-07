// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"slices"
	"testing"
	"time"
)

// clavesDeLaRejilla son las claves de producto de las teselas que la portada de `v`
// pinta, en su orden.
func clavesDeLaRejilla(t *testing.T, v *Vista) []string {
	t.Helper()
	_, r := pinta(t, v.lanzador, ventana)
	claves := make([]string, 0, len(r.teselas))
	for _, x := range r.teselas {
		claves = append(claves, x.Producto.Marca.Clave())
	}
	return claves
}

// dentroDeSytueOne son los productos que Sytue One lleva dentro en las tiendas de Apple
// (`cmd/hub/conjunto.go`), en otro orden que el del catálogo: la rejilla va en el suyo.
var dentroDeSytueOne = []string{"docs", "sheets", "slides", "pdf", "notes", "drive", "photos", "bases", "erp"}

// TestLaRejillaSueltaEsTodaLaSuite: el Hub suelto (sin ConContenidos, o con nil) enseña
// el catálogo entero menos el propio Hub y Sytue Admin, que es solo para quien puede
// entrar: lo de siempre.
func TestLaRejillaSueltaEsTodaLaSuite(t *testing.T) {
	var quiero []string
	for _, p := range Productos {
		if c := p.Marca.Clave(); c != "one" && c != "console" {
			quiero = append(quiero, c)
		}
	}
	ahora := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	for nombre, v := range map[string]*Vista{
		"sin filtro": NuevaVista(traductor(t), nil, ahora),
		"con nil":    NuevaVista(traductor(t), nil, ahora).ConContenidos(nil),
	} {
		if got := clavesDeLaRejilla(t, v); !slices.Equal(got, quiero) {
			t.Errorf("%s, la rejilla suelta es %v; quiero %v", nombre, got, quiero)
		}
	}
}

// TestEnElConjuntoLaRejillaEsLoDeDentro: dentro de Sytue One, Inicio solo tiene tesela
// para lo que el binario lleva dentro, en el orden del catálogo; Mail, Calendar,
// Contacts, Cast y Rooms son apps aparte de la tienda y no salen (App Review 4.2). Y lo
// que llega después de `/api/v1/apps` no los devuelve: dentro Y desplegado.
//
// VISTO EN ROJO quitando el SoloDentro de cargarDesplegadas: tras la lista del Hub
// vuelven Mail, Calendar y Rooms.
func TestEnElConjuntoLaRejillaEsLoDeDentro(t *testing.T) {
	d := &hubDoble{}
	v := NuevaVista(traductor(t), nil, time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)).Con(d).ConContenidos(dentroDeSytueOne)
	quiero := []string{"drive", "docs", "sheets", "slides", "pdf", "notes", "photos", "erp", "bases"}
	if got := clavesDeLaRejilla(t, v); !slices.Equal(got, quiero) {
		t.Errorf("la rejilla de Sytue One es %v; quiero %v", got, quiero)
	}

	d.apps = []string{"mail", "rooms", "drive", "docs", "calendar"}
	v.cargarDesplegadas()
	quiero = []string{"drive", "docs", "sheets", "slides", "pdf"}
	if got := clavesDeLaRejilla(t, v); !slices.Equal(got, quiero) {
		t.Errorf("con mail, rooms, drive, docs y calendar levantados, Sytue One ofrece %v; quiero %v", got, quiero)
	}
	for _, fuera := range []string{"mail", "calendar", "contacts", "cast", "rooms"} {
		for _, p := range v.lanzador.Apps {
			if p.Marca.Clave() == fuera {
				t.Errorf("%s sigue en la rejilla de Sytue One", fuera)
			}
		}
	}
}

// TestSoloDentro: el filtro puro. nil no quita nada; una lista deja lo suyo, en el orden
// de la entrada, y el Hub, que es la puerta de vuelta a casa (como Presentables).
func TestSoloDentro(t *testing.T) {
	if got := SoloDentro(Productos, nil); len(got) != len(Productos) {
		t.Errorf("sin filtro quedan %d de %d", len(got), len(Productos))
	}
	dentro := SoloDentro(Productos, map[string]bool{"pdf": true, "mail": false, "bases": true})
	claves := make([]string, 0, len(dentro))
	for _, p := range dentro {
		claves = append(claves, p.Marca.Clave())
	}
	if !slices.Equal(claves, []string{"one", "pdf", "bases"}) {
		t.Errorf("con pdf y bases dentro quedan %v", claves)
	}
	if got := SoloDentro(Productos, map[string]bool{}); len(got) != 1 || got[0].Marca.Clave() != "one" {
		t.Errorf("con nada dentro queda %v; solo el Hub", got)
	}
}
