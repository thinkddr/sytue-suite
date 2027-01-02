// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package cifrado owns the shared native device verification and recovery panel.
package cifrado

// Reuses the maintained Matrix SDK and the existing suite dialog components.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/crypto/verificationhelper"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Panel owns the native device lifecycle. All UI state stays on Fyne's thread;
// network/crypto operations run outside it. Access tokens and recovery secrets
// never enter application metadata services or persistent UI preferences.
type Panel struct {
	nativeRecovery bool
	Lienzo         func() fyne.Canvas
	Traducir       func(string) string
	Copiar         func(string)
	Avisar         func(string)
	Bootstrap      func(context.Context) (mx.Bootstrap, error)
	AlContexto     func(context.Context)
	// AlCerrar detaches application views on the UI thread and returns optional
	// background cleanup. SDK key teardown and the next open wait for that cleanup.
	AlCerrar func() func()
	Personas func() []Persona
	// Custodio guarda la clave de recuperación envuelta con la clave de desbloqueo de
	// la persona (ADR 0084). La cuenta la elige el bootstrap de este panel.
	Custodio CustodioClave
	// Desbloqueo da la clave de desbloqueo que trajo el inicio de sesión en Sytue ID
	// (con la sesión, compartida entre las apps nativas) y lo que abre los envoltorios
	// de la ADR 0082; vacía si este dispositivo no la tiene. ConSesion la conecta.
	Desbloqueo func() Material
	// OlvidarLegado retira de la sesión lo que abría los envoltorios de la ADR 0082 una
	// vez pasados al tipo nuevo.
	OlvidarLegado func(context.Context)
	// IniciarSesion vuelve a entrar en Sytue ID pidiendo la clave (prompt=login), y con
	// `legado` los envoltorios de la ADR 0082 que abrir. Es la ÚNICA forma de
	// desbloquear que ofrece este panel: aquí no se teclea nada.
	IniciarSesion func(ctx context.Context, legado string) error
	// SalidasSinClave (D4), si está con AnadirPasskey, pregunta a Sytue ID qué salida
	// tiene la cuenta sin la clave de desbloqueo (api.Account.SalidasDelCandado): si
	// una passkey crearía la clave (cuenta SSO sin contraseña de Sytue), ofrece
	// «Añadir una passkey» y, si no tiene ninguna passkey, no va sola a Sytue ID.
	SalidasSinClave func(context.Context) (api.SalidasDelCandado, error)
	// AnadirPasskey (D4) abre el alta de una passkey en Sytue ID con la autorización de
	// la app de vuelta, y espera a que vuelva con la clave
	// (sesion.Suite.EntrarParaAnadirPasskey).
	AnadirPasskey func(context.Context) error
	// SoltarFuente es «Vaciar y volver a los datos del servidor» (ADR 0086): la
	// salida de una app de registros que tiene sus datos en Matrix, abra o no. Devuelve la
	// fuente del servidor a como estaba al congelarse; lo escrito después en
	// Matrix se pierde. Nil: sin esa salida (Rooms, Drive, Mail).
	SoltarFuente func(context.Context) error
	// SoltarSinIdentificar: la salida no pasa por Sytue ID (Drive vuelve a la
	// copia del servidor dentro de su bóveda, sin tocar el servidor), así que el
	// paso no avisa de que habrá que volver a iniciar sesión.
	SoltarSinIdentificar bool
	// Discreto: la app se usa mientras el dispositivo se abre (Rooms), así que el
	// panel no tapa nada al arrancar. Solo sale si la persona tiene que hacer algo, y
	// entonces se quita solo en cuanto queda abierto (ADR 0100). Sin esto, el panel
	// acompaña toda la apertura: es lo de las apps que sin él no tienen qué enseñar.
	Discreto            bool
	Licencias           string
	Base                mx.Config
	Login               func(context.Context, mx.Config) (*mx.Client, error)
	Abrir               func(string) error
	AlLista             func(context.Context)
	AlEsperar           func() // la apertura no sigue sin la persona
	AlEvento            func(mx.DecryptedEvent, error)
	AlPoderLeer         func() // lo que no se pudo abrir puede abrirse ya (mx.Config.Readable)
	mu                  sync.RWMutex
	client              *mx.Client
	closing             <-chan struct{}
	parent              context.Context
	ctx                 context.Context
	cancel              context.CancelFunc
	generation          uint64
	body, footer        *fyne.Container
	emblema             *ui.EmblemaDesbloqueo
	dialog              *ui.Dialogo
	busy                bool
	status              mx.VerificationStatus
	txn                 id.VerificationTransactionID
	verifyUser          string
	diag                Diagnostico
	comparison          string
	verificationWaiting bool
	authWait            chan bool
	workers             atomic.Pointer[PanelWorkers]
	localWork           *offline.WorkGate
	clients             map[*mx.Client]bool

	// entroSolo: el panel ya fue solo a Sytue ID a por la clave de desbloqueo (ver
	// irSoloAEntrar). Una vez por inicio: si a la vuelta sigue sin ella, queda el botón.
	entroSolo bool
	// salidas: falta la clave y es lo que Sytue ID dice que le sirve a la cuenta
	// (SalidasSinClave). Vacío, lo de siempre.
	salidas api.SalidasDelCandado
	// dejarDeEsperar y esperaCancelada se protegen con c.mu: CancelarEspera puede
	// llamarse desde un menú o cierre mientras se espera al navegador.
	dejarDeEsperar  context.CancelFunc
	esperaCancelada bool
	anadiendo       bool

	// salioSolo: el panel lo sacó la app (ensenar) y no la persona, así que también
	// se quita solo. conectoSolo: ya se fue una vez a conectar este dispositivo.
	salioSolo, conectoSolo bool
	// falloAlAbrir: lo guardado en este dispositivo no abrió (sin red, sobre todo). Se
	// reintenta abrirlo, que no da de alta otro dispositivo como sí hace conectar.
	falloAlAbrir        bool
	falloSincronizacion bool
	falloRevision       bool
	// abriendo se cierra cuando la apertura acaba, abra o no. Lo protege c.mu.
	abriendo chan struct{}
}

// ClienteAlAbrir es Cliente para quien pide datos nada más arrancar: si el
// dispositivo se está abriendo, espera a que acabe en vez de contestar que no hay, y
// los mensajes salen ya descifrados de una vez. No espera más de `limite`, ni a la
// persona: con eso llegará AlLista y se vuelve a pedir. Nunca desde el hilo de la
// interfaz, que es donde acaba la apertura.
func (c *Panel) ClienteAlAbrir(ctx context.Context, limite time.Duration) (*mx.Client, error) {
	c.mu.RLock()
	abriendo := c.abriendo
	c.mu.RUnlock()
	if abriendo != nil {
		reloj := time.NewTimer(limite)
		defer reloj.Stop()
		select {
		case <-abriendo:
		case <-reloj.C:
			c.acabarApertura() // que el siguiente no vuelva a esperar lo mismo
		case <-ctx.Done():
		}
	}
	return c.Cliente(ctx)
}

// Preparando dice si el dispositivo se está abriendo todavía, y por tanto lo que no se
// lee puede leerse enseguida. En el hilo de la interfaz.
func (c *Panel) Preparando() bool { return c.busy && !c.listo() }

