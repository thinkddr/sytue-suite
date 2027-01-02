// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// Un mensaje a varios dominios son varias filas, y su rebote es UN aviso (D22),
// reservado en la misma transacción que cierra la fila (migración 0051):
//   - la fila que rebota mientras una hermana se está entregando espera, en
//     'deferred' con su causa en bounce_pending, sin contar el intento, y vuelve a
//     la cola en la espera que se le diga;
//   - la hermana que rebota después por lo mismo se la lleva en su aviso, y las dos
//     quedan cerradas con su intento contado; la que vuelve a la cola ya cerrada lo
//     sabe (ReboteYaAvisado);
//   - no se lleva a la de otro mensaje, ni a la que rebotó por otra cosa, ni a la
//     aplazada, que sigue intentándose;
//   - y otra organización no cierra nada.
func TestElReboteEsUnAvisoPorMensaje(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rebote-agrupado"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "rebote@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	mensaje := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	otroMensaje := seedMessage(ctx, t, st, acc, enviados, "Otra cosa", acc.Address, nil)
	bg := context.Background()

	encolar := func(msg uuid.UUID, destino string) domain.OutboundMessage {
		t.Helper()
		fila := &domain.OutboundMessage{AccountID: acc.ID, MessageID: msg, From: acc.Address, Recipients: []string{destino}, BlobKey: "a.eml", Subject: "Acta"}
		if err := st.Enqueue(ctx, fila); err != nil {
			t.Fatal(err)
		}
		fila.Tenant = tenant
		return *fila
	}
	ponerEn := func(estado string, filas ...domain.OutboundMessage) {
		t.Helper()
		ids := make([]uuid.UUID, 0, len(filas))
		for _, f := range filas {
			ids = append(ids, f.ID)
		}
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `UPDATE outbound SET state = $3 WHERE tenant = $1 AND id = ANY($2)`, tenant, ids, estado)
			return e
		}); err != nil {
			t.Fatal(err)
		}
	}
	type estado struct {
		state, pendiente, lastError, asunto string
		intentos                            int
		reintento                           time.Time
	}
	leer := func(id uuid.UUID) (e estado) {
		t.Helper()
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT state, bounce_pending, last_error, subject, attempts, next_retry_at
				FROM outbound WHERE tenant = $1 AND id = $2`, tenant, id).
				Scan(&e.state, &e.pendiente, &e.lastError, &e.asunto, &e.intentos, &e.reintento)
		}); err != nil {
			t.Fatal(err)
		}
		return e
	}

	a := encolar(mensaje.ID, "bea@example.test")
	b := encolar(mensaje.ID, "eva@otro.example.test")
	c := encolar(mensaje.ID, "fil@tercero.example.test")
	d := encolar(mensaje.ID, "gus@cuarto.example.test")
	ajena := encolar(otroMensaje.ID, "hal@example.test")
	// Se están entregando las cuatro del mensaje; la de otro mensaje también.
	ponerEn("sending", a, b, c, d, ajena)
	// d se aplaza: sigue intentándose y no se espera.
	if err := st.MarkDeferred(bg, d.ID, nil, "SMTP error 451: greylisted", time.Now().Add(time.Hour), true); err != nil {
		t.Fatal(err)
	}

	otraOrg := a
	otraOrg.Tenant = "otra-organizacion"
	if _, err := st.Rebotar(bg, otraOrg, nil, "SMTP error 550: no", "rechazo", time.Minute); err == nil {
		t.Fatal("otra organización rebota una fila que no es suya")
	}

	// a rebota con b y c entregándose: espera.
	antes := time.Now()
	ra, err := st.Rebotar(bg, a, nil, "SMTP error 550: no such user here", "rechazo", time.Minute)
	if err != nil || ra.Resultado != store.ReboteEspera {
		t.Fatalf("con hermanas entregándose, la fila no espera: %+v, %v", ra, err)
	}
	if e := leer(a.ID); e.state != "deferred" || e.pendiente != "rechazo" || e.lastError != "SMTP error 550: no such user here" ||
		e.intentos != 0 || e.asunto != "Acta" || e.reintento.Before(antes.Add(50*time.Second)) {
		t.Fatalf("la fila que espera queda %+v; quiero deferred, rechazo, su motivo, 0 intentos, su asunto y un minuto", e)
	}
	// c rebota por otra cosa con b entregándose: espera también.
	if rc, err := st.Rebotar(bg, c, nil, "todos los MX fallaron: dial tcp: no such host", "plazo", time.Minute); err != nil || rc.Resultado != store.ReboteEspera {
		t.Fatalf("la segunda no espera: %+v, %v", rc, err)
	}
	// b rebota la última: se lleva a a (misma causa), no a c (otra), ni a d
	// (aplazada), ni a la de otro mensaje.
	rb, err := st.Rebotar(bg, b, []string{"eva@otro.example.test"}, "SMTP error 550: mailbox unavailable", "rechazo", time.Minute)
	if err != nil || rb.Resultado != store.ReboteAvisa {
		t.Fatalf("la última de la tanda no avisa: %+v, %v", rb, err)
	}
	if len(rb.Hermanas) != 1 || rb.Hermanas[0].ID != a.ID || rb.Hermanas[0].Recipients[0] != "bea@example.test" ||
		rb.Hermanas[0].LastError != "SMTP error 550: no such user here" || rb.Hermanas[0].Attempts != 1 || rb.Hermanas[0].UpdatedAt.IsZero() {
		t.Fatalf("el aviso no se lleva a la hermana que esperaba por lo mismo con lo que cuenta de ella: %+v", rb.Hermanas)
	}
	for _, id := range []uuid.UUID{a.ID, b.ID} {
		if e := leer(id); e.state != "bounced" || e.pendiente != "" || e.intentos != 1 || e.asunto != "" {
			t.Fatalf("la fila %s queda %+v; quiero bounced, sin espera, 1 intento y sin asunto", id, e)
		}
	}
	if e := leer(c.ID); e.state != "deferred" || e.pendiente != "plazo" {
		t.Fatalf("la que esperaba por otra cosa queda %+v; quiero que siga esperando", e)
	}
	if e := leer(d.ID); e.state != "deferred" || e.pendiente != "" {
		t.Fatalf("la aplazada queda %+v; quiero que siga intentándose", e)
	}
	if e := leer(ajena.ID); e.state != "sending" {
		t.Fatalf("la de otro mensaje queda %+v", e)
	}

	// a vuelve a la cola (la reclamó otro worker antes de que b se la llevara): ya
	// está cerrada, y no avisa.
	if r, err := st.Rebotar(bg, a, nil, "SMTP error 550: no such user here", "rechazo", time.Minute); err != nil || r.Resultado != store.ReboteYaAvisado {
		t.Fatalf("la fila que ya se llevó una hermana vuelve a avisar: %+v, %v", r, err)
	}

	// c vuelve a la cola y la reclama ClaimDue, con su causa: ya no hay nadie
	// entregándose del mensaje, y rebota sola.
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE outbound SET next_retry_at = now() - interval '1 second' WHERE tenant = $1 AND id = $2`, tenant, c.ID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	reclamadas, err := st.ClaimDue(bg, 10)
	if err != nil {
		t.Fatal(err)
	}
	var vuelta *domain.OutboundMessage
	for i := range reclamadas {
		if reclamadas[i].ID == c.ID {
			vuelta = &reclamadas[i]
		}
	}
	if vuelta == nil || vuelta.BouncePending != "plazo" || vuelta.LastError != "todos los MX fallaron: dial tcp: no such host" {
		t.Fatalf("la que esperaba no vuelve a la cola con su causa y su motivo: %+v", vuelta)
	}
	if r, err := st.Rebotar(bg, *vuelta, nil, vuelta.LastError, vuelta.BouncePending, time.Minute); err != nil || r.Resultado != store.ReboteAvisa || len(r.Hermanas) != 0 {
		t.Fatalf("sin nadie entregándose, la que esperaba no rebota sola: %+v, %v", r, err)
	}
	if e := leer(c.ID); e.state != "bounced" || e.pendiente != "" || e.intentos != 1 {
		t.Fatalf("la que esperaba queda %+v; quiero bounced con 1 intento", e)
	}

	// Sin causa no se cierra nada: se llevaría a las que no esperan.
	if _, err := st.Rebotar(bg, d, nil, "x", "", time.Minute); err == nil {
		t.Fatal("se rebota una fila sin causa")
	}
	if e := leer(d.ID); e.state != "deferred" || e.pendiente != "" {
		t.Fatalf("el rebote sin causa ha tocado la fila: %+v", e)
	}
}

