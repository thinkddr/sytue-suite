// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// Una retirada de la cuenta se marca antes de llamar a Synapse (R2). Si Synapse
// falla, lo que pasa con la marca depende de quién manda la orden:
//
//   - Sytue ID la espera para decidir (store.OrdenSincrona: suspender o cerrar
//     por administración). No cambia la cuenta y compensa con una activación, así
//     que la marca se deshace y la fila vuelve a como estaba: mientras llegaba la
//     compensación, conciliar un canal sacaba a la persona de la sala, y si Sytue
//     ID no llegaba a encolarla, la cuenta se quedaba sin Rooms.
//   - Ya está decidida (store.OrdenDecidida: el outbox, o un Sytue ID anterior a
//     la cabecera). La marca se queda y la puerta sigue negando: deshacerla la
//     abriría entre reintentos.
//
// Deshacer nunca pisa una orden más nueva que entró mientras Synapse contestaba,
// ni se lleva una retirada del outbox más vieja que se dio por entregada sobre
// la marca. Y también se deshace si la orden no llegó a llamar a Synapse.

// fallaAlSoltar es una llamada a Synapse que se queda dentro hasta que la prueba
// la suelta y entonces falla.
func fallaAlSoltar(r *remotoParado, err error) func(context.Context) error {
	return func(ctx context.Context) error {
		if e := r.llamar(ctx); e != nil {
			return e
		}
		return err
	}
}

// filaEsperada es la fila del espejo de la cuenta que se quiere ver.
type filaEsperada struct {
	status  string
	version int64
	applied bool
}

func comprobarFila(t *testing.T, h *pgtest.Harness, subject, cuando string, quiero filaEsperada) {
	t.Helper()
	status, version, applied := filaDelEspejo(t, h, subject)
	if got := (filaEsperada{status, version, applied}); got != quiero {
		t.Fatalf("%s: el espejo está en %+v; quiero %+v", cuando, got, quiero)
	}
}

// Una suspensión síncrona que Synapse no aplica devuelve el espejo a la fila de
// antes de marcarla, también si antes no había fila o había una retirada
// pendiente (que sigue negando: deshacer nunca abre más de lo que había). Durante
// la llamada niega, como siempre; y la activación con la que Sytue ID compensa
// se aplica encima.
func TestSuspensionSincronaFallidaVuelveALaFilaAnterior(t *testing.T) {
	t.Parallel()
	bien := func(context.Context) error { return nil }
	falla := errors.New("synapse no contesta")
	for _, caso := range []struct {
		nombre string
		antes  func(context.Context, *store.Store) error
		fila   filaEsperada
		abre   bool
	}{
		{
			nombre: "sin fila",
			antes:  func(context.Context, *store.Store) error { return nil },
			fila:   filaEsperada{"active", 0, true}, abre: true,
		},
		{
			nombre: "activa",
			antes: func(ctx context.Context, st *store.Store) error {
				return st.ApplyMatrixAccountAccess(ctx, "alice", "active", 90, store.OrdenDecidida, bien)
			},
			fila: filaEsperada{"active", 90, true}, abre: true,
		},
		{
			nombre: "con una retirada del outbox pendiente",
			antes: func(ctx context.Context, st *store.Store) error {
				if err := st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 90, store.OrdenDecidida, func(context.Context) error { return falla }); !errors.Is(err, falla) {
					return errors.Join(errors.New("la retirada del outbox no falló"), err)
				}
				return nil
			},
			fila: filaEsperada{"suspended", 90, false},
		},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			st := store.New(h.Pool, nil)
			st.SetMatrixGate(&matrixGate{})
			ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
			defer cancel()
			if err := caso.antes(ctx, st); err != nil {
				t.Fatal(err)
			}

			synapse := nuevoRemotoParado()
			defer synapse.soltar()
			hecho := make(chan error, 1)
			go func() {
				hecho <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 91, store.OrdenSincrona, fallaAlSoltar(synapse, falla))
			}()
			synapse.esperarDentro(ctx, t)
			comprobarFila(t, h, "alice", "durante la llamada", filaEsperada{"suspended", 91, false})
			if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
				t.Fatal("la puerta no niega durante la llamada", err)
			}

			synapse.soltar()
			if err := <-hecho; !errors.Is(err, falla) {
				t.Fatal("el fallo de Synapse no llegó a Sytue ID", err)
			}
			comprobarFila(t, h, "alice", "tras el fallo", caso.fila)
			err := puertaSinEsperar(ctx, t, st, "alice")
			if caso.abre && err != nil {
				t.Fatal("la marca deshecha no devolvió la puerta", err)
			}
			if !caso.abre && !errors.Is(err, domain.ErrMatrixIdentityDenied) {
				t.Fatal("deshacer abrió una retirada pendiente de antes", err)
			}

			if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 92, store.OrdenDecidida, bien); err != nil {
				t.Fatal(err)
			}
			comprobarFila(t, h, "alice", "tras la compensación", filaEsperada{"active", 92, true})
		})
	}
}

