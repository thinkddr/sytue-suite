// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"cmp"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	pcfg "git.sytue.eu/sytue/one/platform/pkg/config"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

var guionEnLinea = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// guionesEnLaCSP comprueba que cada <script> en línea de la página tiene su hash en
// la CSP: si falta uno, el navegador lo bloquea y el desbloqueo no ocurre, sin
// ningún error visible.
func guionesEnLaCSP(t *testing.T, page, csp string) {
	t.Helper()
	guiones := guionEnLinea.FindAllStringSubmatch(page, -1)
	if len(guiones) == 0 {
		t.Fatal("la página no lleva guiones")
	}
	for _, g := range guiones {
		sum := sha256.Sum256([]byte(g[1]))
		if !strings.Contains(csp, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'") {
			t.Errorf("guion sin hash en la CSP: %.60q…", g[1])
		}
	}
}

// El puente es la única página del IdP que vive en un iframe, y por eso la más
// delicada: solo se deja incrustar por UN origen de la suite, el que pide, con la
// misma regla que CORS (nunca `x.apps.sytue.eu`, donde corre código de clientes),
// y sin X-Frame-Options que lo contradiga.
func TestElPuenteSoloSeDejaIncrustarPorUnOrigenDeLaSuite(t *testing.T) {
	s := &Server{cfg: Config{Env: pcfg.EnvProd, Issuer: "https://id.sytue.eu"}}
	h := securityHeaders(s.cfg)(http.HandlerFunc(s.handleUnlockBridge))
	for origen, permitido := range map[string]bool{
		"https://mail.sytue.eu":          true,
		"https://corporate.sytue.eu":     true, // host de organización: una etiqueta
		"https://x.apps.sytue.eu":        false,
		"https://pr-1.preview.sytue.eu":  false,
		"https://mail.sytue.eu.evil.com": false,
		"https://evil.example":           false,
		"https://mail.sytue.eu/":         false,
		"https://mail.sytue.eu/x":        false,
		"http://mail.sytue.eu":           false,
		"https://id.sytue.eu":            false,
		"https://mail.sytue.localhost":   false, // dev, no en producción
		"":                               false,
		"https://mail.sytue.eu?x=1":      false,
		"https://a@mail.sytue.eu":        false,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/e2e/bridge?o="+url.QueryEscape(origen), http.NoBody))
		if !permitido {
			if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "SytueE2E") {
				t.Errorf("%q: status %d; quiero 404 sin guion", origen, rec.Code)
			}
			continue
		}
		csp := rec.Header().Get("Content-Security-Policy")
		if rec.Code != http.StatusOK || !strings.Contains(csp, "frame-ancestors "+origen+";") {
			t.Fatalf("%q: status %d, CSP %q", origen, rec.Code, csp)
		}
		if strings.Contains(csp, "*") || strings.Contains(csp, "'unsafe-inline'") || strings.Contains(csp, "connect-src 'self'") {
			t.Errorf("%q: CSP demasiado ancha: %q", origen, csp)
		}
		if xfo := rec.Header().Get("X-Frame-Options"); xfo != "" {
			t.Errorf("%q: X-Frame-Options %q impide el iframe que la CSP permite", origen, xfo)
		}
		if !strings.Contains(rec.Body.String(), `{"origin":"`+origen+`"}`) {
			t.Errorf("%q: el guion no recibe el origen validado", origen)
		}
		guionesEnLaCSP(t, rec.Body.String(), csp)
	}
}

// En desarrollo, los hosts de la suite van por http en *.localhost.
func TestElPuenteEnDesarrolloAceptaLaSuiteLocal(t *testing.T) {
	s := &Server{cfg: Config{Env: pcfg.EnvDev, Issuer: "https://id.sytue.localhost"}}
	if _, ok := s.origenDelPuente("https://mail.sytue.localhost"); !ok {
		t.Error("https://mail.sytue.localhost rechazado en dev")
	}
	if _, ok := s.origenDelPuente("https://x.apps.sytue.localhost"); ok {
		t.Error("x.apps aceptado en dev")
	}
}

// La página de inicio de sesión deriva la KEK en el navegador: lleva Argon2id, lo
// común y su guion, y la CSP deja compilar WebAssembly (solo eso) y conoce el hash
// de cada guion. La del segundo factor no tiene contraseña: sin Argon2id.
func TestLaPaginaDeInicioDeSesionDerivaEnElNavegador(t *testing.T) {
	s := &Server{}
	h := securityHeaders(Config{})(http.HandlerFunc(s.handleLoginForm))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/login/?return_to=%2Foauth2%2Fauthorize%3Fclient_id%3Dx", http.NoBody))
	page, csp := rec.Body.String(), rec.Header().Get("Content-Security-Policy")
	for _, parte := range []string{"npmjs.com/package/hash-wasm", "window.SytueE2E", "/login/unlock/salt", "E.withPRF(pk)", "E.rememberPasskey(c)"} {
		if !strings.Contains(page, parte) {
			t.Errorf("la página no lleva %q", parte)
		}
	}
	if !strings.Contains(csp, "script-src 'wasm-unsafe-eval' 'sha256-") || strings.Contains(csp, "'unsafe-eval'") && !strings.Contains(csp, "'wasm-unsafe-eval'") {
		t.Errorf("CSP de la página de inicio de sesión: %q", csp)
	}
	guionesEnLaCSP(t, page, csp)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/login/?step_up=1", http.NoBody))
	if strings.Contains(rec.Body.String(), "npmjs.com/package/hash-wasm") || !strings.Contains(rec.Body.String(), "E.rememberPasskey(c)") {
		t.Error("el segundo factor debe pedir la PRF de la passkey y no cargar Argon2id")
	}
	if strings.Contains(rec.Header().Get("Content-Security-Policy"), "wasm") {
		t.Error("el segundo factor no compila WebAssembly")
	}
	guionesEnLaCSP(t, rec.Body.String(), rec.Header().Get("Content-Security-Policy"))
}

// El relevo solo se pinta cuando la app de la suite lo pide; una app de terceros
// o una nativa sin clave válida reciben la redirección de siempre.
func TestElRelevoSoloSiUnaAppDeLaSuiteLoPide(t *testing.T) {
	// El generador de P-256: un punto válido cualquiera.
	g, err := hex.DecodeString("04" + "6b17d1f2e12c4247f8bce6e563a440f277037d812deb33a0f4a13945d898c296" +
		"4fe342e2fe1a7f9b8ee7eb4a7c0f9e162bce33576b315ececbb6406837bf51f5")
	if err != nil {
		t.Fatal(err)
	}
	clave := base64.RawURLEncoding.EncodeToString(g)
	web := domain.Client{ID: "sytue-mail", Type: domain.ClientConfidential}
	nativa := domain.Client{ID: "sytue-desktop", Type: domain.ClientPublic}
	terceros := domain.Client{ID: "app", Type: domain.ClientPublic, OrgID: "acme"}
	for _, c := range []struct {
		nombre string
		req    authzRequest
		client domain.Client
		ok     bool
		key    string
	}{
		{"web lo pide", authzRequest{Unlock: true}, web, true, ""},
		{"web no lo pide", authzRequest{}, web, false, ""},
		// La clave efímera del puente de la app (Safari aparta su almacén): se usa.
		{"web con la clave de su puente", authzRequest{Unlock: true, UnlockKey: clave}, web, true, clave},
		{"web con clave rota", authzRequest{Unlock: true, UnlockKey: "abc"}, web, true, ""},
		{"web con clave pero sin pedirlo", authzRequest{UnlockKey: clave}, web, false, ""},
		{"nativa con clave", authzRequest{UnlockKey: clave}, nativa, true, clave},
		{"nativa con clave rota", authzRequest{UnlockKey: "abc"}, nativa, false, ""},
		{"nativa sin clave", authzRequest{Unlock: true}, nativa, false, ""},
		{"terceros", authzRequest{Unlock: true, UnlockKey: clave}, terceros, false, ""},
	} {
		key, ok := quiereRelevo(c.req, c.client)
		if ok != c.ok || key != c.key {
			t.Errorf("%s: (%q, %v); quiero (%q, %v)", c.nombre, key, ok, c.key, c.ok)
		}
	}
}

