// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/keycrypto"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// Las órdenes del ciclo de vida de Matrix llaman a Synapse (o a Sytue ID, para
// probar una activación) sin la fila del espejo tomada para escribir (R2), y con
// eso no pierden ninguna de sus garantías: una retirada niega en el acto y nunca
// queda aplicada sin haberse aplicado, una revocación posterior gana a una
// activación anterior aunque terminen en otro orden, y un fallo remoto deja la
// orden ya decidida para el reintento. La fila solo queda sostenida para las réplicas
// anteriores a R2 (FOR UPDATE), que durante un despliegue gradual esperan a que
// la llamada termine en vez de llamar a la vez.

// remotoParado es una llamada remota que se queda dentro hasta que la prueba la
// suelta: entro se cierra al entrar, y soltar la deja contestar.
type remotoParado struct {
	entro  chan struct{}
	suelta chan struct{}
	una    sync.Once
	dentro sync.Once
}

func nuevoRemotoParado() *remotoParado {
	return &remotoParado{entro: make(chan struct{}), suelta: make(chan struct{})}
}

func (r *remotoParado) llamar(ctx context.Context) error {
	r.dentro.Do(func() { close(r.entro) })
	select {
	case <-r.suelta:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *remotoParado) soltar() { r.una.Do(func() { close(r.suelta) }) }

func (r *remotoParado) esperarDentro(ctx context.Context, t *testing.T) {
	t.Helper()
	select {
	case <-r.entro:
	case <-ctx.Done():
		t.Fatal("la llamada remota no llegó a empezar", ctx.Err())
	}
}

// filaDelEspejo lee el espejo de la cuenta entera.
func filaDelEspejo(t *testing.T, h *pgtest.Harness, subject string) (string, int64, bool) {
	t.Helper()
	var status string
	var version int64
	var applied bool
	err := h.Pool.InMaintenanceTx(t.Context(), func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(), `SELECT status,version,applied FROM matrix_identity_access WHERE subject=$1`, subject).Scan(&status, &version, &applied)
	})
	if err != nil {
		t.Fatal(err)
	}
	return status, version, applied
}

// tomarSinEsperar intenta tomar la fila del espejo de la cuenta y, con tenant, la
// de esa organización, con el cerrojo de la puerta y de la marca (FOR NO KEY
// UPDATE) y NOWAIT: falla en el acto si alguien la tiene tomada para escribir.
func tomarSinEsperar(t *testing.T, h *pgtest.Harness, subject, tenant string) error {
	t.Helper()
	return tomarFilasSinEsperar(t, h, subject, tenant, "FOR NO KEY UPDATE")
}

// replicaAnteriorEspera dice si una réplica anterior a R2, que tomaba con FOR
// UPDATE la fila de la cuenta (o, con tenant, la de la organización) para
// aplicar una orden entera, tendría que esperar: con NOWAIT, falla en el acto
// con lock_not_available.
func replicaAnteriorEspera(t *testing.T, h *pgtest.Harness, subject, tenant string) bool {
	t.Helper()
	err := tomarFilaSinEsperar(t, h, subject, tenant, "FOR UPDATE")
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
		t.Fatal(err)
	}
	return true
}

func tomarFilasSinEsperar(t *testing.T, h *pgtest.Harness, subject, tenant, cerrojo string) error {
	t.Helper()
	if err := tomarFilaSinEsperar(t, h, subject, "", cerrojo); err != nil || tenant == "" {
		return err
	}
	return tomarFilaSinEsperar(t, h, subject, tenant, cerrojo)
}

