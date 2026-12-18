// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package delivery

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/smtptest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/blobs"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// colaDePrueba es una cola contra PostgreSQL con una cuenta, Ana, que escribe.
type colaDePrueba struct {
	t       *testing.T
	pool    *pg.Pool
	st      *store.Store
	acme    context.Context
	ana     domain.Account
	almacen *almacenEnMemoria
}

func nuevaColaDePrueba(t *testing.T) *colaDePrueba {
	t.Helper()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	acme := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	ana, err := st.EnsureAccount(acme, "sub-ana", "ana@acme.sytue.eu", "Ana", 1<<30)
	if err != nil {
		t.Fatal(err)
	}
	return &colaDePrueba{t: t, pool: h.Pool, st: st, acme: acme, ana: ana, almacen: &almacenEnMemoria{objetos: map[string][]byte{}}}
}

// encolar mete en la cola un mensaje de Ana encolado hace `hace`. Como Submit, lo
// que escribe ella tiene su copia en Enviados (MessageID); la respuesta
// automática, como SubmitAuto, no.
func (c *colaDePrueba) encolar(asunto string, hace time.Duration, automatico bool, destinatarios ...string) uuid.UUID {
	c.t.Helper()
	raw := []byte("From: ana@acme.sytue.eu\r\nSubject: " + asunto + "\r\nMessage-ID: <" + uuid.NewString() + "@acme.sytue.eu>\r\n\r\nhola\r\n")
	clave, err := blobs.GuardarMensaje(c.acme, c.st, c.almacen, tenancy.Tenant{Slug: "acme"}, raw)
	if err != nil {
		c.t.Fatal(err)
	}
	fila := &domain.OutboundMessage{
		AccountID: c.ana.ID, From: "ana@acme.sytue.eu", BlobKey: clave,
		Recipients: destinatarios, Subject: asunto, AutoSubmitted: automatico,
	}
	if !automatico {
		enviados, err := c.st.MailboxByRole(c.acme, c.ana.ID, domain.RoleSent)
		if err != nil {
			c.t.Fatal(err)
		}
		copia := domain.Message{
			AccountID: c.ana.ID, MailboxID: enviados.ID, Subject: asunto, FromAddr: "ana@acme.sytue.eu",
			MessageID: uuid.NewString() + "@acme.sytue.eu", BlobKey: clave, SizeBytes: int64(len(raw)), ReceivedAt: time.Now().UTC(),
		}
		if err := c.st.InsertMessage(c.acme, &copia); err != nil {
			c.t.Fatal(err)
		}
		fila.MessageID = copia.ID
	}
	if err := c.st.Enqueue(c.acme, fila); err != nil {
		c.t.Fatal(err)
	}
	c.sql(`UPDATE outbound SET created_at = now() - make_interval(secs => $2) WHERE tenant = 'acme' AND id = $1`, fila.ID, hace.Seconds())
	return fila.ID
}

func (c *colaDePrueba) sql(sentencia string, args ...any) {
	c.t.Helper()
	if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
		_, e := tx.Exec(c.acme, sentencia, args...)
		return e
	}); err != nil {
		c.t.Fatal(err)
	}
}

func (c *colaDePrueba) estado(id uuid.UUID) (estado string, recogidas int) {
	c.t.Helper()
	if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
		return tx.QueryRow(c.acme, `SELECT state, recoveries FROM outbound WHERE tenant = 'acme' AND id = $1`, id).Scan(&estado, &recogidas)
	}); err != nil {
		c.t.Fatal(err)
	}
	return estado, recogidas
}

// avisos son los avisos que hay en la Entrada de Ana, tal cual.
func (c *colaDePrueba) avisos() [][]byte {
	c.t.Helper()
	entrada, err := c.st.MailboxByRole(c.acme, c.ana.ID, domain.RoleInbox)
	if err != nil {
		c.t.Fatal(err)
	}
	lista, err := c.st.ListMessages(c.acme, entrada.ID, 50, time.Time{}, uuid.Nil)
	if err != nil {
		c.t.Fatal(err)
	}
	out := make([][]byte, 0, len(lista))
	for _, m := range lista {
		out = append(out, c.almacen.objetos[m.BlobKey])
	}
	return out
}

