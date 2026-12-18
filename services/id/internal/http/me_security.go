// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Ciclo de vida de credenciales self-service (API JSON, JWT bearer): cambio de
// contraseña, reset por admin y enrolamiento/desactivación de TOTP. Reusa la
// criptografía existente (Argon2id de domain, HMAC-SHA1 de totp) y la política de
// contraseñas de dominio; NUNCA se registra ni se refleja una contraseña, un
// secreto TOTP ni un código. La contrapartida no-JS (formularios de /account)
// vive en account_security.go y comparte este mismo núcleo.
package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/qr"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/store"
	"git.sytue.eu/sytue/one/services/id/internal/totp"
)

// errWrongCurrentPassword: la contraseña actual aportada no verifica (o la cuenta
// no tiene contraseña, p. ej. solo-SSO). Mensaje genérico al usuario.
var errWrongCurrentPassword = errors.New("id: contraseña actual incorrecta")

// Los dos 401 que dicen que lo tecleado no vale, con un código propio. `unauthorized`
// a secas es también lo que contesta el middleware a un token caducado, a una cuenta
// no activa o a una petición sin Bearer: con el mismo código, «Mi cuenta» no podía
// distinguirlos y a quien se le había caducado la sesión le decía que su contraseña
// no era correcta, y la reescribía hasta el 429. El estado sigue siendo 401 y el
// mensaje el mismo: quien solo mira el estado no nota nada.
var (
	errContrasenaIncorrecta = httpx.ErrUnauthorized.WithCode("wrong_password").
				WithMessage("The current password is not correct.")
	errPruebaDelSegundoFactor = httpx.ErrUnauthorized.WithCode("mfa_not_verified").
					WithMessage("Your identity could not be verified.")
)

// Cada negativa de la seguridad de la cuenta lleva su código (D25). Con los de httpx
// el mismo `conflict` era «ya está activa» al empezar el TOTP, «no hay alta en curso»
// al confirmarlo y «no está activa» al apagarlo, y «Mi cuenta» tenía que saber qué
// significaba en cada ruta copiando el mapa a mano de estos handlers. Con un código
// por motivo, la prueba `codigosDeSytueId.test.ts` de «Mi cuenta» une los de aquí con
// los que la web traduce, y falla si uno de los dos lados se queda atrás.
//
// El estado y el mensaje no cambian: quien solo los mira (ninguna app nativa lee
// estos códigos) sigue igual.
var (
	errTOTPYaActivo = httpx.ErrConflict.WithCode("totp_already_on").
			WithMessage("App verification is already on; turn it off before setting it up again.")
	errTOTPSinAlta = httpx.ErrConflict.WithCode("totp_no_setup").
			WithMessage("There is no verification setup in progress. Start again.")
	errTOTPCodigoMal = httpx.ErrBadRequest.WithCode("totp_code_wrong").
				WithMessage("That code is not correct. Check your device clock and try again.")
	errTOTPNoActivo = httpx.ErrConflict.WithCode("totp_not_on").
			WithMessage("App verification is not on.")
	errContrasenaPocoVariada = httpx.ErrBadRequest.WithCode("password_complexity").
					WithMessage("The password must include letters and at least one number.")
	errContrasenaDebil = httpx.ErrBadRequest.WithCode("password_weak").
				WithMessage("The password is shorter than the required minimum and must differ from the current one.")
	// errExigidoPorLaOrganizacion: apagar el último segundo paso (el TOTP o la última
	// passkey) a quien una política de su organización se lo exige (apagarSeNiega).
	// Lo leen también las apps nativas, que enseñan el mensaje tal cual: dice la salida.
	errExigidoPorLaOrganizacion = httpx.ErrConflict.WithCode("mfa_required_by_org").
					WithMessage("Your organization requires two-step verification, so you must keep a way to complete it. Set up an authenticator app or add another passkey first.")
)

