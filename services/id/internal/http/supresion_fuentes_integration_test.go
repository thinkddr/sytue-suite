// SPDX-License-Identifier: Apache-2.0

//go:build integration

// La supresión RGPD suelta sus fuentes congeladas sin el interruptor de D6
// (fuentes_de_bajas.go, soltarFuentesDeLaSupresion y merge.SueltaSinInterruptor).
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package http

import (
	"context"
	"errors"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// suprimir da de baja a `u` por una solicitud de supresión de `org`, con sus datos
// personales ya borrados en los servicios, como la deja BarrerCuentasBorradas justo
// antes de soltar sus fuentes.
func (l *liveServer) suprimir(t *testing.T, org domain.Organization, u domain.User) {
	t.Helper()
	sol, err := l.st.CrearSolicitudRGPD(l.ctx, store.SolicitudRGPD{
		OrgID: org.ID, SubjectUserID: u.ID, SubjectEmail: u.Email,
		Kind: store.SolicitudSupresion, Channel: "email", ReceivedAt: time.Now(),
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.st.IniciarSupresionRGPD(l.ctx, org.ID, sol.ID, ""); err != nil {
		t.Fatalf("supresión de %s: %v", u.Email, err)
	}
	if err := l.st.MarcarDatosPersonalesBorrados(l.ctx, u.ID); err != nil {
		t.Fatal(err)
	}
}

// Con SYTUE_ID_RELEASE_DEPARTED_SOURCES apagado, la supresión suelta sus fuentes
// congeladas en todas las bases y borra lo muerto de esa época. Con una retención
// legal en Drive sobre la persona, lo de Drive no se suelta ni se borra y queda en
// la auditoría; lo de Calendar, que no tiene retenciones, sí. Y la supresión sigue:
// no es un fallo. Lo de una baja propia, con el interruptor apagado, sigue
// congelado. El barrido, con el interruptor apagado, también suelta lo de una
// supresión (las que ya se dieron por terminadas antes de esto).
func TestLaSupresionSueltaSinElInterruptor(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	bases := l.conBasesDeFuentes(t)
	l.srv.cfg.ReleaseDepartedSources = false
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	miembro := func(email string) domain.User {
		u := l.mkUser(t, email, "")
		if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
			t.Fatal(err)
		}
		return u
	}
	suprimida := miembro("suprimida@acme.test")
	retenida := miembro("retenida@acme.test")
	terminada := miembro("terminada@acme.test")
	propia := miembro("propia@acme.test")
	for _, u := range []domain.User{suprimida, retenida, terminada} {
		l.suprimir(t, org, u)
	}
	if _, err := l.st.BorrarCuentaPropia(ctx, l.st.DB(), propia.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.st.MarcarDatosPersonalesBorrados(ctx, propia.ID); err != nil {
		t.Fatal(err)
	}
	const cal, drv = "calendar_private_storage_states", "drive_private_storage_states"
	for _, u := range []domain.User{suprimida, retenida, terminada, propia} {
		congelarConCapturaEnCalendar(t, bases.calendar, "acme", u.ID)
	}
	for _, u := range []domain.User{suprimida, retenida} {
		congelarFuente(t, bases.drive, drv, "acme", u.ID)
	}
	if _, err := bases.drive.PoolSinRLS(t).Exec(ctx, `INSERT INTO legal_holds(tenant,subject,created_by) VALUES('acme',$1,'quien-retiene')`, retenida.ID); err != nil {
		t.Fatal(err)
	}

	abiertas := l.srv.basesUnaVez()
	defer abiertas.cerrar()
	for _, u := range []domain.User{suprimida, retenida} {
		if err := l.srv.soltarFuentesDeLaSupresion(ctx, abiertas, u.ID); err != nil {
			t.Fatalf("supresión de %s: %v", u.Email, err)
		}
	}
	esperado := []struct {
		tabla, owner, modo string
	}{
		{cal, suprimida.ID, "legacy"},
		{drv, suprimida.ID, "legacy"},
		{cal, retenida.ID, "legacy"},
		{drv, retenida.ID, "frozen"},
		{cal, terminada.ID, "frozen"},
		{cal, propia.ID, "frozen"},
	}
	for _, e := range esperado {
		h := bases.calendar
		if e.tabla == drv {
			h = bases.drive
		}
		if m := modoDeFuente(t, h, e.tabla, "acme", e.owner); m != e.modo {
			t.Errorf("%s de %s: %s; quiero %s", e.tabla, e.owner, m, e.modo)
		}
	}
	for _, u := range []domain.User{suprimida, retenida} {
		if n := capturasEnCalendar(t, bases.calendar, "acme", u.ID); n != 0 {
			t.Errorf("lo muerto de %s sigue en Calendar: %d capturas", u.Email, n)
		}
	}
	const retenidas = `SELECT count(*) FROM audit_log WHERE action='org.retained_source.release_held' AND target=$1`
	if n := l.cuenta(t, retenidas, retenida.ID); n != 1 {
		t.Fatalf("auditoría de lo que conserva la retención: %d; quiero 1", n)
	}

	// La que ya se dio por terminada antes de esto: el barrido la suelta con el
	// interruptor apagado, y a la baja propia no.
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	if m := modoDeFuente(t, bases.calendar, cal, "acme", terminada.ID); m != "legacy" {
		t.Errorf("el barrido no soltó la supresión ya terminada: %s", m)
	}
	if n := capturasEnCalendar(t, bases.calendar, "acme", terminada.ID); n != 0 {
		t.Errorf("lo muerto de la supresión ya terminada sigue: %d capturas", n)
	}
	if m := modoDeFuente(t, bases.calendar, cal, "acme", propia.ID); m != "frozen" {
		t.Errorf("con el interruptor apagado se soltó una baja propia: %s", m)
	}
	if m := modoDeFuente(t, bases.drive, drv, "acme", retenida.ID); m != "frozen" {
		t.Errorf("el barrido soltó lo que conserva la retención: %s", m)
	}

	// Mientras dure la retención, cada pasada lo vuelve a intentar (es lo que ve
	// que se ha levantado), pero no lo vuelve a anotar: ni el barrido de D6 ni la
	// supresión que se repite mientras espera a Rooms.
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	if err := l.srv.soltarFuentesDeLaSupresion(ctx, abiertas, retenida.ID); err != nil {
		t.Fatal(err)
	}
	if n := l.cuenta(t, retenidas, retenida.ID); n != 1 {
		t.Fatalf("la retención se anotó %d veces en la auditoría; quiero 1", n)
	}

	// Levantada la retención, la pasada siguiente suelta y borra.
	if _, err := bases.drive.PoolSinRLS(t).Exec(ctx, `UPDATE legal_holds SET released_at=now() WHERE subject=$1`, retenida.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.srv.BarrerFuentesDeBajas(ctx); err != nil {
		t.Fatal(err)
	}
	if m := modoDeFuente(t, bases.drive, drv, "acme", retenida.ID); m != "legacy" {
		t.Errorf("levantada la retención, el barrido no la soltó: %s", m)
	}
}

// BarrerCuentasBorradas no da una supresión por terminada mientras no haya podido
// soltar sus fuentes congeladas: con Drive sin contestar, la ficha sigue sin
// anonimizar, la solicitud sin completar y la fuente congelada; con Drive de
// vuelta, la pasada siguiente la suelta, anonimiza la ficha y completa la
// solicitud. Es lo que vigila el bloque de account_delete.go que va antes de
// PurgarCuentaPropia: sin él, o detrás, la supresión se daba por terminada en la
// primera pasada con la copia ahí, y ya anonimizada no la vuelve a mirar nadie.
func TestLaSupresionNoSeTerminaSinSoltarSusFuentes(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	bases := l.conBasesDeFuentes(t)
	l.srv.cfg.ReleaseDepartedSources = false
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	u := l.mkUser(t, "suprimida@acme.test", "")
	if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	l.suprimir(t, org, u)
	// Que entre en el barrido: CuentasPropiasPendientes pide que se cerrara antes
	// que la vida de un access token.
	if _, err := l.st.DB().Exec(ctx, `UPDATE users SET closed_at = now() - interval '1 day' WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}
	const drv = "drive_private_storage_states"
	congelarFuente(t, bases.drive, drv, "acme", u.ID)

	conDrive := l.srv.basesDeServicio
	l.srv.basesDeServicio = func(ctx context.Context, svc string) (pg.Database, func(), error) {
		if svc == "drive" {
			return nil, nil, errors.New("drive no contesta")
		}
		return conDrive(ctx, svc)
	}
	if err := l.srv.BarrerCuentasBorradas(ctx); err != nil {
		t.Fatal(err)
	}
	const terminada = `SELECT count(*) FROM users u JOIN dsr_requests r ON r.id = u.erasure_request_id
		WHERE u.id = $1 AND (u.purged_at IS NOT NULL OR r.erasure_completed_at IS NOT NULL)`
	if n := l.cuenta(t, terminada, u.ID); n != 0 {
		t.Fatal("con Drive sin contestar, la supresión se dio por terminada con su fuente congelada")
	}
	if m := modoDeFuente(t, bases.drive, drv, "acme", u.ID); m != "frozen" {
		t.Fatalf("sin Drive no se podía soltar: %s", m)
	}

	l.srv.basesDeServicio = conDrive
	if err := l.srv.BarrerCuentasBorradas(ctx); err != nil {
		t.Fatal(err)
	}
	const completa = `SELECT count(*) FROM users u JOIN dsr_requests r ON r.id = u.erasure_request_id
		WHERE u.id = $1 AND u.purged_at IS NOT NULL AND r.erasure_completed_at IS NOT NULL`
	if n := l.cuenta(t, completa, u.ID); n != 1 {
		t.Fatal("con Drive de vuelta, la supresión no se terminó")
	}
	if m := modoDeFuente(t, bases.drive, drv, "acme", u.ID); m != "legacy" {
		t.Fatalf("con Drive de vuelta, la fuente no se soltó: %s", m)
	}
}
