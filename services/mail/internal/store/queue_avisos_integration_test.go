// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// La fila de salida guarda lo que el worker necesita para avisar a quien escribió
// (migración 0046): el asunto, para que el aviso diga de qué mensaje habla (antes
// solo lo guardaban los programados y todos los avisos decían «(sin asunto)»), y si
// es un mensaje automático, del que no se avisa el retraso. Y el barrido cuenta
// cuántas veces la recoge de 'sending', que es lo que delata a un mensaje que tumba
// el proceso (D24).
func TestLaFilaDeSalidaRecuerdaLoQueHaceFaltaParaAvisar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("mail-avisos")
	acc := seedAccount(ctx, t, st, "avisos@sytue.eu")

	fila := &domain.OutboundMessage{
		AccountID: acc.ID, From: acc.Address, Recipients: []string{"a@example.test"},
		BlobKey: "auto.eml", Subject: "Fuera de la oficina", AutoSubmitted: true,
	}
	if err := st.Enqueue(ctx, fila); err != nil {
		t.Fatal(err)
	}
	reclamadas, err := st.ClaimDue(context.Background(), 10)
	if err != nil || len(reclamadas) != 1 {
		t.Fatalf("ClaimDue = %d, %v", len(reclamadas), err)
	}
	if got := reclamadas[0]; got.Subject != "Fuera de la oficina" || !got.AutoSubmitted || got.Recoveries != 0 || !got.DelayNotifiedAt.IsZero() {
		t.Fatalf("la fila reclamada no trae lo que se encoló: asunto %q, automática %v, recogidas %d, avisada %v",
			got.Subject, got.AutoSubmitted, got.Recoveries, got.DelayNotifiedAt)
	}

	// Cada recogida del barrido suma una, y la fila vuelve con la cuenta ya sumada.
	for vez := 1; vez <= 2; vez++ {
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `UPDATE outbound SET updated_at = now() - interval '31 minutes'
				WHERE tenant = 'mail-avisos' AND id = $1`, fila.ID)
			return e
		}); err != nil {
			t.Fatal(err)
		}
		filas, err := st.RecuperarEnviosColgados(context.Background(), 30*time.Minute)
		if err != nil || len(filas) != 1 {
			t.Fatalf("recogida %d: %d filas, %v", vez, len(filas), err)
		}
		if filas[0].Recoveries != vez {
			t.Fatalf("recogida %d: la fila vuelve con %d recogidas", vez, filas[0].Recoveries)
		}
	}

	// El cierre del barrido no toca la cuenta; un intento que acaba con normalidad,
	// aunque sea aplazado, la pone a cero: QUEUE_MAX_RECOVERIES cuenta las veces
	// que se queda a medias seguidas.
	recogidas := func() (n int) {
		t.Helper()
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT recoveries FROM outbound WHERE tenant = 'mail-avisos' AND id = $1`, fila.ID).Scan(&n)
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	bg := context.Background()
	if err := st.MarkDeferred(bg, fila.ID, nil, "la entrega se quedó a medias", time.Now(), false); err != nil {
		t.Fatal(err)
	}
	if n := recogidas(); n != 2 {
		t.Fatalf("el cierre del barrido deja %d recogidas; quiero las 2 que llevaba", n)
	}
	if err := st.MarkDeferred(bg, fila.ID, nil, "451 4.7.0 greylisted", time.Now(), true); err != nil {
		t.Fatal(err)
	}
	if n := recogidas(); n != 0 {
		t.Fatalf("un intento que acaba con normalidad deja %d recogidas; quiero 0", n)
	}
}

// El aviso de retraso de una fila se reserva una sola vez: ni dos workers ni el
// barrido y un worker lo mandan dos veces. Si no llega a salir, se suelta para que
// lo intente el siguiente aplazamiento; y solo se suelta la propia reserva. Otra
// organización no reserva nada.
func TestElAvisoDeRetrasoSeReservaUnaVez(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("mail-retraso")
	acc := seedAccount(ctx, t, st, "retraso@sytue.eu")
	fila := &domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{"a@example.test"}, BlobKey: "r.eml"}
	if err := st.Enqueue(ctx, fila); err != nil {
		t.Fatal(err)
	}
	fila.Tenant = "mail-retraso"
	bg := context.Background()

	ajena := *fila
	ajena.Tenant = "otra-organizacion"
	if _, mia, err := st.ReservarAvisoDeRetraso(bg, ajena); err != nil || mia {
		t.Fatalf("otra organización reserva el aviso: %v, %v", mia, err)
	}
	r, mia, err := st.ReservarAvisoDeRetraso(bg, *fila)
	if err != nil || !mia || r.Marca.IsZero() || len(r.Filas) != 1 || r.Filas[0] != fila.ID || len(r.Hermanas) != 0 {
		t.Fatalf("primera reserva: %+v, %v, %v", r, mia, err)
	}
	if _, otraVez, err := st.ReservarAvisoDeRetraso(bg, *fila); err != nil || otraVez {
		t.Fatalf("el aviso se reserva dos veces: %v, %v", otraVez, err)
	}
	// Una marca que no es la suya no suelta nada.
	if err := st.SoltarAvisoDeRetraso(bg, "mail-retraso", r.Filas, r.Marca.Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, otraVez, _ := st.ReservarAvisoDeRetraso(bg, *fila); otraVez {
		t.Fatal("soltar con otra marca liberó la reserva")
	}
	// La suya, sí: el siguiente aplazamiento lo vuelve a intentar.
	if err := st.SoltarAvisoDeRetraso(bg, "mail-retraso", r.Filas, r.Marca); err != nil {
		t.Fatal(err)
	}
	if _, otraVez, err := st.ReservarAvisoDeRetraso(bg, *fila); err != nil || !otraVez {
		t.Fatalf("soltada la reserva, no se puede volver a reservar: %v, %v", otraVez, err)
	}
	// Y la marca viaja con la fila: el worker no vuelve a intentarlo.
	reclamadas, err := st.ClaimDue(bg, 10)
	if err != nil || len(reclamadas) != 1 || reclamadas[0].DelayNotifiedAt.IsZero() {
		t.Fatalf("la fila reclamada no dice que ya se avisó de su retraso: %v, %v", reclamadas, err)
	}
}

// Un mensaje a tres dominios son tres filas, y su retraso es UN aviso (D22, H4):
// la primera fila que toca avisar se lleva las hermanas que ya están aplazadas, y
// ninguna de ellas vuelve a avisar. Una que se aplaza más tarde tiene su propio
// aviso, solo con ella: no se pierde. No entra la fila de otro mensaje, ni una del
// mismo que aún no se ha aplazado. Si el aviso no sale, se sueltan todas. Y
// mientras una hermana se está entregando, la fila le deja el aviso a ella.
func TestElAvisoDeRetrasoAgrupaLasFilasDelMensaje(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	const tenant = "mail-retraso-agrupado"
	ctx := tenantCtx(tenant)
	acc := seedAccount(ctx, t, st, "agrupado@sytue.eu")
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
	aplazar := func(fila domain.OutboundMessage, motivo string) {
		t.Helper()
		if err := st.MarkDeferred(bg, fila.ID, nil, motivo, time.Now().Add(time.Hour), true); err != nil {
			t.Fatal(err)
		}
	}
	a := encolar(mensaje.ID, "bea@example.test")
	b := encolar(mensaje.ID, "eva@otro.example.test")
	c := encolar(mensaje.ID, "fil@tercero.example.test")
	ajena := encolar(otroMensaje.ID, "gus@example.test")
	// Como los escribe el worker cuando el destino aplaza a toda la fila.
	aplazar(a, "todos los MX fallaron: SMTP error 451: greylisted")
	aplazar(b, "todos los MX fallaron: SMTP error 450: Mailbox temporarily unavailable, try again later")
	aplazar(ajena, "todos los MX fallaron: SMTP error 451: greylisted")

	ra, mia, err := st.ReservarAvisoDeRetraso(bg, a)
	if err != nil || !mia {
		t.Fatalf("la primera fila no reserva su aviso: %v, %v", mia, err)
	}
	if len(ra.Filas) != 2 || !slices.Contains(ra.Filas, a.ID) || !slices.Contains(ra.Filas, b.ID) {
		t.Fatalf("el aviso nombra las filas %v; quiero la suya y la hermana aplazada (%s, %s)", ra.Filas, a.ID, b.ID)
	}
	if len(ra.Hermanas) != 1 || ra.Hermanas[0].ID != b.ID || ra.Hermanas[0].Recipients[0] != "eva@otro.example.test" ||
		ra.Hermanas[0].LastError != "todos los MX fallaron: SMTP error 450: Mailbox temporarily unavailable, try again later" || ra.Hermanas[0].Attempts != 1 || ra.Hermanas[0].UpdatedAt.IsZero() {
		t.Fatalf("la hermana no trae lo que el aviso cuenta de ella: %+v", ra.Hermanas)
	}
	// La hermana ya va en ese aviso: su propio aplazamiento no vuelve a avisar.
	if _, otraVez, err := st.ReservarAvisoDeRetraso(bg, b); err != nil || otraVez {
		t.Fatalf("la hermana avisa otra vez de su retraso: %v, %v", otraVez, err)
	}
	// Si el aviso no sale, se sueltan las dos y la hermana puede avisar, con la
	// primera dentro.
	if err := st.SoltarAvisoDeRetraso(bg, tenant, ra.Filas, ra.Marca); err != nil {
		t.Fatal(err)
	}
	rb, mia, err := st.ReservarAvisoDeRetraso(bg, b)
	if err != nil || !mia || len(rb.Hermanas) != 1 || rb.Hermanas[0].ID != a.ID {
		t.Fatalf("soltado el aviso, la hermana no lo vuelve a reservar con la primera: %+v, %v, %v", rb, mia, err)
	}

	// La que se aplaza más tarde tiene su propio aviso, solo con ella.
	aplazar(c, "SMTP error 451: greylisted")
	rc, mia, err := st.ReservarAvisoDeRetraso(bg, c)
	if err != nil || !mia || len(rc.Filas) != 1 || rc.Filas[0] != c.ID || len(rc.Hermanas) != 0 {
		t.Fatalf("la fila que se aplaza más tarde no avisa sola: %+v, %v, %v", rc, mia, err)
	}
	// Y la de otro mensaje, aplazada a la vez, no entró en ninguno.
	rx, mia, err := st.ReservarAvisoDeRetraso(bg, ajena)
	if err != nil || !mia || len(rx.Hermanas) != 0 {
		t.Fatalf("la fila de otro mensaje no avisa sola: %+v, %v, %v", rx, mia, err)
	}

	// Las filas de un mensaje se intentan en la misma tanda. La que se aplaza
	// mientras su hermana aún se está entregando no avisa; avisa la hermana al
	// aplazarse, por las dos.
	tanda := seedMessage(ctx, t, st, acc, enviados, "Tanda", acc.Address, nil)
	primera := encolar(tanda.ID, "hal@example.test")
	segunda := encolar(tanda.ID, "ivo@otro.example.test")
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE outbound SET state = 'sending' WHERE tenant = $1 AND id = ANY($2)`,
			tenant, []uuid.UUID{primera.ID, segunda.ID})
		return e
	}); err != nil {
		t.Fatal(err)
	}
	aplazar(primera, "SMTP error 451: greylisted")
	if r, mia, err := st.ReservarAvisoDeRetraso(bg, primera); err != nil || mia {
		t.Fatalf("con su hermana entregándose, la primera avisa: %+v, %v, %v", r, mia, err)
	}
	aplazar(segunda, "SMTP error 451: greylisted")
	rs, mia, err := st.ReservarAvisoDeRetraso(bg, segunda)
	if err != nil || !mia || len(rs.Hermanas) != 1 || rs.Hermanas[0].ID != primera.ID {
		t.Fatalf("la última de la tanda no avisa por las dos: %+v, %v, %v", rs, mia, err)
	}
}

