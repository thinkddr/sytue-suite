// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/keycrypto"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// La retirada de una organización (quitar a alguien, suspenderla o fusionarla)
// se marca antes de llamar a Synapse, como la de la cuenta, y lo demás se retira
// al confirmar: sus consentimientos nativos y sus autoridades en esa
// organización. Si Sytue ID la espera para decidir y Synapse no la aplica, la
// marca se deshace; si ya está decidida (el outbox), se queda. Y como en la
// cuenta, deshacer nunca pisa una orden más nueva ni se lleva una retirada
// decidida que se dio por entregada sobre la marca.
//
// Y dos suspensiones síncronas de la cuenta que fallan seguidas vuelven a lo que
// había antes de la primera (Rooms 0089), y una que llegó a cerrar la cuenta en
// Synapse la vuelve a abrir antes de deshacerse, o se queda si no puede.

// filaDeOrganizacion lee el espejo del paso de subject por la organización.
func filaDeOrganizacion(t *testing.T, h *pgtest.Harness, tenant, subject string) filaEsperada {
	t.Helper()
	var f filaEsperada
	err := h.Pool.InTenantTx(tenantCtx(tenant), func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(), `SELECT status,version,applied FROM matrix_tenant_access WHERE tenant=$1 AND subject=$2`, tenant, subject).
			Scan(&f.status, &f.version, &f.applied)
	})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func comprobarOrganizacion(t *testing.T, h *pgtest.Harness, tenant, subject, cuando string, quiero filaEsperada) {
	t.Helper()
	if got := filaDeOrganizacion(t, h, tenant, subject); got != quiero {
		t.Fatalf("%s: el espejo de %s está en %+v; quiero %+v", cuando, tenant, got, quiero)
	}
}

// contarConsentimientos cuenta los consentimientos nativos de subject en tenant.
func contarConsentimientos(t *testing.T, h *pgtest.Harness, tenant, subject string) int {
	t.Helper()
	var n int
	err := h.Pool.InMaintenanceTx(t.Context(), func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(), `SELECT count(*) FROM matrix_native_consents WHERE tenant=$1 AND subject=$2`, tenant, subject).Scan(&n)
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Quitar a alguien de una organización con Synapse caído: la síncrona deshace su
// marca y no se ha llevado nada; la puerta vuelve a abrir en el acto, sin esperar
// la compensación. La del outbox se queda marcada y negando, y tampoco se lleva
// nada hasta que Synapse la aplica en el reintento.
func TestRetiradaSincronaDeOrganizacionFallidaSeDeshace(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, testCipher(t))
	gate := &matrixGate{}
	st.SetMatrixGate(gate)
	acme := tenantCtx("acme")
	bien := func(context.Context) error { return nil }
	if err := st.ApplyMatrixTenantAccess(acme, "alice", "active", 10, store.OrdenDecidida, bien); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateMatrixNativeConsentForIdentity(acme, "alice", "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM", "drive", storage.IsolatedIdentity); err != nil {
		t.Fatal(err)
	}

	falla := errors.New("synapse no contesta")
	gate.err = falla
	if err := st.ApplyMatrixTenantAccess(acme, "alice", "removed", 11, store.OrdenSincrona, bien); !errors.Is(err, falla) {
		t.Fatal("el fallo de Synapse no llegó a Sytue ID", err)
	}
	if len(gate.storageRevocations) != 1 {
		t.Fatal("la retirada síncrona no llamó a Synapse una vez", gate.storageRevocations)
	}
	comprobarOrganizacion(t, h, "acme", "alice", "tras la síncrona fallida", filaEsperada{"active", 10, true})
	if err := st.MatrixActorAllowed(acme, "alice"); err != nil {
		t.Fatal("la marca deshecha no devolvió la puerta", err)
	}
	if n := contarConsentimientos(t, h, "acme", "alice"); n != 1 {
		t.Fatal("la síncrona fallida se llevó los consentimientos", n)
	}

	if err := st.ApplyMatrixTenantAccess(acme, "alice", "removed", 12, store.OrdenDecidida, bien); !errors.Is(err, falla) {
		t.Fatal("el fallo de Synapse no llegó al outbox", err)
	}
	comprobarOrganizacion(t, h, "acme", "alice", "tras la del outbox fallida", filaEsperada{"removed", 12, false})
	if err := st.MatrixActorAllowed(acme, "alice"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("la retirada del outbox fallida abrió la puerta", err)
	}
	if n := contarConsentimientos(t, h, "acme", "alice"); n != 1 {
		t.Fatal("la retirada sin aplicar se llevó los consentimientos", n)
	}

	gate.err = nil
	if err := st.ApplyMatrixTenantAccess(acme, "alice", "removed", 12, store.OrdenDecidida, bien); err != nil {
		t.Fatal(err)
	}
	comprobarOrganizacion(t, h, "acme", "alice", "tras el reintento", filaEsperada{"removed", 12, true})
	if n := contarConsentimientos(t, h, "acme", "alice"); n != 0 {
		t.Fatal("la retirada aplicada no se llevó los consentimientos", n)
	}
}

