// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// AplicacionDrive es el Drive privado de una app nativa que lo consume: Photos y PDF,
// y de paso la ofimática y Mail (DriveOficina). La app Drive monta lo mismo con sus
// propias piezas (secciones/drive). Va siempre por la bóveda directa (ADR 0086): desde
// el 2026-12-06 las apps no usan Matrix para Drive (ElegirAlmacenDrive), así que la
// app de Matrix ni se construye ni arranca, como en AplicacionRegistros. Una cuenta
// con la fuente retenida la ve en la puerta de la bóveda (PuertaDriveDeSesion), con
// su salida.

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// AplicacionDriveConfig es el Drive privado de una app.
type AplicacionDriveConfig struct {
	// Matrix era la app de Matrix de siempre, con Product "drive". Ya no se
	// construye: de ella se usan Suite (con NativeApp), Product, Translate, CanStart
	// y State. Application, Window, Build, BeforeOpen, Mount y SoltarFuente quedan
	// sin usar; los anfitriones de secciones/ los siguen rellenando hasta que se
	// quite su parte de Matrix.
	Matrix PrivateApplicationConfig[*privateDrive.Repository]
	// MontarBoveda monta la vista sobre el repositorio de la bóveda, ya
	// inicializado.
	MontarBoveda func(context.Context, Cuenta, *privateDrive.Repository) (ApplicationView, error)
	// SinSoltar: la fuente retenida se enseña sin su salida, diciendo que se suelta
	// desde la app del producto, y un fallo de carga con la bóveda abierta solo deja
	// reintentar (sin «Vaciar»). Para quien usa Drive de paso (DriveOficina): así solo
	// suelta y vacía quien enseña el Drive entero (ADR 0091).
	SinSoltar bool
	// AlRetener, si está, sabe en el hilo de la interfaz que la puerta se paró en la
	// fuente retenida.
	AlRetener func()
	// Franja: la app enseña su puerta encima de lo que sigue a la vista (el editor de la
	// ofimática, la galería de Photos), y no en su lugar.
	Franja bool
}

// AplicacionDrive es el Drive de la bóveda de una app. Sus métodos se llaman desde
// el hilo de la interfaz.
type AplicacionDrive struct {
	host *anfitrionDrive
}

// NuevaAplicacionDrive monta la app; Start la arranca.
func NuevaAplicacionDrive(cfg AplicacionDriveConfig) (*AplicacionDrive, error) {
	suite := cfg.Matrix.suite()
	if suite.SinSesion() || cfg.Matrix.Product != "drive" || cfg.Matrix.Translate == nil || cfg.MontarBoveda == nil {
		return nil, ErrPrivateResources
	}
	fabrica, err := NuevaFabricaBoveda(suite, "drive")
	if err != nil {
		return nil, err
	}
	translate := cfg.Matrix.Translate
	driveURL := suite.URL("drive")
	host := &anfitrionDrive{
		translate: translate,
		identity: func() (auth.IdentitySnapshot, bool) {
			return suite.Sesion.SnapshotIdentity(), suite.Estado().Dentro()
		},
		puede: cfg.Matrix.CanStart,
		abrir: func(ctx context.Context, vault *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error) {
			recursos, repository, err := AbrirDriveBoveda(ctx, fabrica, driveURL, vault)
			if err != nil {
				return nil, nil, err
			}
			return recursos, repository, nil
		},
		compartido: &soporteDriveCompartido{
			tomar: func(owner auth.IdentitySnapshot) (*PrestamoDriveCompartido, bool) {
				return TomarDriveCompartido(suite, owner, driveURL)
			},
			enCurso: func(owner auth.IdentitySnapshot) bool {
				return EnCursoDriveCompartido(suite, owner, driveURL)
			},
			esperar: func(ctx context.Context, owner auth.IdentitySnapshot) (*PrestamoDriveCompartido, bool) {
				return EsperarDriveCompartido(ctx, suite, owner, driveURL)
			},
			abrir: func(ctx context.Context, owner auth.IdentitySnapshot, vault *pqvault.Vault) (*PrestamoDriveCompartido, error) {
				return AbrirDriveCompartido(ctx, suite, owner, driveURL, fabrica, vault)
			},
			invalidar: func(owner auth.IdentitySnapshot) {
				InvalidarDriveCompartido(suite.Sesion, owner, driveURL)
			},
		},
		montar:   cfg.MontarBoveda,
		estado:   cfg.Matrix.State,
		dispatch: fyne.Do,
		slot:     container.NewStack(),
		sinSesion: func() fyne.CanvasObject {
			return ui.NuevaPaginaSinSesionCon(translate, func() { go func() { _ = suite.Entrar(context.Background()) }() })
		},
		sinVaciar: cfg.SinSoltar,
		franja:    cfg.Franja,
	}
	host.puerta = func(lista func(context.Context, *pqvault.Vault)) (puertaDrive, error) {
		puerta, err := PuertaDriveDeSesion(suite, translate, lista)
		if err != nil {
			return nil, err
		}
		if cfg.SinSoltar {
			puerta.cfg.Soltar = nil
			puerta.cfg.SinVaciar = true
		}
		puerta.cfg.AlRetener = cfg.AlRetener
		if cfg.Franja {
			puerta.enFranja()
		}
		return puerta, nil
	}
	suite.AlCambiar(func(sesion.Estado) { fyne.Do(host.adoptar) })
	return &AplicacionDrive{host: host}, nil
}

