// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// La puerta nativa de la bóveda post-cuántica directa (ADR 0086/0087): la de
// `PqVaultGate.tsx` en Fyne. Abre la bóveda con la clave de desbloqueo de Sytue ID
// que la app ya tiene en el dispositivo (la misma para todas las apps de la suite:
// un inicio de sesión desbloquea todas) y, si no abre, nunca deja a la persona
// atrapada: volver a entrar en Sytue ID, o vaciar los datos cifrados con
// confirmación y empezar con la bóveda nueva.
//
// Abrir no basta para entregarla. Si el producto lo pide (Retenida: Drive), antes se
// mira si su fuente del servidor está retenida —la congeló la copia a Matrix de una app
// nativa y la bóveda no tiene de dónde importarla—: entonces la puerta no entrega nada y
// enseña la fuente retenida (NuevaFuenteRetenida), con su salida, que es soltarla.

import (
	"context"
	"crypto/sha256"
	"errors"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// EstadoBoveda es lo que enseña la puerta.
type EstadoBoveda uint8

const (
	// BovedaAbriendo: abriendo, creando o vaciando.
	BovedaAbriendo EstadoBoveda = iota
	// BovedaEntrar: este dispositivo no tiene la clave de desbloqueo.
	BovedaEntrar
	// BovedaNoAbre: la clave no abre la bóveda y la bóveda guarda datos.
	BovedaNoAbre
	// BovedaFallo: cualquier otro fallo al abrir (red, servidor, envoltorio roto).
	// Ofrece «Vaciar» solo si el fallo puede venir de lo guardado (PuertaBoveda.vaciable).
	BovedaFallo
	// BovedaLista: abierta y entregada a la app.
	BovedaLista
	// BovedaCerrada: la puerta se cerró o la cuenta cambió.
	BovedaCerrada
	// BovedaRetenida: la bóveda abre, pero la fuente del producto está retenida
	// (PuertaBovedaConfig.Retenida). Se enseña la fuente retenida.
	BovedaRetenida
)

// PuertaBovedaConfig une la puerta a la sesión y a la app.
type PuertaBovedaConfig struct {
	Scope    storage.Scope
	Server   pqvault.Server
	Registry pqvault.Registry
	// Clave devuelve una copia de la clave de desbloqueo de la sesión, o nil.
	Clave func() []byte
	// Espejo es la carpeta donde se recuerda lo ya descifrado (pqvault.Config.Espejo).
	Espejo string
	// Entrar vuelve a entrar en Sytue ID para traer la clave a este dispositivo.
	Entrar func(context.Context) error
	// Lista recibe la bóveda abierta, en el hilo de la interfaz. Desde entonces es
	// de la app: la cierra ella.
	Lista func(context.Context, *pqvault.Vault)
	// Intencion ata cada operación a la cuenta de la puerta: devuelve el contexto
	// con una intención de autorización recién capturada, o ErrAuthorizationChanged
	// si la sesión ya es de otra persona. Se captura otra vez tras volver a entrar,
	// que renueva la sesión. Nil: el contexto tal cual (pruebas).
	Intencion func(context.Context) (context.Context, error)
	// Translate traduce una clave de los catálogos comunes.
	Translate func(string) string
	// Dispatch lleva al hilo de la interfaz (fyne.Do si nil).
	Dispatch func(func())
	// AlVaciar, si está, envuelve el vaciado de la bóveda (fuera del hilo de la
	// interfaz). Recibe lo que se vio de ella al confirmar (`visto`) y `vaciar`, que
	// vacía exactamente eso (pqvault.Config.Expect) con el contexto que se le dé; la
	// llama cuando toca y puede repetirla. Si falla sin haberla llamado, no se vacía
	// nada. El Drive suelta ahí su fuente congelada EN EL MISMO PASO que vacía
	// (api.WithPQVaultRelease, ADR 0091 D17): la bóveda nueva tiene de dónde importar,
	// y el servidor compara la época y lo visto de la bóveda en una sola transacción.
	// Antes soltaba primero y vaciaba después, y si el vaciado se negaba —otro
	// dispositivo escribió mientras la persona se identificaba otra vez, que son
	// minutos— la fuente quedaba suelta y la bóveda llena.
	AlVaciar func(ctx context.Context, visto api.PQVaultExpect, vaciar func(context.Context) error) error
	// Retenida, si está, corre con la bóveda recién abierta y antes de entregarla
	// (fuera del hilo de la interfaz, con la intención de la cuenta): devuelve el modo
	// de la fuente del servidor si está retenida, o "" si no. Con la fuente retenida
	// la puerta cierra la bóveda sin entregarla y enseña la fuente retenida; un error
	// es un fallo más (BovedaFallo, con «Reintentar»). Nil: nunca está retenida.
	Retenida func(context.Context, *pqvault.Vault) (string, error)
	// Soltar es la salida de la fuente retenida (fuera del hilo de la interfaz):
	// la devuelve a `legacy` y dice si la bóveda guarda restos que hay que vaciar
	// antes de importar. Si sale bien, la puerta abre otra vez (vaciando, si toca).
	// Nil: la vista dice que se suelta desde la app del producto.
	Soltar func(context.Context) (vaciar bool, err error)
	// AlRetener, si está, sabe en el hilo de la interfaz que la puerta se paró en la
	// fuente retenida (quien espera a que abra deja de esperar).
	AlRetener func()
	// SinCopia, si está, pregunta al pulsar «Vaciar» si el servidor ya no guarda la copia
	// de la que la app volvía a empezar (correoSinCopia: Mail). La confirmación espera la
	// respuesta y dice lo que se pierde con ella.
	SinCopia func(context.Context) bool
	// SinVaciar: la puerta no vacía, ni con la clave que no abre ni ante un fallo: sin
	// el botón «Vaciar», y Vaciar no hace nada. Para el Drive de paso (DriveOficina):
	// vaciar su bóveda borra el Drive entero y se hace desde la app Drive (ADR 0091).
	SinVaciar bool
	// Franja: la puerta va encima de un editor o de una galería que siguen a la vista, y
	// se pinta en horizontal y sin tarjeta (ui.Desbloqueo.Franja).
	Franja bool
	// SoloConBoton: no ir sola a Sytue ID sin clave (o con una que no abre); se
	// enseña el botón desde el principio. Para las pruebas de los botones.
	SoloConBoton bool
	// SalidasSinClave (D4), si está con AnadirPasskey, pregunta a Sytue ID qué salida
	// tiene la cuenta sin la clave de desbloqueo (api.Account.SalidasDelCandado). Se
	// pregunta fuera del hilo de la interfaz y solo cuando falta la clave.
	//   - Si una passkey crearía la clave (sin contraseña de Sytue —una cuenta que
	//     entra por el SSO de su organización— y sin clave todavía), ofrece «Añadir una
	//     passkey».
	//   - Si además la cuenta ya tiene passkeys, conserva «Iniciar sesión» (y la ida
	//     sola a Sytue ID): entrar con la que tiene crea la clave en el relevo, y es la
	//     única salida si esa passkey vive en el autenticador del navegador, que no deja
	//     dar de alta otra (excludeCredentials). Lo mismo que el aviso del puente.
	//   - Sin passkeys, la puerta no va sola a Sytue ID, que volvería sin clave.
	// Con nada que ofrecer, o sin respuesta, lo de siempre.
	SalidasSinClave func(context.Context) (api.SalidasDelCandado, error)
	// AnadirPasskey abre el alta de una passkey en Sytue ID con la autorización de la
	// app de vuelta, y espera a que vuelva con la clave
	// (sesion.Suite.EntrarParaAnadirPasskey).
	AnadirPasskey func(context.Context) error
	// abrir y vaciar se sustituyen en pruebas.
	abrir, vaciar func(context.Context, pqvault.Config) (*pqvault.Vault, error)
}

// PuertaBoveda es la puerta. Sus métodos se llaman desde el hilo de la interfaz.
type PuertaBoveda struct {
	cfg  PuertaBovedaConfig
	life context.Context
	stop context.CancelFunc

	mu          sync.Mutex
	estado      EstadoBoveda
	ocupada     bool
	confirmando bool
	// preguntando: «Vaciar» espera a SinCopia; sinCopia es lo último que contestó.
	preguntando, sinCopia bool
	cerrada               bool
	// vaciarAlEntrar: un «vaciar» confirmado pidió iniciar sesión antes de tocar la
	// bóveda (sin la clave de desbloqueo no se puede sellar la nueva). Al volver a
	// entrar se termina de vaciar en vez de abrir la bóveda de antes, que volvería a
	// fallar. Nunca se pone si la bóveda ya se vació.
	vaciarAlEntrar bool
	// entroSola: la puerta ya fue sola a Sytue ID a por la clave (sin clave en el
	// dispositivo o con una que no abre). Una vez por puerta: si a la vuelta sigue
	// igual, se enseña el botón en vez de repetir sin fin.
	entroSola bool
	// salidas: falta la clave y es lo que Sytue ID dice que le sirve a la cuenta
	// (SalidasSinClave). Vacío, lo de siempre.
	salidas api.SalidasDelCandado
	// dejarDeEsperar corta la espera al navegador de VolverAEntrar o AnadirPasskey
	// (CancelarEspera), mientras dura; nil fuera de ella. esperaCancelada dice que la
	// cortó la persona.
	dejarDeEsperar  context.CancelFunc
	esperaCancelada bool
	// anadiendo: lo que se espera del navegador es el alta de una passkey, y no un
	// inicio de sesión. Solo cambia lo que dice la puerta mientras tanto.
	anadiendo bool
	// fallo es el código corto del último fallo genérico (CodigoFallo), para
	// enseñarlo debajo del aviso.
	fallo string
	// vaciable: «Vaciar» puede arreglar el último fallo genérico. Al abrir, solo si
	// puede venir de lo guardado (falloAjenoALoGuardado): la red, un 5xx, un 429, la
	// sesión o el acceso se arreglan reintentando o volviendo a entrar, y vaciar por
	// ellos borraba lo que solo está en la bóveda —en Mail, el correo recibido desde el
	// traspaso; en Drive, la fuente soltada y el Drive entero—. Si lo que falló fue un
	// vaciado, sí: la persona ya lo confirmó, no se tocó nada y «Vaciar» es repetir lo
	// que pidió, confirmándolo otra vez (como `release` en la web).
	vaciable bool
	// fusion: el último vaciado no soltó ni vació nada porque una fusión tiene cerrada
	// la organización (api.ErrFusionEnCurso, el 503 private_storage_admission_closed
	// de soltar la fuente del Drive al vaciar, D17). No es un fallo de nadie y basta
	// con esperar: la puerta lo dice (vault.releaseMerging) en vez del aviso de fallo,
	// sin su código ni «Volver a entrar», y no repite sola; «Vaciar» sigue para cuando
	// acabe, confirmándolo otra vez.
	fusion bool
	// modo es el de la fuente retenida, mientras el estado es BovedaRetenida.
	modo string
	// ultimaClave y conUltimaClave guardan el resumen SHA-256 de la última clave
	// probada (nunca la clave en claro), para que NotificarClave reintente solo si
	// llegó una clave nueva por la sesión compartida.
	ultimaClave    [sha256.Size]byte
	conUltimaClave bool
	// porSesion: el último fallo fue la sesión de la misma cuenta cambiando mientras
	// abría, no la clave; NotificarClave vuelve a probar aunque la clave sea la misma.
	porSesion bool
	vista     *vistaBoveda
}

// NuevaPuertaBoveda crea la puerta; Iniciar la abre.
func NuevaPuertaBoveda(cfg PuertaBovedaConfig) (*PuertaBoveda, error) {
	if !cfg.Scope.Valid() || cfg.Server == nil || cfg.Clave == nil || cfg.Lista == nil || cfg.Translate == nil {
		return nil, ErrPrivateResources
	}
	if cfg.Dispatch == nil {
		cfg.Dispatch = fyne.Do
	}
	if cfg.abrir == nil {
		cfg.abrir = pqvault.Open
	}
	if cfg.vaciar == nil {
		cfg.vaciar = pqvault.Reset
	}
	p := &PuertaBoveda{cfg: cfg}
	p.vista = nuevaVistaBoveda(p)
	return p, nil
}

// NuevaPuertaBovedaDeSesion es la puerta de un producto con la sesión de la suite:
// la clave de desbloqueo que comparten las apps del dispositivo, los clientes de
// Drive y Sytue ID con el token de la sesión, y volver a entrar en Sytue ID.
func NuevaPuertaBovedaDeSesion(suite *sesion.Suite, product string, translate func(string) string, lista func(context.Context, *pqvault.Vault)) (*PuertaBoveda, error) {
	if suite.SinSesion() || !storage.Product(product) {
		return nil, ErrPrivateResources
	}
	cancelarEsperasAlSalir(suite)
	owner := suite.Sesion.SnapshotIdentity()
	cuenta := api.NewAccount(suite.URL("id"), sesionBovedaDeCuenta{session: suite.Sesion, owner: owner}, nil)
	// Solo Mail firma acciones de entrada contra Sytue ID (ADR 0087, ADR 0095): para
	// Drive y los demás productos no se consulta ni registra clave de firma en Sytue ID.
	var registro pqvault.Registry
	var sinCopia func(context.Context) bool
	scope := storage.Scope{Tenant: owner.Organization, Subject: owner.Subject, Product: product}
	if product == "mail" {
		registro = cuenta
		correo := api.NewMail(suite.URL("mail"), sesionBovedaDeCuenta{session: suite.Sesion, owner: owner}, nil)
		sinCopia = func(ctx context.Context) bool { return correoSinCopia(ctx, correo, scope) }
	}
	return NuevaPuertaBoveda(PuertaBovedaConfig{
		Scope:    scope,
		SinCopia: sinCopia,
		Server:   api.NewDrive(suite.URL("drive"), sesionBovedaDeCuenta{session: suite.Sesion, owner: owner}, nil),
		Registry: registro,
		Espejo:   sesion.DirectorioEspejoBoveda(),
		Clave: func() []byte {
			clave, _ := suite.Sesion.Desbloqueo()
			return clave
		},
		Entrar: func(ctx context.Context) error { return suite.EntrarParaDesbloquear(ctx, "") },
		// D4: la salida de una cuenta del SSO sin clave, la misma regla que el puente.
		SalidasSinClave: cuenta.SalidasDelCandado,
		AnadirPasskey:   suite.EntrarParaAnadirPasskey,
		Intencion: func(ctx context.Context) (context.Context, error) {
			ctx = suite.Sesion.WithAuthorizationIntent(ctx)
			if auth.RequestAuthorizationIntent(ctx).Identity() != owner {
				return nil, auth.ErrAuthorizationChanged
			}
			return ctx, nil
		},
		Lista:     lista,
		Translate: translate,
	})
}

// sesionBovedaDeCuenta es la sesión de la suite atada a la cuenta de la bóveda.
// La bóveda se queda con su servidor mientras la app la usa, también para
// peticiones sin intención de autorización en el contexto (las del repositorio):
// cada una captura la suya y, si la sesión ya es de otra persona, falla en vez de
// llevar el token de la cuenta nueva a la bóveda de la anterior.
type sesionBovedaDeCuenta struct {
	session *auth.Session
	owner   auth.IdentitySnapshot
}

func (s sesionBovedaDeCuenta) intencion(ctx context.Context) (context.Context, error) {
	if auth.RequestAuthorizationIntent(ctx) == nil {
		ctx = s.session.WithAuthorizationIntent(ctx)
	}
	if auth.RequestAuthorizationIntent(ctx).Identity() != s.owner {
		return nil, auth.ErrAuthorizationChanged
	}
	return ctx, nil
}

func (s sesionBovedaDeCuenta) AccessToken(ctx context.Context) (string, error) {
	token, _, err := s.AccessTokenScoped(ctx)
	return token, err
}

func (s sesionBovedaDeCuenta) AccessTokenScoped(ctx context.Context) (string, *auth.AuthorizationScope, error) {
	ctx, err := s.intencion(ctx)
	if err != nil {
		return "", nil, err
	}
	return s.session.AccessTokenScoped(ctx)
}

func (s sesionBovedaDeCuenta) Invalidate(rechazado string) {
	if s.session.SnapshotIdentity() == s.owner {
		s.session.Invalidate(rechazado)
	}
}

// Objeto es la vista de la puerta.
func (p *PuertaBoveda) Objeto() fyne.CanvasObject { return p.vista.raiz }

// enFranja la pasa a la forma de lo que va encima de otra cosa (PuertaBovedaConfig.Franja).
// Antes de Iniciar.
func (p *PuertaBoveda) enFranja() {
	p.cfg.Franja = true
	p.vista = nuevaVistaBoveda(p)
}

// Scope es la bóveda de la puerta: la cuenta para la que se creó y su producto. Quien
// va a arrancarla vaciando (IniciarVaciando) mira con él que es la de la cuenta que lo
// confirmó, y no la de la sesión de ahora, que puede haber cambiado.
func (p *PuertaBoveda) Scope() storage.Scope { return p.cfg.Scope }

// Estado es lo que enseña ahora.
func (p *PuertaBoveda) Estado() EstadoBoveda {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.estado
}

// Iniciar abre la bóveda en el contexto de la presentación (con su intención de
// autorización: si la cuenta cambia, las peticiones fallan en vez de mezclarse).
func (p *PuertaBoveda) Iniciar(ctx context.Context) {
	p.mu.Lock()
	if p.life != nil || p.cerrada {
		p.mu.Unlock()
		return
	}
	p.life, p.stop = context.WithCancel(ctx) //nolint:gosec // G118: Cerrar llama a stop.
	p.mu.Unlock()
	p.abrir(false) //nolint:contextcheck // abrir usa p.life, que deriva de ctx y vive lo que la puerta.
}

// Reintentar vuelve a abrir con la clave que haya ahora. Abrir es lo contrario de
// vaciar: un vaciado pendiente de entrar se olvida, y habrá que confirmarlo otra vez.
func (p *PuertaBoveda) Reintentar() {
	p.mu.Lock()
	p.vaciarAlEntrar = false
	p.mu.Unlock()
	p.abrir(false)
}

// NotificarClave reintenta abrir la bóveda automáticamente cuando otra app o sección
// ha entregado la clave de desbloqueo de Sytue ID en la sesión compartida. Si la puerta
// ya probó exactamente esa misma clave sin éxito (BovedaNoAbre/BovedaFallo), no entra
// en bucle; salvo si lo que falló fue la sesión de la misma cuenta cambiando mientras
// abría (porSesion): el aviso es que la sesión ya cambió, y se vuelve a abrir sola.
func (p *PuertaBoveda) NotificarClave() {
	p.mu.Lock()
	reintentar := p.life != nil && !p.cerrada && !p.ocupada && !p.confirmando &&
		(p.estado == BovedaEntrar || p.estado == BovedaNoAbre || p.estado == BovedaFallo)
	estado, conUltima, ultima, porSesion := p.estado, p.conUltimaClave, p.ultimaClave, p.porSesion
	p.mu.Unlock()
	if !reintentar {
		return
	}
	clave := p.cfg.Clave()
	defer clear(clave)
	if len(clave) != recoverywrap.UnlockKeyLen {
		return
	}
	if estado != BovedaEntrar && conUltima && sha256.Sum256(clave) == ultima && !porSesion {
		return
	}
	p.abrir(false)
}

// VolverAEntrar trae la clave de desbloqueo de Sytue ID y vuelve a abrir (o, si un
// «vaciar» confirmado se quedó esperando la clave, termina de vaciar).
func (p *PuertaBoveda) VolverAEntrar() { p.volverCon(p.cfg.Entrar, false) }

// AnadirPasskey (D4) es VolverAEntrar por el alta de una passkey: la que crea la clave
// de una cuenta sin contraseña de Sytue, que vuelve con ella como de un inicio de
// sesión. Lo que haya pendiente (un vaciado esperando la clave) sigue igual.
func (p *PuertaBoveda) AnadirPasskey() {
	if p.cfg.AnadirPasskey != nil {
		p.volverCon(p.cfg.AnadirPasskey, true)
	}
}

// volverCon va a Sytue ID con `entrar` a por la clave y vuelve a abrir, o termina el
// vaciado que esperaba la clave. `anadiendo` es lo que se hace allí: dar de alta una
// passkey, o entrar.
func (p *PuertaBoveda) volverCon(entrar func(context.Context) error, anadiendo bool) {
	p.mu.Lock()
	if !p.ocupada {
		p.anadiendo = anadiendo
	}
	vaciar := p.vaciarAlEntrar
	p.vaciarAlEntrar = false
	p.mu.Unlock()
	open := p.cfg.abrir
	if vaciar {
		open = p.vaciarCon
	}
	p.correr(vaciar, true, func(life, espera context.Context) (context.Context, *pqvault.Vault, error) {
		ctx, vault, err := life, (*pqvault.Vault)(nil), error(nil)
		if entrar != nil {
			err = entrar(espera)
		}
		p.mu.Lock()
		cancelada := p.esperaCancelada && err != nil
		dejar := p.dejarDeEsperar
		p.dejarDeEsperar, p.esperaCancelada = nil, false
		p.mu.Unlock()
		if dejar != nil {
			dejar()
		}
		entro := err == nil
		switch {
		case entro:
			ctx, vault, err = p.abrirCon(life, open)
		case cancelada || errors.Is(err, sesion.ErrYaEntrando):
			// La persona dejó de esperar al navegador, u otra sección del proceso ya está
			// completando el inicio de sesión en el navegador: la puerta vuelve a lo que
			// hay abriendo con la clave que tenga (nunca vaciando: eso espera a entrar),
			// en vez de quedarse en un fallo de algo que nadie rompió. Si la clave aún
			// no ha llegado, NotificarClave abrirá en cuanto termine el otro login.
			ctx, vault, err = p.abrirCon(life, p.cfg.abrir)
		}
		// Si no se pudo entrar, o sigue sin clave, el vaciado pendiente sigue
		// pendiente: la bóveda no se tocó.
		var antes errAntesDeVaciar
		if vaciar && (!entro || errors.Is(err, pqvault.ErrSignin) && !errors.As(err, &antes)) {
			p.mu.Lock()
			p.vaciarAlEntrar = true
			p.mu.Unlock()
		}
		return ctx, vault, err
	})
}

// CancelarEspera deja de esperar la vuelta del navegador de VolverAEntrar o
// AnadirPasskey. Sin ella, quien cerraba la pestaña, cancelaba el diálogo de la
// passkey o tenía un autenticador sin PRF se quedaba hasta quince minutos (la espera
// del alta, auth.EsperaDe) mirando «Desbloqueando…» sin ningún botón; y mientras, la
// sesión de la suite tenía cogidos el puerto de vuelta del escritorio (las demás apps
// no podían entrar), su inicio de sesión (otro «Iniciar sesión» reabría el alta) y la
// transición privada (no se podía salir). Cortarla los suelta todos: es el contexto
// de sesion.Suite.entrarCon.
//
// La puerta no vuelve sola a Sytue ID después: lo ha decidido la persona.
func (p *PuertaBoveda) CancelarEspera() {
	p.mu.Lock()
	dejar := p.dejarDeEsperar
	if dejar != nil {
		p.esperaCancelada, p.entroSola = true, true
	}
	p.mu.Unlock()
	if dejar != nil {
		dejar()
	}
}

// esperasNavegador guarda las puertas de bóveda y paneles de Matrix que están esperando
// ahora la vuelta del navegador (VolverAEntrar / AnadirPasskey): CancelarEsperas las
// corta todas de una vez antes de cerrar sesión para no tropezar con ErrTransicionPrivada.
var esperasNavegador = struct {
	mu      sync.Mutex
	next    uint64
	activas map[uint64]func()
}{activas: map[uint64]func(){}}

func registrarEsperaNavegador(cancelar func()) func() {
	if cancelar == nil {
		return func() {}
	}
	esperasNavegador.mu.Lock()
	esperasNavegador.next++
	id := esperasNavegador.next
	esperasNavegador.activas[id] = cancelar
	esperasNavegador.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			esperasNavegador.mu.Lock()
			delete(esperasNavegador.activas, id)
			esperasNavegador.mu.Unlock()
		})
	}
}

