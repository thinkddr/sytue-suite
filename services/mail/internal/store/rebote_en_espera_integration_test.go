// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// filaDelMensaje encola una fila del mensaje `msg` para `destinos`, con el .eml de
// su copia en Enviados, como hace Submit, y la devuelve como la ve el worker.
func filaDelMensaje(ctx context.Context, t *testing.T, st *store.Store, tenant string, acc domain.Account, msg domain.Message, destinos ...string) domain.OutboundMessage {
	t.Helper()
	f := &domain.OutboundMessage{AccountID: acc.ID, MessageID: msg.ID, From: acc.Address, Recipients: destinos, BlobKey: msg.BlobKey, Subject: msg.Subject}
	if err := st.Enqueue(ctx, f); err != nil {
		t.Fatal(err)
	}
	f.Tenant = tenant
	return *f
}

// filaEnLaCola es lo que interesa de una fila de `outbound` para estas pruebas.
type filaEnLaCola struct {
	id                             uuid.UUID
	state, pendiente, motivo       string
	asunto, eml                    string
	destinos                       []string
	intentos                       int
	reintento, creada              time.Time
	retrasoAvisado                 bool
	adelantoSobreAhora             time.Duration
	reclamablePorLaVersionAnterior bool
}

// filasDe lee las filas del mensaje `msg`, en orden de destino. El adelanto es
// next_retry_at − now() con el reloj de la base, y «reclamable como antes de la
// 0051» es la condición de ClaimDue de la v4.0.32, que no sabe de bounce_pending.
func filasDe(ctx context.Context, t *testing.T, h *pgtest.Harness, tenant string, msg uuid.UUID) []filaEnLaCola {
	t.Helper()
	var out []filaEnLaCola
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, state, bounce_pending, last_error, subject, blob_key, recipients, attempts,
			       next_retry_at, created_at, delay_notified_at IS NOT NULL,
			       extract(epoch FROM next_retry_at - now())::float8,
			       state IN ('queued','deferred') AND hold = '' AND next_retry_at <= now()
			FROM outbound WHERE tenant = $1 AND message_id = $2
			ORDER BY recipients[1]`, tenant, msg)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var f filaEnLaCola
			var segundos float64
			if err := rows.Scan(&f.id, &f.state, &f.pendiente, &f.motivo, &f.asunto, &f.eml, &f.destinos, &f.intentos,
				&f.reintento, &f.creada, &f.retrasoAvisado, &segundos, &f.reclamablePorLaVersionAnterior); err != nil {
				return err
			}
			f.adelantoSobreAhora = time.Duration(segundos * float64(time.Second))
			out = append(out, f)
		}
		return rows.Err()
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func filaPorID(t *testing.T, filas []filaEnLaCola, id uuid.UUID) filaEnLaCola {
	t.Helper()
	for _, f := range filas {
		if f.id == id {
			return f
		}
	}
	t.Fatalf("la fila %s no está entre las del mensaje: %+v", id, filas)
	return filaEnLaCola{}
}

func ponerEnEstado(ctx context.Context, t *testing.T, h *pgtest.Harness, tenant, estado string, ids ...uuid.UUID) {
	t.Helper()
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE outbound SET state = $3 WHERE tenant = $1 AND id = ANY($2)`, tenant, ids, estado)
		return e
	}); err != nil {
		t.Fatal(err)
	}
}

