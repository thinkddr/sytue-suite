// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/operador"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// authzRequest captura los parámetros de la petición de autorización (RFC 6749
// §4.1.1 + OIDC + PKCE RFC 7636).
type authzRequest struct {
	ClientID            string
	RedirectURI         string
	ResponseType        string
	Scope               string
	State               string
	Nonce               string
	CodeChallenge       string
	CodeChallengeMethod string
	StorageTenant       string
	StorageSubject      string
	StorageHintInvalid  bool
	// MaxAge es `max_age` (OIDC Core §3.1.2.1): cuántos segundos vale como
	// mucho la última identificación de la persona. Nil = no se pidió.
	//
	// Es la otra mitad de la reautenticación fuerte (stepup.go). Sin esto, un
	// 401 `insufficient_user_authentication` sería un callejón sin salida: el
	// cliente volvería a /authorize, la sesión SSO seguiría valiendo y saldría
	// otro token con el MISMO `auth_time` viejo.
	MaxAge *int
	// Reidentificar (paramReidentificar) dice que esta autorización es la vuelta
	// de un login que pidió `max_age`, o de un «volver a entrar» de Sytue ID: si
	// la cuenta tiene segundo factor, la sesión tiene que acreditarlo
	// (reidentificar.go). Es lo que queda de `max_age` en esa vuelta.
	Reidentificar bool
	// Unlock (`sytue_unlock=1`, apps web) y UnlockKey (`sytue_unlock_key`, apps
	// nativas) piden acabar en el relevo del desbloqueo del cifrado (ADR 0084).
	Unlock    bool
	UnlockKey string
}

func parseAuthz(r *http.Request) authzRequest {
	q := r.URL.Query()
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		q = r.Form
	}
	method := q.Get("code_challenge_method")
	if method == "" && q.Get("code_challenge") != "" {
		method = "S256"
	}
	var maxAge *int
	// Un `max_age` ilegible se IGNORA, no se toma por cero: leerlo como 0
	// obligaría a reidentificarse en cada vuelta por un parámetro mal escrito.
	if v := strings.TrimSpace(q.Get("max_age")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			maxAge = &n
		}
	}
	return authzRequest{
		StorageTenant:       q.Get("sytue_tenant"),
		StorageSubject:      q.Get("sytue_subject"),
		StorageHintInvalid:  (q.Has("sytue_tenant") || q.Has("sytue_subject")) && (len(q["sytue_tenant"]) != 1 || len(q["sytue_subject"]) != 1 || q.Get("sytue_tenant") == "" || q.Get("sytue_subject") == ""),
		MaxAge:              maxAge,
		Reidentificar:       q.Get(paramReidentificar) == "1",
		Unlock:              q.Get("sytue_unlock") == "1",
		UnlockKey:           q.Get("sytue_unlock_key"),
		ClientID:            q.Get("client_id"),
		RedirectURI:         q.Get("redirect_uri"),
		ResponseType:        q.Get("response_type"),
		Scope:               strings.TrimSpace(q.Get("scope")),
		State:               q.Get("state"),
		Nonce:               q.Get("nonce"),
		CodeChallenge:       q.Get("code_challenge"),
		CodeChallengeMethod: method,
	}
}

