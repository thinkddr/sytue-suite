// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Una fusión detenida se cancela solo antes del punto de no retorno: detenida
// (`failed`), con la identidad sin mover y sin una sola marca en `services`. Cada
// servicio se marca `running` antes de su MoveService, así que una marca, la que
// sea, quiere decir que ya no se sabe si algo se movió o se renombró; y en la duda
// no se cancela. Lo que se niega dice qué hacer.
//
// VISTO EN ROJO (2026-12-14): con PuedeCancelarse aceptando toda fusión `failed`,
// la que tenía mail en `failed` y la de la identidad movida se daban por
// cancelables.
func TestSoloSeCancelaAntesDelPuntoDeNoRetorno(t *testing.T) {
	if err := PuedeCancelarse("failed", map[string]string{}, nil, false); err != nil {
		t.Fatalf("detenida sin nada intentado: %v", err)
	}
	if err := PuedeCancelarse("aborted", nil, nil, false); !errors.Is(err, ErrYaCancelada) {
		t.Fatalf("ya cancelada: %v", err)
	}
	casos := []struct {
		status    string
		services  map[string]string
		identidad bool
		dice      []string
	}{
		{"failed", map[string]string{"mail": "failed"}, false, []string{"mail", "punto de no retorno", "operations.md#fusion-antes-de-firmar"}},
		{"failed", map[string]string{"drive": "running", "mail": "completed"}, false, []string{"drive, mail", "reanúdala"}},
		{"failed", map[string]string{}, true, []string{"identidad", "reanúdala"}},
		{"running", map[string]string{}, false, []string{"running", "en marcha"}},
		{"pending", map[string]string{}, false, []string{"pending"}},
		{"completed", map[string]string{"identity": "completed"}, false, []string{"terminó"}},
	}
	for _, c := range casos {
		err := PuedeCancelarse(c.status, c.services, nil, c.identidad)
		if _, ok := errors.AsType[*NoCancelable](err); !ok {
			t.Errorf("%s %v identidad=%v: se cancelaría (%v)", c.status, c.services, c.identidad, err)
			continue
		}
		for _, quiero := range c.dice {
			if !strings.Contains(err.Error(), quiero) {
				t.Errorf("%s %v: el motivo no dice %q: %s", c.status, c.services, quiero, err)
			}
		}
	}
}

// Que `services` esté vacío no prueba que no se haya movido nada si alguien lo
// vació: un intento que movió el correo, y otro que lo limpió al arrancar y se paró
// en el preflight, dejan `failed` con `services` vacío y el correo en el destino. Lo
// que lo prueba es first_move_at, que la base pone con la primera marca y no deja
// quitar (migración 0136). Con él, no se cancela.
//
// VISTO EN ROJO (2026-12-14): con PuedeCancelarse mirando solo `services`, la
// fusión con first_move_at puesto y `services` vacío se daba por cancelable.
func TestCancelarNoDependeDeQueNadieVacieServices(t *testing.T) {
	primero := time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC)
	err := PuedeCancelarse("failed", map[string]string{}, &primero, false)
	if _, ok := errors.AsType[*NoCancelable](err); !ok {
		t.Fatalf("se cancelaría una fusión que ya intentó mover (%v)", err)
	}
	for _, quiero := range []string{"2026-12-14T09:30:00Z", "punto de no retorno", "operations.md#fusion-antes-de-firmar"} {
		if !strings.Contains(err.Error(), quiero) {
			t.Errorf("el motivo no dice %q: %s", quiero, err)
		}
	}
}