// EL RECHAZO PARCIAL SE JUNTA CON EL AVISO DE LAS HERMANAS (D22). El destino de una
// fila acepta a unas direcciones y rechaza (5xx) a otras; la fila sigue con los
// aplazados, o se cierra como entregada, pero el aviso de los rechazados es como el
// de una fila que rebota entera:
//   - con una hermana del mensaje entregándose, espera en una fila nueva solo para
//     los rechazados, ya rebotada, con el .eml, el asunto y el created_at de la
//     original, que no toca;
//   - la hermana que rebota después se la lleva en su aviso, y quedan cerradas;
//   - sin nadie en marcha, el aviso es de quien rechaza, y nombra a las hermanas
//     que esperaban por lo mismo, sin dejar fila nueva; no las cierra hasta que el
//     aviso está escrito (CerrarHermanasAvisadas), que solo cierra las que siguen
//     esperando por esa causa y cuenta su intento una vez;
//   - otra organización no apunta nada, y sin causa o sin rechazados tampoco.
func TestElRechazoParcialEsperaYSeJuntaConLasHermanas(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rechazo-parcial"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "parcial@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	acta := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	bg := context.Background()

	parcial := filaDelMensaje(ctx, t, st, tenant, acc, acta, "bea@example.test", "dave@example.test")
	hermana := filaDelMensaje(ctx, t, st, tenant, acc, acta, "eva@otro.example.test")
	ponerEnEstado(ctx, t, h, tenant, "sending", parcial.ID, hermana.ID)

	otraOrg := parcial
	otraOrg.Tenant = "otra-organizacion"
	if _, err := st.RebotarParte(bg, otraOrg, []string{"dave@example.test"}, "SMTP error 550: no", "rechazo", time.Minute); err == nil {
		t.Fatal("otra organización apunta el rechazo de una fila que no es suya")
	}
	if _, err := st.RebotarParte(bg, parcial, []string{"dave@example.test"}, "SMTP error 550: no", "", time.Minute); err == nil {
		t.Fatal("se apunta un rechazo parcial sin causa")
	}
	if _, err := st.RebotarParte(bg, parcial, nil, "SMTP error 550: no", "rechazo", time.Minute); err == nil {
		t.Fatal("se apunta un rechazo parcial sin rechazados")
	}
	if n := len(filasDe(ctx, t, h, tenant, acta.ID)); n != 2 {
		t.Fatalf("los intentos que no valen dejan %d filas en el mensaje; quiero 2", n)
	}

	// Dave rechazado, Bea aceptada, y la hermana entregándose: el aviso espera.
	r, err := st.RebotarParte(bg, parcial, []string{"dave@example.test"}, "dave@example.test: SMTP error 550: 5.1.1 No such user", "rechazo", time.Minute)
	if err != nil || r.Resultado != store.ReboteEspera || len(r.Hermanas) != 0 {
		t.Fatalf("con la hermana entregándose, el rechazo parcial no espera: %+v, %v", r, err)
	}
	filas := filasDe(ctx, t, h, tenant, acta.ID)
	if len(filas) != 3 {
		t.Fatalf("el mensaje tiene %d filas; quiero la original, la hermana y la del aviso: %+v", len(filas), filas)
	}
	if f := filaPorID(t, filas, parcial.ID); f.state != "sending" || !slices.Equal(f.destinos, []string{"bea@example.test", "dave@example.test"}) || f.pendiente != "" {
		t.Fatalf("apuntar el rechazo ha tocado la fila original: %+v", f)
	}
	var espera filaEnLaCola
	for _, f := range filas {
		if f.id != parcial.ID && f.id != hermana.ID {
			espera = f
		}
	}
	if espera.state != "deferred" || espera.pendiente != "rechazo" || !slices.Equal(espera.destinos, []string{"dave@example.test"}) ||
		espera.motivo != "dave@example.test: SMTP error 550: 5.1.1 No such user" || espera.asunto != "Acta" ||
		espera.eml != acta.BlobKey || espera.intentos != 0 || !espera.creada.Equal(parcial.CreatedAt) || !espera.retrasoAvisado {
		t.Fatalf("la fila del aviso queda %+v; quiero deferred, rechazo, solo dave, su motivo, el asunto, el .eml, 0 intentos, el created_at de la original y el retraso ya avisado", espera)
	}
	if espera.adelantoSobreAhora < time.Hour || espera.reclamablePorLaVersionAnterior {
		t.Fatalf("la fila del aviso vuelve en %s (reclamable por la versión anterior: %v); quiero más de una hora", espera.adelantoSobreAhora, espera.reclamablePorLaVersionAnterior)
	}

	// La original se cierra como entregada (Bea lo tiene) y la hermana rebota: se
	// lleva el aviso de Dave.
	if err := st.MarkSent(bg, parcial.ID); err != nil {
		t.Fatal(err)
	}
	rh, err := st.Rebotar(bg, hermana, nil, "SMTP error 550: mailbox unavailable", "rechazo", time.Minute)
	if err != nil || rh.Resultado != store.ReboteAvisa || len(rh.Hermanas) != 1 || rh.Hermanas[0].ID != espera.id ||
		!slices.Equal(rh.Hermanas[0].Recipients, []string{"dave@example.test"}) || rh.Hermanas[0].Attempts != 1 {
		t.Fatalf("la hermana que rebota no se lleva el aviso del rechazo parcial: %+v, %v", rh, err)
	}
	filas = filasDe(ctx, t, h, tenant, acta.ID)
	if f := filaPorID(t, filas, espera.id); f.state != "bounced" || f.pendiente != "" || f.intentos != 1 || f.asunto != "" {
		t.Fatalf("la fila del aviso queda %+v; quiero bounced, sin espera, 1 intento y sin asunto", f)
	}
	if f := filaPorID(t, filas, parcial.ID); f.state != "sent" {
		t.Fatalf("la original queda %s; quiero sent", f.state)
	}

	// Otro mensaje: una fila rebotó entera y espera; la otra rechaza a parte de los
	// suyos sin nadie más en marcha, y la nombra en su aviso sin dejar fila nueva.
	// Hasta que el aviso está escrito, la que esperaba sigue esperando.
	informe := seedMessage(ctx, t, st, acc, enviados, "Informe", acc.Address, nil)
	quieta := filaDelMensaje(ctx, t, st, tenant, acc, informe, "fil@tercero.example.test")
	rechaza := filaDelMensaje(ctx, t, st, tenant, acc, informe, "gus@cuarto.example.test", "hal@cuarto.example.test")
	ponerEnEstado(ctx, t, h, tenant, "sending", quieta.ID, rechaza.ID)
	if r, err := st.Rebotar(bg, quieta, nil, "SMTP error 550: no such user here", "rechazo", time.Minute); err != nil || r.Resultado != store.ReboteEspera {
		t.Fatalf("con la otra entregándose, la que rebota no espera: %+v, %v", r, err)
	}
	r, err = st.RebotarParte(bg, rechaza, []string{"hal@cuarto.example.test"}, "hal@cuarto.example.test: SMTP error 550: 5.1.1 No such user", "rechazo", time.Minute)
	if err != nil || r.Resultado != store.ReboteAvisa || len(r.Hermanas) != 1 || r.Hermanas[0].ID != quieta.ID {
		t.Fatalf("sin nadie en marcha, el rechazo parcial no avisa ya con la que esperaba: %+v, %v", r, err)
	}
	filas = filasDe(ctx, t, h, tenant, informe.ID)
	if len(filas) != 2 {
		t.Fatalf("el rechazo parcial que avisa ya deja %d filas en el mensaje; quiero 2: %+v", len(filas), filas)
	}
	if f := filaPorID(t, filas, quieta.ID); f.state != "deferred" || f.pendiente != "rechazo" || f.intentos != 0 {
		t.Fatalf("antes del aviso, la que esperaba queda %+v; quiero que siga esperando, sin intento contado", f)
	}
	if f := filaPorID(t, filas, rechaza.ID); f.state != "sending" || len(f.destinos) != 2 {
		t.Fatalf("el rechazo parcial ha cerrado la fila que lo apunta: %+v", f)
	}

	// Escrito el aviso, se cierra; otra organización o por otra causa no cierra nada,
	// y cerrarla dos veces no cuenta su intento dos veces.
	if err := st.CerrarHermanasAvisadas(bg, "otra-organizacion", []uuid.UUID{quieta.ID}, "rechazo"); err != nil {
		t.Fatal(err)
	}
	if err := st.CerrarHermanasAvisadas(bg, tenant, []uuid.UUID{quieta.ID}, "plazo"); err != nil {
		t.Fatal(err)
	}
	if f := filaPorID(t, filasDe(ctx, t, h, tenant, informe.ID), quieta.ID); f.state != "deferred" {
		t.Fatalf("otra organización u otra causa cierran la que esperaba: %+v", f)
	}
	if err := st.CerrarHermanasAvisadas(bg, tenant, []uuid.UUID{quieta.ID}, ""); err == nil {
		t.Fatal("se cierran hermanas sin causa")
	}
	for range 2 {
		if err := st.CerrarHermanasAvisadas(bg, tenant, []uuid.UUID{quieta.ID}, "rechazo"); err != nil {
			t.Fatal(err)
		}
	}
	if f := filaPorID(t, filasDe(ctx, t, h, tenant, informe.ID), quieta.ID); f.state != "bounced" || f.pendiente != "" || f.intentos != 1 || f.asunto != "" {
		t.Fatalf("tras el aviso, la que esperaba queda %+v; quiero bounced, sin espera, 1 intento y sin asunto", f)
	}
}

