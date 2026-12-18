// SPDX-License-Identifier: Apache-2.0
//go:build linux

package ajustes

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type ledgerFixture struct {
	mu             sync.Mutex
	own            registroTrabajoBroker
	operations     int
	foreign        int
	foreignDiscard bool
	starts         int
}

func (l *ledgerFixture) reply(action string, p pedidoTrabajoBroker) *registroTrabajoBroker {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch action {
	case "iniciar":
		if l.own.Desecho != "" && !l.own.DesechoAplicado {
			return &registroTrabajoBroker{}
		}
		l.operations++
		l.starts++
	case "terminar":
		if !p.Fallo {
			l.operations--
			if *p.Pendientes > l.own.Pendientes {
				l.own.Pendientes = *p.Pendientes
			}
		}
	case "reconciliar":
		l.operations = 0
		l.own.Pendientes = *p.Pendientes
	case "desechar":
		if l.own.Pendientes > 0 || l.operations > 0 {
			l.own.Desecho = "55555555555555555555555555555555"
			l.own.DesechoAplicado = false
		}
		l.foreignDiscard = l.foreign > 0
	case "confirmar-desecho":
		l.own.Pendientes = 0
		l.operations = 0
		l.own.DesechoAplicado = true
		l.own.DesechoAvisado = false
	}
	l.own.Incierto = l.operations > 0 || (l.own.Desecho != "" && !l.own.DesechoAplicado)
	result := l.own
	if (action == "resumir" && p.Ambito == nil) || action == "desechar" {
		result.Pendientes += l.foreign
		result.TodoConDesecho = (l.own.Pendientes == 0 && !l.own.Incierto || l.own.Desecho != "" && !l.own.DesechoAplicado) && (l.foreign == 0 || l.foreignDiscard)
	}
	return &result
}

func engineWorkFixture(t *testing.T) (*TrabajoNativo, storage.Scope, *ledgerFixture) {
	t.Helper()
	ledger := &ledgerFixture{}
	work, scope, _ := nativeWorkFixture(t, ledger.reply)
	return work, scope, ledger
}

func TestNativeLeaseAppliesDurableTombstoneBeforeFirstWALAccess(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	ledger.own = registroTrabajoBroker{Pendientes: 3, Incierto: true, Desecho: "55555555555555555555555555555555"}
	dropped := false
	metadata := MetadatosTrabajoNativo{Contar: func(got storage.Scope, _ bool) (int, error) {
		if got != scope || !dropped {
			t.Fatal("WAL metadata opened before requested cleanup")
		}
		return 0, nil
	}, Desechar: func(_ context.Context, got storage.Scope, _ bool) error {
		if got != scope {
			t.Fatal("discard crossed scope")
		}
		dropped = true
		return nil
	}}
	acquire := work.ArrendamientoPrivado(scope, metadata)
	done, err := acquire(t.Context())
	if err != nil || !dropped || !ledger.own.DesechoAplicado || ledger.starts != 1 {
		t.Fatal("WAL was not gated by cleanup ACK", err)
	}
	done()
}

func TestNativeLeaseFailedCleanupNeverOpensWALOrAcknowledgesZero(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	ledger.own = registroTrabajoBroker{Pendientes: 2, Incierto: true, Desecho: "55555555555555555555555555555555"}
	failure := errors.New("local storage unavailable")
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) { t.Fatal("counted after failed deletion"); return 0, nil }, Desechar: func(context.Context, storage.Scope, bool) error { return failure }}
	if release, err := work.ArrendamientoPrivado(scope, metadata)(t.Context()); release != nil || !errors.Is(err, failure) {
		t.Fatal("failed tombstone applied as zero", err)
	}
	if ledger.starts != 0 || ledger.own.DesechoAplicado || ledger.own.Pendientes != 2 {
		t.Fatal("cleanup failure lost retained work")
	}
}

func TestNativeLeaseNestedReleaseDoesNotWaitForItsOwnSHOrCanceledContext(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) { return 0, nil }, Desechar: func(context.Context, storage.Scope, bool) error { t.Fatal("implicit discard"); return nil }}
	acquire := work.ArrendamientoPrivado(scope, metadata)
	ctx, cancel := context.WithCancel(t.Context())
	first, err := acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := acquire(ctx)
	if err != nil {
		first()
		t.Fatal(err)
	}
	cancel()
	finished := make(chan struct{})
	go func() { first(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(250 * time.Millisecond):
		second()
		t.Fatal("nested release tried EX while still holding its own SH")
	}
	second()
	if ledger.operations != 0 || ledger.own.Incierto {
		t.Fatal("canceled parent prevented durable reports")
	}
}