func (a *AplicacionDrive) Objeto() fyne.CanvasObject { return a.host.slot }

// Start abre la puerta de la bóveda para la cuenta de la sesión.
func (a *AplicacionDrive) Start() { a.host.adoptar() }

// Retry vuelve a intentarlo: abre otra vez la puerta si el Drive no está montado.
func (a *AplicacionDrive) Retry() { a.host.reintentar() }

// Show era enseñar el panel de Matrix. Sin Matrix no hace nada: la vista ya está a
// la vista. Sigue porque lo llama el anfitrión de PDF (secciones/certipdf).
func (a *AplicacionDrive) Show() {}

// Close desmonta lo de la bóveda.
func (a *AplicacionDrive) Close() { a.host.cerrar() }

// puertaDrive es lo que el anfitrión usa de PuertaBoveda (sustituible en pruebas).
type puertaDrive interface {
	Objeto() fyne.CanvasObject
	Iniciar(context.Context)
	// IniciarVaciando arranca vaciando la bóveda (la confirmación ya se pidió).
	IniciarVaciando(context.Context)
	NotificarClave()
	Cerrar()
}

// repositorioBoveda es lo que el anfitrión usa de PreparedDriveRepository.
type repositorioBoveda interface {
	Initialize(context.Context) error
	Close()
	DriveRepository() *privateDrive.Repository
}

// DriveRepository es el repositorio de dominio que envuelve.
func (r *PreparedDriveRepository) DriveRepository() *privateDrive.Repository { return r.Repository }

// soporteDriveCompartido conecta anfitrionDrive al pool compartido del proceso
// (ADR 0095). Nil en pruebas unitarias que ejercitan anfitrionDrive aislado.
type soporteDriveCompartido struct {
	tomar     func(auth.IdentitySnapshot) (*PrestamoDriveCompartido, bool)
	enCurso   func(auth.IdentitySnapshot) bool
	esperar   func(context.Context, auth.IdentitySnapshot) (*PrestamoDriveCompartido, bool)
	abrir     func(context.Context, auth.IdentitySnapshot, *pqvault.Vault) (*PrestamoDriveCompartido, error)
	invalidar func(auth.IdentitySnapshot)
}

