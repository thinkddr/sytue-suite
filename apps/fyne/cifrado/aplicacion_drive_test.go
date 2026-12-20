// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

type puertaFalsa struct {
	objeto         fyne.CanvasObject
	lista          func(context.Context, *pqvault.Vault)
	vida           context.Context
	vaciando       bool
	cerrada        bool
	notificaciones int
}

func (p *puertaFalsa) Objeto() fyne.CanvasObject   { return p.objeto }
func (p *puertaFalsa) Iniciar(ctx context.Context) { p.vida = ctx }
func (p *puertaFalsa) IniciarVaciando(ctx context.Context) {
	p.vida, p.vaciando = ctx, true
}
func (p *puertaFalsa) NotificarClave() { p.notificaciones++ }
func (p *puertaFalsa) Cerrar()         { p.cerrada = true }

type repoBovedaFalso struct {
	inicializar error
	cierres     atomic.Int32
}

func (r *repoBovedaFalso) Initialize(context.Context) error          { return r.inicializar }
func (r *repoBovedaFalso) Close()                                    { r.cierres.Add(1) }
func (r *repoBovedaFalso) DriveRepository() *privateDrive.Repository { return nil }

type bancoAnfitrionDrive struct {
	t        *testing.T
	banco    *bancoDriveBoveda
	host     *anfitrionDrive
	ui       chan func()
	owner    auth.IdentitySnapshot
	puede    bool
	puertas  []*puertaFalsa
	repos    []*repoBovedaFalso
	recursos []*RecursosBoveda
	montajes int
	detaches int
	vista    fyne.CanvasObject
	fuera    fyne.CanvasObject
	estados  []ApplicationState
}

func nuevoBancoAnfitrionDrive(t *testing.T) *bancoAnfitrionDrive {
	t.Helper()
	fynetest.NewTempApp(t)
	alice := auth.IdentitySnapshot{Issuer: "https://id.example.test", Client: "suite", Subject: "alice", Organization: "acme"}
	b := &bancoAnfitrionDrive{t: t, banco: nuevoBancoDriveBoveda(t), ui: make(chan func(), 8), owner: alice, puede: true, vista: widget.NewLabel("drive"), fuera: widget.NewLabel("sin sesión")}
	b.host = &anfitrionDrive{
		translate: func(k string) string { return k },
		identity:  func() (auth.IdentitySnapshot, bool) { return b.owner, b.owner.Subject != "" },
		puede:     func() bool { return b.puede },
		puerta: func(lista func(context.Context, *pqvault.Vault)) (puertaDrive, error) {
			p := &puertaFalsa{objeto: widget.NewLabel("puerta"), lista: lista}
			b.puertas = append(b.puertas, p)
			return p, nil
		},
		abrir: func(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error) {
			recursos, err := b.banco.fabrica.Abrir(ctx, vault)
			if err != nil {
				return nil, nil, err
			}
			repo := &repoBovedaFalso{}
			b.repos = append(b.repos, repo)
			b.recursos = append(b.recursos, recursos)
			return recursos, repo, nil
		},
		montar: func(_ context.Context, c Cuenta, _ *privateDrive.Repository) (ApplicationView, error) {
			if c.PrivateStorageScope() != scopeDriveBoveda {
				return ApplicationView{}, ErrPrivateResources
			}
			b.montajes++
			return ApplicationView{Object: b.vista, Detach: func() { b.detaches++ }}, nil
		},
		estado:    func(s ApplicationState, _ error) { b.estados = append(b.estados, s) },
		dispatch:  func(f func()) { b.ui <- f },
		slot:      container.NewStack(),
		sinSesion: func() fyne.CanvasObject { return b.fuera },
	}
	t.Cleanup(func() {
		b.host.cerrar()
		for _, r := range b.recursos {
			r.Close()
		}
	})
	return b
}

func (b *bancoAnfitrionDrive) esperar() {
	b.t.Helper()
	select {
	case f := <-b.ui:
		f()
	case <-time.After(10 * time.Second):
		b.t.Fatal("no volvió al hilo de la interfaz")
	}
}

func (b *bancoAnfitrionDrive) enseña() fyne.CanvasObject {
	if len(b.host.slot.Objects) != 1 {
		b.t.Fatalf("enseña %d objetos", len(b.host.slot.Objects))
	}
	return b.host.slot.Objects[0]
}