func TestNativeLeaseScanFailureRetainsUnknownWorkUntilVerifiedEX(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	bad := false
	failure := errors.New("metadata scan failed")
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) {
		if bad {
			return 0, failure
		}
		return 0, nil
	}, Desechar: func(context.Context, storage.Scope, bool) error { t.Fatal("implicit discard"); return nil }}
	done, err := work.ArrendamientoPrivado(scope, metadata)(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	bad = true
	done()
	if !ledger.own.Incierto || ledger.operations != 1 {
		t.Fatal("failed report cleared durable dirty state")
	}
	if cierre, err := work.PrepararCierre(t.Context(), []storage.Scope{scope}, metadata, false); cierre != nil || !errors.Is(err, failure) {
		t.Fatal("logout ignored metadata failure", err)
	}
	bad = false
	if err := work.PrepararAmbito(t.Context(), scope, metadata); err != nil || ledger.own.Incierto || ledger.operations != 0 {
		t.Fatal("verified recovery did not reconcile retained work", err)
	}
}

func TestNativeClosePreservesForeignUIDWorkAndRequiresExplicitDiscard(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	ledger.foreign = 4
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) { return 0, nil }, Desechar: func(context.Context, storage.Scope, bool) error {
		t.Fatal("another UID's WAL deleted locally")
		return nil
	}}
	if cierre, err := work.PrepararCierre(t.Context(), []storage.Scope{scope}, metadata, false); cierre != nil || !errors.Is(err, ErrTrabajoNativoPendiente) {
		t.Fatal("foreign pending work was treated as zero", err)
	}
	cierre, err := work.PrepararCierre(t.Context(), []storage.Scope{scope}, metadata, true)
	if err != nil {
		t.Fatal(err)
	}
	defer cierre.Soltar()
	if err := cierre.Desechar(t.Context()); err != nil {
		t.Fatal(err)
	}
	if ledger.foreign != 4 || !ledger.foreignDiscard {
		t.Fatal("discard pretended the other UID applied its tombstone")
	}
}

func TestNativeLeaseInvalidMetadataFailsBeforeBrokerOrWALIO(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	for _, metadata := range []MetadatosTrabajoNativo{{}, {Contar: func(storage.Scope, bool) (int, error) { t.Fatal("invalid callback performed IO"); return 0, nil }}} {
		if done, err := work.ArrendamientoPrivado(scope, metadata)(t.Context()); done != nil || !errors.Is(err, ErrProtocoloTrabajoSesion) {
			t.Fatal("incomplete metadata config admitted WAL", err)
		}
	}
	if ledger.starts != 0 {
		t.Fatal("invalid config started work")
	}
}

func TestNativeLeaseVerifiesAbsenceBeforeTombstoneAcknowledgement(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	ledger.own = registroTrabajoBroker{Pendientes: 2, Incierto: true, Desecho: "55555555555555555555555555555555"}
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) { return 2, nil }, Desechar: func(context.Context, storage.Scope, bool) error { return nil }}
	if release, err := work.ArrendamientoPrivado(scope, metadata)(t.Context()); release != nil || !errors.Is(err, ErrTrabajoNativoPendiente) {
		t.Fatal("partial deletion acknowledged as zero", err)
	}
	if ledger.starts != 0 || ledger.own.DesechoAplicado || ledger.own.Pendientes != 2 {
		t.Fatal("WAL opened despite retained data")
	}
}

func TestNativeLeaseExclusiveRecoveryPreservesActualPendingCount(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	ledger.operations = 1
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) { return 5, nil }, Desechar: func(context.Context, storage.Scope, bool) error {
		t.Fatal("recovery implicitly discarded work")
		return nil
	}}
	if err := work.PrepararAmbito(t.Context(), scope, metadata); err != nil {
		t.Fatal(err)
	}
	if ledger.own.Incierto || ledger.own.Pendientes != 5 {
		t.Fatal("EX recovery fabricated a zero count")
	}
}

// VISTO EN ROJO (2026-12-14), la parte del aviso, pidiendo el descarte en
// PrepararCierre como antes: «una salida que no revocó dejó pedido el descarte
// 55555555555555555555555555555555».
func TestNativeCloseNeverDeletesOwnWALBeforeCredentialCommit(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) { return 3, nil }, Desechar: func(context.Context, storage.Scope, bool) error {
		t.Fatal("prepared close erased WAL before revocation succeeded")
		return nil
	}}
	cierre, err := work.PrepararCierre(t.Context(), []storage.Scope{scope}, metadata, true)
	if err != nil {
		t.Fatal(err)
	}
	cierre.Soltar() // The caller's revocation failed; credentials and files remain.
	if ledger.own.Pendientes != 3 || ledger.own.DesechoAplicado {
		t.Fatal("uncommitted close changed retained work")
	}
	// Tampoco deja el aviso de descarte: nada lo anula, y la primera operación de
	// cualquier app de la cuenta lo aplicaría con la sesión aún abierta.
	if ledger.own.Desecho != "" || ledger.foreignDiscard {
		t.Fatal("una salida que no revocó dejó pedido el descarte", ledger.own.Desecho)
	}
}