// El asunto solo vive en la fila mientras está pendiente: los avisos a quien
// escribió lo necesitan hasta que la fila se cierra, y las filas cerradas no se
// borran nunca. Guardado para siempre, sobrevivía a que la persona borrara el
// mensaje de Enviados y viajaba en la captura a la bóveda.
func TestElAsuntoSeBorraAlCerrarLaFila(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("mail-asunto")
	acc := seedAccount(ctx, t, st, "asunto@sytue.eu")
	asunto := func(id uuid.UUID) (v string) {
		t.Helper()
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT subject FROM outbound WHERE tenant = 'mail-asunto' AND id = $1`, id).Scan(&v)
		}); err != nil {
			t.Fatal(err)
		}
		return v
	}
	bg := context.Background()
	encolar := func() uuid.UUID {
		t.Helper()
		fila := &domain.OutboundMessage{AccountID: acc.ID, From: acc.Address, Recipients: []string{"a@example.test"}, BlobKey: "s.eml", Subject: "Nóminas de diciembre"}
		if err := st.Enqueue(ctx, fila); err != nil {
			t.Fatal(err)
		}
		return fila.ID
	}

	aplazada, enviada, rebotada := encolar(), encolar(), encolar()
	if err := st.MarkDeferred(bg, aplazada, nil, "451", time.Now(), true); err != nil {
		t.Fatal(err)
	}
	if got := asunto(aplazada); got != "Nóminas de diciembre" {
		t.Fatalf("una fila aplazada pierde el asunto (%q), y su aviso de retraso o de rebote no diría de qué mensaje habla", got)
	}
	if err := st.MarkSent(bg, enviada); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkBounced(bg, rebotada, nil, "550"); err != nil {
		t.Fatal(err)
	}
	for nombre, id := range map[string]uuid.UUID{"entregada": enviada, "rebotada": rebotada} {
		if got := asunto(id); got != "" {
			t.Errorf("una fila %s guarda el asunto para siempre: %q", nombre, got)
		}
	}
}