// Los datos del relevo van en un bloque JSON dentro del documento: un destino
// hostil no puede cerrarlo y meter un guion.
func TestElRelevoNoSeDejaInyectarPorElDestino(t *testing.T) {
	datos := relevoDatos{Sub: "u", Next: "https://x/</script><script>alert(1)</script>"}
	page, err := relevoPage("es", "https://x/cb?code=1&state=2", "", relevoSalidas{}, datos)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page, "<script>alert") || !strings.Contains(page, `\u003c/script\u003e\u003cscript\u003ealert(1)`) {
		t.Fatal("el destino cierra el bloque de datos")
	}
	for _, id := range []string{`id="e2e-relay"`, `id="e2e-lost"`, `id="e2e-passkey-first" hidden`, `id="e2e-restart" disabled`, `id="e2e-understood"`, "<noscript>"} {
		if !strings.Contains(page, id) {
			t.Errorf("al relevo le falta %s", id)
		}
	}
	for _, id := range []string{`id="e2e-confirm"`, `id="e2e-failed"`} {
		if strings.Contains(page, id) {
			t.Errorf("sin clave de puente, al relevo le sobra %s", id)
		}
	}
	guionesEnLaCSP(t, page, cspScriptHashes)

	// Con la clave del puente de una app web: la salida tecleada, y ninguna pregunta.
	// La clave que este navegador ya tiene se entrega sin pedir un clic.
	login := `/oauth2/authorize?client_id=a&prompt=login&x="><script>alert(2)</script>`
	datos.Login = login
	page, err = relevoPage("es", "https://x/cb?code=1&state=2", login, relevoSalidas{}, datos)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page, "<script>alert") {
		t.Fatal("la entrada tecleada cierra su atributo")
	}
	for _, id := range []string{`id="e2e-failed" hidden`, `id="e2e-retry"`} {
		if !strings.Contains(page, id) {
			t.Errorf("al relevo del puente le falta %s", id)
		}
	}
	for _, id := range []string{`id="e2e-confirm"`, `id="e2e-confirm-go"`} {
		if strings.Contains(page, id) {
			t.Errorf("el relevo del puente no pregunta: le sobra %s", id)
		}
	}
	guionesEnLaCSP(t, page, cspScriptHashes)
}

// El aviso de «Empezar de cero» sale ahora también cuando lo usado nunca tuvo sobre
// (la clave solo la cerraban passkeys), y entonces no puede hablar de una contraseña
// restablecida; y si una passkey de la persona todavía abre la clave, lo dice antes
// de que la borre empezando de cero (hallazgos 28 y 41). relay.js elige qué párrafo
// enseña; la página tiene que traer los tres.
// VISTO EN ROJO (2026-12-06): al relevo le falta <p class="sub" id="e2e-lost-changed">Tu contraseña ya no abre la clave que prote
// (y «la clave e2e.lost_new_body no está en el catálogo»).
func TestElAvisoDeEmpezarDeCeroDiceQueEntradaFallaYSiUnaPasskeyAunAbre(t *testing.T) {
	page, err := relevoPage("es", "https://x/cb?code=1&state=2", "", relevoSalidas{}, relevoDatos{Sub: "u"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<p class="sub" id="e2e-lost-changed">` + html.EscapeString(i18n.T("es", "e2e.lost_body")) + `</p>`,
		`<p class="sub" id="e2e-lost-new" hidden>` + html.EscapeString(i18n.T("es", "e2e.lost_new_body")) + `</p>`,
		`<p class="sub" id="e2e-lost-passkey" hidden>` + html.EscapeString(i18n.T("es", "e2e.lost_passkey")) + `</p>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("al relevo le falta %.80s", want)
		}
	}
	for _, clave := range []string{"e2e.lost_new_body", "e2e.lost_passkey"} {
		if i18n.T("es", clave) == clave {
			t.Errorf("la clave %s no está en el catálogo", clave)
		}
	}
	guionesEnLaCSP(t, page, cspScriptHashes)
}