// Una hermana aplazada cuyo reintento ya ha llegado, o llega antes de que acabe la
// espera, cuenta como en marcha: ClaimDue la reclamará antes que a la fila que
// rebota, y puede rebotar en la misma tanda. Es el caso del plazo agotado, en que
// el último reintento de todas las filas de un mensaje cae en el mismo instante.
// Una aplazada más allá de la espera no se espera.
func TestElReboteEsperaALaAplazadaQueVaAReintentarseYa(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rebote-aplazada-vencida"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "vencida@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	mensaje := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	bg := context.Background()

	filas := make([]domain.OutboundMessage, 0, 2)
	for _, destino := range []string{"bea@example.test", "eva@otro.example.test"} {
		f := &domain.OutboundMessage{AccountID: acc.ID, MessageID: mensaje.ID, From: acc.Address, Recipients: []string{destino}, BlobKey: "p.eml", Subject: "Acta"}
		if err := st.Enqueue(ctx, f); err != nil {
			t.Fatal(err)
		}
		f.Tenant = tenant
		filas = append(filas, *f)
	}
	rebota := filas[0]
	// La otra fila del mensaje, en 'deferred' con su reintento en `cuando`.
	reintentoDeLaAplazada := func(cuando string) {
		t.Helper()
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `UPDATE outbound SET state = CASE WHEN id = $2 THEN 'sending' ELSE 'deferred' END,
				bounce_pending = '', next_retry_at = now() + $3::interval WHERE tenant = $1`, tenant, rebota.ID, cuando)
			return e
		}); err != nil {
			t.Fatal(err)
		}
	}

	for _, cuando := range []string{"-1 second", "30 seconds"} {
		reintentoDeLaAplazada(cuando)
		if r, err := st.Rebotar(bg, rebota, nil, "todos los MX fallaron: dial tcp: i/o timeout", "plazo", time.Minute); err != nil || r.Resultado != store.ReboteEspera {
			t.Fatalf("con la hermana aplazada hasta %s, la fila no espera: %+v, %v", cuando, r, err)
		}
	}
	reintentoDeLaAplazada("1 hour")
	if r, err := st.Rebotar(bg, rebota, nil, "todos los MX fallaron: dial tcp: i/o timeout", "plazo", time.Minute); err != nil || r.Resultado != store.ReboteAvisa {
		t.Fatalf("con la hermana aplazada una hora, la fila espera: %+v, %v", r, err)
	}
}