func (c *Panel) empezarApertura() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.abriendo == nil {
		c.abriendo = make(chan struct{})
	}
}

func (c *Panel) acabarApertura() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.abriendo != nil {
		close(c.abriendo)
		c.abriendo = nil
	}
}

// ensenar saca el panel cuando hace falta la persona, si es Discreto y no está ya.
func (c *Panel) ensenar() {
	if !c.Discreto || c.dialog != nil {
		return
	}
	c.AbrirPanel()
	c.salioSolo = c.dialog != nil
}

// faltaLaPersona: la apertura se quedó a medias y sola no sigue.
func (c *Panel) faltaLaPersona() {
	c.ensenar()
	if c.AlEsperar != nil {
		c.AlEsperar()
	}
}

func (c *Panel) Cliente(ctx context.Context) (*mx.Client, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.client == nil {
		return nil, mx.ErrLoginRequired
	}
	return c.client, nil
}

func (c *Panel) Iniciar(ctx context.Context, subject, tenant string) {
	c.Cerrar() //nolint:contextcheck // Old-device shutdown is detached before the new lifecycle begins.
	c.parent = ctx
	ctx, c.cancel = context.WithCancel(ctx)
	c.ctx = ctx
	c.mu.Lock()
	if c.workers.Load() == nil {
		c.localWork = offline.NewWorkGate(ctx)
	}
	c.mu.Unlock()
	if c.AlContexto != nil {
		c.AlContexto(ctx)
	}
	c.Base.Subject, c.Base.Tenant = subject, tenant
	c.Base.VerificationCallbacks = c
	if c.AlPoderLeer != nil {
		c.Base.Readable = func() { fyne.Do(c.AlPoderLeer) }
	}
	c.entroSolo, c.conectoSolo, c.falloAlAbrir = false, false, false
	c.empezarApertura()
	c.generation++
	generation := c.generation
	c.busy = true
	if !c.Discreto {
		c.AbrirPanel() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	}
	cfg := c.Base
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		if err := c.esperarCierre(job); err != nil {
			return
		}
		bootstrap, err := c.Bootstrap(job)
		cfg.Bootstrap = bootstrap
		var client *mx.Client
		if err == nil {
			client, err = mx.Open(job, cfg)
		}
		c.remember(client, worker)
		accepted := job.Err() == nil
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) {
				if client != nil {
					go c.releaseClient(client, worker)
				}
				return
			}
			c.Base = cfg
			c.busy = false
			if err != nil {
				nuevo := errors.Is(err, mx.ErrLoginRequired)
				c.falloAlAbrir = !nuevo
				c.acabarApertura()
				if !nuevo {
					c.falloCon("abrir", err)
				}
				c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
				if nuevo {
					c.conectarSolo() //nolint:contextcheck // Como conectar: vive con el ciclo del dispositivo (c.ctx).
				} else {
					c.faltaLaPersona() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
				}
				return
			}
			c.instalar(client) //nolint:contextcheck // The UI installs future actions bound to the retained device lifetime.
		})
	})
}

func (c *Panel) instalar(client *mx.Client) {
	c.mu.Lock()
	c.client = client
	c.mu.Unlock()
	ctx, generation := c.ctx, c.generation
	c.busy = true
	c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	c.runWork(ctx, generation, true, func(job context.Context, worker *PanelWorkers) {
		err := client.Sync(job, func(value mx.DecryptedEvent, err error) {
			fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
				if generation == c.generation && c.workCurrent(ctx, worker) && c.AlEvento != nil {
					c.AlEvento(value, err)
				}
			})
		})
		if errors.Is(err, mx.ErrDeviceLost) {
			fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
				if generation == c.generation && c.workCurrent(ctx, worker) {
					c.reabrir()
				}
			})
		}
	})
	c.revisar(ctx, generation, client, true)
}

// reabrir vuelve a abrir el dispositivo desde lo guardado. Es lo que queda cuando, con
// la app suspendida en iOS, otro proceso abrió el mismo dispositivo (mx.SetBackground):
// el cliente ya está cerrado y su estado de Olm en memoria no vale.
func (c *Panel) reabrir() {
	if c.parent == nil || c.parent.Err() != nil {
		return
	}
	slog.Warn("cifrado: otro proceso abrió este dispositivo con la app suspendida; se vuelve a abrir")
	c.Iniciar(c.parent, c.Base.Subject, c.Base.Tenant)
}

// custodia es la cuenta de Matrix de este panel y dónde van sus envoltorios: la
// de Rooms, o la cuenta (heredada o aislada) del producto de almacenamiento.
func (c *Panel) custodia() Custodia {
	if c.Custodio == nil {
		return Custodia{}
	}
	b := c.Base.Bootstrap
	var account api.MatrixRecoveryAccount
	if b.StorageProduct != "" {
		account = api.MatrixRecoveryAccount{Product: b.StorageProduct, IdentityVersion: b.StorageIdentityVersion}
	}
	return Custodia{Servicio: c.Custodio, Cuenta: account}
}

// resolver hace lo que pide el diagnóstico con la clave de desbloqueo (Resolver) y
// lo que eso arrastra en este panel: la recuperación nativa de Drive tras crear y
// retirar lo que abría los envoltorios de la ADR 0082 tras pasarlos al tipo nuevo.
func (c *Panel) resolver(job context.Context, client *mx.Client, custodia Custodia, diag Diagnostico, native bool) (Diagnostico, error) {
	creating := diag.Paso == PasoCrear
	m := c.material()
	defer m.Borrar()
	diag, err := Resolver(job, client, custodia, diag, m, c.uia(job, client))
	if err != nil {
		return diag, err
	}
	// ADR 0085: con el `sytue-id` comprobado aquí, los envoltorios de la 0082 sobran.
	if diag.Paso == PasoListo && custodia.Servicio != nil {
		if _, err := RetirarViejos(job, client, custodia, m); err != nil {
			slog.Warn("cifrado: no se pudieron retirar los envoltorios de la ADR 0082", "error", err)
		}
	}
	if creating && native && diag.Paso != PasoIniciarSesion {
		if err := client.SyncNativeRecovery(job); err != nil {
			return diag, err
		}
	}
	if diag.migrado && c.OlvidarLegado != nil {
		c.OlvidarLegado(job)
	}
	diag.Status, err = c.recoveryStatus(job, client)
	return diag, err
}

// material es la clave de desbloqueo de la sesión, si este dispositivo la tiene.
func (c *Panel) material() Material {
	if c.Desbloqueo == nil {
		return Material{}
	}
	return c.Desbloqueo()
}

