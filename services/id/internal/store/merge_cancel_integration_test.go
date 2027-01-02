// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// conElTrabajo coge el cerrojo de la fusión, como `id cancel-merge`, y lo suelta al
// acabar fn. No sirve ownedRenameStore, que lo suelta al final del test: el cerrojo
// del grupo es uno por base para todas las operaciones de organización, y una
// segunda fusión del mismo test no lo podría coger.
func conElTrabajo(t *testing.T, h *pgtest.Harness, id string, fn func(*store.Store)) {
	t.Helper()
	session, err := pg.TrySessionLock(t.Context(), h.Pool, "organization-operation:"+id, pg.OrganizationOperationLockGroup)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := session.Close(context.WithoutCancel(t.Context())); err != nil {
			t.Error(err)
		}
	}()
	fn(store.New(h.Pool).WithDatabase(session))
}

// Cancelar una fusión (`id cancel-merge`, migración 0136) solo cabe antes del punto
// sin vuelta, y eso no lo decide solo el Go: la base se niega a escribir `aborted`
// si la fusión no está detenida, si ya ha marcado algún servicio o si el origen ya
// está fusionado, y una cancelada no cambia nunca más. Se prueba contra las
// migraciones de verdad, con la sesión que tiene el trabajo.
func TestCancelarUnaFusionSoloAntesDelPuntoSinVuelta(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := t.Context()
	crear := func(slug string) domain.Organization {
		o, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: slug})
		if err != nil {
			t.Fatalf("CreateOrg(%s): %v", slug, err)
		}
		return o
	}
	origen, destino := crear("origen"), crear("destino")
	quien := seedUser(ctx, t, st, "plataforma@sytue.example")
	m, err := st.CreateOrgMerge(ctx, nil, origen.ID, destino.ID, quien.ID)
	if err != nil {
		t.Fatalf("CreateOrgMerge: %v", err)
	}

	if _, err := st.CancelOwnedOrgMerge(ctx, m.ID, "no se juntan"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("sin la sesión del trabajo se canceló: %v", err)
	}
	conElTrabajo(t, h, m.ID, func(propia *store.Store) {
		if _, err := propia.CancelOwnedOrgMerge(ctx, m.ID, "no se juntan"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("se canceló una fusión pendiente, que el ejecutor puede estar a punto de mover: %v", err)
		}
		if err := st.FinishOrgMerge(ctx, m.ID, "merge preflight: choque en hub"); err != nil {
			t.Fatal(err)
		}
		if _, err := propia.CancelOwnedOrgMerge(ctx, m.ID, "   "); err == nil {
			t.Fatal("se canceló sin motivo")
		}
		cancelada, err := propia.CancelOwnedOrgMerge(ctx, m.ID, "las dos empresas ya no se juntan")
		if err != nil || cancelada.Status != "aborted" || cancelada.CancelReason != "las dos empresas ya no se juntan" ||
			cancelada.CancelledAt == nil || cancelada.FinishedAt == nil || cancelada.FirstMoveAt != nil {
			t.Fatalf("cancelada = %+v, %v", cancelada, err)
		}
	})
	var auditadas int
	if err := h.Pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action='platform.merge.cancelled' AND target=$1
	     AND org_id=$2 AND detail->>'reason'='las dos empresas ya no se juntan'`, m.ID, origen.ID).Scan(&auditadas); err != nil || auditadas != 1 {
		t.Fatalf("la cancelación no quedó auditada: %d %v", auditadas, err)
	}

	guardian := func(que string, err error) {
		t.Helper()
		var pe *pgconn.PgError
		if !errors.As(err, &pe) || pe.Code != "55000" {
			t.Errorf("%s: la base lo dejó pasar (%v)", que, err)
		}
	}
	// Una cancelada no se reanuda ni se toca: ni el ejecutor ni a mano.
	if err := st.StartOrgMerge(ctx, m.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("una cancelada se volvió a poner en marcha: %v", err)
	}
	guardian("marcar un servicio de una cancelada", st.MarkMergeService(ctx, m.ID, "mail", "running"))
	_, err = h.Pool.Exec(ctx, `UPDATE org_merges SET status='failed' WHERE id=$1`, m.ID)
	guardian("descancelar a mano", err)

	// Con una sola marca en `services` ya no se sabe qué llegó a confirmarse.
	otro := crear("otro")
	movida, err := st.CreateOrgMerge(ctx, nil, otro.ID, destino.ID, quien.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.MarkMergeService(ctx, movida.ID, "mail", "failed"); err != nil {
		t.Fatal(err)
	}
	if err := st.FinishOrgMerge(ctx, movida.ID, "merge mail: 23505"); err != nil {
		t.Fatal(err)
	}
	cancelarSinExito := func(que string) {
		t.Helper()
		conElTrabajo(t, h, movida.ID, func(propia *store.Store) {
			if _, err := propia.CancelOwnedOrgMerge(ctx, movida.ID, "x"); !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("%s: se canceló una fusión que ya había intentado mover el correo: %v", que, err)
			}
		})
		_, err := h.Pool.Exec(ctx, `UPDATE org_merges SET status='aborted', cancel_reason='a mano', cancelled_at=now() WHERE id=$1`, movida.ID)
		guardian(que+", a mano", err)
	}
	cancelarSinExito("con servicios marcados")

	// Ni vaciando `services`, ni intentando quitar first_move_at: la base lo
	// conserva, y es lo que dice que ya se intentó mover.
	if _, err := h.Pool.Exec(ctx, `UPDATE org_merges SET services='{}', first_move_at=NULL WHERE id=$1`, movida.ID); err != nil {
		t.Fatal(err)
	}
	if vaciada, err := st.GetOrgMerge(ctx, movida.ID); err != nil || len(vaciada.Services) != 0 || vaciada.FirstMoveAt == nil {
		t.Fatalf("al vaciar services se perdió first_move_at: %+v %v", vaciada, err)
	}
	cancelarSinExito("con services vaciado")

	// Ni con la identidad ya movida, aunque no haya marcado nunca un servicio.
	cuarta := crear("cuarta")
	conIdentidad, err := st.CreateOrgMerge(ctx, nil, cuarta.ID, destino.ID, quien.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FinishOrgMerge(ctx, conIdentidad.ID, "corte tras la identidad"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.MergeIdentity(ctx, cuarta.ID, destino.ID); err != nil {
		t.Fatalf("MergeIdentity: %v", err)
	}
	_, err = h.Pool.Exec(ctx, `UPDATE org_merges SET status='aborted', cancel_reason='a mano', cancelled_at=now() WHERE id=$1`, conIdentidad.ID)
	guardian("cancelar a mano con el origen fusionado", err)

	// Y una cancelada siempre dice por qué y cuándo.
	tercera := crear("tercera")
	sinMotivo, err := st.CreateOrgMerge(ctx, nil, tercera.ID, destino.ID, quien.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FinishOrgMerge(ctx, sinMotivo.ID, "parada"); err != nil {
		t.Fatal(err)
	}
	_, err = h.Pool.Exec(ctx, `UPDATE org_merges SET status='aborted' WHERE id=$1`, sinMotivo.ID)
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "23514" {
		t.Errorf("una cancelada sin motivo ni fecha entró: %v", err)
	}
}

// Reanudar una fusión detenida la devuelve a la cola: el ejecutor solo descubre las
// pendientes y en marcha (RecoverableMergeIntentsPage), y antes el endpoint solo lo
// despertaba, así que una `failed` no se reanudaba nunca. Ni una cancelada ni una
// que ya no está detenida vuelven, y si entretanto se abrió otra fusión con la misma
// organización, el índice de abiertas lo impide.
func TestReanudarUnaDetenidaLaDevuelveALaCola(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := t.Context()
	crear := func(slug string) domain.Organization {
		o, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: slug})
		if err != nil {
			t.Fatalf("CreateOrg(%s): %v", slug, err)
		}
		return o
	}
	origen, destino, otro := crear("origen"), crear("destino"), crear("otro")
	quien := seedUser(ctx, t, st, "plataforma@sytue.example")
	m, err := st.CreateOrgMerge(ctx, nil, origen.ID, destino.ID, quien.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.RequeueFailedOrgMerge(ctx, m.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("una pendiente se reencoló: %v", err)
	}
	if err := st.FinishOrgMerge(ctx, m.ID, "merge preflight: choque"); err != nil {
		t.Fatal(err)
	}
	if err := st.RequeueFailedOrgMerge(ctx, m.ID); err != nil {
		t.Fatalf("RequeueFailedOrgMerge: %v", err)
	}
	intents, err := st.RecoverableMergeIntentsPage(ctx, "")
	if err != nil || len(intents) != 1 || intents[0].ID != m.ID {
		t.Fatalf("el ejecutor no encuentra la reanudada: %+v %v", intents, err)
	}
	if err := st.FinishOrgMerge(ctx, m.ID, "otra vez"); err != nil {
		t.Fatal(err)
	}
	// Otra fusión abierta con el mismo destino: reanudar esta pisaría sus filas.
	if _, err := st.CreateOrgMerge(ctx, nil, otro.ID, destino.ID, quien.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.RequeueFailedOrgMerge(ctx, m.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("se reencoló con otra fusión abierta sobre el mismo destino: %v", err)
	}
	conElTrabajo(t, h, m.ID, func(propia *store.Store) {
		if _, err := propia.CancelOwnedOrgMerge(ctx, m.ID, "no se juntan"); err != nil {
			t.Fatal(err)
		}
	})
	if err := st.RequeueFailedOrgMerge(ctx, m.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("una cancelada volvió a la cola: %v", err)
	}
}

// Reanudar no borra lo que dice dónde se quedó la fusión ni lo que impide
// cancelarla: StartOrgMerge, StartOwnedOrgMerge y RequeueFailedOrgMerge limpian el
// error y nada más. `services` sigue con sus marcas y first_move_at con la fecha de
// la primera, aunque se marquen más servicios después.
func TestReanudarNoBorraLasMarcasDeLosServicios(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := t.Context()
	crear := func(slug string) domain.Organization {
		o, err := st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: slug})
		if err != nil {
			t.Fatalf("CreateOrg(%s): %v", slug, err)
		}
		return o
	}
	origen, destino := crear("origen"), crear("destino")
	quien := seedUser(ctx, t, st, "plataforma@sytue.example")
	m, err := st.CreateOrgMerge(ctx, nil, origen.ID, destino.ID, quien.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.StartOrgMerge(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkMergeService(ctx, m.ID, "mail", "completed"); err != nil {
		t.Fatal(err)
	}
	primera, err := st.GetOrgMerge(ctx, m.ID)
	if err != nil || primera.FirstMoveAt == nil {
		t.Fatalf("la primera marca no dejó first_move_at: %+v %v", primera, err)
	}
	comprobar := func(paso string) {
		t.Helper()
		got, err := st.GetOrgMerge(ctx, m.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Services["mail"] != "completed" || got.FirstMoveAt == nil || !got.FirstMoveAt.Equal(*primera.FirstMoveAt) {
			t.Fatalf("%s: services=%v first_move_at=%v; quiero mail completed y %v", paso, got.Services, got.FirstMoveAt, primera.FirstMoveAt)
		}
	}
	if err := st.FinishOrgMerge(ctx, m.ID, "parada"); err != nil {
		t.Fatal(err)
	}
	if err := st.RequeueFailedOrgMerge(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	comprobar("al devolverla a la cola")
	conElTrabajo(t, h, m.ID, func(propia *store.Store) {
		if err := propia.StartOwnedOrgMerge(ctx, m.ID); err != nil {
			t.Fatal(err)
		}
	})
	comprobar("al arrancar con el cerrojo")
	if err := st.FinishOrgMerge(ctx, m.ID, "otra vez"); err != nil {
		t.Fatal(err)
	}
	if err := st.StartOrgMerge(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	comprobar("al arrancar una detenida")
	if got, err := st.GetOrgMerge(ctx, m.ID); err != nil || got.Error != "" {
		t.Fatalf("al arrancar no se limpió el error: %q %v", got.Error, err)
	}
	if err := st.MarkMergeService(ctx, m.ID, "drive", "running"); err != nil {
		t.Fatal(err)
	}
	comprobar("al marcar otro servicio")
}