// Lo que se custodia de una organización: la autoridad de sus raíces se revoca
// solo cuando Synapse aplica la retirada, y los envoltorios de recuperación de
// sus cuentas de producto no se borran nunca al quitar a alguien de ella (antes
// la marca los intentaba borrar sin verlos, y moverlo a la confirmación los
// borraría de verdad: eso lo decide el dueño).
func TestRetiradaDeOrganizacionFallidaConservaLoCustodiado(t *testing.T) {
	t.Parallel()
	for _, caso := range []struct {
		nombre string
		origen store.OrigenOrden
	}{
		{"síncrona", store.OrdenSincrona},
		{"decidida", store.OrdenDecidida},
	} {
		origen := caso.origen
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
			drive := store.MatrixRecoveryAccount{Tenant: f.scope.Tenant, Product: "drive"}
			if _, err := custodia.PutMatrixRecoveryWrapper(ctx, f.scope.Subject, drive, "password", "", "k1", []byte(`{"v":1,"kind":"password","key_id":"k1","tag":"drive"}`)); err != nil {
				t.Fatal(err)
			}
			envoltorios := func(cuando string) {
				t.Helper()
				if rows, _, err := custodia.MatrixRecoveryWrappers(ctx, f.scope.Subject, drive); err != nil || len(rows) != 1 {
					t.Fatalf("%s: los envoltorios no siguen (%d, %v)", cuando, len(rows), err)
				}
			}

			caido := errors.New("synapse contesta 409")
			f.gate.err = caido
			if err := f.st.ApplyMatrixTenantAccess(ctx, f.scope.Subject, "removed", 5, origen, func(context.Context) error { return nil }); !errors.Is(err, caido) {
				t.Fatal("el fallo de Synapse no llegó a quien manda la retirada", err)
			}
			if generation, status := estadoDeLaAutoridad(t, f); generation != 1 || status != "active" {
				t.Fatalf("la retirada sin aplicar revocó la autoridad (%d/%s)", generation, status)
			}
			envoltorios("con la retirada pendiente o deshecha")

			f.gate.err = nil
			if origen == store.OrdenSincrona {
				if _, err := f.st.MatrixStorageAuthority(ctx, f.scope.Subject, f.scope.Product); err != nil {
					t.Fatal("la síncrona deshecha no devolvió la autoridad sin esperar la compensación", err)
				}
				return
			}
			if err := f.st.ApplyMatrixTenantAccess(ctx, f.scope.Subject, "removed", 5, origen, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			if generation, status := estadoDeLaAutoridad(t, f); generation != 2 || status != "revoked" {
				t.Fatalf("la retirada aplicada no revocó la autoridad (%d/%s)", generation, status)
			}
			envoltorios("con la retirada aplicada")
		})
	}
}

// Una retirada decidida más vieja (la del outbox) llega mientras una síncrona
// más nueva de la misma organización llama a Synapse. Cede ante la marca y
// Rooms contesta que sí: el outbox la da por entregada. Cuando Synapse falla para
// la síncrona, su marca ya no se deshace: la retirada decidida se iría con ella.
func TestRetiradaDecididaDeOrganizacionQueCedeSobreUnaSincronaNoSePierde(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	dentro, suelta := make(chan struct{}), make(chan struct{})
	gate := &matrixGate{retirando: func() {
		close(dentro)
		<-suelta
	}}
	st.SetMatrixGate(gate)
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 10*time.Second)
	defer cancel()
	bien := func(context.Context) error { return nil }
	if err := st.ApplyMatrixTenantAccess(ctx, "alice", "active", 10, store.OrdenDecidida, bien); err != nil {
		t.Fatal(err)
	}

	falla := errors.New("synapse no contesta")
	sincrona := make(chan error, 1)
	go func() { sincrona <- st.ApplyMatrixTenantAccess(ctx, "alice", "removed", 12, store.OrdenSincrona, bien) }()
	select {
	case <-dentro:
	case <-ctx.Done():
		t.Fatal("la síncrona no llegó a llamar a Synapse", ctx.Err())
	}

	if err := st.ApplyMatrixTenantAccess(ctx, "alice", "removed", 11, store.OrdenDecidida, bien); err != nil {
		t.Fatal("la retirada decidida que cede no contestó que sí", err)
	}
	gate.err = falla
	close(suelta)
	if err := <-sincrona; !errors.Is(err, falla) {
		t.Fatal("el fallo de Synapse no llegó a Sytue ID", err)
	}
	comprobarOrganizacion(t, h, "acme", "alice", "tras el fallo de la síncrona", filaEsperada{"removed", 12, false})
	if err := st.MatrixActorAllowed(ctx, "alice"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("deshacer la síncrona abrió la puerta sobre la retirada decidida", err)
	}
}