// revisar decide el paso de este dispositivo y lo hace sin pedir nada (ADR 0084):
// recuperarlo con la clave de desbloqueo de Sytue ID (o con la copia de la ADR 0081),
// crear el cifrado, o, si falta la clave, ofrecer volver a entrar en Sytue ID.
func (c *Panel) revisar(ctx context.Context, generation uint64, client *mx.Client, wait bool) {
	custodia := c.custodia()
	native := c.nativeRecovery
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		var err error
		if wait {
			// La primera sincronización puede reintentar sin límite al volver
			// del navegador sin red. Acotar la espera del panel, no la sesión.
			primera, cancelar := context.WithTimeout(job, 45*time.Second)
			err = client.WaitReady(primera)
			cancelar()
		}
		var diag Diagnostico
		if err == nil {
			diag.Status, err = c.recoveryStatus(job, client)
		}
		falloSincronizacion := err != nil
		if err == nil && (!diag.Status.Verified || diag.Status.RecoverySetupPending || custodia.Servicio != nil) {
			diag, err = Diagnosticar(job, client, custodia)
		}
		if err == nil && custodia.Servicio != nil {
			diag, err = c.resolver(job, client, custodia, diag, native)
		}
		var salidas api.SalidasDelCandado
		if err == nil && diag.Paso == PasoIniciarSesion {
			salidas = c.salidasSinClave(job)
		}
		accepted := job.Err() == nil
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) {
				return
			}
			c.busy = false
			c.aplicarRevision(diag, falloSincronizacion, err)
			c.salidas = salidas
			if err != nil {
				c.falloCon("revisar", err)
			}
			c.acabarApertura()
			c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
			c.lista()
			c.irSoloAEntrar() //nolint:contextcheck // Como iniciarSesion: vive con el ciclo del dispositivo (c.ctx).
			if !c.listo() {
				c.faltaLaPersona() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
			}
		})
	})
}

// Diagnosticar puede devolver un estado parcial (incluso Verified) si falla
// la consulta de los envoltorios. No equivale a una clave desconocida ni a
// una revisión completa. Tras sincronizar se reintenta con el mismo cliente.
func (c *Panel) aplicarRevision(diag Diagnostico, falloSincronizacion bool, err error) {
	c.diag.olvidar()
	c.falloSincronizacion = falloSincronizacion
	c.falloRevision = !falloSincronizacion && err != nil
	if err != nil {
		diag = Diagnostico{}
	}
	c.status, c.diag = diag.Status, diag
}

// salidasSinClave: sin clave, pregunta a Sytue ID qué salida tiene la cuenta
// (SalidasSinClave). No saber es no ofrecer nada nuevo: el panel hace lo de siempre.
func (c *Panel) salidasSinClave(ctx context.Context) api.SalidasDelCandado {
	if c.SalidasSinClave == nil || c.AnadirPasskey == nil {
		return api.SalidasDelCandado{}
	}
	salidas, err := c.SalidasSinClave(ctx)
	if err != nil {
		return api.SalidasDelCandado{}
	}
	return salidas
}

// irSoloAEntrar: sin la clave de desbloqueo en este dispositivo, el panel va solo a
// Sytue ID a por ella, sin esperar a que la persona pulse «Iniciar sesión», como la
// puerta de la bóveda (PuertaBoveda) y la web (PqVaultGate): con iniciar sesión
// tiene que bastar. Una vez por inicio; si a la vuelta sigue sin ella, queda el botón.
// No si la única salida es añadir una passkey: entrar volvería sin clave, y crear una
// passkey es algo que la persona decide (D4).
func (c *Panel) irSoloAEntrar() {
	if c.entroSolo || c.busy || c.client == nil || c.diag.Paso != PasoIniciarSesion || c.IniciarSesion == nil || soloLaPasskey(c.salidas) {
		return
	}
	c.entroSolo = true
	c.iniciarSesion()
}

// NotificarClave reintenta el desbloqueo automático cuando otra app o sección entrega
// la clave de desbloqueo de Sytue ID en la sesión compartida.
func (c *Panel) NotificarClave() {
	if c.busy || c.ctx == nil || c.ctx.Err() != nil || c.diag.Paso != PasoIniciarSesion {
		return
	}
	client, err := c.Cliente(c.ctx)
	if err != nil {
		return
	}
	m := c.material()
	valido := m.valido()
	m.Borrar()
	if !valido {
		return
	}
	c.busy = true
	c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	c.revisar(c.ctx, c.generation, client, false)
}

// listo: verificado y sin nada pendiente de la custodia. Una clave por envolver
// no abre los datos hasta que la persona la protege o lo deja para otro momento.
func (c *Panel) listo() bool {
	if c.falloSincronizacion || c.falloRevision {
		return false
	}
	return c.status.Verified && !c.status.RecoverySetupPending && c.diag.Paso != PasoProteger
}

func (c *Panel) lista() {
	// Lo que salió solo se quita solo, salvo a mitad de comparar con otro dispositivo.
	if c.listo() && c.salioSolo && c.comparison == "" && !c.verificationWaiting {
		c.Ocultar()
	}
	if c.listo() && c.AlLista != nil {
		c.AlLista(c.ctx)
	}
}

// Cerrar invalidates pending work before clearing private data or switching account.
func (c *Panel) Salir()  { c.cerrar(true) }
func (c *Panel) Cerrar() { c.cerrar(false) }

