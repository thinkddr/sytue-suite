// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// Cambiar el @usuario y el móvil desde Mi cuenta (mig 0126) contra un PostgreSQL real:
// los dos piden la contraseña; el @usuario anterior queda reservado para quien lo
// dejó y no se cambia dos veces en 30 días; el móvil nuevo no se fija sin el código, y
// que es de otra cuenta solo se dice después; y el tope global de SMS por hora.
package http

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

func codigoDeError(out map[string]any) string {
	if e, ok := out["error"].(map[string]any); ok {
		c, _ := e["code"].(string)
		return c
	}
	return ""
}

func TestMiCuenta_CambiarElUsuario(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	const pw = "una-contraseña-larga-2026"
	ana := l.mkUser(t, "ana@acme.example", pw)
	tok := l.token(t, ana.ID, "", nil)
	viejo := ana.Username

	for _, c := range []struct {
		username, password, code string
		status                   int
	}{
		{"ana.nueva", "mala", "", http.StatusUnauthorized},
		{"a", pw, "username_invalid", http.StatusBadRequest},
		{"soporte", pw, "username_taken", http.StatusConflict},
	} {
		rr, out := l.do(t, http.MethodPut, "/api/v1/me/username", tok, map[string]string{"username": c.username, "password": c.password})
		if rr.Code != c.status || (c.code != "" && codigoDeError(out) != c.code) {
			t.Fatalf("%q: status=%d %v", c.username, rr.Code, out)
		}
	}
	otra := l.mkUser(t, "bea@acme.example", pw)
	if rr, out := l.do(t, http.MethodPut, "/api/v1/me/username", tok, map[string]string{"username": "@" + otra.Username, "password": pw}); rr.Code != http.StatusConflict || codigoDeError(out) != "username_taken" {
		t.Fatalf("el de otra persona: status=%d %v", rr.Code, out)
	}

	l.sinLimites(t)
	rr, out := l.do(t, http.MethodPut, "/api/v1/me/username", tok, map[string]string{"username": "@Ana.Nueva", "password": pw})
	if rr.Code != http.StatusOK || out["username"] != "ana.nueva" {
		t.Fatalf("cambiar: status=%d %v", rr.Code, out)
	}
	if got, err := l.st.GetUserByUsername(l.ctx, "ana.nueva"); err != nil || got.ID != ana.ID {
		t.Fatalf("el nuevo no es suyo: %+v %v", got, err)
	}
	// El anterior queda reservado: otra persona no lo coge, ni eligiéndolo ni asignado.
	if libre, err := l.st.UsernameLibre(l.ctx, viejo); err != nil || libre {
		t.Fatalf("el @usuario que deja está libre para otros: %v %v", libre, err)
	}
	if libre, err := l.st.UsernameLibrePara(l.ctx, otra.ID, viejo); err != nil || libre {
		t.Fatalf("otra persona puede quedarse con el reservado: %v %v", libre, err)
	}
	if libre, err := l.st.UsernameLibrePara(l.ctx, ana.ID, viejo); err != nil || !libre {
		t.Fatalf("quien lo dejó no puede recuperarlo: %v %v", libre, err)
	}
	// Y no se cambia otra vez en 30 días.
	if rr, out := l.do(t, http.MethodPut, "/api/v1/me/username", tok, map[string]string{"username": "ana.otra", "password": pw}); rr.Code != http.StatusTooManyRequests || codigoDeError(out) != "username_recent" {
		t.Fatalf("segundo cambio: status=%d %v", rr.Code, out)
	}

	// VISTO EN ROJO sin `username_is_address` en GET /me: «en una organización el
	// @usuario no es su dirección: <nil>».
	if _, out := l.do(t, http.MethodGet, "/api/v1/me", tok, nil); out["username_is_address"] != false {
		t.Fatalf("en una organización el @usuario no es su dirección: %v", out["username_is_address"])
	}
}