// handleAuthorize implementa el authorization endpoint (Authorization Code+PKCE).
// Si no hay sesión SSO válida, redirige a /login conservando la petición.
func (s *Server) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	req := parseAuthz(r)

	client, err := s.store.GetClient(r.Context(), req.ClientID)
	if err != nil {
		// client_id inválido: NO se redirige (riesgo de open redirect); error directo.
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("client_id desconocido."))
		return
	}
	// Validación EXACTA del redirect_uri (anti open-redirect, OAuth2 BCP).
	if req.RedirectURI == "" || !client.ValidRedirectURI(req.RedirectURI) {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("redirect_uri is not registered for the client."))
		return
	}

	// A partir de aquí los errores se devuelven al redirect_uri (RFC 6749 §4.1.2.1).
	redirectErr := func(code, desc string) {
		u, _ := url.Parse(req.RedirectURI)
		v := u.Query()
		v.Set("error", code)
		if desc != "" {
			v.Set("error_description", desc)
		}
		if req.State != "" {
			v.Set("state", req.State)
		}
		u.RawQuery = v.Encode()
		http.Redirect(w, r, u.String(), http.StatusFound)
	}

	if code, desc, ok := validarAuthz(req, client); !ok {
		redirectErr(code, desc)
		return
	}

	// ¿Hay sesión SSO válida? Si no, ir a login conservando la petición original.
	// `prompt=login` (OIDC Core §3.1.2.1) obliga a identificarse aunque la haya: es
	// como una app pide que la persona meta su clave AQUÍ para desbloquear el
	// cifrado de un dispositivo (ADR 0084). La vuelta ya no lo lleva, o sería un
	// bucle. El puente de una app web que trae su clave pasa primero por el relevo
	// sin teclear nada (entregaSinTeclear): si este navegador ya tiene la clave de
	// desbloqueo, basta confirmarlo.
	volver := vueltaTrasIdentificarse(r)
	sess, ok := s.currentSession(r)
	if !ok || obligaAEntrar(r, req, client) {
		loginURL := "/login/?" + url.Values{"return_to": {volver}}.Encode()
		http.Redirect(w, r, loginURL, http.StatusFound)
		return
	}
	if sess, ok = s.storageAuthorizationContext(w, r, req, sess, client.ID, redirectErr); !ok {
		return
	}

	// Una app acotada a una organización (OIDC de terceros, mig 0017) NO sirve a una
	// sesión de OTRA organización: sin esto, cargar la dirección de autorización con
	// la sesión de una persona de otra organización emitía un código con el tenant de
	// esa sesión, y con él un token con alcance sobre sus datos (NEG-05). Un client
	// GLOBAL de la suite (OrgID "") pasa, que es la base de la sesión compartida entre
	// apps. Se responde al redirect_uri con `access_denied` (ya validado arriba), no un
	// error opaco: el cliente distingue «no autorizado» de un fallo. Es la misma
	// atadura que la Directory API ya exige (google_compat.go), traída al nacimiento
	// del código.
	if !client.UsableByOrg(sess.OrgID) {
		_ = s.store.Audit(r.Context(), nil, auditEntry(sess.UserID, sess.OrgID, "oauth.authorize.cross_org_denied", client.ID, r))
		redirectErr("access_denied", "esta aplicación no pertenece a tu organización")
		return
	}

	// `max_age`: la sesión SSO existe, pero puede ser DEMASIADO VIEJA para lo
	// que el cliente va a hacer con el token. Volver a identificarse crea una
	// sesión nueva con `auth_time` de ahora (session.go), y la vuelta ya no lleva
	// un `max_age` corto (vueltaTrasIdentificarse): con `max_age=0` la sesión
	// recién abierta tampoco cumplía, y era un bucle. La marca que lo sustituye
	// pide lo mismo con la ventana del servicio (pideIdentificarseOtraVez).
	//
	// Va ANTES del step-up de MFA a propósito: si hay que reidentificarse
	// entera, el segundo factor se pide dentro de ese login y no dos veces.
	if pideIdentificarseOtraVez(req, sess, time.Now()) {
		loginURL := "/login/?" + url.Values{"return_to": {volver}}.Encode()
		http.Redirect(w, r, loginURL, http.StatusFound)
		return
	}

	// Identificación reciente, y con el segundo factor si la cuenta lo tiene
	// (reidentificar.go). Una sesión SSO recién abierta cumple `max_age` pero no
	// eso, y sin este paso el servicio rechazaba el token para siempre: soltar una
	// fuente, vaciar la bóveda o borrar la cuenta eran imposibles con SSO y MFA.
	// La vuelta del paso es la misma que la del login (sin `max_age` ni `prompt`),
	// y la sesión que abre el código correcto ya lo acredita: no hay bucle.
	if s.desviarAlSegundoFactor(w, r, req, sess, client.ID, volver, redirectErr) {
		return
	}

	// El MFA por rol protege las consolas de administración. Entrar en un producto
	// o en Mi cuenta no obliga a enrolarlo: Mi cuenta es precisamente donde se
	// activa. El login sigue exigiendo el factor ya habilitado por la persona y el
	// Acceso Condicional que haya establecido su organización.
	if s.requiresStepUp(r, sess, client) {
		if err := s.desviarAStepUp(w, r, sess, client.ID); err != nil {
			redirectErr("server_error", "")
		}
		return
	}

	// App nativa de la suite (pública): la primera vez en cada dispositivo, se pregunta
	// (NAT-02, authorize_nativa.go). El código queda atado al dispositivo.
	dispositivo := ""
	if client.EsNativa() {
		var sigue bool
		if dispositivo, sigue = s.consentimientoNativo(w, r, req, client, sess, redirectErr); !sigue {
			return
		}
	}

	// Emitir código de autorización (un solo uso). Se persiste solo el hash.
	code, err := domain.GenerateToken(32)
	if err != nil {
		redirectErr("server_error", "")
		return
	}
	now := time.Now()
	ac := domain.AuthCode{
		CodeHash:            domain.HashToken(code),
		ClientID:            client.ID,
		UserID:              sess.UserID,
		OrgID:               sess.OrgID,
		SessionID:           sess.ID,
		RedirectURI:         req.RedirectURI,
		Scope:               req.Scope,
		Nonce:               req.Nonce,
		CodeChallenge:       req.CodeChallenge,
		CodeChallengeMethod: req.CodeChallengeMethod,
		AuthTime:            sess.AuthTime,
		ExpiresAt:           now.Add(s.cfg.AuthCodeTTL),
		Dispositivo:         dispositivo,
	}
	if err := s.store.InsertAuthCode(r.Context(), nil, ac); err != nil {
		redirectErr("server_error", "")
		return
	}
	_ = s.store.Audit(r.Context(), nil, auditEntry(sess.UserID, sess.OrgID, "oauth.authorize", client.ID, r))

	// Redirigir con el código (y el state intacto), o pasar antes por el relevo del
	// desbloqueo si la app lo pide (desbloqueo.go).
	u, _ := url.Parse(req.RedirectURI)
	v := u.Query()
	v.Set("code", code)
	if req.State != "" {
		v.Set("state", req.State)
	}
	u.RawQuery = v.Encode()
	s.entregarCodigo(w, r, req, client, sess, u.String())
}

