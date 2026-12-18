// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/merge"
)

// Segunda revisión de D2, hallazgo 9: el gancho de un servicio que se niega a
// fusionar (un RAISE) sale en el informe como bloqueo «rechazo», con el motivo que
// da el servicio: al mover haría lo mismo, así que no es algo «sin comprobar» que
// reintentar fuese a arreglar. Y uno que falla por una espera de cerrojo sí es
// pasajero: sale como problema «error», que la consola y la CLI dicen que se
// reintente.
//
// VISTO EN ROJO (2026-12-07): sin la rama del rechazo, el Hub salía como problema
// «error», que la consola pintaba como «vuelve a intentarlo».
func TestElGanchoQueSeNiegaEsUnBloqueoYElPasajeroUnProblema(t *testing.T) {
	identity, services := mergeScopeSuiteFixture(t)
	ctx := t.Context()
	if _, err := services["hub"].PoolSinRLS(t).Exec(ctx, `CREATE FUNCTION `+merge.PrepareFunc+`(source text, target text) RETURNS text LANGUAGE plpgsql AS $f$
	    BEGIN RAISE EXCEPTION 'las dos organizaciones tienen un tablero con el mismo dueño y esta versión no sabe juntarlos'; END $f$`); err != nil {
		t.Fatal(err)
	}
	if _, err := services["mail"].PoolSinRLS(t).Exec(ctx, `CREATE FUNCTION `+merge.PrepareFunc+`(source text, target text) RETURNS text LANGUAGE plpgsql AS $f$
	    BEGIN RAISE EXCEPTION 'otra transacción tiene el buzón' USING ERRCODE = 'lock_not_available'; END $f$`); err != nil {
		t.Fatal(err)
	}
	informe, err := merge.ComprobarFusion(ctx, identity.AppDSN, "source", "target", time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(informe.Blockers, func(b merge.Bloqueo) bool { return b.Service == "hub" })
	if i < 0 || informe.Blockers[i].Kind != merge.TipoRechazo || !strings.Contains(informe.Blockers[i].Detail, "mismo dueño") {
		t.Fatalf("el Hub debía salir como rechazo con su motivo: %+v", informe.Blockers)
	}
	if slices.ContainsFunc(informe.Problems, func(p merge.Problema) bool { return p.Service == "hub" }) {
		t.Fatalf("el rechazo del Hub salió además como problema: %+v", informe.Problems)
	}
	j := slices.IndexFunc(informe.Problems, func(p merge.Problema) bool { return p.Service == "mail" })
	if j < 0 || informe.Problems[j].Kind != "error" || !informe.Problems[j].Pasajero() {
		t.Fatalf("la espera de cerrojo de Mail debía ser un problema pasajero: %+v", informe.Problems)
	}
}
