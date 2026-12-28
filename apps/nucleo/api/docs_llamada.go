// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"net/url"
)

// LlamadaDoc es la llamada ligada a un documento: si hay sala viva y quién está dentro.
type LlamadaDoc struct {
	Activa bool
	Dentro []RoomsMeetingParticipant
}

// LlamadaDeDocumento mira la sala de un documento SIN crearla (`/api/llamada` de la web). Un error
// es que Rooms no está: quien llama no ofrece la función. Sin sala, no hay llamada; y si solo falla
// la lista de presentes, la hay y no se sabe de quién.
func (r *Rooms) LlamadaDeDocumento(ctx context.Context, documento string) (LlamadaDoc, error) {
	sala, err := JSON[RoomsMeeting](ctx, r.c, Request{
		Path:  "/rooms/by-source",
		Query: url.Values{"kind": {"document"}, "ref_id": {documento}},
	})
	if EsNoEncontrado(err) {
		return LlamadaDoc{}, nil
	}
	if err != nil {
		return LlamadaDoc{}, err
	}
	dentro, err := r.MeetingParticipants(ctx, sala.ID)
	if err != nil {
		dentro = nil
	}
	return LlamadaDoc{Activa: true, Dentro: dentro}, nil
}