// pideIdentificarseOtraVez dice si la sesión es más vieja de lo que admite el
// `max_age` de la petición (OIDC Core §3.1.2.1) o, sin él, de lo que admite la
// marca de reidentificación: frescuraStepUp, la misma ventana que el servicio
// (authn.IdentificacionReciente).
//
// La marca sin `max_age` es la vuelta de un login recién hecho, del paso del
// segundo factor o el «volver a entrar» del relevo, y llega con una sesión de
// segundos. Con una de hace días —una vuelta que se quedó en el historial, o la
// marca puesta a mano— el paso del segundo factor ya no la arregla: conserva el
// `auth_time` de su origen (sesionTrasElCodigo), y el código saldría con una
// identificación vieja que el servicio rechaza otra vez. Se vuelve a entrar, y
// el segundo factor, si falta, se pide sobre esa entrada.
func pideIdentificarseOtraVez(req authzRequest, sess domain.Session, ahora time.Time) bool {
	if req.MaxAge != nil {
		return ahora.Sub(sess.AuthTime) > time.Duration(*req.MaxAge)*time.Second
	}
	return req.Reidentificar && !identificadoHacePoco(sess.AuthTime, ahora)
}

// vueltaTrasIdentificarse es a donde vuelve el inicio de sesión que esta
// autorización obliga a hacer: la misma petición sin `prompt` (uriSinPrompt) y
// sin un `max_age` corto, que deja en su lugar paramReidentificar. También es la
// vuelta del paso del segundo factor (faltaSegundoFactor).
//
// Ese `max_age` se queda fuera por lo mismo que `prompt`. Reidentificarse para soltar
// una fuente o vaciar la bóveda pide `max_age=0` (la web con `reauth=1` y las
// apps nativas con PeticionLogin.Reautenticar): a la vuelta, la sesión recién
// abierta ya tiene unos milisegundos, pideIdentificarseOtraVez compara con «>» y
// mandaba otra vez a /login/, sin salida. Quitarlo no rebaja nada: un cliente
// siempre puede pedir la autorización sin `max_age`, y quien decide si la
// identificación basta es el servicio, que lee el `auth_time` del token
// (authn.IdentificacionReciente). Ese `auth_time` es el de la sesión con la que
// se emite el código, y la vuelta llega con la recién abierta.
//
// Lo que `max_age` sí decía, y la vuelta no puede perder, es que se pidió una
// identificación reciente: con ella, una cuenta con segundo factor tiene que darlo.
// Quien entra con contraseña lo da en el propio login; quien entra por el SSO de su
// organización, no, y sin la marca la vuelta emitía el código igual, con un `amr`
// que el servicio rechaza siempre. La marca no lleva tiempo: no puede convertirse
// en el bucle de antes.
//
// Solo los `max_age` que no pasan de la ventana de la marca (frescuraStepUp): 0, o
// el minuto del bloqueo de la app de escritorio, son los que la sesión recién
// abierta ya no cumplía, y con la marca piden lo mismo o más. Uno más largo se
// queda: un cliente que admite una
// identificación de hasta un día, con una sesión SSO de hace tres horas, solo
// tiene que dar el segundo factor, y el paso conserva esas tres horas
// (sesionTrasElCodigo). Con la marca en su lugar, que mira cinco minutos, la
// vuelta del código mandaba a entrar otra vez y a dar el código dos veces. Con
// `max_age` largo tampoco hay bucle: la sesión recién abierta lo cumple.
func vueltaTrasIdentificarse(r *http.Request) string {
	vuelta := uriSinPrompt(r)
	if !r.URL.Query().Has("max_age") || maxAgeLargo(r.URL.Query().Get("max_age")) {
		return vuelta
	}
	u, err := url.Parse(vuelta)
	if err != nil {
		return vuelta
	}
	q := u.Query()
	q.Del("max_age")
	q.Set(paramReidentificar, "1")
	u.RawQuery = q.Encode()
	return u.RequestURI()
}

