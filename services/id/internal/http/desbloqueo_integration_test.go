// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// desbloqueoPeticion hace una petición del navegador al IdP desde su propio origen.
func (l *liveServer) desbloqueoPeticion(t *testing.T, method, path string, sess *http.Cookie, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if sess != nil {
		req.AddCookie(sess)
	}
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	return rec
}

func (l *liveServer) salDe(t *testing.T, email string) recoverywrap.KDF {
	t.Helper()
	rec := l.desbloqueoPeticion(t, http.MethodPost, "/login/unlock/salt", nil, map[string]string{"email": email})
	if rec.Code != http.StatusOK {
		t.Fatalf("sal de %s: %d %s", email, rec.Code, rec.Body)
	}
	var out struct {
		KDF recoverywrap.KDF `json:"kdf"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.KDF
}

// sobreDe cierra en Go lo que en producción cierra el navegador.
func sobreDe(t *testing.T, kind, userID, cred string, kdf recoverywrap.KDF, password string, prf, key []byte) recoverywrap.Envelope {
	t.Helper()
	var kek []byte
	var err error
	if kind == recoverywrap.KindPassword {
		kek, err = recoverywrap.EnvelopePasswordKEK(password, kdf)
	} else {
		kek, err = recoverywrap.EnvelopePasskeyKEK(prf)
	}
	if err != nil {
		t.Fatal(err)
	}
	e, err := recoverywrap.SealEnvelope(kek, kind, userID, cred, kdf, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// La sal sale antes de comprobar la contraseña, así que no puede decir si la
// cuenta existe: la de una dirección sin cuenta es igual de estable y tiene la
// misma forma. Con sobre, es la de su sobre.
func TestLaSalDelDesbloqueoNoDiceSiLaCuentaExiste(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ana := l.mkUser(t, "ana@desbloqueo.test", "contraseña-de-ana-1")
	k1, k2 := l.salDe(t, ana.Email), l.salDe(t, ana.Email)
	n1, n2 := l.salDe(t, "nadie@desbloqueo.test"), l.salDe(t, "nadie@desbloqueo.test")
	if !bytes.Equal(k1.Salt, k2.Salt) || !bytes.Equal(n1.Salt, n2.Salt) || bytes.Equal(k1.Salt, n1.Salt) {
		t.Fatalf("sales: ana %x/%x, nadie %x/%x", k1.Salt, k2.Salt, n1.Salt, n2.Salt)
	}
	if k1.Alg != n1.Alg || k1.Memory != n1.Memory || len(k1.Salt) != 16 || len(n1.Salt) != 16 {
		t.Fatalf("formas distintas: %+v / %+v", k1, n1)
	}
	// Sin el mismo origen no hay sal.
	req := httptest.NewRequest(http.MethodPost, "/login/unlock/salt", strings.NewReader(`{"email":"ana@desbloqueo.test"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("sal desde otro sitio: %d", rec.Code)
	}
}

// Los sobres solo los guarda su persona, desde este origen, y todos con la misma
// huella; «empezar de cero» es lo único que la cambia. Lo guardado no lleva la
// clave de desbloqueo.
func TestLosSobresSoloLosGuardaSuPersonaYConUnaSolaHuella(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	sess := l.memberSession(t, "ana@acme.example", org.ID)
	stored, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(sess.Value))
	if err != nil {
		t.Fatal(err)
	}
	userID := stored.UserID
	kdf := l.salDe(t, "ana@acme.example")
	key, _ := recoverywrap.NewUnlockKey()
	sobre := sobreDe(t, recoverywrap.KindPassword, userID, "", kdf, "contraseña", nil, key)

	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", nil, map[string]any{"envelope": sobre}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin sesión: %d", rec.Code)
	}
	// Un sobre cerrado en el navegador para OTRA persona (su AAD) no sustituye al suyo.
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": sobre, "sub": "otra-persona"}); rec.Code != http.StatusForbidden {
		t.Fatalf("sobre de otra persona: %d", rec.Code)
	}
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": sobre, "sub": userID}); rec.Code != http.StatusNoContent {
		t.Fatalf("guardar: %d %s", rec.Code, rec.Body)
	}
	if got := l.salDe(t, "ana@acme.example"); !bytes.Equal(got.Salt, kdf.Salt) {
		t.Fatal("la sal cambió al guardar el sobre")
	}
	rows, err := l.st.UnlockEnvelopes(l.ctx, userID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("filas: %d, %v", len(rows), err)
	}
	if bytes.Contains(rows[0].Envelope, []byte(base64.StdEncoding.EncodeToString(key))) || bytes.Contains(rows[0].Envelope, []byte("contraseña")) {
		t.Fatalf("el sobre guardado lleva un secreto: %s", rows[0].Envelope)
	}

	// Una passkey que no es suya no tiene sobre.
	ajena := base64.RawURLEncoding.EncodeToString([]byte("credencial-ajena"))
	pk := sobreDe(t, recoverywrap.KindPasskey, userID, ajena, recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}, "", bytes.Repeat([]byte{7}, 32), key)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": pk}); rec.Code != http.StatusBadRequest {
		t.Fatalf("passkey ajena: %d", rec.Code)
	}
	// La suya, sí; y al borrarla se va su sobre.
	if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: userID, CredID: []byte("credencial-de-ana"), PublicKey: []byte{1}, Name: "Portátil"}); err != nil {
		t.Fatal(err)
	}
	suya := base64.RawURLEncoding.EncodeToString([]byte("credencial-de-ana"))
	pk = sobreDe(t, recoverywrap.KindPasskey, userID, suya, recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}, "", bytes.Repeat([]byte{7}, 32), key)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": pk}); rec.Code != http.StatusNoContent {
		t.Fatalf("passkey suya: %d %s", rec.Code, rec.Body)
	}

	// Otra clave de desbloqueo (otra huella) no entra sin empezar de cero.
	otra, _ := recoverywrap.NewUnlockKey()
	nuevo := sobreDe(t, recoverywrap.KindPassword, userID, "", kdf, "contraseña", nil, otra)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": nuevo}); rec.Code != http.StatusConflict {
		t.Fatalf("otra huella: %d", rec.Code)
	}
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": nuevo, "reset": true}); rec.Code != http.StatusNoContent {
		t.Fatalf("empezar de cero: %d", rec.Code)
	}
	if rows, _ := l.st.UnlockEnvelopes(l.ctx, userID); len(rows) != 1 || rows[0].Kind != recoverywrap.KindPassword {
		t.Fatalf("tras empezar de cero quedan %d sobres", len(rows))
	}
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": pk}); rec.Code != http.StatusConflict {
		t.Fatalf("el sobre de la clave vieja vuelve a entrar: %d", rec.Code)
	}
	pk = sobreDe(t, recoverywrap.KindPasskey, userID, suya, recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}, "", bytes.Repeat([]byte{7}, 32), otra)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": pk}); rec.Code != http.StatusNoContent {
		t.Fatalf("passkey con la clave nueva: %d", rec.Code)
	}
	creds, _ := l.st.ListCredentialsForUser(l.ctx, userID)
	if borrada, err := l.st.DeleteCredentialForUser(l.ctx, nil, userID, creds[0].ID); err != nil || !borrada {
		t.Fatalf("borrar passkey: %v %v", borrada, err)
	}
	if rows, _ := l.st.UnlockEnvelopes(l.ctx, userID); len(rows) != 1 {
		t.Fatalf("la passkey borrada dejó su sobre: %d sobres", len(rows))
	}

	// Desde otro sitio, nada.
	req := httptest.NewRequest(http.MethodPut, "/e2e/envelopes", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	req.RemoteAddr = "198.51.100.7:1234" // otro cubo del limitador: aquí se prueba el origen
	req.AddCookie(sess)
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("desde un subdominio de la suite: %d", rec.Code)
	}
}