// changeUserPassword es el núcleo del cambio de contraseña, compartido por el
// endpoint JSON (/api/v1/me/password) y el formulario de /account. Verifica la
// contraseña actual en tiempo constante (VerifyPassword), aplica la política de
// dominio a la nueva, la re-hashea con el MISMO algoritmo (Argon2id) y —clave— en
// la MISMA transacción revoca sesiones y refresh tokens para invalidar cualquier
// credencial robada (modelo Okta). keepSessionID != "" conserva esa sesión (el
// dispositivo desde el que se cambia, caso navegador); "" revoca TODAS (caso API
// bearer, sin sesión de navegador asociada). Devuelve cuántas sesiones cerró y el
// hash que puso, con el que se guarda después el sobre de la contraseña nueva
// (guardarSobreDeContrasena): si otro cambio llega entretanto, ese sobre no vale.
func (s *Server) changeUserPassword(r *http.Request, userID, current, newPassword, keepSessionID string) (revoked int, hash string, err error) {
	ctx := r.Context()
	user, err := s.store.GetUserByID(ctx, userID)
	if err != nil {
		return 0, "", err
	}
	// Sin hash (cuenta solo-SSO/MFA) no hay "contraseña actual" que cambiar.
	if user.PasswordHash == "" {
		return 0, "", errWrongCurrentPassword
	}
	ok, err := domain.VerifyPassword(current, user.PasswordHash)
	if err != nil {
		return 0, "", err
	}
	if !ok {
		return 0, "", errWrongCurrentPassword
	}
	policy, err := s.store.EffectivePasswordPolicyForUser(ctx, userID)
	if err != nil {
		return 0, "", err
	}
	if err := domain.ValidatePassword(policy, newPassword); err != nil {
		return 0, "", err
	}
	// La nueva debe diferir de la actual (higiene básica; ambas son entradas del
	// propio usuario, no hay canal de temporización que proteger).
	if newPassword == current {
		return 0, "", domain.ErrWeakPassword
	}
	hash, err = domain.HashPassword(newPassword)
	if err != nil {
		return 0, "", err
	}
	err = s.store.InTx(ctx, func(q pg.Querier) error {
		if e := s.store.SetPassword(ctx, q, userID, hash); e != nil {
			return e
		}
		var e error
		if keepSessionID != "" {
			revoked, e = s.store.RevokeOtherSessions(ctx, q, userID, keepSessionID)
		} else {
			revoked, e = s.store.RevokeAllUserSessions(ctx, q, userID)
		}
		return e
	})
	if err != nil {
		return 0, "", err
	}
	return revoked, hash, nil
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	// UnlockEnvelope es el sobre de la clave de desbloqueo cerrado en el navegador
	// con la contraseña nueva (ADR 0085). Opcional; se guarda solo si el cambio sale.
	UnlockEnvelope json.RawMessage `json:"unlock_envelope,omitempty"`
}

// handleMePassword — POST /api/v1/me/password — cambia la contraseña del usuario
// del access token. Revoca TODAS sus sesiones/refresh (el token bearer no lleva
// sesión de navegador que conservar); el access token vivo caduca solo y ya no
// se puede refrescar. Rate-limitado (ver Router).
func (s *Server) handleMePassword(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	var req changePasswordRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	revoked, hash, err := s.changeUserPassword(r, c.Subject, req.CurrentPassword, req.NewPassword, "")
	if err != nil {
		httpx.Fail(w, r, mapPasswordErr(err))
		if errors.Is(err, errWrongCurrentPassword) {
			_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, c.Tenant, "user.password.change_failed", "", r))
		}
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, c.Tenant, "user.password.changed", "", r))
	s.guardarSobreDeContrasena(r, c.Subject, c.Tenant, req.UnlockEnvelope, store.VigenciaDeContrasena{Hash: hash})
	s.avisarSeguridad(r.Context(), c.Tenant, c.Subject, "security.password.changed", nil)
	httpx.JSON(w, r, http.StatusOK, map[string]any{"sessions_revoked": revoked})
}

type adminSetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// handleAdminSetPassword — POST /api/v1/admin/users/{id}/password — un owner/admin
// fija una contraseña a un usuario de su organización (soporte / recuperación) y
// revoca sus sesiones. Deny-by-default: requireRole ya exige owner/admin, y
// adminMayManage añade las invariantes (no sobre uno mismo → usa /account; a un
// owner solo otro owner). El aislamiento por tenant lo garantiza adminTargetInOrg
// (el objetivo debe ser miembro de la org activa). La contraseña NO se audita.
func (s *Server) handleAdminSetPassword(w http.ResponseWriter, r *http.Request) {
	c, _ := claimsFrom(r.Context())
	org, id, mem, apiErr := s.adminTargetInOrg(r)
	if apiErr != nil {
		httpx.Fail(w, r, apiErr)
		return
	}
	if e := adminMayManage(c.Subject, id, c.Roles, mem.Role); e != nil {
		httpx.Fail(w, r, e)
		return
	}
	var req adminSetPasswordRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	policy, err := s.store.EffectivePasswordPolicyForUser(r.Context(), id)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	if err := domain.ValidatePassword(policy, req.NewPassword); err != nil {
		httpx.Fail(w, r, mapPasswordErr(err))
		return
	}
	hash, err := domain.HashPassword(req.NewPassword)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	var revoked int
	ctx := r.Context()
	err = s.store.InTx(ctx, func(q pg.Querier) error {
		if e := s.store.SetPassword(ctx, q, id, hash); e != nil {
			return e
		}
		var e error
		revoked, e = s.store.RevokeAllUserSessions(ctx, q, id)
		return e
	})
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, org.ID, "user.password.reset", id, r))
	s.avisarSeguridad(r.Context(), org.ID, id, "security.password.changed", nil)
	httpx.JSON(w, r, http.StatusOK, map[string]any{"id": id, "sessions_revoked": revoked})
}

// errSegundoFactorReautenticar: activar el TOTP o sacar códigos de recuperación sin
// haberse identificado hace poco. Código propio para que la interfaz mande a volver
// a entrar en vez de enseñar «no se pudo».
var errSegundoFactorReautenticar = httpx.ErrForbidden.WithCode("mfa_reauth").
	WithMessage("Setting up two-step verification or getting new recovery codes needs a fresh sign-in.")

// verjaSegundoFactor es LA regla para conseguir un segundo factor nuevo: empezar a
// activar el TOTP (enroll) o regenerar los códigos de recuperación. La usan la API
// y los formularios de /account. Confirmar el TOTP tiene el margen del alta
// (identificadoParaAcabarElAlta).
//
// Por qué. El paso del segundo factor (/login/mfa) abre una sesión NUEVA con `mfa`
// probando solo el código: es el step-up de la consola y del Acceso Condicional
// sobre la sesión que ya hay. Con una sesión vieja robada el código se conseguía
// sin tenerlo: se activaba un TOTP propio, o se sacaban códigos de recuperación
// nuevos, que ese paso acepta. Hasta la mig 0132 esa sesión salía además con
// `auth_time` de ahora, y con ella se registraba una passkey, se empezaba de cero
// o se borraba la cuenta: la frescura se fabricaba sin volver a identificarse.
// Ahora el paso conserva el `auth_time` de su origen (sesionTrasElCodigo), y
// conseguir el código pide lo mismo que lo que protege: las dos cosas a la vez,
// para que un fallo en una no reabra el camino.
//
// Solo FRESCURA, como las passkeys (verjaPasskeys): quien no tiene segundo factor
// tiene que poder activar el primero justo después de entrar, y volver a entrar
// siempre lo arregla. Desactivarlo sigue pidiendo el código o la contraseña
// (verifyTOTPDisable), que no da un factor nuevo a nadie.
func verjaSegundoFactor(authTime, ahora time.Time) error {
	if !identificadoHacePoco(authTime, ahora) {
		return errSegundoFactorReautenticar
	}
	return nil
}

// mfaIssuerLabel es el emisor visible del URI otpauth:// (nombre en la app
// autenticadora). Reusa el display name del Relying Party (WEBAUTHN_RP_DISPLAY_NAME).
func (s *Server) mfaIssuerLabel() string {
	if s.cfg.RPDisplayName != "" {
		return s.cfg.RPDisplayName
	}
	return "Sytue"
}

