// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// LA PURGA DEL CORREO PRIVADO (mail 0047, H1). Sytue ID la llama con
// services/id/internal/merge.PurgarCorreoPrivadoEn; aquí se llama igual, con SQL,
// porque ese paquete es interno de Sytue ID.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.

// purgarCorreoPrivado arma la llave como Sytue ID y devuelve lo que contestó la base,
// por «acción:tabla».
func purgarCorreoPrivado(ctx context.Context, tx pgx.Tx, tenant string, owner *string, motivo string) (map[string]int64, error) {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','on',true)`); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT accion,tabla,filas FROM mail_private_purge($1,$2,$3)`, tenant, owner, motivo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	filas := map[string]int64{}
	for rows.Next() {
		var accion, tabla string
		var n int64
		if err := rows.Scan(&accion, &tabla, &n); err != nil {
			return nil, err
		}
		filas[accion+":"+tabla] += n
	}
	return filas, rows.Err()
}

func purgarCorreoPrivadoEnSuTx(ctx context.Context, base pg.Database, tenant string, owner *string, motivo string) (map[string]int64, error) {
	var filas map[string]int64
	err := base.InTx(ctx, func(tx pgx.Tx) error {
		var err error
		filas, err = purgarCorreoPrivado(ctx, tx, tenant, owner, motivo)
		return err
	})
	return filas, err
}

// correoCongelado prepara una cuenta con cola pendiente (una entrega y una programada)
// y un envío privado sin terminar, y la congela.
func correoCongelado(ctx context.Context, t *testing.T, st *store.Store, addr string) (domain.Account, []uuid.UUID) {
	t.Helper()
	acc := seedAccount(ctx, t, st, addr)
	o := domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{"bob@example.test"}, BlobKey: "queued-" + addr + ".eml"}
	if err := st.Enqueue(ctx, &o); err != nil {
		t.Fatal(err)
	}
	h := domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{"bob@example.test"}, BlobKey: "held-" + addr + ".eml", Subject: "ASUNTO-PROGRAMADO"}
	programado, err := st.EnqueueHeld(ctx, &h, time.Now().Add(time.Hour), "scheduled")
	if err != nil {
		t.Fatal(err)
	}
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, epoch, mailSourceReader([]byte("retained MIME"))); err != nil {
		t.Fatal(err)
	}
	input := model.Submission{
		Operation: uuid.NewString(), Epoch: epoch.String(), From: acc.Address,
		Recipients: []string{"recipient@external.test"}, Consent: model.SMTPConsent,
		Generation: 1, Control: strings.Repeat("a", 64),
	}
	if _, err := st.RegisterPrivateSubmission(ctx, acc.Subject, input, strings.Repeat("b", 64)); err != nil {
		t.Fatal(err)
	}
	return acc, []uuid.UUID{o.ID, programado}
}

func contar(ctx context.Context, t *testing.T, admin *pg.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := admin.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// Una supresión borra lo privado de Mail de esa persona —la fila de estado, la
// captura y el envío privado— y antes cancela su cola congelada: sin la fila de
// estado la cuenta deja de estar congelada y el QueueWorker mandaría lo que esperaba.
// Lo de otra persona del mismo tenant no se toca, y repetirla no hace nada.
func TestLaSupresionBorraElCorreoPrivadoYCancelaSuCola(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("mail-supresion")
	acc, cola := correoCongelado(ctx, t, st, "ada@sytue.eu")
	otra, colaOtra := correoCongelado(ctx, t, st, "bea@sytue.eu")

	filas, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, "mail-supresion", &acc.Subject, pg.DepartedErasure)
	if err != nil {
		t.Fatal(err)
	}
	if filas["borrada:mail_private_storage_states"] != 1 || filas["borrada:mail_private_storage_source"] == 0 ||
		filas["borrada:mail_private_submissions"] != 1 || filas["borrada:mail_private_submission_recipients"] != 1 ||
		filas["sin_terminar:mail_private_submissions"] != 1 || filas["cancelada:outbound"] != 2 {
		t.Fatalf("la purga contestó %v", filas)
	}
	for tabla, n := range map[string]int{
		"mail_private_storage_states": 0, "mail_private_storage_source": 0,
		"mail_private_submissions": 0, "mail_private_submission_recipients": 0,
	} {
		if got := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE owner_sub=$1`, acc.Subject); got != n {
			t.Errorf("%s: quedan %d filas de la persona suprimida", tabla, got)
		}
		if got := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE owner_sub=$1`, otra.Subject); got == 0 {
			t.Errorf("%s: se borró lo de otra persona", tabla)
		}
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM outbound WHERE id=ANY($1) AND state='cancelled' AND subject=''`, cola); n != 2 {
		t.Fatalf("cola cancelada: %d de 2", n)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM outbound WHERE id=ANY($1) AND state='queued'`, colaOtra); n != 2 {
		t.Fatalf("la cola de otra persona congelada cambió: %d de 2 siguen en cola", n)
	}

	// El QueueWorker ya no encuentra nada de la cuenta suprimida, ni ahora ni cuando
	// venza lo programado.
	claimed, err := st.ClaimDue(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range claimed {
		if c.AccountID == acc.ID {
			t.Fatalf("el worker reclamó un envío de la cuenta suprimida: %s", c.ID)
		}
	}
	if n, err := st.PromoteDueHeld(ctx, time.Now().Add(2*time.Hour), 10, func(context.Context, string, string) ([]byte, error) {
		return nil, errors.New("no debía liberar nada")
	}); err != nil || n != 0 {
		t.Fatalf("liberó %d programados: %v", n, err)
	}

	otraVez, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, "mail-supresion", &acc.Subject, pg.DepartedErasure)
	if err != nil || len(otraVez) != 0 {
		t.Fatalf("repetir la purga: %v %v", otraVez, err)
	}
}