// CancelarEsperas corta cualquier espera al navegador abierta en este proceso
// (PuertaBoveda o Panel) antes de salir de la sesión, soltando la transición privada
// para que Salir no falle con sesion.ErrTransicionPrivada (D4).
func CancelarEsperas() {
	esperasNavegador.mu.Lock()
	cancelar := make([]func(), 0, len(esperasNavegador.activas))
	for _, fn := range esperasNavegador.activas {
		cancelar = append(cancelar, fn)
	}
	esperasNavegador.mu.Unlock()
	for _, fn := range cancelar {
		fn()
	}
}

// IniciarVaciando arranca la puerta vaciando la bóveda: la app ya pidió y obtuvo la
// confirmación (la bóveda abría, pero lo que guarda no se pudo cargar).
func (p *PuertaBoveda) IniciarVaciando(ctx context.Context) {
	p.mu.Lock()
	if p.life != nil || p.cerrada {
		p.mu.Unlock()
		return
	}
	p.life, p.stop = context.WithCancel(ctx) //nolint:gosec // G118: Cerrar llama a stop.
	p.mu.Unlock()
	p.abrir(true) //nolint:contextcheck // abrir usa p.life, que deriva de ctx y vive lo que la puerta.
}

// vaciarCon es `vaciar` envuelto en AlVaciar. Con AlVaciar, lee antes lo que hay en
// la bóveda y vacía solo eso (Expect): si cambió entretanto, pqvault.ErrChanged y no
// se vacía nada. Sin él, vaciar es lo siguiente que pasa y vale lo que lea Reset al
// empezar, como hasta ahora.
func (p *PuertaBoveda) vaciarCon(ctx context.Context, cfg pqvault.Config) (*pqvault.Vault, error) {
	// Sin la clave no se sella la bóveda nueva: no se suelta nada hasta tenerla.
	if len(cfg.UnlockKey) != recoverywrap.UnlockKeyLen {
		return nil, pqvault.ErrSignin
	}
	if p.cfg.AlVaciar == nil {
		return p.cfg.vaciar(ctx, cfg)
	}
	llaves, err := p.cfg.Server.PQVaultKeys(ctx, p.cfg.Scope)
	if err != nil {
		return nil, errAntesDeVaciar{err}
	}
	visto := api.PQVaultExpect{VaultID: llaves.VaultID, Version: llaves.Version}
	cfg.Expect = &visto
	var vault *pqvault.Vault
	err = p.cfg.AlVaciar(ctx, visto, func(ctx context.Context) error {
		if vault != nil {
			return nil // ya vaciada: una bóveda no se estrena dos veces
		}
		var err error
		if vault, err = p.cfg.vaciar(ctx, cfg); err != nil {
			return errDelVaciado{err}
		}
		return nil
	})
	var delVaciado errDelVaciado
	switch {
	case err == nil && vault != nil:
		return vault, nil
	case vault != nil:
		// Vació y aun así falló después: la bóveda nueva no se entrega a medias.
		vault.Close()
		return nil, err
	case err == nil:
		return nil, errAntesDeVaciar{errSinVaciar}
	case errors.As(err, &delVaciado):
		return nil, delVaciado.err
	default:
		return nil, errAntesDeVaciar{err}
	}
}

