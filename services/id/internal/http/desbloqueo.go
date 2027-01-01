// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

// El desbloqueo del cifrado con el inicio de sesión de Sytue ID (ADR 0084 y 0085).
//
// La persona solo mete su contraseña (o usa su passkey) aquí. La página de inicio
// de sesión deriva EN EL NAVEGADOR la KEK de su sobre (e2e/login.js); al acabar la
// autorización, en lugar de redirigir, este servicio pinta el RELEVO
// (e2e/relay.js), que abre el sobre en el navegador y deja la clave de desbloqueo
// en el almacén de este origen como CryptoKey no extraíble (ADR 0085); las apps web
// le piden al PUENTE (e2e/bridge.js) que abra o cierre con ella el envoltorio de su
// cuenta, sin recibirla nunca, y las nativas la reciben cifrada para su clave
// efímera en la URL de vuelta.
//
// Lo que ve este servidor: la sal pública, los sobres (texto cifrado que no puede
// abrir) y la contraseña al comprobarla, como siempre. Lo que NO ve: la KEK, la
// salida PRF de la passkey ni la clave de desbloqueo. El relevo solo se pinta si
// la app lo pide (`sytue_unlock=1` o `sytue_unlock_key`): el resto de clientes y
// de pruebas siguen recibiendo la redirección de siempre.

import (
	"context"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	pcfg "git.sytue.eu/sytue/one/platform/pkg/config"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

var (
	//go:embed e2e/comun.js
	e2eComunJS string
	//go:embed e2e/login.js
	e2eLoginJS string
	//go:embed e2e/relay.js
	e2eRelayJS string
	//go:embed e2e/bridge.js
	e2eBridgeJS string
	//go:embed e2e/passkey.js
	e2ePasskeyJS string
	//go:embed e2e/cuenta.js
	e2eCuentaJS string
	// e2eArgon2JS es la compilación de Argon2id de hash-wasm 4.12.0 (MIT), la misma
	// versión que usan las apps web (packages/offline). Va copiada porque este
	// servicio no tiene paso de empaquetado; la prueba
	// packages/offline/src/matrix/sytue-id-pages.test.ts falla si deja de ser byte a
	// byte la de node_modules.
	//go:embed e2e/argon2.umd.min.js
	e2eArgon2JS string
)

// e2eScriptsLogin son los guiones del desbloqueo de la página de inicio de sesión:
// Argon2id solo donde hay contraseña que derivar.
func e2eScriptsLogin(conContrasena bool) string {
	out := ""
	if conContrasena {
		out += `<script>` + e2eArgon2JS + `</script>`
	}
	return out + `<script>` + e2eComunJS + `</script><script>` + e2eLoginJS + `</script>`
}

// cspConWasm es la CSP de la página de inicio de sesión: la de siempre más
// 'wasm-unsafe-eval', que deja COMPILAR WebAssembly (el Argon2id) y nada más: un
// guion que no esté en la lista de hashes sigue sin ejecutarse.
func cspConWasm(w http.ResponseWriter) {
	h := w.Header()
	if csp := h.Get("Content-Security-Policy"); csp != "" && !strings.Contains(csp, "'wasm-unsafe-eval'") {
		h.Set("Content-Security-Policy", strings.Replace(csp, "script-src ", "script-src 'wasm-unsafe-eval' ", 1))
	}
}

// unlockSaltRequest es el cuerpo de /login/unlock/salt.
type unlockSaltRequest struct {
	Email string `json:"email"`
}

// handleUnlockSalt — POST /login/unlock/salt — la sal pública con la que la página
// de inicio de sesión deriva la KEK antes de enviar la contraseña. Contesta lo
// mismo exista o no la cuenta (una sal estable por dirección), así que no sirve
// para saber quién tiene cuenta.
func (s *Server) handleUnlockSalt(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(r) {
		httpx.Fail(w, r, httpx.ErrForbidden.WithMessage("Origen no permitido."))
		return
	}
	var req unlockSaltRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	login := domain.NormalizeLogin(req.Email)
	if login == "" {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	var kdf recoverywrap.KDF
	if user, err := s.userByLogin(r.Context(), login); err == nil && user.Active() {
		k, _, _, err := s.unlockKDF(r, user.ID)
		if err != nil {
			httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
			return
		}
		kdf = k
	} else {
		kdf = s.saltKDF("login", login)
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"kdf": kdf})
}

// saltKDF son los parámetros por defecto con una sal derivada de la KEK del
// servicio: la de quien aún no tiene sobre y la de una dirección sin cuenta.
func (s *Server) saltKDF(tipo, valor string) recoverywrap.KDF {
	mac := hmac.New(sha256.New, s.unlockSaltKey)
	mac.Write([]byte(tipo + "\x00" + valor))
	return recoverywrap.KDF{
		Alg: recoverywrap.AlgArgon2id, Memory: recoverywrap.DefaultMemoryKiB,
		Time: recoverywrap.DefaultTime, Threads: recoverywrap.DefaultThreads,
		Salt: mac.Sum(nil)[:16],
	}
}

// unlockKDF son los parámetros del sobre de contraseña de la persona (o los que
// tendrá, si aún no lo tiene), sus sobres válidos y la huella de su clave.
func (s *Server) unlockKDF(r *http.Request, userID string) (recoverywrap.KDF, []recoverywrap.Envelope, string, error) {
	rows, err := s.store.UnlockEnvelopes(r.Context(), userID)
	if err != nil {
		return recoverywrap.KDF{}, nil, "", err
	}
	kdf, out, hint := s.sobresDeLaPersona(userID, rows)
	return kdf, out, hint, nil
}

// sobresDeLaPersona lee las filas de sus sobres: los parámetros del de contraseña,
// los que se pueden abrir y la huella (base64) de la clave que cierran.
//
// La huella sale de TODAS las filas, también de la lápida que deja borrar la última
// passkey con sobre (store.DeleteCredentialForUser): sin ella el relevo creería que
// la cuenta nunca tuvo clave y crearía otra en silencio, y lo cerrado con la de
// antes no volvería a abrirse. Con la huella, un navegador que aún la tiene la
// conserva y vuelve a cerrar el sobre, y uno que no, ofrece empezar de cero tras
// confirmar.
func (s *Server) sobresDeLaPersona(userID string, rows []store.UnlockEnvelopeRow) (recoverywrap.KDF, []recoverywrap.Envelope, string) {
	kdf := s.saltKDF("user", userID)
	var out []recoverywrap.Envelope
	hint := ""
	for _, row := range rows {
		hint = row.Hint
		var e recoverywrap.Envelope
		if json.Unmarshal(row.Envelope, &e) != nil || e.Validate() != nil {
			continue
		}
		e.UpdatedAt = row.UpdatedAt.UTC().Format(time.RFC3339)
		out = append(out, e)
		if e.Kind == recoverywrap.KindPassword {
			kdf = e.KDF
		}
	}
	return kdf, out, hint
}

// unlockEnvelopePut es el cuerpo de PUT /e2e/envelopes. `sub` es la persona para
// la que el navegador cerró el sobre (va en su AAD): si no es la de la sesión, el
// sobre no abriría nunca y sustituiría a uno bueno, así que se rechaza.
type unlockEnvelopePut struct {
	Envelope json.RawMessage `json:"envelope"`
	Reset    bool            `json:"reset"`
	Sub      string          `json:"sub"`
}

// errEmpezarDeCeroReautenticar: empezar de cero sin identificación reciente. El
// relevo vuelve a la app sin desbloquear; entrar otra vez lo vuelve a ofrecer.
var errEmpezarDeCeroReautenticar = httpx.ErrForbidden.WithCode("unlock_reset_reauth").
	WithMessage("Starting over needs a fresh sign-in.")

// errEmpezarDeCeroVerificar: la cuenta tiene segundo factor y esta sesión no lo
// acredita: entró por el SSO de su organización, con la contraseña sola o con una
// llave sin PIN (`webauthn` a secas; registrar cualquier passkey activa el MFA).
// Hace falta una passkey que verifique (PIN, huella, cara) o el código. «Volver a
// entrar» (relevoSalidas.Reentrar) lleva la marca de reidentificación, así que tras
// el SSO pide el código en vez de dar otra sesión igual. Es la misma regla que
// vaciar una bóveda (identificacionRecienteDelToken), que es lo siguiente que la
// persona hará.
var errEmpezarDeCeroVerificar = httpx.ErrForbidden.WithCode("unlock_reset_verify").
	WithMessage("Starting over needs a sign-in that verifies you.")

// porQueNoEmpezarDeCero dice si esta sesión puede empezar de cero y, si no, qué le
// falta, para que el relevo diga la salida en vez de volver a la app sin nada. La
// regla es identificacionReciente; aquí solo se separa la parte que se arregla
// volviendo a entrar (la frescura) de la que no (el segundo factor verificado).
func porQueNoEmpezarDeCero(sess domain.Session, u domain.User) error {
	if identificacionReciente(sess, u) {
		return nil
	}
	recien := sess
	recien.AuthTime = time.Now()
	if identificacionReciente(recien, u) {
		return errEmpezarDeCeroReautenticar
	}
	return errEmpezarDeCeroVerificar
}

// passkeyDeLaPersona: un sobre de passkey tiene que ser de una passkey suya.
func (s *Server) passkeyDeLaPersona(ctx context.Context, userID, credID string) error {
	creds, err := s.store.ListCredentialsForUser(ctx, userID)
	if err != nil {
		return httpx.ErrInternal.Wrap(err)
	}
	for _, c := range creds {
		if b64u.EncodeToString(c.CredID) == credID {
			return nil
		}
	}
	return httpx.ErrBadRequest.WithMessage("Unknown passkey.")
}

// vigenciaDelSobre es con qué se guarda un sobre de `kind` que manda la sesión
// `sesionID` de `u`: el de contraseña, con la contraseña que la cuenta tenía al
// llegar la petición (store.VigenciaDeContrasena); el de passkey, sin nada.
func vigenciaDelSobre(kind string, u domain.User, sesionID string) *store.VigenciaDeContrasena {
	if kind != recoverywrap.KindPassword {
		return nil
	}
	return &store.VigenciaDeContrasena{Hash: u.PasswordHash, SesionID: sesionID}
}

// handleUnlockEnvelopePut — PUT /e2e/envelopes — guarda el sobre que el relevo
// acaba de cerrar en el navegador. Solo con la sesión de esta persona y desde este
// mismo origen; solo comprueba la forma (no lo puede abrir). Un sobre de passkey
// tiene que ser de una passkey suya.
func (s *Server) handleUnlockEnvelopePut(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Sec-Fetch-Site") != "same-origin" && !s.sameOrigin(r) {
		httpx.Fail(w, r, httpx.ErrForbidden.WithMessage("Origen no permitido."))
		return
	}
	sess, ok := s.currentSession(r)
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnauthorized)
		return
	}
	// La cuenta al llegar la petición. Su contraseña es con la que se comprueba, al
	// guardar un sobre de contraseña, que nadie la cambió entretanto
	// (store.VigenciaDeContrasena): el sobre lo cerró este navegador con la que conocía.
	u, err := s.store.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	var req unlockEnvelopePut
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if req.Sub != "" && req.Sub != sess.UserID {
		httpx.Fail(w, r, httpx.ErrForbidden.WithMessage("Envelope for another person."))
		return
	}
	var e recoverywrap.Envelope
	if json.Unmarshal(req.Envelope, &e) != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	e.UpdatedAt = ""
	if e.Validate() != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("Invalid envelope."))
		return
	}
	if e.Kind == recoverywrap.KindPasskey {
		if err := s.passkeyDeLaPersona(r.Context(), sess.UserID, e.CredentialID); err != nil {
			httpx.Fail(w, r, err)
			return
		}
	}
	raw, err := json.Marshal(e)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal.Wrap(err))
		return
	}
	// Empezar de cero retira todos los sobres, también los de passkeys que aún abrían
	// la clave, y lo cerrado con la clave anterior (las bóvedas de Drive y Mail) ya no
	// se abre: lo que queda es vaciarlas. Cuesta lo mismo que vaciar una bóveda o
	// borrar la cuenta: identificación reciente, con el segundo factor si la cuenta lo
	// tiene. Con solo la sesión, una robada o compartida bastaba para hacerlo.
	if req.Reset {
		if err := porQueNoEmpezarDeCero(sess, u); err != nil {
			httpx.Fail(w, r, err)
			return
		}
	}
	hint := base64.StdEncoding.EncodeToString(e.Hint)
	if err := s.store.PutUnlockEnvelope(r.Context(), sess.UserID, e.Kind, e.CredentialID, hint, raw, req.Reset,
		vigenciaDelSobre(e.Kind, u, sess.ID)); err != nil {
		httpx.Fail(w, r, mapDomainErr(err))
		return
	}
	action := "e2e.unlock.envelope"
	if req.Reset {
		action = "e2e.unlock.reset"
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(sess.UserID, sess.OrgID, action, e.Kind, r))
	w.WriteHeader(http.StatusNoContent)
}

