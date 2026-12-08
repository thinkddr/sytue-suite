// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/merge"
)

// El 409 de D2 dice qué servicios lo impiden y que no se ha pedido nada, lleva el
// informe entero para quien no use la consola y separa «no se puede» de «no se ha
// podido mirar», que la consola enseña distinto.
//
// VISTO EN ROJO (2026-12-07): con el bucle de los problemas también en el primer
// caso, el mensaje decía «notes, drive, hub» y metía al hub, que no bloquea nada;
// y con un solo código para los dos, el segundo caso salía como `merge_blocked`.
func TestErrFusionNoSoportadaSeparaBloqueoDeServicioSinComprobar(t *testing.T) {
	informe := merge.Informe{
		Blockers: []merge.Bloqueo{
			{Org: "source", Service: "notes", Kind: merge.TipoCopia, People: 2, Rows: 4},
			{Org: "target", Service: "drive", Kind: merge.TipoBoveda, People: 1, Rows: 3},
			{Org: "source", Service: "notes", Kind: merge.TipoFuente, People: 1, Rows: 1},
		},
		Problems: []merge.Problema{{Service: "hub", Kind: "sin_conexion"}},
	}
	err := errFusionNoSoportada(informe)
	if err.Status != http.StatusConflict || err.Code != "merge_blocked" {
		t.Fatalf("status=%d code=%q", err.Status, err.Code)
	}
	if got := err.RenderMessage(); got != "This merge is not supported: notes, drive hold data this version cannot move. Nothing has been requested." {
		t.Fatalf("mensaje: %q", got)
	}
	if d, ok := err.Details.(merge.Informe); !ok || len(d.Blockers) != 3 || len(d.Problems) != 1 {
		t.Fatalf("el 409 no lleva el informe entero: %#v", err.Details)
	}

	sinMirar := errFusionNoSoportada(merge.Informe{Problems: []merge.Problema{{Service: "hub"}, {Service: "cast"}}})
	if sinMirar.Code != "merge_unverified" || sinMirar.RenderMessage() != "This merge could not be checked in hub, cast. Nothing has been requested." {
		t.Fatalf("code=%q mensaje=%q", sinMirar.Code, sinMirar.RenderMessage())
	}
}

// Al firmar, la solicitud existe y sigue pendiente: el 409 no puede decir que no se
// ha pedido nada. Mismos códigos, para que la consola los reconozca, y el informe
// entero en `details`.
//
// VISTO EN ROJO (2026-12-07): con errFusionNoAprobable devolviendo el 409 de la
// petición, el mensaje al firmar decía «Nothing has been requested».
func TestErrFusionNoAprobableDiceQueLaSolicitudSigue(t *testing.T) {
	bloqueada := errFusionNoAprobable(merge.Informe{Blockers: []merge.Bloqueo{{Org: "source", Service: "notes", Kind: merge.TipoCopia}}})
	if bloqueada.Status != http.StatusConflict || bloqueada.Code != "merge_blocked" ||
		bloqueada.RenderMessage() != "This merge is not supported: notes hold data this version cannot move. The request is still pending: nothing has been approved or moved." {
		t.Fatalf("status=%d code=%q mensaje=%q", bloqueada.Status, bloqueada.Code, bloqueada.RenderMessage())
	}
	if d, ok := bloqueada.Details.(merge.Informe); !ok || len(d.Blockers) != 1 {
		t.Fatalf("el 409 al firmar no lleva el informe: %#v", bloqueada.Details)
	}
	sinMirar := errFusionNoAprobable(merge.Informe{Problems: []merge.Problema{{Service: "hub"}}})
	if sinMirar.Code != "merge_unverified" || sinMirar.RenderMessage() != "This merge could not be checked in hub. The request is still pending: nothing has been approved or moved." {
		t.Fatalf("code=%q mensaje=%q", sinMirar.Code, sinMirar.RenderMessage())
	}
}