// WaitClosed joins the most recent Cerrar/Salir before another presenter opens
// the same native SDK store. Call it off the UI thread, after detaching the view.
func (c *Panel) WaitClosed(ctx context.Context) error {
	c.mu.RLock()
	done := c.closing
	c.mu.RUnlock()
	if done == nil {
		return ctx.Err()
	}
	select {
	case <-done:
		return ctx.Err()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Retire releases a permanently detached panel's work registration. Device keys
// remain persisted. The caller must not start this panel again while retiring.
func (c *Panel) Retire(ctx context.Context) error {
	if err := c.WaitClosed(ctx); err != nil {
		return err
	}
	worker := c.workers.Load()
	if worker != nil {
		if err := worker.Drain(ctx); err != nil {
			return err
		}
		worker.Close() //nolint:contextcheck // Drain joined all jobs; final local cleanup outlives cancelled view contexts.
		c.workers.CompareAndSwap(worker, nil)
	}
	return nil
}

func (c *Panel) cerrar(revoke bool) {
	oldContext := c.ctx
	c.generation++
	c.acabarApertura()
	c.salioSolo = false
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
	var drain func()
	if c.AlCerrar != nil {
		drain = c.AlCerrar()
	}
	if c.dialog != nil {
		c.dialog.Cerrar()
		c.dialog = nil
	}
	c.mu.Lock()
	client := c.client
	localWork := c.localWork
	worker := c.workers.Load()
	dejar := c.dejarDeEsperar
	c.dejarDeEsperar, c.esperaCancelada = nil, false
	c.client = nil
	previous := c.closing
	if client != nil || len(c.clients) > 0 || drain != nil || oldContext != nil && (localWork != nil || worker != nil) {
		done := make(chan struct{})
		c.closing = done
		go func() {
			defer close(done)
			c.closeDevice(previous, localWork, worker, client, drain, oldContext != nil, revoke)
		}()
	}
	c.mu.Unlock()
	if dejar != nil {
		dejar()
	}
	if c.body != nil {
		c.body.Objects = nil
	}
	if c.footer != nil {
		c.footer.Objects = nil
	}
	c.diag.olvidar()
	c.diag = Diagnostico{}
	c.falloSincronizacion, c.falloRevision = false, false
	c.salidas = api.SalidasDelCandado{}
	c.anadiendo = false
	c.comparison = ""
	c.verificationWaiting = false
	c.status = mx.VerificationStatus{}
	c.txn = ""
	c.verifyUser = ""
	c.authWait = nil
	c.busy = false
}

// Cancelled UI lifetimes cannot bound cleanup; the next open awaits its completion.
//
//nolint:contextcheck // Teardown deliberately owns a detached lifetime after parent cancellation.
func (c *Panel) closeDevice(previous <-chan struct{}, localWork *offline.WorkGate, worker *PanelWorkers, client *mx.Client, drain func(), hadContext, revoke bool) {
	if previous != nil {
		<-previous
	}
	if localWork != nil {
		_ = localWork.Drain(context.Background())
	}
	if worker != nil && hadContext {
		_ = worker.Drain(context.Background())
	}
	if drain != nil {
		drain()
	}
	// Open/Login can finish before its UI callback installs c.client. Those SDKs
	// were already remembered by the joined job and must close before store reuse.
	defer c.closeRetainedClients(worker)
	if client == nil {
		return
	}
	if revoke {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = client.Logout(ctx)
		c.mu.Lock()
		delete(c.clients, client)
		c.mu.Unlock()
		if worker != nil {
			worker.release(client)
		}
	} else {
		c.releaseClient(client, worker)
	}
}

func (c *Panel) closeRetainedClients(worker *PanelWorkers) {
	c.mu.RLock()
	clients := make([]*mx.Client, 0, len(c.clients))
	for client := range c.clients {
		clients = append(clients, client)
	}
	c.mu.RUnlock()
	for _, client := range clients {
		c.releaseClient(client, worker)
	}
}

func (c *Panel) lienzo() fyne.Canvas {
	if c.Lienzo != nil {
		return c.Lienzo()
	}
	return nil
}

func (c *Panel) AbrirPanel() {
	c.salioSolo = false // lo pide la persona, o algo que tiene que ver ella
	if c.dialog != nil {
		c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
		return
	}
	canvas := c.lienzo()
	if canvas == nil {
		return
	}
	c.body = container.New(ui.Columna{Hueco: tema.Espacio(4)})
	c.emblema = ui.NuevoEmblemaDesbloqueo(ui.DesbloqueoLlave, ui.LadoEmblemaDialogo)
	c.footer = container.New(ui.Columna{Hueco: tema.Espacio(2)})
	c.dialog = ui.NuevoDialogo(c.t("matrix.title"), c.body).Con(ui.DialogoMD, c.footer)
	c.dialog.PieAncho = true // los botones van uno debajo de otro, a lo ancho
	c.dialog.RotuloCerrar = c.t("action.close")
	c.dialog.AlCerrar = func() {
		c.responderAutorizacion(c.authWait, false)
		c.dialog.Cerrar()
		c.dialog = nil
	}
	c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	c.dialog.Mostrar(canvas)
}
func (c *Panel) t(key string) string { return c.Traducir(key) }
func (c *Panel) anchoTexto() float32 {
	width := float32(480)
	if canvas := c.lienzo(); canvas != nil {
		width = max(180, min(width, canvas.Size().Width-48))
	}
	return width
}

func (c *Panel) parrafo(text string) *ui.Parrafo {
	return ui.NuevoParrafo(text, tema.TextoSM, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(c.anchoTexto())
}

// ponerCuerpo pone en el cuerpo el emblema del estado y, debajo, lo que toque. El emblema es
// siempre el mismo: con uno nuevo en cada repintado, el arco volvería a empezar.
func (c *Panel) ponerCuerpo(estado ui.EstadoDesbloqueo, piezas ...fyne.CanvasObject) {
	c.emblema.Estado = estado
	c.emblema.Refresh()
	c.body.Objects = append([]fyne.CanvasObject{container.New(ui.Columna{Encaja: true}, c.emblema)}, piezas...)
}

// ponerTexto es ponerCuerpo con un solo texto, centrado debajo del emblema.
func (c *Panel) ponerTexto(estado ui.EstadoDesbloqueo, key string) {
	p := c.parrafo(c.t(key))
	p.Alineacion = fyne.TextAlignCenter
	c.ponerCuerpo(estado, p)
}

// botonDe es un botón con la variante que le toca: solo uno por pantalla es el principal.
func (c *Panel) botonDe(key string, variante ui.Variante, fn func()) *ui.Boton {
	b := c.boton(key, fn)
	b.Variante = variante
	return b
}

func (c *Panel) boton(key string, fn func()) *ui.Boton {
	b := ui.NuevoBoton(c.t(key), fn)
	b.Inerte = c.busy
	return b
}

func (c *Panel) pintar() {
	if c.dialog == nil {
		return
	}
	c.dialog.NoDescartable = false
	c.ponerTexto(ui.DesbloqueoCerrado, "matrix.subtitle")
	c.footer.Objects = nil
	switch {
	case c.authWait != nil:
		// El desafío sigue pendiente aunque se repinte al volver del navegador.
		espera := c.authWait
		c.ponerTexto(ui.DesbloqueoNavegador, "matrix.auth")
		c.footer.Add(ui.NuevoBoton(c.t("matrix.authContinue"), func() {
			c.responderAutorizacion(espera, true)
		}))
	case c.comparison != "":
		c.ponerTexto(ui.DesbloqueoLlave, "matrix.compare")
		c.body.Objects = append(c.body.Objects, c.emojis()...)
		c.footer.Add(c.boton("matrix.match", func() {
			c.comparison = ""
			c.verificationWaiting = true
			c.operar(func(ctx context.Context, client *mx.Client) error { return client.ConfirmSAS(ctx, c.txn) }, nil)
		}))
		c.footer.Add(c.botonDe("matrix.mismatch", ui.Peligro, func() {
			c.comparison = ""
			c.verificationWaiting = false
			c.operar(func(ctx context.Context, client *mx.Client) error { return client.CancelVerification(ctx, c.txn, true) }, nil)
		}))
	case c.verificationWaiting:
		c.ponerTexto(ui.DesbloqueoAbriendo, "matrix.waiting")
		c.footer.Add(c.botonDe("action.cancel", ui.Secundario, func() {
			c.verificationWaiting = false
			c.operar(func(ctx context.Context, client *mx.Client) error {
				return client.CancelVerification(ctx, c.txn, false)
			}, nil)
		}))
	case c.esperandoNavegador():
		c.pintarEsperaNavegador()
	case c.busy && c.client != nil && !c.status.Verified:
		c.ponerTexto(ui.DesbloqueoAbriendo, "matrix.unlocking")
	case c.busy:
		c.ponerTexto(ui.DesbloqueoAbriendo, "matrix.waiting")
	default:
		c.pintarEstado()
	}
	c.actualizar()
}

func (c *Panel) pintarEstado() {
	switch {
	case c.falloSincronizacion:
		c.ponerTexto(ui.DesbloqueoFallo, "matrix.failed")
		c.footer.Add(c.boton("action.retry", c.reintentarAbrir))
	case c.client != nil && c.diag.Paso == PasoIniciarSesion:
		c.pintarSinClave()
	case c.status.Verified && !c.status.RecoverySetupPending:
		c.ponerTexto(ui.DesbloqueoAbierto, "matrix.subtitle")
		estado := ui.NuevoParrafo(c.t("matrix.trusted"), tema.TextoBase, ui.SemiNegrita, "text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())).A(c.anchoTexto())
		estado.Alineacion = fyne.TextAlignCenter
		c.body.Objects = slices.Insert(c.body.Objects, 1, fyne.CanvasObject(estado))
		c.footer.Add(c.boton("matrix.verify", c.verificar))
		if c.Personas != nil {
			c.footer.Add(c.botonDe("matrix.verifyPerson", ui.Secundario, c.verificarPersona))
		}
		c.footer.Add(c.botonDe("matrix.devices", ui.Secundario, c.dispositivos))
		c.footer.Add(c.botonDe("matrix.notices", ui.Fantasma, c.licencias))
		c.botonSoltarFuente()
	case c.client == nil && c.falloAlAbrir:
		c.ponerTexto(ui.DesbloqueoFallo, "matrix.failed")
		c.footer.Add(c.boton("action.retry", c.reintentarAbrir))
		c.footer.Add(c.botonDe("matrix.connect", ui.Secundario, c.conectar))
	case c.client == nil:
		c.footer.Add(c.boton("matrix.connect", c.conectar))
	case c.falloRevision || c.diag.Paso == PasoDesbloquear || c.diag.Paso == PasoCrear:
		// Falló la revisión, la apertura o la creación. Se reintenta en el mismo dispositivo.
		c.ponerTexto(ui.DesbloqueoFallo, "matrix.failed")
		c.footer.Add(c.boton("action.retry", c.Recuperar))
		c.botonSoltarFuente()
	default:
		c.pintarClaveAjena()
	}
}

// pintarClaveAjena es la cuenta con una clave que nadie aquí abre: ni envoltorio, ni la copia
// de este dispositivo, ni una cuenta a medias que rehacer (Diagnosticar ya lo intentó). En
// Rooms la salida principal es empezar de cero, tras su confirmación; verificar desde otro
// dispositivo queda de segunda, como en la web.
func (c *Panel) pintarClaveAjena() {
	c.ponerTexto(ui.DesbloqueoEspera, "matrix.unknownKey")
	if c.status.HasIdentity && !c.nativeRecovery && c.Base.Bootstrap.StorageProduct == "" {
		c.footer.Add(c.boton("matrix.reset", c.Restablecer))
	}
	c.botonSoltarFuente()
	c.botonVerificar()
}

// botonSoltarFuente ofrece «Vaciar y volver a los datos del servidor» en una app de
// registros: se abra o no Matrix, como el aviso de la web (SourceReleaseNotice), que
// se ve siempre que la fuente esté congelada. Quien tiene sus datos en Matrix puede
// así dejarlo y pasar a la bóveda nueva sin abrirlo antes (ADR 0086, ADR 0087).
func (c *Panel) botonSoltarFuente() {
	if c.SoltarFuente != nil {
		c.footer.Add(c.botonDe("vault.release", ui.Fantasma, func() { c.ConfirmarSoltarFuente(nil) }))
	}
}

func (c *Panel) botonVerificar() {
	c.footer.Add(c.botonDe("matrix.verify", ui.Secundario, c.verificar))
}

// emojis es lo que se compara: los siete dibujos, grandes y separados, y debajo las cifras.
func (c *Panel) emojis() []fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	dibujos, cifras, _ := strings.Cut(c.comparison, "\n")
	grandes := ui.NuevoParrafo(strings.Join(strings.Split(dibujos, ""), "  "), tema.Texto2XL, ui.Normal, "text", v).A(c.anchoTexto())
	numeros := ui.NuevoParrafo(cifras, tema.TextoSM, ui.Medio, "text-muted", v).A(c.anchoTexto())
	grandes.Alineacion, numeros.Alineacion = fyne.TextAlignCenter, fyne.TextAlignCenter
	return []fyne.CanvasObject{grandes, numeros}
}

// custodiar corre una operación de la custodia y vuelve a decidir el paso.
func (c *Panel) custodiar(fn func(context.Context, *mx.Client, Custodia) (Diagnostico, bool, error)) {
	if c.busy {
		return
	}
	client, err := c.Cliente(c.ctx)
	if err != nil {
		c.falloCon("custodia", err)
		return
	}
	custodia := c.custodia()
	c.busy = true
	c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	ctx, generation := c.ctx, c.generation
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		diag, done, err := fn(job, client, custodia)
		if err == nil && !done {
			diag.Status, err = c.recoveryStatus(job, client)
			if err == nil {
				diag, err = Diagnosticar(job, client, custodia)
			}
		}
		var salidas api.SalidasDelCandado
		if errors.Is(err, ErrSinDesbloqueo) || (err == nil && diag.Paso == PasoIniciarSesion) {
			salidas = c.salidasSinClave(job)
		}
		accepted := job.Err() == nil
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) {
				return
			}
			c.busy = false
			switch {
			case errors.Is(err, ErrSinDesbloqueo):
				c.diag.Paso = PasoIniciarSesion
				c.salidas = salidas
			case err != nil:
				c.falloCon("custodia", err)
			default:
				c.diag.olvidar()
				c.diag, c.status = diag, diag.Status
				c.salidas = salidas
			}
			c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
			c.lista()
			c.irSoloAEntrar() //nolint:contextcheck // Como iniciarSesion: vive con el ciclo del dispositivo (c.ctx).
		})
	})
}