var datosDelRelevo = regexp.MustCompile(`<script type="application/json" id="e2e-relay">(.*?)</script>`)

// La autorización acaba en el relevo SOLO si la app lo pide; los datos del relevo
// son públicos (sobres, huella, sal, la vuelta con el código) y la app nativa
// recibe su clave pública de vuelta para la entrega.
func TestLaAutorizacionPintaElRelevoSoloSiSeLoPiden(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	sess := l.memberSession(t, "ana@acme.example", org.ID)
	stored, _ := l.st.GetSessionByToken(l.ctx, domain.HashToken(sess.Value))
	kdf := l.salDe(t, "ana@acme.example")
	key, _ := recoverywrap.NewUnlockKey()
	sobre := sobreDe(t, recoverywrap.KindPassword, stored.UserID, "", kdf, "contraseña", nil, key)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": sobre}); rec.Code != http.StatusNoContent {
		t.Fatalf("guardar: %d", rec.Code)
	}
	web := func(extra url.Values) *httptest.ResponseRecorder {
		sum := sha256.Sum256([]byte("verificador-de-prueba-con-longitud-suficiente"))
		q := url.Values{
			"client_id": {"sytue-contacts"}, "redirect_uri": {"https://contacts.sytue.eu/contacts/auth/callback"},
			"response_type": {"code"}, "scope": {"openid"}, "state": {"st"},
			"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		}
		maps.Copy(q, extra)
		req := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?"+q.Encode(), http.NoBody)
		req.AddCookie(sess)
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		return rec
	}
	if rec := web(nil); rec.Code != http.StatusFound {
		t.Fatalf("sin pedirlo: %d; quiero la redirección de siempre", rec.Code)
	}
	rec := web(url.Values{"sytue_unlock": {"1"}})
	m := datosDelRelevo.FindStringSubmatch(rec.Body.String())
	if rec.Code != http.StatusOK || m == nil {
		t.Fatalf("relevo: %d", rec.Code)
	}
	var datos relevoDatos
	if err := json.Unmarshal([]byte(m[1]), &datos); err != nil {
		t.Fatal(err)
	}
	next, _ := url.Parse(datos.Next)
	if datos.Sub != stored.UserID || next.Host != "contacts.sytue.eu" || next.Query().Get("code") == "" || next.Query().Get("state") != "st" ||
		len(datos.Envelopes) != 1 || datos.AppKey != "" || datos.Salt != base64.StdEncoding.EncodeToString(kdf.Salt) {
		t.Fatalf("datos del relevo: %+v", datos)
	}
	hint, _ := recoverywrap.Hint(key)
	if datos.Hint != base64.StdEncoding.EncodeToString(hint) || strings.Contains(m[1], base64.StdEncoding.EncodeToString(key)) {
		t.Fatalf("huella %q / lleva la clave", datos.Hint)
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatal("el relevo se deja incrustar")
	}

	// La app nativa: tras el consentimiento de su primera vez, el relevo con su clave.
	priv, _ := recoverywrap.NewDeliveryKey()
	pub := recoverywrap.DeliveryPublic(priv)
	escritorio := nativa{client: "sytue-desktop", vuelta: "http://127.0.0.1:8921/auth/callback", secreto: "secreto-del-portatil-de-ana-32-bytes!"}
	sum := sha256.Sum256([]byte("verificador-nativo-con-longitud-suficiente"))
	q := url.Values{
		"client_id": {escritorio.client}, "redirect_uri": {escritorio.vuelta}, "response_type": {"code"},
		"scope": {"openid offline_access"}, "state": {"st"}, paramDispositivo: {escritorio.hash()},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		"sytue_unlock_key": {pub},
	}
	rec, _ = l.pedirAutorizacion(t, escritorio, sess, "/oauth2/authorize?"+q.Encode())
	enlace := enlacePermitir.FindStringSubmatch(rec.Body.String())
	if enlace == nil {
		t.Fatalf("sin consentimiento: %d", rec.Code)
	}
	rec, _ = l.pedirAutorizacion(t, escritorio, sess, html.UnescapeString(enlace[1]))
	m = datosDelRelevo.FindStringSubmatch(rec.Body.String())
	if rec.Code != http.StatusOK || m == nil {
		t.Fatalf("relevo nativo: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if err := json.Unmarshal([]byte(m[1]), &datos); err != nil || datos.AppKey != pub || !strings.HasPrefix(datos.Next, escritorio.vuelta+"?") {
		t.Fatalf("relevo nativo: %+v (%v)", datos, err)
	}
	// Una clave pública rota no pinta el relevo: la redirección de siempre.
	q.Set("sytue_unlock_key", "no-es-una-clave")
	rec, _ = l.pedirAutorizacion(t, escritorio, sess, "/oauth2/authorize?"+q.Encode())
	if rec.Code == http.StatusOK && datosDelRelevo.MatchString(rec.Body.String()) {
		t.Fatal("una clave rota pinta el relevo")
	}
}

// `prompt=login` manda a identificarse aunque haya sesión, y la vuelta no lo
// repite (o el inicio de sesión no acabaría nunca).
func TestPromptLoginObligaAEntrarSinBucle(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	sess := l.memberSession(t, "ana@acme.example", org.ID)
	sum := sha256.Sum256([]byte("verificador-de-prueba-con-longitud-suficiente"))
	q := url.Values{
		"client_id": {"sytue-contacts"}, "redirect_uri": {"https://contacts.sytue.eu/contacts/auth/callback"},
		"response_type": {"code"}, "scope": {"openid"}, "state": {"st"}, "prompt": {"login"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
	}
	req := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?"+q.Encode(), http.NoBody)
	req.AddCookie(sess)
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	loc, _ := url.Parse(rec.Header().Get("Location"))
	if rec.Code != http.StatusFound || loc.Path != "/login/" {
		t.Fatalf("prompt=login con sesión: %d %s", rec.Code, loc)
	}
	vuelta := loc.Query().Get("return_to")
	if strings.Contains(vuelta, "prompt") || !strings.Contains(vuelta, "client_id=sytue-contacts") {
		t.Fatalf("vuelta %q", vuelta)
	}
	req = httptest.NewRequest(http.MethodGet, vuelta, http.NoBody)
	req.AddCookie(sess)
	rec = httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	if loc, _ := url.Parse(rec.Header().Get("Location")); rec.Code != http.StatusFound || loc.Host != "contacts.sytue.eu" {
		t.Fatalf("la vuelta vuelve a pedir el inicio de sesión: %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

// El sobre de la contraseña nueva viaja con el cambio (ADR 0085) y Sytue ID lo
// guarda SOLO si el cambio sale bien: con la contraseña actual equivocada, el sobre
// vigente se queda como estaba.
func TestElSobreDeLaContrasenaNuevaLlegaConElCambio(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	const antigua, nueva = "Antigua-contrasena-1", "Nueva-contrasena-segura-2"
	u := l.mkUser(t, "bea@acme.example", antigua)
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	raw, _ := domain.GenerateToken(32)
	now := time.Now()
	if _, err := l.st.InsertSession(l.ctx, nil, domain.Session{
		TokenHash: domain.HashToken(raw), UserID: u.ID, OrgID: org.ID,
		AuthTime: now, AMR: []string{"pwd"}, UserAgent: "test", ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	sess := &http.Cookie{Name: sessionCookieName, Value: raw}
	kdf := l.salDe(t, "bea@acme.example")
	key, _ := recoverywrap.NewUnlockKey()
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": sobreDe(t, recoverywrap.KindPassword, u.ID, "", kdf, antigua, nil, key)}); rec.Code != http.StatusNoContent {
		t.Fatalf("sobre inicial: %d", rec.Code)
	}
	nuevo, _ := json.Marshal(sobreDe(t, recoverywrap.KindPassword, u.ID, "", kdf, nueva, nil, key))
	cambiar := func(actual string) {
		form := url.Values{"current_password": {actual}, "new_password": {nueva}, "confirm_password": {nueva}, "unlock_envelope": {string(nuevo)}}
		req := httptest.NewRequest(http.MethodPost, "/account/password", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.AddCookie(sess)
		l.mux.ServeHTTP(httptest.NewRecorder(), req)
	}
	abre := func(password string) bool {
		rows, err := l.st.UnlockEnvelopes(l.ctx, u.ID)
		if err != nil || len(rows) != 1 {
			t.Fatalf("sobres: %d %v", len(rows), err)
		}
		var e recoverywrap.Envelope
		if err := json.Unmarshal(rows[0].Envelope, &e); err != nil {
			t.Fatal(err)
		}
		kek, err := recoverywrap.EnvelopePasswordKEK(password, e.KDF)
		if err != nil {
			t.Fatal(err)
		}
		_, err = recoverywrap.OpenEnvelope(kek, u.ID, e)
		return err == nil
	}
	cambiar("no-es-la-actual")
	if !abre(antigua) || abre(nueva) {
		t.Fatal("un cambio que no sale no puede tocar el sobre")
	}
	cambiar(antigua)
	if !abre(nueva) || abre(antigua) {
		t.Fatal("tras el cambio, el sobre debe abrir con la contraseña nueva")
	}
}

// Subir sobres tiene su propio límite por cliente (ADR 0085): da para el uso real
// (un sobre por inicio de sesión, uno por passkey, empezar de cero) sin gastar el
// presupuesto anti-fuerza-bruta del inicio de sesión, y sigue cortando a quien con
// una sesión machaque PUT /e2e/envelopes.
func TestLosSobresTienenSuPropioLimiteYCortanElAbuso(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	sess := l.memberSession(t, "ana@acme.example", org.ID)
	stored, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(sess.Value))
	if err != nil {
		t.Fatal(err)
	}
	kdf := l.salDe(t, "ana@acme.example")
	key, _ := recoverywrap.NewUnlockKey()
	sobre := map[string]any{"envelope": sobreDe(t, recoverywrap.KindPassword, stored.UserID, "", kdf, "contraseña", nil, key)}

	// El uso real de un rato: más que la ráfaga del inicio de sesión (10), sin 429.
	for i := range 12 {
		if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, sobre); rec.Code != http.StatusNoContent {
			t.Fatalf("sobre %d: %d", i+1, rec.Code)
		}
	}
	// Y el inicio de sesión de ese mismo cliente no lo ha pagado.
	l.salDe(t, "ana@acme.example")

	// Machacarlo, sí se corta.
	cortado := false
	for range 40 {
		if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, sobre); rec.Code == http.StatusTooManyRequests {
			cortado = true
			break
		}
	}
	if !cortado {
		t.Fatal("cuarenta sobres seguidos de una sesión no se cortan con 429")
	}
}

// sesionDesde abre una sesión de `userID` identificada hace `hace`, con `amr`.
func (l *liveServer) sesionDesde(t *testing.T, userID, orgID string, hace time.Duration, amr ...string) *http.Cookie {
	t.Helper()
	raw, err := domain.GenerateToken(32)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if _, err := l.st.InsertSession(l.ctx, nil, domain.Session{
		TokenHash: domain.HashToken(raw), UserID: userID, OrgID: orgID,
		AuthTime: now.Add(-hace), AMR: amr, UserAgent: "test", ExpiresAt: now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	return &http.Cookie{Name: sessionCookieName, Value: raw}
}

// Empezar de cero borra todos los sobres y, con ellos, lo que cerraba la clave de
// antes (las bóvedas de Drive y Mail): pide identificación reciente, con el segundo
// factor si la cuenta lo tiene, como vaciar una bóveda. Guardar un sobre de la
// misma clave sigue bastando con la sesión (hallazgo 41).
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay.
func TestEmpezarDeCeroPideIdentificacionReciente(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	fresca := l.memberSession(t, "ana@acme.example", org.ID)
	stored, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(fresca.Value))
	if err != nil {
		t.Fatal(err)
	}
	userID := stored.UserID
	kdf := l.salDe(t, "ana@acme.example")
	key, _ := recoverywrap.NewUnlockKey()
	sobre := sobreDe(t, recoverywrap.KindPassword, userID, "", kdf, "contraseña", nil, key)
	vieja := l.sesionDesde(t, userID, org.ID, 10*time.Minute, "pwd")

	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", vieja, map[string]any{"envelope": sobre}); rec.Code != http.StatusNoContent {
		t.Fatalf("el sobre de la misma clave con una sesión de hace un rato: %d %s", rec.Code, rec.Body)
	}
	otra, _ := recoverywrap.NewUnlockKey()
	nuevo := sobreDe(t, recoverywrap.KindPassword, userID, "", kdf, "contraseña", nil, otra)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", vieja, map[string]any{"envelope": nuevo, "reset": true}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "unlock_reset_reauth") {
		t.Fatalf("empezar de cero con una sesión de hace diez minutos: %d %s", rec.Code, rec.Body)
	}
	if rows, _ := l.st.UnlockEnvelopes(l.ctx, userID); len(rows) != 1 || rows[0].Hint != base64.StdEncoding.EncodeToString(sobre.Hint) {
		t.Fatalf("el intento rechazado tocó los sobres: %+v", rows)
	}
	// Con el segundo factor activado, una sesión reciente sin él tampoco basta, y el
	// código es otro: volver a entrar igual no lo arregla, y el relevo lo dice. Lo
	// mismo una passkey sin verificación (`webauthn` a secas, llave sin PIN).
	if err := l.st.SetMFAEnabled(l.ctx, nil, userID, true); err != nil {
		t.Fatal(err)
	}
	llaveSinPIN := l.sesionDesde(t, userID, org.ID, time.Minute, "webauthn")
	for nombre, sess := range map[string]*http.Cookie{"contraseña sola": fresca, "llave sin PIN": llaveSinPIN} {
		if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": nuevo, "reset": true}); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "unlock_reset_verify") {
			t.Fatalf("empezar de cero con %s en una cuenta con segundo factor: %d %s", nombre, rec.Code, rec.Body)
		}
	}
	conMFA := l.sesionDesde(t, userID, org.ID, time.Minute, "pwd", "otp", "mfa")
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", conMFA, map[string]any{"envelope": nuevo, "reset": true}); rec.Code != http.StatusNoContent {
		t.Fatalf("empezar de cero recién identificada con el segundo factor: %d %s", rec.Code, rec.Body)
	}
	if rows, _ := l.st.UnlockEnvelopes(l.ctx, userID); len(rows) != 1 || rows[0].Hint != base64.StdEncoding.EncodeToString(nuevo.Hint) {
		t.Fatalf("tras empezar de cero: %+v", rows)
	}
}

// Borrar la última passkey cuyo sobre era el único deja una lápida: la huella de la
// clave, sin nada que abrir. Sin ella, el siguiente inicio de sesión en un navegador
// sin la clave creaba otra en silencio y lo cerrado con la de antes (las bóvedas de
// Drive y Mail) dejaba de abrirse (hallazgo 29). Mientras quede otro sobre, el de la
// passkey borrada se va sin lápida, como antes.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay.
func TestBorrarLaUltimaPasskeyConSobreDejaLaHuella(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	sess := l.memberSession(t, "ana@acme.example", org.ID)
	stored, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(sess.Value))
	if err != nil {
		t.Fatal(err)
	}
	userID := stored.UserID
	key, _ := recoverywrap.NewUnlockKey()
	prf := recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}
	ids := map[string]string{}
	for _, nombre := range []string{"portatil", "movil"} {
		if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: userID, CredID: []byte("cred-" + nombre), PublicKey: []byte{1}, Name: nombre}); err != nil {
			t.Fatal(err)
		}
		cred := base64.RawURLEncoding.EncodeToString([]byte("cred-" + nombre))
		pk := sobreDe(t, recoverywrap.KindPasskey, userID, cred, prf, "", bytes.Repeat([]byte{7}, 32), key)
		if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": pk}); rec.Code != http.StatusNoContent {
			t.Fatalf("sobre de %s: %d %s", nombre, rec.Code, rec.Body)
		}
	}
	creds, err := l.st.ListCredentialsForUser(l.ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range creds {
		ids[string(c.CredID)] = c.ID
	}
	huella := base64.StdEncoding.EncodeToString(sobreDe(t, recoverywrap.KindPassword, userID, "", l.salDe(t, "ana@acme.example"), "x", nil, key).Hint)
	borrar := func(cred string) {
		t.Helper()
		err := l.st.InTx(l.ctx, func(q pg.Querier) error {
			_, e := l.st.DeleteCredentialForUser(l.ctx, q, userID, ids[cred])
			return e
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	// Queda la del móvil: el sobre del portátil se va entero.
	borrar("cred-portatil")
	rows, _ := l.st.UnlockEnvelopes(l.ctx, userID)
	if len(rows) != 1 || rows[0].CredentialID != base64.RawURLEncoding.EncodeToString([]byte("cred-movil")) || string(rows[0].Envelope) == "{}" {
		t.Fatalf("tras borrar el portátil: %+v", rows)
	}
	// Era el último: queda la lápida, con la huella y sin el sobre.
	borrar("cred-movil")
	rows, _ = l.st.UnlockEnvelopes(l.ctx, userID)
	if len(rows) != 1 || rows[0].Hint != huella || string(rows[0].Envelope) != "{}" {
		t.Fatalf("tras borrar la última passkey: %+v", rows)
	}
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	_, sobres, h, err := l.srv.unlockKDF(req, userID)
	if err != nil || len(sobres) != 0 || h != huella {
		t.Fatalf("el relevo ve %d sobres y la huella %q (%v); quiero 0 y %q", len(sobres), h, err, huella)
	}
	// La huella sigue mandando: otra clave no entra sin empezar de cero, y la misma sí.
	otra, _ := recoverywrap.NewUnlockKey()
	kdf := l.salDe(t, "ana@acme.example")
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": sobreDe(t, recoverywrap.KindPassword, userID, "", kdf, "contraseña", nil, otra)}); rec.Code != http.StatusConflict {
		t.Fatalf("otra clave sobre la lápida sin empezar de cero: %d", rec.Code)
	}
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": sobreDe(t, recoverywrap.KindPassword, userID, "", kdf, "contraseña", nil, key)}); rec.Code != http.StatusNoContent {
		t.Fatalf("la misma clave, cerrada con la contraseña desde un navegador que la tenía: %d %s", rec.Code, rec.Body)
	}
}

// enlaceDelAlta es el botón «Añadir una passkey» del aviso del puente (D4).
var enlaceDelAlta = regexp.MustCompile(`<a class="cta" href="([^"]+)">`)

// D4: una cuenta sin contraseña y que no ha tenido nunca clave (entra por el SSO de
// su organización) ve en el aviso del puente «Añadir una passkey», que lleva a
// /e2e/passkey/nueva con la vuelta a esta misma autorización; y /e2e/passkey le
// dice al guion que esa passkey crea la clave (`first`). Con contraseña o con
// huella, ni el botón ni `first`: la clave la crea (o ya la creó) otra cosa.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay.
func TestLaCuentaSinContrasenaCreaSuClaveConLaPrimeraPasskey(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	ana := l.memberSession(t, "ana@acme.example", org.ID, "federated")
	stored, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(ana.Value))
	if err != nil {
		t.Fatal(err)
	}
	anaID := stored.UserID
	loc := i18n.From(httptest.NewRequest(http.MethodGet, "/", http.NoBody))

	priv, _ := recoverywrap.NewDeliveryKey()
	pub := recoverywrap.DeliveryPublic(priv)
	puente := func(t *testing.T, sess *http.Cookie) string {
		t.Helper()
		sum := sha256.Sum256([]byte("verificador-de-prueba-con-longitud-suficiente"))
		q := url.Values{
			"client_id": {"sytue-contacts"}, "redirect_uri": {"https://contacts.sytue.eu/contacts/auth/callback"},
			"response_type": {"code"}, "scope": {"openid"}, "state": {"st"}, "prompt": {"login"},
			"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
			"sytue_unlock": {"1"}, "sytue_unlock_key": {pub},
		}
		req := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?"+q.Encode(), http.NoBody)
		req.AddCookie(sess)
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		m := seccionFallida.FindStringSubmatch(rec.Body.String())
		if rec.Code != http.StatusOK || m == nil {
			t.Fatalf("el puente: %d %s", rec.Code, rec.Header().Get("Location"))
		}
		return m[1]
	}
	first := func(t *testing.T, sess *http.Cookie, cred, vuelta string) bool {
		t.Helper()
		rec := l.desbloqueoPeticion(t, http.MethodGet, "/e2e/passkey?"+url.Values{"cred": {cred}, "return_to": {vuelta}}.Encode(), sess, nil)
		m := datosDelAlta.FindStringSubmatch(rec.Body.String())
		if rec.Code != http.StatusOK || m == nil {
			t.Fatalf("/e2e/passkey: %d %s", rec.Code, rec.Header().Get("Location"))
		}
		var datos passkeyDatos
		if err := json.Unmarshal([]byte(m[1]), &datos); err != nil {
			t.Fatal(err)
		}
		return datos.First
	}
	credencial := func(t *testing.T, userID, nombre string) string {
		t.Helper()
		if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: userID, CredID: []byte("cred-" + nombre), PublicKey: []byte{1}, Name: nombre}); err != nil {
			t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString([]byte("cred-" + nombre))
	}

	// Sin contraseña, sin clave y sin passkeys: el botón, sin «Iniciar sesión con una
	// passkey» (llevaba a otro SSO y al mismo aviso) ni «Mi cuenta».
	aviso := puente(t, ana)
	m := enlaceDelAlta.FindStringSubmatch(aviso)
	if m == nil || strings.Contains(aviso, `id="e2e-retry"`) || strings.Contains(aviso, `href="/account"`) {
		t.Fatalf("el aviso de una cuenta SSO sin clave: %s", aviso)
	}
	alta, err := url.Parse(html.UnescapeString(m[1]))
	if err != nil || alta.Path != "/e2e/passkey/nueva" {
		t.Fatalf("el alta: %q", m[1])
	}
	vuelta := alta.Query().Get("return_to")
	if back, err := url.Parse(vuelta); err != nil || back.Path != "/oauth2/authorize" || back.Query().Has("prompt") ||
		back.Query().Get("sytue_unlock_key") != pub || back.Query().Get("state") != "st" {
		t.Fatalf("la vuelta del alta: %q", vuelta)
	}

	// La página del alta: el bloque con la vuelta, y el texto que promete volver con
	// los datos abiertos. Sin sesión, al inicio de sesión de vuelta aquí.
	rec := l.desbloqueoPeticion(t, http.MethodGet, alta.RequestURI(), ana, nil)
	if body := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(body, `id="pk-add" hidden`) ||
		!strings.Contains(body, ` data-back="`+html.EscapeString(vuelta)+`"`) ||
		!strings.Contains(body, html.EscapeString(i18n.T(loc, "e2e.add_passkey_body"))) {
		t.Fatalf("/e2e/passkey/nueva: %d", rec.Code)
	}
	rec = l.desbloqueoPeticion(t, http.MethodGet, withReturnTo("/e2e/passkey/nueva", "//evil.example/x"), ana, nil)
	if !strings.Contains(rec.Body.String(), ` data-back="/account"`) {
		t.Fatalf("una vuelta ajena no se queda en «Mi cuenta»: %d", rec.Code)
	}
	rec = l.desbloqueoPeticion(t, http.MethodGet, alta.RequestURI(), nil, nil)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != withReturnTo("/login/", alta.RequestURI()) {
		t.Fatalf("sin sesión: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	// La passkey nueva crea la clave; con una passkey ya en la cuenta, entrar con ella
	// vuelve a ser una salida del aviso.
	portatil := credencial(t, anaID, "portatil")
	if !first(t, ana, portatil, vuelta) {
		t.Fatal("la primera passkey de una cuenta SSO sin clave no la crea")
	}
	if aviso := puente(t, ana); !strings.Contains(aviso, `id="e2e-retry"`) || !enlaceDelAlta.MatchString(aviso) {
		t.Fatalf("con una passkey que aún no abre nada, el aviso: %s", aviso)
	}

	// Con huella (la clave ya existe): ni `first` ni el botón; una passkey nueva no
	// abriría lo cerrado con la de antes.
	key, _ := recoverywrap.NewUnlockKey()
	prf := recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}
	sobre := sobreDe(t, recoverywrap.KindPasskey, anaID, portatil, prf, "", bytes.Repeat([]byte{7}, 32), key)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", ana, map[string]any{"envelope": sobre}); rec.Code != http.StatusNoContent {
		t.Fatalf("el sobre de la primera passkey: %d %s", rec.Code, rec.Body)
	}
	if first(t, ana, credencial(t, anaID, "movil"), vuelta) {
		t.Fatal("con la clave creada, otra passkey la crearía de nuevo")
	}
	if aviso := puente(t, ana); enlaceDelAlta.MatchString(aviso) {
		t.Fatalf("con huella, el aviso sigue ofreciendo crear la clave: %s", aviso)
	}

	// Con contraseña: la clave nace con su sobre de contraseña al entrar con ella.
	bea := l.mkUser(t, "bea@acme.example", "contraseña-de-bea-1")
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: org.ID, UserID: bea.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	beaSess := l.sesionDesde(t, bea.ID, org.ID, 0, "pwd")
	if first(t, beaSess, credencial(t, bea.ID, "bea"), vuelta) {
		t.Fatal("una cuenta con contraseña crearía la clave con la passkey")
	}
	if aviso := puente(t, beaSess); enlaceDelAlta.MatchString(aviso) {
		t.Fatalf("con contraseña, el aviso ofrece crear la clave con una passkey: %s", aviso)
	}
}

