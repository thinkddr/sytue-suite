// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// «Escribir a las personas invitadas» de la vista rápida: el redactor de Mail con el
// organizador y los invitados y el título de asunto (`lib/escribirInvitados.ts`).

// destinatariosDe es `destinatariosDe` de la web: el organizador y los invitados, cada
// dirección una vez (sin mirar mayúsculas) y SIN la mía, que no me voy a escribir a mí.
func destinatariosDe(ev api.Event, yo string) []string {
	vistos := map[string]bool{}
	if yo = strings.ToLower(api.SinMailto(yo)); yo != "" {
		vistos[yo] = true
	}
	var out []string
	direcciones := make([]string, 0, 1+len(ev.Attendees))
	direcciones = append(direcciones, ev.Organizer)
	for _, at := range ev.Attendees {
		direcciones = append(direcciones, at.Email)
	}
	for _, d := range direcciones {
		d = api.SinMailto(d)
		if d == "" || vistos[strings.ToLower(d)] {
			continue
		}
		vistos[strings.ToLower(d)] = true
		out = append(out, d)
	}
	return out
}

// escribirInvitados es lo que hace el botón: abrir el redactor de Mail (`api.RutaRedactar`,
// la misma ruta que la web) con ellos y el título. nil, y sin botón, si no hay Mail o no
// hay a quién escribir.
func (a *App) escribirInvitados(o Ocurrencia) func() {
	dest := destinatariosDe(o.Event, a.Correo)
	if a.AbrirCorreo == nil || len(dest) == 0 {
		return nil
	}
	ruta := api.RutaRedactar(api.Redactar{Para: strings.Join(dest, ", "), Asunto: strings.TrimSpace(o.Event.Summary)})
	return func() { a.AbrirCorreo(ruta) }
}
