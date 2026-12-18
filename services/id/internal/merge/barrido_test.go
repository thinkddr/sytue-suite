// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// Segunda revisión de D2: la cuota y la raíz del Drive, el calendario por defecto o
// la presencia del Hub vuelven a nacer en el origen mientras se mueven los demás
// servicios, y la verificación final paraba la fusión por ellas. Barrer vuelve a
// mover solo los servicios con restos, en el orden de siempre, y vuelve a verificar.
//
// VISTO EN ROJO (2026-12-13): con Barrer devolviendo los restos sin mover nada, la
// fusión se paraba con los restos de drive y hub, que una segunda pasada junta.
func TestBarrerVuelveAMoverSoloLoQueQuedaYVerificaOtraVez(t *testing.T) {
	var movidos []string
	verificaciones := 0
	var rondas []int
	quedan, err := Barrer(t.Context(),
		[]Leftover{{Service: "hub", Table: "presence", Rows: 1}, {Service: "drive", Table: "quotas", Rows: 1}, {Service: "drive", Table: "folders", Rows: 2}},
		func(_ context.Context, svc string) error { movidos = append(movidos, svc); return nil },
		func(context.Context) ([]Leftover, error) { verificaciones++; return nil, nil },
		func(ronda int, _ []Leftover) { rondas = append(rondas, ronda) },
	)
	if err != nil || len(quedan) != 0 {
		t.Fatalf("quedan %v, %v", quedan, err)
	}
	if !slices.Equal(movidos, []string{"drive", "hub"}) {
		t.Fatalf("se movió %v; quiero drive y hub, una vez cada uno y en el orden de Services", movidos)
	}
	if verificaciones != 1 || !slices.Equal(rondas, []int{1}) {
		t.Fatalf("verificaciones %d, rondas %v", verificaciones, rondas)
	}
}

// Si algo escribe en el origen todo el rato, barrer no da vueltas sin fin: tras
// rondasDeBarrido rondas devuelve lo que queda y la fusión se para como antes.
//
// VISTO EN ROJO (2026-12-13): con el bucle sin tope, la prueba no terminaba (se
// cortó por el plazo).
func TestBarrerSeRindeTrasSusRondasYDiceLoQueQueda(t *testing.T) {
	siempre := []Leftover{{Service: "mail", Table: "emails", Rows: 1}}
	movidos := 0
	quedan, err := Barrer(t.Context(), siempre,
		func(context.Context, string) error { movidos++; return nil },
		func(context.Context) ([]Leftover, error) { return siempre, nil },
		nil,
	)
	if err != nil || !slices.Equal(quedan, siempre) {
		t.Fatalf("quedan %v, %v", quedan, err)
	}
	if movidos != rondasDeBarrido {
		t.Fatalf("se movió %d veces; quiero %d", movidos, rondasDeBarrido)
	}
}

// Un servicio que falla al volver a moverlo (un choque que ningún gancho junta)
// para el barrido con su error: no se sigue con los demás ni se verifica, igual que
// en la pasada principal.
//
// VISTO EN ROJO (2026-12-13): ignorando el error de mover, se seguía con hub y se
// verificaba como si nada.
func TestBarrerParaEnElPrimerServicioQueFalla(t *testing.T) {
	choque := errors.New("23505")
	var movidos []string
	verificado := false
	_, err := Barrer(t.Context(),
		[]Leftover{{Service: "rooms", Table: "teams"}, {Service: "drive", Table: "quotas"}, {Service: "hub", Table: "presence"}},
		func(_ context.Context, svc string) error {
			movidos = append(movidos, svc)
			if svc == "rooms" {
				return choque
			}
			return nil
		},
		func(context.Context) ([]Leftover, error) { verificado = true; return nil, nil },
		nil,
	)
	if !errors.Is(err, choque) || verificado || !slices.Equal(movidos, []string{"drive", "rooms"}) {
		t.Fatalf("err %v, verificado %v, movidos %v", err, verificado, movidos)
	}
}