// El `auth_age` del relevo es el de la sesión de este navegador, que la base guarda
// en `created_at` (edadParaElRelevo). La sesión que abre el paso del segundo factor
// conserva el `auth_time` de su origen (D20): con un SSO de hace tres días y el
// código de ahora, el relevo la cuenta como recién abierta y no pide otro SSO y otro
// código. Una sesión que de verdad es de hace tres días sigue contando tres días.
func TestElRelevoCuentaLaSesionDeEsteNavegador(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme-relevo", Name: "Acme Relevo"})
	if err != nil {
		t.Fatal(err)
	}
	u := caOrgUser(t, l, org, "ana-relevo@acme.example")
	c := l.sesionBorrado(t, u.ID, org.ID, 72*time.Hour, "federated", "mfa")
	relevo := func() relevoDatos {
		t.Helper()
		sum := sha256.Sum256([]byte("verificador-de-prueba-con-longitud-suficiente"))
		q := url.Values{
			"client_id": {"sytue-contacts"}, "redirect_uri": {"https://contacts.sytue.eu/contacts/auth/callback"},
			"response_type": {"code"}, "scope": {"openid"}, "state": {"st"}, "sytue_unlock": {"1"},
			"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
		}
		req := httptest.NewRequest(http.MethodGet, "/oauth2/authorize?"+q.Encode(), http.NoBody)
		req.AddCookie(c)
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		m := datosDelRelevo.FindStringSubmatch(rec.Body.String())
		if rec.Code != http.StatusOK || m == nil {
			t.Fatalf("relevo: %d %s", rec.Code, rec.Header().Get("Location"))
		}
		var datos relevoDatos
		if err := json.Unmarshal([]byte(m[1]), &datos); err != nil {
			t.Fatal(err)
		}
		return datos
	}
	if d := relevo(); d.AuthAge > 120_000 {
		t.Fatalf("la sesión abierta ahora (auth_time de hace tres días) cuenta %d ms para el relevo", d.AuthAge)
	}
	if _, err := l.st.DB().Exec(l.ctx, `UPDATE sessions SET created_at = auth_time WHERE token_hash = $1`, domain.HashToken(c.Value)); err != nil {
		t.Fatal(err)
	}
	if d := relevo(); d.AuthAge < (72 * time.Hour).Milliseconds() {
		t.Fatalf("una sesión abierta hace tres días cuenta %d ms para el relevo", d.AuthAge)
	}
}