// maxAgeLargo dice si un `max_age` admite más que la ventana de la marca de
// reidentificación (frescuraStepUp). Uno ilegible no lo es: se cambia por la
// marca, como antes.
func maxAgeLargo(v string) bool {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	return err == nil && time.Duration(n)*time.Second > frescuraStepUp
}

// validarAuthz comprueba lo que se puede comprobar de la petición sin sesión:
// el tipo de respuesta, el grant del client, PKCE y los scopes. Devuelve el par
// (código, descripción) del error de OAuth2 y si la petición vale.
//
// Está fuera de handleAuthorize para que el flujo de arriba quepa de un vistazo:
// lo que decide de verdad es el orden de sesión → max_age → segundo factor, y
// con estas cuatro validaciones en medio ese orden no se veía.
func validarAuthz(req authzRequest, client domain.Client) (code, desc string, ok bool) {
	if !validStorageAuthorizationHint(req, client) {
		return "invalid_request", "invalid storage authorization context", false
	}
	if req.ResponseType != "code" {
		return "unsupported_response_type", "solo se soporta response_type=code", false
	}
	if !client.AllowsGrant("authorization_code") {
		return "unauthorized_client", "el client no permite authorization_code", false
	}
	// PKCE obligatorio para clients públicos SIEMPRE (OAuth2 Security BCP /
	// RFC 9700 §2.1.1) y para cualquier client que lo exija por configuración.
	// Solo se acepta el método S256 (nunca `plain`, que no protege ante fuga del
	// challenge — RFC 7636 §7.2 y OWASP ASVS L2 §3.5).
	if client.RequirePKCE || client.IsPublic() {
		if req.CodeChallenge == "" {
			return "invalid_request", "code_challenge requerido (PKCE)", false
		}
		if req.CodeChallengeMethod != "S256" {
			return "invalid_request", "code_challenge_method debe ser S256", false
		}
	}
	for _, sc := range strings.Fields(req.Scope) {
		if !client.AllowsScope(sc) {
			return "invalid_scope", "scope no permitido: " + sc, false
		}
	}
	return "", "", true
}

// desviarAStepUp manda a completar el segundo factor sobre la sesión que ya
// existe (no se vuelve a pedir la contraseña: lo que falta es el 2º factor).
//
// Emite el token de continuación que consume el formulario del paso 2. El
// step-up redirigía a ese formulario SIN emitirlo, así que el código correcto
// acababa siempre en «Vuelve a iniciar sesión» y volver a entrar traía otra vez
// aquí: un bucle cerrado, y la única forma de entrar a platform.sytue.eu.
func (s *Server) desviarAStepUp(w http.ResponseWriter, r *http.Request, sess domain.Session, clientID string) error {
	u, err := s.store.GetUserByID(r.Context(), sess.UserID)
	if err != nil {
		// Un fallo al leer la cuenta no es lo mismo que no tener segundo factor:
		// mezclarlos mandaba a enrolar MFA a quien ya lo tiene, cada vez que la
		// consulta fallara. Se propaga y lo trata el llamante.
		return err
	}
	if !u.MFAEnabled {
		// Sin segundo factor enrolado no hay nada que verificar: se le lleva a
		// darlo de alta, que es el único desenlace posible. Un callejón sin salida
		// sería peor que un rodeo explicado.
		http.Redirect(w, r, "/account?mfa=required", http.StatusFound)
		return nil
	}
	return s.pedirSegundoFactor(w, r, sess, clientID, r.URL.RequestURI())
}