func (c *Panel) esperandoNavegador() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.busy && c.dejarDeEsperar != nil
}

// CancelarEspera deja de esperar la vuelta del navegador de iniciarSesion o
// anadirPasskey (D4): corta el contexto de la espera (suelta el puerto de vuelta y la
// transición privada) y devuelve el panel a lo que ofrecía, sin volver solo a Sytue ID.
func (c *Panel) CancelarEspera() {
	c.mu.Lock()
	dejar := c.dejarDeEsperar
	if dejar != nil {
		c.esperaCancelada = true
	}
	c.mu.Unlock()
	if dejar != nil {
		dejar()
	}
}

// iniciarSesion vuelve a entrar en Sytue ID para traer la clave de desbloqueo a este
// dispositivo (la persona mete allí su clave) y, al volver, desbloquea solo.
func (c *Panel) iniciarSesion() {
	if c.IniciarSesion == nil {
		return
	}
	legado := c.diag.Legado
	c.volverCon(func(ctx context.Context) error { return c.IniciarSesion(ctx, legado) }, false)
}

// anadirPasskey (D4) abre el alta de una passkey en Sytue ID para una cuenta SSO sin
// contraseña de Sytue y, al volver con la clave, desbloquea solo.
func (c *Panel) anadirPasskey() {
	if c.AnadirPasskey == nil {
		return
	}
	c.volverCon(c.AnadirPasskey, true)
}

func (c *Panel) volverCon(entrar func(context.Context) error, anadiendo bool) {
	if c.busy || entrar == nil {
		return
	}
	client, err := c.Cliente(c.ctx)
	if err != nil {
		c.falloCon("sesion", err)
		return
	}
	ctx, generation := c.ctx, c.generation
	espera, dejar := context.WithCancel(ctx) //nolint:gosec // G118: lo llama la vuelta, CancelarEspera o cerrar.
	c.mu.Lock()
	c.dejarDeEsperar = dejar
	c.esperaCancelada = false
	c.mu.Unlock()
	soltarRegistro := registrarEsperaNavegador(c.CancelarEspera)
	c.busy = true
	c.anadiendo = anadiendo
	c.ensenar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	c.pintar()  //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		defer soltarRegistro()
		stopJob := context.AfterFunc(job, dejar)
		err := entrar(espera)
		stopJob()
		c.mu.Lock()
		cancelada := c.esperaCancelada && err != nil
		c.dejarDeEsperar, c.esperaCancelada = nil, false
		c.mu.Unlock()
		dejar()
		accepted := job.Err() == nil
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) {
				return
			}
			c.anadiendo = false
			if err != nil {
				c.busy = false
				if cancelada {
					c.entroSolo = true
				} else if !errors.Is(err, sesion.ErrYaEntrando) {
					c.falloCon("sesion", err)
				}
				c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
				return
			}
			c.revisar(ctx, generation, client, false)
		})
	})
}

