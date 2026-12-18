// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Correo de recuperación (ADR 0041): opcional, se pone en «Mi cuenta» y es por
// donde vuelve la contraseña a una cuenta cuyo correo de acceso es su propio
// buzón de Sytue. Además es uno de los cuatro identificadores de acceso.
//
// Cambiarlo pide la contraseña actual, igual que cambiar la contraseña: con una
// sesión robada, poner un correo propio como recuperación y pedir después el
// reseteo es quedarse la cuenta. Y no se fija hasta que se confirma el enlace
// que llega a esa dirección (email_verification.go, propósito «recovery»).
package http

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

type recoveryEmailRequest struct {
	// Email vacío retira el correo de recuperación.
	Email    string `json:"email"`
	Password string `json:"password"`
}

// handleMeRecoveryEmail — PUT /api/v1/me/recovery-email — manda el enlace de
// confirmación a la dirección nueva (202, aún no fijada) o, con `email` vacío,
// retira la actual (200).
func (s *Server) handleMeRecoveryEmail(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	var req recoveryEmailRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	ctx := r.Context()
	user, err := s.store.GetUserByID(ctx, c.Subject)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	// Una cuenta sin contraseña (solo SSO) no tiene nada que recuperar por correo.
	if user.PasswordHash == "" {
		httpx.Fail(w, r, mapPasswordErr(errWrongCurrentPassword))
		return
	}
	if ok, err := domain.VerifyPassword(req.Password, user.PasswordHash); err != nil || !ok {
		_ = s.store.Audit(ctx, nil, auditEntry(c.Subject, c.Tenant, "user.recovery_email.change_failed", "", r))
		httpx.Fail(w, r, mapPasswordErr(errWrongCurrentPassword))
		return
	}

	if strings.TrimSpace(req.Email) == "" {
		if err := s.store.SetRecoveryEmail(ctx, nil, user.ID, ""); err != nil {
			httpx.Fail(w, r, mapDomainErr(err))
			return
		}
		_ = s.store.Audit(ctx, nil, auditEntry(c.Subject, c.Tenant, "user.recovery_email.removed", "", r))
		httpx.JSON(w, r, http.StatusOK, map[string]any{"recovery_email": ""})
		return
	}
	addr, err := mail.ParseAddress(strings.TrimSpace(req.Email))
	if err != nil || addr.Name != "" {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("The recovery email is not a valid address."))
		return
	}
	email := strings.ToLower(addr.Address)
	fuera, err := s.recuperacionFueraDeSytue(ctx, user, email)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrUnavailable.Wrap(err))
		return
	}
	if !fuera {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("The recovery email must be outside Sytue."))
		return
	}
	if err := s.sendEmailLink(ctx, user.ID, email, store.VerifyRecovery); err != nil {
		s.log.ErrorContext(ctx, "enviar la confirmación del correo de recuperación falló", "error", err)
		httpx.Fail(w, r, httpx.ErrUnavailable.WithMessage("The confirmation email could not be sent."))
		return
	}
	_ = s.store.Audit(ctx, nil, auditEntry(c.Subject, c.Tenant, "user.recovery_email.verification_sent", "", r))
	httpx.JSON(w, r, http.StatusAccepted, map[string]any{"pending": email})
}

// recuperacionFueraDeSytue dice si una dirección sirve como correo de recuperación.
// Es para cuando no se puede entrar en Sytue, así que no sirve ni el propio correo de
// acceso ni nada que reciba Sytue Mail: el dominio de la suite, el subdominio de una
// organización (acme.sytue.eu) o un dominio propio alojado aquí, aunque el buzón sea
// de la misma persona. Ese enlace llegaría a un buzón que sin entrar no se lee, y
// `recoverable_without_signin` diría que sí se recupera.
func (s *Server) recuperacionFueraDeSytue(ctx context.Context, u domain.User, email string) (bool, error) {
	if strings.EqualFold(strings.TrimSpace(email), strings.TrimSpace(u.Email)) {
		return false, nil
	}
	en, err := s.correosDeSytue(ctx, email)
	if err != nil {
		return false, err
	}
	return !en[0], nil
}