// Un mensaje que el destino lleva aplazando más de QUEUE_DELAY_NOTICE_AFTER se
// avisa a quien lo escribió una vez, con «Action: delayed», y se sigue intentando.
// El siguiente aplazamiento no lo repite. De la respuesta de vacaciones no se avisa.
func TestLaColaAvisaUnaVezDelRetraso(t *testing.T) {
	c := nuevaColaDePrueba(t)
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(string) string { return "451 4.7.0 greylisted, try again later" }})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler),
		QueueConfig{BaseBackoff: time.Minute, DelayNoticeAfter: 4 * time.Hour})

	acta := c.encolar("Acta", 5*time.Hour, false, "bea@example.test")
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("drainBatch = %d, %v", n, err)
	}
	if estado, _ := c.estado(acta); estado != "deferred" {
		t.Fatalf("tras el aviso de retraso la fila queda %s; quiero deferred, que se sigue intentando", estado)
	}
	avisos := c.avisos()
	if len(avisos) != 1 {
		t.Fatalf("avisos en la Entrada de Ana: %d; quiero 1", len(avisos))
	}
	for _, quiero := range []string{"Subject: Todavía no se ha entregado: Acta", "Action: delayed", "Status: 4.7.0", "Final-Recipient: rfc822; bea@example.test", "Will-Retry-Until:"} {
		if !bytes.Contains(avisos[0], []byte(quiero)) {
			t.Fatalf("el aviso de retraso no dice %q:\n%s", quiero, avisos[0])
		}
	}

	// El siguiente aplazamiento no lo repite.
	c.sql(`UPDATE outbound SET next_retry_at = now() WHERE tenant = 'acme' AND id = $1`, acta)
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("reintento: drainBatch = %d, %v", n, err)
	}
	if n := len(c.avisos()); n != 1 {
		t.Fatalf("tras otro aplazamiento hay %d avisos; quiero 1, que se avisa una vez", n)
	}

	// De una respuesta automática no se avisa.
	c.encolar("Fuera de la oficina", 5*time.Hour, true, "carl@example.test")
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("automática: drainBatch = %d, %v", n, err)
	}
	if n := len(c.avisos()); n != 1 {
		t.Fatalf("se avisó del retraso de una respuesta automática: %d avisos", n)
	}

	// Ni de una encolada antes de la migración 0046: no dice que es automática
	// (auto_submitted nace false), pero no tiene copia en Enviados.
	antigua := c.encolar("Fuera de la oficina (de antes)", 5*time.Hour, true, "dave@example.test")
	c.sql(`UPDATE outbound SET auto_submitted = false WHERE tenant = 'acme' AND id = $1`, antigua)
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("de antes de la 0046: drainBatch = %d, %v", n, err)
	}
	if n := len(c.avisos()); n != 1 {
		t.Fatalf("se avisó del retraso de una respuesta automática de antes de la 0046: %d avisos", n)
	}
}

// Un mensaje a dos dominios son dos filas en la cola, y su retraso es UN aviso que
// nombra las dos direcciones (D22, H4); el aplazamiento de la otra fila no da un
// segundo aviso. Antes llegaban dos avisos iguales, uno por dominio.
func TestLaColaAvisaDelRetrasoUnaVezPorMensaje(t *testing.T) {
	c := nuevaColaDePrueba(t)
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(string) string { return "451 4.7.0 greylisted, try again later" }})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler),
		QueueConfig{BaseBackoff: time.Minute, DelayNoticeAfter: 4 * time.Hour})

	// Las dos filas de un mensaje enviado hace 5 h, que el destino ya ha aplazado
	// antes: como las deja Submit (una por dominio) tras unos cuantos intentos.
	acta := c.encolar("Acta", 5*time.Hour, false, "bea@example.test")
	var hermana uuid.UUID
	if err := c.pool.InTenantTx(c.acme, func(tx pgx.Tx) error {
		return tx.QueryRow(c.acme, `
			INSERT INTO outbound (tenant, account_id, message_id, mail_from, recipients, blob_key, subject, auto_submitted, state, created_at)
			SELECT tenant, account_id, message_id, mail_from, ARRAY['eva@otro.example.test'], blob_key, subject, auto_submitted, 'queued', created_at
			FROM outbound WHERE tenant = 'acme' AND id = $1
			RETURNING id`, acta).Scan(&hermana)
	}); err != nil {
		t.Fatal(err)
	}
	c.sql(`UPDATE outbound SET state = 'deferred', attempts = 3, last_error = 'todos los MX fallaron: SMTP error 451: greylisted', next_retry_at = now()
		WHERE tenant = 'acme' AND id = ANY($1)`, []uuid.UUID{acta, hermana})

	for vez := 1; vez <= 2; vez++ {
		if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
			t.Fatalf("intento %d: drainBatch = %d, %v", vez, n, err)
		}
	}
	avisos := c.avisos()
	if len(avisos) != 1 {
		t.Fatalf("avisos de retraso en la Entrada de Ana: %d; quiero 1 por mensaje", len(avisos))
	}
	for _, quiero := range []string{
		"Subject: Todavía no se ha entregado: Acta",
		"Final-Recipient: rfc822; bea@example.test",
		"Final-Recipient: rfc822; eva@otro.example.test",
	} {
		if !bytes.Contains(avisos[0], []byte(quiero)) {
			t.Fatalf("el aviso de retraso no dice %q:\n%s", quiero, avisos[0])
		}
	}
	// En el texto, en una sola línea de «Direcciones», con la fila que avisó delante;
	// cuál de las dos se intenta antes no está fijado.
	texto := enUnaLinea(string(avisos[0]))
	if !strings.Contains(texto, "bea@example.test, eva@otro.example.test") && !strings.Contains(texto, "eva@otro.example.test, bea@example.test") {
		t.Fatalf("el texto del aviso no nombra las dos direcciones juntas:\n%s", avisos[0])
	}
	for _, id := range []uuid.UUID{acta, hermana} {
		if estado, _ := c.estado(id); estado != "deferred" {
			t.Fatalf("la fila %s queda %s; quiero deferred, que se sigue intentando", id, estado)
		}
	}
}