// Cuando el servidor rechaza empezar de cero, el relevo dice qué falta y por dónde
// se sale: volver a entrar (con esta misma autorización, que vuelve aquí) y «Mi
// cuenta», donde se añade una passkey que verifique. Antes volvía a la app sin
// decir nada y la persona repetía lo mismo sin fin (hallazgo de la revisión sobre
// 28 y 41). relay.js elige el párrafo según el código del 403.
// VISTO EN ROJO (2026-12-06): al relevo le falta <p class="sub" id="e2e-reset-reauth" hidden>e2e.reset_reauth</p>
// (y «la clave e2e.reset_verify no está en el catálogo»).
func TestElRelevoDiceLaSalidaCuandoNoDejaEmpezarDeCero(t *testing.T) {
	reentrar := `/oauth2/authorize?client_id=a&prompt=login&x="><script>alert(3)</script>`
	page, err := relevoPage("es", "https://x/cb?code=1&state=2", "", relevoSalidas{Reentrar: reentrar}, relevoDatos{Sub: "u"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page, "<script>alert") {
		t.Fatal("la vuelta a entrar cierra su atributo")
	}
	for _, want := range []string{
		`<p class="sub" id="e2e-reset-reauth" hidden>` + html.EscapeString(i18n.T("es", "e2e.reset_reauth")) + `</p>`,
		`<p class="sub" id="e2e-reset-verify" hidden>` + html.EscapeString(i18n.T("es", "e2e.reset_verify")) + `</p>`,
		`<div id="e2e-reset-ways" hidden>`,
		`href="` + html.EscapeString(reentrar) + `">` + html.EscapeString(i18n.T("es", "e2e.sign_in_again")) + `</a>`,
		`href="/account">` + html.EscapeString(i18n.T("es", "account.title")) + `</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("al relevo le falta %.80s", want)
		}
	}
	for _, clave := range []string{"e2e.reset_reauth", "e2e.reset_verify", "e2e.sign_in_again"} {
		if i18n.T("es", clave) == clave {
			t.Errorf("la clave %s no está en el catálogo", clave)
		}
	}
	guionesEnLaCSP(t, page, cspScriptHashes)
}

// Una cuenta sin contraseña de Sytue (alta por SSO, o solo con passkeys) que no
// obtiene la clave de desbloqueo leía «vuelve a iniciar sesión escribiendo tu
// contraseña», una contraseña que no tiene: las apps de la bóveda le quedaban
// inutilizables sin que ninguna pantalla dijera la salida, que existe (añadir una
// passkey en «Mi cuenta» y entrar con ella: sin huella, crea la clave). El aviso del
// puente lo dice ahora (hallazgo 28-sso-sin-factor).
// VISTO EN ROJO (2026-12-06): al relevo de una cuenta sin contraseña le falta <p class="sub">e2e.failed_no_password</p>
// (y «le sobra Iniciar sesión con tu contraseña»).
func TestElAvisoDelPuenteSinContrasenaNoPideTeclearla(t *testing.T) {
	login := "/oauth2/authorize?client_id=a&prompt=login"
	datos := relevoDatos{Sub: "u", Login: login}
	page, err := relevoPage("es", "https://x/cb?code=1&state=2", login, relevoSalidas{Reentrar: login, SinContrasena: true}, datos)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<p class="sub">` + html.EscapeString(i18n.T("es", "e2e.failed_no_password")) + `</p>`,
		`id="e2e-retry" href="` + html.EscapeString(login) + `">` + html.EscapeString(i18n.T("es", "e2e.retry_passkey")) + `</a>`,
		`href="/account">` + html.EscapeString(i18n.T("es", "account.title")) + `</a>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("al relevo de una cuenta sin contraseña le falta %.80s", want)
		}
	}
	for _, sobra := range []string{i18n.T("es", "e2e.failed_body"), i18n.T("es", "e2e.retry")} {
		if strings.Contains(page, html.EscapeString(sobra)) {
			t.Errorf("al relevo de una cuenta sin contraseña le sobra %.60s", sobra)
		}
	}
	for _, clave := range []string{"e2e.failed_no_password", "e2e.retry_passkey"} {
		if i18n.T("es", clave) == clave {
			t.Errorf("la clave %s no está en el catálogo", clave)
		}
	}
	// Con contraseña, lo de siempre.
	page, err = relevoPage("es", "https://x/cb?code=1&state=2", login, relevoSalidas{Reentrar: login}, datos)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page, html.EscapeString(i18n.T("es", "e2e.failed_body"))) {
		t.Error("con contraseña, el aviso del puente pide teclearla")
	}
	guionesEnLaCSP(t, page, cspScriptHashes)
}

// Empezar de cero sin identificación suficiente se rechaza, y el relevo tiene que
// saber por qué para decir la salida: si solo es vieja, basta volver a entrar; si
// a la sesión le falta el segundo factor verificado (una llave sin PIN da
// `webauthn` a secas, y registrar una passkey activa el MFA), volver a entrar con
// la misma llave daría lo mismo para siempre. Antes las dos eran el mismo 403 y el
// relevo volvía a la app sin decir nada (hallazgo de la revisión sobre 28 y 41).
// VISTO EN ROJO (2026-12-06): passkey sin verificación, recién: unlock_reset_reauth, quiero unlock_reset_verify.
func TestEmpezarDeCeroDiceQueLeFaltaALaSesion(t *testing.T) {
	ahora := time.Now()
	conMFA := domain.User{MFAEnabled: true}
	sinMFA := domain.User{}
	for _, c := range []struct {
		nombre string
		sess   domain.Session
		u      domain.User
		quiero string
	}{
		{"contraseña sin MFA, recién", domain.Session{AuthTime: ahora, AMR: []string{"pwd"}}, sinMFA, ""},
		{"contraseña sin MFA, hace diez minutos", domain.Session{AuthTime: ahora.Add(-10 * time.Minute), AMR: []string{"pwd"}}, sinMFA, "unlock_reset_reauth"},
		{"passkey con verificación, recién", domain.Session{AuthTime: ahora, AMR: []string{"webauthn", "mfa"}}, conMFA, ""},
		{"passkey con verificación, hace diez minutos", domain.Session{AuthTime: ahora.Add(-10 * time.Minute), AMR: []string{"webauthn", "mfa"}}, conMFA, "unlock_reset_reauth"},
		{"contraseña y código, recién", domain.Session{AuthTime: ahora, AMR: []string{"pwd", "mfa"}}, conMFA, ""},
		{"passkey sin verificación, recién", domain.Session{AuthTime: ahora, AMR: []string{"webauthn"}}, conMFA, "unlock_reset_verify"},
		{"passkey sin verificación, hace diez minutos", domain.Session{AuthTime: ahora.Add(-10 * time.Minute), AMR: []string{"webauthn"}}, conMFA, "unlock_reset_verify"},
		{"contraseña sola con MFA, recién", domain.Session{AuthTime: ahora, AMR: []string{"pwd"}}, conMFA, "unlock_reset_verify"},
	} {
		got := ""
		var apiErr *httpx.Error
		if err := porQueNoEmpezarDeCero(c.sess, c.u); errors.As(err, &apiErr) {
			got = apiErr.Code
		} else if err != nil {
			t.Fatalf("%s: %v no es un error de la API", c.nombre, err)
		}
		if got != c.quiero {
			t.Errorf("%s: %s, quiero %s", c.nombre, cmp.Or(got, "sin error"), cmp.Or(c.quiero, "sin error"))
		}
	}
}

// Borrar la última passkey con sobre dejaba la cuenta sin sobres y sin huella, y el
// siguiente inicio de sesión en un navegador sin la clave creaba otra en silencio:
// lo cerrado con la anterior (bóvedas de Drive y Mail) quedaba ilegible y los
// navegadores que aún la tenían la tiraban (hallazgo 29). El almacén deja ahora una
// lápida (la fila sin nada que abrir, solo la huella): el relevo tiene que seguir
// viendo esa huella, aunque no haya sobres que abrir.
// VISTO EN ROJO (2026-12-06): huella "", quiero "aGVsbG8tbGFwaWRh".
func TestLaLapidaDeLosSobresConservaLaHuellaDeLaClave(t *testing.T) {
	s := &Server{unlockSaltKey: []byte("sal-del-servicio")}
	lapida := store.UnlockEnvelopeRow{Kind: recoverywrap.KindPasskey, CredentialID: "Y3JlZA", Hint: "aGVsbG8tbGFwaWRh", Envelope: []byte(`{}`)}
	kdf, sobres, huella := s.sobresDeLaPersona("u", []store.UnlockEnvelopeRow{lapida})
	if huella != lapida.Hint {
		t.Fatalf("huella %q, quiero %q", huella, lapida.Hint)
	}
	if len(sobres) != 0 {
		t.Fatalf("la lápida no es un sobre que abrir: %+v", sobres)
	}
	if !bytes.Equal(kdf.Salt, s.saltKDF("user", "u").Salt) {
		t.Fatal("sin sobre de contraseña, la sal es la derivada de siempre")
	}
}

// El puente de una app web que trae su clave no obliga a teclear la contraseña si
// hay sesión: una clave para toda la cuenta, no una entrada por app. La entrada
// tecleada la pide el relevo, una sola vez, y esa ya no se salta.
func TestElPuenteDeUnaAppWebNoObligaATeclearDosVeces(t *testing.T) {
	pub, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clave := base64.RawURLEncoding.EncodeToString(pub.PublicKey().Bytes())
	web := domain.Client{ID: "sytue-mail", Type: domain.ClientConfidential}
	nativa := domain.Client{ID: "sytue-desktop", Type: domain.ClientPublic}
	terceros := domain.Client{ID: "app", Type: domain.ClientPublic, OrgID: "acme"}
	base := "/oauth2/authorize?client_id=a&prompt=login&state=s&sytue_unlock=1"
	for _, c := range []struct {
		nombre string
		uri    string
		req    authzRequest
		client domain.Client
		quiero bool
	}{
		{"web con la clave de su puente", base, authzRequest{Unlock: true, UnlockKey: clave}, web, true},
		{"web sin clave", base, authzRequest{Unlock: true}, web, false},
		{"web con clave rota", base, authzRequest{Unlock: true, UnlockKey: "abc"}, web, false},
		{"la entrada que pide el relevo", base + "&" + paramTecleado + "=1", authzRequest{Unlock: true, UnlockKey: clave}, web, false},
		{"nativa", base, authzRequest{UnlockKey: clave}, nativa, false},
		{"terceros", base, authzRequest{Unlock: true, UnlockKey: clave}, terceros, false},
	} {
		r := httptest.NewRequest(http.MethodGet, c.uri, http.NoBody)
		if got := entregaSinTeclear(r, c.req, c.client); got != c.quiero {
			t.Errorf("%s: %v; quiero %v", c.nombre, got, c.quiero)
		}
	}
	r := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?client_id=a&state=s", http.NoBody)
	tecleada := httptest.NewRequest(http.MethodGet, uriTecleada(r), http.NoBody)
	if !pidePromptLogin(tecleada) || tecleada.URL.Query().Get(paramTecleado) != "1" || tecleada.URL.Query().Get("state") != "s" {
		t.Fatalf("entrada tecleada = %q", tecleada.URL.RequestURI())
	}
	// La vuelta del inicio de sesión conserva la marca: no vuelve a saltarse.
	vuelta := httptest.NewRequest(http.MethodGet, uriSinPrompt(tecleada), http.NoBody)
	if pidePromptLogin(vuelta) || entregaSinTeclear(vuelta, authzRequest{Unlock: true, UnlockKey: clave}, web) {
		t.Fatalf("la vuelta = %q vuelve a pedir o a saltarse la entrada", vuelta.URL.RequestURI())
	}
}

// `prompt=login` obliga a entrar otra vez, y la vuelta ya no lo lleva: si lo
// llevara, cada vuelta pediría otro inicio de sesión.
func TestLaVueltaDePromptLoginNoLoRepite(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?client_id=a&prompt=login&state=s", http.NoBody)
	if !pidePromptLogin(r) {
		t.Fatal("prompt=login no detectado")
	}
	if got := uriSinPrompt(r); strings.Contains(got, "prompt") || !strings.Contains(got, "state=s") {
		t.Fatalf("vuelta = %q", got)
	}
	r = httptest.NewRequest(http.MethodGet, "/oauth2/authorize?prompt=consent+login", http.NoBody)
	if !pidePromptLogin(r) {
		t.Fatal("prompt con varios valores")
	}
	r = httptest.NewRequest(http.MethodGet, "/oauth2/authorize?prompt=none&x=1", http.NoBody)
	if pidePromptLogin(r) {
		t.Fatal("prompt=none no es login")
	}
}

// La página de cierre de sesión borra el almacén del desbloqueo antes de irse.
func TestElCierreDeSesionOlvidaLaClaveDeDesbloqueo(t *testing.T) {
	page := logoutSweepPage("es", nil, "https://www.sytue.eu/")
	if !strings.Contains(page, "E.store.clear()") || !strings.Contains(page, "window.SytueE2E") {
		t.Fatal("el cierre no borra el almacén del desbloqueo")
	}
	guionesEnLaCSP(t, page, cspScriptHashes)
}

// Passkey preferida, contraseña de respaldo (ADR 0085): en un navegador donde la
// última persona que entró tiene una passkey que abre su cifrado, la página ofrece
// PRIMERO la passkey, como botón principal, y la contraseña debajo; sin esa señal,
// la de siempre. En los dos casos hay un solo botón de passkey y el formulario de
// contraseña sigue ahí.
func TestLaPaginaDeInicioOfrecePrimeroLaPasskeySiLaCuentaLaTiene(t *testing.T) {
	s := &Server{}
	h := securityHeaders(Config{})(http.HandlerFunc(s.handleLoginForm))
	pagina := func(cookie bool) string {
		req := httptest.NewRequest(http.MethodGet, "/login/", http.NoBody)
		if cookie {
			req.AddCookie(&http.Cookie{Name: passkeyFirstCookie, Value: "1"})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		guionesEnLaCSP(t, rec.Body.String(), rec.Header().Get("Content-Security-Policy"))
		return rec.Body.String()
	}
	for _, c := range []struct {
		cookie         bool
		passkeyPrimero bool
	}{{false, false}, {true, true}} {
		p := pagina(c.cookie)
		boton, form := strings.Index(p, `id="passkey-btn"`), strings.Index(p, `<form method="post" action="/login/">`)
		if boton < 0 || form < 0 || strings.Count(p, `id="passkey-btn"`) != 1 || !strings.Contains(p, `name="password"`) {
			t.Fatalf("cookie=%v: falta el botón, el formulario o hay dos botones", c.cookie)
		}
		if (boton < form) != c.passkeyPrimero || strings.Contains(p, `class="pk-btn pk-first"`) != c.passkeyPrimero {
			t.Errorf("cookie=%v: passkey primero = %v, quiero %v", c.cookie, boton < form, c.passkeyPrimero)
		}
		// Y donde el navegador lo permite, la passkey en el autocompletado del campo.
		if !strings.Contains(p, "mediation:'conditional'") || !strings.Contains(p, "'username webauthn'") {
			t.Errorf("cookie=%v: sin mediación condicional", c.cookie)
		}
	}

	// La señal la pone el relevo según los sobres de la persona: con uno de passkey,
	// sí; con solo el de contraseña, se quita.
	rec := httptest.NewRecorder()
	s.recordarPasskeyPrimero(rec, []recoverywrap.Envelope{{Kind: recoverywrap.KindPassword}, {Kind: recoverywrap.KindPasskey}})
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].Value != "1" || !c[0].HttpOnly || c[0].MaxAge <= 0 {
		t.Fatalf("con passkey: %+v", c)
	}
	rec = httptest.NewRecorder()
	s.recordarPasskeyPrimero(rec, []recoverywrap.Envelope{{Kind: recoverywrap.KindPassword}})
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].MaxAge >= 0 {
		t.Fatalf("sin passkey: %+v", c)
	}
}

// /e2e/passkey solo vuelve a una ruta de Sytue ID o a una app de la suite: nunca a
// otro sitio (sería una redirección abierta con la sesión).
func TestLaPasskeyNuevaSoloVuelveALaSuite(t *testing.T) {
	s := &Server{cfg: Config{Env: pcfg.EnvProd, Issuer: "https://id.sytue.eu"}}
	for v, quiero := range map[string]string{
		"/account?pk=ok#claves":                       "/account?pk=ok#claves",
		"https://id.sytue.eu/account/seguridad?x=1#c": "/account/seguridad?x=1#c",
		"https://account.sytue.eu/account":            "https://account.sytue.eu/account",
		"https://mail.sytue.eu/mail/":                 "https://mail.sytue.eu/mail/",
		"//evil.example/x":                            "",
		"https://evil.example/":                       "",
		"https://x.apps.sytue.eu/":                    "",
		"/\\evil.example":                             "",
		"javascript:alert(1)":                         "",
		"https://a@mail.sytue.eu/":                    "",
		// La URL del propio origen se reduce a su ruta: `//evil` sería otro sitio.
		"https://id.sytue.eu//evil.example/x": "",
		"https://id.sytue.eu/\\evil.example":  "/%5Cevil.example",
		// Los navegadores quitan el TAB antes de interpretar: `/\t/evil` es `//evil`.
		"/\t/evil.example":                         "",
		"/\\/evil.example":                         "",
		"data:text/html,<script>alert(1)</script>": "",
		"ftp://mail.sytue.eu/":                     "",
	} {
		got, ok := s.vueltaDelAlta(v)
		if (quiero == "") == ok || got != quiero {
			t.Errorf("%q: %q %v; quiero %q", v, got, ok, quiero)
		}
	}
}

// El puente de «Mi cuenta» (su alias `account.<dominio>` y el del propio origen de
// Sytue ID, /e2e/cuenta) es el único que rehace el sobre de contraseña: lleva
// Argon2id y su CSP compila WebAssembly. El de cualquier otra app, no.
func TestSoloElPuenteDeLaCuentaRehaceLaContrasena(t *testing.T) {
	s := &Server{cfg: Config{Env: pcfg.EnvProd, Issuer: "https://id.sytue.eu"}}
	pedir := func(h http.HandlerFunc, ruta string) (string, string) {
		rec := httptest.NewRecorder()
		securityHeaders(s.cfg)(h).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ruta, http.NoBody))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d", ruta, rec.Code)
		}
		guionesEnLaCSP(t, rec.Body.String(), rec.Header().Get("Content-Security-Policy"))
		return rec.Body.String(), rec.Header().Get("Content-Security-Policy")
	}
	page, csp := pedir(s.handleUnlockBridge, "/e2e/bridge?o="+url.QueryEscape("https://mail.sytue.eu"))
	if strings.Contains(page, `"password":true`) || strings.Contains(page, "npmjs.com/package/hash-wasm") || strings.Contains(csp, "wasm") {
		t.Error("el puente de Mail no debe poder rehacer la contraseña")
	}
	if !strings.Contains(csp, "img-src 'self'") {
		t.Error("la CSP del puente debe permitir img-src 'self' para el favicon declarado en head")
	}
	page, csp = pedir(s.handleUnlockBridge, "/e2e/bridge?o="+url.QueryEscape("https://account.sytue.eu"))
	if !strings.Contains(page, `"password":true`) || !strings.Contains(page, "npmjs.com/package/hash-wasm") || !strings.Contains(csp, "'wasm-unsafe-eval'") {
		t.Error("el puente del alias de «Mi cuenta» debe poder rehacer la contraseña")
	}
	page, csp = pedir(s.handleUnlockBridgeCuenta, "/e2e/cuenta")
	if !strings.Contains(page, `"origin":"https://id.sytue.eu"`) || !strings.Contains(page, `"password":true`) ||
		!strings.Contains(csp, "frame-ancestors 'self';") {
		t.Errorf("/e2e/cuenta: %q", csp)
	}
}

