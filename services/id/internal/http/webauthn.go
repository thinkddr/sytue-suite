// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/logsafe"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
	"git.sytue.eu/sytue/one/services/id/internal/webauthn"
)

// webauthnUser resuelve de quién es la petición de passkeys, que llega por dos
// vías: el Bearer de la API (/api/v1/me/webauthn/…) y la cookie de sesión de la
// pantalla «Mi cuenta» (/account/passkeys/…). El registro es idéntico en ambas
// —mismo reto, misma attestation, mismo almacenamiento—, así que comparten
// handler en vez de mantener dos copias de la verificación WebAuthn.
//
// La vía cookie EXIGE un Origin permitido, y aquí sí que tiene que estar
// presente: estas rutas solo se invocan por fetch desde nuestra propia página,
// y un navegador siempre manda Origin en un fetch. Un POST sin Origin no puede
// venir del flujo legítimo, así que se rechaza en lugar de asumir —como sí hace
// sameOrigin para los formularios navegacionales, donde Chrome lo omite.
func (s *Server) webauthnUser(r *http.Request) (string, bool) {
	subject, _, ok := s.webauthnIdentidad(r)
	return subject, ok
}

// webauthnIdentidad es webauthnUser con CUÁNDO se identificó la persona: el
// `auth_time` del Bearer o el de la sesión de la cookie, que no se renueva al usarla.
func (s *Server) webauthnIdentidad(r *http.Request) (string, time.Time, bool) {
	if c, ok := claimsFrom(r.Context()); ok {
		return c.Subject, c.AuthTime, true
	}
	sess, ok := s.currentSession(r)
	if !ok {
		return "", time.Time{}, false
	}
	if o := r.Header.Get("Origin"); o == "" || !originAllowed(o, s.cfg.RPOrigins) {
		slog.WarnContext(r.Context(), "passkeys: origen rechazado", "origin", logsafe.Text(o))
		return "", time.Time{}, false
	}
	return sess.UserID, sess.AuthTime, true
}

// errPasskeyReautenticar: dar de alta o quitar una passkey sin haberse identificado
// hace poco. Código propio para que la interfaz mande a volver a entrar en vez de
// enseñar «no se pudo».
var errPasskeyReautenticar = httpx.ErrForbidden.WithCode("passkey_reauth").
	WithMessage("Adding or removing a passkey needs a fresh sign-in.")

// verjaPasskeys es LA regla para empezar el alta de una passkey o quitarla, sin la
// vía por la que llega la identificación: la usan la API y las rutas de /account
// (webauthnUserReciente) y el formulario de baja de /account (handlePasskeyDelete),
// para que no puedan divergir. Contesta errPasskeyReautenticar si quien llama no se
// ha identificado hace menos de frescuraStepUp. Acabar el alta tiene su margen
// (webauthnUserAcabandoAlta).
//
// Por qué. Con una sesión vieja robada bastaba para registrar una passkey propia,
// entrar con ella —sesión fresca y con `mfa`— y desde ahí empezar de cero, vaciar
// una bóveda o borrar la cuenta (hallazgo 41): las tres piden identificación
// reciente, y registrar la rodeaba. Quitar passkeys con la sesión sola retiraba los
// sobres que abren la clave de desbloqueo y obligaba a la persona a empezar de cero.
//
// Solo FRESCURA, no segundo factor: una cuenta con solo contraseña, o solo SSO,
// tiene que poder añadir su primera passkey justo después de entrar, y una que solo
// entra con passkey vuelve a entrar con ella y queda fresca. Nadie se queda sin
// salida: volver a entrar siempre lo arregla.
func verjaPasskeys(authTime, ahora time.Time) error {
	if !identificadoHacePoco(authTime, ahora) {
		return errPasskeyReautenticar
	}
	return nil
}

// webauthnUserReciente es webauthnUser para lo que cambia CON QUÉ se entra en la
// cuenta: empezar el alta de una passkey (begin) y quitarla. Aplica verjaPasskeys.
//
// El Bearer pasa la MISMA prueba con su `auth_time`. Lo necesita la app «Mi cuenta»,
// cuyo BFF reenvía el token y sabe pedir uno fresco (`reauth=1` → `max_age=0`). Un
// token sin `auth_time` —el de una impersonación (token_exchange.go), a propósito—
// no pasa nunca. El refresh conserva el `auth_time` de la sesión (token.go), así que
// renovar el token no lo hace pasar.
func (s *Server) webauthnUserReciente(r *http.Request) (string, error) {
	subject, authTime, ok := s.webauthnIdentidad(r)
	if !ok {
		return "", httpx.ErrUnauthorized
	}
	if err := verjaPasskeys(authTime, time.Now()); err != nil {
		return "", err
	}
	return subject, nil
}

