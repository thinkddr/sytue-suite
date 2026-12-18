// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Quitar el último segundo paso se deshace si la organización lo exige (D25): con la
// política `require_mfa`, el login deniega a quien no tiene `mfa_enabled`, y antes de
// entrar no se puede dar de alta nada. Lo que no lo apaga no pregunta a nadie, y si no
// se puede saber si se exige, tampoco se apaga.
//
// VISTO EN ROJO (2026-12-13): con apagarSeNiega devolviendo siempre nil (lo que
// hacían quitarPasskey y disableTOTP), «apaga y se exige: <nil>, quiero id: la
// organización exige el segundo paso» y «apaga y no se sabe: <nil>, quiero la base no
// contesta».
func TestApagarElSegundoPasoQueLaOrganizacionExige(t *testing.T) {
	errConsulta := errors.New("la base no contesta")
	sinNada := store.FactoresDeEntrada{ConContrasena: true}
	conLlave := store.FactoresDeEntrada{ConContrasena: true, Passkeys: 1}
	for _, c := range []struct {
		nombre   string
		antes    bool
		f        store.FactoresDeEntrada
		exigido  bool
		errExige error
		quiero   error
		pregunta bool
	}{
		{"apaga y se exige", true, sinNada, true, nil, errSegundoPasoObligatorio, true},
		{"apaga y no se exige", true, sinNada, false, nil, nil, true},
		{"apaga y no se sabe", true, sinNada, false, errConsulta, errConsulta, true},
		{"sigue con la passkey", true, conLlave, true, nil, nil, false},
		{"ya estaba apagado", false, sinNada, true, nil, nil, false},
	} {
		pregunto := false
		got := apagarSeNiega(c.antes, c.f, func() (bool, error) {
			pregunto = true
			return c.exigido, c.errExige
		})
		if !errors.Is(got, c.quiero) || (c.quiero == nil && got != nil) {
			t.Errorf("%s: %v, quiero %v", c.nombre, got, c.quiero)
		}
		if pregunto != c.pregunta {
			t.Errorf("%s: consultó las políticas=%v, quiero %v", c.nombre, pregunto, c.pregunta)
		}
	}
}