// D4: la primera clave la crea una passkey solo en una cuenta que no ha tenido
// nunca ninguna (ni la lápida) y que no tiene contraseña. Una cuenta CON contraseña
// que da de alta una passkey antes de haber desbloqueado nunca sigue como hasta
// ahora: la clave se crea con sobre de contraseña en su siguiente inicio de sesión.
// Si la creara la passkey, un inicio de sesión con la contraseña en otro equipo
// encontraría la huella sin sobre de contraseña y acabaría en «empezar de cero».
//
// VISTO EN ROJO (2026-12-07): con la regla solo sobre la huella (`hint == ""`),
// «con contraseña y sin filas: true; quiero false».
func TestLaPrimeraClaveLaCreaLaPasskeySoloSinContrasenaNiHuella(t *testing.T) {
	for _, c := range []struct {
		nombre string
		hint   string
		u      domain.User
		quiero bool
	}{
		{"sin contraseña y sin filas", "", domain.User{}, true},
		{"con contraseña y sin filas", "", domain.User{PasswordHash: "$argon2id$x"}, false},
		{"sin contraseña, con clave o lápida", "aGVsbG8", domain.User{}, false},
		{"con contraseña y con clave", "aGVsbG8", domain.User{PasswordHash: "$argon2id$x"}, false},
	} {
		if got := passkeyCreaLaPrimeraClave(c.hint, c.u); got != c.quiero {
			t.Errorf("%s: %v; quiero %v", c.nombre, got, c.quiero)
		}
	}
}