// Cada cuenta va por la bóveda, sin decidir nada antes: puerta, repositorio sobre
// la bóveda y vista. Cambiar de cuenta lo suelta todo (la bóveda se cierra) y abre
// la puerta de la nueva; salir enseña «Iniciar sesión», no una puerta.
//
// VISTO EN ROJO (2026-12-06): con adoptar abriendo la puerta también sin sesión,
// «sin sesión se enseña una puerta, no Iniciar sesión».
func TestAnfitrionDriveVaPorLaBovedaYSueltaAlCambiarDeCuenta(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	b.host.adoptar()
	if len(b.puertas) != 1 || b.enseña() != b.puertas[0].objeto || b.puertas[0].vida == nil {
		t.Fatal("la cuenta no enseña la puerta de la bóveda iniciada")
	}
	// La puerta abre con la clave de Sytue ID y entrega la bóveda.
	vault := b.banco.abrirBoveda(t)
	b.puertas[0].lista(b.banco.ctx, vault)
	b.esperar()
	if b.montajes != 1 || b.enseña() != b.vista || len(b.estados) != 1 || b.estados[0] != ApplicationReady {
		t.Fatal("la vista sobre la bóveda no se montó", b.montajes, b.estados)
	}
	// Una segunda entrega (puerta vieja o repetida) no monta otra vez y no deja
	// la bóveda abierta.
	otra := b.banco.abrirBoveda(t)
	b.puertas[0].lista(b.banco.ctx, otra)
	if !otra.Closed() || b.montajes != 1 {
		t.Fatal("una entrega repetida se montó o dejó la bóveda abierta")
	}

	b.owner = auth.IdentitySnapshot{Issuer: "https://id.example.test", Client: "suite", Subject: "bob", Organization: "acme"}
	b.host.adoptar()
	if !b.puertas[0].cerrada || b.detaches != 1 {
		t.Fatal("la puerta o la vista de la cuenta anterior siguen")
	}
	deadline := time.Now().Add(5 * time.Second)
	for (b.repos[0].cierres.Load() == 0 || !vault.Closed()) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if b.repos[0].cierres.Load() != 1 || !vault.Closed() {
		t.Fatal("el repositorio o la bóveda de la cuenta anterior siguen abiertos")
	}
	if len(b.puertas) != 2 || b.enseña() != b.puertas[1].objeto || b.puertas[1].vida == nil {
		t.Fatal("la cuenta nueva no va por su puerta de la bóveda")
	}

	b.owner = auth.IdentitySnapshot{}
	b.host.adoptar()
	if !b.puertas[1].cerrada {
		t.Fatal("la puerta de quien salió sigue abierta")
	}
	if len(b.puertas) != 2 || b.enseña() != b.fuera {
		t.Fatal("sin sesión se enseña una puerta, no Iniciar sesión")
	}
}

// Quien usa el Drive solo cuando hace falta (Photos, la ofimática) no abre nada hasta
// que CanStart lo deja; entonces reintentar abre la puerta.
//
// VISTO EN ROJO (2026-12-06): con adoptar abriendo la puerta sin preguntar a
// CanStart, «se abrió la puerta antes de que hiciera falta».
func TestAnfitrionDriveNoAbreHastaQueHaceFalta(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	b.puede = false
	b.host.adoptar()
	if len(b.puertas) != 0 {
		t.Fatal("se abrió la puerta antes de que hiciera falta")
	}
	if len(b.estados) != 0 {
		t.Fatal("sin abrir nada se avisó un estado", b.estados)
	}
	b.host.reintentar()
	if len(b.puertas) != 0 {
		t.Fatal("reintentar abrió la puerta sin que hiciera falta")
	}
	b.puede = true
	b.host.reintentar()
	if len(b.puertas) != 1 || b.enseña() != b.puertas[0].objeto || b.puertas[0].vida == nil {
		t.Fatal("reintentar no abrió la puerta cuando ya hacía falta")
	}
}

// Si el repositorio de la bóveda no inicializa (p. ej. sin recibo de migración en
// la bóveda), no se monta nada y la bóveda se cierra.
//
// VISTO EN ROJO (2026-12-06): sin cerrar el repositorio en inicializada, «la bóveda o
// el repositorio quedaron abiertos tras el fallo».
func TestAnfitrionDriveFalloAlInicializarCierraLaBoveda(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	abrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error) {
		recursos, repo, err := abrir(ctx, vault)
		if repo != nil {
			repo.(*repoBovedaFalso).inicializar = privateDrive.ErrNotReady
		}
		return recursos, repo, err
	}
	b.host.adoptar()
	vault := b.banco.abrirBoveda(t)
	b.puertas[0].lista(b.banco.ctx, vault)
	b.esperar()
	if b.montajes != 0 {
		t.Fatal("se montó una bóveda sin inicializar")
	}
	deadline := time.Now().Add(5 * time.Second)
	for !vault.Closed() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !vault.Closed() || b.repos[0].cierres.Load() != 1 {
		t.Fatal("la bóveda o el repositorio quedaron abiertos tras el fallo")
	}
	// El aviso genérico lleva debajo el código de la comprobación que falló.
	if vacio, ok := b.host.slot.Objects[0].(*ui.Vacio); !ok || vacio.Descripcion != "drive.not_ready" {
		t.Fatalf("el fallo no enseña su código: %#v", b.host.slot.Objects[0])
	}
}