// La fila que ya rebotó y espera para avisar está en 'deferred', como las
// aplazadas, pero no se va a volver a intentar: el aviso de retraso de una hermana
// no la nombra, porque diría que se sigue intentando. Y MarkBounced, el cierre sin
// agrupar (antes de la bóveda), la deja sin espera: quien cierra así avisa por ella.
func TestElAvisoPendienteNoEntraEnElDeRetraso(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rebote-y-retraso"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "retraso@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	mensaje := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	bg := context.Background()

	filas := make([]domain.OutboundMessage, 0, 2)
	for _, destino := range []string{"bea@example.test", "eva@otro.example.test"} {
		f := &domain.OutboundMessage{AccountID: acc.ID, MessageID: mensaje.ID, From: acc.Address, Recipients: []string{destino}, BlobKey: "r.eml", Subject: "Acta"}
		if err := st.Enqueue(ctx, f); err != nil {
			t.Fatal(err)
		}
		f.Tenant = tenant
		filas = append(filas, *f)
	}
	rebota, seAplaza := filas[0], filas[1]
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE outbound SET state = 'sending' WHERE tenant = $1`, tenant)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if r, err := st.Rebotar(bg, rebota, nil, "SMTP error 550: no such user here", "rechazo", time.Minute); err != nil || r.Resultado != store.ReboteEspera {
		t.Fatalf("con la hermana entregándose, la fila no espera: %+v, %v", r, err)
	}
	if err := st.MarkDeferred(bg, seAplaza.ID, nil, "SMTP error 451: greylisted", time.Now().Add(time.Hour), true); err != nil {
		t.Fatal(err)
	}
	r, mia, err := st.ReservarAvisoDeRetraso(bg, seAplaza)
	if err != nil || !mia {
		t.Fatalf("la aplazada no reserva su aviso de retraso: %v, %v", mia, err)
	}
	if len(r.Hermanas) != 0 || len(r.Filas) != 1 || r.Filas[0] != seAplaza.ID {
		t.Fatalf("el aviso de retraso nombra a la fila que ya rebotó: %+v", r)
	}

	if err := st.MarkBounced(bg, rebota.ID, nil, "SMTP error 550: no such user here"); err != nil {
		t.Fatal(err)
	}
	var state, pendiente string
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT state, bounce_pending FROM outbound WHERE tenant = $1 AND id = $2`, tenant, rebota.ID).
			Scan(&state, &pendiente)
	}); err != nil {
		t.Fatal(err)
	}
	if state != "bounced" || pendiente != "" {
		t.Fatalf("MarkBounced deja la fila en %q con el aviso pendiente %q", state, pendiente)
	}
}