// Una salida con «Descartar» que falla al revocar (sin red, que es cuando hay cosas
// sin subir) se abandona con la sesión abierta, y no puede dejar pedido el descarte:
// no hay forma de anularlo, y la siguiente operación de cualquier app de la cuenta
// —también la que cerraba, que se reanuda— lo aplicaba y borraba lo suyo, desde D10
// también el diario de la bóveda. El descarte se pide después de revocar, y el ciclo
// que sigue abierto lo aplica entonces sin volver a abrir la app.
//
// VISTO EN ROJO (2026-12-14), pidiendo el descarte en PrepararCierre como antes:
// «una salida que no revocó borró el trabajo de la app 0 1».
func TestNativeLeaseAppliesLaterDiscardWithoutReopeningTheApplication(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	pending := 0
	deleted := 0
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) { return pending, nil }, Desechar: func(context.Context, storage.Scope, bool) error { pending = 0; deleted++; return nil }}
	acquire := work.ArrendamientoPrivado(scope, metadata)
	done, err := acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	done()
	pending = 3
	cierre, err := work.PrepararCierre(t.Context(), []storage.Scope{scope}, metadata, true)
	if err != nil {
		t.Fatal(err)
	}
	cierre.Soltar() // Credential revocation failed and the old application resumed.
	done, err = acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	done()
	if pending != 3 || deleted != 0 || ledger.own.Desecho != "" {
		t.Fatal("una salida que no revocó borró el trabajo de la app", pending, deleted)
	}
	cierre, err = work.PrepararCierre(t.Context(), []storage.Scope{scope}, metadata, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := cierre.Desechar(t.Context()); err != nil { // Revocó: ya se puede pedir.
		t.Fatal(err)
	}
	cierre.Soltar()
	done, err = acquire(t.Context())
	if err != nil {
		t.Fatal("retained cycle did not apply its authorized tombstone", err)
	}
	if deleted != 1 || !ledger.own.DesechoAplicado || pending != 0 {
		t.Fatal("resumed WAL preceded tombstone ACK")
	}
	done()
}

func TestNativeCloseIndividualSessionDoesNotInventAStorageTenant(t *testing.T) {
	work, _, _ := engineWorkFixture(t)
	metadata := MetadatosTrabajoNativo{Contar: func(storage.Scope, bool) (int, error) {
		t.Fatal("tenant invented for session-only logout")
		return 0, nil
	}, Desechar: func(context.Context, storage.Scope, bool) error { t.Fatal("unbound scope discarded"); return nil }}
	cierre, err := work.PrepararCierre(t.Context(), nil, metadata, false)
	if err != nil {
		t.Fatal(err)
	}
	cierre.Soltar()
}

// diarioAvisado es una app con lo que cualquier intermediario cuenta (`base`, el diario
// de Matrix) y lo que solo cuenta y borra si el intermediario avisa de ello (`boveda`).
type diarioAvisado struct {
	base, boveda int
	contados     []bool
}

func (d *diarioAvisado) metadatos() MetadatosTrabajoNativo {
	return MetadatosTrabajoNativo{Contar: func(_ storage.Scope, avisado bool) (int, error) {
		d.contados = append(d.contados, avisado)
		if avisado {
			return d.base + d.boveda, nil
		}
		return d.base, nil
	}, Desechar: func(_ context.Context, _ storage.Scope, avisado bool) error {
		d.base = 0
		if avisado {
			d.boveda = 0
		}
		return nil
	}}
}