// Al vencer el plazo, el rebote dice que quien lo iba a recibir espera a pasar su
// correo a la bóveda solo si es verdad: el 450 4.2.1 lo dio nuestro MX a una cuenta
// de esta instalación. El mismo 450 4.2.1 de un servidor de fuera rebota con el
// texto del plazo.
func TestElReboteDiceQueQuienLoIbaARecibirEsperaLaBoveda(t *testing.T) {
	c := nuevaColaDePrueba(t)
	if _, err := c.st.EnsureAccount(c.acme, "sub-bea", "bea@acme.sytue.eu", "Bea", 1<<30); err != nil {
		t.Fatal(err)
	}
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(string) string {
		return "450 4.2.1 Mailbox temporarily unavailable, try again later"
	}})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute, RetryWindow: time.Hour})

	interno := c.encolar("Para Bea", 2*time.Hour, false, "bea@acme.sytue.eu")
	externo := c.encolar("Para Carl", 2*time.Hour, false, "carl@gmail.example")
	for range 2 {
		if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
			t.Fatalf("drainBatch = %d, %v", n, err)
		}
	}
	for _, id := range []uuid.UUID{interno, externo} {
		if estado, _ := c.estado(id); estado != "bounced" {
			t.Fatalf("vencido el plazo, la fila queda %s; quiero bounced", estado)
		}
	}
	var deBea, deCarl []byte
	for _, a := range c.avisos() {
		switch {
		case bytes.Contains(a, []byte("Para Bea")):
			deBea = a
		case bytes.Contains(a, []byte("Para Carl")):
			deCarl = a
		}
	}
	if !strings.Contains(enUnaLinea(string(deBea)), "pendiente de pasarlo a la bóveda") || !bytes.Contains(deBea, []byte("Status: 4.4.7")) {
		t.Fatalf("el rebote a Bea no dice que espera a pasar su correo a la bóveda:\n%s", deBea)
	}
	if bytes.Contains(deCarl, []byte("bóveda")) || !strings.Contains(enUnaLinea(string(deCarl)), "lo ha ido aplazando") {
		t.Fatalf("el rebote a Carl, de fuera, no es el del plazo:\n%s", deCarl)
	}
}

// seQuedaAMedias reclama la fila `id` como lo haría un worker, hace como si el
// proceso muriera entregándola (nadie la cierra) y deja que el barrido la recoja.
func (c *colaDePrueba) seQuedaAMedias(q *QueueWorker, id uuid.UUID) {
	c.t.Helper()
	c.sql(`UPDATE outbound SET next_retry_at = now() WHERE tenant = 'acme' AND id = $1`, id)
	if reclamadas, err := c.st.ClaimDue(context.Background(), 10); err != nil || len(reclamadas) != 1 {
		c.t.Fatalf("ClaimDue = %d, %v", len(reclamadas), err)
	}
	c.sql(`UPDATE outbound SET updated_at = now() - interval '31 minutes' WHERE tenant = 'acme' AND id = $1`, id)
	q.recuperarColgadas(context.Background())
}