// El cierre antes de la bóveda (RebotarReclamada) solo cierra lo que sigue en
// 'sending'. La carrera que lo pide: la bóveda reclama una fila que esperaba para
// avisar, ClaimDue reclama a la vez una hermana, la hermana rebota y se la lleva en
// su aviso (Rebotar). Si después la bóveda la volviera a cerrar, contaría el
// intento dos veces y avisaría otra vez de la misma dirección.
func TestRebotarReclamadaNoCierraLoQueYaCerroUnaHermana(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rebote-boveda"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "boveda@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	mensaje := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	bg := context.Background()

	filas := make([]domain.OutboundMessage, 0, 3)
	for _, destino := range []string{"bea@example.test", "eva@otro.example.test", "fil@tercero.example.test"} {
		f := &domain.OutboundMessage{AccountID: acc.ID, MessageID: mensaje.ID, From: acc.Address, Recipients: []string{destino}, BlobKey: "b.eml", Subject: "Acta"}
		if err := st.Enqueue(ctx, f); err != nil {
			t.Fatal(err)
		}
		f.Tenant = tenant
		filas = append(filas, *f)
	}
	espera, hermana, otra := filas[0], filas[1], filas[2]
	// espera rebotó y espera su aviso; la bóveda la ha reclamado ('sending'). La
	// hermana la ha reclamado ClaimDue a la vez. otra la ha reclamado la bóveda.
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE outbound SET state = 'sending',
			bounce_pending = CASE WHEN id = $2 THEN 'rechazo' ELSE '' END,
			last_error = CASE WHEN id = $2 THEN 'SMTP error 550: no such user here' ELSE '' END
			WHERE tenant = $1`, tenant, espera.ID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	r, err := st.Rebotar(bg, hermana, nil, "SMTP error 550: mailbox unavailable", "rechazo", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// otra sigue en 'sending' sin aviso pendiente: la hermana espera por ella.
	if r.Resultado != store.ReboteEspera {
		t.Fatalf("con otra fila del mensaje en 'sending', la hermana no espera: %+v", r)
	}
	// La bóveda cierra otra, y la hermana, al volver, se lleva a espera.
	if cerrada, err := st.RebotarReclamada(bg, tenant, otra.ID, "se cerró al pasar tu correo a la bóveda"); err != nil || !cerrada {
		t.Fatalf("la bóveda no cierra una fila que tiene reclamada: %v, %v", cerrada, err)
	}
	if r, err = st.Rebotar(bg, hermana, nil, "SMTP error 550: mailbox unavailable", "rechazo", time.Minute); err != nil || r.Resultado != store.ReboteAvisa ||
		len(r.Hermanas) != 1 || r.Hermanas[0].ID != espera.ID {
		t.Fatalf("la hermana no se lleva a la que esperaba: %+v, %v", r, err)
	}

	cerrada, err := st.RebotarReclamada(bg, tenant, espera.ID, "se cerró al pasar tu correo a la bóveda")
	if err != nil || cerrada {
		t.Fatalf("la bóveda vuelve a cerrar una fila que ya cerró una hermana: %v, %v", cerrada, err)
	}
	var state, lastError string
	var intentos int
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT state, last_error, attempts FROM outbound WHERE tenant = $1 AND id = $2`, tenant, espera.ID).
			Scan(&state, &lastError, &intentos)
	}); err != nil {
		t.Fatal(err)
	}
	if state != "bounced" || intentos != 1 || lastError != "SMTP error 550: no such user here" {
		t.Fatalf("la fila queda %s, %d intentos, %q; quiero bounced, 1 intento y su motivo", state, intentos, lastError)
	}
}

// Sin copia en Enviados (MessageID nulo) no se sabe de qué mensaje es una fila, y
// rebota sola, como siempre, aunque otra de la cuenta se esté entregando.
func TestElReboteSinCopiaVaSolo(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rebote-sin-copia"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "sincopia@sytue.eu")
	filas := make([]domain.OutboundMessage, 0, 2)
	for _, destino := range []string{"bea@example.test", "eva@otro.example.test"} {
		f := &domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{destino}, BlobKey: "v.eml"}
		if err := st.Enqueue(ctx, f); err != nil {
			t.Fatal(err)
		}
		f.Tenant = tenant
		filas = append(filas, *f)
	}
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE outbound SET state = 'sending' WHERE tenant = $1`, tenant)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	r, err := st.Rebotar(context.Background(), filas[0], nil, "SMTP error 550: no", "rechazo", time.Minute)
	if err != nil || r.Resultado != store.ReboteAvisa || len(r.Hermanas) != 0 {
		t.Fatalf("la fila sin copia no rebota sola: %+v, %v", r, err)
	}
}