// UNA FILA QUE ESPERA SU AVISO NO LA RECLAMA LA VERSIÓN ANTERIOR (despliegue
// escalonado). Durante un RollingUpdate de Mail conviven réplicas de esta versión
// con réplicas de la v4.0.32, cuya cola reclama todo lo 'queued' o 'deferred' que
// haya vencido: una fila que rebotó y espera le parecía un aplazamiento cualquiera
// y la volvía a entregar a quien ya la había rechazado. Ahora espera con una hora
// de margen sobre su espera de verdad, que la condición de antes no ve vencida, y
// el ClaimDue de esta versión la reclama a su hora, por delante de lo que venció
// después que ella.
func TestLaFilaQueEsperaSuAvisoNoLaReclamaLaVersionAnterior(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rebote-despliegue"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "despliegue@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	acta := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	otro := seedMessage(ctx, t, st, acc, enviados, "Otra cosa", acc.Address, nil)
	bg := context.Background()

	rebota := filaDelMensaje(ctx, t, st, tenant, acc, acta, "bea@example.test")
	hermana := filaDelMensaje(ctx, t, st, tenant, acc, acta, "eva@otro.example.test")
	ponerEnEstado(ctx, t, h, tenant, "sending", rebota.ID, hermana.ID)
	if r, err := st.Rebotar(bg, rebota, nil, "SMTP error 550: no such user here", "rechazo", time.Minute); err != nil || r.Resultado != store.ReboteEspera {
		t.Fatalf("con la hermana entregándose, la fila no espera: %+v, %v", r, err)
	}
	f := filaPorID(t, filasDe(ctx, t, h, tenant, acta.ID), rebota.ID)
	if f.state != "deferred" || f.pendiente != "rechazo" || !f.retrasoAvisado {
		t.Fatalf("la fila que espera queda %+v; quiero deferred, rechazo y el retraso ya avisado", f)
	}
	if f.adelantoSobreAhora < time.Hour+50*time.Second || f.adelantoSobreAhora > time.Hour+time.Minute {
		t.Fatalf("la fila que espera vuelve en %s; quiero su minuto más la hora de margen", f.adelantoSobreAhora)
	}
	if f.reclamablePorLaVersionAnterior {
		t.Fatal("la versión anterior reclamaría la fila que espera su aviso")
	}
	// Ni esta la reclama antes de su minuto.
	if reclamadas, err := st.ClaimDue(bg, 10); err != nil || len(reclamadas) != 0 {
		t.Fatalf("antes de su espera se reclama algo: %+v, %v", reclamadas, err)
	}

	// Pasa su minuto (queda menos que el margen) y hay además una fila de otro
	// mensaje que venció después que ella: con sitio para una, sale la que espera,
	// con su causa, y la versión anterior seguiría sin verla.
	ajena := filaDelMensaje(ctx, t, st, tenant, acc, otro, "fil@tercero.example.test")
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, `UPDATE outbound SET next_retry_at = now() + interval '1 hour' - interval '10 seconds' WHERE tenant = $1 AND id = $2`, tenant, rebota.ID); e != nil {
			return e
		}
		_, e := tx.Exec(ctx, `UPDATE outbound SET next_retry_at = now() - interval '1 second' WHERE tenant = $1 AND id = $2`, tenant, ajena.ID)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if f := filaPorID(t, filasDe(ctx, t, h, tenant, acta.ID), rebota.ID); f.reclamablePorLaVersionAnterior {
		t.Fatal("pasada su espera, la versión anterior ya reclamaría la fila")
	}
	reclamadas, err := st.ClaimDue(bg, 1)
	if err != nil || len(reclamadas) != 1 || reclamadas[0].ID != rebota.ID || reclamadas[0].BouncePending != "rechazo" ||
		reclamadas[0].LastError != "SMTP error 550: no such user here" || reclamadas[0].State != domain.OutSending {
		t.Fatalf("pasada su espera, la fila no vuelve la primera con su causa: %+v, %v", reclamadas, err)
	}
	if reclamadas, err = st.ClaimDue(bg, 10); err != nil || len(reclamadas) != 1 || reclamadas[0].ID != ajena.ID {
		t.Fatalf("la vencida de otro mensaje no sale después: %+v, %v", reclamadas, err)
	}
}