// webauthnUserAcabandoAlta es la verja de finish: la misma identificación, con el
// margen del alta (identificadoParaAcabarElAlta) en vez de la ventana de begin.
//
// begin ya la pidió, y el reto que entrega solo lo tiene el navegador que lo pidió,
// vive cinco minutos y ConsumeChallenge lo ata a esta persona. Volver a exigir aquí
// la ventana de begin, contada desde el login, rechazaba la ceremonia de quien
// empezaba al minuto cuatro DESPUÉS de que el autenticador creara la credencial:
// una passkey fantasma en el selector del sistema (y sincronizada) que no abre nada.
// Se sigue mirando, con margen, para que un reto que se filtrara no le valga a una
// sesión de hace horas.
func (s *Server) webauthnUserAcabandoAlta(r *http.Request) (string, error) {
	subject, authTime, ok := s.webauthnIdentidad(r)
	if !ok {
		return "", httpx.ErrUnauthorized
	}
	if !identificadoParaAcabarElAlta(authTime, time.Now()) {
		return "", errPasskeyReautenticar
	}
	return subject, nil
}

// handleWebAuthnRegisterBegin inicia el registro de una passkey: genera el reto y
// devuelve PublicKeyCredentialCreationOptions (WebAuthn L2 §5.4).
func (s *Server) handleWebAuthnRegisterBegin(w http.ResponseWriter, r *http.Request) {
	subject, err := s.webauthnUserReciente(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	user, err := s.store.GetUserByID(r.Context(), subject)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}

	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	if err := s.store.InsertChallenge(r.Context(), nil, challenge, user.ID, "register", time.Now().Add(5*time.Minute)); err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}

	// Las que YA tiene, para que el autenticador no intente registrar otra vez la
	// misma. Sin esta lista, un dispositivo que ya guarda una passkey de esta
	// cuenta responde InvalidStateError y el alta falla SIEMPRE, sin más pista
	// que «no se pudo»: es la forma más común de que esto parezca roto cuando lo
	// que pasa es que ya estaba hecho. Un fallo al leerlas no impide registrar
	// —se pierde la protección contra duplicados, no el alta—.
	excluir := []map[string]any{}
	if yaTiene, e := s.store.ListCredentialsForUser(r.Context(), user.ID); e == nil {
		for _, c := range yaTiene {
			excluir = append(excluir, map[string]any{
				"type": "public-key",
				"id":   base64.RawURLEncoding.EncodeToString(c.CredID),
			})
		}
	} else {
		s.log.WarnContext(r.Context(), "passkeys: no se pudieron listar las existentes", "error", e)
	}

	b64 := base64.RawURLEncoding.EncodeToString
	opts := map[string]any{
		"challenge":          b64(challenge),
		"excludeCredentials": excluir,
		"rp":                 map[string]string{"id": s.cfg.RPID, "name": s.cfg.RPDisplayName},
		"user": map[string]string{
			"id":          b64([]byte(user.ID)),
			"name":        user.Email,
			"displayName": user.Name,
		},
		"pubKeyCredParams": []map[string]any{
			{"type": "public-key", "alg": -7},   // ES256
			{"type": "public-key", "alg": -257}, // RS256
		},
		"timeout":     300000,
		"attestation": "none",
		"authenticatorSelection": map[string]any{
			"residentKey":      "preferred",
			"userVerification": "preferred",
		},
	}
	httpx.JSON(w, r, http.StatusOK, opts)
}

// registerFinishRequest es el resultado de navigator.credentials.create() que el
// front reenvía (campos base64url).
type registerFinishRequest struct {
	ID                string `json:"id"`
	RawID             string `json:"rawId"`
	Type              string `json:"type"`
	Name              string `json:"name"`
	AttestationObject string `json:"attestationObject"`
	ClientDataJSON    string `json:"clientDataJSON"`
}

