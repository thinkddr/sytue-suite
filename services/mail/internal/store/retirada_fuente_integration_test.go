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
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// LA RETIRADA DE LA COPIA ANTIGUA (mail 0054, ADR 0097). La decisión sin base está en
// retirada_fuente_test.go; aquí, que lo que se mira en la base es lo que dice, que se borra
// lo que toca y nada más, y que la propia base no deja borrar sin las dos fases.
//
// Necesitan PostgreSQL: corren en ci-integration. En su primera ejecución (2026-12-22) pagina
// contaba los cuerpos como filas y falló; kept_rows tenía el mismo error, y una bóveda
// estrenada después de la retirada no habría podido importar un envío sin terminar.

const (
	margenDeRetirada = 7 * 24 * time.Hour
	bovedaUna        = "!pqv_AAAAAAAAAAAAAAAAAAAAAAAAAA"
	bovedaOtra       = "!pqv_BBBBBBBBBBBBBBBBBBBBBBBBBB"
)

// porRetirar es una cuenta ya importada: dos mensajes antiguos (uno con el .eml compartido
// con otra persona), un envío terminado y otro no, y un correo sellado que llegó después.
type porRetirar struct {
	ctx        context.Context
	st         *store.Store
	admin      *pg.Pool
	h          *pgtest.Harness
	slug       string
	acc, bea   domain.Account
	epoca      uuid.UUID
	compartida string
	propias    []string // del mensaje, del envío terminado y del que no
	sellada    string
	pendiente  uuid.UUID
}

