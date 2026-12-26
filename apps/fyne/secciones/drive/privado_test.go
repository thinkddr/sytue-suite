// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/apps/drive"
	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type repoPantalla struct {
	api.DriveData
	iniciar                           func(context.Context) error
	reanudar                          func(context.Context) error
	refrescar                         func(context.Context) error
	cerrados, reanudados, refrescados atomic.Int32
}

func (*repoPantalla) PrivateStorageScope() storage.Scope {
	return storage.Scope{Tenant: "org", Subject: "owner", Product: "drive"}
}

func (r *repoPantalla) Initialize(ctx context.Context) error {
	if r.iniciar != nil {
		return r.iniciar(ctx)
	}
	return ctx.Err()
}

func (r *repoPantalla) ResumeUploads(ctx context.Context) ([]api.File, error) {
	r.reanudados.Add(1)
	if r.reanudar != nil {
		return nil, r.reanudar(ctx)
	}
	return nil, ctx.Err()
}

func (r *repoPantalla) Refresh(ctx context.Context) error {
	r.refrescados.Add(1)
	if r.refrescar != nil {
		return r.refrescar(ctx)
	}
	return ctx.Err()
}
func (r *repoPantalla) Close() { r.cerrados.Add(1) }

type vistaDePrueba struct {
	identidad auth.IdentitySnapshot
	montajes  int
}

func controladorEn(t *testing.T) (*drivePrivado, *repoPantalla, chan func(), context.CancelFunc, *vistaDePrueba) {
	t.Helper()
	app := test.NewApp()
	app.Settings().SetTheme(tema.Sytue{})
	t.Cleanup(app.Quit)
	tr, err := i18n.New("es", i18n.Common(), catalogos.Drive())
	if err != nil {
		t.Fatal(err)
	}
	vista := &vistaDePrueba{identidad: auth.IdentitySnapshot{Issuer: "https://id.example", Client: "native", Subject: "owner", Organization: "org"}}
	queue := make(chan func(), 128)
	ctx, cancel := context.WithCancel(t.Context())
	repo := &repoPantalla{}
	d := &drivePrivado{panel: &cifrado.Panel{}, cuenta: vista.identidad, dentro: true, identidad: func() (auth.IdentitySnapshot, bool) { return vista.identidad, true }, despachar: func(fn func()) { queue <- fn }, avisar: func(error) {}, montar: func(context.Context, repositorioPrivado) (*drive.Pantalla, error) {
		vista.montajes++
		return drive.NuevaPantalla(tr, nil, nil, nil), nil
	}}
	d.instalar()
	d.ciclo = &cicloDrive{ctx: ctx, repo: repo}
	t.Cleanup(func() {
		cancel()
		if drain := d.retirar(); drain != nil {
			drain()
		}
	})
	return d, repo, queue, cancel, vista
}

func uiPaso(t *testing.T, queue chan func()) {
	t.Helper()
	select {
	case fn := <-queue:
		fn()
	case <-time.After(5 * time.Second):
		t.Fatal("controller did not dispatch UI work")
	}
}

func TestDrivePrivadoNoMuestraDatosHastaConfirmarLaImportacion(t *testing.T) {
	d, repo, queue, _, vista := controladorEn(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	repo.iniciar = func(ctx context.Context) error {
		close(entered)
		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}
		return nil
	}
	d.preparar(d.ciclo.ctx)
	<-entered
	if vista.montajes != 0 || d.pantalla != nil {
		t.Fatal("partial import exposed a screen")
	}
	// Releasing the source is separate from the UI dispatcher and SDK transport.
	unblock()
	uiPaso(t, queue)
	if vista.montajes != 1 || d.pantalla == nil {
		t.Fatal("complete private import did not activate screen")
	}
}