// Con un intermediario anterior a D10 (v4.0.27 a v4.0.32), que no avisa de Drive al
// salir desde otra app, la app no le cuenta su diario de la bóveda: «Descartar» pone el
// aviso de descarte en todo registro con algo pendiente, sin mirar el producto, y Photos
// lo aplicaba borrando subidas de las que nadie había avisado. Le cuenta solo lo que él
// declara que avisa (`counted`), al preparar el ámbito, al informar de cada operación y
// al preparar el cierre.
//
// VISTO EN ROJO (2026-12-14), contando siempre la bóveda como hacía la rama:
// «se contó lo que el intermediario no avisa [true true true]».
func TestNativeWorkCountsOnlyWhatTheBrokerWarnsAbout(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	diario := &diarioAvisado{base: 1, boveda: 2}
	done, err := work.ArrendamientoPrivado(scope, diario.metadatos())(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	done()
	if slices.Contains(diario.contados, true) || ledger.own.Pendientes != 1 {
		t.Fatal("se contó lo que el intermediario no avisa", diario.contados, ledger.own.Pendientes)
	}
	ledger.own.Avisa = true
	diario.contados = nil
	done, err = work.ArrendamientoPrivado(scope, diario.metadatos())(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	done()
	if slices.Contains(diario.contados, false) || ledger.own.Pendientes != 3 {
		t.Fatal("no se contó lo que el intermediario avisa", diario.contados, ledger.own.Pendientes)
	}
	diario.contados = nil
	if _, err := work.PrepararCierre(t.Context(), []storage.Scope{scope}, diario.metadatos(), false); !errors.Is(err, ErrTrabajoNativoPendiente) {
		t.Fatal(err)
	}
	if !slices.Equal(diario.contados, []bool{true}) {
		t.Fatal("el cierre no contó lo que el intermediario avisa", diario.contados)
	}
}

// Al aplicar un aviso de descarte, la app borra lo que esa salida avisó y nada más
// (`discard_counted`): el de un intermediario anterior a D10, o el de una salida que no
// llegó a cerrarse, deja el diario de la bóveda. Lo que queda vuelve a contar enseguida,
// para que la próxima salida avise de ello.
//
// VISTO EN ROJO (2026-12-14), borrando la bóveda con cualquier aviso: «el descarte
// borró lo que no se avisó 0 0»; y sin volver a contar tras confirmar: «… 2 0».
func TestNativeTombstoneDeletesOnlyWhatItWarnedAbout(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	const desecho = "55555555555555555555555555555555"
	ledger.own = registroTrabajoBroker{Pendientes: 3, Incierto: true, Desecho: desecho, Avisa: true}
	diario := &diarioAvisado{base: 1, boveda: 2}
	if err := work.PrepararAmbito(t.Context(), scope, diario.metadatos()); err != nil {
		t.Fatal(err)
	}
	if diario.base != 0 || diario.boveda != 2 || ledger.own.Pendientes != 2 || !ledger.own.DesechoAplicado {
		t.Fatal("el descarte borró lo que no se avisó", diario.boveda, ledger.own.Pendientes)
	}
	ledger.own = registroTrabajoBroker{Pendientes: 3, Incierto: true, Desecho: desecho, Avisa: true, DesechoAvisado: true}
	diario = &diarioAvisado{base: 1, boveda: 2}
	if err := work.PrepararAmbito(t.Context(), scope, diario.metadatos()); err != nil {
		t.Fatal(err)
	}
	if diario.base != 0 || diario.boveda != 0 || ledger.own.Pendientes != 0 || !ledger.own.DesechoAplicado {
		t.Fatal("el descarte no borró lo que se avisó", diario.boveda, ledger.own.Pendientes)
	}
}

// Un descarte avisado no borra más de lo que contaba el registro cuando se pidió, que es
// lo que vio quien eligió «Descartar». En la transición a D10, Photos escribió cincuenta
// subidas de la bóveda que su registro no contaba (0, con un intermediario anterior) y
// murió a mitad de una operación: el aviso dijo «1». Y Mail contaba lo de Matrix (2) pero
// no su cola de la bóveda (10). Con el intermediario ya nuevo, la salida pidió el descarte
// avisado y se completó; al aplicarlo, se borra lo de siempre y la bóveda se queda y
// vuelve a contar.
//
// VISTO EN ROJO (2026-12-14), aplicando el descarte avisado sin mirar el recuento:
// «el descarte borró lo que no estaba en el aviso 0 0 Photos con una operación a medias».
func TestElDescarteAvisadoNoBorraLoQueNoSeConto(t *testing.T) {
	work, scope, ledger := engineWorkFixture(t)
	const desecho = "55555555555555555555555555555555"
	for _, tc := range []struct {
		nombre           string
		contado          int
		incierto         bool
		matrix, enBoveda int
	}{
		{nombre: "Photos con una operación a medias", contado: 0, incierto: true, enBoveda: 50},
		{nombre: "Mail con su cola sin contar", contado: 2, matrix: 2, enBoveda: 10},
	} {
		ledger.own = registroTrabajoBroker{Pendientes: tc.contado, Incierto: tc.incierto, Desecho: desecho, Avisa: true, DesechoAvisado: true}
		if tc.incierto {
			ledger.operations = 1
		}
		diario := &diarioAvisado{base: tc.matrix, boveda: tc.enBoveda}
		if err := work.PrepararAmbito(t.Context(), scope, diario.metadatos()); err != nil {
			t.Fatal(tc.nombre, err)
		}
		if diario.boveda != tc.enBoveda || ledger.own.Pendientes != tc.enBoveda {
			t.Fatal("el descarte borró lo que no estaba en el aviso", diario.boveda, ledger.own.Pendientes, tc.nombre)
		}
		if diario.base != 0 || !ledger.own.DesechoAplicado || ledger.own.Incierto {
			t.Fatal("el descarte no borró ni confirmó lo que sí se avisó", diario.base, ledger.own, tc.nombre)
		}
	}
}