func (c *Panel) fallo() {
	if c.Avisar != nil {
		c.Avisar(c.t("matrix.failed"))
	}
}

func (c *Panel) falloCon(donde string, err error) {
	if err != nil {
		avisarFallo("matrix."+donde, err)
	}
	c.fallo()
}

// conectarSolo da de alta este dispositivo sin esperar a que se pulse «Configurar este
// dispositivo»: ya se entró en la suite y el servidor de Matrix entra con esa misma
// sesión. Una vez por inicio; si no sale, queda el botón.
func (c *Panel) conectarSolo() {
	if !c.Discreto || c.conectoSolo {
		return
	}
	c.conectoSolo = true
	c.conectar()
}

// reintentarAbrir vuelve a abrir lo guardado en este dispositivo.
func (c *Panel) reintentarAbrir() {
	if c.busy || c.parent == nil || c.parent.Err() != nil {
		return
	}
	c.Iniciar(c.parent, c.Base.Subject, c.Base.Tenant)
}

func (c *Panel) conectar() {
	if c.busy || c.Login == nil {
		return
	}
	ctx, cfg, generation := c.ctx, c.Base, c.generation
	// Se espera al navegador, y se puede dejar de esperar: CancelarEspera.
	espera, dejar := context.WithCancel(ctx) //nolint:gosec // G118: lo llama la vuelta, CancelarEspera o cerrar.
	c.mu.Lock()
	c.dejarDeEsperar = dejar
	c.esperaCancelada = false
	c.mu.Unlock()
	soltarRegistro := registrarEsperaNavegador(c.CancelarEspera)
	c.busy = true
	c.ensenar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	c.pintar()  //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		defer soltarRegistro()
		entrada, soltar := context.WithCancel(job)
		defer soltar()
		defer context.AfterFunc(espera, soltar)()
		// Refresh the authenticated mapping before every login attempt.
		bootstrap, err := c.Bootstrap(entrada)
		cfg.Bootstrap = bootstrap
		var client *mx.Client
		if err == nil {
			client, err = c.Login(entrada, cfg)
		}
		c.remember(client, worker)
		c.mu.Lock()
		cancelada := c.esperaCancelada && err != nil
		c.dejarDeEsperar, c.esperaCancelada = nil, false
		c.mu.Unlock()
		dejar()
		accepted := job.Err() == nil
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) {
				if client != nil {
					go c.releaseClient(client, worker)
				}
				return
			}
			c.busy = false
			if err != nil {
				if !cancelada {
					c.falloCon("conectar", err)
				}
				c.pintar()         //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
				c.faltaLaPersona() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
				return
			}
			c.falloAlAbrir = false
			c.Base = cfg
			c.instalar(client) //nolint:contextcheck // The UI installs future actions bound to the retained device lifetime.
		})
	})
}

func (c *Panel) operar(fn func(context.Context, *mx.Client) error, after func()) {
	if c.busy {
		return
	}
	client, err := c.Cliente(c.ctx)
	if err != nil {
		c.falloCon("operar", err)
		return
	}
	c.busy = true
	c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	ctx, generation := c.ctx, c.generation
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		err := fn(job, client)
		status, statusErr := c.recoveryStatus(job, client)
		accepted := job.Err() == nil
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) {
				return
			}
			c.busy = false
			c.status = status
			if err != nil || statusErr != nil {
				c.falloCon("operar", errors.Join(err, statusErr))
			}
			if after != nil {
				after()
			}
			c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
			c.lista()
		})
	})
}

// Restablecer es «No tengo otro dispositivo» (solo Rooms): un paso de
// confirmación con la advertencia y una casilla obligatoria antes del botón de
// peligro, igual que el modal de la web. La clave nueva se envuelve con la clave de
// desbloqueo de Sytue ID antes de publicarla y no se enseña; aquí no se teclea nada.
// Lo destructivo nunca va a un solo clic.
func (c *Panel) Restablecer() {
	var accion *ui.Boton
	understood := ui.NuevaCasilla(c.t("matrix.resetUnderstood"), func(marcada bool) {
		accion.Inerte = c.busy || !marcada
		accion.Refresh()
	})
	accion = c.boton("matrix.resetAction", func() {
		if !understood.Marcada {
			return
		}
		c.custodiar(func(ctx context.Context, client *mx.Client, custodia Custodia) (Diagnostico, bool, error) {
			m := c.material()
			defer m.Borrar()
			return Diagnostico{}, false, Restablecer(ctx, client, custodia, m, c.uia(ctx, client))
		})
	})
	accion.Variante = ui.Peligro
	accion.Inerte = true
	understood.Escalon = tema.TextoSM
	understood.AnchoEtiqueta = c.anchoTexto()
	c.ponerCuerpo(ui.DesbloqueoBorrado, c.parrafo(c.t("matrix.resetBody")), understood)
	c.footer.Objects = []fyne.CanvasObject{accion, c.botonDe("action.back", ui.Secundario, c.pintar)}
	c.actualizar()
}

// ConfirmarSoltarFuente es el paso de confirmación de «Vaciar y volver a los datos
// del servidor»: qué se pierde, que Sytue ID pedirá identificarse, y una casilla
// obligatoria antes del botón de peligro. Con `fallo` repite el paso con el aviso de
// que no salió; si es que una fusión tiene cerrada la organización
// (api.ErrFusionEnCurso), dice eso (vault.releaseMerging) y no «no se ha podido»: no
// es un fallo de nadie y basta con esperar a que acabe. Nunca repite solo. Lo
// destructivo nunca va a un solo clic.
func (c *Panel) ConfirmarSoltarFuente(fallo error) {
	if c.dialog == nil || c.SoltarFuente == nil {
		return
	}
	var accion, atras *ui.Boton
	understood := ui.NuevaCasilla(c.t("vault.releaseUnderstood"), func(marcada bool) {
		accion.Inerte = c.busy || !marcada
		accion.Refresh()
	})
	atras = c.botonDe("action.back", ui.Secundario, func() {
		if c.busy {
			return
		}
		c.pintar()
	})
	accion = c.boton("vault.release", func() {
		if !understood.Marcada || c.busy {
			return
		}
		ctx, generation, soltar := c.ctx, c.generation, c.SoltarFuente
		if ctx == nil {
			ctx = context.Background()
		}
		espera, dejar := context.WithCancel(ctx) //nolint:gosec // G118: lo llama la vuelta, CancelarEspera o cerrar.
		c.mu.Lock()
		c.dejarDeEsperar = dejar
		c.esperaCancelada = false
		c.mu.Unlock()
		soltarRegistro := registrarEsperaNavegador(c.CancelarEspera)
		c.busy = true
		accion.Inerte = true
		accion.Refresh()
		atras.Inerte = true
		atras.Refresh()
		c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
			defer soltarRegistro()
			stopJob := context.AfterFunc(job, dejar)
			err := soltar(espera)
			stopJob()
			c.mu.Lock()
			c.dejarDeEsperar, c.esperaCancelada = nil, false
			c.mu.Unlock()
			dejar()
			accepted := job.Err() == nil
			fyne.Do(func() {
				if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) {
					return
				}
				c.busy = false
				if err != nil {
					c.ConfirmarSoltarFuente(err) //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
					return
				}
				// La app ya ha vuelto a la API; el diálogo de Matrix sobra.
				c.pintar() //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			})
		})
	})
	accion.Variante = ui.Peligro
	accion.Inerte = true
	understood.Escalon = tema.TextoSM
	understood.AnchoEtiqueta = c.anchoTexto()
	c.ponerCuerpo(ui.DesbloqueoBorrado, c.parrafo(c.t("vault.releaseBody")))
	if !c.SoltarSinIdentificar {
		c.body.Add(c.parrafo(c.t("vault.releaseSignIn")))
	}
	c.body.Add(understood)
	switch {
	case errors.Is(fallo, api.ErrFusionEnCurso):
		c.body.Add(c.parrafo(c.t("vault.releaseMerging")))
	case fallo != nil:
		c.body.Add(c.parrafo(c.t("vault.releaseFailed")))
	}
	c.footer.Objects = []fyne.CanvasObject{accion, atras}
	c.actualizar()
}