func TestDrivePrivadoDescartaLaImportacionAnteriorYLasAccionesPendientes(t *testing.T) {
	d, repo, queue, cancel, vista := controladorEn(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	repo.iniciar = func(context.Context) error { close(entered); <-release; return nil }
	queued := 0
	d.cuandoLista(func(*drive.Pantalla) { queued++ })
	d.preparar(d.ciclo.ctx)
	<-entered
	cancel()
	drain := d.retirar()
	drained := make(chan struct{})
	go func() { drain(); close(drained) }()
	vista.identidad.Subject = "next-account"
	select {
	case <-drained:
		t.Fatal("repository teardown did not wait for initial import")
	case <-time.After(100 * time.Millisecond):
	}
	unblock()
	<-drained
	uiPaso(t, queue)
	if vista.montajes != 0 || queued != 0 || repo.cerrados.Load() != 1 || d.pantalla != nil {
		t.Fatal("stale import activated or retained the old presenter")
	}
}

func TestDrivePrivadoUnOrigenInvalidoNoActivaNiReanuda(t *testing.T) {
	d, repo, queue, _, vista := controladorEn(t)
	repo.iniciar = func(context.Context) error { return errors.New("invalid source") }
	d.preparar(d.ciclo.ctx)
	uiPaso(t, queue)
	if vista.montajes != 0 || repo.reanudados.Load() != 0 || d.pantalla != nil {
		t.Fatal("invalid import reached the app")
	}
}

func TestDrivePrivadoElMismoUsuarioNoRevalidaUnInicioDeSesionAnterior(t *testing.T) {
	d, repo, _, _, vista := controladorEn(t)
	d.ciclo.validar = func(context.Context) error { return auth.ErrAuthorizationChanged }
	called := false
	d.cuandoLista(func(*drive.Pantalla) { called = true })
	d.preparar(d.ciclo.ctx)
	if called || vista.montajes != 0 || repo.reanudados.Load() != 0 || d.ciclo.ocupado {
		t.Fatal("an expired persisted witness revived the same-account presenter")
	}
}

func TestDrivePrivadoUnaAccionPendientePuedeCerrarSinReanudar(t *testing.T) {
	d, repo, queue, cancel, _ := controladorEn(t)
	var drain func()
	d.cuandoLista(func(*drive.Pantalla) {
		cancel()
		drain = d.retirar()
	})
	d.preparar(d.ciclo.ctx)
	uiPaso(t, queue)
	if drain == nil || d.pantalla != nil || repo.reanudados.Load() != 0 {
		t.Fatal("queued close started a new job or retained the presenter")
	}
	drain()
	if repo.cerrados.Load() != 1 {
		t.Fatal("queued close did not drain its repository")
	}
}

func TestDrivePrivadoLaReanudacionNoBloqueaLaPantallaYSeDrenaAlCerrar(t *testing.T) {
	d, repo, queue, cancel, vista := controladorEn(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	repo.reanudar = func(context.Context) error { close(entered); <-release; return nil }
	d.preparar(d.ciclo.ctx)
	uiPaso(t, queue)
	<-entered
	if vista.montajes != 1 || d.pantalla == nil {
		t.Fatal("background uploads blocked the private screen")
	}
	cancel()
	drain := d.retirar()
	done := make(chan struct{})
	go func() { drain(); close(done) }()
	select {
	case <-done:
		t.Fatal("SDK cleanup could overtake an upload job")
	case <-time.After(100 * time.Millisecond):
	}
	unblock()
	<-done
	uiPaso(t, queue)
	if repo.cerrados.Load() != 1 || d.pantalla != nil {
		t.Fatal("late upload completion restored closed screen")
	}
}

// repoQueAvisa tiene algo que no se puede enseñar, y dice cuándo algo quedó en otro sitio.
type repoQueAvisa struct {
	*repoPantalla
	movido func()
}

func (r *repoQueAvisa) OnDisplaced(f func())                  { r.movido = f }
func (r *repoQueAvisa) SetAside(context.Context) (int, error) { return 2, nil }

// Las dos cosas que la bóveda dice sin que nadie se las pregunte salen en la pantalla.
func TestDriveAvisaDeLoMovidoYDeLoQueNoSePuedeLeer(t *testing.T) {
	d, repo, queue, _, _ := controladorEn(t)
	avisa := &repoQueAvisa{repoPantalla: repo}
	d.ciclo.repo = avisa
	d.preparar(d.ciclo.ctx)
	uiPaso(t, queue)
	w := test.NewWindow(d.pantalla.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 700))
	quiero := func(texto string) {
		t.Helper()
		for range 500 {
			select {
			case fn := <-queue:
				fn()
			case <-time.After(10 * time.Millisecond):
			}
			for _, o := range test.LaidOutObjects(w.Content()) {
				if tx, ok := o.(*canvas.Text); ok && strings.Contains(tx.Text, texto) {
					return
				}
			}
		}
		t.Fatalf("no sale en pantalla «%s»", texto)
	}
	quiero("Algo de tu Drive no se puede leer")
	avisa.movido()
	quiero("Otro dispositivo eliminó esa carpeta")
}

func TestDrivePrivadoAgrupaRefrescosSinReproducirCallbacksViejos(t *testing.T) {
	d, repo, queue, _, _ := controladorEn(t)
	c := d.ciclo
	c.repo = repo
	entered := make(chan struct{}, 2)
	gates := [2]chan struct{}{make(chan struct{}), make(chan struct{})}
	var once [2]sync.Once
	unblock := func(n int) { once[n].Do(func() { close(gates[n]) }) }
	t.Cleanup(func() { unblock(0); unblock(1) })
	var calls atomic.Int32
	repo.refrescar = func(context.Context) error { n := calls.Add(1) - 1; entered <- struct{}{}; <-gates[n]; return nil }
	old, last := 0, 0
	d.refrescar(c, func() { old++ })
	<-entered
	d.refrescar(c, func() { last++ })
	unblock(0)
	uiPaso(t, queue)
	<-entered
	unblock(1)
	uiPaso(t, queue)
	if old != 0 || last != 1 || repo.refrescados.Load() != 2 {
		t.Fatal("refresh did not coalesce the pending view", old, last, repo.refrescados.Load())
	}
}

func TestDriveConsentimientoNoBloqueaUIYSeDrenaAntesDeRetirarSDK(t *testing.T) {
	d, repo, queue, cancel, _ := controladorEn(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	activated := 0
	d.autorizarAlmacen(d.ciclo.ctx, func(context.Context) error { close(entered); <-release; return nil }, func() { activated++ })
	<-entered
	if !d.ciclo.ocupado || activated != 0 {
		t.Fatal("Drive created its repository before storage consent")
	}
	d.autorizarAlmacen(d.ciclo.ctx, func(context.Context) error { t.Error("duplicate storage consent started"); return nil }, func() { activated++ })
	cancel()
	drain := d.retirar()
	drained := make(chan struct{})
	go func() { drain(); close(drained) }()
	select {
	case <-drained:
		t.Fatal("SDK teardown overtook pending storage consent")
	case <-time.After(100 * time.Millisecond):
	}
	unblock()
	<-drained
	uiPaso(t, queue)
	if activated != 0 || repo.cerrados.Load() != 1 {
		t.Fatal("retired storage consent activated a repository")
	}
}

func TestDriveConsentimientoRechazadoPermiteReintentarSinMontarRepositorio(t *testing.T) {
	d, _, queue, _, _ := controladorEn(t)
	denied := errors.New("consent denied")
	failures, activated := 0, 0
	d.avisar = func(err error) {
		if !errors.Is(err, denied) {
			t.Error("storage consent failure changed", err)
		}
		failures++
	}
	d.autorizarAlmacen(d.ciclo.ctx, func(context.Context) error { return denied }, func() { activated++ })
	uiPaso(t, queue)
	if d.ciclo.ocupado || failures != 1 || activated != 0 {
		t.Fatal("denied storage consent opened repository or blocked retry")
	}
	d.autorizarAlmacen(d.ciclo.ctx, func(context.Context) error { return nil }, func() { activated++ })
	uiPaso(t, queue)
	if d.ciclo.ocupado || activated != 1 {
		t.Fatal("accepted retry failed to open original storage lifetime")
	}
}

// controladorDeBoveda es el controlador como lo deja main con el Drive en la bóveda:
// sin panel de Matrix, sin instalar y sin despachar propio, así que lo que vuelve al
// hilo de la interfaz va por el de Fyne. pasos lo hace correr desde la prueba.
func controladorDeBoveda(t *testing.T) (*drivePrivado, *repoPantalla, *vistaDePrueba, func(func() bool)) {
	t.Helper()
	d, repo, _, _, vista := controladorEn(t)
	d.panel, d.despachar = nil, nil
	pasos := func(listo func() bool) {
		t.Helper()
		limite := time.Now().Add(5 * time.Second)
		for !listo() {
			if time.Now().After(limite) {
				t.Fatal("el Drive de la bóveda no volvió al hilo de la interfaz")
			}
			fyne.DoAndWait(func() {})
			time.Sleep(time.Millisecond)
		}
	}
	return d, repo, vista, pasos
}

// v4.0.17 en iOS: con el Drive en la bóveda nadie ponía despachar (solo instalar, que
// es del panel de Matrix) y la app se cerraba al terminar de abrir el repositorio.
func TestDriveDeLaBovedaSeAbreSinPanelNiDespachador(t *testing.T) {
	d, repo, vista, pasos := controladorDeBoveda(t)
	d.preparar(d.ciclo.ctx)
	pasos(func() bool { return d.pantalla != nil && repo.reanudados.Load() == 1 })
	if vista.montajes != 1 {
		t.Fatalf("montajes = %d, quería 1", vista.montajes)
	}
	// Recargar, al volver de reanudar, también refresca y se queda con el aviso de
	// listo; basta con que el refresco termine y vuelva por el mismo hilo.
	d.refrescar(d.ciclo, nil)
	pasos(func() bool { return repo.refrescados.Load() > 0 && !d.ciclo.ocupado })
}

// Sin panel no hay recuperación de Matrix que abrir: se avisa, sin cerrarse.
func TestDriveDeLaBovedaAvisaSiPideRecuperarSinPanel(t *testing.T) {
	d, repo, vista, pasos := controladorDeBoveda(t)
	repo.iniciar = func(context.Context) error { return mx.ErrRecoveryRequired }
	var avisos []error
	d.avisar = func(err error) { avisos = append(avisos, err) }
	d.preparar(d.ciclo.ctx)
	pasos(func() bool { return len(avisos) > 0 })
	if !errors.Is(avisos[0], mx.ErrRecoveryRequired) || vista.montajes != 0 || d.ciclo.ocupado {
		t.Fatalf("avisos = %v, montajes = %d, ocupado = %v", avisos, vista.montajes, d.ciclo.ocupado)
	}
}

// Con la bóveda ya abierta, que su Drive no cargue no se arregla reintentando: la
// fuente volvió a `legacy` con la bóveda llena (begin_items, al cortarse un soltar o
// un vaciado a medias), o la importación no cuadra. Photos y PDF ofrecen vaciar; Sytue
// Drive, que es la app del Drive entero, se quedaba en «Reintentar» para siempre.
//
// VISTO EN ROJO (2026-12-06): «el Drive de la bóveda no cargó y no ofreció vaciar:
// abiertas = [], avisos = [begin_items: drive: invalid or changed private migration
// source]».
func TestDriveDeLaBovedaQueAbreYNoCargaOfreceVaciar(t *testing.T) {
	d, repo, vista, pasos := controladorDeBoveda(t)
	noCuadra := fmt.Errorf("begin_items: %w", privateDrive.ErrSource)
	repo.iniciar = func(context.Context) error { return noCuadra }
	var abiertas, avisos []error
	d.avisar = func(err error) { avisos = append(avisos, err) }
	d.avisarAbierta = func(err error) { abiertas = append(abiertas, err) }
	d.preparar(d.ciclo.ctx)
	pasos(func() bool { return len(abiertas)+len(avisos) > 0 && !d.ciclo.ocupado })
	if len(abiertas) != 1 || !errors.Is(abiertas[0], privateDrive.ErrSource) || len(avisos) != 0 {
		t.Fatalf("el Drive de la bóveda no cargó y no ofreció vaciar: abiertas = %v, avisos = %v", abiertas, avisos)
	}
	// Montar la vista también es cargar el Drive de la bóveda abierta: va al mismo
	// aviso, que decide si ofrece vaciar (cifrado.ConVaciarTrasFallo: con este fallo,
	// que no es de lo guardado, no).
	repo.iniciar = nil
	sinVista := errors.New("sin vista")
	d.montar = func(context.Context, repositorioPrivado) (*drive.Pantalla, error) { return nil, sinVista }
	d.preparar(d.ciclo.ctx)
	pasos(func() bool { return len(abiertas)+len(avisos) > 1 && !d.ciclo.ocupado })
	if len(abiertas) != 2 || !errors.Is(abiertas[1], sinVista) || len(avisos) != 0 || vista.montajes != 0 {
		t.Fatalf("la vista del Drive de la bóveda no se montó y no ofreció vaciar: abiertas = %v, avisos = %v", abiertas, avisos)
	}
}

// Vaciar es para la cuenta que lo confirmó y una sola vez: la puerta siguiente de esa
// cuenta arranca vaciando; si la sesión cambia de cuenta antes, nadie vacía nada.
//
// VISTO EN ROJO (2026-12-06): «vaciar no volvió a abrir la puerta: iniciados = 0».
func TestDriveVaciarReabreLaPuertaVaciandoSoloParaQuienLoConfirmo(t *testing.T) {
	d, _, vista, _ := controladorDeBoveda(t)
	d.bloqueado = func(bool) {}
	iniciados := 0
	d.iniciar = func(context.Context, func(context.Context, repositorioPrivado, func(context.Context) error)) error {
		iniciados++
		return nil
	}
	propia := storage.Scope{Tenant: vista.identidad.Organization, Subject: vista.identidad.Subject, Product: "drive"}
	d.vaciarBoveda()
	if iniciados != 1 {
		t.Fatalf("vaciar no volvió a abrir la puerta: iniciados = %d", iniciados)
	}
	if !d.tomarVaciado(propia) {
		t.Fatal("la puerta de quien confirmó vaciar no arranca vaciando")
	}
	if d.tomarVaciado(propia) {
		t.Fatal("vaciar se repite sin otra confirmación")
	}
	d.vaciarBoveda()
	vista.identidad.Subject = "otra"
	d.cambiar()
	otra := storage.Scope{Tenant: propia.Tenant, Subject: "otra", Product: "drive"}
	if d.tomarVaciado(otra) || d.tomarVaciado(propia) {
		t.Fatal("un vaciado confirmado sobrevivió al cambio de cuenta")
	}
}

// Al recibir un cambio de sesión de la misma cuenta, drivePrivado notifica la clave
// mientras espera la puerta y reabre automáticamente si el testigo del ciclo montado
// dejó de ser vigente (p. ej. tras un desbloqueo o reidentificación en otra app).
func TestDrivePrivadoNotificaClaveYReabreTrasTestigoCaducado(t *testing.T) {
	d, _, _, _ := controladorDeBoveda(t)
	d.bloqueado = func(bool) {}
	notificaciones := 0
	d.notificarClave = func() { notificaciones++ }
	iniciados := 0
	d.iniciar = func(context.Context, func(context.Context, repositorioPrivado, func(context.Context) error)) error {
		iniciados++
		return nil
	}

	// Mientras espera a abrirse (pantalla == nil), cambiar notifica la clave sin reiniciar.
	d.cambiar()
	if notificaciones != 1 || iniciados != 0 {
		t.Fatalf("cambiar debía notificar la clave sin reiniciar: notif=%d init=%d", notificaciones, iniciados)
	}

	// Si el testigo del ciclo caduca (misma cuenta), cambiar cierra y reabre limpiamente.
	d.ciclo.validar = func(context.Context) error { return auth.ErrTrabajoSesion }
	d.cambiar()
	if iniciados != 1 {
		t.Fatalf("cambiar no reabrió tras caducar el testigo de la misma cuenta: init=%d", iniciados)
	}
}
