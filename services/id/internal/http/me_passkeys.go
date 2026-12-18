// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Borrado de passkeys por API JSON. El alta (`/webauthn/register/begin|finish`) y
// el listado (`/webauthn/credentials`) ya existían con bearer; quitar una solo se
// podía por el formulario de `/account`, así que una superficie que no renderice
// ese HTML podía dar de alta llaves y no retirarlas nunca.
package http

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

var (
	// errUnicaFormaDeEntrar: quitar esta passkey dejaría la cuenta sin contraseña, sin
	// SSO y sin passkey (store.FactoresDeEntrada.SinFormaDeEntrar). La salida es añadir
	// otra antes; si se perdió, administración tiene ResetUserMFA.
	errUnicaFormaDeEntrar = httpx.ErrConflict.WithCode("passkey_only_way_in").
				WithMessage("Your account has no password, so this passkey is your only way to sign in. Add another passkey before removing this one.")
	// errNombrePasskey: el nombre vacío o de más de topeNombrePasskey runas.
	errNombrePasskey = httpx.ErrBadRequest.WithCode("passkey_name_invalid").
				WithMessage("The name must have between 1 and 60 characters.")
)

// errSinFormaDeEntrar deshace la transacción de quitarPasskey: la regla se mira
// después de borrar, con la fila de la cuenta bloqueada, para que dos bajas a la vez
// no vean cada una la passkey que la otra está quitando.
var errSinFormaDeEntrar = errors.New("id: la cuenta se quedaría sin forma de entrar")

// quitarPasskey borra la passkey `credID` de `userID` y deja el segundo paso en lo
// que queda (store.RecalcularSegundoPaso), en una sola transacción. Es la regla de
// los dos llamantes, la API y el formulario de /account.
//
// Quitar la última passkey de una cuenta sin TOTP APAGA el segundo paso, en vez de
// negarse como antes (D25): la negativa dejaba sin forma de apagarlo a quien lo tenía
// solo por passkey, porque desactivar contesta que no hay TOTP. Lo que se niega es
// quedarse sin nada con lo que entrar —sin contraseña, sin SSO y sin passkey
// (errSinFormaDeEntrar)— y apagarlo a quien su organización se lo exige
// (errSegundoPasoObligatorio, apagarSeNiega).
//
// Devuelve si se borró (un id ajeno o inexistente no borra nada) y si con ello se
// apagó el segundo paso, para avisar a la persona.
func (s *Server) quitarPasskey(ctx context.Context, userID, credID string) (borrada, apagado bool, err error) {
	err = s.store.InTx(ctx, func(q pg.Querier) error {
		antes, e := s.store.BloquearFactores(ctx, q, userID)
		if e != nil {
			return e
		}
		borrada, e = s.store.DeleteCredentialForUser(ctx, q, userID, credID)
		if e != nil || !borrada {
			return e
		}
		f, e := s.store.RecalcularSegundoPaso(ctx, q, userID)
		if e != nil {
			return e
		}
		if f.SinFormaDeEntrar() {
			return errSinFormaDeEntrar
		}
		if e := apagarSeNiega(antes, f, func() (bool, error) { return s.segundoPasoExigido(ctx, userID) }); e != nil {
			return e
		}
		apagado = antes && !f.SegundoPaso()
		return nil
	})
	if err != nil {
		return false, false, err
	}
	return borrada, apagado, nil
}

// avisarPasskeyQuitada audita la baja y avisa a la persona; si con ella se apagó el
// segundo paso, también de eso, con el mismo aviso que desactivar el TOTP.
func (s *Server) avisarPasskeyQuitada(r *http.Request, org, userID, credID string, apagado bool) {
	_ = s.store.Audit(r.Context(), nil, auditEntry(userID, org, "webauthn.credential.removed", credID, r))
	s.avisarSeguridad(r.Context(), org, userID, "security.passkey.removed", nil)
	if apagado {
		s.avisarSeguridad(r.Context(), org, userID, "security.mfa.disabled", nil)
	}
}