type anfitrionDrive struct {
	translate  func(string) string
	identity   func() (auth.IdentitySnapshot, bool)
	puede      func() bool
	puerta     func(func(context.Context, *pqvault.Vault)) (puertaDrive, error)
	abrir      func(context.Context, *pqvault.Vault) (*RecursosBoveda, repositorioBoveda, error)
	compartido *soporteDriveCompartido
	montar     func(context.Context, Cuenta, *privateDrive.Repository) (ApplicationView, error)
	estado     func(ApplicationState, error)
	dispatch   func(func())
	slot       *fyne.Container
	// sinSesion es la página de quien no ha entrado, con su «Iniciar sesión».
	sinSesion func() fyne.CanvasObject
	// sinVaciar: un fallo de carga solo deja reintentar (AplicacionDriveConfig.SinSoltar).
	sinVaciar bool
	// franja: lo que se enseña va encima de otra cosa (AplicacionDriveConfig.Franja).
	franja bool

	owner   auth.IdentitySnapshot
	inside  bool
	life    context.Context
	stop    context.CancelFunc
	cerrado bool
	ocupado bool
	vigente puertaDrive
	// fallo es el último fallo al cargar el Drive de la bóveda (para volver a él).
	fallo    error
	recursos *RecursosBoveda
	prestamo *PrestamoDriveCompartido
	repo     repositorioBoveda
	vista    *ApplicationView
}

func (h *anfitrionDrive) puedeEmpezar() bool { return h.puede == nil || h.puede() }

// recursoVigente dice si los recursos montados siguen atados a una sesión vigente.
// Si otra app de la suite completó un inicio de sesión o reidentificación para la misma
// cuenta (rotando la revisión del testigo), devuelve false para reabrir limpiamente.
//
//nolint:contextcheck // Comprueba la vida propia de los recursos montados.
func (h *anfitrionDrive) recursoVigente() bool {
	if h.prestamo != nil {
		return h.prestamo.Check(h.prestamo.Context()) == nil
	}
	if h.recursos != nil {
		return h.recursos.Check(h.recursos.Context()) == nil
	}
	return true
}

// desbloquearSiDisponible aprovecha el desbloqueo ya completado por otra sección o app
// de la suite (pool compartido o clave recién llegada a la sesión compartida).
func (h *anfitrionDrive) desbloquearSiDisponible(life context.Context, owner auth.IdentitySnapshot) {
	if h.compartido != nil {
		if prestamo, ok := h.compartido.tomar(owner); ok {
			if h.vigente != nil {
				h.vigente.Cerrar()
				h.vigente = nil
			}
			h.montarPrestamo(life, owner, prestamo)
			return
		}
	}
	if h.vigente != nil {
		h.vigente.NotificarClave()
	}
}

// adoptar sigue a la sesión: otra cuenta (o salir) desmonta lo de la anterior y
// abre la puerta para la nueva. Refrescar el token no cambia nada; si otra app
// entregó la clave de desbloqueo o renovó el testigo de la misma cuenta, desbloquea
// o reabre automáticamente sin pedir nada a la persona.
func (h *anfitrionDrive) adoptar() {
	if h.cerrado {
		return
	}
	owner, inside := h.identity()
	if h.life != nil && h.owner == owner && h.inside == inside {
		if !inside || h.recursoVigente() {
			if inside && h.repo == nil && !h.ocupado && h.puedeEmpezar() {
				h.desbloquearSiDisponible(h.life, owner)
			}
			return
		}
	}
	h.soltar()
	h.owner, h.inside = owner, inside
	if !inside || owner.Subject == "" {
		h.enseñar(h.sinSesion())
		return
	}
	h.life, h.stop = context.WithCancel(context.Background()) //nolint:gosec // G118: soltar y cerrar llaman a stop.
	if h.puedeEmpezar() {
		h.abrirPuerta(h.life, h.owner, false)
	} else {
		// Photos solo lo pide cuando hace falta, y la ofimática al pulsar «Guardar en
		// Drive»: hasta entonces, nada.
		h.enseñar(container.NewStack())
	}
}

