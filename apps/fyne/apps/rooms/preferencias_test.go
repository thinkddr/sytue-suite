// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"testing"
)

// almacenFalso es el almacén por persona en memoria.
type almacenFalso map[string]string

func (a almacenFalso) Leer(k string) string { return a[k] }
func (a almacenFalso) Poner(k, v string) {
	if v == "" {
		delete(a, k)
		return
	}
	a[k] = v
}

// Lo plegado y la barra de formato sobreviven a cerrar la app: otra Sala con el mismo
// almacén los encuentra.
//
// VISTO EN ROJO (2026-09-23, en el frontal): sin `sa.guardarPlegadas()` en
// PlegarSeccion, la segunda Sala abre con «Mensajes directos» desplegada.
func TestLasPreferenciasSobrevivenAlCierre(t *testing.T) {
	almacen := almacenFalso{}
	s := servicioConDos()
	sa, _ := salaDePrueba(t, s)
	sa.Almacen = almacen
	sa.Arrancar(context.Background())
	sa.PlegarSeccion(Seccion{Clave: ClaveDirectos})
	sa.P.Canal.Compositor.AlternarFormato()
	if almacen[ClavePlegadas] != `["dms"]` || almacen[ClaveFormato] != "1" {
		t.Fatalf("se guarda %v", almacen)
	}

	s2 := servicioConDos()
	sa2, _ := salaDePrueba(t, s2)
	sa2.Almacen = almacen
	sa2.Arrancar(context.Background())
	if !sa2.P.Lateral.Plegadas[ClaveDirectos] || !sa2.P.Canal.Compositor.FormatoVisible {
		t.Errorf("la segunda Sala abre con plegadas %v y formato %v", sa2.P.Lateral.Plegadas, sa2.P.Canal.Compositor.FormatoVisible)
	}
}