// recuperableSinEntrar dice si «olvidé mi contraseña» le devuelve el acceso a quien
// no puede entrar: es lo que `GET /me` publica como `recoverable_without_signin`
// para que la revisión de Mi cuenta, los «Primeros pasos» del portal y los del Hub
// avisen a quien se quedaría fuera. Cuenta cualquiera de estas tres cosas:
//
//   - no tiene contraseña (solo SSO): no hay nada que olvidar;
//   - su correo de acceso está fuera de Sytue: el enlace llega a un buzón que se
//     abre sin haber entrado;
//   - tiene un correo de recuperación (solo se fija tras confirmar el enlace,
//     fijarCorreoDeRecuperacion) y TAMBIÉN está fuera de Sytue. El PUT ya no admite
//     uno de Sytue, pero los puestos antes sí se admitían: un buzón de una
//     organización de la propia persona, que confirmó leyéndolo con la sesión
//     abierta. Ese no se lee sin entrar, y contarlo callaba el aviso.
//
// `accesoEnSytue` y `recuperacionEnSytue` dicen si Sytue Mail recibe esas
// direcciones (correosDeSytue). Una dirección vacía no recibe nada, así que no cuenta.
//
// El MÓVIL NO cuenta, aunque desde el ADR 0041 todas las altas lo tengan: sirve
// para entrar, no para recuperar la contraseña, porque la recuperación por SMS se
// descartó por el duplicado de SIM. Contarlo daba por recuperable a toda cuenta
// nueva y el aviso no le salía a nadie.
//
// Una PASSKEY sí devuelve el acceso (entra sin contraseña), pero no entra aquí: el
// cliente ya la sabe por `/webauthn/credentials` y la junta con este campo. Da el
// ACCESO; abrir los datos cifrados es otra cosa, solo con PRF (ADR 0084).
func recuperableSinEntrar(u domain.User, accesoEnSytue, recuperacionEnSytue bool) bool {
	if u.PasswordHash == "" {
		return true
	}
	acceso := strings.TrimSpace(u.Email) != "" && !accesoEnSytue
	recuperacion := strings.TrimSpace(u.RecoveryEmail) != "" && !recuperacionEnSytue
	return acceso || recuperacion
}

// enDominioDeLaSuite dice si la dirección es del dominio de la suite o de uno de sus
// subdominios (los de organización, acme.sytue.eu). Sin dominio configurado, nada lo
// es: con un dominio vacío, «termina en "."» lo cumpliría cualquiera.
func enDominioDeLaSuite(addr, dominio string) bool {
	addr, dominio = strings.ToLower(strings.TrimSpace(addr)), strings.ToLower(dominio)
	if dominio == "" {
		return false
	}
	return strings.HasSuffix(addr, "@"+dominio) || strings.HasSuffix(addr, "."+dominio)
}

// recuperableSinEntrarDe es recuperableSinEntrar con las direcciones resueltas, el
// correo de acceso y el de recuperación a la vez. Sin contraseña no pregunta nada, y
// con todo en el dominio de la suite tampoco: `GET /me` se pide en cada carga de Mi
// cuenta y del portal.
func (s *Server) recuperableSinEntrarDe(ctx context.Context, u domain.User) (bool, error) {
	if u.PasswordHash == "" {
		return true, nil
	}
	en, err := s.correosDeSytue(ctx, u.Email, u.RecoveryEmail)
	if err != nil {
		return false, err
	}
	return recuperableSinEntrar(u, en[0], en[1]), nil
}

// correosDeSytue dice, para cada dirección y en el mismo orden, si el enlace de
// reseteo que va ahí cae en Sytue Mail: por el dominio de la suite, sin preguntar a
// nadie, o porque Sytue Mail la recibe (un buzón o alias de una organización, o un
// dominio propio verificado: store.EnSytueMail). Las vacías no se preguntan y salen
// «no»: no reciben nada, ni dentro ni fuera, y recuperableSinEntrar no las cuenta.
// Solo va a la base lo que queda, en una sola consulta.
func (s *Server) correosDeSytue(ctx context.Context, addrs ...string) ([]bool, error) {
	out := make([]bool, len(addrs))
	var preguntar []string
	var donde []int
	for i, a := range addrs {
		switch {
		case strings.TrimSpace(a) == "":
		case enDominioDeLaSuite(a, suiteDomain(s.cfg.Issuer)):
			out[i] = true
		default:
			preguntar, donde = append(preguntar, a), append(donde, i)
		}
	}
	if len(preguntar) == 0 {
		return out, nil
	}
	en, err := s.store.EnSytueMail(ctx, preguntar...)
	if err != nil {
		return nil, err
	}
	for j, i := range donde {
		out[i] = en[j]
	}
	return out, nil
}

// fijarCorreoDeRecuperacion pone el correo ya confirmado. ErrConflict si esa
// dirección ya da acceso a OTRA cuenta: como buzón o correo de acceso (que
// ganan en el login, ver userByLogin) o como recuperación de otra persona.
func (s *Server) fijarCorreoDeRecuperacion(ctx context.Context, q pg.Querier, userID, email string) error {
	otro, err := s.store.GetUserByAddress(ctx, email)
	switch {
	case err == nil && otro.ID != userID:
		return domain.ErrConflict
	case err != nil && !errors.Is(err, domain.ErrNotFound):
		return err
	}
	return s.store.SetRecoveryEmail(ctx, q, userID, email)
}
