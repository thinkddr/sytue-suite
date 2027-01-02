// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

func TestMatrixRevocationFencesActivationAfterCommit(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	if err := events.Migrate(h.DSN); err != nil {
		t.Fatal(err)
	}
	st, ctx := store.New(h.Pool), context.Background()
	user := seedUser(ctx, t, st, "matrix@acme.example")
	unavailable := errors.New("encrypted transport unavailable")
	var observed []store.MatrixAccessChange
	st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(_ context.Context, c store.MatrixAccessChange) error {
		observed = append(observed, c)
		return unavailable
	}})
	if _, err := st.SetUserStatus(ctx, nil, user.ID, domain.StatusSuspended); !errors.Is(err, unavailable) {
		t.Fatalf("confirmed a suspension without revoking Matrix: %v", err)
	}
	current, err := st.GetUserByID(ctx, user.ID)
	if err != nil || !current.Active() {
		t.Fatalf("failed revocation changed ID: %+v, %v", current, err)
	}
	firstVersion := observed[0].Version
	if firstVersion <= 0 || observed[0].Tenant != "" || observed[0].Status != "suspended" {
		t.Fatalf("invalid global revocation: %+v", observed[0])
	}
	// Rooms puede haber aplicado la revocación aunque la respuesta no llegara:
	// al deshacer, queda encolada una activación con versión nueva, que Rooms
	// solo aplica si Sytue ID dice en vivo que la cuenta sigue activa.
	var compensation int64
	if err := st.DB().QueryRow(ctx, `SELECT (payload->>'version')::bigint FROM events_outbox
		WHERE type=$1 AND payload->>'subject'=$2 AND payload->>'status'='active'`, store.MatrixAccessActive, user.ID).Scan(&compensation); err != nil || compensation <= firstVersion {
		t.Fatalf("the unconfirmed revocation was not compensated: %d, %v", compensation, err)
	}
	st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(_ context.Context, c store.MatrixAccessChange) error {
		observed = append(observed, c)
		return nil
	}})
	if _, err := st.SetUserStatus(ctx, nil, user.ID, domain.StatusSuspended); err != nil {
		t.Fatal(err)
	}
	if observed[1].Version <= firstVersion {
		t.Fatal("rollback reused a Matrix fence version")
	}
	// The worker cannot observe an activation from a rolled-back transaction.
	rollback := errors.New("rollback")
	if err := st.InTx(ctx, func(q pg.Querier) error {
		if _, err := st.SetUserStatus(ctx, q, user.ID, domain.StatusActive); err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	var pending int
	if err := st.DB().QueryRow(ctx, `SELECT count(*) FROM events_outbox
		WHERE (payload->>'version')::bigint > $1`, observed[1].Version).Scan(&pending); err != nil || pending != 0 {
		t.Fatalf("activation escaped before commit: %d, %v", pending, err)
	}
	if _, err := st.SetUserStatus(ctx, nil, user.ID, domain.StatusActive); err != nil {
		t.Fatal(err)
	}
	if len(observed) != 2 {
		t.Fatal("activation called Matrix synchronously before its commit")
	}
	var version int64
	if err := st.DB().QueryRow(ctx, `SELECT (payload->>'version')::bigint FROM events_outbox
		WHERE type=$1 AND payload->>'subject'=$2
		ORDER BY (payload->>'version')::bigint DESC LIMIT 1`, store.MatrixAccessActive, user.ID).Scan(&version); err != nil || version <= observed[1].Version {
		t.Fatalf("missing committed activation with a newer fence: %d, %v", version, err)
	}
}

func TestMatrixOrganizationRemovalFailsClosed(t *testing.T) {
	t.Parallel()
	st, ctx := newStore(t)
	user := seedUser(ctx, t, st, "matrix-member@acme.example")
	org, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "matrix-acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: user.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	unavailable := errors.New("encrypted transport unavailable")
	st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(_ context.Context, c store.MatrixAccessChange) error {
		if c.Subject != user.ID || c.Tenant != org.Slug || c.Status != "removed" || c.Version <= 0 {
			t.Errorf("incorrect removal scope: %+v", c)
		}
		return unavailable
	}})
	if err := st.RemoveMembership(ctx, nil, org.ID, user.ID); !errors.Is(err, unavailable) {
		t.Fatal("organization removal ignored a failed Matrix revocation")
	}
	if _, err := st.GetMembership(ctx, org.ID, user.ID); err != nil {
		t.Fatalf("organization membership changed despite failed revocation: %v", err)
	}
}

