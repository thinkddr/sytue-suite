// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Qué abre hoy la clave de desbloqueo de una persona (ADR 0084, D25).
//
// sobresDeLaPersona contesta otra pregunta: qué sobres se le dan al relevo. Ahí va
// también el de contraseña caducado, porque es lo que le deja decir «tu contraseña
// cambió» en vez de tratar a la persona como si nunca hubiera tenido clave. Aquí se
// decide si QUEDA alguna forma de abrirla, y eso es lo que mira el aviso de quitar
// una passkey, en /account y en «Mi cuenta» (`last_unlock_way`).

// abreLaClave dice si un sobre todavía abre la clave de desbloqueo con lo que la
// cuenta tiene hoy. No la abren:
//   - la lápida, el sobre vacío que deja quitar la última passkey con sobre
//     (store.retirarSobresSinPasskey): solo guarda la huella;
//   - un sobre de contraseña caducado (mig 0135): se cerró con una contraseña que
//     ya no es la de la cuenta, porque se restableció sin volver a cerrarlo;
//   - el de una passkey que ya no está (`passkeys`, por credential_id en base64url).
func abreLaClave(row store.UnlockEnvelopeRow, passkeys map[string]bool) bool {
	var e recoverywrap.Envelope
	if json.Unmarshal(row.Envelope, &e) != nil || e.Validate() != nil || e.Kind != row.Kind {
		return false
	}
	switch row.Kind {
	case recoverywrap.KindPassword:
		return !row.Caducado
	case recoverywrap.KindPasskey:
		return passkeys[row.CredentialID]
	}
	return false
}

// ultimaQueAbre es el credential_id (base64url) de la passkey cuyo sobre es lo
// ÚNICO que todavía abre la clave de desbloqueo, o "" si no hay ninguna así (otro
// sobre la abre también, o ninguno la abre). Quitar esa passkey deja los datos
// cifrados abiertos solo donde ya lo estén: es la regla del aviso de quitarla.
//
// Un sobre de contraseña caducado no cuenta. Antes de la mig 0135 el servidor no lo
// sabía: tras «olvidé mi contraseña», quitar la única passkey con sobre de una
// cuenta con varias se hacía sin aviso, porque «Mi cuenta» solo avisaba al quitar la
// última passkey.
func ultimaQueAbre(rows []store.UnlockEnvelopeRow, creds []domain.WebAuthnCredential) string {
	passkeys := make(map[string]bool, len(creds))
	for _, c := range creds {
		passkeys[b64u.EncodeToString(c.CredID)] = true
	}
	unica := ""
	for _, row := range rows {
		if !abreLaClave(row, passkeys) {
			continue
		}
		if row.Kind != recoverywrap.KindPasskey || unica != "" {
			return ""
		}
		unica = row.CredentialID
	}
	return unica
}