// LA BAJADA DE LA 0051 SIGUE NEGÁNDOSE CON UNA FILA QUE ESPERA SU AVISO. El margen
// (Mail 0053 y store.margenDelRebote) no cambia lo que la 0051 protege: sin
// bounce_pending la versión anterior la volvería a entregar y su aviso no saldría.
// Se baja primero hasta la 0051 (bajarHasta), no con un Steps(-1) a secas, que
// deshace la última y deja de probar esta en cuanto llega otra.
func TestLaBajadaDeLa0051SeNiegaConUnaFilaQueEsperaSuAviso(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-rebote-bajada"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "bajada@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	acta := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	rebota := filaDelMensaje(ctx, t, st, tenant, acc, acta, "bea@example.test")
	hermana := filaDelMensaje(ctx, t, st, tenant, acc, acta, "eva@otro.example.test")
	ponerEnEstado(ctx, t, h, tenant, "sending", rebota.ID, hermana.ID)
	if r, err := st.Rebotar(context.Background(), rebota, nil, "SMTP error 550: no such user here", "rechazo", time.Minute); err != nil || r.Resultado != store.ReboteEspera {
		t.Fatalf("con la hermana entregándose, la fila no espera: %+v, %v", r, err)
	}

	migrador := bajarHasta(t, h, 51)
	err := migrador.Steps(-1)
	if err == nil || !strings.Contains(err.Error(), "outbound tiene 1 fila(s) rebotada(s) con el aviso pendiente") {
		t.Fatalf("la bajada de la 0051 debía negarse con la fila que espera: %v", err)
	}
}