// Objetos devuelve las vistas del cuerpo y del pie del diálogo abierto.
func (c *Panel) Objetos() (cuerpo, pie []fyne.CanvasObject) {
	if c.body != nil {
		cuerpo = c.body.Objects
	}
	if c.footer != nil {
		pie = c.footer.Objects
	}
	return cuerpo, pie
}
func (c *Panel) verificar() { c.verificarCon("") }
func (c *Panel) verificarCon(user string) {
	var txn id.VerificationTransactionID
	c.operar(func(ctx context.Context, client *mx.Client) error {
		var err error
		txn, err = client.StartVerificationWith(ctx, user)
		return err
	}, func() { c.txn = txn; c.verifyUser = user; c.verificationWaiting = txn != "" })
}

func (c *Panel) verificarPersona() {
	c.body.Objects = []fyne.CanvasObject{c.parrafo(c.t("matrix.choosePerson"))}
	client, err := c.Cliente(c.ctx)
	if err != nil {
		return
	}
	for _, member := range c.personas() {
		if member.Subject == c.Base.Subject {
			continue
		}
		user, err := client.UserForSubject(member.Subject)
		if err != nil {
			continue
		}
		c.body.Add(c.parrafo(member.Name))
		c.body.Add(ui.NuevoBoton(c.t("matrix.verify"), func() { c.verificarCon(user) }))
	}
	c.footer.Objects = []fyne.CanvasObject{c.botonDe("action.back", ui.Secundario, c.pintar)}
	c.actualizar()
}

func (c *Panel) uia(ctx context.Context, client *mx.Client) mautrix.UIACallback {
	return func(challenge *mautrix.RespUserInteractive) any {
		target, err := client.UIASSOURL(challenge)
		if err != nil {
			return nil
		}
		continued := make(chan bool, 1)
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if ctx.Err() != nil {
				return
			}
			c.abrirAutorizacion(target, continued) //nolint:contextcheck // La respuesta del navegador pertenece al ciclo del dispositivo.
		})
		select {
		case ok := <-continued:
			if ok {
				return map[string]string{"session": challenge.Session}
			}
		case <-ctx.Done():
			fyne.Do(func() { //nolint:contextcheck // Se retira el botón aunque haya terminado la operación.
				c.responderAutorizacion(continued, false) //nolint:contextcheck // El panel se repinta con su propio contexto.
			})
		}
		return nil
	}
}

func (c *Panel) abrirAutorizacion(target string, espera chan bool) {
	c.authWait = espera
	switch {
	case c.dialog != nil:
		c.pintar()
	case c.Discreto:
		c.ensenar()
	default:
		c.AbrirPanel()
	}
	if c.dialog == nil || c.Abrir == nil || c.Abrir(target) != nil {
		c.responderAutorizacion(espera, false)
	}
}

// Solo puede responder una vez el botón del desafío vigente.
func (c *Panel) responderAutorizacion(espera chan bool, continuar bool) {
	if espera == nil || c.authWait != espera {
		return
	}
	c.authWait = nil
	espera <- continuar
	c.pintar()
}

func (c *Panel) dispositivos() {
	client, err := c.Cliente(c.ctx)
	if err != nil {
		return
	}
	ctx, generation := c.ctx, c.generation
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		devices, err := client.Devices(job)
		accepted := job.Err() == nil
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if generation != c.generation || !accepted || !c.workCurrent(ctx, worker) || c.dialog == nil {
				return
			}
			if err != nil {
				c.falloCon("dispositivos", err)
				return
			}
			c.body.Objects = nil
			for _, device := range devices {
				d := device
				label := d.Name
				if label == "" {
					label = d.ID
				}
				label += " · " + d.ID
				c.body.Add(c.parrafo(label))
				if !d.Current {
					c.body.Add(c.botonDe("matrix.revoke", ui.Secundario, func() { //nolint:contextcheck // Revoke is a future UI action using the retained panel lifetime.
						c.ponerCuerpo(ui.DesbloqueoBorrado, c.parrafo(c.t("matrix.revoke")+" · "+label))
						c.footer.Objects = []fyne.CanvasObject{c.botonDe("matrix.revoke", ui.Peligro, func() {
							c.operar(func(ctx context.Context, client *mx.Client) error {
								return client.RevokeDevice(ctx, d.ID, c.uia(ctx, client))
							}, nil)
						}), c.botonDe("action.cancel", ui.Secundario, c.pintar)}
						c.body.Refresh()
						c.footer.Refresh()
					}))
				}
			}
			c.footer.Objects = []fyne.CanvasObject{c.botonDe("action.close", ui.Secundario, func() { c.dialog.Cerrar(); c.dialog = nil })}
			c.actualizar()
		})
	})
}

func (c *Panel) VerificationRequested(ctx context.Context, txn id.VerificationTransactionID, from id.UserID, device id.DeviceID) {
	ctx, generation, _, valid := c.callback(ctx)
	if !valid {
		return
	}
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		client, err := c.Cliente(job)
		if err != nil {
			return
		}
		own, _ := client.Identity()

		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if !c.workCurrent(ctx, worker) || generation != 0 && generation != c.generation {
				return
			}
			if from.String() != own && from.String() != c.verifyUser {
				allowed := slices.ContainsFunc(c.personas(), func(member Persona) bool {
					user, err := client.UserForSubject(member.Subject)
					return err == nil && user == from.String()
				})
				if !allowed {
					c.cancelVerification(ctx, txn, client)
					return
				}
			}
			c.AbrirPanel() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
			c.txn = txn
			c.ponerTexto(ui.DesbloqueoLlave, "matrix.incoming")
			c.body.Add(c.parrafo(from.String() + " · " + device.String()))
			c.footer.Objects = []fyne.CanvasObject{c.boton("matrix.verify", func() { //nolint:contextcheck // The accepted action inherits the active device lifecycle.
				c.operar(func(ctx context.Context, client *mx.Client) error { return client.AcceptVerification(ctx, txn) }, nil)
			}), c.botonDe("action.cancel", ui.Secundario, func() { c.cancelVerification(ctx, txn, client); c.pintar() })} //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
			c.actualizar()
		})
	})
}