// guardarSobreDeContrasena guarda, tras un cambio de contraseña que YA salió bien,
// el sobre que el navegador cerró con la contraseña nueva (ADR 0085): así la nueva
// desbloquea desde ya en cualquier dispositivo, sin esperar al siguiente inicio de
// sesión. Lo hace la página donde se cambia (o el puente de «Mi cuenta»), que solo
// lo cierra si la contraseña actual abre el sobre vigente. Aquí solo se comprueba la
// forma: un sobre de otra clave (otra huella) lo rechaza el almacén, y un fallo no
// deshace el cambio de contraseña (el sobre se rehará al entrar, como antes).
//
// El cambio de hash ya marcó caducado el sobre de antes (store.SetPassword, mig
// 0135), y guardarlo aquí quita la marca: cambiar la contraseña sabiendo la actual no
// lo deja marcado. Sin sobre nuevo (el navegador no pudo cerrarlo, o el cliente no lo
// manda) la marca se queda, porque el de antes solo abre con la contraseña anterior.
//
// `vigencia` lleva el hash que acaba de poner ESTE cambio y la sesión que se conserva
// (vacía por la API): si otro cambio llegó entretanto, el sobre se guarda marcado,
// porque se cerró con una contraseña que ya no es la de la cuenta.
func (s *Server) guardarSobreDeContrasena(r *http.Request, userID, orgID string, raw []byte, vigencia store.VigenciaDeContrasena) {
	if len(raw) == 0 {
		return
	}
	var e recoverywrap.Envelope
	if json.Unmarshal(raw, &e) != nil {
		return
	}
	e.UpdatedAt = ""
	if e.Validate() != nil || e.Kind != recoverywrap.KindPassword {
		return
	}
	out, err := json.Marshal(e)
	if err != nil {
		return
	}
	hint := base64.StdEncoding.EncodeToString(e.Hint)
	if err := s.store.PutUnlockEnvelope(r.Context(), userID, e.Kind, "", hint, out, false, &vigencia); err != nil {
		s.log.WarnContext(r.Context(), "desbloqueo: el sobre de la contraseña nueva no se guardó; se rehará al entrar", "error", err)
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(userID, orgID, "e2e.unlock.envelope", e.Kind, r))
}