// tomarFilaSinEsperar toma con NOWAIT la fila de la cuenta o, con tenant, la de
// esa organización.
func tomarFilaSinEsperar(t *testing.T, h *pgtest.Harness, subject, tenant, cerrojo string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	return h.Pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var locked string
		if tenant == "" {
			return tx.QueryRow(ctx, `SELECT subject FROM matrix_identity_access WHERE subject=$1 `+cerrojo+` NOWAIT`, subject).Scan(&locked)
		}
		if err := pg.SetTenant(ctx, tx, tenant); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT subject FROM matrix_tenant_access WHERE tenant=$1 AND subject=$2 `+cerrojo+` NOWAIT`, tenant, subject).Scan(&locked)
	})
}

// puertaSinEsperar pasa por la puerta (WithMatrixIdentity) con un plazo corto: si
// esperara un cerrojo, saldría por plazo y no por lo que diga el espejo.
func puertaSinEsperar(ctx context.Context, t *testing.T, st *store.Store, subject string) error {
	t.Helper()
	quick, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return st.WithMatrixIdentity(quick, subject, func(context.Context) error { return nil })
}

// La retirada de la cuenta: mientras Synapse contesta, la fila se puede tomar, la
// puerta niega en el acto (ya está marcada: denegada y sin aplicar) y solo al
// terminar queda aplicada.
func TestRetiradaDeCuentaLlamaASynapseSinLaFilaTomada(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	synapse := nuevoRemotoParado()
	defer synapse.soltar()
	hecho := make(chan error, 1)
	go func() {
		hecho <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 30, store.OrdenDecidida, synapse.llamar)
	}()
	synapse.esperarDentro(ctx, t)

	if err := tomarSinEsperar(t, h, "alice", ""); err != nil {
		t.Fatal("la fila de la identidad sigue tomada durante la llamada a Synapse", err)
	}
	if !replicaAnteriorEspera(t, h, "alice", "") {
		t.Fatal("una réplica anterior a R2 puede llamar a Synapse a la vez que la retirada")
	}
	if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la puerta no niega en el acto durante la retirada", err)
	}
	if status, version, applied := filaDelEspejo(t, h, "alice"); status != "suspended" || version != 30 || applied {
		t.Fatal("la retirada no quedó marcada como pendiente", status, version, applied)
	}

	synapse.soltar()
	if err := <-hecho; err != nil {
		t.Fatal(err)
	}
	if status, version, applied := filaDelEspejo(t, h, "alice"); status != "suspended" || version != 30 || !applied {
		t.Fatal("la retirada no quedó aplicada", status, version, applied)
	}
}

// La activación de la cuenta: mientras Synapse contesta, la fila se puede tomar y
// la puerta sigue negando (la activación no se marca: el espejo sigue denegado
// hasta que Synapse confirme). Al confirmar, abre.
func TestActivacionDeCuentaSigueDenegadaHastaQueSynapseConfirma(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 40, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	synapse := nuevoRemotoParado()
	defer synapse.soltar()
	hecho := make(chan error, 1)
	go func() {
		hecho <- st.ApplyMatrixAccountAccess(ctx, "alice", "active", 41, store.OrdenDecidida, synapse.llamar)
	}()
	synapse.esperarDentro(ctx, t)

	if err := tomarSinEsperar(t, h, "alice", ""); err != nil {
		t.Fatal("la fila de la identidad sigue tomada durante la activación", err)
	}
	if !replicaAnteriorEspera(t, h, "alice", "") {
		t.Fatal("una réplica anterior a R2 puede llamar a Synapse a la vez que la activación")
	}
	if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la puerta abrió antes de que Synapse confirmara la activación", err)
	}

	synapse.soltar()
	if err := <-hecho; err != nil {
		t.Fatal(err)
	}
	if err := puertaSinEsperar(ctx, t, st, "alice"); err != nil {
		t.Fatal("la activación confirmada no abrió la puerta", err)
	}
	if status, version, applied := filaDelEspejo(t, h, "alice"); status != "active" || version != 41 || !applied {
		t.Fatal("la activación no quedó confirmada", status, version, applied)
	}
}

// La revocación 52 entra mientras la activación 51 está llamando a Synapse. Se
// marca en el acto (la puerta ya niega), pero no llama hasta que la activación
// termina; la activación no confirma encima, y Synapse recibe primero la
// activación y después la revocación, que es la que manda.
func TestRevocacionQueEntraDuranteLaActivacionNoSePisa(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 50, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var aSynapse []string
	anotar := func(estado string) {
		mu.Lock()
		defer mu.Unlock()
		aSynapse = append(aSynapse, estado)
	}
	llamadas := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), aSynapse...)
	}

	activacion := nuevoRemotoParado()
	defer activacion.soltar()
	activada := make(chan error, 1)
	go func() {
		activada <- st.ApplyMatrixAccountAccess(ctx, "alice", "active", 51, store.OrdenDecidida, func(ctx context.Context) error {
			anotar("active")
			return activacion.llamar(ctx)
		})
	}()
	activacion.esperarDentro(ctx, t)

	revocada := make(chan error, 1)
	go func() {
		revocada <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 52, store.OrdenDecidida, func(context.Context) error {
			anotar("suspended")
			return nil
		})
	}()
	// La revocación se marca sin esperar a la activación.
	for {
		if _, version, _ := filaDelEspejo(t, h, "alice"); version == 52 {
			break
		}
		select {
		case <-time.After(10 * time.Millisecond):
		case <-ctx.Done():
			t.Fatal("la revocación no se marcó mientras la activación llamaba", ctx.Err())
		}
	}
	if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la puerta no niega con la revocación marcada", err)
	}
	// Y no llama a Synapse mientras la activación sigue dentro.
	time.Sleep(200 * time.Millisecond)
	if got := llamadas(); len(got) != 1 || got[0] != "active" {
		t.Fatal("la revocación llamó a Synapse con la activación aún dentro", got)
	}

	activacion.soltar()
	if err := <-activada; err != nil {
		t.Fatal(err)
	}
	if err := <-revocada; err != nil {
		t.Fatal(err)
	}
	if got := llamadas(); len(got) != 2 || got[0] != "active" || got[1] != "suspended" {
		t.Fatal("Synapse no recibió la revocación después de la activación", got)
	}
	if status, version, applied := filaDelEspejo(t, h, "alice"); status != "suspended" || version != 52 || !applied {
		t.Fatal("la activación anterior pisó a la revocación posterior", status, version, applied)
	}
	if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la puerta abrió tras la revocación posterior", err)
	}
}

// Un fallo de Synapse no confirma nada: la retirada ya decidida (la del outbox)
// queda denegada y pendiente (la puerta sigue negando), y su reintento la
// termina; la activación que falla deja el espejo denegado, y su reintento abre.
// Lo de una retirada síncrona, en matrix_lifecycle_sincrona_integration_test.go.
func TestFalloDeSynapseDejaLaOrdenParaElReintento(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx := tenantCtx("acme")
	caido := errors.New("synapse no contesta")
	falla := func(context.Context) error { return caido }
	bien := func(context.Context) error { return nil }

	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 80, store.OrdenDecidida, falla); !errors.Is(err, caido) {
		t.Fatal("el fallo de Synapse no llegó a quien manda la retirada", err)
	}
	if status, version, applied := filaDelEspejo(t, h, "alice"); status != "suspended" || version != 80 || applied {
		t.Fatal("la retirada fallida no quedó pendiente", status, version, applied)
	}
	if err := puertaSinEsperar(ctx, t, st, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la retirada pendiente no niega", err)
	}
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 80, store.OrdenDecidida, bien); err != nil {
		t.Fatal(err)
	}
	if _, _, applied := filaDelEspejo(t, h, "alice"); !applied {
		t.Fatal("el reintento no terminó la retirada")
	}

	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 81, store.OrdenDecidida, falla); !errors.Is(err, caido) {
		t.Fatal("el fallo de Synapse no llegó a quien manda la activación", err)
	}
	if status, version, _ := filaDelEspejo(t, h, "alice"); status != "suspended" || version != 80 {
		t.Fatal("la activación fallida tocó el espejo", status, version)
	}
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 81, store.OrdenDecidida, bien); err != nil {
		t.Fatal(err)
	}
	if err := puertaSinEsperar(ctx, t, st, "alice"); err != nil {
		t.Fatal("el reintento de la activación no abrió", err)
	}
}

// La activación en una organización prueba contra Sytue ID sin la fila de esa
// organización tomada; hasta que la prueba vuelve, la organización sigue negada.
func TestActivacionDeOrganizacionPruebaSinLaFilaTomada(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	if err := st.ApplyMatrixTenantAccess(ctx, "alice", "removed", 60, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	prueba := nuevoRemotoParado()
	defer prueba.soltar()
	hecho := make(chan error, 1)
	go func() {
		hecho <- st.ApplyMatrixTenantAccess(ctx, "alice", "active", 61, store.OrdenDecidida, prueba.llamar)
	}()
	prueba.esperarDentro(ctx, t)

	if err := tomarSinEsperar(t, h, "alice", "acme"); err != nil {
		t.Fatal("la fila de la organización sigue tomada durante la prueba", err)
	}
	if !replicaAnteriorEspera(t, h, "alice", "acme") {
		t.Fatal("una réplica anterior a R2 puede tocar la organización a la vez que la prueba")
	}
	if err := st.MatrixActorAllowed(ctx, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la organización abrió antes de que la prueba volviera", err)
	}

	prueba.soltar()
	if err := <-hecho; err != nil {
		t.Fatal(err)
	}
	if err := st.MatrixActorAllowed(ctx, "alice"); err != nil {
		t.Fatal("la activación probada no abrió la organización", err)
	}
}

// La retirada de las cuentas de almacenamiento de una organización llama a
// Synapse sin las filas de la identidad ni de la organización tomadas. Una
// activación más nueva de esa organización que llega mientras tanto no se
// confirma hasta que la retirada termina de llamar: no la adelanta.
func TestRetiradaDeAlmacenamientoSinLasFilasTomadas(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	gate := &matrixGate{}
	synapse := nuevoRemotoParado()
	defer synapse.soltar()
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	gate.retirando = func() { _ = synapse.llamar(ctx) }
	st.SetMatrixGate(gate)

	retirada := make(chan error, 1)
	go func() {
		retirada <- st.ApplyMatrixTenantAccess(ctx, "alice", "removed", 70, store.OrdenDecidida, func(context.Context) error { return nil })
	}()
	synapse.esperarDentro(ctx, t)

	if err := tomarSinEsperar(t, h, "alice", "acme"); err != nil {
		t.Fatal("las filas siguen tomadas durante la retirada de almacenamiento", err)
	}
	if !replicaAnteriorEspera(t, h, "alice", "") || !replicaAnteriorEspera(t, h, "alice", "acme") {
		t.Fatal("una réplica anterior a R2 puede llamar a Synapse a la vez que la retirada de almacenamiento")
	}
	if err := st.MatrixActorAllowed(ctx, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la organización no niega durante la retirada", err)
	}

	activada := make(chan error, 1)
	go func() {
		activada <- st.ApplyMatrixTenantAccess(ctx, "alice", "active", 71, store.OrdenDecidida, func(context.Context) error { return nil })
	}()
	time.Sleep(200 * time.Millisecond)
	if err := st.MatrixActorAllowed(ctx, "alice"); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("la activación se confirmó con la retirada aún llamando a Synapse", err)
	}

	synapse.soltar()
	if err := <-retirada; err != nil {
		t.Fatal(err)
	}
	if err := <-activada; err != nil {
		t.Fatal(err)
	}
	if err := st.MatrixActorAllowed(ctx, "alice"); err != nil {
		t.Fatal("la activación más nueva no abrió la organización", err)
	}
	if len(gate.storageRevocations) != 1 || gate.storageRevocations[0] != [2]string{"alice", "acme"} {
		t.Fatal("la retirada de almacenamiento no llamó una vez", gate.storageRevocations)
	}
}

// Una retirada de la cuenta que choca con Synapse no se lleva nada de lo que
// Rooms custodia: la clave de recuperación con KEK, los envoltorios de sus
// cuentas de Matrix y la autoridad de sus raíces siguen ahí, porque se retiran
// al confirmar y no al marcar. Antes lo garantizaba que todo iba en una sola
// transacción que se deshacía; ahora, solo dónde está cada DELETE.
//
// Una suspensión que falla se queda marcada si ya estaba decidida (la de una
// baja propia, en su intento directo o desde el outbox) o se deshace si Sytue ID
// la esperaba para decidir; en los dos casos Sytue ID la compensa con una
// activación si la cuenta sigue activa, y la persona recupera todo tal cual. Un
// borrado llega por el outbox y se repite: cuando Synapse sí lo aplica, todo se
// va.
func TestRetiradaFallidaConservaLoCustodiado(t *testing.T) {
	t.Parallel()
	for _, caso := range []struct {
		nombre string
		estado string
		origen store.OrigenOrden
	}{
		{"suspensión decidida", "suspended", store.OrdenDecidida},
		{"suspensión síncrona", "suspended", store.OrdenSincrona},
		{"borrado", "deleted", store.OrdenDecidida},
	} {
		estado, origen := caso.estado, caso.origen
		t.Run(caso.nombre, func(t *testing.T) {
			f := newAuthorityFixture(t)
			ctx := tenantCtx(f.scope.Tenant)
			challenge := f.challenge(t)
			if _, err := f.st.ConfirmMatrixRoot(ctx, f.scope.Subject, f.scope.Product, f.sign(t, challenge.Action)); err != nil {
				t.Fatal(err)
			}
			cipher, err := keycrypto.New(bytes.Repeat([]byte{9}, keycrypto.KeyLen))
			if err != nil {
				t.Fatal(err)
			}
			custodia := store.New(f.h.Pool, cipher)
			const clave = "EsT3 4kza y1Xs efFA tKyi HVwT kdEP 4UEk rvNr dFvy 8nGq AkqP"
			drive := store.MatrixRecoveryAccount{Tenant: f.scope.Tenant, Product: "drive"}
			if err := custodia.PutMatrixRecoveryKey(ctx, f.scope.Subject, clave); err != nil {
				t.Fatal(err)
			}
			if _, err := custodia.PutMatrixRecoveryWrapper(ctx, f.scope.Subject, drive, "password", "", "k1", []byte(`{"v":1,"kind":"password","key_id":"k1","tag":"drive"}`)); err != nil {
				t.Fatal(err)
			}
			sigue := func(cuando string) {
				t.Helper()
				if got, err := custodia.MatrixRecoveryKey(ctx, f.scope.Subject); err != nil || got != clave {
					t.Fatalf("%s: la clave de recuperación no sigue (%q, %v)", cuando, got, err)
				}
				if rows, _, err := custodia.MatrixRecoveryWrappers(ctx, f.scope.Subject, drive); err != nil || len(rows) != 1 {
					t.Fatalf("%s: los envoltorios no siguen (%d, %v)", cuando, len(rows), err)
				}
				if generation, status := estadoDeLaAutoridad(t, f); generation != 1 || status != "active" {
					t.Fatalf("%s: la autoridad no sigue activa (%d/%s)", cuando, generation, status)
				}
			}

			caido := errors.New("synapse contesta 409")
			if err := f.st.ApplyMatrixAccountAccess(ctx, f.scope.Subject, estado, 5, origen, func(context.Context) error { return caido }); !errors.Is(err, caido) {
				t.Fatal("el fallo de Synapse no llegó a quien manda la retirada", err)
			}
			if status, version, _ := filaDelEspejo(t, f.h, f.scope.Subject); (origen == store.OrdenSincrona) != (status == "active") || (origen == store.OrdenDecidida && version != 5) {
				t.Fatalf("tras el fallo, el espejo está en %s %d", status, version)
			}
			sigue("con la retirada pendiente o deshecha")

			if estado == "suspended" {
				if err := f.st.ApplyMatrixAccountAccess(ctx, f.scope.Subject, "active", 6, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
					t.Fatal(err)
				}
				sigue("tras la activación que compensa")
				if _, err := f.st.MatrixStorageAuthority(ctx, f.scope.Subject, f.scope.Product); err != nil {
					t.Fatal("la activación que compensa no devolvió la autoridad", err)
				}
				return
			}
			if err := f.st.ApplyMatrixAccountAccess(ctx, f.scope.Subject, "deleted", 5, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			if _, err := custodia.MatrixRecoveryKey(ctx, f.scope.Subject); !errors.Is(err, domain.ErrNotFound) {
				t.Fatal("el borrado aplicado no se llevó la clave de recuperación", err)
			}
			if rows, _, _ := custodia.MatrixRecoveryWrappers(ctx, f.scope.Subject, drive); len(rows) != 0 {
				t.Fatal("el borrado aplicado no se llevó los envoltorios", len(rows))
			}
			if _, status := estadoDeLaAutoridad(t, f); status != "revoked" {
				t.Fatal("el borrado aplicado no revocó la autoridad", status)
			}
		})
	}
}

// estadoDeLaAutoridad lee la generación y el estado de la autoridad del ámbito
// de la prueba.
func estadoDeLaAutoridad(t *testing.T, f *authorityFixture) (int64, string) {
	t.Helper()
	ctx := tenantCtx(f.scope.Tenant)
	var generation int64
	var status string
	err := f.h.Pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if err := pg.SetTenant(ctx, tx, f.scope.Tenant); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT set_config('app.matrix_authority_owner',$1,true),set_config('app.matrix_authority_product',$2,true)`, f.scope.Subject, f.scope.Product); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT generation,status FROM matrix_storage_authorities WHERE tenant=$1 AND subject=$2 AND product=$3`, f.scope.Tenant, f.scope.Subject, f.scope.Product).Scan(&generation, &status)
	})
	if err != nil {
		t.Fatal(err)
	}
	return generation, status
}
