// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"errors"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Apagar el segundo paso cuando la organización lo exige (D25).
//
// Quitar el último factor del segundo paso —desactivar el TOTP sin passkeys, o quitar
// la última passkey sin TOTP— lo apaga (store.RecalcularSegundoPaso). Para casi todas
// las cuentas eso es lo que se pide. Pero si una política `require_mfa` de su
// organización la cubre, el inicio de sesión deniega a quien no tiene `mfa_enabled`
// (accesoCondicional: «no se puede enrolar un segundo factor antes de abrir sesión»),
// y la cuenta se quedaba fuera hasta que alguien que administre la organización la
// excluyera. Antes de D25 se llegaba ahí desactivando el TOTP; con D25, también
// quitando la última passkey, que antes se negaba por otro motivo. Ahora las dos se
// niegan con `mfa_required_by_org`, y «Mi cuenta» lo dice antes de ofrecerlo.

// errSegundoPasoObligatorio deshace la transacción del cambio: apagaría el segundo
// paso a quien su organización se lo exige. Los handlers lo contestan con
// errExigidoPorLaOrganizacion (API) o con su aviso en el formulario.
var errSegundoPasoObligatorio = errors.New("id: la organización exige el segundo paso")

// apagarSeNiega decide, con lo que la cuenta tenía (`antes`, su `mfa_enabled`) y lo
// que le queda tras el cambio, si el cambio se deshace porque apagaría el segundo
// paso a quien su organización se lo exige.
//
// `exigido` solo se consulta si el cambio lo apaga: son tres lecturas por
// organización, y casi ningún cambio lo apaga. Si falla, el error vuelve y el cambio
// se deshace: en la duda, no se apaga.
func apagarSeNiega(antes bool, f store.FactoresDeEntrada, exigido func() (bool, error)) error {
	if !antes || f.SegundoPaso() {
		return nil
	}
	ex, err := exigido()
	if err != nil {
		return err
	}
	if ex {
		return errSegundoPasoObligatorio
	}
	return nil
}

// segundoPasoExigido dice si alguna organización de la persona tiene una política
// que le puede exigir el segundo paso al entrar (domain.ExigeSegundoPaso). Mira
// TODAS sus organizaciones y no solo la de esta sesión: el login entra en la primera
// membresía (orgTrasLogin), que no tiene por qué ser la activa aquí.
//
// Con el ámbito solo de la persona (store.ConAmbitoSoloDePersona): con el de la
// organización activa, las políticas de las demás saldrían vacías y se contestaría
// que no se exige nada.
func (s *Server) segundoPasoExigido(ctx context.Context, userID string) (bool, error) {
	ctx = store.ConAmbitoSoloDePersona(ctx, userID)
	mems, err := s.store.ListMembershipsForUser(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, m := range mems {
		politicas, err := s.store.ListEnabledPolicies(ctx, m.OrgID)
		if err != nil {
			return false, err
		}
		if len(politicas) == 0 {
			continue
		}
		grupos, err := s.store.GroupIDsForUser(ctx, m.OrgID, userID)
		if err != nil {
			return false, err
		}
		if domain.ExigeSegundoPaso(politicas, userID, grupos) {
			return true, nil
		}
	}
	return false, nil
}