// handleMFATOTPEnroll — POST /api/v1/me/mfa/totp/enroll — genera un secreto TOTP
// (crypto/rand), lo guarda SIN confirmar y devuelve el otpauth:// URI + el secreto
// base32 para el QR / entrada manual. NO activa MFA todavía (eso lo hace confirm).
// Si ya hay un TOTP CONFIRMADO se rechaza (evita pisar el segundo factor vigente
// dejándolo sin confirmar, lo que bloquearía el login); para regenerar hay que
// desactivarlo antes. Un secreto pendiente anterior sí se sobreescribe (reinicio).
//
// Pide identificación reciente (verjaSegundoFactor), como el alta de una passkey.
func (s *Server) handleMFATOTPEnroll(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	if err := verjaSegundoFactor(c.AuthTime, time.Now()); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	user, err := s.store.GetUserByID(r.Context(), c.Subject)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	if _, err := s.store.GetTOTPSecret(r.Context(), user.ID); err == nil {
		httpx.Fail(w, r, errTOTPYaActivo)
		return
	} else if !errors.Is(err, domain.ErrNotFound) {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	secret, err := totp.GenerateSecret()
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if err := s.store.UpsertTOTPSecret(r.Context(), nil, user.ID, secret, false); err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(user.ID, c.Tenant, "mfa.totp.enroll_begin", "", r))
	uri := totp.ProvisioningURI(s.mfaIssuerLabel(), user.Email, secret)
	out := map[string]any{"otpauth_uri": uri, "secret": totp.EncodeSecret(secret)}
	// El QR ya pintado, como en /account: el codificador vive aquí (platform/pkg/qr,
	// clean-room y con tests) y llevarlo al navegador sería reimplementarlo o
	// añadir una dependencia para algo que ya está resuelto. Si no cabe se OMITE y
	// no se falla: la clave y el URI en texto siguen ahí y bastan para enrolar.
	//
	// PNG y no SVG: varios gestores de TOTP dejan «subir una imagen del código» y
	// filtran el selector por PNG/JPEG, donde un SVG ni aparece. Va como data URI
	// para que el cliente lo ponga en un <img> tal cual.
	if b, e := qr.PNG(uri); e == nil {
		out["qr_png"] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
	}
	httpx.JSON(w, r, http.StatusOK, out)
}

type totpConfirmRequest struct {
	Code string `json:"code"`
}

// handleMFATOTPConfirm — POST /api/v1/me/mfa/totp/confirm — valida un código
// contra el secreto PENDIENTE (misma validación que el login, totp.Validate) y,
// si es correcto, ACTIVA el TOTP (confirmed=true + mfa_enabled=true) en una tx.
//
// Pide la identificación con el margen del alta (identificadoParaAcabarElAlta):
// enroll ya pidió la reciente, y escanear el QR, o instalar antes la app, lleva su
// tiempo. Con la ventana de enroll, quien tardara recibiría el rechazo con la cuenta
// ya guardada en su app, una entrada que el servidor no conoce. Se mira, con margen,
// porque /account enseña el secreto pendiente a quien tenga la sesión.
func (s *Server) handleMFATOTPConfirm(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	if !identificadoParaAcabarElAlta(c.AuthTime, time.Now()) {
		httpx.Fail(w, r, errSegundoFactorReautenticar)
		return
	}
	var req totpConfirmRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	secret, err := s.store.GetPendingTOTPSecret(r.Context(), c.Subject)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.Fail(w, r, errTOTPSinAlta)
			return
		}
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if !totp.Validate(secret, req.Code, time.Now()) {
		_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, c.Tenant, "mfa.totp.confirm_failed", "", r))
		httpx.Fail(w, r, errTOTPCodigoMal)
		return
	}
	codes, sustituidos, err := s.activateTOTP(r, c.Subject)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, c.Tenant, "mfa.totp.enabled", "", r))
	s.avisarSeguridad(r.Context(), c.Tenant, c.Subject, "security.mfa.enabled", nil)
	// Los códigos de recuperación se devuelven UNA vez (el llamante los muestra y no
	// vuelven a poder consultarse: solo se guarda su hash).
	httpx.JSON(w, r, http.StatusOK, respuestaTOTPActivada(codes, sustituidos))
}

// respuestaTOTPActivada es la respuesta de la confirmación del TOTP. Con
// `replaced_recovery_codes` dice que el lote nuevo SUSTITUYE a uno que ya había:
// el de la primera passkey de una cuenta SSO (D4), que la persona pudo imprimir y
// guardar. Sin decirlo, esos códigos dejaban de valer en silencio y se descubría
// al ir a usarlos, que es justo cuando ya no queda otra forma de entrar.
func respuestaTOTPActivada(codes []string, sustituidos bool) map[string]any {
	out := map[string]any{"mfa_enabled": true, "recovery_codes": codes}
	if sustituidos {
		out["replaced_recovery_codes"] = true
	}
	return out
}

