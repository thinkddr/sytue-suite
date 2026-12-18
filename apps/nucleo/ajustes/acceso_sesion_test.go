// SPDX-License-Identifier: Apache-2.0
package ajustes

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

const testSessionStore = "sesion-12345678123456781234567812345678"

func TestSessionWorkWitnessRefreshPauseABAAndDrivePolicy(t *testing.T) {
	aparte(t)
	identity := strings.Repeat("a", 64)
	if err := Cambiar(func(a *Ajustes) { a.DriveSistemaDesactivado = true }); err != nil {
		t.Fatal(err)
	}
	if err := PonerAccesoSesionCon(t.Context(), testSessionStore, identity, true); err != nil {
		t.Fatal(err)
	}
	initial, err := LeerAccesoSesion(testSessionStore)
	if err != nil || !initial.Activo {
		t.Fatal(err)
	}
	if err := SuspenderAccesoSesion(t.Context(), testSessionStore, initial, true); err != nil {
		t.Fatal(err)
	}
	if err := PonerAccesoSesionCon(t.Context(), testSessionStore, identity, true); err != nil {
		t.Fatal(err)
	}
	refreshed, err := LeerAccesoSesion(testSessionStore)
	if err != nil || !refreshed.Suspendido || refreshed.Revision != initial.Revision {
		t.Fatal("refresh resumed drained work", refreshed, err)
	}
	if _, err := CerrojoTrabajoSesion(t.Context(), testSessionStore, initial, false); !errors.Is(err, ErrAccesoSesion) {
		t.Fatal("paused session admitted reader", err)
	}
	if err := SuspenderAccesoSesion(t.Context(), testSessionStore, initial, false); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{strings.Repeat("b", 64), identity} {
		if err := PonerAccesoSesionCon(t.Context(), testSessionStore, id, true); err != nil {
			t.Fatal(err)
		}
	}
	returned, err := LeerAccesoSesion(testSessionStore)
	if err != nil || returned.Revision == initial.Revision {
		t.Fatal("ABA reused incarnation", returned, err)
	}
	if err := SuspenderAccesoSesion(t.Context(), testSessionStore, initial, true); !errors.Is(err, ErrAccesoSesion) {
		t.Fatal("old logout paused a new login", err)
	}
	if _, err := CerrojoTrabajoSesion(t.Context(), testSessionStore, initial, false); !errors.Is(err, ErrAccesoSesion) {
		t.Fatal("old work survived ABA", err)
	}
}

func TestSessionScopeLeasesShareReadersWaitForCleanupAndSeparateLogins(t *testing.T) {
	aparte(t)
	identity := strings.Repeat("a", 64)
	if err := PonerAccesoSesionCon(t.Context(), testSessionStore, identity, true); err != nil {
		t.Fatal(err)
	}
	witness, err := LeerAccesoSesion(testSessionStore)
	if err != nil {
		t.Fatal(err)
	}
	first, err := CerrojoTrabajoSesion(t.Context(), testSessionStore, witness, false)
	if err != nil {
		t.Fatal(err)
	}
	secondCtx, secondCancel := context.WithTimeout(t.Context(), time.Second)
	second, err := CerrojoTrabajoSesion(secondCtx, testSessionStore, witness, false)
	secondCancel()
	if err != nil {
		first()
		t.Fatal("second reader blocked", err)
	}
	if err := SuspenderAccesoSesion(t.Context(), testSessionStore, witness, true); err != nil {
		first()
		second()
		t.Fatal(err)
	}
	deadline, cancel := context.WithTimeout(t.Context(), 25*time.Millisecond)
	_, err = CerrojoTrabajoSesion(deadline, testSessionStore, witness, true)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		first()
		second()
		t.Fatal("exclusive lease ignored active readers", err)
	}
	first()
	second()
	exclusive, err := CerrojoTrabajoSesion(t.Context(), testSessionStore, witness, true)
	if err != nil {
		t.Fatal(err)
	}
	defer exclusive()
	// A scope lease must not hold the global lock or stop a different login.
	global, err := CerrojoSesion(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	global()
	if err := PonerAccesoSesionCon(t.Context(), testSessionStore, strings.Repeat("b", 64), true); err != nil {
		t.Fatal(err)
	}
	next, err := LeerAccesoSesion(testSessionStore)
	if err != nil {
		t.Fatal(err)
	}
	another, err := CerrojoTrabajoSesion(t.Context(), testSessionStore, next, false)
	if err != nil {
		t.Fatal("old logout blocked new account", err)
	}
	another()
}

// LevantarPausaHuerfana solo quita la pausa que ningún cierre sostiene: la de un
// cierre vivo es la que le deja vaciar el trabajo antes de confirmar, y la de otra
// sesión no es suya. Soltado el cierre (o muerto su proceso), sí la quita, sin rotar
// la revisión.
//
// VISTO EN ROJO (2026-12-06), quitando a mano la comprobación del cerrojo: levantó la pausa de un cierre vivo true <nil>.
func TestLevantarPausaHuerfanaRespetaUnCierreVivoYOtraSesion(t *testing.T) {
	aparte(t)
	identity := strings.Repeat("a", 64)
	if err := PonerAccesoSesionCon(t.Context(), testSessionStore, identity, true); err != nil {
		t.Fatal(err)
	}
	initial, err := LeerAccesoSesion(testSessionStore)
	if err != nil {
		t.Fatal(err)
	}
	release, err := CerrojoCierreSesion(t.Context(), testSessionStore, initial)
	if err != nil {
		t.Fatal(err)
	}
	if err := SuspenderAccesoSesion(t.Context(), testSessionStore, initial, true); err != nil {
		release()
		t.Fatal(err)
	}
	if lifted, err := LevantarPausaHuerfana(t.Context(), testSessionStore, initial); err != nil || lifted {
		release()
		t.Fatal("levantó la pausa de un cierre vivo", lifted, err)
	}
	if actual, err := LeerAccesoSesion(testSessionStore); err != nil || !actual.Suspendido {
		release()
		t.Fatal("la pausa del cierre vivo desapareció", actual, err)
	}
	release()
	if lifted, err := LevantarPausaHuerfana(t.Context(), testSessionStore, initial); err != nil || !lifted {
		t.Fatal("no levantó una pausa que nadie sostiene", lifted, err)
	}
	actual, err := LeerAccesoSesion(testSessionStore)
	if err != nil || actual.Suspendido || actual.Revision != initial.Revision || actual.Identidad != initial.Identidad {
		t.Fatal("levantar la pausa cambió la sesión", actual, err)
	}
	// La pausa de otra sesión (A→B) no la levanta un testigo de la anterior.
	if err := PonerAccesoSesionCon(t.Context(), testSessionStore, strings.Repeat("b", 64), true); err != nil {
		t.Fatal(err)
	}
	next, err := LeerAccesoSesion(testSessionStore)
	if err != nil {
		t.Fatal(err)
	}
	if err := SuspenderAccesoSesion(t.Context(), testSessionStore, next, true); err != nil {
		t.Fatal(err)
	}
	if lifted, err := LevantarPausaHuerfana(t.Context(), testSessionStore, initial); err != nil || lifted {
		t.Fatal("un testigo antiguo levantó la pausa de otra sesión", lifted, err)
	}
}