// claveDeEntrega valida el `sytue_unlock_key` de una app nativa: un punto P-256
// sin comprimir en base64url. Una clave rota no pinta el relevo.
func claveDeEntrega(v string) bool {
	raw, err := base64.RawURLEncoding.DecodeString(v)
	if err != nil || len(raw) != 65 {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(raw)
	return err == nil
}

// quiereRelevo dice si esta autorización acaba en el relevo y con qué clave pública
// se le devuelve la clave de desbloqueo. Solo los clientes de la suite (sin
// organización): una app de terceros recibe la redirección de siempre.
//
// Una app WEB también puede traer clave (`sytue_unlock_key`): es la efímera de SU
// puente (bridge.js, `handoff`). Safari aparta lo que guarda un iframe por cada
// origen que lo incrusta, así que el puente de `calcus.sytue.eu` no ve lo que el
// relevo deja en `id.sytue.eu`; con la clave, el relevo se la devuelve cerrada para
// él, en el fragmento de la vuelta.
func quiereRelevo(req authzRequest, client domain.Client) (appKey string, ok bool) {
	if client.OrgID != "" {
		return "", false
	}
	conClave := req.UnlockKey != "" && claveDeEntrega(req.UnlockKey)
	if client.EsNativa() {
		if conClave {
			return req.UnlockKey, true
		}
		return "", false
	}
	if conClave && req.Unlock {
		return req.UnlockKey, true
	}
	return "", req.Unlock
}

// passkeyFirstCookie le dice a la página de inicio de sesión de ESTE navegador que
// quien entró aquí por última vez tiene una passkey que abre su cifrado: la próxima
// vez se le ofrece primero (ADR 0085). No identifica a nadie ni da acceso a nada:
// es una preferencia de presentación, HttpOnly y solo de este origen.
const passkeyFirstCookie = "sytue_passkey_first" //nolint:gosec // G101: es el NOMBRE de una cookie de presentación, no una credencial.

// recordarPasskeyPrimero la pone si la persona tiene un sobre de passkey y la quita
// si no. Entrar con la contraseña teniendo passkey no se bloquea: solo hace que la
// siguiente vez se ofrezca la passkey primero.
func (s *Server) recordarPasskeyPrimero(w http.ResponseWriter, envelopes []recoverywrap.Envelope) {
	conPasskey := false
	for _, e := range envelopes {
		conPasskey = conPasskey || e.Kind == recoverywrap.KindPasskey
	}
	c := &http.Cookie{ //nolint:gosec // G124: Secure es config (CookieSecure); HttpOnly y SameSite=Lax fijos.
		Name: secureCookieName(passkeyFirstCookie, s.cfg.CookieSecure), Path: "/",
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	}
	if conPasskey {
		c.Value, c.MaxAge = "1", 365*24*60*60
	} else {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

// passkeyPrimero dice si la página de inicio de sesión ofrece primero la passkey.
func (s *Server) passkeyPrimero(r *http.Request) bool {
	c, err := s.requestCookie(r, passkeyFirstCookie)
	return err == nil && c.Value == "1"
}

// relevoDatos es lo que el relevo necesita, en el propio documento. No lleva nada
// secreto: los sobres y su huella son públicos, y `next` es la redirección que se
// habría mandado.
type relevoDatos struct {
	Sub       string                  `json:"sub"`
	Next      string                  `json:"next"`
	AppKey    string                  `json:"app_key"`
	Envelopes []recoverywrap.Envelope `json:"envelopes"`
	Hint      string                  `json:"hint"`
	Salt      string                  `json:"salt"`
	Creds     []string                `json:"creds"`
	AuthAge   int64                   `json:"auth_age"`
	// Web: la vuelta es a una app web; la entrega (si hay clave) va en el fragmento.
	Web bool `json:"web"`
	// Login y Typed solo con la clave efímera de una app (el puente de una web, o la
	// entrega de una nativa): la autorización que obliga a teclear la clave, y si esta
	// ya viene de ella. Sin la clave en este navegador, el relevo la pide en el mismo
	// viaje en vez de volver sin nada.
	Login string `json:"login,omitempty"`
	Typed bool   `json:"typed,omitempty"`
}

// relevoSalidas es lo que la página enseña como salida y el guion no necesita leer.
type relevoSalidas struct {
	// Reentrar es esta misma autorización obligando a identificarse otra vez
	// (uriTecleada).
	Reentrar string
	// SinContrasena: la cuenta no tiene contraseña de Sytue (entra por SSO o solo con
	// passkeys).
	SinContrasena bool
	// AnadirPasskey (D4) es «Añadir una passkey» (altaDesdeElRelevo): solo cuando
	// esa passkey crearía la clave. Vacío, el aviso de siempre.
	AnadirPasskey string
	// ConPasskeys: la cuenta ya tiene alguna passkey. Entrar con ella sigue siendo
	// una salida (si da PRF, el relevo crea la clave con ella); sin ninguna, ese
	// enlace llevaba a otro SSO y al mismo aviso.
	ConPasskeys bool
}

// passkeyCreaLaPrimeraClave dice si una passkey crea la clave de desbloqueo de la
// cuenta al darse de alta (D4): solo si la cuenta no ha tenido nunca ninguna (sin
// huella: ni sobre ni lápida) y no tiene contraseña de Sytue, que es la cuenta que
// entra por el SSO de su organización. Con contraseña, la clave nace con su sobre
// de contraseña en el siguiente inicio de sesión con ella: si la creara la passkey,
// entrar con la contraseña en otro equipo encontraría la huella sin sobre de
// contraseña y acabaría en «empezar de cero». Con huella, la clave ya existe (o
// existió) y otra nueva no abriría lo cerrado con ella.
func passkeyCreaLaPrimeraClave(hint string, u domain.User) bool {
	return hint == "" && u.PasswordHash == ""
}

// altaDesdeElRelevo es el enlace «Añadir una passkey» del aviso del puente (D4), o
// "" si no toca: solo por GET (tras un POST la URL no lleva los parámetros) y solo
// si esa passkey crearía la clave (passkeyCreaLaPrimeraClave); con huella volvería
// al mismo aviso. Lleva a /e2e/passkey/nueva con la vuelta a esta misma
// autorización, no al destino: el código del destino caduca a los 60 s y ningún
// alta cabe ahí. La vuelta es la de quien se identifica (vueltaTrasIdentificarse):
// sin `prompt`, que pediría otro inicio de sesión, y sin un `max_age` corto, que
// tras una reidentificación mandaba a otro SSO completo; con la marca de
// reidentificación en su lugar si la autorización la llevaba o tenía `max_age`
// corto. La marca pide lo que le falte a la sesión (pideIdentificarseOtraVez): con
// una sesión de menos de cinco minutos, el segundo factor si la cuenta lo tiene y
// la sesión no lo acredita (la passkey recién creada sirve); con una más vieja
// —el alta se alargó, o la sesión ya era vieja—, volver a entrar, porque desde D20
// el paso del código conserva el `auth_time` de su origen y no la arreglaría.
func altaDesdeElRelevo(r *http.Request, u domain.User, hint string) string {
	if r.Method != http.MethodGet || !passkeyCreaLaPrimeraClave(hint, u) {
		return ""
	}
	return withReturnTo("/e2e/passkey/nueva", vueltaTrasIdentificarse(r))
}

// handleUnlockPasskeyNueva — GET /e2e/passkey/nueva?return_to=<url> — el alta de
// una passkey a la que lleva el aviso del puente de una cuenta sin clave y sin
// contraseña (D4). Es el bloque de «Mi cuenta», en el origen de Sytue ID, con las
// vueltas en el propio bloque: creada la passkey, a /e2e/passkey (que crea la clave
// con ella) y de ahí a `return_to`; sin PRF, a sí misma con el aviso. Sin sesión,
// al inicio de sesión de vuelta aquí. «Seguir sin desbloquear» está siempre: entrar
// en la app no depende del desbloqueo.
//
// `sub` (opcional) es la cuenta para la que se pide el alta: la pone el candado de una
// app nativa (auth.PeticionLogin.Cuenta), que abre esto en el navegador del sistema
// sin saber qué sesión tiene. Si es otra, la página no deja dar de alta nada y ofrece
// entrar con la de la app (otraCuentaEnElAlta).
func (s *Server) handleUnlockPasskeyNueva(w http.ResponseWriter, r *http.Request) {
	next := s.destinoDelAlta(r.URL.Query().Get("return_to"))
	cuenta := cuentaDelAlta(r.URL.Query().Get("sub"))
	sess, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, withReturnTo("/login/", urlDelAlta(next, cuenta)), http.StatusFound)
		return
	}
	if otraCuentaEnElAlta(cuenta, sess.UserID) {
		escribirPagina(w, http.StatusOK, paginaAltaDeOtraCuenta(i18n.From(r), urlDelAlta(next, cuenta)))
		return
	}
	// Si no se puede leer la cuenta, el texto de siempre: prometer que vuelve con
	// los datos abiertos solo cuando es verdad.
	primera := false
	if _, _, hint, err := s.unlockKDF(r, sess.UserID); err == nil {
		if u, err := s.store.GetUserByID(r.Context(), sess.UserID); err == nil {
			primera = passkeyCreaLaPrimeraClave(hint, u)
		}
	}
	escribirPagina(w, http.StatusOK, paginaPasskeyNueva(i18n.From(r), next, cuenta, primera, r.URL.Query().Get("pk") == "sinprf"))
}

// cuentaDelAlta es el `sub` de /e2e/passkey/nueva si tiene la forma de un id de
// cuenta, o "" (sin comprobación: lo de siempre, como el aviso del puente, que ya
// viene de la sesión). Uno mal formado no se toma por «otra cuenta», que no se podría
// arreglar entrando con ninguna.
func cuentaDelAlta(sub string) string {
	if _, err := uuid.Parse(sub); err != nil {
		return ""
	}
	return sub
}

// otraCuentaEnElAlta dice si el alta se pidió para una cuenta y el navegador tiene
// abierta otra. Sin esto, el candado de una app nativa con ana@empresa abría el alta
// en un navegador con la sesión de otra cuenta: la passkey se añadía a esa otra (le
// encendía el segundo paso y, siendo SSO, le daba códigos), sin que la página dijera
// de quién era, y la app volvía con los tokens de esa otra cuenta.
func otraCuentaEnElAlta(esperada, sesion string) bool {
	return esperada != "" && !strings.EqualFold(esperada, sesion)
}

// urlDelAlta es /e2e/passkey/nueva con su vuelta y, si la hay, la cuenta esperada: lo
// que enlazan sus propias salidas (entrar otra vez, el alta sin PRF) para no perderla.
func urlDelAlta(next, cuenta string) string {
	if cuenta == "" {
		return withReturnTo("/e2e/passkey/nueva", next)
	}
	return "/e2e/passkey/nueva?" + url.Values{"return_to": {next}, "sub": {cuenta}}.Encode()
}

// paginaAltaDeOtraCuenta es /e2e/passkey/nueva cuando el navegador tiene abierta otra
// cuenta que la de la app (otraCuentaEnElAlta): lo dice y lleva a entrar con la de la
// app, de vuelta aquí. Sin el bloque del alta y sin «Seguir sin desbloquear», que
// llevaría a la app con los tokens de la otra cuenta; para dejarlo, se cierra la
// pestaña y se cancela en la app.
func paginaAltaDeOtraCuenta(loc, aqui string) string {
	t := func(k string) string { return html.EscapeString(i18n.T(loc, k)) }
	body := alertHTML(i18n.T(loc, "e2e.passkey_other_account")) +
		`<a class="cta" href="` + html.EscapeString(withReturnTo("/login/", aqui)) + `">` + t("e2e.passkey_switch_account") + `</a>`
	return loginPage(loc, i18n.T(loc, "e2e.add_passkey"), body)
}

// paginaPasskeyNueva pinta /e2e/passkey/nueva. El texto depende de si la passkey
// creará la clave (`primera`) y de a dónde vuelve: «vuelves a la app con tus datos
// abiertos» solo si vuelve a una autorización de una app; con la vuelta en «Mi
// cuenta» (una vuelta ajena, o el alta sin PRF desde «Mi cuenta»), que la passkey
// crea la clave, sin prometer ninguna app. `sinPRF` es la vuelta de un alta cuyo
// autenticador no dio PRF. El aviso de volver a entrar (passkey_reauth) vuelve aquí.
// `cuenta` es la cuenta esperada (`sub`, vacía si el alta no la dice), que sus
// salidas conservan.
func paginaPasskeyNueva(loc, next, cuenta string, primera, sinPRF bool) string {
	t := func(k string) string { return html.EscapeString(i18n.T(loc, k)) }
	aqui := urlDelAlta(next, cuenta)
	sinprf := url.Values{"pk": {"sinprf"}, "return_to": {next}}
	if cuenta != "" {
		sinprf.Set("sub", cuenta)
	}
	noprf := "/e2e/passkey/nueva?" + sinprf.Encode()
	aviso := ""
	if sinPRF {
		aviso = alertHTML(i18n.T(loc, "e2e.passkey_no_prf"))
	}
	texto := "passkeys.hint"
	switch {
	case primera && vuelveAUnaAutorizacion(next):
		texto = "e2e.add_passkey_body"
	case primera:
		texto = "e2e.add_passkey_creates_key"
	}
	body := aviso +
		`<p class="sub">` + t(texto) + `</p>` +
		`<style>` + passkeysCSS + `</style>` +
		// Los códigos de la primera passkey de una cuenta SSO (bloqueCodigosDelAlta)
		// llevan la maqueta de los demás códigos; «Mi cuenta» ya trae esta hoja.
		`<style>` + securityCSS + `</style>` +
		bloqueAltaPasskey(loc, aqui, next, noprf) +
		// pk-skip: alta.js lo esconde mientras enseña los códigos de la primera passkey de
		// una cuenta SSO, que solo se ven esa vez (bloqueCodigosDelAlta).
		`<p class="alt" id="pk-skip"><a class="btn-link" href="` + html.EscapeString(seguirSinDesbloquear(next)) + `">` + t("e2e.continue") + `</a></p>` +
		`<script>` + e2eComunJS + `</script><script>` + passkeysScript + `</script>`
	return loginPage(loc, i18n.T(loc, "e2e.add_passkey"), body)
}

// paramTecleado marca la autorización que el propio relevo pide cuando no tiene
// nada que entregar: esa sí obliga a teclear la clave (`prompt=login`).
const paramTecleado = "sytue_unlock_typed"

// paramSinDesbloquear marca la autorización a la que lleva «Seguir sin
// desbloquear» desde el alta de una passkey (/e2e/passkey/nueva y /e2e/passkey):
// entregarCodigo redirige a la app sin pasar por el relevo. Es lo que hace el
// «Seguir sin desbloquear» del aviso del puente, que enlaza el destino con su
// código; estas páginas no pueden enlazarlo (el código caduca a los 60 s y el alta
// tarda más), así que enlazan la misma autorización con la marca, que emite otro.
//
// Sin ella, esa autorización volvía a correr el relevo sin clave en el navegador:
// el mismo aviso otra vez o, pasados dos minutos desde la identificación (el alta
// no la renueva), `login` y otro inicio de sesión completo antes del mismo aviso.
// Quitarle el relevo a una autorización no le da nada a nadie: el relevo solo
// entrega la clave.
//
// La misma clave, en el fragmento de la vuelta a una app web, le dice a su puerta
// que la persona eligió no desbloquear (destinoSinDesbloquear).
const paramSinDesbloquear = "sytue_unlock_skip"

// destinoSinDesbloquear es a donde lleva «Seguir sin desbloquear»: el destino con
// su código y, si la app es web, `#sytue_unlock_skip=1` en el fragmento. La puerta
// de la app (PqVaultGate, unlock-bridge.ts) lo lee y no vuelve sola a Sytue ID en
// esa pestaña hasta que la persona pulse su botón. Sin la marca, pasada su ventana
// de tres minutos (el alta de una passkey y leer el aviso pasan de ahí), la app
// mandaba otra vez aquí: otro inicio de sesión y el mismo aviso.
//
// En el fragmento, como la entrega de la clave (relay.js, `returnTo`): el navegador
// lo conserva al seguir las redirecciones del callback y no lo manda a ningún
// servidor. Con una clave propia y no como valor de `sytue_unlock`: «1» cuadra con
// la forma de una entrega, y una página que aún no conozca la marca la habría
// pasado a su puente como si lo fuera. Las nativas no la llevan: no vuelven solas
// a Sytue ID, y su vuelta (un esquema propio o el loopback) no la leería.
func destinoSinDesbloquear(destino string, web bool) string {
	if !web {
		return destino
	}
	u, err := url.Parse(destino)
	if err != nil {
		return destino
	}
	u.Fragment, u.RawFragment = "", ""
	return u.String() + "#" + paramSinDesbloquear + "=1"
}

// vuelveAUnaAutorizacion dice si la vuelta del alta (ya validada por
// destinoDelAlta) es una autorización de una app: la del relevo, que tras el alta
// emite otro código y entrega la clave recién creada. Si no, es «Mi cuenta» o una
// página de una app.
func vuelveAUnaAutorizacion(next string) bool {
	u, err := url.Parse(next)
	return err == nil && u.Scheme == "" && u.Host == "" && u.Path == "/oauth2/authorize"
}

// seguirSinDesbloquear es el enlace «Seguir sin desbloquear» de las páginas del
// alta: la vuelta con paramSinDesbloquear si es una autorización, y si no, la
// vuelta tal cual («Mi cuenta» no pasa por el relevo).
//
// Sin la marca de reidentificación (paramReidentificar), para que haga lo mismo que
// el «Seguir sin desbloquear» del aviso del puente: ese enlaza el código ya emitido
// y no pide nada. La vuelta del alta la lleva cuando la app pidió identificarse de
// nuevo (`reauth=1`: «Vaciar», soltar una fuente), y con ella, tras dar de alta la
// passkey (que enciende el segundo factor), esta autorización pedía la passkey como
// segundo paso antes de volver, un paso que el botón no anunciaba. Quitarla no da
// nada a nadie: quien decide si la identificación basta es el servicio, con el
// `auth_time` y el `amr` del token, y lo que pedía esa identificación no se hace sin
// desbloquear; cuando la persona lo intente otra vez, la app vuelve a pedirla. La
// vuelta con la que se crea la clave (data-back, `next` del guion) sí la conserva.
func seguirSinDesbloquear(next string) string {
	if !vuelveAUnaAutorizacion(next) {
		return next
	}
	u, err := url.Parse(next)
	if err != nil {
		return next
	}
	q := u.Query()
	q.Set(paramSinDesbloquear, "1")
	q.Del(paramReidentificar)
	u.RawQuery = q.Encode()
	return u.String()
}

// entregaSinTeclear dice si un `prompt=login` con sesión viva puede seguir sin
// volver a pedir la clave. Solo el puente de una app web de la suite que trae su
// clave efímera, y solo la primera vez.
//
// La clave de desbloqueo es UNA para toda la cuenta, pero en Safari el puente de
// cada app tiene su almacén aparte y cada app mandaba a teclear la contraseña otra
// vez: trece apps, trece veces, que es como se vivía «un cifrado por app». Si este
// navegador ya la tiene en el origen de Sytue ID, el relevo se la entrega al puente
// sin preguntar nada (la clave es de la cuenta y la vuelta solo va a una app web de
// la suite);
// si no la tiene, el propio relevo pide la autorización tecleada (uriTecleada).
func entregaSinTeclear(r *http.Request, req authzRequest, client domain.Client) bool {
	if r.URL.Query().Get(paramTecleado) == "1" {
		return false
	}
	key, ok := quiereRelevo(req, client)
	return ok && key != "" && !client.EsNativa()
}

// obligaAEntrar dice si la petición manda identificarse aunque haya sesión:
// `prompt=login`, salvo la primera pasada del puente de una app web.
func obligaAEntrar(r *http.Request, req authzRequest, client domain.Client) bool {
	return pidePromptLogin(r) && !entregaSinTeclear(r, req, client)
}

// edadParaElRelevo es el `auth_age` del relevo: cuánto hace del último paso que la
// persona dio en ESTE navegador, el que abrió la sesión (CreatedAt). El guion lo usa
// dos veces: «recién identificada (dos minutos) cuenta como tecleada»
// (relayOutcome), y la KEK pendiente tiene que ser de antes de abrirse la sesión
// (pendingFor). Las dos preguntan por la sesión de este navegador, no por la
// identificación que la respalda.
//
// Hasta D20 eran lo mismo: el paso del segundo factor abría la sesión con un
// `auth_time` de ahora. Desde D20 conserva el de su origen —el código no vuelve a
// hacer el primer factor y no fabrica frescura para max_age ni para las verjas—, y
// con una sesión SSO de días el relevo dejaba de contar como recién identificada a
// quien acababa de dar el código: pedía otro SSO y, con el Acceso Condicional que
// exige segundo factor, otro código, para acabar en el mismo aviso. La frescura de
// verdad sigue siendo AuthTime; esto solo decide si pedir que vuelva a escribir algo
// en este navegador cambiaría lo que el relevo tiene.
//
// Una sesión sin CreatedAt (construida sin leer la base) usa AuthTime, como antes.
func edadParaElRelevo(sess domain.Session, ahora time.Time) time.Duration {
	desde := sess.AuthTime
	if sess.CreatedAt.After(desde) {
		desde = sess.CreatedAt
	}
	return ahora.Sub(desde)
}

// uriTecleada es esta misma autorización obligando a teclear la clave.
func uriTecleada(r *http.Request) string {
	u := *r.URL
	q := u.Query()
	q.Set("prompt", "login")
	q.Set(paramTecleado, "1")
	u.RawQuery = q.Encode()
	return u.RequestURI()
}

// uriVolverAEntrar es «volver a iniciar sesión» del relevo cuando empezar de cero
// falta por la identificación: la autorización tecleada con la marca de
// reidentificación (reidentificar.go), que tras el SSO pide el segundo factor si
// la cuenta lo tiene en vez de dar otra sesión igual.
func uriVolverAEntrar(r *http.Request) string { return conReidentificar(uriTecleada(r)) }

// entregarCodigo termina la autorización: la redirección de siempre, o el relevo
// del desbloqueo cuando la app lo pide. Si el relevo no se puede pintar, se
// redirige igual: entrar no depende del desbloqueo.
func (s *Server) entregarCodigo(w http.ResponseWriter, r *http.Request, req authzRequest, client domain.Client, sess domain.Session, destino string) {
	appKey, ok := quiereRelevo(req, client)
	// «Seguir sin desbloquear» desde el alta de una passkey (paramSinDesbloquear): el
	// destino sin el relevo y con la marca para la app, que es a donde enlaza el mismo
	// botón del aviso del puente.
	if ok && r.URL.Query().Get(paramSinDesbloquear) == "1" {
		http.Redirect(w, r, destinoSinDesbloquear(destino, !client.EsNativa()), http.StatusFound)
		return
	}
	if !ok || !vueltaDelRelevo(destino) {
		http.Redirect(w, r, destino, http.StatusFound)
		return
	}
	kdf, envelopes, hint, err := s.unlockKDF(r, sess.UserID)
	if err != nil {
		s.log.Warn("desbloqueo: sin sobres para el relevo; se redirige sin él", "error", err)
		http.Redirect(w, r, destino, http.StatusFound)
		return
	}
	datos := relevoDatos{
		Sub: sess.UserID, Next: destino, AppKey: appKey, Envelopes: envelopes,
		Salt: base64.StdEncoding.EncodeToString(kdf.Salt), Creds: []string{}, Hint: hint,
		AuthAge: edadParaElRelevo(sess, time.Now()).Milliseconds(),
		Web:     !client.EsNativa(),
	}
	if datos.Envelopes == nil {
		datos.Envelopes = []recoverywrap.Envelope{}
	}
	if appKey != "" {
		datos.Login = uriTecleada(r)
		datos.Typed = r.URL.Query().Get(paramTecleado) == "1"
	}
	if creds, err := s.store.ListCredentialsForUser(r.Context(), sess.UserID); err == nil {
		for _, c := range creds {
			datos.Creds = append(datos.Creds, b64u.EncodeToString(c.CredID))
		}
	}
	// Volver a entrar es esta misma autorización con `prompt=login`: acaba otra vez
	// aquí, con la sesión recién abierta. Solo si llegó por GET: tras un POST la URL
	// no lleva los parámetros y el enlace no serviría (queda «Mi cuenta»).
	//
	// Con la marca de reidentificación (reidentificar.go): es la salida de «empezar
	// de cero» rechazado por la identificación, y esa pide el segundo factor si la
	// cuenta lo tiene. Sin la marca, quien entra por el SSO de su organización volvía
	// con otra sesión SSO y el mismo rechazo, para siempre; con ella, tras el SSO se
	// le pide el código.
	var salidas relevoSalidas
	if r.Method == http.MethodGet {
		salidas.Reentrar = uriVolverAEntrar(r)
	}
	if datos.Login != "" && datos.Web {
		// Solo el aviso del puente de una app web habla de teclear la contraseña.
		if u, err := s.store.GetUserByID(r.Context(), sess.UserID); err == nil {
			salidas.SinContrasena = u.PasswordHash == ""
			salidas.AnadirPasskey = altaDesdeElRelevo(r, u, hint)
		}
		salidas.ConPasskeys = len(datos.Creds) > 0
	}
	page, err := relevoPage(i18n.From(r), destino, datos.Login, salidas, datos)
	if err != nil {
		http.Redirect(w, r, destino, http.StatusFound)
		return
	}
	s.recordarPasskeyPrimero(w, envelopes)
	escribirPagina(w, http.StatusOK, page)
}

// esquemaDeLaSuite son los esquemas propios de las apps nativas de la suite
// (`sytue://`, `sytue-mail://`…), los únicos no web a los que vuelve el relevo.
var esquemaDeLaSuite = regexp.MustCompile(`^sytue(-[a-z0-9]+)*$`)

// vueltaDelRelevo dice si el destino de la autorización se puede pintar en el
// relevo, que lo pone en enlaces y lo sigue desde el guion: solo una URL absoluta
// https o http (la vuelta de loopback del escritorio) o del esquema de una app de la
// suite, con autoridad y sin credenciales. Un `javascript:`, `data:` o cualquier
// otro esquema se ejecutaría en el origen de Sytue ID al pulsar o seguir el enlace;
// con esos, la redirección de siempre (un Location no ejecuta nada).
func vueltaDelRelevo(destino string) bool {
	u, err := url.Parse(destino)
	if err != nil || u.Host == "" || u.User != nil || u.Opaque != "" {
		return false
	}
	switch esquema := strings.ToLower(u.Scheme); esquema {
	case "https", "http":
		return true
	default:
		return esquemaDeLaSuite.MatchString(esquema)
	}
}

// plantillaDeDatos pinta el bloque JSON que leen los guiones del desbloqueo. Lo
// escapa html/template en contexto de guion (`<`, `>` y `&` como \u003c…), así que
// ningún valor de la petición (el destino, la vuelta) puede cerrar el <script> ni
// meter marcado.
var plantillaDeDatos = template.Must(template.New("datos").Parse(
	`<script type="application/json" id="{{.ID}}">{{.Datos}}</script>`))

// bloqueDeDatos devuelve el bloque JSON `id` con `datos`, escapado.
func bloqueDeDatos(id string, datos any) (string, error) {
	var b strings.Builder
	err := plantillaDeDatos.Execute(&b, struct {
		ID    string
		Datos any
	}{id, datos})
	return b.String(), err
}

// relevoPage pinta el relevo: «Desbloqueando…» mientras el guion trabaja, la
// salida a mano si el navegador no deja ir solo a la app, el aviso de una passkey
// que aún no abre nada (entrar una vez con la contraseña) y el de que lo usado no
// abre la clave (con «empezar de cero» tras confirmar). Ese aviso trae tres
// párrafos y relay.js elige: la contraseña restablecida, lo usado que nunca tuvo
// sobre, y que una passkey de la persona todavía la abre (mejor entrar con ella que
// empezar de cero, que borra también su sobre). Si el servidor no deja empezar de
// cero, el mismo aviso dice qué falta (volver a entrar, o entrar con algo que
// verifique a la persona) con las dos salidas: entrar otra vez y «Mi cuenta». Con la
// clave del puente de una app web (`login`), además: el aviso de que no hay ninguna
// clave que entregar, con la entrada tecleada (o, sin contraseña de Sytue, con una
// passkey). La que este navegador ya tiene se entrega sin preguntar. Volver a la app
// con las manos vacías y sin decir nada era un bucle: la app solo sabía pedir
// «Iniciar sesión» otra vez.
func relevoPage(loc, destino, login string, salidas relevoSalidas, datos relevoDatos) (string, error) {
	bloque, err := bloqueDeDatos("e2e-relay", datos)
	if err != nil {
		return "", err
	}
	t := func(k string) string { return html.EscapeString(i18n.T(loc, k)) }
	miCuenta := `<p class="alt"><a class="btn-link" href="/account">` + t("account.title") + `</a></p>`
	// «Seguir sin desbloquear» de los avisos: a la app con la marca, para que su
	// puerta no vuelva sola aquí al mismo aviso (destinoSinDesbloquear).
	seguir := `<p class="alt"><a class="btn-link" href="` + html.EscapeString(destinoSinDesbloquear(destino, datos.Web)) + `">` + t("e2e.continue") + `</a></p>`
	puente := ""
	if login != "" {
		// Sin contraseña de Sytue no hay nada que teclear: lo que abre la clave es una
		// passkey, y si aún no tiene ninguna se añade en «Mi cuenta».
		cuerpo, entrar, cuenta := t("e2e.failed_body"), t("e2e.retry"), ""
		if salidas.SinContrasena {
			cuerpo, entrar, cuenta = t("e2e.failed_no_password"), t("e2e.retry_passkey"), miCuenta
		}
		reintentar := `<p class="alt"><a class="btn-link" id="e2e-retry" href="` + html.EscapeString(login) + `">` + entrar + `</a></p>`
		alta := ""
		if salidas.AnadirPasskey != "" {
			// D4: la cuenta no ha tenido nunca clave y no tiene contraseña; la crea la
			// passkey que se añade aquí, de vuelta a esta autorización. Sin «Mi
			// cuenta», que perdía la vuelta a la app, y entrar con una passkey solo si
			// ya tiene alguna.
			cuerpo, cuenta = t("e2e.failed_no_key"), ""
			alta = `<a class="cta" href="` + html.EscapeString(salidas.AnadirPasskey) + `">` + t("e2e.add_passkey") + `</a>`
			if !salidas.ConPasskeys {
				reintentar = ""
			}
		}
		puente = `<section id="e2e-failed" hidden>` +
			alertHTML(i18n.T(loc, "e2e.lost_title")) +
			`<p class="sub">` + cuerpo + `</p>` +
			alta +
			reintentar +
			cuenta +
			seguir +
			`</section>`
	}
	// Si el servidor no deja empezar de cero (relay.js lee el código del 403): qué
	// falta y por dónde se sale, en vez de volver a la app sin decir nada.
	reentrar := ""
	if salidas.Reentrar != "" {
		reentrar = `<p class="alt"><a class="btn-link" href="` + html.EscapeString(salidas.Reentrar) + `">` + t("e2e.sign_in_again") + `</a></p>`
	}
	body := `<p class="sub" id="e2e-working" role="status">` + t("e2e.unlocking") + `</p>` +
		`<p class="alt" id="e2e-manual" hidden><a class="btn-link" id="e2e-next" href="` + html.EscapeString(destino) + `">` + t("e2e.back_to_app") + `</a></p>` +
		`<noscript><p class="alt"><a class="btn-link" href="` + html.EscapeString(destino) + `">` + t("e2e.back_to_app") + `</a></p></noscript>` +
		`<section id="e2e-passkey-first" hidden>` +
		alertHTML(i18n.T(loc, "e2e.passkey_first_title")) +
		`<p class="sub">` + t("e2e.passkey_first_body") + `</p>` +
		`<p class="alt"><a class="btn-link" href="` + html.EscapeString(destino) + `">` + t("e2e.back_to_app") + `</a></p>` +
		`</section>` +
		`<section id="e2e-lost" hidden>` +
		alertHTML(i18n.T(loc, "e2e.lost_title")) +
		`<p class="sub" id="e2e-lost-changed">` + t("e2e.lost_body") + `</p>` +
		`<p class="sub" id="e2e-lost-new" hidden>` + t("e2e.lost_new_body") + `</p>` +
		`<p class="sub" id="e2e-lost-passkey" hidden>` + t("e2e.lost_passkey") + `</p>` +
		seguir +
		`<label class="check"><input type="checkbox" id="e2e-understood"> ` + t("e2e.start_over_confirm") + `</label>` +
		`<button type="button" id="e2e-restart" disabled>` + t("e2e.start_over") + `</button>` +
		`<p class="sub" id="e2e-reset-reauth" hidden>` + t("e2e.reset_reauth") + `</p>` +
		`<p class="sub" id="e2e-reset-verify" hidden>` + t("e2e.reset_verify") + `</p>` +
		`<div id="e2e-reset-ways" hidden>` + reentrar + miCuenta + `</div>` +
		`</section>` +
		puente +
		bloque +
		`<script>` + e2eComunJS + `</script><script>` + e2eRelayJS + `</script>`
	return loginPage(loc, i18n.T(loc, "e2e.title"), body), nil
}

// origenDelPuente devuelve el origen que pide el puente si es de la suite: la
// MISMA regla que CORS (los nombres de la lista y los subdominios directos del
// dominio, nunca `x.apps.sytue.eu`, donde corre código de clientes).
func (s *Server) origenDelPuente(o string) (string, bool) {
	u, err := url.Parse(o)
	if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil ||
		!s.esquemaDelPuente(u) {
		return "", false
	}
	origen := u.Scheme + "://" + u.Host
	if origen != o || origen == strings.TrimRight(s.cfg.Issuer, "/") {
		return "", false
	}
	return origen, httpx.OrigenPermitido(origen, strings.Split(pcfg.FirstPartyCORSOrigins(s.cfg.Env), ","))
}

// esquemaDelPuente: https siempre; http solo fuera de producción y en *.localhost,
// que es como corre la suite en desarrollo.
func (s *Server) esquemaDelPuente(u *url.URL) bool {
	if u.Scheme == "https" {
		return true
	}
	return u.Scheme == "http" && !s.cfg.Env.IsProd() && strings.HasSuffix(u.Hostname(), ".localhost")
}

// handleUnlockBridge — GET /e2e/bridge?o=<origen> — el puente que una app web de
// la suite carga en un iframe oculto. Solo se deja incrustar por ESE origen
// (`frame-ancestors`), y su guion solo le contesta a él.
func (s *Server) handleUnlockBridge(w http.ResponseWriter, r *http.Request) {
	origen, ok := s.origenDelPuente(r.URL.Query().Get("o"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	s.servirPuente(w, r, origen, origen, esOrigenDeCuenta(origen))
}

// handleUnlockBridgeCuenta — GET /e2e/cuenta — el mismo puente para «Mi cuenta»
// servida en el propio origen de Sytue ID (id.<dominio>/account, riesgo R6 de
// security.md): solo se deja incrustar por este mismo origen.
func (s *Server) handleUnlockBridgeCuenta(w http.ResponseWriter, r *http.Request) {
	origen := strings.TrimRight(s.cfg.Issuer, "/")
	if u, err := url.Parse(origen); err != nil || u.Host == "" {
		http.NotFound(w, r)
		return
	}
	s.servirPuente(w, r, origen, "'self'", true)
}

// esOrigenDeCuenta: el alias global de «Mi cuenta» (`account.<dominio>`).
func esOrigenDeCuenta(origen string) bool {
	u, err := url.Parse(origen)
	return err == nil && strings.HasPrefix(u.Hostname(), "account.")
}

// servirPuente pinta la página del puente. Con `contrasena` (solo «Mi cuenta», ADR
// 0085) lleva además Argon2id y su CSP deja compilar WebAssembly, para rehacer el
// sobre de contraseña al cambiarla; el resto de apps no lo tienen.
func (s *Server) servirPuente(w http.ResponseWriter, r *http.Request, origen, ancestros string, contrasena bool) {
	cfg := map[string]any{"origin": origen}
	argon, wasm := "", ""
	if contrasena {
		cfg["password"] = true
		argon, wasm = `<script>`+e2eArgon2JS+`</script>`, "'wasm-unsafe-eval' "
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	body := []byte(`<!doctype html><html><head><meta charset="utf-8"><meta name="robots" content="noindex">` +
		`<link rel="icon" href="/favicon.svg" type="image/svg+xml"><link rel="apple-touch-icon" href="/apple-touch-icon.png">` +
		`<title>Sytue ID</title></head><body>` +
		`<script type="application/json" id="e2e-bridge">` + string(raw) + `</script>` +
		argon + `<script>` + e2eComunJS + `</script><script>` + e2eBridgeJS + `</script></body></html>`)
	sum := sha256.Sum256(body)
	etag := `"` + base64.RawURLEncoding.EncodeToString(sum[:16]) + `"`
	h := w.Header()
	// La CSP general dice `frame-ancestors 'none'` y X-Frame-Options DENY: esta es
	// la única página del IdP que vive en un iframe, y solo en el de ese origen.
	h.Del("X-Frame-Options")
	h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; script-src "+wasm+cspScriptHashes+
		"; connect-src 'none'; frame-ancestors "+ancestros+"; base-uri 'none'; form-action 'none'")
	// El puente no lleva secretos ni estado de sesión: depende solo del binario y del
	// origen pedido en la URL. Con caché privada + ETag se evita bajar y compilar ~58 KB
	// en cada apertura en frío del iframe sin mezclar orígenes.
	h.Set("Cache-Control", "private, max-age=300, stale-while-revalidate=3600")
	h.Set("ETag", etag)
	h.Set("Vary", "Accept-Encoding")
	if puenteETagCoincide(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body)
}

func puenteETagCoincide(header, etag string) bool {
	if header == "" {
		return false
	}
	for item := range strings.SplitSeq(header, ",") {
		tag := strings.TrimSpace(item)
		if tag == "*" || tag == etag || strings.TrimPrefix(tag, "W/") == etag {
			return true
		}
	}
	return false
}

// vueltaDelAlta valida a dónde vuelve /e2e/passkey: una ruta de Sytue ID o una
// URL de una app de la suite (la misma regla que el puente, con ruta y consulta).
//
// Una ruta pasa por rutaInternaSegura, la regla de todos los return_to del IdP:
// `//evil` y `/\evil` son otro sitio para el navegador. La URL del propio origen se
// reduce a su ruta, que pasa por la misma regla: `https://id…//evil` daría
// `//evil`.
func (s *Server) vueltaDelAlta(v string) (string, bool) {
	if strings.HasPrefix(v, "/") {
		if strings.HasPrefix(v, "//") || strings.HasPrefix(v, "/\\") || !rutaInternaSegura(v) {
			return "", false
		}
		return v, true
	}
	u, err := url.Parse(v)
	if err != nil || u.User != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", false
	}
	origen := u.Scheme + "://" + u.Host
	if origen == strings.TrimRight(s.cfg.Issuer, "/") {
		// «Mi cuenta» en el propio origen de Sytue ID: se vuelve por la ruta.
		ruta := u.RequestURI() + fragmento(u)
		if !rutaInternaSegura(ruta) {
			return "", false
		}
		return ruta, true
	}
	if _, ok := s.origenDelPuente(origen); !ok {
		return "", false
	}
	return u.String(), true
}

// isValidRedirect dice si `v` es ya una vuelta del alta tal cual: lo que da
// vueltaDelAlta para sí misma. Es la guarda con la que el manejador sigue la
// vuelta (y el nombre con el que la reconoce el análisis estático).
func (s *Server) isValidRedirect(v string) bool {
	n, ok := s.vueltaDelAlta(v)
	return ok && n == v
}

// destinoDelAlta es la vuelta de /e2e/passkey: la de `return_to` si vale, si no
// «Mi cuenta».
func (s *Server) destinoDelAlta(returnTo string) string {
	if n, ok := s.vueltaDelAlta(returnTo); ok && s.isValidRedirect(n) {
		return n
	}
	return "/account"
}

func fragmento(u *url.URL) string {
	if u.Fragment == "" {
		return ""
	}
	return "#" + u.EscapedFragment()
}

// passkeyDatos es lo que /e2e/passkey necesita: nada secreto.
type passkeyDatos struct {
	Sub  string `json:"sub"`
	Cred string `json:"cred"`
	RPID string `json:"rp_id"`
	Next string `json:"next"`
	// First (D4): esta passkey crea la clave de la cuenta si el navegador no la
	// tiene (passkeyCreaLaPrimeraClave). Sin él, el guion solo cierra para ella la
	// clave que ya está aquí.
	First bool `json:"first"`
}

// handleUnlockPasskeyEnroll — GET /e2e/passkey?cred=<id>&return_to=<url> — la
// passkey recién dada de alta desbloquea desde ya (ADR 0085): en ESTE origen, el
// guion cierra para ella la clave de desbloqueo que ya tiene el navegador y vuelve.
// En una cuenta sin clave y sin contraseña (D4), la crea con ella. Sin sesión, con
// una passkey que no es de la persona o que ya tiene sobre, vuelve sin más.
func (s *Server) handleUnlockPasskeyEnroll(w http.ResponseWriter, r *http.Request) {
	loc := i18n.From(r)
	next := s.destinoDelAlta(r.URL.Query().Get("return_to"))
	sess, ok := s.currentSession(r)
	cred := r.URL.Query().Get("cred")
	if !ok || !validCredentialID(cred) {
		http.Redirect(w, r, next, http.StatusFound)
		return
	}
	creds, err := s.store.ListCredentialsForUser(r.Context(), sess.UserID)
	suya := false
	if err == nil {
		for _, c := range creds {
			suya = suya || b64u.EncodeToString(c.CredID) == cred
		}
	}
	_, envelopes, hint, err := s.unlockKDF(r, sess.UserID)
	if !suya || err != nil {
		http.Redirect(w, r, next, http.StatusFound)
		return
	}
	for _, e := range envelopes {
		if e.Kind == recoverywrap.KindPasskey && e.CredentialID == cred {
			http.Redirect(w, r, next, http.StatusFound)
			return
		}
	}
	datos := passkeyDatos{Sub: sess.UserID, Cred: cred, RPID: s.cfg.RPID, Next: next}
	// Si no se puede leer la cuenta, sin `first`: lo de antes, que no crea nada.
	if u, err := s.store.GetUserByID(r.Context(), sess.UserID); err == nil {
		datos.First = passkeyCreaLaPrimeraClave(hint, u)
	}
	page, err := paginaDelAltaDePasskey(loc, datos)
	if err != nil {
		http.Redirect(w, r, next, http.StatusFound)
		return
	}
	escribirPagina(w, http.StatusOK, page)
}

// paginaDelAltaDePasskey pinta /e2e/passkey: «Desbloqueando…», la petición de la
// passkey si el navegador exige un gesto, y el aviso de una passkey sin PRF (D4),
// que sirve para entrar pero no abre los datos cifrados: «Añadir otra passkey», de
// vuelta a donde iba, y «Seguir sin desbloquear». Ese botón, en las tres secciones,
// va a la app sin el relevo (seguirSinDesbloquear); el guion, que vuelve con la
// clave ya cerrada para la passkey, sigue yendo a `next`.
func paginaDelAltaDePasskey(loc string, datos passkeyDatos) (string, error) {
	next := datos.Next
	bloque, err := bloqueDeDatos("e2e-passkey", datos)
	if err != nil {
		return "", err
	}
	t := func(k string) string { return html.EscapeString(i18n.T(loc, k)) }
	seguir := `<p class="alt"><a class="btn-link" href="` + html.EscapeString(seguirSinDesbloquear(next)) + `">` + t("e2e.continue") + `</a></p>`
	body := `<p class="sub" id="e2e-working" role="status">` + t("e2e.unlocking") + `</p>` +
		`<noscript>` + seguir + `</noscript>` +
		`<section id="e2e-passkey-ask" hidden>` +
		`<p class="sub">` + t("e2e.passkey_enroll_body") + `</p>` +
		`<button type="button" id="e2e-passkey-go">` + t("e2e.passkey_enroll_action") + `</button>` +
		seguir +
		`</section>` +
		`<section id="e2e-passkey-noprf" hidden>` +
		alertHTML(i18n.T(loc, "e2e.passkey_no_prf")) +
		`<p class="alt"><a class="btn-link" href="` + html.EscapeString(withReturnTo("/e2e/passkey/nueva", next)) + `">` + t("e2e.add_another_passkey") + `</a></p>` +
		seguir +
		`</section>` +
		bloque +
		`<script>` + e2eComunJS + `</script><script>` + e2ePasskeyJS + `</script>`
	return loginPage(loc, i18n.T(loc, "e2e.title"), body), nil
}

// validCredentialID: un identificador de credencial en base64url sin relleno.
func validCredentialID(v string) bool {
	raw, err := b64u.DecodeString(v)
	return err == nil && len(raw) > 0 && len(raw) <= 1024
}

// uriSinPrompt es la petición de autorización sin `prompt`: a donde vuelve el
// inicio de sesión que `prompt=login` obliga a hacer. Con él dentro, la vuelta
// pediría otro inicio de sesión, y otro, sin salida.
func uriSinPrompt(r *http.Request) string {
	u := *r.URL
	q := u.Query()
	if !q.Has("prompt") {
		return r.URL.RequestURI()
	}
	q.Del("prompt")
	u.RawQuery = q.Encode()
	return u.RequestURI()
}

// pidePromptLogin dice si la petición lleva `prompt=login` (OIDC Core §3.1.2.1:
// lista separada por espacios).
func pidePromptLogin(r *http.Request) bool {
	for p := range strings.FieldsSeq(r.URL.Query().Get("prompt")) {
		if p == "login" {
			return true
		}
	}
	return false
}