// CONGELAR NO DEJA ATRÁS UN AVISO PENDIENTE. La carrera: el cierre antes de la
// bóveda (ReclamarPendientesAntesDeLaBoveda) mira si hay algo en vuelo y reclama lo
// pendiente mientras ClaimDue tiene reclamada, sin confirmar, otra fila del mismo
// mensaje; no la ve en vuelo y se la salta (SKIP LOCKED). Esa fila rebota con su
// hermana reclamada por la bóveda, así que espera; la bóveda cierra la hermana y
// avisa de ella. Si la captura congelaba entonces, la fila se quedaba en 'deferred'
// con su aviso pendiente para siempre: la cola no toca una cuenta congelada y la
// bóveda ya no la reintenta. Ahora la captura contesta ErrPrivateStorageBusy, la
// cuenta sigue en legacy, y el siguiente cierre la reclama con su causa.
func TestCongelarNoDejaAtrasUnAvisoPendiente(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	const tenant = "mail-rebote-congelar"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "congelar@sytue.eu")
	enviados := buzonDe(ctx, t, st, acc, domain.RoleSent)
	acta := seedMessage(ctx, t, st, acc, enviados, "Acta", acc.Address, nil)
	bg := context.Background()
	laBoveda := filaDelMensaje(ctx, t, st, tenant, acc, acta, "bea@example.test")
	laCola := filaDelMensaje(ctx, t, st, tenant, acc, acta, "eva@otro.example.test")
	fuente := mailSourceReader([]byte(strings.Repeat("x", 100)))
	plazo, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()

	// ClaimDue tiene reclamada laCola, sin confirmar.
	_, soltar, fin := retenerEnTx(ctx, t, admin, func(tx pgx.Tx) (int32, error) {
		var pid int32
		err := tx.QueryRow(ctx, `UPDATE outbound SET state = 'sending', updated_at = now()
			WHERE tenant = $1 AND id = $2 RETURNING pg_backend_pid()`, tenant, laCola.ID).Scan(&pid)
		return pid, err
	}, nil)
	defer soltar()
	reclamadas, err := st.ReclamarPendientesAntesDeLaBoveda(plazo, acc.Subject)
	if err != nil || len(reclamadas) != 1 || reclamadas[0].ID != laBoveda.ID {
		t.Fatalf("el cierre antes de la bóveda no reclama solo la que no está bloqueada: %+v, %v", reclamadas, err)
	}
	soltar()
	if err := <-fin; err != nil {
		t.Fatal(err)
	}
	laCola.State = domain.OutSending

	// laCola rebota con laBoveda reclamada sin aviso pendiente: espera.
	if r, err := st.Rebotar(bg, laCola, nil, "SMTP error 550: no such user here", "rechazo", time.Minute); err != nil || r.Resultado != store.ReboteEspera {
		t.Fatalf("con la hermana reclamada por la bóveda, la fila no espera: %+v, %v", r, err)
	}
	if cerrada, err := st.RebotarReclamada(bg, tenant, laBoveda.ID, "se cerró al pasar tu correo a la bóveda"); err != nil || !cerrada {
		t.Fatalf("la bóveda no cierra la que tiene reclamada: %v, %v", cerrada, err)
	}

	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, uuid.New(), fuente); !errors.Is(err, store.ErrPrivateStorageBusy) {
		t.Fatalf("la captura congela con un aviso de rebote pendiente: %v", err)
	}
	if estado, err := st.PrivateStorageState(ctx, acc.Subject); err != nil || estado.Mode != "legacy" {
		t.Fatalf("la captura ocupada deja la cuenta en %+v, %v; quiero legacy", estado, err)
	}

	// El siguiente cierre la reclama con su causa; cerrada, la captura congela.
	reclamadas, err = st.ReclamarPendientesAntesDeLaBoveda(plazo, acc.Subject)
	if err != nil || len(reclamadas) != 1 || reclamadas[0].ID != laCola.ID || reclamadas[0].BouncePending != "rechazo" ||
		reclamadas[0].LastError != "SMTP error 550: no such user here" {
		t.Fatalf("el siguiente cierre no reclama la que esperaba con su causa: %+v, %v", reclamadas, err)
	}
	if cerrada, err := st.RebotarReclamada(bg, tenant, laCola.ID, reclamadas[0].LastError); err != nil || !cerrada {
		t.Fatalf("la bóveda no cierra la que esperaba: %v, %v", cerrada, err)
	}
	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, uuid.New(), fuente); err != nil {
		t.Fatalf("sin nada pendiente, la captura no congela: %v", err)
	}
}
