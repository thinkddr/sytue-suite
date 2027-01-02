// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/vaultproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

type autoridadFalsa func(context.Context, storage.Scope) (matrixproof.Authority, error)

func (f autoridadFalsa) MatrixStorageAuthority(ctx context.Context, scope storage.Scope) (matrixproof.Authority, error) {
	return f(ctx, scope)
}

var scopeCorreo = storage.Scope{Tenant: "acme", Subject: "alice", Product: "mail"}

// La misma regla que `elegirAlmacenCorreo` de la web, caso por caso.
//
// VISTO EN ROJO (2026-12-06), antes de leer el 403 `storage_access_denied`: «sin
// acceso (403 en el sobre de httpx)» y «sin acceso (403 suelto)»: «eligió 3,
// quería 5».
func TestElegirAlmacenCorreo(t *testing.T) {
	boveda := matrixproof.Authority{Version: 1, Scope: scopeCorreo, UserID: vaultproof.UserID(scopeCorreo), RootKey: "raiz", Generation: 6, Status: "active"}
	matrix := boveda
	matrix.UserID = storage.IsolatedMatrixUserPrefix(scopeCorreo) + "matrix.sytue.eu"
	responde := func(a matrixproof.Authority, err error) autoridadFalsa {
		return func(context.Context, storage.Scope) (matrixproof.Authority, error) { return a, err }
	}
	conflicto := func(body string) error { return &api.Error{Status: 409, Body: body} }
	casos := []struct {
		nombre string
		rooms  LectorAutoridad
		scope  storage.Scope
		quiero AlmacenCorreo
	}{
		{"autoridad de la bóveda", responde(boveda, nil), scopeCorreo, CorreoEnBoveda},
		{"cuenta nueva (409 en el sobre de httpx)", responde(matrixproof.Authority{}, conflicto(`{"error":{"code":"storage_root_enrollment_required"}}`)), scopeCorreo, CorreoEnBoveda},
		{"cuenta nueva (409 suelto)", responde(matrixproof.Authority{}, conflicto(`{"code":"storage_root_enrollment_required"}`)), scopeCorreo, CorreoEnBoveda},
		{"autoridad de Matrix confirmada", responde(matrix, nil), scopeCorreo, CorreoEnMatrix},
		{"Matrix retirada (409 en el sobre de httpx)", responde(matrixproof.Authority{}, conflicto(`{"error":{"code":"storage_matrix_retired"}}`)), scopeCorreo, CorreoRetirado},
		{"Matrix retirada (409 suelto)", responde(matrixproof.Authority{}, conflicto(`{"code":"storage_matrix_retired"}`)), scopeCorreo, CorreoRetirado},
		{"sin acceso (403 en el sobre de httpx)", responde(matrixproof.Authority{}, &api.Error{Status: 403, Body: `{"error":{"code":"storage_access_denied"}}`}), scopeCorreo, CorreoSinAcceso},
		{"sin acceso (403 suelto)", responde(matrixproof.Authority{}, &api.Error{Status: 403, Body: `{"code":"storage_access_denied"}`}), scopeCorreo, CorreoSinAcceso},
		{"otro 403: la duda", responde(matrixproof.Authority{}, &api.Error{Status: 403, Body: `{"error":{"code":"forbidden"}}`}), scopeCorreo, CorreoDudoso},
		{"el código de sin acceso sin 403: la duda", responde(matrixproof.Authority{}, conflicto(`{"code":"storage_access_denied"}`)), scopeCorreo, CorreoDudoso},
		{"el código de la retirada sin 409: la duda", responde(matrixproof.Authority{}, &api.Error{Status: 503, Body: `{"code":"storage_matrix_retired"}`}), scopeCorreo, CorreoDudoso},
		{"otro 409: la duda", responde(matrixproof.Authority{}, conflicto(`{"code":"otra_cosa"}`)), scopeCorreo, CorreoDudoso},
		{"5xx: la duda", responde(matrixproof.Authority{}, &api.Error{Status: 503}), scopeCorreo, CorreoDudoso},
		{"sin red: la duda", responde(matrixproof.Authority{}, errors.New("sin red")), scopeCorreo, CorreoDudoso},
		{"sin organización: la duda", responde(boveda, nil), storage.Scope{Subject: "alice", Product: "mail"}, CorreoDudoso},
		{"sin Rooms: la duda", nil, scopeCorreo, CorreoDudoso},
		{"otro producto: la duda", responde(boveda, nil), storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}, CorreoDudoso},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if got := ElegirAlmacenCorreo(t.Context(), caso.rooms, caso.scope); got != caso.quiero {
				t.Fatalf("eligió %d, quería %d", got, caso.quiero)
			}
		})
	}
}

// `destinoCorreo` de la web: la bóveda gana siempre; sin acceso se explica; la
// duda nunca lleva a vaciar (Matrix sin la salida, o «Reintentar» si Matrix no
// abriría o hay un traspaso pedido a medias); con una respuesta clara, un traspaso
// pedido; con Matrix retirada, solo pasar.
//
// VISTO EN ROJO (2026-12-06), con la regla de antes: «3/false/false/false: 2,
// quería 7», «3/false/true/false: 2, quería 7», «3/true/false/false: 3, quería
// 6», «5/false/false/false: 2, quería 8», «5/true/true/true: 3, quería 8» y
// «3/true/false/true: 3, quería 6».
func TestDestinoCorreo(t *testing.T) {
	casos := []struct {
		almacen                   AlmacenCorreo
		traspaso, sigue, retirada bool
		quiero                    destinoCorreo
	}{
		{CorreoEnBoveda, false, false, false, correoBoveda},
		{CorreoEnBoveda, true, true, false, correoBoveda},
		{CorreoEnBoveda, false, false, true, correoBoveda},
		{CorreoEnMatrix, false, false, false, correoElegir},
		{CorreoEnMatrix, false, true, false, correoMatrix},
		{CorreoEnMatrix, true, true, false, correoTraspaso},
		{CorreoDudoso, false, false, false, correoMatrixDudoso},
		{CorreoDudoso, false, true, false, correoMatrixDudoso},
		{CorreoDudoso, true, false, false, correoSinComprobar},
		{CorreoSinAcceso, false, false, false, correoSinAcceso},
		{CorreoSinAcceso, true, true, true, correoSinAcceso},
		// Matrix retirada (entrega 5).
		{CorreoRetirado, false, false, true, correoPasar},
		{CorreoRetirado, false, true, true, correoPasar},
		{CorreoRetirado, true, false, true, correoTraspaso},
		{CorreoDudoso, false, false, true, correoSinComprobar},
		{CorreoDudoso, false, true, true, correoSinComprobar},
		{CorreoDudoso, true, false, true, correoSinComprobar},
	}
	for _, c := range casos {
		if got := elegirDestinoCorreo(c.almacen, c.traspaso, c.sigue, c.retirada); got != c.quiero {
			t.Errorf("%d/%v/%v/%v: %d, quería %d", c.almacen, c.traspaso, c.sigue, c.retirada, got, c.quiero)
		}
	}
}