// Dos suspensiones síncronas de la cuenta, la 91 y la 92, fallan seguidas. La
// 92 se marca mientras la 91 llama a Synapse y guarda la marca de la 91 como la
// fila a la que vuelve. Cuando la 91 se deshace, la 92 ya está encima: la 91 se
// salta y la 92 pasa a volver a lo de antes de las dos. Al deshacerse la 92, el
// espejo vuelve a la 90 activa, no a una marca que ya nadie va a deshacer.
func TestDosSuspensionesSincronasFallidasVuelvenALaDeAntes(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	st.SetMatrixGate(&matrixGate{})
	ctx, cancel := context.WithTimeout(tenantCtx("acme"), 20*time.Second)
	defer cancel()
	if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 90, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}

	falla := errors.New("synapse no contesta")
	primera, segunda := nuevoRemotoParado(), nuevoRemotoParado()
	defer primera.soltar()
	defer segunda.soltar()
	a, b := make(chan error, 1), make(chan error, 1)
	go func() {
		a <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 91, store.OrdenSincrona, fallaAlSoltar(primera, falla))
	}()
	primera.esperarDentro(ctx, t)
	go func() {
		b <- st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 92, store.OrdenSincrona, fallaAlSoltar(segunda, falla))
	}()
	esperarVersion(ctx, t, h, "alice", 92, "la segunda no se marcó mientras la primera llamaba")
	// La marca y el cerrojo son dos transacciones: ver la 92 marcada no dice que
	// ya espere el cerrojo. Si se suelta la primera antes, deshacer la 91 puede
	// tomarlo primero, y luego no queda nadie esperando que comprobar.
	esperarCerrojoDelCiclo(ctx, t, h)

	// La 91 falla; la 92, que esperaba el cerrojo del ciclo, llama, y deshacer
	// la 91 espera a que termine.
	primera.soltar()
	segunda.esperarDentro(ctx, t)
	esperarCerrojoDelCiclo(ctx, t, h)
	segunda.soltar()
	if err := <-a; !errors.Is(err, falla) {
		t.Fatal("el fallo de la primera no llegó a Sytue ID", err)
	}
	if err := <-b; !errors.Is(err, falla) {
		t.Fatal("el fallo de la segunda no llegó a Sytue ID", err)
	}
	comprobarFila(t, h, "alice", "tras las dos", filaEsperada{"active", 90, true})
	if err := puertaSinEsperar(ctx, t, st, "alice"); err != nil {
		t.Fatal("las dos marcas deshechas no devolvieron la puerta", err)
	}
}

// synapseDeCuentas es el cliente de Synapse que sabe abrir y cerrar la cuenta
// humana, con un fallo para la apertura.
type synapseDeCuentas struct {
	matrixGate
	abrir    error
	abiertas int
	cerradas int
}

func (s *synapseDeCuentas) AbrirCuentaHumana(context.Context, string) error {
	s.abiertas++
	return s.abrir
}

func (s *synapseDeCuentas) CerrarCuentaHumana(context.Context, string) error {
	s.cerradas++
	return nil
}

// Una suspensión síncrona que llegó a cerrar la cuenta en Synapse y falló
// después (al cerrar sus sesiones, por ejemplo) la vuelve a abrir antes de
// deshacer su marca: el espejo y Synapse vuelven a estar de acuerdo. Si abrirla
// también falla, la marca se queda negando, cerrada en los dos sitios, hasta la
// compensación de Sytue ID. Una que no llegó a cerrarla no abre nada.
func TestSuspensionSincronaQueCerroSynapseLoVuelveAAbrir(t *testing.T) {
	t.Parallel()
	falla := errors.New("synapse no cierra las sesiones")
	for _, caso := range []struct {
		nombre   string
		cerro    bool
		abrir    error
		fila     filaEsperada
		abiertas int
	}{
		{"cerró y vuelve a abrir", true, nil, filaEsperada{"active", 90, true}, 1},
		{"cerró y no puede abrir", true, errors.New("synapse no abre"), filaEsperada{"suspended", 91, false}, 1},
		{"no llegó a cerrar", false, nil, filaEsperada{"active", 90, true}, 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			st := store.New(h.Pool, nil)
			synapse := &synapseDeCuentas{abrir: caso.abrir}
			st.SetMatrixGate(synapse)
			ctx := tenantCtx("acme")
			if err := st.ApplyMatrixAccountAccess(ctx, "alice", "active", 90, store.OrdenDecidida, func(context.Context) error { return nil }); err != nil {
				t.Fatal(err)
			}
			suspender := func(ctx context.Context) error {
				if caso.cerro {
					domain.AnotarCierreEnSynapse(ctx)
				}
				return falla
			}
			if err := st.ApplyMatrixAccountAccess(ctx, "alice", "suspended", 91, store.OrdenSincrona, suspender); !errors.Is(err, falla) {
				t.Fatal("el fallo de Synapse no llegó a Sytue ID", err)
			}
			comprobarFila(t, h, "alice", "tras el fallo", caso.fila)
			if synapse.abiertas != caso.abiertas || synapse.cerradas != 0 {
				t.Fatalf("abrió %d veces y volvió a cerrar %d; quiero %d y 0", synapse.abiertas, synapse.cerradas, caso.abiertas)
			}
		})
	}
}
