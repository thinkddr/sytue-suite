// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// salidasDelCandado es lo que el candado de una app nativa necesita saber de la
// cuenta cuando no tiene la clave de desbloqueo (D4): qué salida le sirve. Las apps
// web no lo piden: el aviso del puente lo decide aquí mismo (relevoSalidas).
type salidasDelCandado struct {
	// PasskeyCreaLaClave: una passkey nueva crearía la clave de la cuenta
	// (passkeyCreaLaPrimeraClave: sin contraseña de Sytue y sin huella). Es cuando el
	// candado ofrece «Añadir una passkey», como el aviso del puente.
	PasskeyCreaLaClave bool `json:"passkey_creates_unlock_key"`
	// ConPasskeys: la cuenta ya tiene alguna passkey. Entrar con ella sigue siendo una
	// salida —el relevo crea la clave con su PRF si la cuenta no tiene huella—, y la
	// única que sirve si esa passkey vive en este autenticador o en su llavero
	// sincronizado: el alta de otra la rechaza (excludeCredentials) con «ya la tienes
	// registrada». Es relevoSalidas.ConPasskeys del puente: sin esto el candado
	// nativo escondía «Iniciar sesión» y dejaba solo un alta que no podía acabar.
	ConPasskeys bool `json:"has_passkeys"`
}

// salidasDe decide las salidas con lo que la cuenta tiene: la huella de su clave, su
// contraseña y cuántas passkeys.
func salidasDe(hint string, u domain.User, passkeys int) salidasDelCandado {
	return salidasDelCandado{
		PasskeyCreaLaClave: passkeyCreaLaPrimeraClave(hint, u),
		ConPasskeys:        passkeys > 0,
	}
}

// handleMeUnlockExits — GET /api/v1/me/unlock-exits — las salidas del candado de una
// app nativa sin la clave de desbloqueo (salidasDelCandado).
//
// Va en su propia ruta y no en GET /me: lee los sobres de la clave y las passkeys, y
// /me lo llama el BFF en cada carga de cada app web (el selector de organización),
// «Mi cuenta» y las apps de terceros, que no lo usan. El candado lo pide solo cuando
// le falta la clave.
func (s *Server) handleMeUnlockExits(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	user, err := s.store.GetUserByID(r.Context(), c.Subject)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	_, _, hint, err := s.unlockKDF(r, user.ID)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	creds, err := s.store.ListCredentialsForUser(r.Context(), user.ID)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, salidasDe(hint, user, len(creds)))
}