// handleWebAuthnRegisterFinish verifica la attestation y registra la passkey.
//
// La identificación se mira con el margen del alta (webauthnUserAcabandoAlta), no
// con la ventana de begin: la ceremonia que empezó a tiempo acaba aunque la cruce.
func (s *Server) handleWebAuthnRegisterFinish(w http.ResponseWriter, r *http.Request) {
	subject, err := s.webauthnUserAcabandoAlta(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	var req registerFinishRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}

	clientDataRaw, err := base64.RawURLEncoding.DecodeString(req.ClientDataJSON)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid clientDataJSON."))
		return
	}
	attObjRaw, err := base64.RawURLEncoding.DecodeString(req.AttestationObject)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid attestationObject."))
		return
	}

	// Validar clientDataJSON (tipo, reto, origen) — WebAuthn L2 §7.1.
	var cd webauthn.ClientData
	if err := json.Unmarshal(clientDataRaw, &cd); err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("clientData could not be parsed."))
		return
	}
	if cd.Type != "webauthn.create" {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Unexpected operation type."))
		return
	}
	challengeBytes, err := base64.RawURLEncoding.DecodeString(cd.Challenge)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("The challenge could not be decoded."))
		return
	}
	if !originAllowed(cd.Origin, s.cfg.RPOrigins) {
		httpx.Fail(w, r, httpx.ErrForbidden.WithMessage("Origin not allowed."))
		return
	}

	// Consumir el reto (atómico, un solo uso) y comprobar que es de este usuario.
	uid, purpose, err := s.store.ConsumeChallenge(r.Context(), nil, challengeBytes, time.Now())
	if err != nil || purpose != "register" || uid != subject {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid or expired challenge."))
		return
	}

	// Parsear attestationObject (CBOR) -> authData -> credential id + clave COSE.
	att, err := webauthn.ParseAttestationObject(attObjRaw)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("The attestation could not be parsed.").Wrap(err))
		return
	}
	// Verificar rpIdHash == SHA-256(rpId) y flags (UP + AT) — WebAuthn L2 §7.1.
	rpHash := sha256.Sum256([]byte(s.cfg.RPID))
	if !att.AuthData.RPIDHashEquals(rpHash[:]) {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("rpIdHash does not match."))
		return
	}
	if !att.AuthData.UserPresent() || !att.AuthData.HasAttestedCredential() {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid authenticator flags."))
		return
	}

	cred := domain.WebAuthnCredential{
		UserID:    subject,
		CredID:    att.AuthData.CredentialID,
		PublicKey: att.AuthData.COSEPublicKey,
		AAGUID:    att.AuthData.AAGUID,
		SignCount: att.AuthData.SignCount,
		Name:      req.Name,
	}
	codigos, err := s.registrarPasskey(r.Context(), cred)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(subject, "", "webauthn.credential.registered", "", r))
	s.avisarSeguridad(r.Context(), "", subject, "security.passkey.added", nil)
	out := map[string]any{
		"credential_id": base64.RawURLEncoding.EncodeToString(att.AuthData.CredentialID),
		"name":          defaultName(req.Name),
	}
	if len(codigos) > 0 {
		// Se devuelven UNA vez, como al activar el TOTP: solo se guarda su hash. Las
		// dos webs que dan de alta (alta.js en las páginas de Sytue ID y «Mi
		// cuenta») los enseñan antes de seguir.
		_ = s.store.Audit(r.Context(), nil, auditEntry(subject, "", "mfa.recovery_codes.first_passkey", "", r))
		out["recovery_codes"] = codigos
	}
	httpx.JSON(w, r, http.StatusCreated, out)
}

// codigosConLaPrimeraPasskey dice si dar de alta una passkey le da a la cuenta
// códigos de recuperación (D4, decisión del dueño), con lo que la cuenta tenía
// ANTES del alta: la primera passkey de quien entra por el SSO de su organización,
// sin contraseña de Sytue y sin aplicación de autenticación.
//
// Por qué. Registrar una passkey enciende el segundo paso, y quien entra por el SSO
// no tenía nada más con lo que darlo: el día que perdía la passkey, lo que pide
// identificarse otra vez (empezar de cero, vaciar una bóveda, soltar una fuente,
// borrar la cuenta, el Acceso Condicional) dependía de que administración ejecutara
// ResetUserMFA. El paso del segundo factor (/login/mfa) ya acepta un código de
// recuperación sin TOTP, así que con ellos la persona sale sola.
//
// Por qué solo ahí:
//   - Con TOTP la cuenta ya tiene sus códigos (activateTOTP), y un lote nuevo
//     invalidaría en silencio los que guardó.
//   - Sin SSO y sin contraseña la passkey es el PRIMER factor: un código completa el
//     segundo paso tras otro factor y no abre sesión por sí solo, así que no le
//     serviría de nada.
//   - Con contraseña la decisión no la cubre: su segundo paso solo por passkey sigue
//     como estaba (docs, roadmap).
//   - Con passkeys, la cuenta ya pasó por aquí: no es la primera.
//
// Los códigos no abren la clave de desbloqueo de los datos cifrados: no forman parte
// de ningún sobre (ADR 0084).
func codigosConLaPrimeraPasskey(antes store.FactoresDeEntrada) bool {
	return antes.ConSSO && !antes.ConContrasena && !antes.TOTP && antes.Passkeys == 0
}