// En una cuenta personal el @usuario ES su dirección: cambiarlo la muda entera —buzón,
// dirección de entrar y nombre de la cuenta— y la anterior se queda como alias para
// siempre, sin pasar a otra persona ni cuando acaba la reserva del @usuario.
//
// VISTO EN ROJO con el servidor de antes (ADR 0088): «"Mi cuenta" no sabe que su
// @usuario es su dirección: <nil>» y «cambiar: status=409» con `username_is_address`.
func TestMiCuenta_CambiarLaDireccionPersonal(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	const pw = "una-contraseña-larga-2026"
	l.sinLimites(t)
	if rr := l.alta(t, url.Values{"username": {"marta"}, "password": {pw}}); rr.Code != http.StatusOK {
		t.Fatalf("alta: %d", rr.Code)
	}
	marta, err := l.st.GetUserByUsername(l.ctx, "marta")
	if err != nil {
		t.Fatal(err)
	}
	_, dominio, _ := strings.Cut(marta.Email, "@")
	vieja, nueva := "marta@"+dominio, "marta.otra@"+dominio
	if marta.Email != vieja {
		t.Fatalf("el alta por @usuario no entra con su dirección: %q", marta.Email)
	}
	tok := l.token(t, marta.ID, "", nil)
	if _, out := l.do(t, http.MethodGet, "/api/v1/me", tok, nil); out["username_is_address"] != true {
		t.Errorf("«Mi cuenta» no sabe que su @usuario es su dirección: %v", out["username_is_address"])
	}
	yaEnMail(t, l, marta.ID) // como si el reconciliador ya hubiera pasado

	rr, out := l.do(t, http.MethodPut, "/api/v1/me/username", tok, map[string]string{"username": "marta.otra", "password": pw})
	if rr.Code != http.StatusOK || out["username"] != "marta.otra" || out["address"] != nueva {
		t.Fatalf("cambiar: status=%d %v", rr.Code, out)
	}
	if got, err := l.st.GetUserByID(l.ctx, marta.ID); err != nil || got.Email != nueva {
		t.Fatalf("no entra con la dirección nueva: %q %v", got.Email, err)
	}
	// Con la anterior sigue entrando, y le sigue llegando.
	if got, err := l.st.GetUserByAddress(l.ctx, vieja); err != nil || got.ID != marta.ID {
		t.Fatalf("la dirección anterior ya no es suya: %+v %v", got, err)
	}
	personal := cuentaPersonalDe(t, l, marta.ID)
	if personal.Name != nueva {
		t.Fatalf("la cuenta personal se sigue llamando %q", personal.Name)
	}
	if got := direccionesDe(t, l, personal.OrgID, marta.ID); got != nueva+" (principal), "+vieja {
		t.Fatalf("buzón: %s", got)
	}
	// La nueva espera al reconciliador, que muda la cuenta de Sytue Mail.
	if !pendienteEnMail(t, l, nueva) {
		t.Fatal("la dirección nueva no está en la cola de Sytue Mail")
	}

	// La anterior no la coge nadie, tampoco acabada la reserva del @usuario.
	if _, err := l.st.DB().Exec(l.ctx, `UPDATE usernames_retirados SET hasta = now() - interval '1 day'`); err != nil {
		t.Fatal(err)
	}
	if libre, err := l.st.UsernameLibre(l.ctx, "marta"); err != nil || libre {
		t.Fatalf("la dirección que deja queda libre para otra persona: %v %v", libre, err)
	}

	// Pasado el plazo, puede volver a la anterior: vuelve a ser la principal.
	yaEnMail(t, l, marta.ID)
	if _, err := l.st.DB().Exec(l.ctx, `UPDATE users SET username_changed_at = now() - interval '31 days' WHERE id = $1`, marta.ID); err != nil {
		t.Fatal(err)
	}
	if rr, out := l.do(t, http.MethodPut, "/api/v1/me/username", tok, map[string]string{"username": "marta", "password": pw}); rr.Code != http.StatusOK || out["address"] != vieja {
		t.Fatalf("volver: status=%d %v", rr.Code, out)
	}
	if got := direccionesDe(t, l, personal.OrgID, marta.ID); got != vieja+" (principal), "+nueva {
		t.Fatalf("buzón al volver: %s", got)
	}
	if !pendienteEnMail(t, l, vieja) {
		t.Fatal("la que vuelve a ser principal no vuelve a la cola de Sytue Mail")
	}
}