// Con una retención legal activa sobre la persona, o sobre toda la organización, no
// se borra ni se cancela nada, y el error se distingue (PST03 mail_private_purge_held).
func TestUnaRetencionLegalConservaElCorreoPrivado(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	ctx := tenantCtx("mail-retenido")
	acc, cola := correoCongelado(ctx, t, st, "ada@sytue.eu")

	retenida := func(err error) bool {
		var pge *pgconn.PgError
		return errors.As(err, &pge) && pge.Code == "PST03" && pge.Message == "mail_private_purge_held"
	}
	if _, err := st.CreateHold(ctx, domain.LegalHold{Subject: acc.Subject, CreatedBy: "admin", Reason: "litigio"}); err != nil {
		t.Fatal(err)
	}
	if _, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, "mail-retenido", &acc.Subject, pg.DepartedErasure); !retenida(err) {
		t.Fatalf("supresión con retención de la persona: %v", err)
	}
	if _, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, "mail-retenido", nil, pg.DepartedTenantPurge); !retenida(err) {
		t.Fatalf("purga del tenant con retención de una persona: %v", err)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_storage_states WHERE owner_sub=$1 AND mode<>'legacy'`, acc.Subject); n != 1 {
		t.Fatalf("la fila de estado retenida se tocó: %d", n)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_submissions WHERE owner_sub=$1`, acc.Subject); n != 1 {
		t.Fatalf("el envío privado retenido se borró: %d", n)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM outbound WHERE id=ANY($1) AND state='queued'`, cola); n != 2 {
		t.Fatalf("la cola retenida se canceló: %d de 2 siguen en cola", n)
	}

	// Una retención de toda la organización también cubre a cada persona.
	otraCtx := tenantCtx("mail-retenido-org")
	bea, _ := correoCongelado(otraCtx, t, st, "bea@sytue.eu")
	if _, err := st.CreateHold(otraCtx, domain.LegalHold{CreatedBy: "admin", Reason: "auditoría"}); err != nil {
		t.Fatal(err)
	}
	if _, err := purgarCorreoPrivadoEnSuTx(otraCtx, h.Pool, "mail-retenido-org", &bea.Subject, pg.DepartedErasure); !retenida(err) {
		t.Fatalf("supresión con retención de la organización: %v", err)
	}
}

// Solo los dos motivos, solo con la llave de quien se va armada y con la persona
// donde toca; y fuera de la purga, los guardianes de siempre siguen en pie: la
// fusión no puede borrar una fila congelada ni su captura.
func TestLaPurgaDelCorreoPrivadoSoloConSusMotivos(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("mail-motivos")
	acc, _ := correoCongelado(ctx, t, st, "ada@sytue.eu")

	invalido := func(err error) bool {
		var pge *pgconn.PgError
		return errors.As(err, &pge) && pge.Code == "22023" && pge.Message == "mail_private_purge_scope_invalid"
	}
	for _, motivo := range []string{pg.DepartedAccountDeleted, pg.DepartedAccountPurged, ""} {
		if _, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, "mail-motivos", &acc.Subject, motivo); !invalido(err) {
			t.Errorf("motivo %q: %v", motivo, err)
		}
	}
	if _, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, "mail-motivos", &acc.Subject, pg.DepartedTenantPurge); !invalido(err) {
		t.Errorf("purga del tenant con persona: %v", err)
	}
	if _, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, "mail-motivos", nil, pg.DepartedErasure); !invalido(err) {
		t.Errorf("supresión sin persona: %v", err)
	}
	err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT * FROM mail_private_purge($1,$2,$3)`, "mail-motivos", acc.Subject, pg.DepartedErasure)
		return err
	})
	if !invalido(err) {
		t.Errorf("sin armar app.private_storage_departed: %v", err)
	}
	// Donde la puerta común de la entrada no abre, tampoco la purga del correo: lo
	// pregunta a la puerta, que pide el mantenimiento apagado en cualquiera de sus
	// formas y ninguna fusión a medias en la transacción. Sin esa pregunta, la
	// entrada no se vería y la purga borraría lo demás.
	for guc, valor := range map[string]string{"app.maintenance": "true", "app.merge_source": "otra-org", "app.merge_target": "otra-org"} {
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config($1,$2,true)`, guc, valor); err != nil {
				return err
			}
			_, err := purgarCorreoPrivado(ctx, tx, "mail-motivos", &acc.Subject, pg.DepartedErasure)
			return err
		})
		if !invalido(err) {
			t.Errorf("con %s=%s: %v", guc, valor, err)
		}
	}
	if n := contar(ctx, t, h.PoolSinRLS(t), `SELECT count(*) FROM mail_private_storage_states WHERE owner_sub=$1 AND mode<>'legacy'`, acc.Subject); n != 1 {
		t.Fatalf("la fila de estado se borró en un contexto sin la puerta abierta: %d", n)
	}

	for _, borrar := range []string{
		`DELETE FROM mail_private_storage_states WHERE tenant='mail-motivos'`,
		`DELETE FROM mail_private_storage_source WHERE tenant='mail-motivos'`,
	} {
		err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, borrar)
			return err
		})
		var pge *pgconn.PgError
		if !errors.As(err, &pge) || pge.Code != "PST01" {
			t.Errorf("%s con la fusión: %v", borrar, err)
		}
	}
}

// La purga del tenant: sin el contrato, la base de Mail se queda retenida por la
// cuenta congelada; con él (como lo pone Sytue ID en la base de Mail), termina.
func TestLaPurgaDelTenantYaNoSeQuedaRetenidaEnMail(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	const slug = "mail-purga-tenant"
	ctx := tenantCtx(slug)
	correoCongelado(ctx, t, st, "ada@sytue.eu")
	seedAccount(ctx, t, st, "bea@sytue.eu")

	if res, err := pg.PurgarTenant(ctx, h.Pool, slug); err == nil && res.Completa() {
		t.Fatal("sin el contrato, la purga de Mail terminó con una cuenta congelada: la prueba ya no mira lo que debe")
	}
	var filas map[string]int64
	contrato := func(ctx context.Context, tx pgx.Tx) error {
		var err error
		filas, err = purgarCorreoPrivado(ctx, tx, slug, nil, pg.DepartedTenantPurge)
		return err
	}
	res, err := pg.PurgarTenant(ctx, h.Pool, slug, contrato)
	if err != nil || !res.Completa() {
		t.Fatalf("con el contrato: %+v %v", res, err)
	}
	if filas["borrada:mail_private_storage_states"] == 0 || filas["borrada:mail_private_submissions"] != 1 {
		t.Fatalf("la purga del correo privado contestó %v", filas)
	}
	for _, tabla := range []string{"mail_private_storage_states", "mail_private_storage_source", "mail_private_submissions", "outbound", "accounts"} {
		if n := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE tenant=$1`, slug); n != 0 {
			t.Errorf("%s: quedan %d filas del tenant purgado", tabla, n)
		}
	}
}