// Una bóveda que abre pero cuyo Drive no carga (recién vaciada, con la fuente ya
// `private`; o con restos de una copia a medias) no se queda en «reintentar»: deja
// vaciar, con casilla, y vacía con una puerta nueva (que suelta antes la fuente,
// AntesDeVaciar).
//
// VISTO EN ROJO (2026-12-06): sin la acción de vaciar en fallarAbierta, «el fallo de
// carga no ofrece vaciar».
func TestAnfitrionDriveFalloAlInicializarDejaVaciarConConfirmacion(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	abrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error) {
		recursos, repo, err := abrir(ctx, vault)
		if repo != nil {
			repo.(*repoBovedaFalso).inicializar = privateDrive.ErrSource
		}
		return recursos, repo, err
	}
	b.host.adoptar()
	b.puertas[0].lista(b.banco.ctx, b.banco.abrirBoveda(t))
	b.esperar()
	vacio, ok := b.enseña().(*ui.Vacio)
	if !ok || vacio.AccionSecundaria == nil {
		t.Fatal("el fallo de carga no ofrece vaciar")
	}
	vaciar := vacio.AccionSecundaria.(*ui.Boton)
	if vaciar.Texto != "vault.empty" {
		t.Fatal("la salida no es vaciar:", vaciar.Texto)
	}
	vaciar.AlPulsar()
	confirmacion, ok := b.enseña().(*fyne.Container)
	if !ok {
		t.Fatal("vaciar no pidió confirmación")
	}
	casillas, peligro := casillasDeConfirmacion(t, confirmacion)
	if !peligro.Inerte {
		t.Fatal("la confirmación no tiene casilla y botón de peligro inerte")
	}
	// Sin la casilla no se vacía nada.
	peligro.Tapped(nil)
	if len(b.puertas) != 1 {
		t.Fatal("vació sin la casilla")
	}
	// Las dos: la de vaciar y la de soltar la fuente (D18).
	marcar(casillas...)
	if peligro.Inerte {
		t.Fatal("las casillas no habilitan vaciar")
	}
	peligro.Tapped(nil)
	if len(b.puertas) != 2 || !b.puertas[1].vaciando || b.puertas[1].vida == nil {
		t.Fatal("vaciar no abrió una puerta nueva vaciando")
	}
	if !b.puertas[0].cerrada {
		t.Fatal("la puerta anterior sigue")
	}
}

// En Photos y PDF, un fallo pasajero al cargar el Drive de la bóveda ya abierta (un
// 503 al leer la fuente, sin red) deja reintentar y nada más: «Vaciar» ahí soltaba la
// fuente descartando lo escrito desde la migración y estrenaba la bóveda del Drive
// entero, y lo ofrecía ante cualquier fallo, también los que reintentar arregla.
//
// VISTO EN ROJO (2026-12-06): «un 503 al cargar ofrece vaciar el Drive entero».
func TestAnfitrionDriveFalloPasajeroNoOfreceVaciar(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	abrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error) {
		recursos, repo, err := abrir(ctx, vault)
		if repo != nil {
			repo.(*repoBovedaFalso).inicializar = &api.Error{Status: 503}
		}
		return recursos, repo, err
	}
	b.host.adoptar()
	b.puertas[0].lista(b.banco.ctx, b.banco.abrirBoveda(t))
	b.esperar()
	vacio, ok := b.enseña().(*ui.Vacio)
	if !ok || vacio.Accion == nil {
		t.Fatal("el fallo pasajero no deja reintentar")
	}
	if vacio.AccionSecundaria != nil {
		t.Fatal("un 503 al cargar ofrece vaciar el Drive entero")
	}
}