// El botón «Añadir una passkey» del aviso del puente no puede llevar al destino del
// relevo: su código caduca a los 60 s y ningún alta cabe ahí. Lleva a
// /e2e/passkey/nueva con la vuelta a esta misma autorización, que emite otro código
// y entrega la clave ya creada. Esa vuelta es la de quien se identifica
// (vueltaTrasIdentificarse): sin `prompt`, y sin `max_age`, que tras una
// reidentificación (`max_age=0`) mandaba a otro SSO completo; en su lugar, la marca
// de reidentificación.
//
// VISTO EN ROJO (2026-12-07): con uriSinPrompt, la vuelta de una reidentificación
// seguía llevando `max_age:[0]` y no llevaba sytue_reauth.
func TestElRelevoLlevaAAnadirLaPasskeyConLaVueltaDeQuienSeIdentifica(t *testing.T) {
	sinContrasena := domain.User{}
	base := "/oauth2/authorize?client_id=sytue-mail&prompt=login&state=st&code_challenge=cc&code_challenge_method=S256" +
		"&sytue_unlock=1&sytue_unlock_key=K&sytue_unlock_typed=1"
	vuelta := func(t *testing.T, alta string) url.Values {
		t.Helper()
		u, err := url.Parse(alta)
		if err != nil || u.Path != "/e2e/passkey/nueva" {
			t.Fatalf("alta = %q", alta)
		}
		back, err := url.Parse(u.Query().Get("return_to"))
		if err != nil || back.Path != "/oauth2/authorize" || !rutaInternaSegura(back.String()) {
			t.Fatalf("vuelta = %q", u.Query().Get("return_to"))
		}
		return back.Query()
	}
	r := httptest.NewRequest(http.MethodGet, base, http.NoBody)
	q := vuelta(t, altaDesdeElRelevo(r, sinContrasena, ""))
	if q.Has("prompt") || q.Get("state") != "st" || q.Get("sytue_unlock_key") != "K" || q.Get("code_challenge") != "cc" ||
		q.Get(paramTecleado) != "1" || q.Has(paramReidentificar) {
		t.Fatalf("la vuelta pierde o añade algo: %v", q)
	}
	// Tras una reidentificación (soltar una fuente, vaciar una bóveda).
	r = httptest.NewRequest(http.MethodGet, base+"&max_age=0", http.NoBody)
	q = vuelta(t, altaDesdeElRelevo(r, sinContrasena, ""))
	if q.Has("max_age") || q.Get(paramReidentificar) != "1" || q.Has("prompt") {
		t.Fatalf("la vuelta de una reidentificación: %v", q)
	}
	// Por POST la URL no lleva los parámetros; con huella (lápida o clave en otro
	// dispositivo) una passkey nueva no abriría nada y volvería al mismo aviso; con
	// contraseña, la clave la crea el siguiente inicio de sesión con ella.
	for nombre, c := range map[string]struct {
		metodo string
		u      domain.User
		hint   string
	}{
		"POST":           {http.MethodPost, sinContrasena, ""},
		"con huella":     {http.MethodGet, sinContrasena, "aGVsbG8"},
		"con contraseña": {http.MethodGet, domain.User{PasswordHash: "$argon2id$x"}, ""},
	} {
		r := httptest.NewRequest(c.metodo, base, http.NoBody)
		if got := altaDesdeElRelevo(r, c.u, c.hint); got != "" {
			t.Errorf("%s: %q; quiero ninguno", nombre, got)
		}
	}
}

var seccionFallida = regexp.MustCompile(`(?s)<section id="e2e-failed" hidden>(.*?)</section>`)

// El aviso del puente de una cuenta sin clave y sin contraseña ofrece crearla: el
// botón principal es «Añadir una passkey». «Iniciar sesión con una passkey» solo si
// ya tiene alguna (sin ninguna llevaba a otro SSO y al mismo aviso), y sin «Mi
// cuenta»: desde ahí se perdía la vuelta a la app.
//
// VISTO EN ROJO (2026-12-07): con el aviso de antes faltaban el botón y el texto
// e2e.failed_no_key, seguía el enlace a /account y «Iniciar sesión con una
// passkey» salía también sin passkeys.
func TestElAvisoDelPuenteOfreceAnadirLaPasskeyALaCuentaSinClave(t *testing.T) {
	login := "/oauth2/authorize?client_id=a&prompt=login"
	alta := "/e2e/passkey/nueva?return_to=%2Foauth2%2Fauthorize%3Fclient_id%3Da%26x%3D%22%3E"
	datos := relevoDatos{Sub: "u", Login: login}
	for _, conPasskeys := range []bool{false, true} {
		page, err := relevoPage("es", "https://x/cb?code=1&state=2", login,
			relevoSalidas{Reentrar: login, SinContrasena: true, AnadirPasskey: alta, ConPasskeys: conPasskeys}, datos)
		if err != nil {
			t.Fatal(err)
		}
		m := seccionFallida.FindStringSubmatch(page)
		if m == nil {
			t.Fatal("sin el aviso del puente")
		}
		for _, want := range []string{
			`<a class="cta" href="` + html.EscapeString(alta) + `">` + html.EscapeString(i18n.T("es", "e2e.add_passkey")) + `</a>`,
			`<p class="sub">` + html.EscapeString(i18n.T("es", "e2e.failed_no_key")) + `</p>`,
			html.EscapeString(i18n.T("es", "e2e.continue")),
		} {
			if !strings.Contains(m[1], want) {
				t.Errorf("con passkeys=%v, al aviso le falta %.80s", conPasskeys, want)
			}
		}
		if strings.Contains(m[1], `href="/account"`) {
			t.Errorf("con passkeys=%v, el aviso sigue mandando a «Mi cuenta»", conPasskeys)
		}
		if got := strings.Contains(m[1], `id="e2e-retry"`); got != conPasskeys {
			t.Errorf("con passkeys=%v, «Iniciar sesión con una passkey» = %v", conPasskeys, got)
		}
		guionesEnLaCSP(t, page, cspScriptHashes)
	}
	for _, clave := range []string{"e2e.add_passkey", "e2e.failed_no_key"} {
		if i18n.T("es", clave) == clave {
			t.Errorf("la clave %s no está en el catálogo", clave)
		}
	}
	// Sin el alta (con huella, con contraseña, o por POST), el aviso de siempre.
	page, err := relevoPage("es", "https://x/cb?code=1&state=2", login, relevoSalidas{Reentrar: login, SinContrasena: true}, datos)
	if err != nil {
		t.Fatal(err)
	}
	m := seccionFallida.FindStringSubmatch(page)
	if len(m) < 2 || strings.Contains(m[1], `class="cta"`) || !strings.Contains(m[1], `href="/account"`) ||
		!strings.Contains(m[1], html.EscapeString(i18n.T("es", "e2e.failed_no_password"))) {
		t.Fatal("sin el alta, el aviso del puente cambió")
	}
}

var datosDelAlta = regexp.MustCompile(`<script type="application/json" id="e2e-passkey">(.*?)</script>`)