// activateTOTP marca confirmado el enrolamiento, eleva mfa_enabled y genera el lote
// de códigos de recuperación (de un solo uso), todo en una tx. Devuelve los códigos
// en claro para mostrarlos UNA sola vez (solo se persiste su hash), y si sustituyen
// a otros que ya había. Compartido por el endpoint JSON y el formulario de /account.
//
// Los que ya había son los de la primera passkey de una cuenta SSO (D4): el lote
// es uno por cuenta y el nuevo los borra. Se cuentan antes de la tx porque solo
// deciden un aviso; una carrera con otra alta a la vez dejaría sin aviso, no sin
// códigos.
func (s *Server) activateTOTP(r *http.Request, userID string) ([]string, bool, error) {
	display, hashes, err := domain.NewRecoveryCodes()
	if err != nil {
		return nil, false, err
	}
	ctx := r.Context()
	previos, err := s.store.CountRecoveryCodes(ctx, userID)
	if err != nil {
		return nil, false, err
	}
	err = s.store.InTx(ctx, func(q pg.Querier) error {
		if _, e := s.store.ConfirmTOTPSecret(ctx, q, userID); e != nil {
			return e
		}
		if e := s.store.SetMFAEnabled(ctx, q, userID, true); e != nil {
			return e
		}
		return s.store.InsertRecoveryCodes(ctx, q, userID, hashes)
	})
	if err != nil {
		return nil, false, err
	}
	return display, previos > 0, nil
}

// consumeRecoveryCode intenta gastar (un solo uso, atómico) un código de
// recuperación ya normalizado. Devuelve true si existía y se ha consumido. Se
// contrasta solo el hash (el código es de alta entropía: el timing del Index Scan
// no lo filtra), igual que los tokens de sesión/reseteo.
func (s *Server) consumeRecoveryCode(r *http.Request, userID, normalized string) bool {
	used, err := s.store.ConsumeRecoveryCode(r.Context(), nil, userID, domain.HashToken(normalized))
	return err == nil && used
}

// regenerateRecoveryCodes reemplaza los códigos de recuperación del usuario por un
// lote nuevo (invalidando los anteriores) y devuelve los nuevos en claro para
// mostrarlos una vez. El TOTP debe estar activo (lo garantiza el llamante).
func (s *Server) regenerateRecoveryCodes(r *http.Request, userID string) ([]string, error) {
	display, hashes, err := domain.NewRecoveryCodes()
	if err != nil {
		return nil, err
	}
	if err := s.store.InsertRecoveryCodes(r.Context(), nil, userID, hashes); err != nil {
		return nil, err
	}
	return display, nil
}

// handleMFARecoveryRegenerate — POST /api/v1/me/mfa/totp/recovery-codes — regenera
// los códigos de recuperación (exige TOTP activo) y los devuelve una vez. Los
// anteriores dejan de servir. Pide identificación reciente (verjaSegundoFactor).
func (s *Server) handleMFARecoveryRegenerate(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	if err := verjaSegundoFactor(c.AuthTime, time.Now()); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if _, err := s.store.GetTOTPSecret(r.Context(), c.Subject); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.Fail(w, r, errTOTPNoActivo)
			return
		}
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	codes, err := s.regenerateRecoveryCodes(r, c.Subject)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(c.Subject, c.Tenant, "mfa.totp.recovery_regenerated", "", r))
	httpx.JSON(w, r, http.StatusOK, map[string]any{"recovery_codes": codes})
}

type totpDisableRequest struct {
	Code     string `json:"code"`
	Password string `json:"password"`
}

// handleMFATOTPDisable — DELETE /api/v1/me/mfa/totp — desactiva el TOTP exigiendo
// una prueba de identidad: un código TOTP vigente O la contraseña de la cuenta
// (evita que una sesión secuestrada apague el segundo factor sin más). Solo baja
// mfa_enabled si NO quedan passkeys WebAuthn (que también cumplen el segundo paso);
// si las hay, se conserva, y la respuesta lo dice (`mfa_enabled`).
func (s *Server) handleMFATOTPDisable(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFrom(r.Context())
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	var req totpDisableRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	user, err := s.store.GetUserByID(r.Context(), c.Subject)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	secret, err := s.store.GetTOTPSecret(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			httpx.Fail(w, r, errTOTPNoActivo)
			return
		}
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if !s.verifyTOTPDisable(user, secret, req) {
		_ = s.store.Audit(r.Context(), nil, auditEntry(user.ID, c.Tenant, "mfa.totp.disable_failed", "", r))
		httpx.Fail(w, r, errPruebaDelSegundoFactor)
		return
	}
	sigue, err := s.disableTOTP(r, user.ID)
	if errors.Is(err, errSegundoPasoObligatorio) {
		httpx.Fail(w, r, errExigidoPorLaOrganizacion)
		return
	}
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(user.ID, c.Tenant, "mfa.totp.disabled", "", r))
	if !sigue {
		s.avisarSeguridad(r.Context(), c.Tenant, user.ID, "security.mfa.disabled", nil)
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"mfa_enabled": sigue})
}