func (c *Panel) cancelVerification(ctx context.Context, txn id.VerificationTransactionID, client *mx.Client) {
	ctx, generation, _, valid := c.callback(ctx)
	if valid {
		c.runWork(ctx, generation, false, func(job context.Context, _ *PanelWorkers) { _ = client.CancelVerification(job, txn, false) })
	}
}

func (c *Panel) VerificationReady(ctx context.Context, txn id.VerificationTransactionID, _ id.DeviceID, sas, _ bool, _ *verificationhelper.QRCode) {
	if !sas {
		return
	}
	ctx, generation, _, valid := c.callback(ctx)
	if !valid {
		return
	}
	client, err := c.Cliente(ctx)
	if err != nil {
		return
	}
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		if err := client.StartSAS(job, txn); err != nil {
			fyne.Do(func() {
				if c.workCurrent(ctx, worker) {
					c.falloCon("verificacion", err)
				}
			})
		}
	})
}

func (c *Panel) VerificationCancelled(ctx context.Context, _ id.VerificationTransactionID, _ event.VerificationCancelCode, _ string) {
	ctx, generation, worker, valid := c.callback(ctx)
	if !valid {
		return
	}
	fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
		if c.workCurrent(ctx, worker) && (generation == 0 || generation == c.generation) {
			c.busy = false
			c.comparison = ""
			c.verificationWaiting = false
			c.fallo()
			c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
		}
	})
}

func (c *Panel) VerificationDone(ctx context.Context, _ id.VerificationTransactionID, _ event.VerificationMethod) {
	ctx, generation, _, valid := c.callback(ctx)
	if !valid {
		return
	}
	c.runWork(ctx, generation, false, func(job context.Context, worker *PanelWorkers) {
		client, err := c.Cliente(job)
		if err != nil {
			return
		}
		status, err := client.VerificationStatus(job)
		fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
			if !c.workCurrent(ctx, worker) || generation != 0 && generation != c.generation {
				return
			}
			c.status = status
			c.busy = false
			c.comparison = ""
			c.verificationWaiting = false
			if err != nil {
				c.falloCon("verificacion", err)
			}
			c.pintar() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
			c.lista()
		})
	})
}

func (c *Panel) ShowSAS(ctx context.Context, txn id.VerificationTransactionID, emojis []rune, _ []string, decimals []int) {
	ctx, generation, worker, valid := c.callback(ctx)
	if !valid {
		return
	}
	_, err := c.Cliente(ctx)
	if err != nil {
		return
	}
	// Include the SDK's decimal SAS for platforms whose system font lacks emoji.
	comparison := string(emojis) + "\n" + fmt.Sprint(decimals)
	fyne.Do(func() { //nolint:contextcheck // Fyne actions resume with the device lifecycle context stored in c.ctx.
		if !c.workCurrent(ctx, worker) || generation != 0 && generation != c.generation {
			return
		}
		c.busy = false
		c.comparison = comparison
		c.txn = txn
		c.AbrirPanel() //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
		c.pintar()     //nolint:contextcheck // UI rendering installs future actions scoped to the device lifecycle.
	})
}

func (c *Panel) licencias() {
	notices := mx.ThirdPartyNotices + c.Licencias
	text := ui.NuevaAreaTexto(c.t("matrix.notices"))
	text.PonerTexto(notices)
	text.SoloLectura(true)
	c.body.Objects = []fyne.CanvasObject{text}
	c.footer.Objects = []fyne.CanvasObject{c.boton("action.copy", func() { c.Copiar(notices) }), c.boton("action.close", c.pintar)}
	c.actualizar()
}

func (c *Panel) actualizar() {
	c.body.Refresh()
	c.footer.Refresh()
	if c.dialog != nil {
		c.dialog.Recolocar()
	}
}

func (c *Panel) pintarEsperaNavegador() {
	texto := "vault.gateBrowserBody"
	if c.anadiendo {
		texto = "vault.addPasskeyBody"
	}
	c.ponerTexto(ui.DesbloqueoNavegador, texto)
	cancelar := ui.NuevoBoton(c.t("action.cancel"), c.CancelarEspera)
	cancelar.Variante = ui.Secundario
	c.footer.Add(cancelar)
}

func (c *Panel) pintarSinClave() {
	// Nada que teclear aquí: la clave se mete en Sytue ID, en el navegador.
	texto := "matrix.signInBody"
	if soloLaPasskey(c.salidas) {
		texto = "vault.addPasskeyBody"
	}
	c.ponerTexto(ui.DesbloqueoLlave, texto)
	varianteAnadir := ui.Primario
	if !soloLaPasskey(c.salidas) {
		c.footer.Add(c.boton("matrix.signIn", c.iniciarSesion))
		varianteAnadir = ui.Secundario
	}
	if c.salidas.PasskeyCreaLaClave && c.AnadirPasskey != nil {
		c.footer.Add(c.botonDe("vault.addPasskey", varianteAnadir, c.anadirPasskey))
	}
}

func (c *Panel) esperarCierre(ctx context.Context) error {
	c.mu.RLock()
	closing := c.closing
	c.mu.RUnlock()
	if closing == nil {
		return nil
	}
	select {
	case <-closing:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// PedirVerificacion explains a blocked send while preserving the composer. The
// human explicitly chooses whom to verify; no trust is granted automatically.
func (c *Panel) PedirVerificacion() {
	c.AbrirPanel()
	c.body.Objects = []fyne.CanvasObject{c.parrafo(c.t("matrix.verifyPeopleFirst"))}
	c.footer.Objects = []fyne.CanvasObject{c.boton("action.close", c.pintar), c.boton("matrix.verifyPerson", c.verificarPersona)}
	c.actualizar()
}

// Persona is an application-authorized peer offered for manual SAS verification.
// Private storage panels leave Personas nil and permit only the owner's devices.
type Persona struct{ Subject, Name string }

func (c *Panel) personas() []Persona {
	if c.Personas == nil {
		return nil
	}
	return c.Personas()
}

// Recuperar vuelve a decidir el paso de un dispositivo (también uno verificado al
// que le falta la clave de almacenamiento) y abre el panel. Nunca pide la clave.
func (c *Panel) Recuperar() {
	c.AbrirPanel()
	if c.dialog == nil || c.busy || c.client == nil {
		return
	}
	c.busy = true
	c.pintar()
	c.revisar(c.ctx, c.generation, c.client, false)
}

// Verificado is the UI readiness state; private repositories still authenticate
// their storage keys and scope independently before accessing any source.
func (c *Panel) Verificado() bool {
	return c.listo() && c.ctx != nil && c.ctx.Err() == nil
}

func (c *Panel) recoveryStatus(ctx context.Context, client *mx.Client) (mx.VerificationStatus, error) {
	status, err := client.VerificationStatus(ctx)
	if err != nil || !c.nativeRecovery || status.RecoverySetupPending {
		return status, err
	}
	if err = client.SyncNativeRecovery(ctx); err != nil && !errors.Is(err, mx.ErrRecoveryRequired) {
		return status, err
	}
	return client.VerificationStatus(ctx)
}