// requiresStepUp indica si la sesión necesita MFA por su rol al entrar en una
// consola. El client ya fue leído y validado antes de llegar aquí: no se confía en
// un client_id sin validar de la query.
func (s *Server) requiresStepUp(r *http.Request, sess domain.Session, client domain.Client) bool {
	if client.ID != "sytue-console" && client.ID != operador.Audiencia {
		return false
	}
	// Si la sesión ya incluye MFA/WebAuthn en AMR, no hace falta step-up.
	for _, m := range sess.AMR {
		if m == "mfa" || m == "webauthn" || m == "otp" {
			return false
		}
	}
	// La administración de plataforma exige MFA SIEMPRE (ver platform.go), y su
	// alcance no es un rol de organización: va antes del corte por org, porque un
	// admin global puede no administrar ninguna. Sin esto entraba en
	// platform.sytue.eu sin que nadie le pidiera el segundo factor, y la consola
	// respondía 403 en las cuatro llamadas sin decir cómo arreglarlo.
	// Fail-closed: si no se puede comprobar, se exige el segundo factor.
	if esAdmin, err := s.store.IsPlatformAdmin(r.Context(), sess.UserID); err != nil || esAdmin {
		if err != nil {
			s.log.Warn("requiresStepUp: no se pudo comprobar el alcance de plataforma; se fuerza step-up",
				"user_id", sess.UserID, "error", err)
		}
		// Llegar aquí con la sesión recién elevada es un BUCLE: el segundo factor
		// acaba de darse, `handleMFAVerify` abre la sesión con `mfa` en su amr (tras
		// el primer factor de su origen, sesionTrasElCodigo) y aun así se vuelve a
		// pedir. Se registra el `amr` y el id de la sesión que
		// se ha leído, que es la única pregunta abierta: si `currentSession`
		// devuelve la sesión nueva o una anterior.
		//
		// Medido el 2026-08-17: el ciclo entero pasa en integración
		// (`mfa_ciclo_integration_test.go`), así que lo que difiere está en el dato
		// o en el entorno de producción, y desde fuera los dos caminos que salen de
		// aquí son indistinguibles. Va en INFO y solo en esta rama —la que fuerza el
		// step-up—, así que no habla salvo cuando hay algo que contar.
		s.log.Info("requiresStepUp: se exige segundo factor por alcance de plataforma",
			"user_id", sess.UserID, "sesion_id", sess.ID, "amr", sess.AMR,
			"auth_time", sess.AuthTime, "org_id", sess.OrgID)
		return true
	}
	if sess.OrgID == "" {
		return false
	}
	// Una cuenta personal es una persona sola (consumidor); no administra
	// ninguna organización corporativa y no está obligada a enrolar MFA
	// solo por ser el owner de su propio espacio (ADR 0038).
	if org, err := s.store.GetOrgByID(r.Context(), sess.OrgID); err == nil && org.Kind == domain.OrgKindPersonal {
		return false
	}
	roles, err := s.store.RolesForUserInOrg(r.Context(), sess.OrgID, sess.UserID)
	if err != nil {
		// Fail-closed: si no se puede determinar el rol de forma fiable (timeout de
		// BD, contención...), exigir step-up MFA en vez de emitir tokens sin segundo
		// factor. La política MFA de owner/admin no debe saltarse por un error
		// transitorio (docs/CONVENTIONS.md §8).
		s.log.Warn("requiresStepUp: no se pudieron leer los roles; se fuerza step-up (fail-closed)",
			"user_id", sess.UserID, "org_id", sess.OrgID, "error", err)
		return true
	}
	for _, role := range roles {
		if domain.Role(role).RequiresMFA() {
			// MISMO LOG QUE LA RAMA DE PLATAFORMA, y por el mismo motivo. Esa se
			// instrumentó tras el bucle de agosto de 2026 y esta se quedó muda, así
			// que cuando el bucle volvió —cuenta de auditoría, septiembre— el
			// `grep requiresStepUp` salió VACÍO y pareció que la función ni se
			// llamaba. Las dos salidas tienen que contar lo mismo o la próxima vez
			// se vuelve a diagnosticar a ciegas.
			//
			// Llegar aquí significa que la sesión leída NO trae segundo factor en su
			// `amr` —la primera condición de esta función habría devuelto false—, así
			// que lo que hay que mirar es qué sesión ha devuelto `currentSession`.
			s.log.Info("requiresStepUp: se exige segundo factor por rol",
				"user_id", sess.UserID, "sesion_id", sess.ID, "amr", sess.AMR,
				"auth_time", sess.AuthTime, "org_id", sess.OrgID, "rol", role)
			return true
		}
	}
	return false
}
