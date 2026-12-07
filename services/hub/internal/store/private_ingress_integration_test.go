// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build integration

package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	"git.sytue.eu/sytue/one/services/hub/internal/domain"
	"git.sytue.eu/sytue/one/services/hub/internal/notify"
	"git.sytue.eu/sytue/one/services/hub/internal/store"
)

// Los avisos a una fuente de One congelada sobre el esquema real (0014 + 0015): con
// la fuente de ana congelada, ningún aviso se pierde —ni de seguridad, ni al soltar
// la fuente—, la guarda cierra `notifications` y `notification_prefs`, y desde el
// corte de la entrada (ADR 0091) nada se sella para un aparato: todo espera en la
// copia, la campana web lo ve y soltar lo devuelve, también lo que se selló antes.
func TestEntradaPrivadaDeAvisos(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	st := store.New(h.Pool)
	svc := notify.NewService(st, notify.NewHub(8))
	acme, globex := tenantCtx("acme"), tenantCtx("globex")
	admin, err := pgx.Connect(acme, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(acme) }()
	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := admin.QueryRow(acme, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	avisosDeAna := func() int {
		return count(`SELECT count(*) FROM notifications WHERE tenant='acme' AND subject='ana'`)
	}
	copias := func(sellados bool) int {
		q := `SELECT count(*) FROM hub_private_notices WHERE tenant='acme' AND subject='ana' AND sealed_at IS NULL`
		if sellados {
			q = `SELECT count(*) FROM hub_private_notices WHERE tenant='acme' AND subject='ana' AND sealed_at IS NOT NULL`
		}
		return count(q)
	}
	seguridad := func(title string) domain.NewNotification {
		n := sampleNotification("ana", title)
		n.Type = "security.storage.released"
		n.Level = domain.LevelWarning
		return n
	}

	// En legacy, todo como siempre.
	legado, err := svc.Create(acme, sampleNotification("ana", "antes de congelar"))
	if err != nil {
		t.Fatal(err)
	}
	viejo, err := st.CreateNotification(acme, sampleNotification("ana", "leído hace mucho"))
	if err != nil {
		t.Fatal(err)
	}
	deBea, err := st.CreateNotification(acme, sampleNotification("bea", "de bea, leído hace mucho"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(acme, `UPDATE notifications SET read=true, read_at=now()-interval '90 days' WHERE id = ANY($1)`,
		[]uuid.UUID{viejo.ID, deBea.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(globex, sampleNotification("ana", "en otra organización")); err != nil {
		t.Fatal(err)
	}
	if err := st.SetNotificationPref(acme, "ana", domain.NotificationPref{Source: domain.SourceMail, Muted: true}); err != nil {
		t.Fatal(err)
	}

	epoch := uuid.New()
	if state, err := st.BeginPrivateStorageMigration(acme, "ana", epoch); err != nil || state.Mode != "frozen" || state.Rows != 3 {
		t.Fatalf("congelar: %+v %v", state, err)
	}
	scope := storage.Scope{Tenant: "acme", Subject: "ana", Product: "hub"}

	var deSeguridad domain.Notification
	t.Run("el aviso de seguridad se queda en la copia y no en la fuente", func(t *testing.T) {
		n, err := svc.Create(acme, seguridad("soltaste la fuente en otro aparato"))
		deSeguridad = n
		if err != nil || n.ID == uuid.Nil {
			t.Fatalf("aviso a una fuente congelada: %+v %v", n, err)
		}
		if got := avisosDeAna(); got != 2 {
			t.Fatalf("ana tiene %d avisos en acme, quiero los 2 congelados", got)
		}
		if copias(false) != 1 {
			t.Fatal("el aviso no quedó en la copia")
		}
		if _, err := svc.Create(acme, sampleNotification("bea", "a bea sí")); err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Create(globex, sampleNotification("ana", "a ana en globex sí")); err != nil {
			t.Fatal(err)
		}
		if count(`SELECT count(*) FROM notifications WHERE tenant='globex' AND subject='ana'`) != 2 {
			t.Fatal("la fuente de acme congeló también globex")
		}
	})

	t.Run("la guarda rechaza escribir la fuente congelada", func(t *testing.T) {
		if _, err := st.CreateNotification(acme, sampleNotification("ana", "a mano")); !errors.Is(store.PrivateStorageError(err), store.ErrPrivateStorageFrozen) {
			t.Errorf("crear: %v", err)
		}
		if err := st.SetNotificationPref(acme, "ana", domain.NotificationPref{Source: domain.SourceDrive, Kind: "share", Muted: true}); !errors.Is(err, store.ErrPrivateStorageFrozen) {
			t.Errorf("preferencia: %v", err)
		}
		if err := st.SetNotificationPref(acme, "ana", domain.NotificationPref{Source: domain.SourceMail}); !errors.Is(err, store.ErrPrivateStorageFrozen) {
			t.Errorf("quitar preferencia: %v", err)
		}
		ana := domain.ConBuzonesPersonales(acme, "ana", []string{"ana"}, time.Now())
		if err := st.MarkRead(ana, legado.ID, []string{"ana"}); !errors.Is(err, store.ErrPrivateStorageFrozen) {
			t.Errorf("marcar: %v", err)
		}
		if _, err := admin.Exec(acme, `UPDATE notifications SET subject='bea' WHERE id=$1`, legado.ID); err == nil {
			t.Error("un superusuario sacó un aviso de la fuente congelada")
		}
		if _, err := admin.Exec(acme, `UPDATE notifications SET subject='ana' WHERE id=$1`, deBea.ID); err == nil {
			t.Error("un superusuario metió un aviso en la fuente congelada")
		}
	})

	var nuevo domain.Notification
	t.Run("nada se sella ni entra en la cola, y la campana recibe la señal sin datos", func(t *testing.T) {
		escucha, err := pgx.Connect(acme, h.DSN)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = escucha.Close(acme) }()
		if _, err := escucha.Exec(acme, `LISTEN sytue_hub_notifications`); err != nil {
			t.Fatal(err)
		}
		nuevo, err = svc.Create(acme, sampleNotification("ana", "con la fuente congelada"))
		if err != nil || nuevo.ID == uuid.Nil {
			t.Fatalf("%+v %v", nuevo, err)
		}
		if copias(false) != 2 || copias(true) != 0 || avisosDeAna() != 2 {
			t.Fatalf("%d copias sin sellar, %d selladas, %d en la fuente", copias(false), copias(true), avisosDeAna())
		}
		if count(`SELECT count(*) FROM private_ingress_tasks WHERE product='hub' AND owner_sub='ana'`) != 0 {
			t.Fatal("el aviso entró en la cola de la entrada")
		}
		plazo, cancel := context.WithTimeout(acme, 5*time.Second)
		defer cancel()
		for {
			senal, err := escucha.WaitForNotification(plazo)
			if err != nil {
				t.Fatalf("la campana web no recibió la señal: %v", err)
			}
			if !strings.Contains(senal.Payload, `"subject":"ana"`) || !strings.Contains(senal.Payload, `"event":"private_ingress"`) {
				continue
			}
			if strings.Contains(senal.Payload, "con la fuente congelada") {
				t.Fatalf("la señal lleva el aviso: %s", senal.Payload)
			}
			break
		}
	})

	// Como si se hubiera sellado para un aparato antes del corte y nadie lo hubiera
	// confirmado: con las rutas de aparato en 410 ya no lo confirma nadie, así que su
	// copia se queda; la campana la enseña y soltar la devuelve (más abajo).
	if _, err := admin.Exec(acme, `UPDATE hub_private_notices SET sealed_at = now() WHERE id = $1`, nuevo.ID); err != nil {
		t.Fatal(err)
	}

	t.Run("la campana web ve lo que espera y lo marca leído en la copia", func(t *testing.T) {
		ana := domain.ConBuzonesPersonales(acme, "ana", []string{"ana"}, time.Now())
		lista, err := st.ListNotifications(ana, []string{"ana"}, false, nil, 50)
		if err != nil {
			t.Fatal(err)
		}
		var vista *domain.Notification
		for i := range lista {
			if lista[i].ID == deSeguridad.ID {
				vista = &lista[i]
			}
		}
		if vista == nil || !vista.Private || vista.Read || vista.Title != deSeguridad.Title {
			t.Fatalf("la lista no enseña el aviso que espera: %+v", vista)
		}
		var sellado *domain.Notification
		for i := range lista {
			if lista[i].ID == nuevo.ID {
				sellado = &lista[i]
			}
		}
		if sellado == nil || !sellado.Private {
			t.Fatal("la lista no enseña el aviso sellado antes del corte")
		}
		sinLeer, err := st.UnreadCount(ana, []string{"ana"})
		if err != nil {
			t.Fatal(err)
		}
		if err := st.MarkRead(ana, deSeguridad.ID, []string{"ana"}); err != nil {
			t.Fatalf("marcar la copia: %v", err)
		}
		if err := st.MarkRead(ana, deSeguridad.ID, []string{"ana"}); err != nil {
			t.Fatalf("marcar otra vez: %v", err)
		}
		if despues, _ := st.UnreadCount(ana, []string{"ana"}); despues != sinLeer-1 {
			t.Fatalf("sin leer: %d → %d", sinLeer, despues)
		}
		if count(`SELECT count(*) FROM hub_private_notices WHERE id=$1 AND read_at IS NOT NULL`, deSeguridad.ID) != 1 {
			t.Fatal("la copia no guardó la lectura")
		}
		// «Marcar todo», también desde otra organización: lo suyo y las copias sí, lo
		// congelado no (no puede cambiar hasta soltar la fuente) y sin error.
		enGlobex := domain.ConBuzonesPersonales(globex, "ana", []string{"ana"}, time.Now())
		if n, err := st.MarkAllRead(enGlobex, []string{"ana"}, ""); err != nil || n != 3 {
			t.Fatalf("desde globex marcó %d (%v), quiero los 2 suyos y la copia sin leer", n, err)
		}
		if n, err := st.MarkAllRead(ana, []string{"ana"}, ""); err != nil || n != 0 {
			t.Fatalf("en acme marcó %d (%v), quiero 0: lo congelado no cambia", n, err)
		}
		if count(`SELECT count(*) FROM notifications WHERE id=$1 AND NOT read`, legado.ID) != 1 {
			t.Fatal("cambió un aviso de la fuente congelada")
		}
	})

	t.Run("la purga se salta lo congelado y sigue con los demás", func(t *testing.T) {
		if _, err := st.PurgeReadBefore(context.Background(), time.Now().Add(-30*24*time.Hour)); err != nil {
			t.Fatal(err)
		}
		if count(`SELECT count(*) FROM notifications WHERE id=$1`, viejo.ID) != 1 || count(`SELECT count(*) FROM notifications WHERE id=$1`, deBea.ID) != 0 {
			t.Fatal("la purga no respetó la fuente congelada o no purgó a bea")
		}
	})

	t.Run("un buzón por correo no tiene fuente ni copia", func(t *testing.T) {
		if _, err := svc.Create(acme, sampleNotification("email:ana@acme.test", "a su buzón")); err != nil {
			t.Fatal(err)
		}
		if _, err := st.OlvidarBuzon(context.Background(), "email:ana@acme.test"); err != nil {
			t.Fatal(err)
		}
		if got := count(`SELECT count(*) FROM hub_private_storage_states WHERE owner_sub LIKE 'email:%'`); got != 0 {
			t.Fatalf("%d estados de buzones", got)
		}
	})

	t.Run("la baja de la cuenta borra, la fusión no reescribe", func(t *testing.T) {
		tx, err := admin.Begin(acme)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(acme) }()
		if _, err := tx.Exec(acme, `SELECT set_config('app.merge','on',true)`); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(acme, `SAVEPOINT s; UPDATE notifications SET tenant='globex' WHERE tenant='acme' AND subject='ana'`); err == nil {
			t.Fatal("la fusión movió avisos de una fuente congelada")
		}
		if _, err := tx.Exec(acme, `ROLLBACK TO SAVEPOINT s`); err != nil {
			t.Fatal(err)
		}
		for _, table := range []string{"notifications", "notification_prefs", "hub_private_notices"} {
			if _, err := tx.Exec(acme, `DELETE FROM `+table+` WHERE subject='ana'`); err != nil {
				t.Fatalf("baja en %s: %v", table, err)
			}
		}
	})

	t.Run("soltar la fuente devuelve todas las copias y no tira nada", func(t *testing.T) {
		pendiente := count(`SELECT count(*) FROM hub_private_notices WHERE tenant='acme' AND subject='ana'`)
		if pendiente != 2 {
			t.Fatalf("antes de soltar: %d copias, quiero 2 (la de seguridad y la sellada)", pendiente)
		}
		antes := avisosDeAna()
		if err := st.ReleasePrivateStorage(acme, scope, pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}); err != nil {
			t.Fatal(err)
		}
		if got := avisosDeAna(); got != antes+2 {
			t.Fatalf("tras soltar ana tiene %d avisos, quiero %d", got, antes+2)
		}
		if count(`SELECT count(*) FROM notifications WHERE id=$1 AND type='security.storage.released' AND read AND read_at IS NOT NULL`, deSeguridad.ID) != 1 {
			t.Fatal("el aviso de seguridad retenido no volvió a la campana, con su id y su lectura")
		}
		if count(`SELECT count(*) FROM notifications WHERE id=$1`, nuevo.ID) != 1 {
			t.Fatal("el aviso sellado antes del corte no volvió a la campana")
		}
		if count(`SELECT count(*) FROM hub_private_notices WHERE tenant='acme' AND subject='ana'`) != 0 {
			t.Fatal("quedan copias tras soltar")
		}
		if _, err := svc.Create(acme, sampleNotification("ana", "otra vez legacy")); err != nil {
			t.Fatal(err)
		}
		if got := avisosDeAna(); got != antes+3 {
			t.Fatalf("tras soltar, un aviso nuevo no fue a la fuente: %d", got)
		}
		if err := st.SetNotificationPref(acme, "ana", domain.NotificationPref{Source: domain.SourceCalendar, Muted: true}); err != nil {
			t.Fatalf("preferencia tras soltar: %v", err)
		}
	})
}

// Los topes cuentan también lo que va a la entrada privada: congelar no abre la
// puerta a llenar la campana de nadie.
func TestEntradaPrivadaRespetaLosTopes(t *testing.T) {
	h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	st := store.New(h.Pool)
	svc := notify.NewService(st, notify.NewHub(8)).ConTopePersona(2)
	acme := tenantCtx("acme")
	if _, err := st.BeginPrivateStorageMigration(acme, "ana", uuid.New()); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if _, err := svc.Create(acme, sampleNotification("ana", "uno")); err != nil {
			t.Fatalf("aviso %d: %v", i, err)
		}
	}
	if _, err := svc.Create(acme, sampleNotification("ana", "de más")); !errors.Is(err, domain.ErrTooMany) {
		t.Fatalf("el tercero: %v, quiero ErrTooMany", err)
	}
}