// Si Sytue ID deja de esperar a mitad (sus diez segundos), la petición se
// cancela y Synapse falla por eso. Sytue ID tampoco cambia la cuenta, así que la
// marca se deshace igual, aunque la petición ya no esté.
func TestSuspensionSincronaCanceladaTambienSeDeshace(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 90, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	peticion, cortar := context.WithCancel(ctx)
	defer cortar()
	synapse := nuevoRemotoParado()
	defer synapse.soltar()
	hecho := make(chan error, 1)
	go func() {
		hecho <- st.ApplyMatrixAccountAccess(peticion, "alice", "suspended", 91, store.OrdenSincrona, synapse.llamar)
	}()
	synapse.esperarDentro(ctx, t)
	cortar()
	if err := <-hecho; !errors.Is(err, context.Canceled) {
		t.Fatal("la retirada cancelada no falló por la cancelación", err)
	}
	comprobarFila(t, h, "alice", "tras la cancelación", filaEsperada{"active", 90, true})
}

// Una retirada que ya está decidida (la entrega el outbox) y choca con Synapse se
// queda marcada: la puerta sigue negando hasta que el reintento la termine.
func TestRetiradaDelOutboxFallidaSigueDenegada(t *testing.T) {
	t.Parallel()
	falla := errors.New("synapse no contesta")
	for _, estado := range []string{"suspended", "deleted"} {
		t.Run(estado, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			st := store.New(h.Pool, nil)
			st.SetMatrixGate(&matrixGate{})
			ctx := tenantCtx("acme")
			if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 90, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			if err := st.ApplyMatrixAccountAccess(ctx, "alice", estado, 91, store.OrdenDecidida, func(context.Context) error { return falla }); !errors.Is(err, falla) {
				t.Fatal("el fallo de Synapse no llegó al outbox", err)
			}
			comprobarFila(t, h, "alice", "tras el fallo", filaEsperada{estado, 91, false})
			if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
				t.Fatal("la retirada del outbox fallida abrió la puerta", err)
			}
		})
	}
}

// La suspensión síncrona 91 está llamando a Synapse cuando entra el borrado 92
// del outbox, que se marca en el acto. Cuando Synapse falla para la 91, deshacer
// no toca la fila: el borrado manda, se aplica después y la puerta sigue
// negando.
func TestSincronaFallidaNoPisaLaOrdenMasNueva(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 90, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	falla := errors.New("synapse no contesta")
	synapse := nuevoRemotoParado()
	defer synapse.soltar()
	suspendida := make(chan error, 1)
	go func() {
		suspendida <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 91, store.OrdenSincrona, fallaAlSoltar(synapse, falla))
	}()
	synapse.esperarDentro(ctx, t)

	borrada := make(chan error, 1)
	go func() {
		borrada <- st.ApplyMatrixAccountAccess(ctx, "alice", "deleted", 92, store.OrdenDecidida, func(context.Context) error { return nil })
	}()
	esperarVersion(ctx, t, h, "alice", 92, "el borrado no se marcó mientras la suspensión llamaba")

	synapse.soltar()
	if err := <-suspendida; !errors.Is(err, falla) {
		t.Fatal("el fallo de Synapse no llegó a Sytue ID", err)
	}
	if err := <-borrada; err != nil {
		t.Fatal(err)
	}
	comprobarFila(t, h, "alice", "tras las dos órdenes", filaEsperada{"deleted", 92, true})
	if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("deshacer la suspensión abrió la puerta sobre el borrado más nuevo", err)
	}
}

// esperarVersion espera a que el espejo de la cuenta llegue a esa versión.
func esperarVersion(ctx context.Context, t *testing.T, h *pgtest.Harness, subject string, version int64, que string) {
	t.Helper()
	for {
		if _, v, _ := filaDelEspejo(t, h, subject); v == version {
			return
		}
		select {
		case <-time.After(10 * time.Millisecond):
		case <-ctx.Done():
			t.Fatal(que, ctx.Err())
		}
	}
}

// Una retirada del outbox más vieja (la de una baja que Rooms no llegó a ver)
// llega mientras una suspensión síncrona más nueva llama a Synapse. Cede ante la
// marca y Rooms contesta que sí: el outbox la da por entregada y no la repite.
// Cuando Synapse falla para la síncrona, su marca no se puede deshacer: la
// retirada del outbox se iría con ella y la puerta quedaría abierta para una
// cuenta que Sytue ID ya decidió cerrar. La fila sigue en la marca y niega.
func TestRetiradaDelOutboxQueCedeSobreUnaSincronaNoSePierde(t *testing.T) {
	t.Parallel()
	falla := errors.New("synapse no contesta")
	for _, estado := range []string{"suspended", "deleted"} {
		t.Run(estado, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			st := store.New(h.Pool, nil)
			st.SetMatrixGate(&matrixGate{})
			ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
			defer cancel()
			bien := func(context.Context) error { return nil }
			if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 80, store.OrdenDecidida, bien); err != nil {
				t.Fatal(err)
			}

			synapse := nuevoRemotoParado()
			defer synapse.soltar()
			suspendida := make(chan error, 1)
			go func() {
				suspendida <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 91, store.OrdenSincrona, fallaAlSoltar(synapse, falla))
			}()
			synapse.esperarDentro(ctx, t)

			if err := st.ApplyMatrixAccountAccess(ctx, "alice", estado, 85, store.OrdenDecidida, bien); err != nil {
				t.Fatal("la retirada del outbox que cede no contestó que sí", err)
			}
			comprobarFila(t, h, "alice", "con la retirada del outbox entregada", filaEsperada{"suspended", 91, false})

			synapse.soltar()
			if err := <-suspendida; !errors.Is(err, falla) {
				t.Fatal("el fallo de Synapse no llegó a Sytue ID", err)
			}
			comprobarFila(t, h, "alice", "tras el fallo de la síncrona", filaEsperada{"suspended", 91, false})
			if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
				t.Fatal("deshacer la síncrona abrió la puerta sobre la retirada del outbox", err)
			}
		})
	}
}