func (h *anfitrionDrive) reintentar() {
	if h.cerrado || h.ocupado {
		return
	}
	if h.life == nil {
		// Sin arrancar: adoptar decide.
		h.adoptar()
		return
	}
	if (h.repo != nil && h.recursoVigente()) || !h.puedeEmpezar() {
		// Ya montada y vigente, o aún no hace falta.
		return
	}
	h.soltarBoveda()
	h.abrirPuerta(h.life, h.owner, false)
}

func (h *anfitrionDrive) actual(life context.Context, owner auth.IdentitySnapshot) bool {
	if h.cerrado || life.Err() != nil || h.life != life || h.owner != owner {
		return false
	}
	actual, inside := h.identity()
	return inside && actual == owner
}

func (h *anfitrionDrive) abrirPuerta(life context.Context, owner auth.IdentitySnapshot, vaciar bool) {
	if h.compartido != nil {
		if vaciar {
			h.compartido.invalidar(owner)
		} else if h.reutilizarCompartido(life, owner) {
			return
		}
	}
	h.abrirPuertaPropia(life, owner, vaciar)
}

func (h *anfitrionDrive) reutilizarCompartido(life context.Context, owner auth.IdentitySnapshot) bool {
	if prestamo, ok := h.compartido.tomar(owner); ok {
		h.montarPrestamo(life, owner, prestamo)
		return true
	}
	if h.compartido.enCurso == nil || !h.compartido.enCurso(owner) {
		return false
	}
	h.ocupado = true
	h.enseñarCargando()
	go h.esperarPrestamoCompartido(life, owner)
	return true
}

func (h *anfitrionDrive) esperarPrestamoCompartido(life context.Context, owner auth.IdentitySnapshot) {
	prestamo, ok := h.compartido.esperar(life, owner)
	h.dispatch(func() {
		if !h.actual(life, owner) {
			if prestamo != nil {
				go prestamo.Close()
			}
			return
		}
		h.ocupado = false
		if ok && prestamo != nil {
			h.montarPrestamo(life, owner, prestamo)
			return
		}
		h.abrirPuertaPropia(life, owner, false)
	})
}

func (h *anfitrionDrive) abrirPuertaPropia(life context.Context, owner auth.IdentitySnapshot, vaciar bool) {
	var vigente puertaDrive
	puerta, err := h.puerta(func(ctx context.Context, vault *pqvault.Vault) {
		h.bovedaLista(life, owner, vigente, ctx, vault)
	})
	if err != nil {
		h.fallar(err) //nolint:contextcheck // Soltar la bóveda vive más que esta apertura: espera a la vista y cierra sin cancelar.
		return
	}
	vigente = puerta
	h.vigente = vigente
	h.enseñar(puerta.Objeto())
	if vaciar {
		puerta.IniciarVaciando(life)
		return
	}
	puerta.Iniciar(life)
}

func (h *anfitrionDrive) montarPrestamo(life context.Context, owner auth.IdentitySnapshot, prestamo *PrestamoDriveCompartido) {
	if !h.actual(life, owner) || h.repo != nil {
		go prestamo.Close()
		return
	}
	view, err := h.montar(prestamo.Context(), prestamo, prestamo.DriveRepository()) //nolint:contextcheck // La vista vive lo que la cuenta compartida.
	if err != nil {
		go prestamo.Close()
		h.fallarAbierta(err) //nolint:contextcheck // Soltar la bóveda vive más que esta apertura.
		return
	}
	h.prestamo, h.repo, h.vista = prestamo, prestamo, &view
	h.enseñar(view.Object)
	if h.estado != nil {
		h.estado(ApplicationReady, nil)
	}
}

