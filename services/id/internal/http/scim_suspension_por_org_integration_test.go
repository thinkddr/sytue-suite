// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// cuerpoParcheSCIM es el PATCH de un solo atributo, con la forma de Entra ID.
func cuerpoParcheSCIM(path string, valor any) map[string]any {
	return map[string]any{
		"schemas":    []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
		"Operations": []any{map[string]any{"op": "Replace", "path": path, "value": valor}},
	}
}

func (l *liveServer) parcheSCIM(t *testing.T, id, path string, valor any) {
	t.Helper()
	rr, _ := l.do(t, http.MethodPatch, "/scim/v2/Users/"+id, itSCIMToken, cuerpoParcheSCIM(path, valor))
	if rr.Code != http.StatusOK {
		t.Fatalf("PATCH %s=%v: %d %s", path, valor, rr.Code, rr.Body)
	}
}

// Desactivar a alguien desde el directorio de su empresa (SCIM `active: false`, como dan de
// baja Okta y Entra) corta esa empresa y nada más si la persona está también en otra parte
// (mig 0137, dueño, 2026-12-22). A quien solo está ahí se le sigue suspendiendo la cuenta.
func TestSCIMDesactivarSoloSuspendeEnEsaOrganizacion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	aqui, admin := l.seedOrgAdmin(t, itSCIMOrg)
	otra, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "globex", Name: "Globex SL"})
	if err != nil {
		t.Fatal(err)
	}
	ana := l.addMember(t, aqui, "ana@scim.test", domain.RoleMember)
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: otra.ID, UserID: ana.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.st.CreateAppPassword(l.ctx, ana.ID, aqui.ID, domain.HashToken("secreto-de-aqui"), "Correo"); err != nil {
		t.Fatal(err)
	}
	l.liveSession(t, aqui, ana.ID, "sesion-aqui")
	l.liveSession(t, otra, ana.ID, "sesion-otra")
	tokAqui, tokOtra := l.token(t, ana.ID, aqui.Slug, []string{"member"}), l.token(t, ana.ID, otra.Slug, []string{"member"})
	tokAdmin := l.token(t, admin.ID, aqui.Slug, []string{"admin"})

	parche := func(id, path string, valor any) {
		t.Helper()
		l.parcheSCIM(t, id, path, valor)
	}
	activaEnElDirectorio := func(id string) any {
		t.Helper()
		_, out := l.do(t, http.MethodGet, "/scim/v2/Users/"+id, itSCIMToken, nil)
		return out["active"]
	}
	entra := func(tok string) bool {
		t.Helper()
		rr, _ := l.do(t, http.MethodGet, "/api/v1/me", tok, nil)
		return rr.Code == http.StatusOK
	}
	enLaConsola := func(id string) (estado, soloAqui any) {
		t.Helper()
		_, out := l.do(t, http.MethodGet, "/api/v1/admin/users", tokAdmin, nil)
		filas, _ := out["items"].([]any)
		for _, f := range filas {
			if fila, _ := f.(map[string]any); fila["id"] == id {
				return fila["status"], fila["suspended_here"]
			}
		}
		return nil, nil
	}
	appPassword := func() error {
		_, _, err := l.st.UserByAppPassword(l.ctx, domain.HashToken("secreto-de-aqui"))
		return err
	}
	if !entra(tokAqui) || !entra(tokOtra) || appPassword() != nil {
		t.Fatal("precondición: Ana entra en las dos y su contraseña de aplicación vale")
	}

	// Con el texto de Entra, y dos veces, como en cada sincronización.
	for range 2 {
		parche(ana.ID, "active", "False")
	}
	if s, _ := l.estado(t, ana.ID); s != "active" {
		t.Errorf("la cuenta entera ha quedado %q", s)
	}
	if entra(tokAqui) {
		t.Error("su token de la empresa que la desactivó sigue valiendo")
	}
	if !entra(tokOtra) {
		t.Error("se le ha cortado también la otra organización")
	}
	if appPassword() == nil {
		t.Error("su contraseña de aplicación de aquí sigue abriendo el correo")
	}
	if n := l.cuenta(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND revoked_at IS NULL`, ana.ID); n != 1 {
		t.Errorf("quedan %d sesiones; quiero solo la de la otra organización", n)
	}
	if orgs, err := l.st.ListOrgMembershipsForUser(l.ctx, ana.ID); err != nil || len(orgs) != 1 || orgs[0].Slug != otra.Slug {
		t.Errorf("sus organizaciones para los demás servicios: %+v (%v); quiero solo %s", orgs, err, otra.Slug)
	}
	if a := activaEnElDirectorio(ana.ID); a != false {
		t.Errorf("el directorio la ve active=%v", a)
	}
	if s, solo := enLaConsola(ana.ID); s != "suspended" || solo != true {
		t.Errorf("Sytue Admin la enseña %v (solo aquí: %v)", s, solo)
	}

	// Un cambio de puesto no la reactiva; activarla, sí, y con lo que tenía.
	parche(ana.ID, "title", "Directora")
	if entra(tokAqui) {
		t.Error("cambiarle el puesto le ha devuelto el acceso")
	}
	parche(ana.ID, "active", true)
	if !entra(tokAqui) || appPassword() != nil || activaEnElDirectorio(ana.ID) != true {
		t.Error("al activarla no ha vuelto su acceso")
	}

	// También la reactiva quien administra la organización.
	parche(ana.ID, "active", false)
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/admin/users/"+ana.ID+"/reactivate", tokAdmin, nil); rr.Code != http.StatusOK {
		t.Fatalf("reactivar desde Sytue Admin: %d %s", rr.Code, rr.Body)
	}
	if s, solo := enLaConsola(ana.ID); s != "active" || solo != false || !entra(tokAqui) {
		t.Errorf("tras reactivarla: %v (solo aquí: %v)", s, solo)
	}

	// Quien solo está en esta empresa: la cuenta entera, como siempre.
	sola := l.addMember(t, aqui, "sola@scim.test", domain.RoleMember)
	parche(sola.ID, "active", false)
	if s, _ := l.estado(t, sola.ID); s != "suspended" {
		t.Errorf("quien solo está aquí ha quedado %q; quiero suspended", s)
	}
	if s, solo := enLaConsola(sola.ID); s != "suspended" || solo != false {
		t.Errorf("Sytue Admin enseña a quien solo está aquí %v (solo aquí: %v)", s, solo)
	}
}

// El directorio de una empresa repite `active: true` en cada sincronización: no puede
// levantar con eso el bloqueo de la plataforma (mig 0138). Al desbloquearla, vuelve a mandar.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay.
func TestSCIMNoLevantaUnBloqueoDeLaPlataforma(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	aqui, _ := l.seedOrgAdmin(t, itSCIMOrg)
	op := operadorElevado(t, l, "global@id.test")
	ana := l.addMember(t, aqui, "ana@scim.test", domain.RoleMember)
	plataforma := func(accion string) {
		t.Helper()
		ruta := "/api/v1/platform/orgs/" + aqui.ID + "/members/" + ana.ID + "/" + accion
		if rec := l.pimReq(t, http.MethodPost, ruta, op, []string{"pwd", "mfa"}, `{"reason":"cuenta comprometida"}`); rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", accion, rec.Code, rec.Body)
		}
	}
	queda := func(cuando, quiero string) {
		t.Helper()
		if s, _ := l.estado(t, ana.ID); s != quiero {
			t.Fatalf("%s: la cuenta queda %q; quiero %s", cuando, s, quiero)
		}
	}

	plataforma("block")
	for range 2 {
		l.parcheSCIM(t, ana.ID, "active", "True")
	}
	queda("PATCH active:true", "suspended")
	rr, out := l.do(t, http.MethodPut, "/scim/v2/Users/"+ana.ID, itSCIMToken, map[string]any{
		"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:User"}, "userName": ana.Email, "active": true, "title": "Directora",
	})
	if rr.Code != http.StatusOK || out["active"] != false || out["title"] != "Directora" {
		t.Fatalf("PUT active:true: %d %s; quiero el puesto cambiado y la cuenta inactiva", rr.Code, rr.Body)
	}
	queda("PUT active:true", "suspended")

	plataforma("unblock")
	queda("desbloquear", "active")
	l.parcheSCIM(t, ana.ID, "active", false)
	queda("el directorio la suspende", "suspended")
	l.parcheSCIM(t, ana.ID, "active", true)
	queda("el directorio la reactiva", "active")
}

// A quien está también en otra organización, su directorio no le reactiva la cuenta entera,
// la haya suspendido quien la haya suspendido: solo levanta lo que él corta aquí.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay.
func TestSCIMNoReactivaLaCuentaDeQuienEstaEnOtraOrganizacion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	aqui, _ := l.seedOrgAdmin(t, itSCIMOrg)
	otra, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "globex", Name: "Globex SL"})
	if err != nil {
		t.Fatal(err)
	}
	ana := l.addMember(t, aqui, "ana@scim.test", domain.RoleMember)
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: otra.ID, UserID: ana.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	suspendidaAqui := func() bool {
		t.Helper()
		si, err := l.st.SuspendidaEnTenant(l.ctx, aqui.Slug, ana.ID)
		if err != nil {
			t.Fatal(err)
		}
		return si
	}

	l.parcheSCIM(t, ana.ID, "active", false)
	if _, err := l.st.SetUserStatus(l.ctx, nil, ana.ID, domain.StatusSuspended); err != nil {
		t.Fatal(err)
	}
	if !suspendidaAqui() {
		t.Fatal("precondición: suspendida aquí por su directorio, y la cuenta entera por quien administra")
	}
	l.parcheSCIM(t, ana.ID, "active", true)
	if s, _ := l.estado(t, ana.ID); s != "suspended" {
		t.Errorf("su directorio le ha reactivado la cuenta entera: %q", s)
	}
	if suspendidaAqui() {
		t.Error("lo que su directorio cortó aquí no ha vuelto")
	}
}

// Un cambio de puesto que se cruza con una suspensión no la deshace: el PATCH lee la ficha
// todavía activa, espera a que la suspensión confirme, y entonces no puede escribir lo leído.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay.
func TestSCIMUnCambioDePuestoNoDeshaceLaSuspensionQueSeCruza(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	aqui, _ := l.seedOrgAdmin(t, itSCIMOrg)
	for _, c := range []struct {
		quien     string
		suspender func(pg.Querier, string) (bool, error)
	}{
		{"plataforma", func(q pg.Querier, id string) (bool, error) {
			return l.st.BloquearDesdeLaPlataforma(l.ctx, q, id)
		}},
		{"administradora", func(q pg.Querier, id string) (bool, error) {
			return l.st.SetUserStatus(l.ctx, q, id, domain.StatusSuspended)
		}},
	} {
		u := l.addMember(t, aqui, c.quien+"@scim.test", domain.RoleMember)
		codigo := make(chan int, 1)
		esperando := false
		if err := l.st.InTx(l.ctx, func(q pg.Querier) error {
			if _, err := c.suspender(q, u.ID); err != nil {
				return err
			}
			go func() {
				rr, _ := l.do(t, http.MethodPatch, "/scim/v2/Users/"+u.ID, itSCIMToken, cuerpoParcheSCIM("title", "Directora"))
				codigo <- rr.Code
			}()
			for limite := time.Now().Add(10 * time.Second); !esperando && time.Now().Before(limite); time.Sleep(20 * time.Millisecond) {
				if err := l.st.DB().QueryRow(l.ctx, `SELECT EXISTS (SELECT 1 FROM pg_locks WHERE NOT granted)`).Scan(&esperando); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if c := <-codigo; c != http.StatusOK || !esperando {
			t.Fatalf("PATCH del puesto: %d (esperó a la suspensión: %v)", c, esperando)
		}
		if s, _ := l.estado(t, u.ID); s != "suspended" {
			t.Errorf("%s: el cambio de puesto ha deshecho la suspensión: %q", c.quien, s)
		}
		if got, err := l.st.GetUserByID(l.ctx, u.ID); err != nil || got.Title != "Directora" {
			t.Errorf("%s: el puesto no se guardó: %q, %v", c.quien, got.Title, err)
		}
	}
}

// El directorio de una empresa no le cambia el correo de acceso a quien está también en otra
// organización: «Olvidé mi contraseña» escribe ahí, y con eso se quedaba con la cuenta de las
// dos. El PUT que lo trae junto a la baja aplica la baja, contesta con el correo de verdad y
// queda en la auditoría. A quien solo está aquí se lo cambia, y a uno ocupado es un 409.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay.
func TestSCIMNoCambiaElCorreoDeQuienEstaEnOtraOrganizacion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	aqui, _ := l.seedOrgAdmin(t, itSCIMOrg)
	otra, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "globex", Name: "Globex SL"})
	if err != nil {
		t.Fatal(err)
	}
	ana := l.addMember(t, aqui, "ana@scim.test", domain.RoleMember)
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: otra.ID, UserID: ana.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	sola := l.addMember(t, aqui, "sola@scim.test", domain.RoleMember)
	if _, err := l.st.DB().Exec(l.ctx, `UPDATE users SET email_verified = true WHERE id IN ($1, $2)`, ana.ID, sola.ID); err != nil {
		t.Fatal(err)
	}
	pone := func(id, correo string, activa bool) (int, any) {
		t.Helper()
		rr, out := l.do(t, http.MethodPut, "/scim/v2/Users/"+id, itSCIMToken, map[string]any{
			"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:User"}, "userName": correo, "active": activa, "title": "Directora",
		})
		return rr.Code, out["userName"]
	}
	ficha := func(id string) domain.User {
		t.Helper()
		u, err := l.st.GetUserByID(l.ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}

	if c, nombre := pone(ana.ID, "nueva@scim.test", false); c != http.StatusOK || nombre != ana.Email {
		t.Errorf("PUT de quien está en otra: %d, userName %v; quiero 200 y %s", c, nombre, ana.Email)
	}
	l.parcheSCIM(t, ana.ID, "userName", "nueva@scim.test")
	if u := ficha(ana.ID); u.Email != ana.Email || !u.EmailVerified || u.Title != "Directora" || u.Status != domain.StatusActive {
		t.Errorf("su cuenta queda %+v; quiero su correo, verificado, el puesto nuevo y activa", u)
	}
	if si, err := l.st.SuspendidaEnTenant(l.ctx, aqui.Slug, ana.ID); err != nil || !si {
		t.Errorf("la baja que venía con el correo no se ha aplicado aquí: %v, %v", si, err)
	}
	if n := l.cuenta(t, `SELECT count(*) FROM audit_log WHERE action = 'scim.member.email_ignored' AND target = $1`, ana.ID); n != 2 {
		t.Errorf("%d cambios de correo ignorados en la auditoría; quiero 2", n)
	}

	if c, _ := pone(sola.ID, "Ana@scim.test", true); c != http.StatusConflict {
		t.Errorf("un correo ocupado: %d; quiero 409", c)
	}
	if c, nombre := pone(sola.ID, "Sola@scim.test", true); c != http.StatusOK || nombre != sola.Email || !ficha(sola.ID).EmailVerified {
		t.Errorf("repetirle su correo: %d, %v; quiero que siga verificado", c, nombre)
	}
	if c, nombre := pone(sola.ID, "nueva@scim.test", true); c != http.StatusOK || nombre != "nueva@scim.test" || ficha(sola.ID).EmailVerified {
		t.Errorf("a quien solo está aquí: %d, %v; quiero el correo nuevo y sin verificar", c, nombre)
	}
}