// Con el contrato, la entrada privada de Mail la borra mail_private_purge con la
// llave común de su producto, y lo cuenta, antes de que PurgarTenant arme la del
// tenant entero: las dos llaves se arman una detrás de otra en la misma transacción
// sin pisarse, y la base termina vacía. Va aparte de la anterior porque allí la
// primera llamada, sin contrato, ya borra con la llave del tenant la entrada (que
// ninguna FK ata a la fila de estado) y confirma lo que pudo, y el contrato de la
// segunda llamada ya no encontraría nada de la entrada que borrar.
func TestLaPurgaDelTenantBorraLaEntradaDeMailConSuContrato(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	const slug = "mail-purga-entrada"
	ctx := tenantCtx(slug)
	correoCongelado(ctx, t, st, "ada@sytue.eu")
	objetos := &importCipherObjects{bodies: map[string][]byte{}}
	correoConEntradaPrivada(ctx, t, h, st, objetos, slug, "carla@sytue.eu")

	var filas map[string]int64
	contrato := func(ctx context.Context, tx pgx.Tx) error {
		var err error
		filas, err = purgarCorreoPrivado(ctx, tx, slug, nil, pg.DepartedTenantPurge)
		return err
	}
	res, err := pg.PurgarTenant(ctx, h.Pool, slug, contrato)
	if err != nil || !res.Completa() {
		t.Fatalf("con el contrato: %+v %v", res, err)
	}
	if filas["borrada:mail_private_storage_states"] != 2 || filas["borrada:mail_private_submissions"] != 1 ||
		filas["borrada:private_ingress_tasks"] != 1 || filas["borrada:private_ingress_key_plans"] == 0 {
		t.Fatalf("la purga del correo privado contestó %v", filas)
	}
	for _, tabla := range tablasDeEntradaPrivada {
		if n := res.Filas[tabla]; n != 0 {
			t.Errorf("%s: las pasadas de PurgarTenant borraron %d filas que debía haber borrado el contrato", tabla, n)
		}
	}
	for _, tabla := range append([]string{"mail_private_storage_states", "mail_private_storage_source", "mail_private_submissions", "outbound", "accounts"}, tablasDeEntradaPrivada...) {
		if n := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE tenant=$1`, slug); n != 0 {
			t.Errorf("%s: quedan %d filas del tenant purgado", tabla, n)
		}
	}
}

// tablasDeEntradaPrivada son las nueve tablas comunes de la entrada privada.
var tablasDeEntradaPrivada = []string{
	"private_ingress_handoffs", "private_ingress_handoff_rejections", "private_ingress_claim_history",
	"private_ingress_bodies", "private_ingress_tasks", "private_ingress_actions",
	"private_ingress_devices", "private_ingress_key_plans", "private_ingress_scopes",
}

// correoConEntradaPrivada congela la cuenta, inscribe su entrada privada y deja en
// ella un correo sellado, como lo deja el MX: una tarea con su cuerpo cifrado en el
// almacén. Devuelve la cuenta y la clave del objeto.
func correoConEntradaPrivada(ctx context.Context, t *testing.T, h *pgtest.Harness, st *store.Store, objetos *importCipherObjects, tenant, addr string) (domain.Account, string) {
	t.Helper()
	acc := seedAccount(ctx, t, st, addr)
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(ctx, acc.Subject, epoch, mailSourceReader([]byte("retained MIME"))); err != nil {
		t.Fatal(err)
	}
	scope := storage.Scope{Tenant: tenant, Subject: acc.Subject, Product: "mail"}
	identity, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	plan := ingress.KeyPlan{Version: 1, Scope: scope, Epoch: epoch.String(), Generation: 1, Profile: ingress.Profile, Recipient: identity.Recipient().String()}
	plan.KeyID = ingress.PublicFingerprint(plan.Recipient)
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		return pg.EnrollPrivateIngress(ctx, tx, pg.PrivateIngressConfig{Scope: scope, Epoch: epoch}, plan, storage.PublicationTarget{RoomID: "!private:matrix.test", DeviceID: "OWNER"}, "fixture public signing key")
	}); err != nil {
		t.Fatal(err)
	}
	recipient := store.ResolvedAddress{Tenant: tenant, Subject: acc.Subject, AccountID: acc.ID, Address: acc.Address}
	route, err := st.AdmitInbound(ctx, recipient, domain.RoleInbox, func(*store.InboundLegacyAdmission) error {
		return errors.New("una cuenta congelada llegó a la admisión en claro")
	})
	if err != nil || route == nil {
		t.Fatalf("plan de entrada: %v", err)
	}
	antes := maps.Clone(objetos.bodies)
	raw := []byte("From: x@example.test\r\nSubject: hola\r\n\r\ncuerpo")
	envelope := model.InboundEnvelope{ID: uuid.NewString(), MailboxID: route.MailboxID.String(), Size: int64(len(raw)), ReceivedAt: time.Now().UTC()}
	if err := st.PersistPrivateInbound(ctx, objetos, *route, envelope, raw); err != nil {
		t.Fatal(err)
	}
	var nuevas []string
	for k := range objetos.bodies {
		if _, ya := antes[k]; !ya {
			nuevas = append(nuevas, k)
		}
	}
	if len(nuevas) != 1 || !strings.HasPrefix(nuevas[0], "private-ingress/mail/") {
		t.Fatalf("objetos subidos: %v", nuevas)
	}
	return acc, nuevas[0]
}

// almacenQueBorra apunta lo que el trabajador de las supresiones borra.
type almacenQueBorra struct{ borradas []string }

func (a *almacenQueBorra) Delete(_ context.Context, t tenancy.Tenant, key string) error {
	a.borradas = append(a.borradas, t.Slug+"|"+key)
	return nil
}

// Una supresión borra también la entrada privada de la persona —su inscripción, su
// aparato y lo que esperaba en ella— y deja la clave de cada cuerpo cifrado en la
// cola del almacén, que el trabajador de Mail borra después. La cuenta queda
// marcada: el MX la trata como dirección desconocida (550) y la admisión no vuelve a
// crear su fila en `legacy`, así que lo que le llegue no se guarda en claro ni
// dispara sus vacaciones. Lo que envía la cuenta sigue resolviéndose. Nada de esto
// toca a otra persona del mismo tenant.
func TestLaSupresionBorraLaEntradaPrivadaYCierraLaCuenta(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	const slug = "mail-entrada"
	ctx := tenantCtx(slug)
	objetos := &importCipherObjects{bodies: map[string][]byte{}}
	ada, claveAda := correoConEntradaPrivada(ctx, t, h, st, objetos, slug, "ada@sytue.eu")
	bea, claveBea := correoConEntradaPrivada(ctx, t, h, st, objetos, slug, "bea@sytue.eu")

	filas, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, slug, &ada.Subject, pg.DepartedErasure)
	if err != nil {
		t.Fatal(err)
	}
	if filas["borrada:private_ingress_tasks"] != 1 || filas["borrada:private_ingress_key_plans"] == 0 ||
		filas["borrada:private_ingress_devices"] == 0 || filas["cerrada:accounts"] != 1 ||
		filas["encolada:mail_private_purge_objects"] != 1 {
		t.Fatalf("la purga contestó %v", filas)
	}
	for _, tabla := range tablasDeEntradaPrivada {
		if n := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE owner_sub=$1`, ada.Subject); n != 0 {
			t.Errorf("%s: quedan %d filas de la persona suprimida", tabla, n)
		}
	}
	for _, tabla := range []string{"private_ingress_tasks", "private_ingress_key_plans", "private_ingress_devices"} {
		if n := contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE owner_sub=$1`, bea.Subject); n == 0 {
			t.Errorf("%s: se borró lo de otra persona", tabla)
		}
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug=$1 AND key=$2`, slug, claveAda); n != 1 {
		t.Fatalf("la clave del cuerpo cifrado no quedó en la cola: %d", n)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects WHERE key=$1`, claveBea); n != 0 {
		t.Fatalf("se encoló el objeto de otra persona")
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM accounts WHERE id=$1 AND erased_at IS NOT NULL`, ada.ID); n != 1 {
		t.Fatal("la cuenta suprimida no quedó marcada")
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM accounts WHERE id=$1 AND erased_at IS NULL`, bea.ID); n != 1 {
		t.Fatal("se marcó la cuenta de otra persona")
	}

	// Lo que llegue después: 550 en el RCPT, y la admisión tampoco la abre.
	if _, err := st.LookupRecipient(ctx, ada.Address); !errors.Is(err, domain.ErrNoSuchUser) {
		t.Fatalf("el MX sigue aceptando correo para la cuenta suprimida: %v", err)
	}
	if r, err := st.LookupAddress(ctx, ada.Address); err != nil || r.AccountID != ada.ID {
		t.Fatalf("lo que envía la cuenta dejó de resolverse: %+v %v", r, err)
	}
	if r, err := st.LookupRecipient(ctx, bea.Address); err != nil || r.AccountID != bea.ID {
		t.Fatalf("otra persona dejó de recibir: %+v %v", r, err)
	}
	enClaro := false
	resolved := store.ResolvedAddress{Tenant: slug, Subject: ada.Subject, AccountID: ada.ID, Address: ada.Address}
	if _, err := st.AdmitInbound(ctx, resolved, domain.RoleInbox, func(*store.InboundLegacyAdmission) error { enClaro = true; return nil }); !errors.Is(err, domain.ErrNoSuchUser) || enClaro {
		t.Fatalf("la admisión abrió la cuenta suprimida: %v (en claro: %v)", err, enClaro)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_storage_states WHERE owner_sub=$1`, ada.Subject); n != 0 {
		t.Fatalf("la admisión volvió a crear la fila de estado de la cuenta suprimida: %d", n)
	}

	// El trabajador borra el objeto del almacén, dentro del prefijo de la
	// organización, y vacía la cola.
	almacen := &almacenQueBorra{}
	n, err := store.BorradoDeObjetosPrivados{Store: st, Almacen: almacen}.Pasada(ctx)
	if err != nil || n != 1 || len(almacen.borradas) != 1 || almacen.borradas[0] != slug+"|"+claveAda {
		t.Fatalf("trabajador: %d %v %v", n, almacen.borradas, err)
	}
	if n := contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects`); n != 0 {
		t.Fatalf("quedan %d objetos en la cola", n)
	}
}

// La puerta común de la entrada privada no abre el DELETE a nadie más: sin su
// llave, ni su dueña ni la fusión pueden borrar, y la llave propia de Mail no la
// abre; con la llave común de una supresión, solo las filas de esa persona.
func TestLaEntradaPrivadaSoloSeBorraConLaLlaveDeEsaPersona(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)
	const slug = "mail-llave"
	ctx := tenantCtx(slug)
	objetos := &importCipherObjects{bodies: map[string][]byte{}}
	ada, _ := correoConEntradaPrivada(ctx, t, h, st, objetos, slug, "ada@sytue.eu")
	bea, _ := correoConEntradaPrivada(ctx, t, h, st, objetos, slug, "bea@sytue.eu")
	tareas := func(owner string) int {
		return contar(ctx, t, admin, `SELECT count(*) FROM private_ingress_tasks WHERE owner_sub=$1`, owner)
	}

	// Su dueña, con su ámbito puesto: el guardián de siempre (55000).
	var epoch uuid.UUID
	if err := admin.QueryRow(ctx, `SELECT epoch FROM private_ingress_tasks WHERE owner_sub=$1 LIMIT 1`, ada.Subject).Scan(&epoch); err != nil {
		t.Fatal(err)
	}
	err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		if err := pg.BindPrivateIngressScope(ctx, tx, pg.PrivateIngressConfig{Scope: storage.Scope{Tenant: slug, Subject: ada.Subject, Product: "mail"}, Epoch: epoch}); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM private_ingress_tasks WHERE tenant=$1 AND owner_sub=$2`, slug, ada.Subject)
		return err
	})
	var pge *pgconn.PgError
	if !errors.As(err, &pge) || pge.Code != "55000" {
		t.Fatalf("la dueña borró su entrada privada sin la llave: %v", err)
	}

	// La fusión: la política restrictiva de la entrada privada no la deja ni ver.
	if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM private_ingress_tasks WHERE tenant=$1`, slug)
		return err
	}); err != nil {
		t.Fatalf("fusión: %v", err)
	}

	// Las llaves de una supresión de Ada, armadas a mano como las arma
	// mail_private_purge.
	propia := `["sytue-mail-private-purge-v1","` + slug + `","` + ada.Subject + `","erasure"]`
	comun, err := pg.LlaveDePurgaDeEntradaPrivada("mail", slug, ada.Subject)
	if err != nil {
		t.Fatal(err)
	}
	borrarDe := func(tx pgx.Tx, owner string, tablas []string) error {
		for _, tabla := range tablas {
			tag, err := tx.Exec(ctx, `DELETE FROM `+tabla+` WHERE tenant=$1 AND owner_sub=$2`, slug, owner)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 0 {
				return errors.New(tabla + ": se borraron filas de " + owner)
			}
		}
		return nil
	}
	// Solo la llave propia de Mail: la entrada de Ada ni se ve. La abre la puerta
	// común, y solo con su llave.
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant',$1,true), set_config('app.private_storage_departed','on',true),
			set_config('app.mail_private_purge',$2,true)`, slug, propia); err != nil {
			return err
		}
		return borrarDe(tx, ada.Subject, []string{"private_ingress_tasks", "private_ingress_devices"})
	}); err != nil {
		t.Fatalf("la llave propia de Mail abrió la entrada privada: %v", err)
	}
	// Las dos llaves de Ada no abren las filas de Bea.
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant',$1,true), set_config('app.private_storage_departed','on',true),
			set_config('app.mail_private_purge',$2,true), set_config($3,$4,true)`, slug, propia, pg.PurgaDeEntradaPrivadaSettingKey, comun); err != nil {
			return err
		}
		return borrarDe(tx, bea.Subject, append([]string{"mail_private_storage_states", "mail_private_storage_source"}, tablasDeEntradaPrivada...))
	}); err != nil {
		t.Fatal(err)
	}
	if tareas(ada.Subject) != 1 || tareas(bea.Subject) != 1 {
		t.Fatalf("tareas tras los intentos: ada %d, bea %d", tareas(ada.Subject), tareas(bea.Subject))
	}
}

// Con la admisión del tenant cerrada (una fusión en curso) o retirada (el origen de
// una fusión ya hecha), la puerta común no deja borrar la entrada privada, y
// mail_private_purge no borra nada: ni la entrada, ni la fila de estado, ni la
// captura; tampoco cierra la cuenta ni encola sus objetos. Lo dice con el error de
// la puerta (55000 private_ingress_purge_scope_not_open), con el tenant y el
// estado, en una supresión y en la purga del tenant.
func TestConLaAdmisionCerradaLaPurgaDelCorreoNoBorraNada(t *testing.T) {
	t.Parallel()
	for fase, estado := range map[string]string{"close": "closed", "complete": "retired"} {
		t.Run(fase, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			st := store.New(h.Pool)
			admin := h.PoolSinRLS(t)
			const slug = "mail-cerrada"
			ctx := tenantCtx(slug)
			objetos := &importCipherObjects{bodies: map[string][]byte{}}
			ada, _ := correoConEntradaPrivada(ctx, t, h, st, objetos, slug, "ada@sytue.eu")
			foto := func() map[string]int {
				out := map[string]int{
					"accounts.erased_at":         contar(ctx, t, admin, `SELECT count(*) FROM accounts WHERE id=$1 AND erased_at IS NOT NULL`, ada.ID),
					"mail_private_purge_objects": contar(ctx, t, admin, `SELECT count(*) FROM mail_private_purge_objects`),
				}
				for _, tabla := range append([]string{"mail_private_storage_states", "mail_private_storage_source"}, tablasDeEntradaPrivada...) {
					out[tabla] = contar(ctx, t, admin, `SELECT count(*) FROM `+tabla+` WHERE owner_sub=$1`, ada.Subject)
				}
				return out
			}
			antes := foto()
			if antes["mail_private_storage_states"] != 1 || antes["private_ingress_tasks"] != 1 {
				t.Fatalf("la siembra no dejó lo que la prueba mira: %v", antes)
			}
			job := uuid.New()
			fases := []string{"close"}
			if fase == "complete" {
				fases = append(fases, "complete")
			}
			for _, f := range fases {
				if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
					return pg.TransitionScopeAdmission(ctx, tx, job, slug, "mail-destino", f)
				}); err != nil {
					t.Fatal(err)
				}
			}
			for motivo, persona := range map[string]*string{pg.DepartedErasure: &ada.Subject, pg.DepartedTenantPurge: nil} {
				_, err := purgarCorreoPrivadoEnSuTx(ctx, h.Pool, slug, persona, motivo)
				var pge *pgconn.PgError
				if !errors.As(err, &pge) || pge.Code != "55000" || pge.Message != "private_ingress_purge_scope_not_open" || pge.Detail != slug+": "+estado {
					t.Errorf("%s con la admisión %s: %v", motivo, estado, err)
				}
			}
			if despues := foto(); !maps.Equal(antes, despues) {
				t.Fatalf("con la admisión %s se tocó algo: antes %v, después %v", estado, antes, despues)
			}
		})
	}
}