// Los modos de la puerta abren como dicen: el traspaso vacía y lleva la marca; el
// traspaso ya vaciado abre lo que hay con la marca; el normal, lo de siempre.
func TestModosDeLaPuertaDelCorreo(t *testing.T) {
	fake, drive, account := pqvaulttest.New(t, scopeCorreo)
	cfg := pqvault.Config{Scope: scopeCorreo, Server: drive, Registry: account, UnlockKey: claveBoveda(3)}
	abrir, _ := puertaTraspaso.aperturas()
	nueva, err := abrir(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer nueva.Close()
	if fake.Handovers != 1 || len(fake.Resets()) != 1 || !fake.Resets()[0] || nueva.SigningStatus() != pqvault.SigningReauth {
		t.Fatalf("el traspaso vacía y pide la marca: %v %d %s", fake.Resets(), fake.Handovers, nueva.SigningStatus())
	}
	fake.RecentLogin = true
	abrir, _ = puertaTraspasoVaciada.aperturas()
	misma, err := abrir(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer misma.Close()
	if misma.VaultID() != nueva.VaultID() || len(fake.Resets()) != 1 || fake.Handovers != 2 || misma.SigningStatus() != pqvault.SigningRegistered {
		t.Fatalf("el traspaso ya vaciado no vuelve a vaciar: %v %d %s", fake.Resets(), fake.Handovers, misma.SigningStatus())
	}
	abrir, _ = puertaNormal.aperturas()
	normal, err := abrir(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer normal.Close()
	if normal.VaultID() != nueva.VaultID() || fake.Handovers != 2 {
		t.Fatal("la apertura normal pidió traspaso")
	}
}

type puertaCorreoFalsa struct {
	modo           modoPuerta
	objeto         fyne.CanvasObject
	lista          func(context.Context, *pqvault.Vault)
	vida           context.Context
	vaciando       bool
	cerrada        bool
	notificaciones int
}

func (p *puertaCorreoFalsa) Objeto() fyne.CanvasObject   { return p.objeto }
func (p *puertaCorreoFalsa) Iniciar(ctx context.Context) { p.vida = ctx }
func (p *puertaCorreoFalsa) IniciarVaciando(ctx context.Context) {
	p.vida, p.vaciando = ctx, true
}
func (p *puertaCorreoFalsa) NotificarClave() { p.notificaciones++ }
func (p *puertaCorreoFalsa) CancelarEspera() {}
func (p *puertaCorreoFalsa) Cerrar()         { p.cerrada = true }

type recursosCorreoFalsos struct {
	life     context.Context
	errCheck error
	cierres  atomic.Int32
}

func (r *recursosCorreoFalsos) Context() context.Context           { return r.life }
func (r *recursosCorreoFalsos) PrivateStorageScope() storage.Scope { return scopeCorreo }
func (r *recursosCorreoFalsos) HTTP() api.Session                  { return nil }
func (r *recursosCorreoFalsos) Check(ctx context.Context) error {
	if r.errCheck != nil {
		return r.errCheck
	}
	return ctx.Err()
}
func (r *recursosCorreoFalsos) Close() { r.cierres.Add(1) }

type repoCorreoFalso struct {
	inicializar error
	cierres     atomic.Int32
}

func (r *repoCorreoFalso) Initialize(context.Context) error        { return r.inicializar }
func (r *repoCorreoFalso) Close()                                  { r.cierres.Add(1) }
func (r *repoCorreoFalso) Application() *MailApplicationRepository { return nil }

// matrixFalsa hace de app de Matrix en los anfitriones que todavía pueden ir por ella:
// el del correo y el de Drive, Photos y PDF.
type matrixFalsa struct {
	objeto   fyne.CanvasObject
	retries  int
	retiros  int
	arrancar func() bool
	arranco  []bool
}

func (m *matrixFalsa) Retire() { m.retiros++ }

func (m *matrixFalsa) Objeto() fyne.CanvasObject { return m.objeto }

// Retry es lo que haría PrivateApplication: preguntar a CanStart antes de abrir Matrix.
func (m *matrixFalsa) Retry() {
	m.retries++
	m.arranco = append(m.arranco, m.arrancar())
}

type bancoCorreo struct {
	t          *testing.T
	host       *anfitrionCorreo
	matrix     *matrixFalsa
	ui         chan func()
	owner      auth.IdentitySnapshot
	elige      AlmacenCorreo
	sinCopia   bool
	fake       *pqvaulttest.Fake
	drive      *api.Drive
	account    *api.Account
	puertas    []*puertaCorreoFalsa
	entradas   int
	entrar     func() error
	abiertas   []*pqvault.Vault
	repos      []*repoCorreoFalso
	fallaAbrir error
	montajes   int
	vista      fyne.CanvasObject
	estados    []ApplicationState
	// Las pantallas de Mail, falsas: guardan lo que harían sus botones.
	pasar                *widget.Label
	confirmar, seguir    func()
	oferta               *widget.Label
	confirmarDesdeMatrix func()
	sinComprobar         *widget.Label
	reintentar           func()
}

func nuevoBancoCorreo(t *testing.T) *bancoCorreo {
	t.Helper()
	fynetest.NewTempApp(t)
	alice := auth.IdentitySnapshot{Issuer: "https://id.example.test", Client: "suite", Subject: "alice", Organization: "acme"}
	b := &bancoCorreo{t: t, ui: make(chan func(), 8), owner: alice, vista: widget.NewLabel("buzón")}
	b.fake, b.drive, b.account = pqvaulttest.New(t, scopeCorreo)
	b.matrix = &matrixFalsa{objeto: widget.NewLabel("matrix")}
	b.host = &anfitrionCorreo{
		translate: func(k string) string { return k },
		identity:  func() (auth.IdentitySnapshot, bool) { return b.owner, b.owner.Subject != "" },
		elegir:    func(context.Context, auth.IdentitySnapshot) AlmacenCorreo { return b.elige },
		puerta: func(modo modoPuerta, lista func(context.Context, *pqvault.Vault)) (puertaDrive, error) {
			p := &puertaCorreoFalsa{modo: modo, objeto: widget.NewLabel("puerta"), lista: lista}
			b.puertas = append(b.puertas, p)
			return p, nil
		},
		reidentificar: func(context.Context) error {
			b.entradas++
			if b.entrar != nil {
				return b.entrar()
			}
			return nil
		},
		intencion: func(ctx context.Context, owner auth.IdentitySnapshot) (context.Context, error) {
			if owner != b.owner {
				return nil, auth.ErrAuthorizationChanged
			}
			return ctx, nil
		},
		registrar: func(ctx context.Context, _ auth.IdentitySnapshot, vault *pqvault.Vault, handover bool) pqvault.SigningStatus {
			return vault.RegisterSigningKey(ctx, b.account, handover)
		},
		abrir: func(ctx context.Context, vault *pqvault.Vault) (recursosCorreo, repositorioCorreo, error) {
			b.abiertas = append(b.abiertas, vault)
			if b.fallaAbrir != nil {
				vault.Close()
				return nil, nil, b.fallaAbrir
			}
			repo := &repoCorreoFalso{}
			b.repos = append(b.repos, repo)
			return &recursosCorreoFalsos{life: context.WithoutCancel(ctx)}, repo, nil
		},
		sinCopia: func(context.Context, auth.IdentitySnapshot) bool { return b.sinCopia },
		montar: func(_ context.Context, c Cuenta, _ *MailApplicationRepository) (ApplicationView, error) {
			if c.PrivateStorageScope() != scopeCorreo {
				return ApplicationView{}, ErrPrivateResources
			}
			b.montajes++
			return ApplicationView{Object: b.vista}, nil
		},
		vistaPasar: func(confirmar, seguir func()) fyne.CanvasObject {
			b.pasar, b.confirmar, b.seguir = widget.NewLabel("pasar"), confirmar, seguir
			return b.pasar
		},
		vistaOferta: func(confirmar func()) fyne.CanvasObject {
			b.oferta, b.confirmarDesdeMatrix = widget.NewLabel("oferta"), confirmar
			return b.oferta
		},
		vistaSinComprobar: func(reintentar func()) fyne.CanvasObject {
			b.sinComprobar, b.reintentar = widget.NewLabel("sin comprobar"), reintentar
			return b.sinComprobar
		},
		retirada:  retiradaEnPreferencias(fyne.CurrentApp()),
		estado:    func(s ApplicationState, _ error) { b.estados = append(b.estados, s) },
		dispatch:  func(f func()) { b.ui <- f },
		slot:      container.NewStack(),
		traspasos: map[auth.IdentitySnapshot]*marcaTraspaso{},
		seguir:    map[auth.IdentitySnapshot]bool{},
	}
	b.host.matrix = b.matrix
	b.matrix.arrancar = b.host.matrixPuedeEmpezar
	t.Cleanup(func() {
		b.host.cerrar()
		for _, v := range b.abiertas {
			v.Close()
		}
	})
	return b
}

func (b *bancoCorreo) esperar() {
	b.t.Helper()
	select {
	case f := <-b.ui:
		f()
	case <-time.After(10 * time.Second):
		b.t.Fatal("no volvió al hilo de la interfaz")
	}
}

func (b *bancoCorreo) enseña() fyne.CanvasObject {
	b.t.Helper()
	if len(b.host.slot.Objects) != 1 {
		b.t.Fatalf("enseña %d objetos", len(b.host.slot.Objects))
	}
	return b.host.slot.Objects[0]
}

// entregar hace lo que haría la puerta de verdad con su modo: abrir (o vaciar) la
// bóveda del correo contra el servidor falso y entregarla.
func (b *bancoCorreo) entregar(p *puertaCorreoFalsa) *pqvault.Vault {
	b.t.Helper()
	abrir, _ := p.modo.aperturas()
	vault, err := abrir(b.t.Context(), pqvault.Config{Scope: scopeCorreo, Server: b.drive, Registry: b.account, UnlockKey: claveBoveda(7)})
	if err != nil {
		b.t.Fatal(err)
	}
	p.lista(p.vida, vault)
	return vault
}

func (b *bancoCorreo) ultimaPuerta() *puertaCorreoFalsa {
	b.t.Helper()
	if len(b.puertas) == 0 {
		b.t.Fatal("no hay puerta")
	}
	return b.puertas[len(b.puertas)-1]
}

// Una cuenta nueva (o con la autoridad de la bóveda) abre la bóveda y monta el
// correo sobre ella; Matrix no arranca.
func TestAnfitrionCorreoCuentaNuevaVaPorLaBoveda(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnBoveda
	b.host.adoptar()
	if b.host.matrixPuedeEmpezar() {
		t.Fatal("Matrix puede arrancar antes de decidir")
	}
	b.esperar()
	p := b.ultimaPuerta()
	if p.modo != puertaNormal || b.enseña() != p.objeto || p.vida == nil {
		t.Fatal("la cuenta de la bóveda no enseña la puerta normal iniciada")
	}
	b.entregar(p)
	b.esperar()
	if b.montajes != 1 || b.enseña() != b.vista || b.host.matrixPuedeEmpezar() || len(b.matrix.arranco) != 0 {
		t.Fatal("el correo de la bóveda no se montó, o Matrix arrancó")
	}
	if b.fake.Handovers != 0 || len(b.estados) != 1 || b.estados[0] != ApplicationReady {
		t.Fatalf("abrir la bóveda normal pidió traspaso o no avisó: %d %v", b.fake.Handovers, b.estados)
	}
	// Cambiar de cuenta lo suelta todo.
	b.owner = auth.IdentitySnapshot{}
	b.host.adoptar()
	if !p.cerrada || !esperarCierre(&b.repos[0].cierres) {
		t.Fatal("cambiar de cuenta no soltó el correo de la bóveda")
	}
}

func esperarCierre(n *atomic.Int32) bool {
	for range 200 {
		if n.Load() > 0 {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

// Ante la duda, Matrix sin proponer vaciar: ni la pantalla de elegir ni la
// salida «¿No puedes abrir tu correo?» debajo, que vacía la bóveda. La duda puede
// ocultar una bóveda que ya es la autoridad y tiene correo.
//
// VISTO EN ROJO (2026-12-06), con la salida debajo de Matrix en la duda: «ante
// la duda se ofrece vaciar».
func TestAnfitrionCorreoAnteLaDudaVaPorMatrix(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoDudoso
	b.host.adoptar()
	b.esperar()
	if len(b.puertas) != 0 || len(b.matrix.arranco) != 1 || !b.matrix.arranco[0] {
		t.Fatal("ante la duda no va por Matrix")
	}
	if b.oferta != nil || b.enseña() != b.matrix.objeto {
		t.Fatal("ante la duda se ofrece vaciar")
	}
	b.host.estadoMatrix(ApplicationFailed)
	if b.oferta != nil {
		t.Fatal("con Matrix sin abrir, la duda ofrece vaciar")
	}
}

// Ante la duda se fue por Matrix y Matrix no abre: puede que la duda fuera solo la
// red y que la autoridad ya sea de la bóveda (con el correo en la bóveda y Matrix
// sin retirar, Matrix no abre: RootConsent.Ensure da ErrUnverified). Su
// «Reintentar» no puede quedarse en Matrix: vuelve a preguntar a Rooms, y con la
// respuesta clara va donde está el correo. Sin esto solo salía cerrar la app.
//
// VISTO EN ROJO (2026-12-06): «con Matrix sin abrir en la duda, la única
// «Reintentar» es la de Matrix, que no vuelve a preguntar a Rooms».
func TestAnfitrionCorreoDudaConMatrixQueNoAbreVuelveAPreguntar(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoDudoso
	b.host.adoptar()
	b.esperar()
	if !b.host.va(correoMatrix) || len(b.matrix.arranco) != 1 {
		t.Fatal("ante la duda no va por Matrix")
	}
	b.host.estadoMatrix(ApplicationFailed)
	if b.sinComprobar == nil || b.enseña() != b.sinComprobar || b.reintentar == nil {
		t.Fatal("con Matrix sin abrir en la duda, la única «Reintentar» es la de Matrix, que no vuelve a preguntar a Rooms")
	}
	if b.oferta != nil || len(b.puertas) != 0 {
		t.Fatal("con Matrix sin abrir en la duda se ofrece vaciar o se abre la bóveda")
	}

	// Vuelve la red: Rooms dice que el correo está en la bóveda.
	b.elige = CorreoEnBoveda
	b.reintentar()
	b.esperar()
	if b.matrix.retiros != 1 || b.host.matrixPuedeEmpezar() {
		t.Fatal("al volver a preguntar, Matrix no se soltó")
	}
	if len(b.puertas) != 1 || b.ultimaPuerta().modo != puertaNormal || b.enseña() != b.ultimaPuerta().objeto {
		t.Fatal("«Reintentar» no llevó a la bóveda que Rooms dio por autoridad")
	}
}

// En la duda, «Reintentar» de la app (AplicacionCorreo.Retry) también vuelve a
// preguntar mientras Matrix no abre; con Matrix ya abierta no la toca.
//
// VISTO EN ROJO (2026-12-06): «en la duda, Retry solo reintentó Matrix».
func TestAnfitrionCorreoDudaRetryVuelveAPreguntar(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoDudoso
	b.host.adoptar()
	b.esperar()
	b.elige = CorreoRetirado
	b.host.reintentar()
	if b.matrix.retries != 1 || !b.host.ocupado {
		t.Fatal("en la duda, Retry solo reintentó Matrix")
	}
	b.esperar()
	if !b.host.va(correoPasar) || b.enseña() != b.pasar {
		t.Fatal("al volver a preguntar no se ofrece pasar a la bóveda")
	}

	// Con el correo de Matrix abierto en la duda, Retry no lo suelta.
	b.elige = CorreoDudoso
	b.host.retirada.recordar(b.owner, false)
	b.host.decidir()
	b.esperar()
	b.host.estadoMatrix(ApplicationReady)
	retiros := b.matrix.retiros
	b.host.reintentar()
	if b.host.ocupado || b.matrix.retiros != retiros || !b.host.va(correoMatrix) {
		t.Fatal("Retry soltó el correo de Matrix ya abierto")
	}
}

// Con autoridad de Matrix confirmada y «seguir por ahora», la salida «¿No puedes
// abrir tu correo?» está debajo mientras Matrix no abre, y desaparece al abrir.
func TestAnfitrionCorreoMatrixConfirmadaConSalida(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnMatrix
	b.host.adoptar()
	b.esperar()
	b.seguir()
	borde, ok := b.enseña().(*fyne.Container)
	if !ok || b.oferta == nil || !contiene(borde, b.matrix.objeto) || !contiene(borde, b.oferta) {
		t.Fatal("Matrix sin la salida del traspaso mientras no abre")
	}
	b.host.estadoMatrix(ApplicationReady)
	if b.enseña() != b.matrix.objeto {
		t.Fatal("con el correo de Matrix abierto se sigue ofreciendo vaciar")
	}
}

// Rooms dice que la cuenta no tiene acceso (Sytue ID no la da por activa en la
// organización): se explica, con «Reintentar», sin abrir Matrix ni la bóveda.
//
// VISTO EN ROJO (2026-12-06): «sin acceso no se explica: *fyne.Container».
func TestAnfitrionCorreoSinAccesoLoExplica(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoSinAcceso
	b.host.adoptar()
	b.esperar()
	aviso, ok := b.enseña().(*ui.Desbloqueo)
	if !ok {
		t.Fatalf("sin acceso no se explica: %T", b.enseña())
	}
	if aviso.Descripcion != "vault.accessDenied" || len(aviso.Acciones) == 0 || aviso.Discreta != nil {
		t.Fatalf("sin acceso: %q, %v, %v", aviso.Descripcion, len(aviso.Acciones), aviso.Discreta)
	}
	if len(b.puertas) != 0 || len(b.matrix.arranco) != 0 || b.host.matrixPuedeEmpezar() || b.oferta != nil {
		t.Fatal("sin acceso se abrió Matrix o la bóveda")
	}
	// «Reintentar» vuelve a preguntar.
	b.elige = CorreoEnBoveda
	aviso.Acciones[0].(*ui.Boton).AlPulsar()
	b.esperar()
	if len(b.puertas) != 1 || b.ultimaPuerta().modo != puertaNormal {
		t.Fatal("«Reintentar» no volvió a preguntar a Rooms")
	}
}

// La bóveda abre pero el correo no arranca: además de «Reintentar», deja vaciar
// como la web (`vault.failed`), con casilla, y vacía con una puerta nueva.
//
// VISTO EN ROJO (2026-12-06): «el fallo del correo no ofrece vaciar».
func TestAnfitrionCorreoFalloAlArrancarDejaVaciarConConfirmacion(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnBoveda
	abrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (recursosCorreo, repositorioCorreo, error) {
		recursos, repo, err := abrir(ctx, vault)
		if repo != nil {
			repo.(*repoCorreoFalso).inicializar = errors.New("la importación no cuadra")
		}
		return recursos, repo, err
	}
	b.host.adoptar()
	b.esperar()
	b.entregar(b.ultimaPuerta())
	b.esperar()
	aviso, ok := b.enseña().(*ui.Desbloqueo)
	if !ok || len(aviso.Acciones) == 0 || aviso.Discreta == nil {
		t.Fatal("el fallo del correo no ofrece vaciar")
	}
	vaciar := aviso.Discreta.(*ui.Boton)
	if vaciar.Texto != "vault.empty" {
		t.Fatal("la salida no es vaciar:", vaciar.Texto)
	}
	vaciar.AlPulsar()
	b.esperar()
	_, peligro, volver := confirmacionVaciarDe(t, b.enseña())
	// Sin la casilla no se vacía nada; «Volver» vuelve al aviso.
	peligro.Tapped(nil)
	if len(b.puertas) != 1 {
		t.Fatal("vació sin la casilla")
	}
	volver.AlPulsar()
	if v, ok := b.enseña().(*ui.Desbloqueo); !ok || v.Discreta == nil {
		t.Fatal("«Volver» no vuelve al aviso con vaciar")
	}
	v, _ := b.enseña().(*ui.Desbloqueo)
	v.Discreta.(*ui.Boton).AlPulsar()
	b.esperar()
	casilla, peligro, _ := confirmacionVaciarDe(t, b.enseña())
	casilla.Marcada = true
	casilla.AlCambiar(true)
	if peligro.Inerte {
		t.Fatal("la casilla no habilita vaciar")
	}
	peligro.Tapped(nil)
	if len(b.puertas) != 2 || !b.puertas[1].vaciando || b.puertas[1].vida == nil || b.puertas[1].modo != puertaNormal {
		t.Fatal("vaciar no abrió una puerta nueva vaciando")
	}
	if !b.puertas[0].cerrada || b.host.matrixPuedeEmpezar() || !b.host.va(correoBoveda) {
		t.Fatal("la puerta anterior sigue o se pasó a Matrix")
	}
}

// La confirmación de vaciar del correo dice lo que se pierde (D11): el correo que solo
// está en la bóveda —el recibido desde el traspaso, la copia de lo enviado, lo cambiado
// en Mail— y los programados que no han salido. El texto común hablaba de «la clave
// perdida» y de «los datos cifrados de esta app», y en el correo eso se queda corto.
//
// VISTO EN ROJO (2026-12-07): con el anfitrión pasando "drive" a confirmacionVaciar,
// «vaciar el correo no dice lo que se pierde: cuerpo "vault.emptyBody", casilla
// "vault.emptyUnderstood"».
//
// Con la copia del servidor ya retirada (ADR 0097) no puede prometer que el correo vuelve:
// dice que se pierde para siempre. Se pregunta al pulsar, y si mientras tanto se reintentó,
// la confirmación no aparece encima de lo nuevo.
func TestAnfitrionCorreoVaciarDiceLoQueSePierde(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnBoveda
	abrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (recursosCorreo, repositorioCorreo, error) {
		recursos, repo, err := abrir(ctx, vault)
		if repo != nil {
			repo.(*repoCorreoFalso).inicializar = errors.New("la importación no cuadra")
		}
		return recursos, repo, err
	}
	b.host.adoptar()
	b.esperar()
	b.entregar(b.ultimaPuerta())
	b.esperar()
	aviso, ok := b.enseña().(*ui.Desbloqueo)
	if !ok || aviso.Discreta == nil {
		t.Fatal("el fallo del correo no ofrece vaciar")
	}
	for _, caso := range []struct {
		sinCopia        bool
		cuerpo, casilla string
	}{{false, "vault.emptyMailBody", "vault.emptyMailUnderstood"}, {true, "vault.emptyMailLostBody", "vault.emptyMailLostUnderstood"}} {
		b.sinCopia = caso.sinCopia
		b.enseña().(*ui.Desbloqueo).Discreta.(*ui.Boton).AlPulsar()
		b.esperar()
		if cuerpo, casilla := textosDeConfirmacion(t, b.enseña()); cuerpo != caso.cuerpo || casilla != caso.casilla {
			t.Fatalf("con la copia retirada %v, vaciar el correo no dice lo que se pierde: cuerpo %q, casilla %q", caso.sinCopia, cuerpo, casilla)
		}
		_, _, volver := confirmacionVaciarDe(t, b.enseña())
		volver.AlPulsar()
	}
	b.enseña().(*ui.Desbloqueo).Discreta.(*ui.Boton).AlPulsar()
	b.host.reintentar()
	puertas := len(b.puertas)
	b.esperar()
	b.esperar()
	if d, ok := b.enseña().(*ui.Desbloqueo); ok && d.Estado != ui.DesbloqueoAbriendo || len(b.puertas) != puertas+1 {
		t.Fatal("la pregunta de antes tapó el reintento")
	}
	if d, ok := b.enseña().(*ui.Desbloqueo); ok && d.Estado == ui.DesbloqueoBorrado {
		t.Fatal("la confirmación apareció encima del reintento")
	}
}

// La respuesta sale del estado de la fuente en services/mail; sin respuesta clara, la copia
// se da por retirada.
func TestCorreoSinCopiaLoDiceElServidor(t *testing.T) {
	dia := time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
	estado := func(cambiar func(*storage.AppMigrationState)) string {
		e := storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: scopeCorreo, Mode: "frozen", Epoch: "22222222-2222-4222-8222-222222222222", StartedAt: &dia, Rows: 2, Blobs: 1}}
		cambiar(&e)
		raw, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for nombre, caso := range map[string]struct {
		status int
		cuerpo string
		quiere bool
	}{
		"guardada":              {200, estado(func(*storage.AppMigrationState) {}), false},
		"se retirará otro día":  {200, estado(func(e *storage.AppMigrationState) { e.SourceRetiresAt = &dia }), false},
		"retirada":              {200, estado(func(e *storage.AppMigrationState) { e.SourceRetiredAt = &dia }), true},
		"el servidor no puede":  {503, `{"code":"unavailable"}`, true},
		"contesta otra persona": {200, estado(func(e *storage.AppMigrationState) { e.Scope.Subject = "bob" }), true},
	} {
		t.Run(nombre, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(caso.status)
				_, _ = io.WriteString(w, caso.cuerpo)
			}))
			t.Cleanup(server.Close)
			correo := api.NewMail(server.URL, tokenFijo{}, server.Client())
			if got := correoSinCopia(t.Context(), correo, scopeCorreo); got != caso.quiere {
				t.Errorf("sin copia: %v", got)
			}
		})
	}
}

type tokenFijo struct{}

func (tokenFijo) AccessToken(context.Context) (string, error) { return "artificial", nil }
func (tokenFijo) Invalidate(string)                           {}

// La bóveda abre y el correo no arranca por algo que no está en lo guardado: sin
// red, el servidor caído o saturado, un plazo vencido, la sesión que caducó, el
// trabajo en pausa, otro dispositivo copiando o una cuenta sin acceso. Ahí solo
// «Reintentar»: vaciar no lo arregla y borraría el correo que solo está en la
// bóveda, el recibido desde que la cuenta pasó a ella (sus secretos de entrada son
// registros de la bóveda; sin ellos, los sobres que guarda el servidor no se
// abren). Lo que sí falla en lo guardado sigue ofreciendo vaciar.
//
// VISTO EN ROJO (2026-12-06): «sin red: un fallo que no está en lo guardado ofrece
// vaciar el correo de la bóveda», y lo mismo con «503», «429», «401», «403 sin
// acceso», «plazo vencido», «trabajo en pausa», «sesión caducada» y «otro
// dispositivo copiando».
func TestAnfitrionCorreoFalloAjenoALoGuardadoNoOfreceVaciar(t *testing.T) {
	falla := func(t *testing.T, err error) *ui.Desbloqueo {
		t.Helper()
		b := nuevoBancoCorreo(t)
		b.elige = CorreoEnBoveda
		b.fallaAbrir = err
		b.host.adoptar()
		b.esperar()
		b.entregar(b.ultimaPuerta())
		b.esperar()
		aviso, ok := b.enseña().(*ui.Desbloqueo)
		if !ok || len(aviso.Acciones) == 0 {
			t.Fatal("el fallo no deja reintentar")
		}
		return aviso
	}
	ajenos := []struct {
		nombre string
		err    error
	}{
		{"sin red", &url.Error{Op: "Get", URL: "https://rooms.example.test", Err: syscall.ECONNREFUSED}},
		{"503", &api.Error{Status: 503}},
		{"429", &api.Error{Status: 429}},
		{"401", &api.Error{Status: 401}},
		{"403 sin acceso", &api.Error{Status: 403, Body: `{"error":{"code":"storage_access_denied"}}`}},
		{"plazo vencido", fmt.Errorf("preparar: %w", context.DeadlineExceeded)},
		{"trabajo en pausa", offline.ErrWorkPaused},
		{"sesión caducada", auth.ErrLoginRequired},
		{"otro dispositivo copiando", pqvault.ErrCopyInProgress},
	}
	for _, c := range ajenos {
		t.Run(c.nombre, func(t *testing.T) {
			if falla(t, c.err).Discreta != nil {
				t.Errorf("%s: un fallo que no está en lo guardado ofrece vaciar el correo de la bóveda", c.nombre)
			}
		})
	}
	guardados := []struct {
		nombre string
		err    error
	}{
		{"registro que no cuadra", storage.ErrRecord},
		{"409", &api.Error{Status: 409, Body: `{"error":{"code":"private_storage_snapshot_changed"}}`}},
		{"sin código", errors.New("la importación no cuadra")},
	}
	for _, c := range guardados {
		t.Run(c.nombre, func(t *testing.T) {
			if falla(t, c.err).Discreta == nil {
				t.Errorf("%s: lo que falla en lo guardado se queda sin vaciar", c.nombre)
			}
		})
	}
}

// confirmacionVaciarDe busca la casilla, el botón de vaciar y «Volver».
func confirmacionVaciarDe(t *testing.T, o fyne.CanvasObject) (*ui.Eleccion, *ui.Boton, *ui.Boton) {
	t.Helper()
	confirmacion, ok := o.(*ui.Desbloqueo)
	if !ok || confirmacion.Estado != ui.DesbloqueoBorrado {
		t.Fatalf("vaciar no pidió confirmación: %T", o)
	}
	var casilla *ui.Eleccion
	var peligro, volver *ui.Boton
	for _, o := range confirmacion.Cuerpo {
		casilla, _ = o.(*ui.Eleccion)
	}
	for _, o := range confirmacion.Acciones {
		if boton, ok := o.(*ui.Boton); ok && boton.Variante == ui.Peligro {
			peligro = boton
		} else if ok {
			volver = boton
		}
	}
	if casilla == nil || peligro == nil || volver == nil || !peligro.Inerte {
		t.Fatal("la confirmación no tiene casilla, botón de peligro inerte y «Volver»")
	}
	return casilla, peligro, volver
}

func contiene(c *fyne.Container, o fyne.CanvasObject) bool {
	return slices.Contains(c.Objects, o)
}

// Con autoridad de Matrix confirmada se ofrece pasar a la bóveda; «seguir por
// ahora» va por Matrix y no se vuelve a proponer en esta ejecución.
func TestAnfitrionCorreoMatrixConfirmadaOfreceElegirYSeguir(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnMatrix
	b.host.adoptar()
	b.esperar()
	if !b.host.va(correoElegir) || len(b.puertas) != 0 || len(b.matrix.arranco) != 0 {
		t.Fatal("con autoridad de Matrix no se ofrece elegir antes de abrir nada")
	}
	if b.pasar == nil || b.enseña() != b.pasar {
		t.Fatal("no enseña la pantalla de pasar a la bóveda")
	}
	b.seguir()
	if !b.host.va(correoMatrix) || len(b.matrix.arranco) != 1 || !b.matrix.arranco[0] {
		t.Fatal("seguir por ahora no va por Matrix")
	}
	b.host.decidir()
	b.esperar()
	if !b.host.va(correoMatrix) || len(b.puertas) != 0 {
		t.Fatal("seguir por ahora se olvidó en la misma ejecución")
	}
}

// Vaciar y pasar: una bóveda NUEVA con la marca de traspaso. Si Sytue ID pide
// volver a entrar, se entra y se registra la MISMA bóveda, sin vaciar otra vez.
func TestAnfitrionCorreoTraspasoConReidentificacionNoVaciaDosVeces(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnMatrix
	b.host.adoptar()
	b.esperar()
	if b.pasar == nil || b.enseña() != b.pasar {
		t.Fatal("no enseña la pantalla de pasar a la bóveda")
	}
	b.confirmar()
	p := b.ultimaPuerta()
	if p.modo != puertaTraspaso || b.host.matrixPuedeEmpezar() {
		t.Fatal("el traspaso no abre una bóveda nueva con la marca")
	}
	// Sin pulsar nada, va sola a identificarse otra vez; la persona lo cancela.
	b.entrar = func() error { return errors.New("cancelado") }
	vault := b.entregar(p)
	if vault.SigningStatus() != pqvault.SigningReauth || b.host.pendiente != vault {
		t.Fatalf("sin identificación reciente la bóveda espera: %s", vault.SigningStatus())
	}
	resets := len(b.fake.Resets())
	b.esperar()
	if b.entradas != 1 {
		t.Fatalf("no fue sola a identificarse: %d", b.entradas)
	}
	// Cancelado: se sigue pidiendo, con la misma bóveda, y ya con el botón.
	if b.host.pendiente != vault || vault.Closed() || len(b.abiertas) != 0 {
		t.Fatal("cancelar el inicio de sesión soltó la bóveda o abrió el correo")
	}

	// Vuelve a entrar: Sytue ID ya la ve reciente y el traspaso queda registrado.
	b.entrar = func() error { b.fake.RecentLogin = true; return nil }
	b.host.registrarFirma(true)
	b.esperar() // registrada
	b.esperar() // inicializado
	if b.entradas != 2 || len(b.abiertas) != 1 || b.abiertas[0] != vault || b.montajes != 1 || b.enseña() != b.vista {
		t.Fatal("al volver no se abrió el correo sobre la misma bóveda")
	}
	if len(b.fake.Resets()) != resets || len(b.fake.Signing) != 1 || b.fake.Signing[0].Reason != pqvault.ReasonHandover {
		t.Fatalf("se vació otra vez o no quedó el traspaso: %v %+v", b.fake.Resets(), b.fake.Signing)
	}
	if b.host.traspasos[b.owner] != nil {
		t.Fatal("con el correo abierto en la bóveda, la marca del traspaso sigue")
	}
}

// Si el correo no llega a abrir tras vaciar (Rooms aún no ve el traspaso), el
// siguiente intento abre esa misma bóveda con la marca: no vacía otra vez.
func TestAnfitrionCorreoTraspasoTrasUnFalloNoVaciaOtraVez(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.fake.RecentLogin = true
	b.elige = CorreoEnMatrix
	b.host.adoptar()
	b.esperar()
	b.host.pedirTraspaso()
	b.fallaAbrir = errors.New("la autoridad aún es de Matrix")
	first := b.entregar(b.ultimaPuerta())
	b.esperar()
	if b.montajes != 0 || len(b.estados) != 1 || b.estados[0] != ApplicationFailed {
		t.Fatal("el fallo al abrir no se enseñó")
	}
	resets := len(b.fake.Resets())

	b.fallaAbrir = nil
	b.host.reintentar()
	b.esperar() // decidido: la autoridad sigue siendo de Matrix, con el traspaso pedido
	p := b.ultimaPuerta()
	if p.modo != puertaTraspasoVaciada {
		t.Fatalf("el reintento vuelve a vaciar: modo %d", p.modo)
	}
	second := b.entregar(p)
	b.esperar()
	if second.VaultID() != first.VaultID() || len(b.fake.Resets()) != resets || b.montajes != 1 {
		t.Fatalf("el reintento no abrió la misma bóveda: %v", b.fake.Resets())
	}

	// Y en cuanto la autoridad es de la bóveda, la puerta es la normal.
	b.owner = auth.IdentitySnapshot{}
	b.host.adoptar()
	b.owner = auth.IdentitySnapshot{Issuer: "https://id.example.test", Client: "suite", Subject: "alice", Organization: "acme"}
	b.elige = CorreoEnBoveda
	b.host.adoptar()
	b.esperar()
	if b.ultimaPuerta().modo != puertaNormal {
		t.Fatal("con la autoridad de la bóveda no se abre la puerta normal")
	}
}

// La salida debajo de Matrix suelta Matrix y abre la bóveda nueva del traspaso.
func TestAnfitrionCorreoSalidaDesdeMatrix(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnMatrix
	b.host.adoptar()
	b.esperar()
	b.seguir()
	if b.confirmarDesdeMatrix == nil {
		t.Fatal("sin salida debajo de Matrix")
	}
	b.confirmarDesdeMatrix()
	if b.matrix.retiros != 1 || len(b.puertas) != 1 || b.ultimaPuerta().modo != puertaTraspaso || b.host.matrixPuedeEmpezar() {
		t.Fatal("la salida no soltó Matrix ni abrió la bóveda del traspaso")
	}
}

// Cambiar de cuenta con la bóveda esperando a volver a entrar la cierra.
func TestAnfitrionCorreoCambiarDeCuentaCierraLaBovedaPendiente(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnMatrix
	b.host.adoptar()
	b.esperar()
	b.host.pedirTraspaso()
	// La vuelta sola a Sytue ID no sale (cancelada): la bóveda sigue esperando.
	b.entrar = func() error { return errors.New("cancelado") }
	vault := b.entregar(b.ultimaPuerta())
	b.esperar()
	if b.host.pendiente != vault {
		t.Fatal("la bóveda no espera")
	}
	b.owner = auth.IdentitySnapshot{Issuer: "https://id.example.test", Client: "suite", Subject: "bob", Organization: "acme"}
	b.host.adoptar()
	if !vault.Closed() || b.host.pendiente != nil {
		t.Fatal("la bóveda de la cuenta anterior quedó abierta")
	}
	if b.host.traspasos[auth.IdentitySnapshot{Issuer: "https://id.example.test", Client: "suite", Subject: "alice", Organization: "acme"}] == nil {
		t.Fatal("el traspaso pedido por la cuenta anterior se perdió en la ejecución")
	}
}

// Con Matrix retirada en Rooms (entrega 5) solo se ofrece pasar a la bóveda: la
// pantalla sin «seguir», sin abrir Matrix; confirmar abre la bóveda del traspaso.
func TestAnfitrionCorreoMatrixRetiradaSoloOfrecePasar(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoRetirado
	b.host.adoptar()
	b.esperar()
	if !b.host.va(correoPasar) || b.pasar == nil || b.enseña() != b.pasar || b.seguir != nil {
		t.Fatal("con Matrix retirada no se enseña solo «pasar a la bóveda»")
	}
	if len(b.puertas) != 0 || len(b.matrix.arranco) != 0 || b.host.matrixPuedeEmpezar() || b.oferta != nil {
		t.Fatal("con Matrix retirada se abrió algo antes de confirmar")
	}
	// «Seguir con Matrix» no tiene efecto aquí aunque alguien lo llame.
	b.host.seguirConMatrix()
	if !b.host.va(correoPasar) || len(b.matrix.arranco) != 0 {
		t.Fatal("con Matrix retirada se pudo seguir con Matrix")
	}
	b.confirmar()
	if p := b.ultimaPuerta(); p.modo != puertaTraspaso || b.host.matrixPuedeEmpezar() {
		t.Fatal("confirmar con Matrix retirada no abre la bóveda nueva del traspaso")
	}
}

// Desde que Rooms dijo que Matrix está retirada, la duda no abre Matrix sino
// «Reintentar»; se recuerda en las preferencias de la app y una respuesta de
// Matrix (el conmutador de Rooms apagado) lo olvida.
func TestAnfitrionCorreoDudaConMatrixRetiradaNoAbreMatrix(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoRetirado
	b.host.adoptar()
	b.esperar()
	if !b.host.va(correoPasar) {
		t.Fatal("no se aprendió la retirada")
	}

	// La siguiente lectura no sabe (red, 5xx): ni Matrix ni la salida de vaciar.
	b.elige = CorreoDudoso
	b.host.reintentar()
	b.esperar()
	if !b.host.va(correoSinComprobar) || b.sinComprobar == nil || b.enseña() != b.sinComprobar {
		t.Fatal("la duda con Matrix retirada no enseña «Reintentar»")
	}
	if len(b.matrix.arranco) != 0 || b.host.matrixPuedeEmpezar() || b.oferta != nil || len(b.puertas) != 0 {
		t.Fatal("la duda con Matrix retirada abrió Matrix o la bóveda")
	}

	// Lo recuerda otra ejecución (las preferencias de la app).
	otro := &anfitrionCorreo{retirada: retiradaEnPreferencias(fyne.CurrentApp())}
	if !otro.retirada.sabe(b.owner) || otro.retirada.sabe(auth.IdentitySnapshot{Subject: "bob"}) {
		t.Fatal("la retirada no quedó en las preferencias de esta cuenta")
	}

	// «Reintentar» vuelve a preguntar.
	b.elige = CorreoRetirado
	b.reintentar()
	b.esperar()
	if !b.host.va(correoPasar) || b.enseña() != b.pasar {
		t.Fatal("«Reintentar» no volvió a preguntar a Rooms")
	}

	// Una respuesta de Matrix olvida la retirada: la duda vuelve a ir por Matrix.
	b.elige = CorreoEnMatrix
	b.host.reintentar()
	b.esperar()
	if !b.host.va(correoElegir) || b.seguir == nil {
		t.Fatal("con Matrix confirmada no se ofrece elegir")
	}
	b.elige = CorreoDudoso
	b.host.decidir()
	b.esperar()
	if !b.host.va(correoMatrix) || len(b.matrix.arranco) != 1 || !b.matrix.arranco[0] {
		t.Fatal("olvidada la retirada, la duda no va por Matrix como antes")
	}
}

// Al llegar la clave de desbloqueo desde otra app para la misma cuenta, anfitrionCorreo
// notifica a la puerta en espera; y si el testigo de los recursos ya montados caduca por
// un login/reidentificación de la misma cuenta, reabre limpiamente en vez de quedarse roto.
func TestAnfitrionCorreoNotificaClaveYReabreTrasRotarTestigo(t *testing.T) {
	b := nuevoBancoCorreo(t)
	b.elige = CorreoEnBoveda
	var recursosActuales *recursosCorreoFalsos
	origAbrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (recursosCorreo, repositorioCorreo, error) {
		r, repo, err := origAbrir(ctx, vault)
		if rr, ok := r.(*recursosCorreoFalsos); ok {
			recursosActuales = rr
		}
		return r, repo, err
	}

	b.host.adoptar()
	b.esperar() // decidir -> abre puerta
	if len(b.puertas) != 1 {
		t.Fatalf("esperaba 1 puerta, tuvo %d", len(b.puertas))
	}
	// Mientras espera la clave de la misma cuenta, adoptar notifica a la puerta.
	b.host.adoptar()
	if b.puertas[0].notificaciones != 1 {
		t.Fatalf("adoptar no notificó la clave a la puerta del correo: %d", b.puertas[0].notificaciones)
	}

	// Montar correo sobre la bóveda.
	b.fake.RecentLogin = true
	b.entregar(b.puertas[0])
	b.esperar()
	if b.montajes != 1 || recursosActuales == nil {
		t.Fatalf("no se montó el correo: montajes=%d", b.montajes)
	}
	// Con recursos vigentes, adoptar no reabre.
	b.host.adoptar()
	if len(b.puertas) != 1 {
		t.Fatalf("adoptar reabrió el correo con recursos vigentes: %d", len(b.puertas))
	}

	// Rotación del testigo de la misma cuenta: adoptar reabre automáticamente.
	recursosActuales.errCheck = auth.ErrTrabajoSesion
	b.host.adoptar()
	b.esperar() // decidir -> abre segunda puerta
	if len(b.puertas) != 2 {
		t.Fatalf("adoptar no reabrió el correo tras caducar el testigo: puertas=%d", len(b.puertas))
	}
}
