// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package merge

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Tercera revisión de D2: cuando la preparación no puede leer qué bases participan
// (una base caída, el pod que se apaga en la reanudación), no sabe si un intento
// anterior ya movió datos. Reabrir la admisión en esa duda deja el hueco que
// ErrFusionDetenida cierra: alguien estrena la bóveda en el origen y la fusión ya no
// termina nunca.
//
// VISTO EN ROJO (2026-12-13): sin marcar la admisión como incierta, el error de la
// preparación volvía sin ErrAdmisionIncierta, porque Detener la daba por no movida y
// la reabría.
func TestPrepararSinSaberSiSeMovioNoReabreLaAdmision(t *testing.T) {
	sinBases := &Ownership{job: uuid.NewString(), databases: map[string]ownedDatabase{}}
	_, err := prepareAdmission(t.Context(), "", sinBases, sinBases.job, "acme", "globex")
	if err == nil {
		t.Fatal("sin ninguna base, la preparación no puede salir bien")
	}
	if !errors.Is(err, ErrAdmisionIncierta) {
		t.Fatalf("sin saber si se movió nada, la admisión no se reabre y el error lo dice; error: %v", err)
	}
	if errors.Is(err, ErrFusionDetenida) {
		t.Fatalf("no se sabe que se haya movido nada: no es una fusión detenida; error: %v", err)
	}
}

// Y Detener no intenta reabrir una admisión incierta, aunque tenga bases.
//
// VISTO EN ROJO (2026-12-13): sin la rama de la admisión incierta, Detener intentaba
// reabrirla en mail («merge admission mail abort») y el error no decía por qué se
// dejaba como estaba.
func TestDetenerNoTocaUnaAdmisionIncierta(t *testing.T) {
	a := &Admission{
		dsn: "mysql://h/id", job: uuid.New(), source: "acme", target: "globex",
		services: []string{"mail"}, incierta: true,
	}
	causa := errors.New("la base de cast no responde")
	err := a.Detener(t.Context(), causa)
	if !errors.Is(err, causa) || !errors.Is(err, ErrAdmisionIncierta) {
		t.Fatalf("Detener debe devolver la causa y ErrAdmisionIncierta; error: %v", err)
	}
	if strings.Contains(err.Error(), "abort") {
		t.Fatalf("Detener ha intentado reabrir una admisión incierta: %v", err)
	}
}

// Lo que ya funcionaba: si se sabe que no se movió nada, se reabre.
func TestDetenerReabreSiSeSabeQueNoSeMovioNada(t *testing.T) {
	a := &Admission{
		dsn: "mysql://h/id", job: uuid.New(), source: "acme", target: "globex",
		services: []string{"mail"},
	}
	err := a.Detener(t.Context(), errors.New("choque en el preflight"))
	if errors.Is(err, ErrAdmisionIncierta) || errors.Is(err, ErrFusionDetenida) {
		t.Fatalf("sin nada movido y sabiéndolo, se reabre como siempre; error: %v", err)
	}
	if !strings.Contains(err.Error(), "merge admission mail abort") {
		t.Fatalf("se esperaba el intento de reabrir mail; error: %v", err)
	}
}