// Lo mismo cuando la retirada del outbox ya estaba llamando a Synapse al
// marcarse la síncrona: al terminar no confirma (la fila cambió) y contesta que
// sí. La síncrona, que esperaba el cerrojo del ciclo, falla después y su marca
// se queda.
func TestRetiradaDelOutboxQueCedeAlTerminarDeLlamarNoSePierde(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 80, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}

	outbox := nuevoRemotoParado()
	defer outbox.soltar()
	entregada := make(chan error, 1)
	go func() {
		entregada <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 85, store.OrdenDecidida, outbox.llamar)
	}()
	outbox.esperarDentro(ctx, t)

	falla := errors.New("synapse no contesta")
	suspendida := make(chan error, 1)
	go func() {
		suspendida <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 91, store.OrdenSincrona, func(context.Context) error { return falla })
	}()
	esperarVersion(ctx, t, h, "alice", 91, "la síncrona no se marcó mientras la del outbox llamaba")

	outbox.soltar()
	if err := <-entregada; err != nil {
		t.Fatal("la retirada del outbox que cede no contestó que sí", err)
	}
	if err := <-suspendida; !errors.Is(err, falla) {
		t.Fatal("el fallo de Synapse no llegó a Sytue ID", err)
	}
	comprobarFila(t, h, "alice", "tras el fallo de la síncrona", filaEsperada{"suspended", 91, false})
	if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la retirada pendiente no niega", err)
	}
}

// Una suspensión síncrona que no llega a llamar a Synapse —Sytue ID corta
// mientras espera el cerrojo del ciclo, que tiene otra orden de la misma
// persona— también se deshace: Synapse ni se tocó.
func TestSuspensionSincronaCortadaAntesDeLlamarSeDeshace(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 89, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}

	// Una activación del outbox llama a Synapse con el cerrojo del ciclo tomado.
	otra := nuevoRemotoParado()
	defer otra.soltar()
	activada := make(chan error, 1)
	go func() {
		activada <- st.ApplyMatrixAccountAccess(ctx, "alice", "active", 90, store.OrdenDecidida, otra.llamar)
	}()
	otra.esperarDentro(ctx, t)

	llamo := make(chan struct{}, 1)
	peticion, cortar := context.WithCancel(ctx)
	defer cortar()
	suspendida := make(chan error, 1)
	go func() {
		suspendida <- st.ApplyMatrixAccountAccess(peticion, "alice", "suspended", 91, store.OrdenSincrona, func(context.Context) error {
			llamo <- struct{}{}
			return nil
		})
	}()
	esperarVersion(ctx, t, h, "alice", 91, "la síncrona no se marcó")
	esperarCerrojoDelCiclo(ctx, t, h)
	cortar()
	otra.soltar()

	if err := <-suspendida; !errors.Is(err, context.Canceled) {
		t.Fatal("la síncrona cortada no falló por el corte", err)
	}
	if err := <-activada; err != nil {
		t.Fatal(err)
	}
	select {
	case <-llamo:
		t.Fatal("la síncrona cortada llamó a Synapse")
	default:
	}
	comprobarFila(t, h, "alice", "tras el corte", filaEsperada{"active", 89, true})
	if err := puertaSinEsperar(ctx, t, st, "alice"); err != nil {
		t.Fatal("la marca deshecha no devolvió la puerta", err)
	}
}

// esperarCerrojoDelCiclo espera a que alguien esté esperando un cerrojo
// consultivo en la base de la prueba: el del ciclo, que es el único que toman
// estas órdenes.
func esperarCerrojoDelCiclo(ctx context.Context, t *testing.T, h *pgtest.Harness) {
	t.Helper()
	for {
		var esperando bool
		err := h.Pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks l JOIN pg_database d ON d.oid=l.database
 WHERE l.locktype='advisory' AND NOT l.granted AND d.datname=current_database())`).Scan(&esperando)
		})
		if err != nil {
			t.Fatal(err)
		}
		if esperando {
			return
		}
		select {
		case <-time.After(10 * time.Millisecond):
		case <-ctx.Done():
			t.Fatal("la síncrona no llegó a esperar el cerrojo del ciclo", ctx.Err())
		}
	}
}