// deshacerEspera es el pool de la prueba, pero la primera transacción que no
// confirma espera a trasDeshacer antes de volver. Fija el orden que se quiere
// probar sin dormir: lo que haga la transacción que esperaba el cerrojo ocurre
// antes de que Store.InTx compense.
type deshacerEspera struct {
	pg.Database
	una          *sync.Once
	trasDeshacer func()
}

func (d deshacerEspera) InTx(ctx context.Context, fn func(pgx.Tx) error) error {
	err := d.Database.InTx(ctx, fn)
	if err != nil {
		d.una.Do(d.trasDeshacer)
	}
	return err
}

// Una revocación que no confirma (T1) se compensa con una activación de versión
// nueva. Si mientras tanto otra revocación (T2) esperaba el mismo cerrojo, la
// toma en cuanto T1 deshace, pide su versión y llama a Rooms. La compensación
// no puede pedir una versión mayor que la de T2 mientras T2 no confirme: Rooms
// comprueba en vivo contra Sytue ID, ve la cuenta activa porque T2 aún no ha
// confirmado, aplica la activación y deja sin efecto la revocación de T2, que
// confirma después. Quedaría suspendida aquí y activa en Matrix, sin ningún
// evento posterior que lo corrija. Vale para la cuenta entera (la fila de
// users) y para una organización (su cerrojo consultivo).
//
// VISTO EN ROJO (2026-12-06): «la compensación encoló la activación 3 por
// encima de la revocación 2 que T2 confirmó después: Rooms la aplica y la
// cuenta queda activa en Matrix», en «cuenta» y en «organización».
func TestLaCompensacionNoAdelantaUnaRevocacionEnCurso(t *testing.T) {
	t.Parallel()
	for _, caso := range []struct {
		nombre  string
		cambiar func(context.Context, *store.Store, domain.User, domain.Organization) error
		sigue   func(context.Context, *store.Store, domain.User, domain.Organization) bool
	}{
		{
			nombre: "cuenta",
			cambiar: func(ctx context.Context, st *store.Store, u domain.User, _ domain.Organization) error {
				_, err := st.SetUserStatus(ctx, nil, u.ID, domain.StatusSuspended)
				return err
			},
			sigue: func(ctx context.Context, st *store.Store, u domain.User, _ domain.Organization) bool {
				actual, err := st.GetUserByID(ctx, u.ID)
				return err != nil || actual.Active()
			},
		},
		{
			nombre: "organización",
			cambiar: func(ctx context.Context, st *store.Store, u domain.User, o domain.Organization) error {
				return st.RemoveMembership(ctx, nil, o.ID, u.ID)
			},
			sigue: func(ctx context.Context, st *store.Store, u domain.User, o domain.Organization) bool {
				_, err := st.GetMembership(ctx, o.ID, u.ID)
				return !errors.Is(err, domain.ErrNotFound)
			},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			if err := events.Migrate(h.DSN); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			st := store.New(h.Pool)
			user := seedUser(ctx, t, st, "matrix-carrera@acme.example")
			org, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "matrix-carrera", Name: "Acme"})
			if err != nil {
				t.Fatal(err)
			}
			if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: user.ID, Role: domain.RoleMember}); err != nil {
				t.Fatal(err)
			}

			caido := errors.New("Rooms no contestó en diez segundos")
			t2EnRooms, t1Hecha := make(chan struct{}), make(chan struct{})
			t2Hecha := make(chan error, 1)
			var llamadas atomic.Int32
			var versionT2 atomic.Int64
			st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(ctx context.Context, c store.MatrixAccessChange) error {
				switch llamadas.Add(1) {
				case 1:
					// T1 tiene el cerrojo. T2 (un segundo clic, un reintento de
					// SCIM) llega y se queda esperándolo; después Rooms no contesta.
					go func() { t2Hecha <- caso.cambiar(ctx, st, user, org) }()
					if _, err := pgtest.EsperarUnBloqueo(ctx, h.Pool, nil); err != nil {
						return err
					}
					return caido
				case 2:
					// T2 ya tiene el cerrojo y su versión. Rooms tarda en contestar:
					// mientras, la compensación de T1 o termina o espera a T2.
					versionT2.Store(c.Version)
					close(t2EnRooms)
					_, err := pgtest.EsperarUnBloqueo(ctx, h.Pool, t1Hecha)
					return err
				}
				return nil
			}})
			t1 := st.WithDatabase(deshacerEspera{Database: h.Pool, una: &sync.Once{}, trasDeshacer: func() {
				select {
				case <-t2EnRooms:
				case <-ctx.Done():
				}
			}})

			err = caso.cambiar(ctx, t1, user, org)
			close(t1Hecha)
			if !errors.Is(err, caido) {
				t.Fatalf("T1 = %v; quiero %v", err, caido)
			}
			if err := <-t2Hecha; err != nil {
				t.Fatalf("T2 = %v", err)
			}
			if caso.sigue(ctx, st, user, org) {
				t.Fatal("T2 no confirmó la revocación en Sytue ID")
			}
			var adelantada int64
			err = st.DB().QueryRow(ctx, `SELECT (payload->>'version')::bigint FROM events_outbox
				WHERE type=$1 AND payload->>'subject'=$2 AND (payload->>'version')::bigint > $3
				ORDER BY 1 DESC LIMIT 1`, store.MatrixAccessActive, user.ID, versionT2.Load()).Scan(&adelantada)
			if err == nil {
				t.Fatalf("la compensación encoló la activación %d por encima de la revocación %d que T2 confirmó después: Rooms la aplica y la cuenta queda activa en Matrix", adelantada, versionT2.Load())
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				t.Fatal(err)
			}
		})
	}
}