func nuevaPorRetirar(t *testing.T, h *pgtest.Harness, slug string) *porRetirar {
	t.Helper()
	p := &porRetirar{ctx: tenantCtx(slug), st: store.New(h.Pool), admin: h.PoolSinRLS(t), h: h, slug: slug}
	addr := "ana@" + slug + ".eu"
	p.acc, p.bea = seedAccount(p.ctx, t, p.st, addr), seedAccount(p.ctx, t, p.st, "bea@"+slug+".eu")
	p.compartida = emlCompartido(p.ctx, t, p.st, slug, hashCompartido)
	propia := func() string {
		k := "messages/" + p.acc.ID.String() + "/" + uuid.NewString() + ".eml"
		p.propias = append(p.propias, k)
		return k
	}
	inbox := func(acc domain.Account) uuid.UUID {
		m, err := p.st.MailboxByRole(p.ctx, acc.ID, domain.RoleInbox)
		if err != nil {
			t.Fatal(err)
		}
		return m.ID
	}
	// 13 bytes: lo que mide lo que lee la captura («retained MIME»).
	guardar := func(acc domain.Account, key string) domain.Message {
		m := mensaje(acc, inbox(acc), key)
		m.SizeBytes = 13
		if err := p.st.InsertMessage(p.ctx, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	guardar(p.acc, p.compartida)
	guardar(p.bea, p.compartida)
	enviado := guardar(p.acc, propia())
	encolar := func(m uuid.UUID) uuid.UUID {
		o := domain.OutboundMessage{AccountID: p.acc.ID, MessageID: m, From: p.acc.Address, Recipients: []string{"bob@example.test"}, BlobKey: propia(), Subject: "ASUNTO"}
		if err := p.st.Enqueue(p.ctx, &o); err != nil {
			t.Fatal(err)
		}
		return o.ID
	}
	if err := p.st.MarkSent(p.ctx, encolar(enviado.ID)); err != nil {
		t.Fatal(err)
	}
	// El que no salió cuelga de un mensaje que se va a borrar: tiene que quedarse sin él.
	p.pendiente = encolar(enviado.ID)
	p.evento(t, p.acc, "mail.message.received")
	p.evento(t, p.bea, "mail.message.received")

	_, p.sellada = correoConEntradaPrivada(p.ctx, t, h, p.st, &importCipherObjects{bodies: map[string][]byte{}}, slug, addr)
	estado, err := p.st.PrivateStorageState(p.ctx, p.acc.Subject)
	if err != nil {
		t.Fatal(err)
	}
	p.epoca = uuid.MustParse(estado.Epoch)
	return p
}

func (p *porRetirar) evento(t *testing.T, acc domain.Account, tipo string) {
	t.Helper()
	ev, err := events.NewEvent("mail", tipo, p.slug, map[string]string{"account_id": acc.ID.String(), "subject": "ASUNTO"})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.h.Pool.InTenantTx(p.ctx, func(tx pgx.Tx) error { return events.Publish(p.ctx, tx, ev) }); err != nil {
		t.Fatal(err)
	}
}

// confirmar deja el correo sellado como lo deja el ACK de un dispositivo: con su recibo en
// `boveda`, hace `hace`.
func (p *porRetirar) confirmar(t *testing.T, boveda string, hace time.Duration) {
	t.Helper()
	if err := p.h.Pool.InTenantTx(p.ctx, func(tx pgx.Tx) error {
		if err := pg.BindPrivateIngressScope(p.ctx, tx, pg.PrivateIngressConfig{Scope: p.cuenta().Scope(), Epoch: p.epoca}); err != nil {
			return err
		}
		tag, err := tx.Exec(p.ctx, `UPDATE private_ingress_tasks SET device_id='OWNER', room_id=$3, claim_generation=1,
			claim_token_sha256=sha256('ficha'::bytea), lease_until=now(), receipt_room=$3, receipt_event='$recibo', acknowledged_at=now()-$4::interval
			WHERE tenant=$1 AND owner_sub=$2 AND acknowledged_at IS NULL`, p.slug, p.acc.Subject, boveda, hace)
		if err == nil && tag.RowsAffected() != 1 {
			return errors.New("no había un correo sellado por confirmar")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func (p *porRetirar) cuenta() store.CuentaPorRetirar {
	return store.CuentaPorRetirar{Tenant: p.slug, Cuenta: p.acc.ID, Sujeto: p.acc.Subject}
}

func (p *porRetirar) paso(t *testing.T, drive store.BovedaDeDrive, quiero store.PasoDeRetirada) {
	t.Helper()
	p.pasoCon(t, drive, margenDeRetirada, quiero)
}

func (p *porRetirar) pasoCon(t *testing.T, drive store.BovedaDeDrive, gracia time.Duration, quiero store.PasoDeRetirada) {
	t.Helper()
	if paso, err := p.st.RetirarFuente(p.ctx, p.cuenta(), drive, gracia); err != nil || paso != quiero {
		t.Fatalf("paso %q (%v); quiero %q", paso, err, quiero)
	}
}

// pasaTiempo adelanta el reloj de la cuenta: atrasa lo que ya apuntó.
func (p *porRetirar) pasaTiempo(t *testing.T, cuanto time.Duration) {
	t.Helper()
	if _, err := p.admin.Exec(p.ctx, `UPDATE mail_source_retirements SET confirmed_at=confirmed_at-$2::interval, marked_at=marked_at-$2::interval
		WHERE account_id=$1`, p.acc.ID, cuanto); err != nil {
		t.Fatal(err)
	}
}

// reclamar da su fila a la cuenta, como el barrido.
func (p *porRetirar) reclamar(t *testing.T) []store.CuentaPorRetirar {
	t.Helper()
	cs, err := p.st.ReclamarRetiradas(p.ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func (p *porRetirar) marcada(t *testing.T) {
	t.Helper()
	p.reclamar(t)
	p.paso(t, store.BovedaDeDrive{VaultID: bovedaUna}, store.RetiradaConfirmada)
	p.pasaTiempo(t, margenDeRetirada)
	p.paso(t, store.BovedaDeDrive{VaultID: bovedaUna}, store.RetiradaMarcada)
}

func (p *porRetirar) hastaVacia(t *testing.T) {
	t.Helper()
	for range 20 {
		paso, err := p.st.RetirarFuente(p.ctx, p.cuenta(), store.BovedaDeDrive{VaultID: bovedaUna}, margenDeRetirada)
		if err != nil {
			t.Fatal(err)
		}
		if paso == store.RetiradaVacia {
			return
		}
		if paso != store.RetiradaEmpezada && paso != store.RetiradaBorrada {
			t.Fatalf("se paró en %q", paso)
		}
	}
	t.Fatal("no acaba nunca")
}

// foto cuenta todo lo que la retirada podría borrar de la cuenta.
func (p *porRetirar) foto(t *testing.T) map[string]int {
	t.Helper()
	out := map[string]int{"cola": contar(p.ctx, t, p.admin, `SELECT count(*) FROM mail_private_purge_objects WHERE slug=$1`, p.slug)}
	for _, tabla := range []string{"messages", "threads", "outbound", "mail_private_storage_source"} {
		out[tabla] = contar(p.ctx, t, p.admin, `SELECT count(*) FROM `+tabla+` WHERE account_id=$1`, p.acc.ID)
	}
	out["eventos"] = contar(p.ctx, t, p.admin, `SELECT count(*) FROM events_outbox WHERE payload->>'account_id'=$1`, p.acc.ID.String())
	return out
}

// pagina lee la fuente entera como la lee una importación, y cuenta como ella: los cuerpos,
// aparte de las filas (checkSourcePlan, en el núcleo).
func (p *porRetirar) pagina(t *testing.T) (filas, cuerpos int64) {
	t.Helper()
	var desde storage.LegacySourceCursor
	for {
		pag, err := p.st.PrivateStorageSourcePage(p.ctx, p.acc.Subject, p.epoca, desde, 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := pag.Validate(p.cuenta().Scope(), p.epoca.String(), desde); err != nil {
			t.Fatal(err)
		}
		for _, r := range pag.Rows {
			if strings.HasPrefix(r.Kind, "mime_") {
				cuerpos++
			} else {
				filas++
			}
		}
		if pag.Next == nil {
			return filas, cuerpos
		}
		desde = *pag.Next
	}
}

// Cada condición por separado impide la retirada, antes y después de marcar, y sin ella no
// se borra nada.
func TestCadaCondicionImpideRetirarLaFuente(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	bien := store.BovedaDeDrive{VaultID: bovedaUna}
	retener := func(sujeto func(*porRetirar) string) func(*testing.T, *porRetirar) {
		return func(t *testing.T, p *porRetirar) {
			if _, err := p.st.CreateHold(p.ctx, domain.LegalHold{Subject: sujeto(p), Case: "retirada", CreatedBy: "admin-1"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	nada := func(*testing.T, *porRetirar) {}
	for slug, tc := range map[string]struct {
		cambia func(*testing.T, *porRetirar)
		drive  store.BovedaDeDrive
		gracia time.Duration
		// antes y despues son lo que contesta sin marcar y marcada.
		antes, despues store.PasoDeRetirada
	}{
		"otra-boveda":       {nada, store.BovedaDeDrive{VaultID: bovedaOtra}, margenDeRetirada, store.RetiradaOlvidada, store.RetiradaOlvidada},
		"sin-boveda":        {nada, store.BovedaDeDrive{}, margenDeRetirada, store.RetiradaOlvidada, store.RetiradaOlvidada},
		"copiando":          {nada, store.BovedaDeDrive{VaultID: bovedaUna, Copiando: true}, margenDeRetirada, store.RetiradaOlvidada, store.RetiradaOlvidada},
		"retenida-en-drive": {nada, store.BovedaDeDrive{VaultID: bovedaUna, Retenida: true}, margenDeRetirada, store.RetiradaEspera, store.RetiradaOlvidada},
		"retenida-persona":  {retener(func(p *porRetirar) string { return p.acc.Subject }), bien, margenDeRetirada, store.RetiradaEspera, store.RetiradaOlvidada},
		"retenida-org":      {retener(func(*porRetirar) string { return "" }), bien, margenDeRetirada, store.RetiradaEspera, store.RetiradaOlvidada},
		"apagada":           {nada, bien, 0, store.RetiradaEspera, store.RetiradaEspera},
		"en-fusion": {func(t *testing.T, p *porRetirar) {
			if err := h.Pool.InTx(p.ctx, func(tx pgx.Tx) error {
				return pg.TransitionScopeAdmission(p.ctx, tx, uuid.New(), p.slug, "otra-"+p.slug, "close")
			}); err != nil {
				t.Fatal(err)
			}
		}, bien, margenDeRetirada, store.RetiradaOlvidada, store.RetiradaOlvidada},
	} {
		for _, marcada := range []bool{false, true} {
			nombre, quiero := slug+"-antes", tc.antes
			if marcada {
				nombre, quiero = slug+"-despues", tc.despues
			}
			t.Run(nombre, func(t *testing.T) {
				p := nuevaPorRetirar(t, h, nombre)
				p.confirmar(t, bovedaUna, time.Hour)
				if marcada {
					p.marcada(t)
					p.pasaTiempo(t, 15*time.Minute)
				} else {
					p.reclamar(t)
					p.paso(t, bien, store.RetiradaConfirmada)
					p.pasaTiempo(t, margenDeRetirada)
				}
				antes := p.foto(t)
				tc.cambia(t, p)
				p.pasoCon(t, tc.drive, tc.gracia, quiero)
				if despues := p.foto(t); !mapasIguales(antes, despues) {
					t.Fatalf("se borró algo: antes %v, después %v", antes, despues)
				}
				if quiero != store.RetiradaOlvidada {
					return
				}
				if n := contar(p.ctx, t, p.admin, `SELECT count(*) FROM mail_source_retirements WHERE account_id=$1 AND num_nonnulls(vault_id,confirmed_at,marked_at,started_at)=0`, p.acc.ID); n != 1 {
					t.Fatal("el plazo no empezó de cero")
				}
			})
		}
	}
	t.Run("sin-recibo", func(t *testing.T) {
		p := nuevaPorRetirar(t, h, "sin-recibo")
		p.reclamar(t)
		p.paso(t, bien, store.RetiradaEspera)
		p.confirmar(t, bovedaUna, time.Hour)
		p.paso(t, bien, store.RetiradaConfirmada)
		p.pasaTiempo(t, margenDeRetirada-time.Minute)
		p.paso(t, bien, store.RetiradaEspera)
	})
}

func mapasIguales(a, b map[string]int) bool {
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return len(a) == len(b)
}

// El camino entero: marcar no borra nada y una importación en marcha acaba con las filas
// de siempre; pasada la espera se va la fuente, por lotes, y se queda lo que tiene que
// quedarse. La base no deja empezar antes de tiempo aunque el código lo pida.
func TestLaRetiradaVaEnDosFasesYSoloSeLlevaLaFuente(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	p := nuevaPorRetirar(t, h, "retirada")
	p.confirmar(t, bovedaUna, time.Hour)
	drive := store.BovedaDeDrive{VaultID: bovedaUna}
	entera, originales := p.pagina(t)
	estado, err := p.st.PrivateStorageState(p.ctx, p.acc.Subject)
	if err != nil || estado.Rows != entera || estado.Blobs != originales {
		t.Fatalf("la captura tiene %d filas y %d cuerpos, y se listan %d y %d (%v)", estado.Rows, estado.Blobs, entera, originales, err)
	}
	antes := p.foto(t)

	// Fase 1.
	p.marcada(t)
	p.paso(t, drive, store.RetiradaEspera)
	if despues := p.foto(t); !mapasIguales(antes, despues) {
		t.Fatalf("marcar borró algo: antes %v, después %v", antes, despues)
	}
	if n, _ := p.pagina(t); n != entera {
		t.Fatalf("marcada, una importación en marcha ve %d filas de %d", n, entera)
	}
	if e, err := p.st.EstadoDeRetirada(p.ctx, p.acc.Subject); err != nil || e.Marcada == nil || e.Empezada != nil || e.Boveda != bovedaUna {
		t.Fatalf("marcada: %+v %v", e, err)
	}
	var pge *pgconn.PgError
	if _, err := p.admin.Exec(p.ctx, `UPDATE mail_source_retirements SET started_at=now(), kept_rows=1, kept_blobs=0, outbound_total=0 WHERE account_id=$1`, p.acc.ID); !errors.As(err, &pge) || pge.Code != "23514" {
		t.Fatalf("la base dejó empezar recién marcada: %v", err)
	}

	// Fase 2: primero consta, y con eso una bóveda nueva ya ve solo lo que se queda.
	p.pasaTiempo(t, 15*time.Minute)
	p.paso(t, drive, store.RetiradaEmpezada)
	if despues := p.foto(t); !mapasIguales(antes, despues) {
		t.Fatalf("empezar borró algo: antes %v, después %v", antes, despues)
	}
	e, err := p.st.EstadoDeRetirada(p.ctx, p.acc.Subject)
	if err != nil || e.Empezada == nil || e.Envios != 2 || e.Filas >= entera {
		t.Fatalf("empezada: %+v %v", e, err)
	}
	if filas, cuerpos := p.pagina(t); filas != e.Filas || cuerpos != e.Cuerpos || cuerpos != 1 {
		t.Fatalf("se listan %d filas y %d cuerpos; el estado dice %d y %d", filas, cuerpos, e.Filas, e.Cuerpos)
	}
	p.hastaVacia(t)
	if ok, err := p.st.TerminarRetirada(p.ctx, p.cuenta(), drive, margenDeRetirada); err != nil || !ok {
		t.Fatal(ok, err)
	}

	// Lo que ya no está.
	foto := p.foto(t)
	if foto["messages"] != 0 || foto["threads"] != 0 || foto["eventos"] != 0 || foto["outbound"] != 1 || int64(foto["mail_private_storage_source"]) != e.Filas+e.Cuerpos {
		t.Fatalf("queda %v; el estado dice %d filas de captura y %d cuerpos", foto, e.Filas, e.Cuerpos)
	}
	// Lo que se queda: el envío sin terminar con su .eml, el recuento de la bóveda que
	// importó, lo de la otra persona, y el .eml que comparten.
	if n := contar(p.ctx, t, p.admin, `SELECT count(*) FROM outbound WHERE id=$1 AND state='queued' AND message_id IS NULL`, p.pendiente); n != 1 {
		t.Fatal("el envío sin terminar no se quedó, o se quedó colgando de un mensaje borrado")
	}
	if despues, err := p.st.PrivateStorageState(p.ctx, p.acc.Subject); err != nil || despues.Rows != estado.Rows || despues.Blobs != estado.Blobs || despues.Epoch != estado.Epoch || despues.Mode != "frozen" {
		t.Fatalf("el estado cambió: %+v (%v); era %+v", despues, err, estado)
	}
	if lista, err := p.st.PrivateStorageUnfinishedOutbound(p.ctx, p.acc.Subject, p.epoca); err != nil || !slices.Equal(lista.IDs, []string{p.pendiente.String()}) {
		t.Fatalf("los envíos sin terminar: %+v %v", lista, err)
	}
	if refs, pendientes := contabilidad(p.ctx, t, p.admin, p.compartida); refs != 1 || pendientes != 0 {
		t.Fatalf("el .eml que comparte bea: refs=%d pendientes=%d; quiero 1 y 0", refs, pendientes)
	}
	if n := contar(p.ctx, t, p.admin, `SELECT count(*) FROM messages WHERE account_id=$1`, p.bea.ID); n != 1 {
		t.Fatal("se tocó el buzón de otra persona")
	}
	if n := contar(p.ctx, t, p.admin, `SELECT count(*) FROM events_outbox WHERE payload->>'account_id'=$1`, p.bea.ID.String()); n != 1 {
		t.Fatal("se borró el evento de otra persona")
	}
	if n := contar(p.ctx, t, p.admin, `SELECT used_bytes FROM accounts WHERE id=$1`, p.acc.ID); n != 0 {
		t.Fatalf("la cuota sigue contando %d bytes", n)
	}
	// Al almacén, solo lo de nadie más, y el trabajador de siempre lo borra.
	almacen := &almacenQueBorra{}
	if _, err := (store.BorradoDeObjetosPrivados{Store: p.st, Almacen: almacen}).Pasada(p.ctx); err != nil {
		t.Fatal(err)
	}
	quiero := []string{p.slug + "|" + p.propias[0], p.slug + "|" + p.propias[1]}
	slices.Sort(quiero)
	slices.Sort(almacen.borradas)
	if !slices.Equal(almacen.borradas, quiero) {
		t.Fatalf("se borraron %v; quiero %v (ni el compartido ni el del envío sin terminar)", almacen.borradas, quiero)
	}
	// El aviso para el Hub, uno, con la persona y nada más.
	var payload string
	if err := p.admin.QueryRow(p.ctx, `SELECT payload::text FROM events_outbox WHERE tenant=$1 AND type=$2`, p.slug, hubnotify.EventoCorreoRetirado).Scan(&payload); err != nil || payload != `{"subject": "`+p.acc.Subject+`"}` {
		t.Fatalf("evento para el Hub: %s %v", payload, err)
	}
	// Repetir no hace nada, y tampoco publica otro.
	p.paso(t, drive, store.RetiradaTerminada)
	if ok, err := p.st.TerminarRetirada(p.ctx, p.cuenta(), drive, margenDeRetirada); err != nil || ok {
		t.Fatal("se terminó dos veces", ok, err)
	}
	// Quien vacía después empieza sin correo, y sin error.
	if filas, cuerpos := p.pagina(t); filas != e.Filas || cuerpos != 1 {
		t.Fatalf("tras vaciar: %d filas y %d cuerpos", filas, cuerpos)
	}
	// Y la baja sigue pudiendo con todo.
	suprimir(p.ctx, t, h, p.slug, p.acc)
	if n := contar(p.ctx, t, p.admin, `SELECT count(*) FROM mail_source_retirements WHERE account_id=$1`, p.acc.ID); n != 0 {
		t.Fatal("la supresión dejó la fila de la retirada")
	}
}

// Quien vacía la bóveda entre las dos fases, o justo al empezar, no pierde nada: la marca se
// quita y el plazo empieza de cero con la importación nueva.
func TestVaciarEntreLasDosFasesParaLaRetirada(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	for _, empezada := range []bool{false, true} {
		slug := "vaciar-marcada"
		if empezada {
			slug = "vaciar-empezada"
		}
		p := nuevaPorRetirar(t, h, slug)
		p.confirmar(t, bovedaUna, time.Hour)
		entera, _ := p.pagina(t)
		p.marcada(t)
		p.pasaTiempo(t, 15*time.Minute)
		if empezada {
			p.paso(t, store.BovedaDeDrive{VaultID: bovedaUna}, store.RetiradaEmpezada)
		}
		antes := p.foto(t)
		p.paso(t, store.BovedaDeDrive{VaultID: bovedaOtra}, store.RetiradaOlvidada)
		p.paso(t, store.BovedaDeDrive{VaultID: bovedaOtra}, store.RetiradaEspera)
		if filas, _ := p.pagina(t); filas != entera || !mapasIguales(antes, p.foto(t)) {
			t.Fatalf("%s: la bóveda nueva ve %d filas de %d", slug, filas, entera)
		}
		if e, err := p.st.EstadoDeRetirada(p.ctx, p.acc.Subject); err != nil || e != (store.EstadoDeRetirada{}) {
			t.Fatalf("%s: quedó %+v (%v)", slug, e, err)
		}
	}
}

// Un corte a mitad no pierde nada ni lo da por hecho: otra réplica sigue donde estaba. Y
// una retención puesta entre dos lotes, o una bóveda vaciada, lo para hasta que se levanta.
func TestLaRetiradaCortadaAMitadSeReanuda(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	p := nuevaPorRetirar(t, h, "a-mitad")
	p.confirmar(t, bovedaUna, time.Hour)
	drive := store.BovedaDeDrive{VaultID: bovedaUna}
	p.marcada(t)
	p.pasaTiempo(t, 15*time.Minute)
	p.paso(t, drive, store.RetiradaEmpezada)
	p.paso(t, drive, store.RetiradaBorrada)
	e, err := p.st.EstadoDeRetirada(p.ctx, p.acc.Subject)
	if err != nil {
		t.Fatal(err)
	}
	if filas, cuerpos := p.pagina(t); filas != e.Filas || cuerpos != e.Cuerpos {
		t.Fatalf("a mitad se listan %d filas y %d cuerpos; el estado dice %d y %d", filas, cuerpos, e.Filas, e.Cuerpos)
	}
	antes := p.foto(t)
	hold, err := p.st.CreateHold(p.ctx, domain.LegalHold{Subject: p.acc.Subject, Case: "a mitad", CreatedBy: "admin-1"})
	if err != nil {
		t.Fatal(err)
	}
	p.paso(t, drive, store.RetiradaEspera)
	if err := p.st.ReleaseHold(p.ctx, hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}
	p.paso(t, store.BovedaDeDrive{VaultID: bovedaUna, Retenida: true}, store.RetiradaEspera)
	p.paso(t, store.BovedaDeDrive{VaultID: bovedaOtra}, store.RetiradaEspera)
	if ok, err := p.st.TerminarRetirada(p.ctx, p.cuenta(), store.BovedaDeDrive{VaultID: bovedaOtra}, margenDeRetirada); err != nil || ok {
		t.Fatal("se terminó con otra bóveda", ok, err)
	}
	if !mapasIguales(antes, p.foto(t)) {
		t.Fatalf("parada, siguió borrando: %v y %v", antes, p.foto(t))
	}
	p.st = store.New(h.Pool) // otra réplica
	p.hastaVacia(t)
	if f := p.foto(t); f["messages"] != 0 || f["outbound"] != 1 {
		t.Fatalf("reanudada, queda %v", f)
	}
}

// Los guardianes de lo congelado siguen: sin la llave, con la de otra cuenta, o antes de
// empezar, no se borra ni una fila aunque se pida por SQL; y con ella, tampoco se escribe.
func TestLaLlaveDeLaRetiradaSoloAbreLaSuya(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	p := nuevaPorRetirar(t, h, "llave")
	p.confirmar(t, bovedaUna, time.Hour)
	intentar := func(llave, sql string) (int64, error) {
		var n int64
		err := h.Pool.InTenantTx(p.ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(p.ctx, `SELECT set_config('app.mail_source_retirement',$1,true), set_config('app.private_mail_owner',$2,true)`, llave, p.acc.Subject); err != nil {
				return err
			}
			tag, err := tx.Exec(p.ctx, sql, p.acc.ID)
			n = tag.RowsAffected()
			return err
		})
		return n, err
	}
	suya := p.slug + "/" + p.acc.ID.String()
	borrados := []string{
		`DELETE FROM messages WHERE account_id=$1`, `DELETE FROM threads WHERE account_id=$1`,
		`DELETE FROM outbound WHERE account_id=$1`, `DELETE FROM mail_private_storage_source WHERE account_id=$1`,
	}
	cerrada := func(cuando, llave string) {
		t.Helper()
		antes := p.foto(t)
		for _, sql := range borrados {
			if n, err := intentar(llave, sql); err == nil && n != 0 {
				t.Errorf("%s, %s borró %d", cuando, sql, n)
			}
		}
		if !mapasIguales(antes, p.foto(t)) {
			t.Fatalf("%s se borró algo", cuando)
		}
	}
	cerrada("sin fila de retirada", suya)
	p.marcada(t)
	cerrada("marcada", suya)
	p.pasaTiempo(t, 15*time.Minute)
	p.paso(t, store.BovedaDeDrive{VaultID: bovedaUna}, store.RetiradaEmpezada)
	cerrada("empezada, sin llave", "")
	cerrada("empezada, con la llave de otra cuenta", p.slug+"/"+p.bea.ID.String())
	for _, sql := range []string{
		`UPDATE messages SET subject='otro' WHERE account_id=$1`,
		`UPDATE outbound SET state='cancelled' WHERE account_id=$1`,
		`UPDATE outbound SET message_id=NULL, subject='' WHERE account_id=$1`,
	} {
		if n, err := intentar(suya, sql); err == nil && n != 0 {
			t.Errorf("con la llave se escribió en lo congelado: %s", sql)
		}
	}
	if n, err := intentar(suya, borrados[0]); err != nil || n != 2 {
		t.Fatalf("con la llave: %d %v", n, err)
	}
}

// La entrada sellada se va del almacén cuando su recibo tiene más que el margen, también la
// confirmada antes de todo esto; la fila se queda como recibo. Con retención, no.
func TestLaEntradaSelladaConfirmadaSeRetira(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	retirar := func(p *porRetirar, drive store.BovedaDeDrive, gracia time.Duration) int {
		t.Helper()
		n, err := p.st.RetirarEntradaConfirmada(p.ctx, p.cuenta(), drive, gracia)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	drive := store.BovedaDeDrive{VaultID: bovedaUna}
	reciente := nuevaPorRetirar(t, h, "sellada-reciente")
	reciente.reclamar(t)
	if n := retirar(reciente, drive, margenDeRetirada); n != 0 {
		t.Fatal("se retiró un correo que nadie ha confirmado")
	}
	reciente.confirmar(t, bovedaUna, margenDeRetirada-time.Hour)
	if n := retirar(reciente, drive, margenDeRetirada); n != 0 {
		t.Fatal("se retiró dentro del margen")
	}

	p := nuevaPorRetirar(t, h, "sellada")
	p.reclamar(t)
	p.confirmar(t, bovedaUna, margenDeRetirada+time.Hour)
	if n := retirar(p, store.BovedaDeDrive{VaultID: bovedaUna, Retenida: true}, margenDeRetirada) + retirar(p, drive, 0); n != 0 {
		t.Fatal("se retiró con una retención, o apagada")
	}
	if n := retirar(p, drive, margenDeRetirada); n != 1 {
		t.Fatalf("se retiraron %d", n)
	}
	if n := retirar(p, drive, margenDeRetirada); n != 0 {
		t.Fatal("se volvió a encolar")
	}
	almacen := &almacenQueBorra{}
	if _, err := (store.BorradoDeObjetosPrivados{Store: p.st, Almacen: almacen}).Pasada(p.ctx); err != nil || !slices.Equal(almacen.borradas, []string{p.slug + "|" + p.sellada}) {
		t.Fatalf("almacén: %v %v", almacen.borradas, err)
	}
	if n := contar(p.ctx, t, p.admin, `SELECT count(*) FROM private_ingress_tasks WHERE owner_sub=$1 AND acknowledged_at IS NOT NULL AND receipt_event='$recibo'`, p.acc.Subject); n != 1 {
		t.Fatal("el recibo no se quedó")
	}
}

// El reparto da cada cuenta congelada una vez y no repite antes de quince minutos; las que
// no están en la bóveda no entran.
func TestElRepartoDeLasRetiradas(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	una, otra := nuevaPorRetirar(t, h, "reparto-una"), nuevaPorRetirar(t, h, "reparto-otra")
	cs := una.reclamar(t)
	if len(cs) != 2 || !slices.Contains(cs, una.cuenta()) || !slices.Contains(cs, otra.cuenta()) {
		t.Fatalf("se repartió %v", cs)
	}
	if cs := una.reclamar(t); len(cs) != 0 {
		t.Fatalf("se volvió a repartir %v", cs)
	}
	if _, err := una.admin.Exec(una.ctx, `UPDATE mail_source_retirements SET checked_at=now()-interval '16 minutes'`); err != nil {
		t.Fatal(err)
	}
	if cs, err := una.st.ReclamarRetiradas(una.ctx, 1); err != nil || len(cs) != 1 {
		t.Fatalf("de una en una: %v %v", cs, err)
	}
	if cs := una.reclamar(t); len(cs) != 1 {
		t.Fatalf("la que quedaba: %v", cs)
	}
}

// Lo que Drive pregunta: la retención de la persona, la de la organización y, en la duda de
// una fusión, que sí.
func TestSujetoRetenidoEnMail(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("retencion")
	mirar := func(sujeto string, quiero bool) {
		t.Helper()
		if v, err := st.SujetoRetenido(ctx, sujeto); err != nil || v != quiero {
			t.Fatalf("%s: %v %v; quiero %v", sujeto, v, err, quiero)
		}
	}
	mirar("ana", false)
	hold, err := st.CreateHold(ctx, domain.LegalHold{Subject: "ana", Case: "c", CreatedBy: "admin-1"})
	if err != nil {
		t.Fatal(err)
	}
	mirar("ana", true)
	mirar("bea", false)
	if err := st.ReleaseHold(ctx, hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}
	mirar("ana", false)
	if hold, err = st.CreateHold(ctx, domain.LegalHold{Case: "toda", CreatedBy: "admin-1"}); err != nil {
		t.Fatal(err)
	}
	mirar("bea", true)
	if err := st.ReleaseHold(ctx, hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}
	job := uuid.New()
	for _, fase := range []string{"close", "complete"} {
		if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			return pg.TransitionScopeAdmission(ctx, tx, job, "retencion", "retencion-destino", fase)
		}); err != nil {
			t.Fatal(err)
		}
		mirar("ana", true)
	}
}

// La 0054 no se baja con una retirada empezada: el estado volvería a anunciar una fuente
// que ya no está. Sin ninguna, se baja y se vuelve a subir.
func TestLaBajadaDeLa0054SeNiegaConRetiradasEmpezadas(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	p := nuevaPorRetirar(t, h, "bajada")
	p.confirmar(t, bovedaUna, time.Hour)
	p.marcada(t)
	if err := bajarHasta(t, h, 53).Up(); err != nil {
		t.Fatalf("solo marcada: %v", err)
	}
	p.marcada(t)
	p.pasaTiempo(t, 15*time.Minute)
	p.paso(t, store.BovedaDeDrive{VaultID: bovedaUna}, store.RetiradaEmpezada)
	if err := bajarHasta(t, h, 54).Steps(-1); err == nil || !strings.Contains(err.Error(), "mail_source_retirements_started") {
		t.Fatalf("la bajada debía negarse: %v", err)
	}
}