func cuentaPersonalDe(t *testing.T, l *liveServer, userID string) store.OrgMembership {
	t.Helper()
	mems, err := l.st.ListOrgMembershipsForUser(l.ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mems {
		if m.Kind == domain.OrgKindPersonal {
			return m
		}
	}
	t.Fatalf("sin cuenta personal: %+v", mems)
	return store.OrgMembership{}
}

// direccionesDe: las de la persona en esa cuenta, la principal primero.
func direccionesDe(t *testing.T, l *liveServer, orgID, userID string) string {
	t.Helper()
	bs, err := l.st.ListOrgMailboxes(l.ctx, orgID, userID)
	if err != nil {
		t.Fatal(err)
	}
	partes := make([]string, 0, len(bs))
	for _, b := range bs {
		if b.Primary {
			partes = append(partes, b.Address+" (principal)")
		} else {
			partes = append(partes, b.Address)
		}
	}
	return strings.Join(partes, ", ")
}

func yaEnMail(t *testing.T, l *liveServer, userID string) {
	t.Helper()
	if _, err := l.st.DB().Exec(l.ctx, `UPDATE org_mailboxes SET provisioned_at = now() WHERE user_id = $1`, userID); err != nil {
		t.Fatal(err)
	}
}

func pendienteEnMail(t *testing.T, l *liveServer, direccion string) bool {
	t.Helper()
	ps, err := l.st.PendingMailboxes(l.ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.Address == direccion && p.Primary {
			return true
		}
	}
	return false
}

func TestMiCuenta_CambiarOAnadirElMovil(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	sms := l.smsDePrueba()
	const pw = "una-contraseña-larga-2026"
	// Una cuenta de antes de la 0066: sin móvil.
	luis := l.mkUser(t, "luis@acme.example", pw)
	tok := l.token(t, luis.ID, "", nil)
	const movil = "+34611222333"

	if rr, _ := l.do(t, http.MethodPut, "/api/v1/me/phone", tok, map[string]string{"phone": movil, "password": "mala"}); rr.Code != http.StatusUnauthorized {
		t.Fatalf("sin contraseña: status=%d", rr.Code)
	}
	if rr, out := l.do(t, http.MethodPut, "/api/v1/me/phone", tok, map[string]string{"phone": "611222333", "password": pw}); rr.Code != http.StatusBadRequest || codigoDeError(out) != "phone_invalid" {
		t.Fatalf("sin prefijo: status=%d %v", rr.Code, out)
	}
	l.sinLimites(t)
	rr, out := l.do(t, http.MethodPut, "/api/v1/me/phone", tok, map[string]string{"phone": "+34 611 222 333", "password": pw})
	if rr.Code != http.StatusAccepted || out["pending"] != movil {
		t.Fatalf("pedir el código: status=%d %v", rr.Code, out)
	}
	if got := mustUser(t, l, luis.ID); got.Phone != "" {
		t.Fatal("el móvil no se fija antes del código")
	}
	// Otro código antes del minuto, no.
	if rr, out := l.do(t, http.MethodPut, "/api/v1/me/phone", tok, map[string]string{"phone": movil, "password": pw}); rr.Code != http.StatusTooManyRequests || codigoDeError(out) != "code_wait" {
		t.Fatalf("reenvío inmediato: status=%d %v", rr.Code, out)
	}
	if rr, out := l.do(t, http.MethodPost, "/api/v1/me/phone/verify", tok, map[string]string{"code": "000000"}); rr.Code != http.StatusBadRequest || codigoDeError(out) != "code_wrong" {
		t.Fatalf("código malo: status=%d %v", rr.Code, out)
	}
	if rr, out := l.do(t, http.MethodPost, "/api/v1/me/phone/verify", tok, map[string]string{"code": sms.codigo(t, movil)}); rr.Code != http.StatusOK || out["phone"] != movil {
		t.Fatalf("código bueno: status=%d %v", rr.Code, out)
	}
	if got := mustUser(t, l, luis.ID); got.Phone != movil {
		t.Fatalf("móvil sin fijar: %+v", got)
	}
	if rr := l.formulario(t, "/login/", url.Values{"email": {"+34 611 222 333"}, "password": {pw}}); rr.Code != http.StatusFound {
		t.Fatalf("entrar con el móvil nuevo: status=%d", rr.Code)
	}

	// El de otra cuenta se puede pedir (no delata a nadie) y solo tras el código se dice.
	l.sinLimites(t)
	eva := l.mkUser(t, "eva@acme.example", pw)
	tokEva := l.token(t, eva.ID, "", nil)
	if rr, _ := l.do(t, http.MethodPut, "/api/v1/me/phone", tokEva, map[string]string{"phone": movil, "password": pw}); rr.Code != http.StatusAccepted {
		t.Fatalf("pedir un móvil con cuenta: status=%d", rr.Code)
	}
	if rr, out := l.do(t, http.MethodPost, "/api/v1/me/phone/verify", tokEva, map[string]string{"code": sms.codigo(t, movil)}); rr.Code != http.StatusConflict || codigoDeError(out) != "phone_has_account" {
		t.Fatalf("móvil de otra cuenta: status=%d %v", rr.Code, out)
	}
	if got := mustUser(t, l, eva.ID); got.Phone != "" {
		t.Fatal("se fijó el móvil de otra cuenta")
	}
	// Sin código pendiente, verificar es «pide otro».
	if rr, out := l.do(t, http.MethodPost, "/api/v1/me/phone/verify", tokEva, map[string]string{"code": "123456"}); rr.Code != http.StatusGone || codigoDeError(out) != "code_expired" {
		t.Fatalf("sin código pendiente: status=%d %v", rr.Code, out)
	}
}

// Pedir otro código antes del minuto se rechaza SIN gastar cupo de SMS. Antes el
// cupo del número (tres seguidos) se gastaba antes de mirar la espera: tras tres
// «espera un minuto», el código que sí tocaba salía como «demasiados SMS».
func TestMiCuenta_LaEsperaDelMinutoNoGastaCupoDeSMS(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	l.smsDePrueba()
	l.sinLimites(t)
	const pw = "una-contraseña-larga-2026"
	const movil = "+34633444555"
	ana := l.mkUser(t, "ana@acme.example", pw)
	tok := l.token(t, ana.ID, "", nil)
	pedir := func() (int, string) {
		rr, out := l.do(t, http.MethodPut, "/api/v1/me/phone", tok, map[string]string{"phone": movil, "password": pw})
		return rr.Code, codigoDeError(out)
	}
	if code, motivo := pedir(); code != http.StatusAccepted {
		t.Fatalf("primer código: status=%d %s", code, motivo)
	}
	for range 5 {
		if code, motivo := pedir(); code != http.StatusTooManyRequests || motivo != "code_wait" {
			t.Fatalf("antes del minuto: status=%d %s", code, motivo)
		}
	}
	// Pasa el minuto.
	if _, err := l.st.DB().Exec(l.ctx, `UPDATE phone_change_codes SET sent_at = sent_at - interval '2 minutes'
		WHERE user_id = $1`, ana.ID); err != nil {
		t.Fatal(err)
	}
	if code, motivo := pedir(); code != http.StatusAccepted {
		t.Fatalf("pasado el minuto, el segundo código: status=%d %s (la espera gastó el cupo)", code, motivo)
	}
}

// El tope global de SMS por hora frena aunque cada número y cada IP estén dentro de
// los suyos (ADR 0041), y lo frenado no llega a mandarse.
func TestMiCuenta_TopeGlobalDeSMS(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	sms := l.smsDePrueba()
	l.srv.smsGlobalLimiter = pg.NewRateLimiter(l.st.DB(), pg.RateLimiterConfig{PerSecond: 1.0 / 3600, Burst: 1})
	const pw = "una-contraseña-larga-2026"
	a := l.mkUser(t, "a@acme.example", pw)
	b := l.mkUser(t, "b@acme.example", pw)
	if rr, _ := l.do(t, http.MethodPut, "/api/v1/me/phone", l.token(t, a.ID, "", nil), map[string]string{"phone": "+34622000001", "password": pw}); rr.Code != http.StatusAccepted {
		t.Fatalf("primer SMS: status=%d", rr.Code)
	}
	rr, out := l.do(t, http.MethodPut, "/api/v1/me/phone", l.token(t, b.ID, "", nil), map[string]string{"phone": "+34622000002", "password": pw})
	if rr.Code != http.StatusTooManyRequests || codigoDeError(out) != "sms_limit" {
		t.Fatalf("pasado el tope global: status=%d %v", rr.Code, out)
	}
	sms.mu.Lock()
	_, mandado := sms.texto["+34622000002"]
	sms.mu.Unlock()
	if mandado {
		t.Fatal("pasado el tope se mandó el SMS")
	}
}