// /e2e/passkey le dice a su guion si la passkey crea la primera clave (`first`) y
// trae el aviso de una passkey sin PRF, con «Añadir otra passkey» (de vuelta a donde
// iba) y «Seguir sin desbloquear».
//
// VISTO EN ROJO (2026-12-07): con `first` fuera del JSON el bloque no lo llevaba;
// con la sección renombrada, «a la página le falta <section id="e2e-passkey-noprf"
// hidden>».
func TestLaPaginaDelAltaDiceSiCreaLaClaveYSiLaPasskeyNoTienePRF(t *testing.T) {
	next := "https://mail.sytue.eu/auth/callback?code=c&state=s"
	for _, first := range []bool{false, true} {
		page, err := paginaDelAltaDePasskey("es", passkeyDatos{Sub: "u", Cred: "AAAA", RPID: "sytue.eu", Next: next, First: first})
		if err != nil {
			t.Fatal(err)
		}
		m := datosDelAlta.FindStringSubmatch(page)
		if len(m) < 2 || !strings.Contains(m[1], `"first":`+map[bool]string{false: "false", true: "true"}[first]) {
			t.Fatalf("first=%v: bloque %q", first, m)
		}
		for _, want := range []string{
			`<section id="e2e-passkey-noprf" hidden>`,
			html.EscapeString(i18n.T("es", "e2e.passkey_no_prf")),
			`href="` + html.EscapeString(withReturnTo("/e2e/passkey/nueva", next)) + `">` + html.EscapeString(i18n.T("es", "e2e.add_another_passkey")) + `</a>`,
			`href="` + html.EscapeString(next) + `">` + html.EscapeString(i18n.T("es", "e2e.continue")) + `</a>`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("first=%v: a la página le falta %.90s", first, want)
			}
		}
		guionesEnLaCSP(t, page, cspScriptHashes)
	}
}

// /e2e/passkey/nueva: la página a la que lleva el aviso del puente. Da de alta la
// passkey con el mismo bloque que «Mi cuenta», en el origen de Sytue ID, y con las
// vueltas en el propio bloque: tras crearla, a /e2e/passkey y de ahí a `next`; si
// el autenticador no tiene PRF, a sí misma con el aviso; si el alta pide
// identificarse otra vez, al inicio de sesión de vuelta aquí.
//
// VISTO EN ROJO (2026-12-07): con la página vacía le faltaba todo; redirigiendo sin
// sesión a `next`, «302 "/oauth2/authorize?…"; quiero "/login/?return_to=…"» y
// «"//evil.example/x" sin sesión: 302 "/account"».
func TestLaPaginaDeLaPasskeyNuevaVuelveALaAutorizacion(t *testing.T) {
	next := "/oauth2/authorize?client_id=sytue-mail&state=st&sytue_unlock=1"
	aqui := withReturnTo("/e2e/passkey/nueva", next)
	for _, c := range []struct {
		primera, sinPRF bool
	}{{true, false}, {true, true}, {false, false}} {
		page := paginaPasskeyNueva("es", next, "", c.primera, c.sinPRF)
		for _, want := range []string{
			`id="pk-add" hidden`,
			` data-back="` + html.EscapeString(next) + `"`,
			` data-noprf="` + html.EscapeString("/e2e/passkey/nueva?"+url.Values{"pk": {"sinprf"}, "return_to": {next}}.Encode()) + `"`,
			`href="` + html.EscapeString(withReturnTo("/login/", aqui)) + `"`,
			// «Seguir sin desbloquear», a la app sin el relevo (TestSeguirSinDesbloquearDelAltaLlevaALaApp).
			`<a class="btn-link" href="` + html.EscapeString(seguirSinDesbloquear(next)) + `">` + html.EscapeString(i18n.T("es", "e2e.continue")) + `</a>`,
			`<style>` + passkeysCSS + `</style>`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%+v: a la página le falta %.90s", c, want)
			}
		}
		cuerpo := map[bool]string{true: "e2e.add_passkey_body", false: "passkeys.hint"}[c.primera]
		if !strings.Contains(page, html.EscapeString(i18n.T("es", cuerpo))) {
			t.Errorf("%+v: sin el texto %s", c, cuerpo)
		}
		if got := strings.Contains(page, html.EscapeString(i18n.T("es", "e2e.passkey_no_prf"))); got != c.sinPRF {
			t.Errorf("%+v: aviso sin PRF = %v", c, got)
		}
		guionesEnLaCSP(t, page, cspScriptHashes)
	}
	for _, clave := range []string{"e2e.add_passkey_body", "e2e.passkey_no_prf", "e2e.add_another_passkey"} {
		if i18n.T("es", clave) == clave {
			t.Errorf("la clave %s no está en el catálogo", clave)
		}
	}

	// Sin sesión, al inicio de sesión con la vuelta aquí (el enlace del SSO la
	// conserva); una vuelta que no es de la suite se queda en «Mi cuenta».
	s := &Server{cfg: Config{Env: pcfg.EnvProd, Issuer: "https://id.sytue.eu"}}
	for vuelta, quiero := range map[string]string{
		next:               withReturnTo("/login/", aqui),
		"//evil.example/x": withReturnTo("/login/", withReturnTo("/e2e/passkey/nueva", "/account")),
	} {
		rec := httptest.NewRecorder()
		s.handleUnlockPasskeyNueva(rec, httptest.NewRequest(http.MethodGet, withReturnTo("/e2e/passkey/nueva", vuelta), http.NoBody))
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != quiero {
			t.Errorf("%q sin sesión: %d %q; quiero %q", vuelta, rec.Code, rec.Header().Get("Location"), quiero)
		}
	}
}

// El alta (la tarjeta de «Mi cuenta» de Go y /e2e/passkey/nueva) pide SIEMPRE la
// extensión PRF y, si el autenticador no la da, no pasa por /e2e/passkey: va al
// aviso. Antes solo la pedía con el desbloqueo cargado, miraba solo `results` y
// acababa siempre en «passkey añadida». Las vueltas salen del bloque (data-back,
// data-noprf) y solo se siguen si son navegables (comun.js).
//
// VISTO EN ROJO (2026-12-07): con el script de antes le faltaban todos los trozos y
// avisoDelAlta("sinprf") no pintaba nada; sin la recarga, «al script le falta
// "var r=a.href.split('#')[0]===…;if(r){location.reload();}"».
func TestElAltaPidePRFSiempreYAvisaSiNoLaDa(t *testing.T) {
	for _, trozo := range []string{
		`pk.extensions={prf:first?{eval:{first:first}}:{}};`,
		`sinPRF=!pe||(pe.enabled!==true&&!(pe.results&&pe.results.first));`,
		`if(sinPRF){ir(w.dataset.noprf,'/account?pk=sinprf#claves');return;}`,
		// data-back viaja en el return_to: se filtra antes con navigableReturn.
		`var bk=w.dataset.back;if(!(E&&bk&&E.navigableReturn(bk))){bk='/account?pk=ok#claves';}`,
		`ir('/e2e/passkey?cred='+c(cr.rawId)+'&return_to='+encodeURIComponent(bk),'/account?pk=ok#claves');`,
		`a.href=(E&&u&&E.navigableReturn(u))||def;`,
		// La misma página con otro fragmento no recarga al asignarla.
		`var r=a.href.split('#')[0]===location.href.split('#')[0];window.location=a.href;if(r){location.reload();}`,
	} {
		if !strings.Contains(passkeysScript, trozo) {
			t.Errorf("al script le falta %q", trozo)
		}
	}
	// La tarjeta no pone vueltas: el script usa las suyas.
	tarjeta := bloqueAltaPasskey("es", "/account#claves", "", "")
	if strings.Contains(tarjeta, "data-back") || strings.Contains(tarjeta, "data-noprf") {
		t.Fatalf("la tarjeta lleva vueltas vacías: %s", tarjeta)
	}
	if !strings.Contains(tarjeta, avisoVolverAEntrarPasskeys("es")) {
		t.Fatal("la tarjeta perdió el aviso de volver a entrar")
	}
	if got := avisoDelAlta("es", "sinprf"); !strings.Contains(got, html.EscapeString(i18n.T("es", "e2e.passkey_no_prf"))) ||
		!strings.Contains(got, `role="alert"`) {
		t.Fatalf("la tarjeta no avisa de la passkey sin PRF: %s", got)
	}
}

