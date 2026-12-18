// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"html"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// Los avisos de ?sec= estaban en castellano en el código: con Sytue ID en otro
// idioma, la tarjeta salía en el suyo y el resultado de cada acción en castellano.
// Cada código tiene su clave del catálogo, y su clase: un aviso de error no puede
// pintarse como uno de éxito.
//
// VISTO EN ROJO (2026-12-14): con los avisos de antes, «en, ?sec=pw_ok» daba «Tu
// contraseña se ha actualizado. Se cerraron las demás sesiones.», y así los diez
// códigos en cada idioma que llegó a mostrar (en, bg, cs…).
func TestLosAvisosDeSeguridadSalenDelCatalogo(t *testing.T) {
	avisos := []struct {
		codigo, clave string
		ok            bool
	}{
		{"pw_ok", "security.note_pw_ok", true},
		{"pw_bad", "security.note_pw_bad", false},
		{"pw_weak", "security.note_pw_weak", false},
		{"pw_mismatch", "security.note_pw_mismatch", false},
		{"totp_on", "security.note_totp_on", true},
		{"totp_off", "security.note_totp_off", true},
		{"totp_off_passkeys", "security.note_totp_off_passkeys", true},
		{"totp_bad", "security.note_totp_bad", false},
		{"totp_verify_bad", "security.note_verify_bad", false},
		{"totp_org", "security.note_totp_org", false},
	}
	for _, loc := range i18n.Locales {
		for _, a := range avisos {
			texto := i18n.T(loc, a.clave)
			if texto == a.clave {
				t.Fatalf("la clave %q no está en el catálogo", a.clave)
			}
			clase := `class="note err"`
			if a.ok {
				clase = `class="note ok"`
			}
			got := securityNoteHTML(loc, a.codigo)
			if !strings.Contains(got, html.EscapeString(texto)) || !strings.Contains(got, clase) {
				t.Errorf("%s, ?sec=%s: %s, quiero %q con %s", loc, a.codigo, got, texto, clase)
			}
		}
	}
	// Un código que no es de la lista no pinta nada: ?sec= viene de la URL.
	if got := securityNoteHTML("es", "<script>"); got != "" {
		t.Errorf("un ?sec= desconocido pinta %q", got)
	}
}