// bovedaLista recibe la bóveda abierta (hilo de la interfaz): abre los recursos y
// el repositorio, y lo inicializa fuera del hilo.
//
//nolint:revive // ctx no va primero: es el de la puerta, distinto de la vida de la cuenta.
func (h *anfitrionDrive) bovedaLista(life context.Context, owner auth.IdentitySnapshot, puerta puertaDrive, ctx context.Context, vault *pqvault.Vault) {
	if !h.actual(life, owner) || puerta == nil || h.vigente != puerta || h.repo != nil || h.ocupado {
		vault.Close()
		return
	}
	h.ocupado = true
	h.enseñarCargando()
	if h.compartido != nil {
		go func() {
			prestamo, err := h.compartido.abrir(ctx, owner, vault)
			h.dispatch(func() { h.inicializadaPrestamo(life, owner, puerta, prestamo, err) })
		}()
		return
	}
	go func() {
		recursos, repo, err := h.abrir(ctx, vault)
		if err == nil {
			// El repositorio vive lo que la cuenta (recursos.Context), no lo que la
			// entrega de la puerta.
			err = repo.Initialize(recursos.Context()) //nolint:contextcheck // ver arriba.
		}
		h.dispatch(func() { h.inicializada(life, owner, puerta, recursos, repo, err) })
	}()
}

func (h *anfitrionDrive) inicializadaPrestamo(life context.Context, owner auth.IdentitySnapshot, puerta puertaDrive, prestamo *PrestamoDriveCompartido, err error) {
	vigente := h.actual(life, owner) && h.vigente == puerta
	if vigente {
		h.ocupado = false
	}
	if err == nil && vigente && prestamo != nil {
		var view ApplicationView
		view, err = h.montar(prestamo.Context(), prestamo, prestamo.DriveRepository()) //nolint:contextcheck // La vista vive lo que la cuenta compartida.
		if err == nil {
			h.prestamo, h.repo, h.vista = prestamo, prestamo, &view
			h.enseñar(view.Object)
			if h.estado != nil {
				h.estado(ApplicationReady, nil)
			}
			return
		}
	}
	if prestamo != nil {
		go prestamo.Close()
	}
	if vigente {
		h.fallarAbierta(err) //nolint:contextcheck // Soltar la bóveda vive más que esta apertura.
	}
}

func (h *anfitrionDrive) inicializada(life context.Context, owner auth.IdentitySnapshot, puerta puertaDrive, recursos *RecursosBoveda, repo repositorioBoveda, err error) {
	vigente := h.actual(life, owner) && h.vigente == puerta
	if vigente {
		h.ocupado = false
	}
	if err == nil && vigente {
		var view ApplicationView
		view, err = h.montar(recursos.Context(), recursos, repo.DriveRepository()) //nolint:contextcheck // La vista vive lo que la cuenta, no lo que la apertura.
		if err == nil {
			h.recursos, h.repo, h.vista = recursos, repo, &view
			h.enseñar(view.Object)
			if h.estado != nil {
				h.estado(ApplicationReady, nil)
			}
			return
		}
	}
	// Fallo o cuenta vieja: nada queda abierto. El diario guarda lo pendiente.
	if repo != nil {
		go func() { repo.Close(); recursos.Close() }()
	} else if recursos != nil {
		recursos.Close()
	}
	if vigente {
		h.fallarAbierta(err) //nolint:contextcheck // Soltar la bóveda vive más que esta apertura: espera a la vista y cierra sin cancelar.
	}
}

// fallarAbierta es fallar cuando la bóveda sí abrió pero su Drive no se pudo cargar
// (la importación del servidor no cuadra, o la fuente ya no está): además de
// reintentar, deja vaciar, como la web. Sin esta salida, una bóveda recién vaciada
// cuya fuente ya era `private` se quedaba en «reintentar» para siempre.
//
// Solo si el fallo es de lo guardado (conVaciarSiArregla, la misma regla que la app
// Drive): ante uno pasajero —sin red, un 503— se reintenta, porque vaciar suelta la
// fuente descartando lo escrito desde la migración y estrena la bóveda del Drive entero.
//
// Sin la salida si es el Drive de paso (sinVaciar): vaciar desde «Guardar en Drive» de
// la ofimática o desde Mail soltaba la fuente y borraba el Drive entero —originales de
// Photos, PDF, adjuntos— con un texto que habla de «los datos de esta app». Se vacía
// desde la app Drive, la que enseña el Drive entero.
func (h *anfitrionDrive) fallarAbierta(err error) {
	h.fallo = err
	h.fallar(err)
	aviso, ok := h.slot.Objects[0].(*ui.Desbloqueo)
	if !ok || h.sinVaciar {
		return
	}
	conVaciarSiArregla(aviso, err, h.translate, h.pedirVaciado)
}