// handleMePasskeyDelete — DELETE /api/v1/webauthn/credentials/{id} — retira una
// passkey propia. El `{id}` es el de `GET /webauthn/credentials`, y el store acota
// por usuario, así que un identificador ajeno no borra nada.
//
// Pide identificación reciente, como el alta (webauthnUserReciente): quitar una
// passkey retira también sus sobres de la clave de desbloqueo, y con la sesión sola
// una robada podía forzar a la persona a empezar de cero.
func (s *Server) handleMePasskeyDelete(w http.ResponseWriter, r *http.Request) {
	subject, err := s.webauthnUserReciente(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	id := chi.URLParam(r, "id")
	if !uuidRe.MatchString(id) {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	borrada, apagado, err := s.quitarPasskey(r.Context(), subject, id)
	if errors.Is(err, errSinFormaDeEntrar) {
		httpx.Fail(w, r, errUnicaFormaDeEntrar)
		return
	}
	if errors.Is(err, errSegundoPasoObligatorio) {
		httpx.Fail(w, r, errExigidoPorLaOrganizacion)
		return
	}
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if !borrada {
		// 404 y no 204: aquí el identificador lo elige quien llama de una lista que
		// acaba de leer, así que «no existe» es información útil y no una filtración
		// (el store ya acotó por usuario: de otro no se sabe nada).
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	c, _ := claimsFrom(r.Context())
	s.avisarPasskeyQuitada(r, c.Tenant, subject, id, apagado)
	w.WriteHeader(http.StatusNoContent)
}

// topeNombrePasskey es el tope del nombre visible de una passkey, en runas: el mismo
// `maxLength` que el campo del alta en Mi cuenta. El store además sanea (controles
// fuera), pero no acota a algo que quepa en una fila.
const topeNombrePasskey = 60

// nombrePasskeyValido recorta el nombre pedido y dice si sirve: no vacío —una passkey
// sin nombre vuelve a llamarse «Passkey» como todas— y dentro del tope.
func nombrePasskeyValido(nombre string) (string, bool) {
	nombre = strings.TrimSpace(nombre)
	return nombre, nombre != "" && utf8.RuneCountInString(nombre) <= topeNombrePasskey
}

// handleMePasskeyRename — PATCH /api/v1/webauthn/credentials/{id} {"name": "…"} —
// cambia el nombre visible de una passkey propia. Con dos o tres llaves, «Passkey» y
// «Passkey» no dicen cuál quitar el día que se pierde el portátil; hasta ahora el
// nombre solo se ponía al darla de alta y no se podía corregir (el store ya sabía
// hacerlo, `RenameCredentialForUser`, y nadie lo llamaba).
//
// No pide paso adicional de identidad: el nombre no da ni quita acceso a nada. Sí se
// audita, porque aparece en la actividad de la cuenta junto al resto de cambios de
// las passkeys. El store acota por usuario (anti-IDOR): un id ajeno es un 404.
func (s *Server) handleMePasskeyRename(w http.ResponseWriter, r *http.Request) {
	subject, ok := s.webauthnUser(r)
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	id := chi.URLParam(r, "id")
	if !uuidRe.MatchString(id) {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	var cuerpo struct {
		Name string `json:"name"`
	}
	if err := httpx.DecodeJSON(w, r, &cuerpo); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	nombre, valido := nombrePasskeyValido(cuerpo.Name)
	if !valido {
		httpx.Fail(w, r, errNombrePasskey)
		return
	}
	cambiada, err := s.store.RenameCredentialForUser(r.Context(), nil, subject, id, nombre)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if !cambiada {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	c, _ := claimsFrom(r.Context())
	_ = s.store.Audit(r.Context(), nil, auditEntry(subject, c.Tenant, "webauthn.credential.renamed", id, r))
	httpx.JSON(w, r, http.StatusOK, map[string]any{"id": id, "name": nombre})
}
