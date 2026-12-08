// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/publication"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/config"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

// puertaDePrueba es Rooms con todo lo que hay detrás de la puerta falso y contado:
// un Sytue ID que aprueba la cuenta, un Synapse que no contesta y una base a la que
// no se llega. Así se ve si una operación pasó la puerta (preguntó a Sytue ID) o se
// cortó antes de preguntar a nadie.
type puertaDePrueba struct {
	s                     *Service
	acme                  tenancy.Tenant
	aID, aSynapse, aStore atomic.Int32
	operaciones           []operacionDePuerta
}

// operacionDePuerta es cada entrada de Rooms que pasa por productoConMatrix, con la
// operación con la que se registra.
type operacionDePuerta struct {
	nombre, op string
	llamar     func(context.Context, string) error
}

const actorDePrueba = "c2236155-0c17-4d4f-ad5b-6b657d44286a"

func montarPuertaDePrueba(t *testing.T) *puertaDePrueba {
	t.Helper()
	const actor = actorDePrueba
	p := &puertaDePrueba{}
	id := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.aID.Add(1)
		if r.URL.Path != "/internal/people/orgs" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"orgs":["acme"],"personal":false}`))
	}))
	t.Cleanup(id.Close)
	synapse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		p.aSynapse.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(synapse.Close)
	// El store falso: cualquier consulta pide una conexión, y la conexión falla y
	// queda contada. No hay PostgreSQL en juego.
	cfgPool, err := pgxpool.ParseConfig("postgres://falso@127.0.0.1:1/falso?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	cfgPool.BeforeConnect = func(context.Context, *pgx.ConnConfig) error {
		p.aStore.Add(1)
		return errors.New("store falso: nadie debería llegar a la base")
	}
	pool, err := pgxpool.NewWithConfig(t.Context(), cfgPool)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	s := New(config.Config{
		PublicURL: "https://rooms.sytue.eu", IDURL: id.URL, MatrixIdentitySecret: "secreto-id",
		MatrixInternalURL: synapse.URL, MatrixHomeserverURL: "https://matrix.sytue.eu",
		MatrixServerName: "matrix.sytue.eu", MatrixSSOProviderID: "oidc-sytue", MatrixAdminToken: "server-secret",
	}, store.New(&pg.Pool{Pool: pool}, nil), nil, nil)

	acme, err := tenancy.New("acme")
	if err != nil {
		t.Fatal(err)
	}
	p.s, p.acme = s, acme
	challenge := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	epoch := uuid.NewString()
	var target storage.PublicationTarget
	var receipt storage.Reference
	fence := func(product string) ingress.ControlProof {
		return ingress.ControlProof{Request: ingress.ControlRequest{Scope: storage.Scope{Tenant: "acme", Subject: actor, Product: product}}}
	}
	p.operaciones = []operacionDePuerta{
		{"BootstrapMatrixStorageForIdentity v1", "arranque", func(ctx context.Context, product string) error {
			_, err := s.BootstrapMatrixStorageForIdentity(ctx, actor, product, storage.LegacyIdentity)
			return err
		}},
		{"BootstrapMatrixStorageForIdentity v2", "arranque", func(ctx context.Context, product string) error {
			_, err := s.BootstrapMatrixStorageForIdentity(ctx, actor, product, storage.IsolatedIdentity)
			return err
		}},
		{"StartMatrixNativeForConsumer v1", "login_nativo", func(ctx context.Context, product string) error {
			_, err := s.StartMatrixNativeForConsumer(ctx, actor, challenge, "S256", product, "", storage.LegacyIdentity)
			return err
		}},
		{"StartMatrixNativeForConsumer v2", "login_nativo", func(ctx context.Context, product string) error {
			_, err := s.StartMatrixNativeForConsumer(ctx, actor, challenge, "S256", product, "", storage.IsolatedIdentity)
			return err
		}},
		{"MatrixStorageMigration", "corte_identidad", func(ctx context.Context, product string) error {
			_, err := s.MatrixStorageMigration(ctx, actor, product)
			return err
		}},
		{"BeginMatrixStorageMigration", "corte_identidad", func(ctx context.Context, product string) error {
			_, err := s.BeginMatrixStorageMigration(ctx, actor, product, epoch)
			return err
		}},
		{"CompleteMatrixStorageMigration", "corte_identidad", func(ctx context.Context, product string) error {
			_, err := s.CompleteMatrixStorageMigration(ctx, actor, product, epoch, receipt)
			return err
		}},
		{"MatrixStorageAuthority", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.MatrixStorageAuthority(ctx, actor, product)
			return err
		}},
		{"MatrixRootChallenge", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.MatrixRootChallenge(ctx, actor, product, epoch, target)
			return err
		}},
		{"MatrixRootChangeChallenge", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.MatrixRootChangeChallenge(ctx, actor, product, "root.rotate", epoch, target)
			return err
		}},
		{"ConfirmMatrixRoot", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.ConfirmMatrixRoot(ctx, actor, product, matrixproof.SignedAction{})
			return err
		}},
		{"VerifyMatrixStorageAction", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.VerifyMatrixStorageAction(ctx, actor, product, matrixproof.Action{}, matrixproof.SignedAction{})
			return err
		}},
		{"VerifyMatrixStorageReceipt", "autoridad", func(ctx context.Context, product string) error {
			return s.VerifyMatrixStorageReceipt(ctx, actor, product, target, receipt)
		}},
		{"ReserveMatrixStoragePublication", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.ReserveMatrixStoragePublication(ctx, actor, product, publication.SignedRequest{})
			return err
		}},
		{"CancelMatrixStoragePublication", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.CancelMatrixStoragePublication(ctx, actor, product, publication.SignedRequest{})
			return err
		}},
		{"ReadMatrixStoragePublication", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.ReadMatrixStoragePublication(ctx, actor, product, "", "")
			return err
		}},
		{"ReadMatrixStoragePublicationRecovery", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.ReadMatrixStoragePublicationRecovery(ctx, actor, product, "", "")
			return err
		}},
		{"FenceStorageDevice", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.FenceStorageDevice(ctx, fence(product))
			return err
		}},
		{"ReadStorageDeviceFence", "autoridad", func(ctx context.Context, product string) error {
			_, err := s.ReadStorageDeviceFence(ctx, fence(product))
			return err
		}},
	}
	return p
}

// llamar pone los contadores a cero y hace la operación para el producto con un
// registro propio, que devuelve.
func (p *puertaDePrueba) llamar(t *testing.T, op operacionDePuerta, product string) (string, error) {
	t.Helper()
	p.aID.Store(0)
	p.aSynapse.Store(0)
	p.aStore.Store(0)
	var registro bytes.Buffer
	ctx := log.Into(tenancy.Into(t.Context(), p.acme), slog.New(slog.NewJSONHandler(&registro, nil)))
	err := op.llamar(ctx, product)
	return registro.String(), err
}

// Rooms no abre Matrix a los productos que lo dejaron (ADR 0091). Una app antigua
// de Calendar, del Hub o de Notes que vuelve a pedir su almacenamiento no consigue
// ni usuario ni salas, ni login nativo, ni corte de identidad, ni autoridad, y
// tampoco las rutas internas por las que el Hub confirmaba un aviso. Se corta antes
// de preguntar a nadie: ni Sytue ID, ni la base, ni Synapse. Mail y Rooms pasan, y
// también, mientras haga falta, los de las apps ya publicadas
// (TestRoomsSigueAbriendoMatrixALasAppsPublicadas).
//
// VISTO EN ROJO (2026-12-06): «BootstrapMatrixStorageForIdentity v1(hub) = pg:
// begin tx: store falso: nadie debería llegar a la base; quiero
// ErrMatrixStorageProductRetired» y «BootstrapMatrixStorageForIdentity v1(hub) llegó
// a Sytue ID 1 veces, a Synapse 0 y a la base 1 antes de rechazar», en las 19
// operaciones de los 13 productos retirados.
func TestRoomsNoAbreMatrixAProductosRetirados(t *testing.T) {
	const actor = actorDePrueba
	p := montarPuertaDePrueba(t)
	retirados := 0
	for _, product := range storage.Products() {
		abierto := storage.ServidorAbreMatrix(product)
		if !abierto {
			retirados++
		}
		for _, op := range p.operaciones {
			linea, err := p.llamar(t, op, product)
			retirado := errors.Is(err, domain.ErrMatrixStorageProductRetired)
			if abierto {
				if retirado || p.aID.Load() == 0 {
					t.Errorf("%s(%s): %v, %d preguntas a Sytue ID; el servidor sigue abriendo %s y tiene que pasar la puerta", op.nombre, product, err, p.aID.Load(), product)
				}
				continue
			}
			if !retirado {
				t.Errorf("%s(%s) = %v; quiero ErrMatrixStorageProductRetired", op.nombre, product, err)
			}
			if p.aID.Load()+p.aSynapse.Load()+p.aStore.Load() != 0 {
				t.Errorf("%s(%s) llegó a Sytue ID %d veces, a Synapse %d y a la base %d antes de rechazar", op.nombre, product, p.aID.Load(), p.aSynapse.Load(), p.aStore.Load())
			}
			// El registro de rechazos es la señal para retirar lo que queda (fase C3):
			// producto y operación, sin la persona ni la organización.
			if !strings.Contains(linea, `"product":"`+product+`"`) || !strings.Contains(linea, `"op":"`+op.op+`"`) {
				t.Errorf("%s(%s): el rechazo no quedó registrado con su producto y operación: %q", op.nombre, product, linea)
			}
			if strings.Contains(linea, actor) || strings.Contains(linea, "acme") {
				t.Errorf("%s(%s): el registro del rechazo lleva a la persona o la organización: %q", op.nombre, product, linea)
			}
		}
	}
	if retirados != len(storage.Products())-len(storage.ProductosConMatrix())-len(storage.ProductosConMatrixEnAppsPublicadas()) || retirados == 0 {
		t.Fatalf("%d productos retirados de %d", retirados, len(storage.Products()))
	}
}

// Las apps nativas ya publicadas (la última es la v4.0.26) todavía abren Matrix en
// estados de los que no salen sin él, y nada del servidor las saca:
//
//   - Drive, Photos y CertiPDF (producto drive) eligen Matrix si el diario del
//     dispositivo tiene trabajo de Matrix de Drive o una copia a la bóveda a medias
//     (ElegirAlmacenDrive, reglas 1 y 2). Soltar desde la web cambia el modo del
//     servidor, pero no vacía ese diario.
//   - Docus, Calcus y Diapos (docs, sheets, slides) abren Matrix con la fuente
//     congelada, y su única salida es «Soltar» en el panel de Matrix, que solo
//     aparece si Matrix arranca: la web de la ofimática no la ofrece.
//   - Los registros (calendar, contacts, notes, erp, bases, cast, hub y photos)
//     caen en «matrix.failed» con solo «Reintentar»: la salida es soltar en la web
//     y volver a abrir la app, y la app no lo dice.
//
// Rooms se los sigue abriendo hasta que esas apps se puedan actualizar a una
// versión con la fase A. Cada vez queda registrada, con el producto y la
// operación y sin la persona ni la organización: es la señal de cuándo ya nadie
// los pide.
//
// VISTO EN ROJO (2026-12-06): «BootstrapMatrixStorageForIdentity v1(drive) = rooms:
// Matrix storage retired for this product, 0 preguntas a Sytue ID; las apps
// publicadas no tienen otra salida y tiene que pasar la puerta», en las 19
// operaciones de los cuatro productos (76 fallos).
func TestRoomsSigueAbriendoMatrixALasAppsPublicadas(t *testing.T) {
	p := montarPuertaDePrueba(t)
	for _, product := range storage.ProductosConMatrixEnAppsPublicadas() {
		for _, op := range p.operaciones {
			linea, err := p.llamar(t, op, product)
			if errors.Is(err, domain.ErrMatrixStorageProductRetired) || p.aID.Load() == 0 {
				t.Errorf("%s(%s) = %v, %d preguntas a Sytue ID; las apps publicadas no tienen otra salida y tiene que pasar la puerta", op.nombre, product, err, p.aID.Load())
				continue
			}
			var aviso map[string]any
			for _, texto := range strings.Split(strings.TrimSpace(linea), "\n") {
				var entrada map[string]any
				if json.Unmarshal([]byte(texto), &entrada) == nil && entrada["msg"] == "rooms: almacenamiento de Matrix abierto solo por las apps ya publicadas" {
					aviso = entrada
				}
			}
			if aviso == nil || aviso["product"] != product || aviso["op"] != op.op {
				t.Errorf("%s(%s): el paso por las apps publicadas no quedó registrado con su producto y operación: %q", op.nombre, product, linea)
				continue
			}
			if texto, _ := json.Marshal(aviso); strings.Contains(string(texto), actorDePrueba) || strings.Contains(string(texto), "acme") {
				t.Errorf("%s(%s): el registro lleva a la persona o la organización: %s", op.nombre, product, texto)
			}
		}
	}
}