// pedirVaciado enseña la confirmación de vaciar, con su casilla obligatoria
// (confirmacionVaciar, la misma que la del correo).
func (h *anfitrionDrive) pedirVaciado() {
	if h.cerrado || h.ocupado || h.life == nil {
		return
	}
	h.enseñar(confirmacionVaciar(h.translate, "drive", false, h.vaciar, func() { h.fallarAbierta(h.fallo) }))
}

// vaciar abre la puerta vaciando: suelta la fuente del servidor en el mismo paso (AlVaciar) y
// estrena la bóveda, que vuelve a importar el Drive del servidor.
func (h *anfitrionDrive) vaciar() {
	if h.cerrado || h.ocupado || h.life == nil || !h.actual(h.life, h.owner) {
		return
	}
	if h.compartido != nil {
		h.compartido.invalidar(h.owner)
	}
	h.soltarBoveda()
	h.abrirPuerta(h.life, h.owner, true)
}

func (h *anfitrionDrive) fallar(err error) {
	h.soltarBoveda()
	// El código corto (drive.import.row_heads, http.409…) debajo del aviso: sin él,
	// en producción no había forma de saber qué comprobación lo rechazó. Una fusión en
	// curso no es un fallo: se dice sin rojo (PantallaDeFallo).
	aviso := PantallaDeFallo(h.translate, "drive", "el Drive de la bóveda", err)
	h.enseñar(aviso.Con(botonDesbloqueo(h.translate("action.retry"), ui.Primario, h.franja, h.reintentar)))
	if h.estado != nil {
		h.estado(ApplicationFailed, err)
	}
}

// soltarBoveda cierra la puerta, desmonta la vista y retira repositorio y
// bóveda (o suelta solo el préstamo si es compartida). Lo pendiente queda en el diario.
func (h *anfitrionDrive) soltarBoveda() {
	if h.vigente != nil {
		h.vigente.Cerrar()
		h.vigente = nil
	}
	view, repo, recursos, prestamo := h.vista, h.repo, h.recursos, h.prestamo
	h.vista, h.repo, h.recursos, h.prestamo = nil, nil, nil, nil
	if view != nil && view.Detach != nil {
		view.Detach()
	}
	if repo == nil && recursos == nil && prestamo == nil {
		return
	}
	go func() {
		if view != nil && view.Join != nil {
			_ = view.Join(context.Background())
		}
		if prestamo != nil {
			prestamo.Close()
			return
		}
		if repo != nil {
			repo.Close()
		}
		recursos.Close()
	}()
}

func (h *anfitrionDrive) soltar() {
	if h.stop != nil {
		h.stop()
	}
	h.life, h.stop, h.ocupado = nil, nil, false
	h.soltarBoveda()
}

func (h *anfitrionDrive) cerrar() {
	h.soltar()
	h.cerrado = true
}

func (h *anfitrionDrive) enseñarCargando() {
	h.enseñar(PantallaAbriendo(h.translate, "drive"))
}

func (h *anfitrionDrive) enseñar(object fyne.CanvasObject) {
	if d, ok := object.(*ui.Desbloqueo); ok {
		d.Franja = h.franja
	}
	h.slot.Objects = []fyne.CanvasObject{object}
	h.slot.Refresh()
	ui.RecolocarBarraSuite(h.slot)
}