// El Drive de paso (DriveOficina: «Guardar en Drive» de Docus, Calcus y Diapos, y
// «Adjuntar de Drive» de Mail) no vacía. Su bóveda abrió y su Drive no cargó: vaciar
// desde ahí soltaba la fuente y borraba el Drive entero —originales de Photos, PDF,
// adjuntos— desde un botón de la ofimática que dice «los datos de esta app». La ADR
// 0091 lo remite a la app Drive, que es la que enseña el Drive entero.
//
// VISTO EN ROJO (2026-12-06): «el Drive de paso ofrece vaciar el Drive entero».
func TestAnfitrionDriveDePasoNoOfreceVaciar(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	b.host.sinVaciar = true
	abrir := b.host.abrir
	b.host.abrir = func(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error) {
		recursos, repo, err := abrir(ctx, vault)
		if repo != nil {
			repo.(*repoBovedaFalso).inicializar = privateDrive.ErrSource
		}
		return recursos, repo, err
	}
	b.host.adoptar()
	b.puertas[0].lista(b.banco.ctx, b.banco.abrirBoveda(t))
	b.esperar()
	vacio, ok := b.enseña().(*ui.Vacio)
	if !ok || vacio.Accion == nil {
		t.Fatal("el fallo de carga del Drive de paso no deja reintentar")
	}
	if vacio.AccionSecundaria != nil {
		t.Fatal("el Drive de paso ofrece vaciar el Drive entero")
	}
}

// La puerta (ADR 0086) es la de Sytue ID: su servidor está atado a la cuenta.
func TestSesionBovedaDeCuentaNoLlevaElTokenDeOtraCuenta(t *testing.T) {
	session := auth.NewSession(factoryTokens("alice"), nil, nil)
	alice := session.SnapshotIdentity()
	if _, err := (sesionBovedaDeCuenta{session: session, owner: alice}).AccessToken(t.Context()); err != nil {
		t.Fatal(err)
	}
	bob := alice
	bob.Subject = "bob"
	if _, err := (sesionBovedaDeCuenta{session: session, owner: bob}).AccessToken(t.Context()); !errors.Is(err, auth.ErrAuthorizationChanged) {
		t.Fatal("la sesión de alice dio su token a la bóveda de bob", err)
	}
}

// Al recibir un cambio de sesión de la misma cuenta, anfitrionDrive notifica la clave
// a la puerta en espera y reabre automáticamente si el testigo de los recursos ya
// montados dejó de ser vigente (p. ej. tras desbloquear/reidentificar desde otra app).
func TestAnfitrionDriveNotificaClaveYReabreTrasRotarTestigo(t *testing.T) {
	b := nuevoBancoAnfitrionDrive(t)
	b.host.adoptar()
	if len(b.puertas) != 1 {
		t.Fatalf("esperaba 1 puerta, tuvo %d", len(b.puertas))
	}
	// Mientras espera la clave de la misma cuenta, adoptar avisa a la puerta.
	b.host.adoptar()
	if b.puertas[0].notificaciones != 1 {
		t.Fatalf("adoptar no notificó la clave a la puerta en espera: %d", b.puertas[0].notificaciones)
	}

	// Una vez montada, cerrar la bóveda subyacente (simulando un testigo rotado de la
	// misma cuenta) hace que adoptar reabra limpiamente en vez de dejar la app colgada.
	vault1 := b.banco.abrirBoveda(t)
	b.puertas[0].lista(b.banco.ctx, vault1)
	b.esperar()
	if b.montajes != 1 {
		t.Fatalf("no se montó la vista inicial: %d", b.montajes)
	}
	// Con los recursos vigentes, adoptar no reabre nada.
	b.host.adoptar()
	if len(b.puertas) != 1 {
		t.Fatalf("adoptar reabrió con recursos vigentes: %d", len(b.puertas))
	}

	vault1.Close()
	b.host.adoptar()
	if len(b.puertas) != 2 || b.detaches != 1 {
		t.Fatalf("adoptar no reabrió tras invalidarse los recursos: puertas=%d detaches=%d", len(b.puertas), b.detaches)
	}
	vault2 := b.banco.abrirBoveda(t)
	b.puertas[1].lista(b.banco.ctx, vault2)
	b.esperar()
	if b.montajes != 2 {
		t.Fatalf("no se remontó tras reabrir: %d", b.montajes)
	}

	// También reintentar reabre si los recursos montados dejaron de ser vigentes.
	vault2.Close()
	b.host.reintentar()
	if len(b.puertas) != 3 {
		t.Fatalf("reintentar no reabrió con recursos caducados: puertas=%d", len(b.puertas))
	}
}