var enlaceSeguir = regexp.MustCompile(`<a class="btn-link" href="([^"]*)">` + regexp.QuoteMeta(html.EscapeString(i18n.T("es", "e2e.continue"))) + `</a>`)

// enlacesSeguir son los «Seguir sin desbloquear» de una página del alta.
func enlacesSeguir(page string) []string {
	ms := enlaceSeguir.FindAllStringSubmatch(page, -1)
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, html.UnescapeString(m[1]))
	}
	return out
}

// «Seguir sin desbloquear» en /e2e/passkey/nueva y en /e2e/passkey (la sección sin
// PRF, la del gesto y la de sin guion) lleva a la app sin desbloquear, como el del
// aviso del puente, que enlaza el destino con su código. No puede enlazar ese
// destino (su código caduca a los 60 s), así que enlaza la misma autorización con
// la marca paramSinDesbloquear, y entregarCodigo redirige al destino nuevo sin
// pasar por el relevo. Sin la marca, el relevo volvía a correr sin clave en el
// navegador: el mismo aviso o, pasados dos minutos desde la identificación, otro
// inicio de sesión completo y después el mismo aviso.
//
// VISTO EN ROJO (2026-12-07): sin la marca, los cinco enlaces de las tres páginas
// acababan en «pinta el relevo otra vez (runtime error: invalid memory address or
// nil pointer dereference)».
//
// Y la vuelta a una app web lleva `#sytue_unlock_skip=1` (destinoSinDesbloquear),
// con la que su puerta no vuelve sola aquí pasada su ventana de tres minutos; a una
// nativa, el destino tal cual. El enlace del alta no lleva la marca de
// reidentificación: como el del aviso del puente, vuelve sin pedir nada más.
//
// VISTO EN ROJO (2026-12-13): con entregarCodigo de antes, los cinco enlaces daban
// «⇒ 302 "https://mail.sytue.eu/auth/callback?code=c0de&state=st"; quiero 302
// "…&state=st#sytue_unlock_skip=1"»; y con seguirSinDesbloquear de antes, «el
// enlace del alta tras reidentificarse pide el segundo factor:
// "/oauth2/authorize?client_id=sytue-mail&state=st&sytue_reauth=1&…"».
func TestSeguirSinDesbloquearDelAltaLlevaALaApp(t *testing.T) {
	pub, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	clave := base64.RawURLEncoding.EncodeToString(pub.PublicKey().Bytes())
	next := "/oauth2/authorize?" + url.Values{
		"client_id": {"sytue-mail"}, "state": {"st"}, "sytue_unlock": {"1"}, "sytue_unlock_key": {clave},
	}.Encode()
	destino := "https://mail.sytue.eu/auth/callback?code=c0de&state=st"
	web := domain.Client{ID: "sytue-mail", Type: domain.ClientConfidential}
	alta, err := paginaDelAltaDePasskey("es", passkeyDatos{Sub: "u", Cred: "AAAA", RPID: "sytue.eu", Next: next, First: true})
	if err != nil {
		t.Fatal(err)
	}
	paginas := map[string]string{
		"/e2e/passkey/nueva":           paginaPasskeyNueva("es", next, "", true, false),
		"/e2e/passkey/nueva?pk=sinprf": paginaPasskeyNueva("es", next, "", true, true),
		"/e2e/passkey":                 alta,
	}
	for nombre, page := range paginas {
		enlaces := enlacesSeguir(page)
		if len(enlaces) == 0 {
			t.Fatalf("%s: sin «Seguir sin desbloquear»", nombre)
		}
		for _, href := range enlaces {
			u, err := url.Parse(href)
			if err != nil || u.Path != "/oauth2/authorize" || u.Query().Get("state") != "st" || u.Query().Get("sytue_unlock_key") != clave {
				t.Errorf("%s: %q no es la misma autorización", nombre, href)
				continue
			}
			func() {
				// El servidor de la prueba no tiene almacén: pintar el relevo lo consultaría.
				defer func() {
					if p := recover(); p != nil {
						t.Errorf("%s: %q pinta el relevo otra vez (%v)", nombre, href, p)
					}
				}()
				rec := httptest.NewRecorder()
				r := httptest.NewRequest(http.MethodGet, href, http.NoBody)
				(&Server{}).entregarCodigo(rec, r, authzRequest{Unlock: true, UnlockKey: clave}, web, domain.Session{UserID: "u"}, destino)
				if quiero := destino + "#sytue_unlock_skip=1"; rec.Code != http.StatusFound || rec.Header().Get("Location") != quiero {
					t.Errorf("%s: %q ⇒ %d %q; quiero 302 %q", nombre, href, rec.Code, rec.Header().Get("Location"), quiero)
				}
			}()
		}
	}
	// La vuelta con la que el alta CREA la clave sigue siendo la del relevo: a esa sí
	// tiene que entregarle la clave.
	if !strings.Contains(paginas["/e2e/passkey/nueva"], ` data-back="`+html.EscapeString(next)+`"`) {
		t.Error("/e2e/passkey/nueva: data-back ya no es la autorización tal cual")
	}
	if m := datosDelAlta.FindStringSubmatch(alta); len(m) < 2 || strings.Contains(m[1], "sytue_unlock_skip") {
		t.Errorf("/e2e/passkey: la vuelta del guion lleva la marca: %q", m)
	}
	// Una vuelta que no es una autorización («Mi cuenta») se enlaza tal cual.
	for _, href := range enlacesSeguir(paginaPasskeyNueva("es", "/account", "", true, false)) {
		if href != "/account" {
			t.Errorf("con la vuelta a «Mi cuenta», «Seguir sin desbloquear» = %q", href)
		}
	}
	// A una app nativa, la vuelta tal cual: no vuelve sola a Sytue ID, y su esquema
	// propio no leería el fragmento.
	nativa := domain.Client{ID: "sytue-mail-desktop", Type: domain.ClientPublic}
	vueltaNativa := "sytue-mail://auth/callback?code=c0de&state=st"
	rec := httptest.NewRecorder()
	(&Server{}).entregarCodigo(rec, httptest.NewRequest(http.MethodGet, seguirSinDesbloquear(next), http.NoBody),
		authzRequest{UnlockKey: clave}, nativa, domain.Session{UserID: "u"}, vueltaNativa)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != vueltaNativa {
		t.Errorf("nativa: %d %q; quiero 302 %q", rec.Code, rec.Header().Get("Location"), vueltaNativa)
	}
	// Tras reidentificarse (`reauth=1` en la app), la vuelta del alta lleva la marca de
	// reidentificación; «Seguir sin desbloquear» no, y la vuelta que crea la clave sí.
	tras := "/oauth2/authorize?" + url.Values{
		"client_id": {"sytue-mail"}, "state": {"st"}, "sytue_unlock": {"1"}, "sytue_unlock_key": {clave},
		paramReidentificar: {"1"},
	}.Encode()
	for _, href := range enlacesSeguir(paginaPasskeyNueva("es", tras, "", true, false)) {
		if u, err := url.Parse(href); err != nil || u.Query().Has(paramReidentificar) || u.Query().Get(paramSinDesbloquear) != "1" {
			t.Errorf("el enlace del alta tras reidentificarse pide el segundo factor: %q", href)
		}
	}
	if !strings.Contains(paginaPasskeyNueva("es", tras, "", true, false), ` data-back="`+html.EscapeString(tras)+`"`) {
		t.Error("la vuelta que crea la clave perdió la marca de reidentificación")
	}
	// Y sin la marca, la autorización sigue pasando por el relevo.
	func() {
		defer func() {
			if recover() == nil {
				t.Error("sin la marca, la autorización ya no pasa por el relevo")
			}
		}()
		rec := httptest.NewRecorder()
		(&Server{}).entregarCodigo(rec, httptest.NewRequest(http.MethodGet, next, http.NoBody),
			authzRequest{Unlock: true, UnlockKey: clave}, web, domain.Session{UserID: "u"}, destino)
	}()
}