// Fusionar una organización encola activaciones para los miembros del destino.
// Si a la vez se retira a alguien del destino y su revocación está en Rooms, la
// fusión no puede pedir para esa persona una versión mayor sin esperar el
// cerrojo del destino: leería la membresía que la retirada aún no ha borrado,
// Rooms vería en vivo que sigue dentro y aplicaría la activación, y la retirada
// confirmaría después. Fuera en Sytue ID, dentro en Matrix.
//
// VISTO EN ROJO (2026-12-06): «la fusión encoló la activación 2 por encima de
// la retirada 1 que se confirmó después: Rooms la aplica y la persona sigue en
// la organización en Matrix».
func TestFusionarNoAdelantaUnaRetiradaEnCurso(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	if err := events.Migrate(h.DSN); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	st := store.New(h.Pool)
	user := seedUser(ctx, t, st, "matrix-fusion@acme.example")
	origen, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "matrix-origen", Name: "Origen"})
	if err != nil {
		t.Fatal(err)
	}
	destino, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: "matrix-destino", Name: "Destino"})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: destino.ID, UserID: user.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}

	fusionHecha := make(chan struct{})
	fusion := make(chan error, 1)
	var versionRetirada atomic.Int64
	st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(ctx context.Context, c store.MatrixAccessChange) error {
		if c.Subject != user.ID || c.Tenant != destino.Slug {
			return nil
		}
		// La retirada tiene su cerrojo y su versión; Rooms tarda. Mientras, la
		// fusión o termina o espera el cerrojo del destino.
		versionRetirada.Store(c.Version)
		go func() {
			_, err := st.MergeIdentity(ctx, origen.ID, destino.ID)
			fusion <- err
			close(fusionHecha)
		}()
		_, err := pgtest.EsperarUnBloqueo(ctx, h.Pool, fusionHecha)
		return err
	}})

	if err := st.RemoveMembership(ctx, nil, destino.ID, user.ID); err != nil {
		t.Fatalf("retirada = %v", err)
	}
	if err := <-fusion; err != nil {
		t.Fatalf("fusión = %v", err)
	}
	if _, err := st.GetMembership(ctx, destino.ID, user.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("la retirada no se confirmó en Sytue ID: %v", err)
	}
	var adelantada int64
	err = st.DB().QueryRow(ctx, `SELECT (payload->>'version')::bigint FROM events_outbox
		WHERE type=$1 AND payload->>'subject'=$2 AND payload->>'tenant'=$3 AND (payload->>'version')::bigint > $4
		ORDER BY 1 DESC LIMIT 1`, store.MatrixAccessActive, user.ID, destino.Slug, versionRetirada.Load()).Scan(&adelantada)
	if err == nil {
		t.Fatalf("la fusión encoló la activación %d por encima de la retirada %d que se confirmó después: Rooms la aplica y la persona sigue en la organización en Matrix", adelantada, versionRetirada.Load())
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
}