// registrarPasskey guarda la passkey, enciende el segundo paso y, si toca
// (codigosConLaPrimeraPasskey), genera los códigos de recuperación, todo en una
// transacción: la passkey y sus códigos aparecen a la vez o ninguno. Devuelve los
// códigos en claro para enseñarlos una vez, o nil.
//
// Con la fila de la cuenta bloqueada antes de leer (BloquearFactores): dos altas a la
// vez verían las dos cero passkeys y darían dos lotes, y el segundo invalidaría el
// primero que la persona ya está guardando. Con el cerrojo, la segunda ve la primera.
func (s *Server) registrarPasskey(ctx context.Context, cred domain.WebAuthnCredential) ([]string, error) {
	var codigos []string
	err := s.store.InTx(ctx, func(q pg.Querier) error {
		codigos = nil
		if _, e := s.store.BloquearFactores(ctx, q, cred.UserID); e != nil {
			return e
		}
		antes, e := s.store.FactoresDe(ctx, q, cred.UserID)
		if e != nil {
			return e
		}
		if e := s.store.InsertCredential(ctx, q, cred); e != nil {
			return e
		}
		if e := s.store.SetMFAEnabled(ctx, q, cred.UserID, true); e != nil {
			return e
		}
		if !codigosConLaPrimeraPasskey(antes) {
			return nil
		}
		display, hashes, e := domain.NewRecoveryCodes()
		if e != nil {
			return e
		}
		if e := s.store.InsertRecoveryCodes(ctx, q, cred.UserID, hashes); e != nil {
			return e
		}
		codigos = display
		return nil
	})
	if err != nil {
		return nil, err
	}
	return codigos, nil
}

// handleWebAuthnList lista las passkeys del usuario.
func (s *Server) handleWebAuthnList(w http.ResponseWriter, r *http.Request) {
	subject, ok := s.webauthnUser(r)
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	creds, err := s.store.ListCredentialsForUser(r.Context(), subject)
	if err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	// `last_unlock_way` (D25): quitar ESTA passkey deja la clave de desbloqueo sin
	// nada que la abra (ultimaQueAbre), y «Mi cuenta» lo avisa antes. Solo con
	// `?unlock_ways=1`, que pide el BFF de «Mi cuenta»: esta lista la lee también la
	// portada del portal en cada carga (primeros-pasos.ts), que no lo necesita, y leer
	// los sobres ahí era una consulta más por carga. Si los sobres no se pueden leer, el
	// campo no va: sin él, «Mi cuenta» avisa como antes, al quitar la última passkey.
	conFormas := r.URL.Query().Get("unlock_ways") == "1"
	var (
		ultima    string
		errSobres error
	)
	if conFormas {
		var sobres []store.UnlockEnvelopeRow
		sobres, errSobres = s.store.UnlockEnvelopes(r.Context(), subject)
		ultima = ultimaQueAbre(sobres, creds)
	}
	out := make([]map[string]any, 0, len(creds))
	for _, cr := range creds {
		credID := base64.RawURLEncoding.EncodeToString(cr.CredID)
		item := map[string]any{
			// `id` ES EL UUID DE LA FILA, no el CredID de WebAuthn. Antes era el
			// segundo, y con él no se podía borrar nada: el borrado acota por
			// `webauthn_credentials.id`. Quien listara por esta API recibía
			// identificadores que ninguna otra ruta acepta. Nadie la consumía
			// todavía —lo comprobé—, así que se corrige en vez de arrastrarlo.
			// Es además el mismo criterio que `/me/devices/{id}` y `/me/sessions/{id}`.
			"id": cr.ID,
			// Y el de WebAuthn aparte, con su nombre: lo necesita el navegador para
			// excluir una llave ya registrada al dar de alta otra.
			"credential_id": credID,
			"name":          cr.Name,
			"created_at":    cr.CreatedAt,
			"last_used":     cr.LastUsedAt,
		}
		if conFormas && errSobres == nil {
			item["last_unlock_way"] = credID == ultima
		}
		out = append(out, item)
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"credentials": out})
}

func originAllowed(origin string, allowed []string) bool {
	for _, a := range allowed {
		if a == origin {
			return true
		}
	}
	return false
}

func defaultName(n string) string {
	if n == "" {
		return "Passkey"
	}
	return n
}