// errSinVaciar: AlVaciar acabó sin llamar a `vaciar`, y la bóveda sigue como estaba.
var errSinVaciar = errors.New("cifrado: la bóveda no se vació")

// errAntesDeVaciar envuelve un fallo previo a vaciar: la bóveda sigue como estaba.
type errAntesDeVaciar struct{ err error }

func (e errAntesDeVaciar) Error() string { return e.err.Error() }
func (e errAntesDeVaciar) Unwrap() error { return e.err }

// errDelVaciado marca, al pasar por AlVaciar, un fallo del propio vaciado: la puerta
// lo trata como el de vaciar sin AlVaciar (no es un «antes de vaciar»).
type errDelVaciado struct{ err error }

func (e errDelVaciado) Error() string { return e.err.Error() }
func (e errDelVaciado) Unwrap() error { return e.err }

// PedirVaciado enseña la confirmación de vaciar, si la puerta lo ofrece ahora
// (ofreceVaciar: nada con SinVaciar ni tras un fallo que vaciar no arregla). Vale
// hasta la próxima operación de la puerta, que la cierra (correr).
func (p *PuertaBoveda) PedirVaciado() {
	p.mu.Lock()
	if !p.ofreceVaciar() || p.preguntando {
		p.mu.Unlock()
		return
	}
	life, preguntar := p.life, p.cfg.SinCopia
	p.preguntando, p.confirmando = preguntar != nil, preguntar == nil
	p.mu.Unlock()
	p.vista.pintar()
	if preguntar == nil {
		return
	}
	go func() {
		sinCopia := preguntar(life)
		p.cfg.Dispatch(func() {
			p.mu.Lock()
			// Si entretanto se volvió a abrir, la pregunta ya no viene a cuento (correr).
			if p.preguntando && p.ofreceVaciar() {
				p.confirmando, p.sinCopia = true, sinCopia
			}
			p.preguntando = false
			p.mu.Unlock()
			p.vista.pintar()
		})
	}()
}