// verifyTOTPDisable confirma la identidad para desactivar el TOTP: un código
// vigente (comparación en tiempo constante en totp.Validate) o la contraseña de
// la cuenta (VerifyPassword). Basta con uno.
func (s *Server) verifyTOTPDisable(user domain.User, secret []byte, req totpDisableRequest) bool {
	if req.Code != "" && totp.Validate(secret, req.Code, time.Now()) {
		return true
	}
	if req.Password != "" && user.PasswordHash != "" {
		ok, err := domain.VerifyPassword(req.Password, user.PasswordHash)
		return err == nil && ok
	}
	return false
}

// disableTOTP borra el secreto TOTP y sus códigos de recuperación y deja mfa_enabled
// en lo que queda (store.RecalcularSegundoPaso), en una tx. Devuelve si el segundo
// paso sigue encendido. Si lo apagaría a quien su organización se lo exige, no hace
// nada y devuelve errSegundoPasoObligatorio (apagarSeNiega).
//
// Antes lo bajaba siempre, de cuando el paso del login solo aceptaba el código: hoy
// acepta también cualquier passkey (passkeyBlockHTML), así que quien tenía passkeys
// las seguía teniendo pero entraba sin segundo paso, y la tarjeta le decía que ya no
// tenía la verificación activada. Dejarlo encendido sin nada detrás sería el paso
// imposible, y eso es lo que el recálculo no permite.
func (s *Server) disableTOTP(r *http.Request, userID string) (bool, error) {
	ctx := r.Context()
	var sigue bool
	err := s.store.InTx(ctx, func(q pg.Querier) error {
		antes, e := s.store.BloquearFactores(ctx, q, userID)
		if e != nil {
			return e
		}
		if e := s.store.DeleteTOTPSecret(ctx, q, userID); e != nil {
			return e
		}
		// Los códigos de recuperación son un respaldo del segundo factor: sin TOTP no
		// tienen sentido y dejarlos sería un cabo suelto.
		if e := s.store.DeleteRecoveryCodes(ctx, q, userID); e != nil {
			return e
		}
		f, e := s.store.RecalcularSegundoPaso(ctx, q, userID)
		if e != nil {
			return e
		}
		if e := apagarSeNiega(antes, f, func() (bool, error) { return s.segundoPasoExigido(ctx, userID) }); e != nil {
			return e
		}
		sigue = f.SegundoPaso()
		return nil
	})
	return sigue, err
}

// passwordErrMsg da el aviso del error de política en el idioma de la persona,
// distinguiendo el requisito incumplido sin filtrar la contraseña. Usado por los
// flujos HTML de invitación y reset. Antes devolvía uno en inglés y otro en
// castellano, fuera cual fuera el idioma de la página.
func passwordErrMsg(loc string, err error) string {
	if errors.Is(err, domain.ErrPasswordComplexity) {
		return i18n.T(loc, "password.complexity")
	}
	return i18n.T(loc, "password.too_short")
}

// mapPasswordErr traduce los errores del cambio/reset de contraseña a HTTP. La
// contraseña actual incorrecta es 401 con su código (errContrasenaIncorrecta); la
// política, 400 con el suyo (errContrasenaPocoVariada, errContrasenaDebil).
func mapPasswordErr(err error) error {
	switch {
	case errors.Is(err, errWrongCurrentPassword):
		return errContrasenaIncorrecta
	case errors.Is(err, domain.ErrPasswordComplexity):
		return errContrasenaPocoVariada
	case errors.Is(err, domain.ErrWeakPassword):
		return errContrasenaDebil
	default:
		return mapDomainErr(err)
	}
}