// Un mensaje cuya entrega se queda a medias (el proceso muere entregándolo) vuelve
// a la cola las dos primeras veces y, a la tercera (QUEUE_MAX_RECOVERIES), rebota
// con su aviso en vez de tumbar el proceso cada media hora durante cinco días.
func TestUnMensajeQueTumbaLaEntregaRebotaALaTercera(t *testing.T) {
	c := nuevaColaDePrueba(t)
	q := NewQueueWorker(c.st, c.almacen, nil, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute, MaxRecoveries: 3})
	id := c.encolar("Adjunto enorme", time.Minute, false, "bea@example.test")

	for vez := 1; vez <= 3; vez++ {
		c.seQuedaAMedias(q, id)

		estado, recogidas := c.estado(id)
		if recogidas != vez {
			t.Fatalf("vez %d: la fila lleva %d recogidas", vez, recogidas)
		}
		if vez < 3 && estado != "deferred" {
			t.Fatalf("recogida %d: la fila queda %s; quiero deferred", vez, estado)
		}
		if vez == 3 && estado != "bounced" {
			t.Fatalf("recogida 3 con QUEUE_MAX_RECOVERIES=3: la fila queda %s; quiero bounced", estado)
		}
	}
	avisos := c.avisos()
	if len(avisos) != 1 {
		t.Fatalf("avisos en la Entrada de Ana: %d; quiero 1, el del mensaje envenenado", len(avisos))
	}
	// Desde que los avisos van en el idioma de la cuenta, el número va en la fila
	// «Interrupciones» y no dentro de la frase, que tendría que concordar con él en
	// 26 idiomas.
	texto := enUnaLinea(textoParaLaPersona(avisos[0]))
	for _, quiero := range []string{"se ha interrumpido una y otra vez", "Interrupciones: 3", "Adjunto enorme"} {
		if !strings.Contains(texto, quiero) {
			t.Fatalf("el aviso del mensaje envenenado no dice %q:\n%s", quiero, avisos[0])
		}
	}
}

// Las recogidas cuentan las veces que la entrega se queda a medias SEGUIDAS: un
// intento que acaba con normalidad entre medias, aunque sea aplazado, demuestra
// que el mensaje no tumba el proceso, y las pone a cero. Si no, dos averías
// ajenas al mensaje un día y otra tres días después rebotaban como envenenado un
// mensaje inocente.
func TestLasRecogidasCuentanSoloLasSeguidas(t *testing.T) {
	c := nuevaColaDePrueba(t)
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(string) string { return "451 4.7.0 greylisted, try again later" }})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute, MaxRecoveries: 3})
	id := c.encolar("Acta", time.Minute, false, "bea@example.test")

	c.seQuedaAMedias(q, id)
	c.seQuedaAMedias(q, id)
	// Un intento normal, aplazado por el destino.
	c.sql(`UPDATE outbound SET next_retry_at = now() WHERE tenant = 'acme' AND id = $1`, id)
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("drainBatch = %d, %v", n, err)
	}
	if estado, recogidas := c.estado(id); estado != "deferred" || recogidas != 0 {
		t.Fatalf("tras un intento aplazado con normalidad la fila queda %s con %d recogidas; quiero deferred y 0", estado, recogidas)
	}
	c.seQuedaAMedias(q, id)
	c.seQuedaAMedias(q, id)
	if estado, recogidas := c.estado(id); estado != "deferred" || recogidas != 2 {
		t.Fatalf("cuatro recogidas, pero no seguidas: la fila queda %s con %d recogidas; quiero deferred y 2", estado, recogidas)
	}
}

// El aviso sale en el idioma de la cuenta que escribió (D22, H6): el que el último
// envío apuntó en accounts.locale. El worker lo lee al resolver a Ana, en la misma
// consulta, y la parte para los programas no cambia.
func TestElAvisoDeLaColaSaleEnElIdiomaDeLaCuenta(t *testing.T) {
	c := nuevaColaDePrueba(t)
	if err := c.st.GuardarIdioma(c.acme, c.ana.ID, "de"); err != nil {
		t.Fatal(err)
	}
	sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{RCPT: func(string) string { return "550 5.1.1 unknown recipient" }})
	q := NewQueueWorker(c.st, c.almacen, sender, slog.New(slog.DiscardHandler), QueueConfig{BaseBackoff: time.Minute})

	c.encolar("Protokoll", time.Minute, false, "bea@example.test")
	if n, err := q.drainBatch(context.Background()); err != nil || n != 1 {
		t.Fatalf("drainBatch = %d, %v", n, err)
	}
	avisos := c.avisos()
	if len(avisos) != 1 {
		t.Fatalf("avisos en la Entrada de Ana: %d; quiero 1", len(avisos))
	}
	texto := enUnaLinea(string(avisos[0]))
	for _, quiero := range []string{"Subject: Zustellung nicht möglich: Protokoll", "Der Zielserver hat sie abgelehnt", "Betreff: Protokoll", "Grund:", "Action: failed", "Status: 5.1.1"} {
		if !strings.Contains(texto, quiero) {
			t.Fatalf("el aviso a una cuenta en alemán no dice %q:\n%s", quiero, avisos[0])
		}
	}
}