// CancelarVaciado la esconde.
func (p *PuertaBoveda) CancelarVaciado() {
	p.mu.Lock()
	p.confirmando = false
	p.mu.Unlock()
	p.vista.pintar()
}

// Vaciar borra los datos cifrados de la bóveda y la estrena. Solo con la casilla
// de confirmación marcada: sin ella no hace nada.
func (p *PuertaBoveda) Vaciar(confirmado bool) {
	p.mu.Lock()
	permitido := confirmado && p.confirmando && p.ofreceVaciar()
	p.mu.Unlock()
	if !permitido {
		return
	}
	p.abrir(true)
}

// Cerrar cancela lo que esté en marcha. Una bóveda ya entregada es de la app.
func (p *PuertaBoveda) Cerrar() {
	p.mu.Lock()
	p.cerrada = true
	p.estado = BovedaCerrada
	stop := p.stop
	p.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (p *PuertaBoveda) abrir(reset bool) {
	open := p.cfg.abrir
	if reset {
		open = p.vaciarCon
	}
	p.correr(reset, false, func(life, _ context.Context) (context.Context, *pqvault.Vault, error) {
		ctx, vault, err := p.abrirCon(life, open)
		// Sin clave de desbloqueo, vaciar no llegó a tocar la bóveda: al volver a
		// entrar se termina. Un fallo de antes de vaciar (AlVaciar) no se arrastra.
		var antes errAntesDeVaciar
		if reset && errors.Is(err, pqvault.ErrSignin) && !errors.As(err, &antes) {
			p.mu.Lock()
			p.vaciarAlEntrar = true
			p.mu.Unlock()
		}
		return ctx, vault, err
	})
}

// abrirCon abre con la clave de la sesión, atado a su cuenta. Devuelve también el
// contexto de esa apertura, que es el que recibe la app con la bóveda.
//
// Si una renovación de token de la MISMA cuenta (otra app de la suite o el vigilante)
// invalida la revisión de la intención mientras se abría, reintenta con una intención
// recién capturada en vez de dar la puerta por cerrada y dejarla en blanco: al arrancar
// se juntan varias (intentosMismaCuenta).
func (p *PuertaBoveda) abrirCon(life context.Context, open func(context.Context, pqvault.Config) (*pqvault.Vault, error)) (context.Context, *pqvault.Vault, error) {
	for intento := range intentosMismaCuenta {
		ctx := life
		if p.cfg.Intencion != nil {
			var err error
			if ctx, err = p.cfg.Intencion(life); err != nil {
				return life, nil, err
			}
		}
		clave := p.cfg.Clave()
		p.anotarClave(clave)
		vault, err := open(ctx, pqvault.Config{Scope: p.cfg.Scope, Server: p.cfg.Server, Registry: p.cfg.Registry, UnlockKey: clave, Espejo: p.cfg.Espejo})
		clear(clave)
		if err == nil && p.cfg.Retenida != nil {
			var modo string
			modo, err = p.cfg.Retenida(ctx, vault)
			if err == nil && modo != "" {
				err = errFuenteRetenida{modo}
			}
			if err != nil {
				vault.Close()
				vault = nil
			}
		}
		if err != nil && errors.Is(err, auth.ErrAuthorizationChanged) && intento < intentosMismaCuenta-1 && p.mismaCuenta(life) {
			continue
		}
		return ctx, vault, err
	}
	return life, nil, auth.ErrAuthorizationChanged
}

// intentosMismaCuenta es cuántas veces abre abrirCon mientras las renovaciones de la
// misma cuenta le cambian la revisión de la intención. Al arrancar una app se juntan
// la renovación del arranque, la sesión que se vuelve a leer al conectar la escena y las
// de las otras apps de la suite: con solo un reintento, la segunda dejaba la puerta
// cerrada y en blanco con la persona dentro y su clave en el dispositivo.
const intentosMismaCuenta = 5

// mismaCuenta dice si la sesión sigue siendo la de la cuenta de la puerta: una
// intención nueva se deja capturar para ella. Sin Intencion no se sabe, y no lo es.
func (p *PuertaBoveda) mismaCuenta(life context.Context) bool {
	if p.cfg.Intencion == nil {
		return false
	}
	_, err := p.cfg.Intencion(life)
	return err == nil
}

// anotarClave recuerda el resumen SHA-256 de la última clave probada (nunca la clave).
func (p *PuertaBoveda) anotarClave(clave []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(clave) == recoverywrap.UnlockKeyLen {
		p.ultimaClave = sha256.Sum256(clave)
		p.conUltimaClave = true
	} else {
		p.ultimaClave = [sha256.Size]byte{}
		p.conUltimaClave = false
	}
}

// errFuenteRetenida: la bóveda abrió, pero la fuente del producto está retenida.
type errFuenteRetenida struct{ modo string }

func (e errFuenteRetenida) Error() string {
	return "cifrado: la fuente está retenida (" + e.modo + ")"
}

// soltarRetenida es el Soltar de la vista de la fuente retenida: corre fuera del
// hilo de la interfaz y, si sale bien, abre otra vez —vaciando si quedaron restos—, que
// ahora encuentra la fuente en `legacy` y entrega la bóveda para que la importe.
func (p *PuertaBoveda) soltarRetenida(ctx context.Context) error {
	if p.cfg.Intencion != nil {
		var err error
		if ctx, err = p.cfg.Intencion(ctx); err != nil {
			return err
		}
	}
	vaciar, err := p.cfg.Soltar(ctx)
	if errors.Is(err, api.ErrFuenteCambiada) {
		// La fuente ya no está en la época que se enseñó (otro dispositivo la soltó y
		// empezó otra): no se soltó nada. Se vuelve a mirar, sin vaciar: enseña lo de
		// ahora, con la casilla sin marcar, o abre si ya no está retenida.
		p.cfg.Dispatch(func() { p.soltada(false) }) //nolint:contextcheck // abrir corre en p.life, como abajo.
		return nil
	}
	if err != nil {
		// También api.ErrFusionEnCurso (una fusión tiene cerrada la organización): no
		// se soltó nada, no se repite y la vista de la fuente retenida lo dice sin tono
		// de error (vault.releaseMerging).
		return err
	}
	p.cfg.Dispatch(func() { p.soltada(vaciar) }) //nolint:contextcheck // abrir corre en p.life, la vida de la puerta, no en la de esta petición.
	return nil
}

// soltada: la fuente ya está en `legacy` (o cambió de época y hay que volver a
// mirarla). Si la puerta sigue parada en ella, abre.
func (p *PuertaBoveda) soltada(vaciar bool) {
	p.mu.Lock()
	retenida := p.estado == BovedaRetenida && !p.cerrada
	p.mu.Unlock()
	if retenida {
		p.abrir(vaciar)
	}
}

// correr hace una operación fuera del hilo de la interfaz, de una en una. `vaciando`
// dice si la operación vacía la bóveda: un fallo suyo deja «Vaciar» (vaciable).
// `navegador`, que espera al navegador: op recibe en `espera` un contexto que
// CancelarEspera corta (el botón se enseña desde el principio); sin él, `espera` es
// `life`.
func (p *PuertaBoveda) correr(vaciando, navegador bool, op func(life, espera context.Context) (context.Context, *pqvault.Vault, error)) {
	p.mu.Lock()
	if p.life == nil || p.cerrada || p.ocupada || p.estado == BovedaLista {
		p.mu.Unlock()
		return
	}
	p.ocupada, p.estado = true, BovedaAbriendo
	// Cada operación cierra la confirmación de vaciar, con la casilla sin marcar (al
	// pintar). Vale para un intento: lo que se vacía se lee al pulsar, y lo de ahora
	// puede tardar minutos (identificarse otra vez, soltar la fuente). Si acaba sin
	// vaciar —otro dispositivo escribió, la fuente cambió, la red—, lo que haya después
	// no lo vio nadie al marcarla, y un clic más no debe vaciarlo: «Vaciar» la pide
	// otra vez, como en la web (PqVaultGate.tsx cierra la suya y desmarca las casillas
	// al pulsar). Un vaciado pendiente de entrar no depende de ella (vaciarAlEntrar).
	p.confirmando, p.preguntando = false, false
	life, espera := p.life, p.life
	soltarRegistro := func() {}
	if navegador {
		espera, p.dejarDeEsperar = context.WithCancel(life) //nolint:gosec // G118: lo llama op al volver, o CancelarEspera.
		p.esperaCancelada = false
		soltarRegistro = registrarEsperaNavegador(p.CancelarEspera)
	}
	p.mu.Unlock()
	p.vista.pintar()
	go func() {
		defer soltarRegistro()
		ctx, vault, err := op(life, espera)
		salidas := p.salidasSinClave(ctx, err)
		// Fuera del hilo de la interfaz: Intencion toma el cerrojo de la sesión, que una
		// renovación tiene mientras habla con Sytue ID.
		mismaCuenta := errors.Is(err, auth.ErrAuthorizationChanged) && life.Err() == nil && p.mismaCuenta(life)
		if err == nil {
			ctx = p.intencionAlEntregar(ctx)
		}
		p.cfg.Dispatch(func() { p.terminar(life, ctx, vault, err, vaciando, mismaCuenta, salidas) })
	}()
}

// intencionAlEntregar es ctx con una intención de ahora para la misma cuenta: la app
// captura con ella su sesión de trabajo (Factory.Capture), y la de cuando empezó a
// abrir ya no vale si entretanto otra app renovó el token. Si la cuenta cambió, ctx tal
// cual, y la app lo ve al capturar.
func (p *PuertaBoveda) intencionAlEntregar(ctx context.Context) context.Context {
	if p.cfg.Intencion == nil {
		return ctx
	}
	if fresca, err := p.cfg.Intencion(ctx); err == nil {
		return fresca
	}
	return ctx
}

// salidasSinClave: sin clave (pqvault.ErrSignin), pregunta a Sytue ID qué salida tiene
// la cuenta (SalidasSinClave), con el contexto de la apertura, atado a la cuenta. No
// saber es no ofrecer nada nuevo: la puerta hace lo de siempre.
func (p *PuertaBoveda) salidasSinClave(ctx context.Context, err error) api.SalidasDelCandado {
	if p.cfg.SalidasSinClave == nil || p.cfg.AnadirPasskey == nil || !errors.Is(err, pqvault.ErrSignin) {
		return api.SalidasDelCandado{}
	}
	salidas, err := p.cfg.SalidasSinClave(ctx)
	if err != nil {
		return api.SalidasDelCandado{}
	}
	return salidas
}

// soloLaPasskey dice si la única salida es añadir una passkey: la crearía y la cuenta
// no tiene ninguna con la que entrar. Entonces ni «Iniciar sesión» ni ir sola a Sytue
// ID, que volverían sin clave.
func soloLaPasskey(s api.SalidasDelCandado) bool { return s.PasskeyCreaLaClave && !s.ConPasskeys }

func (p *PuertaBoveda) terminar(life, ctx context.Context, vault *pqvault.Vault, err error, vaciando, mismaCuenta bool, salidas api.SalidasDelCandado) {
	p.mu.Lock()
	p.ocupada = false
	if p.cerrada || life.Err() != nil || err == nil && ctx.Err() != nil {
		p.mu.Unlock()
		if vault != nil {
			vault.Close()
		}
		return
	}
	p.anotar(err, vaciando, mismaCuenta)
	estado := p.estado
	retenida := estado == BovedaRetenida
	p.salidas = api.SalidasDelCandado{}
	if estado == BovedaEntrar {
		p.salidas = salidas
	}
	// La clave es de la cuenta y vive en Sytue ID: sin ella aquí (o con una que no
	// abre) se va a buscarla sin pedir a la persona que pulse nada, una vez. No si la
	// única salida es añadir una passkey: entrar volvería sin clave, y crear una
	// passkey es algo que la persona decide.
	sola := (estado == BovedaEntrar || estado == BovedaNoAbre) && !p.entroSola && p.cfg.Entrar != nil && !p.cfg.SoloConBoton && !soloLaPasskey(p.salidas)
	if sola {
		p.entroSola = true
	}
	p.mu.Unlock()
	if retenida {
		p.vista.retener()
	}
	p.vista.pintar()
	if estado == BovedaLista {
		p.cfg.Lista(ctx, vault)
	}
	if retenida && p.cfg.AlRetener != nil {
		p.cfg.AlRetener()
	}
	if sola {
		p.VolverAEntrar() //nolint:contextcheck // VolverAEntrar corre en p.life, como todo lo de la puerta: life es ese mismo contexto.
	}
}

// anotar pasa el resultado de abrir (o de vaciar, con `vaciando`) al estado de la
// puerta (con p.mu tomado). `mismaCuenta` dice que la sesión sigue siendo la de la
// puerta: entonces un cambio de autorización no la cierra.
func (p *PuertaBoveda) anotar(err error, vaciando, mismaCuenta bool) {
	var fuente errFuenteRetenida
	switch {
	case err == nil:
		p.estado, p.confirmando = BovedaLista, false
	case errors.As(err, &fuente):
		p.estado, p.confirmando, p.modo = BovedaRetenida, false, fuente.modo
	case errors.Is(err, pqvault.ErrSignin):
		p.estado = BovedaEntrar
	case errors.Is(err, pqvault.ErrWrong):
		p.estado = BovedaNoAbre
	case errors.Is(err, auth.ErrAuthorizationChanged) && !mismaCuenta:
		// Otra cuenta: esta puerta ya no es de nadie.
		p.estado, p.cerrada = BovedaCerrada, true
	default:
		p.estado = BovedaFallo
	}
	p.fallo, p.vaciable = "", false
	p.porSesion = p.estado == BovedaFallo && errors.Is(err, auth.ErrAuthorizationChanged)
	p.fusion = p.estado == BovedaFallo && errors.Is(err, api.ErrFusionEnCurso)
	if p.estado == BovedaFallo {
		p.fallo = avisarFallo("la bóveda de "+p.cfg.Scope.Product, err)
		p.vaciable = vaciando || !falloAjenoALoGuardado(err)
	}
}

// ofreceVaciar dice si la puerta ofrece «Vaciar» ahora (con p.mu tomado): con la clave
// que no abre, siempre; tras un fallo, si vaciar lo puede arreglar (vaciable). Nunca
// con SinVaciar.
func (p *PuertaBoveda) ofreceVaciar() bool {
	if p.cfg.SinVaciar {
		return false
	}
	return p.estado == BovedaNoAbre || p.estado == BovedaFallo && p.vaciable
}

// vistaBoveda pinta la puerta sobre la tarjeta común (ui.Desbloqueo): en cada estado, su
// emblema, su título, su texto y los botones que tocan. Vaciar se confirma en la misma
// tarjeta, que cambia de contenido: mientras se confirma no hay otra cosa que pulsar.
type vistaBoveda struct {
	p        *PuertaBoveda
	raiz     *fyne.Container
	pantalla *ui.Desbloqueo
	// dejarDeEsperar corta la espera al navegador (CancelarEspera).
	entrar, anadir, otraVez, reintenta, dejarDeEsperar *ui.Boton
	vaciar, vaciarYa, cancelar                         *ui.Boton
	entiendo                                           *ui.Eleccion
	// suelta es la casilla de lo que se pierde al soltar la fuente, solo en las
	// puertas cuyo vaciado la suelta (clavesVaciar: Drive); nil en las demás.
	suelta *ui.Eleccion
	// retenida es la vista de la fuente retenida, que sustituye a la tarjeta mientras la
	// puerta está parada en ella.
	retenida *fyne.Container
}

func nuevaVistaBoveda(p *PuertaBoveda) *vistaBoveda {
	t := p.cfg.Translate
	v := &vistaBoveda{p: p, pantalla: PantallaAbriendo(t, p.cfg.Scope.Product)}
	boton := func(clave string, variante ui.Variante, hacer func()) *ui.Boton {
		return botonDesbloqueo(t(clave), variante, p.cfg.Franja, hacer)
	}
	v.entrar = boton("matrix.signIn", ui.Primario, p.VolverAEntrar)
	v.anadir = boton("vault.addPasskey", ui.Primario, p.AnadirPasskey)
	v.otraVez = boton("vault.signInAgain", ui.Primario, p.VolverAEntrar)
	v.reintenta = boton("action.retry", ui.Secundario, p.Reintentar)
	v.dejarDeEsperar = boton("action.cancel", ui.Secundario, p.CancelarEspera)
	v.vaciar = ui.NuevoBoton(t("vault.empty"), p.PedirVaciado).Con(ui.Fantasma, ui.TallaSM)
	v.vaciarYa = boton("vault.empty", ui.Peligro, func() { p.Vaciar(v.confirmado()) })
	v.cancelar = boton("action.cancel", ui.Secundario, p.CancelarVaciado)
	cambiar := func(bool) {
		v.vaciarYa.Inerte = !v.confirmado()
		v.vaciarYa.Refresh()
	}
	v.vaciarYa.Inerte = true
	v.entiendo = casillaDesbloqueo("", cambiar) // pintar pone lo que dice ahora
	// La puerta del Drive suelta la fuente al vaciar (AlVaciar): también la casilla
	// de lo que se pierde al soltarla, como la web.
	if claves := clavesVaciar(p.cfg.Scope.Product, false); claves.soltar != "" {
		v.suelta = casillaDesbloqueo(t(claves.soltar), cambiar)
	}
	v.pantalla.Franja = p.cfg.Franja
	v.pantalla.Discreta = v.vaciar
	v.retenida = container.NewStack()
	v.raiz = container.NewStack(v.pantalla, v.retenida)
	v.pintar()
	return v
}

// confirmado: todas las casillas de la confirmación de vaciar están marcadas.
func (v *vistaBoveda) confirmado() bool {
	return v.entiendo.Marcada && (v.suelta == nil || v.suelta.Marcada)
}

// retener monta, con el modo de ahora, la vista de la fuente retenida. Cada parada
// la monta de nuevo: la casilla vuelve a estar sin marcar.
func (v *vistaBoveda) retener() {
	p := v.p
	p.mu.Lock()
	modo, life := p.modo, p.life
	p.mu.Unlock()
	cfg := FuenteRetenidaConfig{Translate: p.cfg.Translate, Modo: modo, Reintentar: p.Reintentar, Contexto: life, Producto: p.cfg.Scope.Product, Franja: p.cfg.Franja}
	if p.cfg.Soltar != nil {
		cfg.Soltar = p.soltarRetenida
	}
	v.retenida.Objects = []fyne.CanvasObject{NuevaFuenteRetenida(cfg)}
	v.retenida.Refresh()
}

// mensajeDe es la clave del texto de la puerta en cada estado; vacía si no lleva.
func (p *PuertaBoveda) mensajeDe(estado EstadoBoveda, salidas api.SalidasDelCandado, vaciar, fusion bool) string {
	switch estado {
	case BovedaEntrar:
		if soloLaPasskey(salidas) {
			return "vault.addPasskeyBody"
		}
		return "matrix.signInBody"
	case BovedaNoAbre:
		return "vault.wrongKeyDevice"
	case BovedaFallo:
		// El aviso de fallo dice que se puede vaciar («puedes vaciar…»). Ante un fallo
		// pasajero no se ofrece (D14), y el aviso tampoco lo promete: el mismo que da
		// la web en ese caso (PqVaultGate, `soloReintentar`).
		switch {
		case fusion:
			// Una fusión tiene cerrada la organización: no es un fallo, es esperar.
			return "vault.releaseMerging"
		case !vaciar:
			return "matrix.failed"
		}
		return clavesVaciar(p.cfg.Scope.Product, false).fallo
	default:
		return ""
	}
}

// pintar pone la tarjeta como toca ahora.
func (v *vistaBoveda) pintar() {
	p, t := v.p, v.p.cfg.Translate
	p.mu.Lock()
	estado, fallo, vaciar, fusion := p.estado, p.fallo, p.ofreceVaciar(), p.fusion
	salidas, preguntando, anadiendo := p.salidas, p.preguntando, p.anadiendo
	claves, confirmando := clavesVaciar(p.cfg.Scope.Product, p.sinCopia), vaciar && p.confirmando
	esperando := estado == BovedaAbriendo && p.dejarDeEsperar != nil
	p.mu.Unlock()

	d := v.pantalla
	d.Cuerpo, d.Acciones, d.Codigo = nil, nil, ""
	d.Descripcion = p.mensajeDe(estado, salidas, vaciar, fusion)
	switch {
	case confirmando:
		d.Estado, d.Titulo, d.Descripcion = ui.DesbloqueoBorrado, "vault.emptyTitle", claves.cuerpo
		d.Cuerpo = objetosDe(v.casillas()...)
		d.Con(v.vaciarYa, v.cancelar)
	case esperando:
		d.Estado, d.Titulo, d.Descripcion = ui.DesbloqueoNavegador, "vault.gateBrowser", "vault.gateBrowserBody"
		if anadiendo {
			d.Descripcion = "vault.addPasskeyBody"
		}
		d.Con(v.dejarDeEsperar)
	case estado == BovedaEntrar:
		// Con passkeys, «Iniciar sesión» sigue (entrar con la que tiene crea la clave) y
		// «Añadir una passkey» va debajo, como en el aviso del puente.
		d.Estado, d.Titulo = ui.DesbloqueoLlave, "vault.gateTitle"
		v.anadir.Variante = ui.Primario
		if !soloLaPasskey(salidas) {
			d.Con(v.entrar)
			v.anadir.Variante = ui.Secundario
		}
		if salidas.PasskeyCreaLaClave {
			d.Acciones = append(d.Acciones, v.anadir)
		}
		v.reintenta.Variante = ui.Secundario
		d.Acciones = append(d.Acciones, v.reintenta)
	case estado == BovedaNoAbre:
		d.Estado, d.Titulo = ui.DesbloqueoLlave, "vault.gateWrongKey"
		v.otraVez.Variante, v.reintenta.Variante = ui.Primario, ui.Secundario
		d.Con(v.otraVez, v.reintenta)
	case estado == BovedaFallo && fusion:
		// Durante una fusión, ni el código de un fallo ni «Volver a entrar», que no la
		// acaba antes: «Reintentar» y, para cuando termine, «Vaciar».
		d.Estado, d.Titulo = ui.DesbloqueoEspera, "vault.gateLater"
		v.reintenta.Variante = ui.Primario
		d.Con(v.reintenta)
	case estado == BovedaFallo:
		// Casi siempre es la red o el servidor: lo primero es volver a intentarlo.
		d.Estado, d.Titulo, d.Codigo = ui.DesbloqueoFallo, "vault.attention", fallo
		v.reintenta.Variante, v.otraVez.Variante = ui.Primario, ui.Secundario
		d.Con(v.reintenta, v.otraVez)
	case estado == BovedaAbriendo:
		d.Estado, d.Titulo, d.Descripcion = ui.DesbloqueoAbriendo, "matrix.unlocking", "vault.gateOpeningBody"
	default:
		// Entregada o cerrada: quien la montó pone lo suyo en su lugar en este mismo turno.
		d.Estado, d.Titulo = ui.DesbloqueoAbierto, "matrix.title"
	}
	d.Titulo = t(d.Titulo)
	if d.Descripcion != "" {
		d.Descripcion = t(d.Descripcion)
	}
	mostrar(v.vaciar, vaciar && !confirmando)
	v.vaciar.Cargando = preguntando
	v.vaciar.Refresh()
	v.entiendo.Etiqueta = t(claves.casilla)
	if !confirmando {
		for _, c := range v.casillas() {
			c.Marcada = false
			c.Refresh()
		}
		v.vaciarYa.Inerte = true
	}
	mostrar(d, estado != BovedaRetenida)
	mostrar(v.retenida, estado == BovedaRetenida)
	d.Refresh()
}

// casillas son las de la confirmación de vaciar.
func (v *vistaBoveda) casillas() []*ui.Eleccion {
	if v.suelta == nil {
		return []*ui.Eleccion{v.entiendo}
	}
	return []*ui.Eleccion{v.entiendo, v.suelta}
}

func mostrar(o fyne.CanvasObject, si bool) {
	if si {
		o.Show()
	} else {
		o.Hide()
	}
}