// /e2e/passkey/nueva solo promete «vuelves a la app con tus datos abiertos» cuando
// vuelve a una autorización de una app (la del relevo). Con la vuelta en «Mi
// cuenta» —una vuelta ajena que destinoDelAlta rechaza, o la sección sin PRF de un
// /e2e/passkey abierto desde «Mi cuenta»— dice lo que sí pasa: que la passkey crea
// la clave.
//
// VISTO EN ROJO (2026-12-07): con la vuelta en /account, en /account?pk=ok#claves y
// en una página de Mail, «"e2e.add_passkey_body"; quiero
// "e2e.add_passkey_creates_key"», y la clave nueva sin texto en los 26 idiomas.
func TestLaPasskeyNuevaSoloPrometeVolverALaAppSiVuelveAUnaApp(t *testing.T) {
	texto := func(next string, primera bool) string {
		page := paginaPasskeyNueva("es", next, "", primera, false)
		for _, clave := range []string{"e2e.add_passkey_body", "e2e.add_passkey_creates_key", "passkeys.hint"} {
			if strings.Contains(page, `<p class="sub">`+html.EscapeString(i18n.T("es", clave))+`</p>`) {
				return clave
			}
		}
		return ""
	}
	autorizacion := "/oauth2/authorize?client_id=sytue-mail&state=st&sytue_unlock=1"
	for _, c := range []struct {
		next    string
		primera bool
		quiero  string
	}{
		{autorizacion, true, "e2e.add_passkey_body"},
		{"/account", true, "e2e.add_passkey_creates_key"},
		{"/account?pk=ok#claves", true, "e2e.add_passkey_creates_key"},
		{"https://mail.sytue.eu/mail/", true, "e2e.add_passkey_creates_key"},
		{autorizacion, false, "passkeys.hint"},
		{"/account", false, "passkeys.hint"},
	} {
		if got := texto(c.next, c.primera); got != c.quiero {
			t.Errorf("next=%q primera=%v: %q; quiero %q", c.next, c.primera, got, c.quiero)
		}
	}
	// La clave nueva, en los 26 idiomas y sin el texto que promete la vuelta a la app.
	for _, loc := range i18n.Locales {
		got := i18n.T(loc, "e2e.add_passkey_creates_key")
		if got == "e2e.add_passkey_creates_key" || (loc != "en" && got == i18n.T("en", "e2e.add_passkey_creates_key")) {
			t.Errorf("%s: e2e.add_passkey_creates_key sin traducir", loc)
		}
		if got == i18n.T(loc, "e2e.add_passkey_body") {
			t.Errorf("%s: el texto nuevo es el que promete volver a la app", loc)
		}
	}
}

// «Seguir sin desbloquear» del propio relevo —el aviso del puente (e2e-failed) y el de
// empezar de cero (e2e-lost)— lleva a una app web la marca de que la persona eligió no
// desbloquear (destinoSinDesbloquear): sin ella, pasados los tres minutos de su
// ventana, la puerta de la app volvía sola aquí, a otro inicio de sesión y al mismo
// aviso. A una nativa, el destino tal cual.
//
// VISTO EN ROJO (2026-12-13): con relevoPage de antes, «web=true: «Seguir sin
// desbloquear» = "https://mail.sytue.eu/auth/callback?code=c0de&state=st"; quiero
// "…&state=st#sytue_unlock_skip=1"» en las dos secciones.
func TestSeguirSinDesbloquearDelRelevoMarcaLaVuelta(t *testing.T) {
	destino := "https://mail.sytue.eu/auth/callback?code=c0de&state=st"
	login := "/oauth2/authorize?client_id=sytue-mail&prompt=login"
	for _, web := range []bool{true, false} {
		page, err := relevoPage("es", destino, login, relevoSalidas{}, relevoDatos{Sub: "u", Next: destino, Login: login, Web: web})
		if err != nil {
			t.Fatal(err)
		}
		quiero := destino
		if web {
			quiero += "#sytue_unlock_skip=1"
		}
		enlaces := enlacesSeguir(page)
		if len(enlaces) != 2 {
			t.Fatalf("web=%v: %d enlaces «Seguir sin desbloquear»; quiero 2 (e2e-failed y e2e-lost)", web, len(enlaces))
		}
		for _, href := range enlaces {
			if href != quiero {
				t.Errorf("web=%v: «Seguir sin desbloquear» = %q; quiero %q", web, href, quiero)
			}
		}
		// «Volver a la aplicación» (la salida a mano mientras el guion trabaja) no es
		// elegir no desbloquear: sigue siendo el destino tal cual.
		if !strings.Contains(page, `id="e2e-next" href="`+html.EscapeString(destino)+`"`) {
			t.Errorf("web=%v: «Volver a la aplicación» cambió de destino", web)
		}
	}
}

// El PUT de un sobre de contraseña lleva al store la contraseña que la cuenta tenía al
// llegar la petición y la sesión que lo manda: con eso el store lo guarda marcado si
// alguien la cambió entretanto. El de una passkey no lleva nada (no caduca).
//
// VISTO EN ROJO (2026-12-14): devolviendo nil también para el de contraseña, fallaban
// los dos casos de contraseña («<nil>»); sin pasar la sesión, los dos también
// («SesionID:» vacío).
func TestElSobreDeContrasenaLlevaLaContrasenaYLaSesionDeLaPeticion(t *testing.T) {
	u := domain.User{ID: "u-1", PasswordHash: "$argon2id$de-ahora"}
	if v := vigenciaDelSobre(recoverywrap.KindPassword, u, "sesion-1"); v == nil ||
		*v != (store.VigenciaDeContrasena{Hash: "$argon2id$de-ahora", SesionID: "sesion-1"}) {
		t.Errorf("contraseña: %+v", v)
	}
	sinContrasena := domain.User{ID: "u-2"}
	if v := vigenciaDelSobre(recoverywrap.KindPassword, sinContrasena, "sesion-2"); v == nil ||
		*v != (store.VigenciaDeContrasena{SesionID: "sesion-2"}) {
		t.Errorf("cuenta sin contraseña: %+v", v)
	}
	if v := vigenciaDelSobre(recoverywrap.KindPasskey, u, "sesion-1"); v != nil {
		t.Errorf("passkey: %+v", v)
	}
}

func TestElPuenteDevuelveETagY304(t *testing.T) {
	s := &Server{cfg: Config{Env: pcfg.EnvProd, Issuer: "https://id.sytue.eu"}}
	for _, tc := range []struct {
		nombre  string
		handler http.HandlerFunc
		ruta    string
	}{
		{"bridge", s.handleUnlockBridge, "/e2e/bridge?o=" + url.QueryEscape("https://mail.sytue.eu")},
		{"cuenta", s.handleUnlockBridgeCuenta, "/e2e/cuenta"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			h := securityHeaders(s.cfg)(tc.handler)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.ruta, http.NoBody))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d", rec.Code)
			}
			etag := rec.Header().Get("ETag")
			if etag == "" || !strings.Contains(rec.Header().Get("Cache-Control"), "max-age=300") || rec.Header().Get("Vary") != "Accept-Encoding" {
				t.Fatalf("cabeceras puente: ETag=%q Cache-Control=%q Vary=%q", etag, rec.Header().Get("Cache-Control"), rec.Header().Get("Vary"))
			}

			req304 := httptest.NewRequest(http.MethodGet, tc.ruta, http.NoBody)
			req304.Header.Set("If-None-Match", etag)
			rec304 := httptest.NewRecorder()
			h.ServeHTTP(rec304, req304)
			if rec304.Code != http.StatusNotModified || rec304.Body.Len() != 0 {
				t.Fatalf("304: status=%d body=%d", rec304.Code, rec304.Body.Len())
			}

			reqMiss := httptest.NewRequest(http.MethodGet, tc.ruta, http.NoBody)
			reqMiss.Header.Set("If-None-Match", `"otra-cosa"`)
			recMiss := httptest.NewRecorder()
			h.ServeHTTP(recMiss, reqMiss)
			if recMiss.Code != http.StatusOK || recMiss.Body.Len() == 0 {
				t.Fatalf("miss: status=%d body=%d", recMiss.Code, recMiss.Body.Len())
			}
		})
	}
}
