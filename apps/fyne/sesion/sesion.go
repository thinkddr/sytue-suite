// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package sesion es lo TRANSVERSAL de una app nativa de la suite: quién ha entrado, con
// qué apariencia, en qué idioma y cómo aparece ante los demás.
//
// Trece binarios instalados y UN inicio de sesión: quien entra en Sytue Mail no vuelve a
// entrar en Drive. Cada `cmd/` monta esto en una línea y se lo pasa a sus clientes de
// API; el menú de cuenta enchufa aquí «quién ha iniciado sesión», «cerrar sesión», el
// tema, el idioma y la presencia.
//
// # Dónde vive cada cosa, y por qué son tres sitios (ADR 0050)
//
//   - La SESIÓN en el llavero del sistema (apps/nucleo/auth): es un secreto. Una entrada
//     para las trece apps, y por eso cerrarla en una la cierra en todas.
//   - La APARIENCIA y el IDIOMA en la carpeta compartida (apps/nucleo/ajustes): no son
//     secretos, y meterlos en el llavero haría que abrir una app pidiera permiso en
//     macOS para saber si va en oscuro, que es absurdo. Si el llavero no está, la app
//     abre igual con el tema elegido.
//   - La PRESENCIA en el servidor (api.Hub): la ven los demás. Una copia local sería una
//     segunda verdad que se queda vieja en cuanto se cambia desde la web o el teléfono.
//
// # Cómo se enteran las otras doce
//
// Un solo mecanismo para lo local: `ajustes.Vigilar` mira cada dos segundos si el
// fichero compartido ha cambiado. Con el tema, se aplica en caliente. Con la sesión, el
// fichero solo lleva una MARCA y quien la ve vuelve a preguntarle al llavero.
//
// El idioma NO se aplica en caliente: las pantallas reciben su traductor al construirse
// y rehacerlas enteras sería reabrir la app por dentro. Se aplica al siguiente arranque,
// que es lo que hace también el escritorio de cualquier sistema. Cerrar sesión sí es
// inmediato: eso no admite «en el siguiente arranque».
//
// La presencia no pasa por el fichero: se le pregunta al Hub en el mismo latido que la
// mantiene viva. El Hub NO la empuja por su flujo SSE —solo manda `ready` y
// `notification`, ver `services/hub/internal/http/stream.go`—, así que hasta que lo haga
// el retardo es el del latido.
package sesion

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ventana"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/documentos"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// cadaVistazo es cada cuánto se mira si otra app ha cambiado algo. Dos lecturas de menos
// de cien bytes: al lado de lo que cuesta pintar un fotograma no se nota, y dos segundos
// es lo que tarda alguien en mirar la otra ventana después de cambiar el tema.
const cadaVistazo = 2 * time.Second

// oidcDe es el cliente de Sytue ID de la suite en `apex`, sin navegador que abrir (lo
// pone Abrir). El client_id va con el CAMINO DE VUELTA, no con el producto: el móvil
// vuelve por el esquema propio de cada app (`sytue-mobile`, migración 0071) y el
// escritorio a un servidor efímero del equipo (`sytue-desktop`, 0069). Se decide al
// abrir y no en Entrar porque el refresco lo usa igual: renovar con el client_id del
// escritorio un token emitido al móvil sale 401 cuando ya nadie está mirando. También lo
// usa el refresco sin ventana de Android (fondo_sinventana.go), que solo renueva.
func oidcDe(apex string, movil bool) *auth.OIDC {
	// Comparte api.Transporte (HTTP/2 ping + api.CerrarOciosas tras suspensión en iOS)
	// con un plazo realista para red móvil en vez de http.DefaultTransport + 10 s.
	o := &auth.OIDC{
		Issuer: api.ServiceURL(apex, "id"),
		HTTP:   &http.Client{Transport: api.Transporte, Timeout: 30 * time.Second},
	}
	if movil {
		o.Cliente = auth.ClientIDMovil
	}
	return o
}

// Suite es lo transversal de esta app. El cero no vale: se monta con Abrir.
//
// Es una VISTA sobre lo transversal del proceso (`compartida`), con el producto desde el
// que se mira. La que devuelve Abrir es la del producto del binario —el de su
// `FyneApp.toml`—, y con un producto por binario es la única que hay. Dentro de un
// conjunto (secciones.go) cada sección tiene la suya (Seccion): la misma sesión, el
// mismo Hub y el mismo estado, con SU producto donde importa cuál es.
type Suite struct {
	*compartida
	// producto es la sección que ve esta suite; vacío, el producto del binario.
	producto string
}

// compartida es lo de la suite que hay UNA vez por proceso, lleve el binario un
// producto o varios: la sesión, el Hub, la apariencia, los receptores de vida y lo de
// cada producto (`receptores`, el widget), guardado por producto.
type compartida struct {
	// Sesion entrega un access token vigente. Es lo que se le pasa a los clientes de
	// `api`, que lo esperan como `api.Session`.
	Sesion *auth.Session
	// Hub es el cliente de Sytue Hub, que es quien sabe de presencia.
	Hub *api.Hub

	app             fyne.App
	apex            string
	alReciente      func(ruta, tipo string) error // de cada sesión: se llama desde otra gorrutina
	oidc            *auth.OIDC
	almacen         *auth.AlmacenSesion
	reidentificando atomic.Bool
	cacheAlmacen    atomic.Pointer[almacenCache]
	// entradas cuenta los inicios de sesión completados en este proceso (entrarCon):
	// Entrar, EntrarParaDesbloquear y Reidentificar. Lo lee Drive en el sistema para
	// saber si, tras app_password_reauth, ya hay una identificación nueva.
	entradas atomic.Uint64
	// driveSistema es el controlador de Drive en el sistema de esta app, o nil
	// (drive_sistema.go).
	driveSistema atomic.Pointer[controladorDriveSistema]

	mu               sync.Mutex
	visto            ajustes.Estado
	generacionSesion string
	marcaPropia      atomic.Pointer[marcasSesion]
	// epocaSesion es la época de identidad adoptada con generacionSesion
	// (ajustes.MarcarIdentidad): solo cambia cuando cambia quién, no al renovar.
	epocaSesion string
	// widgets es lo de los widgets nativos de esta app (widgets.go).
	widgets widgetsSuite
	// recordatorios son los que esta app deja puestos en el sistema (recordatorios.go); nil en
	// la que no tiene.
	recordatorios atomic.Pointer[recordatorios]
	// fallos es el informe que dejó la última caída de esta app (fallos.go).
	fallos fallos
	// despertar es el registro de esta app en el Hub para el aviso silencioso de iOS
	// (despertar.go).
	despertar despertarSuite
	presencia api.EstadoPresencia
	// mensaje es el de estado que se está publicando, caduca cuándo se quita solo y
	// adoptado si se puso en otra app; anunciadoDe es de quién es, y "" que aún no se ha
	// latido (mensaje_estado.go). turnoEstado va de latido en latido: se toma antes que mu.
	mensaje     string
	caduca      time.Time
	adoptado    bool
	anunciadoDe string
	turnoEstado sync.Mutex
	alCambiar   []func(Estado)
	// alVolver y alFondo son los apuntados a la vida de la app (primerplano.go).
	alVolver, alFondo []func()
	// alDatos son las pantallas apuntadas a los cambios de su producto (datos.go).
	alDatos []*oyenteDatos
	// alDormir y alDespertar, los de la vida del equipo (suspension.go).
	alDormir, alDespertar []func()
	// principal son los receptores del producto del binario, y secciones los de cada
	// producto que un conjunto lleva dentro (secciones.go); `conjunto` es lo demás que
	// declaró ConSecciones. Sin conjunto, todo es del principal, como siempre.
	principal receptores
	secciones map[string]*receptores
	conjunto  conjuntoSuite
	// arrancada dice si el `main` ya ha registrado a sus receptores, y con ello si un
	// enlace sin dueño es uno que esta app no reconoce.
	arrancada  bool
	haciaDonde time.Duration // cada cuánto pide el Hub que se lata; 0 aún sin saberlo
	// orgs y reentrar son los dobles de Sytue ID y del navegador para probar el cambio de
	// organización (organizacion.go); nil, los de verdad.
	orgs     organizador
	reentrar func(context.Context) error
	// entrando dice que hay un Entrar esperando al navegador, y autorizando es la URL
	// que le abrió: pulsar «Iniciar sesión» otra vez la vuelve a abrir en vez de pedir
	// un segundo login, que no podría escuchar en el mismo puerto de vuelta.
	privateRevoke           func(context.Context, auth.TestigoTrabajo, auth.IdentitySnapshot) error
	privateWorkMu           sync.Mutex
	privateWorkNext         uint64
	privateWork             map[uint64]privateWorkRegistration
	privateTransitionActive bool
	// privateTransitionUnresolved fences this process after a login whose token
	// exchange succeeded but whose durable adoption failed: the stored login may
	// be partially replaced, so nothing private starts again until a restart
	// re-reads the store. It is never cleared in this process.
	privateTransitionUnresolved bool
	privateTransitionNext       uint64
	privateTransitionCycle      uint64
	privateTransitionLatest     EventoTransicionPrivada
	privateTransitions          map[uint64]privateTransitionParticipant
	entrando                    bool
	autorizando                 string

	tareasAlmacenMu  sync.Mutex
	tareasAlmacen    map[uint64]context.CancelCauseFunc
	tareasAlmacenSeq uint64
	tareasAlmacenWG  sync.WaitGroup
	almacenCerrando  bool

	// alCambiarSiempre son los AlCambiar de la propia suite que siguen a la sesión
	// también sin escena (el widget); los de alCambiar esperan a la escena (fondo.go).
	alCambiarSiempre []func(Estado)
	// fondo es la API de fondo del driver (fondo.go); nil, la de siempre con escena.
	fondo conductorFondo
	// sinEscena: iOS lanzó la app sin interfaz y aún no hay escena. cambioRetenido: la
	// sesión cambió mientras tanto y las apps no se han enterado.
	sinEscena, cambioRetenido bool
	// trasEscena es lo de CuandoHayaEscena que espera a la escena, en orden.
	trasEscena []func()
	// bloqueoPendiente: la plataforma puede lanzar sin escena (iOS) y el bloqueo de la
	// suite aún no se ha comprobado en este proceso; se comprueba al conectar la escena
	// (fondo.go). verificando: se está pidiendo ahora, y las URL que llegan esperan en
	// urlsRetenidas.
	bloqueoPendiente, verificando bool
	urlsRetenidas                 []*url.URL
	// retenida: con el bloqueo puesto y sin pasar, la sesión guardada no se adopta.
	retenida atomic.Bool
	// abierta se cierra al acabar Abrir; nil en las suites que las pruebas montan a mano.
	abierta chan struct{}
	// ilegibleAlAbrir: Abrir no pudo leer la sesión guardada (el llavero falló; en iOS,
	// lanzada con el teléfono bloqueado). Estar «fuera» entonces no es saber que no hay
	// nadie, y el primer aviso del widget no borra nada (iniciarWidgets).
	ilegibleAlAbrir bool
	// aplicando serializa aplicar: el vigilante y el refresco de fondo pueden llamarlo a
	// la vez, y sin esto la lectura más vieja de la sesión podía ganar (fondo.go).
	aplicando sync.Mutex
	// pausaEnFondo: en esta plataforma lo que dice que hay alguien —la presencia, el SSE
	// de la barra— se para al dejar el primer plano (iOS: la app suspendida puede volver
	// a correr para su widget). enFondo lo lleva repartir, y vuelta despierta a latir al
	// volver (primerplano.go).
	pausaEnFondo     bool
	vueltaAnticipada bool
	enFondo          atomic.Bool
	vuelta           chan struct{}
	vueltaVigilar    chan struct{}
	// arranque son las goroutines que lanza Arrancar y que mueren con su ctx: el
	// vigilante, el latido y el enchufe de enlaces. Solo las pruebas esperan a que acaben
	// (esperarArranque), para que nada escriba en su carpeta temporal cuando ya se borra.
	arranque sync.WaitGroup
}

// Estado es lo que el menú de cuenta enseña.
type Estado struct {
	// Sujeto es el `sub` de quien ha entrado, o "" si no hay nadie.
	Sujeto string
	// GeneracionSesion identifica la sesión adoptada por esta app. No contiene
	// tokens; cambia en cada renovación.
	GeneracionSesion string
	// EpocaSesion es la época de identidad adoptada: cambia solo cuando cambia quién.
	// Es lo que captura el widget antes de leer (capturarWidget).
	EpocaSesion string
	// Tema es "claro", "oscuro", "traslucido" o "" (el del sistema).
	Tema string
	// Color es el color de la suite EN VIGOR: el que eligió la persona o, si no ha
	// elegido, el de su organización; sin ambos, el de cada app.
	Color string
	// ColorPropio es el que eligió LA PERSONA; "" es que no ha elegido y
	// sigue a su organización. ConOrganizacion dice si hay organización a la que seguir:
	// una cuenta personal no tiene quien fije nada, y sin sesión tampoco.
	ColorPropio     string
	ConOrganizacion bool
	// ColorOrg es el color que fija la organización; sin elegir, el de cada app. Es el de la
	// muestra de «Organización» en el selector.
	ColorOrg string
	// Idioma es la etiqueta elegida, o "" (el del sistema).
	Idioma string
	// Presencia es la última que dijo el Hub.
	Presencia api.EstadoPresencia
	// Mensaje es el texto de estado que la acompaña, y MensajeCaduca cuándo se quita solo:
	// el cero, si no lo hace o si se puso en otra app, que es la que lo sabe.
	Mensaje       string
	MensajeCaduca time.Time
}

// Dentro dice si hay sesión.
func (e Estado) Dentro() bool { return e.Sujeto != "" }

// Abrir monta lo transversal y aplica el tema elegido ANTES de que se pinte nada. No
// habla con la red y no abre ningún navegador: una app tiene que poder arrancar sin
// conexión y sin sesión. Para entrar, Entrar.
func Abrir(a fyne.App, apex string) *Suite {
	if apex == "" {
		apex = api.ApexProd
	}
	prepararCasa() // en Android, antes de leer nada de disco
	quitarAvisosEIrse(a.Metadata().ID)
	sistema.PonerHoraLocal() // en un teléfono, antes de enseñar ninguna hora
	// Lo primero después: si algo de lo que sigue se cae, que quede escrito (fallos.go).
	caidas := prepararFallosDe(a)
	ponerSoloLectura()
	estado := ajustes.Leer()
	sinGraficos(a, estado)
	tema.Elegir(estado.Tema)

	s := &Suite{compartida: &compartida{app: a, apex: apex, visto: estado, abierta: make(chan struct{}), fallos: caidas, alReciente: alReciente}}
	s.prepararFondo(conductorDe(a))
	s.engancharVida(a)
	// La Mac App Store vuelve por el esquema como el móvil (vuelta_tienda.go), así que
	// también renueva con su client_id.
	s.oidc = oidcDe(apex, a.Driver().Device().IsMobile() || vueltaPorEsquema)
	s.oidc.Open = func(destino string) error {
		s.mu.Lock()
		s.autorizando = destino
		s.mu.Unlock()
		return abrir(a, destino)
	}
	if receptor, ok := a.(fyne.URLHandler); ok {
		receptor.SetOnOpenURL(s.recibirURL)
	} else {
		// Solo sucede con un Fyne anterior al fork de Sytue. No se impide abrir la
		// app, pero el login por esquema y los enlaces entrantes no pueden funcionar.
		slog.Warn("sesion: este Fyne no recibe URL entrante; hace falta el fork de Sytue")
	}
	// Y si esta app YA está abierta, el enlace es suyo: se le pasa y este proceso se va
	// sin pintar nada. Sale aquí, antes de que nadie cree una ventana o un cliente.
	// Solo en escritorio y solo con identificador de paquete: en móvil lo resuelve el
	// sistema, y sin identificador —las pruebas— no hay enchufe que valga.
	// El `os.Exit` está aquí y no en cada `main` a propósito: son trece binarios y
	// trece copias de esto es justo lo que §13.2 dice que no se hace. Y tiene que ser
	// un exit: la otra instancia ya se ha quedado el enlace, así que este proceso no
	// tiene nada que pintar.
	if id := a.Metadata().ID; id != "" && !a.Driver().Device().IsMobile() && reenviar(id, os.Args[1:]) {
		os.Exit(0) //nolint:revive // deep-exit deliberado: ver el comentario de arriba
	}
	// Una ruta PELADA en los argumentos —la de «Abrir con» en Linux, o la de quien lanza
	// la app a mano con un fichero— no la entrega el fork, que solo pasa lo que trae
	// esquema. Se entrega aquí, como `file://`, y espera a su receptor igual que un enlace.
	for _, arg := range os.Args[1:] {
		if u, err := url.Parse(arg); err == nil && u.Scheme != "" {
			continue // lo ha entregado ya el fork
		}
		if crudo, ok := ficheroDeArg(arg); ok {
			if u, err := url.Parse(crudo); err == nil {
				s.recibirURL(u)
			}
		}
	}
	// Con el bloqueo puesto, la sesión guardada no se abre sin que el dueño diga quién
	// es; si no lo dice, la app no abre (entrar otra vez por el navegador sería saltarse
	// el bloqueo con la sesión que el navegador tenga con Sytue ID). Va después del
	// reenvío: la copia que ya estaba abierta ya se desbloqueó.
	//
	// Donde la app puede lanzarse sin escena (iOS) no se pregunta aquí: sin interfaz no
	// hay Face ID que pedir, y con el teléfono bloqueado ni siquiera se lee si el bloqueo
	// está puesto. Se pregunta al conectar la escena (fondo.go) y, hasta entonces, con el
	// bloqueo puesto la sesión guardada no se adopta.
	pedirSytueID := false
	if s.bloqueoSinComprobar() {
		s.retenerSiBloqueada(estado)
	} else {
		pedirSytueID = pedirSytueIDAlAbrir(estado)
	}
	// En un Linux sin llavero la sesión va a un fichero cifrado (apps/nucleo/auth): se
	// dice una vez, al guardarla por primera vez, y con qué protegerla mejor.
	auth.SinLlavero = func() {
		t, err := i18n.New(i18n.Negotiate(sistema.Idioma(), estado.Idioma), i18n.Common())
		if err == nil {
			s.avisarSistema(t.T("shell.keyring.missing", nil), t.T("shell.keyring.missingBody", nil), nil)
		}
	}
	s.almacen = s.oidc.Almacen()
	// El formato anterior no guardaba emisor/cliente. Sólo producción y el cliente
	// histórico de esta plataforma pueden importar esa entrada. Migración + lectura
	// inicial van en un solo CerrojoSesion y una sola lectura del almacén seguro.
	guardados, marcas, err := s.migrarYLeerSesion(context.Background(), apex == api.ApexProd)
	s.generacionSesion, s.epocaSesion = marcas.generacion, marcas.epoca
	s.visto.Sesion, s.visto.Epoca = marcas.generacion, marcas.epoca
	s.ilegibleAlAbrir = err != nil
	if err != nil {
		// Sin llavero se puede trabajar: lo que no se puede es recordar la sesión.
		slog.Warn("sesion: el almacén seguro no se deja leer; habrá que entrar", "error", err)
	}
	if pedirSytueID {
		s.reidentificando.Store(true)
		guardados = auth.Tokens{}
		s.prepararReidentificacion(estado)
	}
	s.Sesion = auth.NewSession(guardados, auth.Compartida(s.oidc.Renew, s.cargarSesion, s.guardarSesion), s.guardarSesion)
	// El color y la forma, ya con la sesión: lo que no eligió la persona lo dice su
	// organización, y eso viene guardado con ella. Antes de que se pinte nada.
	s.elegirApariencia(estado.Ajustes)
	// El tamaño de texto del sistema se pone ya, antes de que nadie cree una ventana.
	ventana.SeguirAjustes(a, func() {
		s.elegirApariencia(ajustes.Leer().Ajustes)
		a.Settings().SetTheme(tema.Sytue{})
	})
	s.Hub = api.NewHub(api.ServiceURL(apex, "hub"), s.Sesion, nil)
	// El aviso del sistema pulsado cuando la app que lo puso ya no vivía llega aquí.
	escritorio.AlSeguir(s.seguirAviso)
	// En Linux, un aviso pulsado con la app cerrada la despierta por D-Bus: su nombre de
	// bus se coge ya, que es a quien D-Bus entrega lo que la despertó.
	if id := a.Metadata().ID; id != "" && !a.Driver().Device().IsMobile() {
		if err := escritorio.RecibirAvisos(id); err != nil {
			slog.Info("sesion: los avisos pulsados con la app cerrada no la despertarán", "error", err)
		}
	}
	// Y en el móvil, `ficheros.Elegir` abre el selector del toolkit (elegir.go).
	s.ponerSelector()
	close(s.abierta) // ya se puede pedir el bloqueo al conectar la escena (fondo.go)
	return s
}

// seguirAviso lleva a su destino un aviso del sistema pulsado cuando la app que lo puso
// ya no estaba viva —un toast viejo, un aviso de Android tras matar el proceso—: lo mismo
// que pulsarlo en la campana (`ui/barraavisos.go`), marcarlo leído y abrir su página en
// la app de su producto. El host lo pone la suite, no el aviso.
//
//nolint:contextcheck // lo lanza un clic, no hay contexto de nadie que heredar
func (s *Suite) seguirAviso(d escritorio.Destino) {
	// El destino de un aviso viejo llega por un ENLACE (`escritorio.Pulsado`), y un enlace
	// lo escribe cualquiera: un origen que no es un producto no se sigue. Sin esto,
	// `api.ServiceURL` entraba en pánico y el enlace cerraba la app.
	if !api.EsProducto(d.Origen) {
		slog.Info("sesion: el aviso pulsado no es de ningún producto de la suite", "origen", d.Origen)
		return
	}
	if d.Aviso != "" {
		go func() {
			ctx, parar := context.WithTimeout(context.Background(), 10*time.Second)
			defer parar()
			_ = s.Hub.MarkRead(ctx, d.Aviso) // perder un «visto» no quita el destino
		}()
	}
	web := api.ServiceURL(s.apex, d.Origen) + d.Ruta
	fyne.Do(func() {
		if err := api.AbrirURL(s.app, d.Origen, web); err != nil {
			slog.Warn("sesion: el aviso pulsado no ha podido abrir su destino", "error", err)
		}
	})
}

// URL es la raíz del servicio de un producto, para construir su cliente con esta sesión:
//
//	api.NewDrive(s.URL("drive"), s.Sesion, nil)
func (s *Suite) URL(producto string) string { return api.ServiceURL(s.apex, producto) }

// Apex es el dominio de la suite (`sytue.eu`), que es lo que piden `api.AbrirEn` y
// `api.AppURL` para llevar a la WEB de otro producto. Se publica porque la alternativa
// era recortarle el subdominio a `URL("one")`, y eso deja de valer en cuanto un entorno
// no reparta los productos como subdominios del apex.
func (s *Suite) Apex() string { return s.apex }

// Organizacion es la organización activa de la sesión, o "" sin sesión: la que llevan
// los enlaces a otras apps como segmento del path (ADR 0056). Es nil-safe a propósito —
// se compone enlaces también en las pruebas, donde no hay sesión—.
func (s *Suite) Organizacion() string {
	if s.Sesion == nil {
		return ""
	}
	return s.Sesion.Organizacion()
}

// Idioma es el que hay que usar para construir las pantallas: el elegido en el menú de
// cuenta y, si no hay ninguno, el del sistema operativo.
func (s *Suite) Idioma() i18n.Locale {
	s.mu.Lock()
	elegido := s.visto.Idioma
	s.mu.Unlock()
	// `SYTUE_IDIOMA` por encima de todo: sirve para mirar una pantalla en otro idioma
	// sin cambiarle la preferencia a nadie. Estaba en `cmd/diapos` y solo ahí; aquí
	// vale para los trece binarios y se escribe una vez.
	if v := os.Getenv("SYTUE_IDIOMA"); v != "" {
		elegido = v
	}
	// El segundo argumento de Negotiate es justo esto: lo guardado manda sobre lo que
	// diga el sistema, y si no vale (o no hay), se negocia con el sistema.
	return i18n.Negotiate(sistema.Idioma(), elegido)
}

// Estado es lo que hay ahora mismo.
func (s *Suite) Estado() Estado {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.estado()
}

func (s *Suite) estado() Estado {
	sujeto := s.Sesion.Subject()
	s.aplicarMarcaPropia()
	return Estado{
		Sujeto:           sujeto,
		GeneracionSesion: s.generacionSesion,
		EpocaSesion:      s.epocaSesion,
		Tema:             s.visto.Tema,
		Color:            s.color(s.visto.Ajustes),
		ColorPropio:      s.visto.Color,
		ConOrganizacion:  sujeto != "" && !s.Sesion.EsCuentaPersonal(),
		ColorOrg:         cmp.Or(s.Sesion.ColorDeOrg(), tokens.ColorDeCadaApp),
		Idioma:           s.visto.Idioma,
		Presencia:        s.presencia,
		Mensaje:          s.mensaje,
		MensajeCaduca:    s.caduca,
	}
}

// AlCambiar apunta a quien quiera enterarse de que algo transversal ha cambiado —aquí o
// en otra de las doce apps—. Se le llama SIEMPRE en el hilo de la interfaz.
func (s *Suite) AlCambiar(f func(Estado)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alCambiar = append(s.alCambiar, f)
}

// AlAbrirURL registra quién maneja un enlace que el sistema haya abierto en esta
// aplicación. La vuelta OIDC en curso se consume antes de llamar a estos handlers:
// nunca se confunde un código de autorización con un deep link de producto.
//
// El callback se ejecuta en el hilo de la interfaz. El registro es para que el
// binario dueño de un fichero pueda recibir su ruta o identificador sin que la
// sesión sepa qué producto es.
//
// Lo que llegó ANTES de Arrancar se le entrega a CADA receptor que se apunte hasta
// entonces. No es un caso raro, es el normal: en escritorio la URL entra por la línea de
// órdenes, y Fyne la despacha dentro de Abrir —antes de arrancar, en el hilo principal,
// la ejecuta en el acto—, cuando el `main` todavía no ha tenido ocasión de llamar aquí.
// Sin esto, pulsar un documento con la app cerrada abría la app y perdía el documento.
//
// A cada uno y no solo al primero porque Diapos, Calcus, Contactos y Photos registran
// dos —el de su ruta propia y el de AlAbrirFichero— y cada receptor mira si el enlace es
// suyo: dárselo solo al primero lo perdía cuando el primero no era el suyo. Lo que llega
// después de Arrancar va a los que ya están y a nadie más.
//
// En la suite de una sección de un conjunto (Seccion) es AlAbrirURLDe de su producto:
// solo le llega lo suyo, y lo que esperaba en su cola mientras se montaba.
func (s *Suite) AlAbrirURL(f func(*url.URL)) {
	if f == nil {
		return
	}
	s.mu.Lock()
	r := s.receptoresLocked()
	r.alAbrirURL = append(r.alAbrirURL, f)
	pendientes := slices.Clone(r.cola)
	s.mu.Unlock()
	for _, u := range pendientes {
		f(u)
	}
}

// AlAbrirFichero es AlAbrirURL para el caso que tienen las cinco apps que abren
// documentos de otras (`apps/nucleo/api/abrir.go`): Drive lanza
// `sytue-docs:/open-from-drive?file=…&volver=…` y quien lo recibe quiere la referencia
// desarmada, no el `*url.URL`.
//
// `cargar` trae el fichero y lo ENSEÑA. Corre en su propia goroutine —habla con la red,
// y el hilo de la interfaz no se bloquea—, así que lo que toque la pantalla lo envuelve
// en `fyne.Do`. Si devuelve error —no hay sesión, el fichero ya no está, el formato no
// se entiende—, o si todavía no hay con qué cargarlo y se pasa nil, el enlace sigue a
// la MISMA página en la web, que es lo que ya hacía Drive si la app no estuviera
// instalada. Es la diferencia entre acabar en el documento y acabar en una ventana en
// blanco, que es peor que no haber registrado el esquema.
func (s *Suite) AlAbrirFichero(producto string, cargar func(context.Context, api.Apertura) error) {
	s.AlAbrirURL(func(u *url.URL) {
		if uri, ok := ficheroLocal(u); ok {
			s.abrirLocal(producto, uri, cargar)
			return
		}
		ap, ok := api.LeerApertura(producto, u)
		if !ok {
			if !esRaiz(u) && !s.esPropia(u) {
				s.NoEncontrado() // una ruta que esta app no reconoce
			}
			return
		}
		ruta := u.EscapedPath()
		if u.RawQuery != "" {
			ruta += "?" + u.RawQuery
		}
		// La página web del respaldo: la org del ENLACE manda si la trae (dice a qué
		// organización apunta) y si no, la de la sesión; y una ruta que ya lleva el
		// prefijo es ya una página de la web y va tal cual (api.WebDeApertura).
		web := api.WebDeApertura(s.apex, producto, s.Organizacion(), ruta)
		if cargar == nil {
			s.abrirEnWeb(web, nil)
			return
		}
		go func() {
			ctx, parar := context.WithTimeout(context.Background(), plazoApertura)
			defer parar()
			if err := cargar(ctx, ap); err != nil {
				// Si el servicio dice que NO ESTÁ, la web diría lo mismo: se dice aquí.
				if noEsta(err) && s.NoEncontrado() {
					return
				}
				// Al hilo de la interfaz: abrir el navegador en móvil es un Intent o
				// `UIApplication`, y esos no se llaman desde cualquier goroutine.
				fyne.Do(func() { s.abrirEnWeb(web, err) })
			}
		}()
	})
}

// plazoApertura es cuánto se espera a que un fichero llegue y se convierta antes de
// rendirse y mandarlo a la web. Veinticinco megas por una conexión mala caben; más que
// esto, quien pulsó ya ha pensado que no funciona.
const plazoApertura = 2 * time.Minute

// abrirEnWeb es el respaldo de una apertura: la misma página, en el navegador.
func (s *Suite) abrirEnWeb(web string, motivo error) {
	if motivo != nil {
		slog.Info("sesion: el fichero no se ha podido abrir aquí; sigue en la web", "motivo", motivo)
	}
	if err := abrir(s.app, web); err != nil {
		slog.Warn("sesion: el enlace entrante no se ha podido abrir ni en la web", "error", err)
	}
}

// Importar trae de Drive el fichero de una apertura y lo convierte al modelo de la
// suite, con la sesión de esta app. Es lo que Docus, Calcus y Diapos necesitan para
// enseñarlo; está aquí para que no lo escriban tres veces.
//
// Un fichero de la máquina (`ap.Local`) se lee de disco y va al MISMO conversor: el
// servicio no guarda nada, así que abrirlo no deja ninguna copia en la organización.
func (s *Suite) Importar(ctx context.Context, ap api.Apertura) (api.Importado, error) {
	return s.importar(ctx, ap, false)
}

// ImportarGuardando es Importar para quien va a CREAR el documento con lo convertido: trae
// también los comentarios del fichero, que hay que guardar con `api.Docs.ImportComments` antes
// de sembrar (ver `api.Docs.ImportarConComentarios`).
func (s *Suite) ImportarGuardando(ctx context.Context, ap api.Apertura) (api.Importado, error) {
	return s.importar(ctx, ap, true)
}

func (s *Suite) importar(ctx context.Context, ap api.Apertura, comentarios bool) (api.Importado, error) {
	docs := api.NewDocs(s.URL("docs"), s.Sesion, nil)
	if ap.Local != "" {
		nombre, datos, err := leerLocal(ap.Local)
		if err != nil {
			return api.Importado{}, err
		}
		if comentarios {
			return docs.ImportarConComentarios(ctx, nombre, datos)
		}
		return docs.Importar(ctx, nombre, datos)
	}
	drive := api.NewDrive(s.URL("drive"), s.Sesion, nil)
	if comentarios {
		return api.ImportarDeDriveConComentarios(ctx, drive, docs, ap.Ref.ID)
	}
	return api.ImportarDeDrive(ctx, drive, docs, ap.Ref.ID)
}

// finArranque cierra el reparto de lo que llegó antes de Arrancar —cada `main` apunta a
// sus receptores antes— y dice si algo de eso no lo iba a recoger nadie: un enlace a un
// destino que esta app no tiene.
//
// En un conjunto, además, lo que llegó para una sección se le lleva ahora: `alLlegar`
// de cada producto, en el orden en que llegó (secciones.go).
func (s *Suite) finArranque() bool {
	s.mu.Lock()
	s.arrancada = true
	llegados := s.principal.cola
	s.principal.cola = nil
	nadie := len(s.principal.alAbrirURL) == 0
	llegadas := s.conjunto.llegadas
	s.conjunto.llegadas = nil
	s.mu.Unlock()
	s.llevarLlegadas(llegadas)
	if !nadie {
		return false // ya lo recibieron, y cada uno decidió si era suyo
	}
	for _, u := range llegados {
		if !esRaiz(u) {
			return true
		}
	}
	return false
}

func (s *Suite) fueIlegibleAlAbrir() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ilegibleAlAbrir
}

func (s *Suite) recibirURL(u *url.URL) { s.recibirURLPara(u, false) }

// recibirURLPara es recibirURL. Con `aqui`, lo que llega es de ESTA suite (lo soltado
// sobre su ventana: AceptarFicheros) y no se reparte por producto.
func (s *Suite) recibirURLPara(u *url.URL, aqui bool) {
	u = comoFichero(u)
	// Mientras no haya escena o se pida Face ID al conectarla, nada llega a nadie (fondo.go).
	s.mu.Lock()
	if s.verificando || s.sinEscena || s.bloqueoPendiente {
		s.urlsRetenidas = append(s.urlsRetenidas, u)
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	// Ni la vuelta del login ni el clic de un aviso (Windows lo devuelve por enlace) son
	// de ninguna pantalla. En iOS la vuelta llega antes de sceneDidBecomeActive:, así que
	// cerramos conexiones ociosas y reanudamos primer plano antes de despertar el canje.
	if !aqui {
		s.volverAlRecibirURL()
	}
	if s.recibirMatrix(u) || s.recibirConsentimiento(u) || s.oidc.Vuelta(u) || escritorio.Pulsado(u) {
		return
	}
	// «Abrir en la aplicación» de la web trae la PÁGINA entera (`open?url=`): se le da a
	// los receptores como la misma página vista por el esquema, que es lo que ya leen.
	if nativo, ok := api.DesdeLaWeb(s.apex, u); ok {
		u = nativo
	}
	if s.esBusquedaAntigua(u) {
		return
	}
	destino := s.producto
	if !aqui {
		s.mu.Lock()
		destino = s.destinoLocked(u)
		s.mu.Unlock()
	}
	s.entregar(destino, u)
	// En escritorio (p. ej. macOS vía `kAEGetURL` / `kAEOpenDocuments`, que no pasan por
	// el enchufe Unix), un enlace recibido mientras la app vive oculta en la bandeja tiene
	// que volver a mostrar su ventana.
	if !aqui && s.app != nil && s.app.Driver() != nil && !s.app.Driver().Device().IsMobile() {
		fyne.Do(func() { aparecer(s.app) })
	}
}

// avisar llama a los apuntados en el hilo de la interfaz. Se llama SIN el cerrojo.
func (s *Suite) avisar() { s.avisarA(true) }

// avisarApps avisa solo a los AlCambiar de las apps: los que esperaban a la escena.
func (s *Suite) avisarApps() { s.avisarA(false) }

// avisarA avisa con el estado de ahora. Sin escena, los de las apps quedan retenidos
// hasta conectarEscena (fondo.go).
func (s *Suite) avisarA(suite bool) {
	s.mu.Lock()
	e := s.estado()
	var quienes []func(Estado)
	if suite {
		quienes = append(quienes, s.alCambiarSiempre...)
	}
	if s.sinEscena {
		s.cambioRetenido = true
	} else {
		quienes = append(quienes, s.alCambiar...)
	}
	s.mu.Unlock()
	fyne.Do(func() {
		for _, f := range quienes {
			f(e)
		}
	})
}

// ErrYaEntrando es lo que devuelve Entrar cuando ya había uno esperando al navegador:
// el navegador se ha vuelto a abrir con la misma autorización, y es el primero el que
// recibe la vuelta.
var ErrYaEntrando = errors.New("sesion: ya hay un inicio de sesión abierto en el navegador")

// Entrar abre Sytue ID en el navegador del sistema y BLOQUEA hasta que se vuelve. Se
// llama desde una goroutine, nunca desde Layout. Si ya hay uno esperando, vuelve a
// abrir el navegador donde estaba y devuelve ErrYaEntrando.
//
// El navegador del SISTEMA y no una vista dentro de la app (RFC 8252 §8.1): así la
// contraseña se escribe en una ventana cuyo dominio y cuyo candado se ven, y si ya hay
// sesión con Sytue ID —porque otra app entró hace un rato— se reutiliza sin volver a
// pedirla.
func (s *Suite) Entrar(ctx context.Context) error { return s.entrar(ctx, nil) }

// EntrarParaDesbloquear vuelve a Sytue ID a por la clave de desbloqueo del cifrado
// que le falta a este dispositivo (ADR 0084). Nunca se pide nada dentro de la app.
//
// Sin teclear si se puede: si el navegador ya tiene la clave (la persona entró ahí
// antes), Sytue ID la entrega sin preguntar, como a una app web. Si no la tiene, el
// propio relevo pide la contraseña en el MISMO viaje (relay.js, `login`). Antes iba
// siempre con `prompt=login` y había que volver a teclear la contraseña en cada
// app aunque Sytue ID ya tuviera la clave: con iniciar sesión no bastaba.
//
// `legado` son los parámetros públicos de los envoltorios de la ADR 0082 que la
// página de inicio de sesión debe abrir también; esos sí piden la contraseña.
func (s *Suite) EntrarParaDesbloquear(ctx context.Context, legado string) error {
	peticion := auth.PeticionLogin{Legado: legado}
	if legado != "" {
		peticion.Prompt = "login"
	}
	return s.entrarCon(ctx, nil, peticion)
}

// EntrarParaAnadirPasskey es la salida del candado de una cuenta que entra por el SSO
// de su organización y no tiene clave de desbloqueo (D4): abre en el navegador el alta
// de una passkey de Sytue ID con la autorización de esta app como vuelta
// (auth.PeticionLogin.AnadirPasskey) y BLOQUEA hasta que se vuelve. La passkey crea la
// clave en el navegador y el relevo la entrega a la app, como en EntrarParaDesbloquear:
// vuelve desbloqueada, sin más pasos. Con EntrarParaDesbloquear volvía sin clave,
// porque una cuenta así no tiene contraseña de Sytue que la cree.
//
// Espera lo que espera el alta (auth.EsperaDe): entrar, crear la passkey y guardar sus
// códigos de recuperación pasa de los tres minutos del inicio de sesión. La puerta de
// la bóveda deja cancelar la espera (cifrado.PuertaBoveda.CancelarEspera).
//
// Lleva la cuenta de la sesión (PeticionLogin.Cuenta): el navegador del sistema puede
// tener abierta otra, y entonces Sytue ID no da de alta la passkey en esa, sino que
// ofrece entrar con esta.
func (s *Suite) EntrarParaAnadirPasskey(ctx context.Context) error {
	return s.entrarCon(ctx, nil, auth.PeticionLogin{AnadirPasskey: true, Cuenta: s.Sesion.SnapshotIdentity().Subject})
}

// Reidentificar vuelve a entrar en Sytue ID pidiendo identificarse otra vez
// (`prompt=login`, `max_age=0`), con segundo factor si la cuenta lo tiene. Lo pide
// un servicio ante una acción que no se deshace (401 RFC 9470); a la vuelta se
// repite la acción con el token nuevo.
func (s *Suite) Reidentificar(ctx context.Context) error {
	return s.entrarCon(ctx, nil, auth.PeticionLogin{Reautenticar: true})
}

func (s *Suite) entrar(ctx context.Context, transition *privateTransition) error {
	return s.entrarCon(ctx, transition, auth.PeticionLogin{})
}

// terminarEntrada se difiere antes de preparar la transición. Así los receptores
// de AlCambiar pueden registrar el trabajo de la bóveda desde el primer aviso:
// el cierre de la transición y la reserva del navegador ya han terminado.
func (s *Suite) terminarEntrada(confirmada bool) {
	s.mu.Lock()
	s.entrando, s.autorizando = false, ""
	s.mu.Unlock()
	if confirmada {
		s.avisar()
	}
}

func (s *Suite) entrarCon(ctx context.Context, transition *privateTransition, peticion auth.PeticionLogin) error {
	var (
		nuevos                     auth.Tokens
		err                        error
		committed, remoteConfirmed bool
	)
	if transition == nil {
		s.mu.Lock()
		if s.entrando {
			destino := s.autorizando
			s.mu.Unlock()
			if destino == "" {
				return ErrYaEntrando
			}
			if err := s.oidc.Open(destino); err != nil {
				return err
			}
			return ErrYaEntrando
		}
		s.entrando = true
		s.mu.Unlock()
		defer func() { s.terminarEntrada(committed) }()
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, auth.EsperaDe(peticion))
		defer cancel()
		transition, err = s.prepararTransicionPrivada(ctx, cancel, nil)
		if err != nil {
			return err
		}
		defer func() {
			if committed {
				transition.completada()
			} else {
				transition.fallo(remoteConfirmed)
			}
		}()
	}
	movil := s.app.Driver().Device().IsMobile()
	if movil || vueltaPorEsquema {
		esquema := s.app.Metadata().Custom["esquema"]
		if esquema == "" {
			return errors.New("sesion: FyneApp.toml no declara Development.esquema")
		}
		nuevos, err = s.oidc.LoginEsquemaCon(ctx, esquema+"://auth/callback", peticion)
	} else {
		nuevos, err = s.oidc.LoginCon(ctx, peticion)
	}
	if err == nil && !movil {
		aparecer(s.app)
	}
	if err != nil {
		// Se deja escrito AQUÍ y no en cada llamada: ocho de las trece apps la lanzan
		// en una goroutine y tiran el error (`go func() { _ = s.Entrar(ctx) }()`), así
		// que un canje rechazado por Sytue ID dejaba la app en «Cargando…» sin rastro.
		// Visto en una ventana real el 2026-09-27.
		slog.Warn("sesion: no se ha podido entrar", "error", err)
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.Sesion.AdoptarCon(ctx, nuevos); err != nil {
		// The IdP has already issued the new login, but it is not durable (or
		// only partially). Never confirm the transition, and fence any further
		// private transition or login in this process until the store is
		// re-read on restart.
		remoteConfirmed = true
		s.privateWorkMu.Lock()
		s.privateTransitionUnresolved = true
		s.privateWorkMu.Unlock()
		slog.Warn("sesion: el inicio de sesión no se ha podido guardar", "error", err)
		return err
	}
	committed = true
	// Adoptar, no sustituir: los clientes de `api` ya tienen este puntero.
	// Sólo un login completado desbloquea la renovación y las marcas de otras apps.
	s.reidentificando.Store(false)
	// Antes de avisar: lo que esperaba a una identificación nueva lo ve ya en el aviso.
	s.entradas.Add(1)
	s.prepararAvisos()
	guardados, marcas, errLectura := s.leerSesion(ctx)
	s.mu.Lock()
	s.aplicarMarcaPropia()
	if errLectura == nil {
		s.Sesion.Sincronizar(guardados)
		s.generacionSesion, s.epocaSesion = marcas.generacion, marcas.epoca
	}
	s.visto = ajustes.Leer()
	// La revisión corresponde a los tokens leídos, no a una marca posterior.
	s.visto.Sesion, s.visto.Epoca = s.generacionSesion, s.epocaSesion
	visto := s.visto.Ajustes
	s.mu.Unlock()
	s.repintar(visto) // la organización de quien entra trae su color y su forma
	return nil
}

// leerSesionCompartida obtiene la identidad guardada. El cerrojo se libera antes
// de tocar Suite/Session para mantener el orden de locks.
func (s *Suite) leerSesionCompartida(ctx context.Context, guards ...func() error) (auth.Tokens, error) {
	t, _, err := s.leerSesion(ctx, guards...)
	return t, err
}

// marcasSesion son la marca de sesión y la época de identidad leídas con los tokens.
type marcasSesion struct{ generacion, epoca string }

// leerSesion es leerSesionCompartida con la época. Si la sesión la escribió una
// compilación que no conoce la época (la época no está confirmada con la marca), la
// confirma o la rota aquí mismo, bajo el mismo cerrojo y con la identidad de los
// tokens leídos (ADR 0078, enmienda del 2026-11-06).
//
//nolint:contextcheck // El llavero usa callbacks sin contexto y un plazo propio para D-Bus.
func (s *Suite) leerSesion(ctx context.Context, guards ...func() error) (auth.Tokens, marcasSesion, error) {
	return leerSesionGuardada(ctx, s.cargarSesion, s.almacen, !s.sinSesionPropia(), guards...)
}

// leerSesionGuardada es leerSesion sin Suite: lee con `cargar` bajo el cerrojo de la
// sesión y, con `confirmar`, confirma o rota la época como ella. La usa también el
// refresco sin ventana de Android (fondo_sinventana.go).
//
//nolint:contextcheck // El llavero usa callbacks sin contexto y un plazo propio para D-Bus.
func leerSesionGuardada(
	ctx context.Context, cargar func() (auth.Tokens, error), almacen *auth.AlmacenSesion, confirmar bool, guards ...func() error,
) (auth.Tokens, marcasSesion, error) {
	soltar, err := ajustes.CerrojoSesion(ctx)
	if err != nil {
		return auth.Tokens{}, marcasSesion{}, err
	}
	defer soltar()
	for _, guard := range guards {
		if err := guard(); err != nil {
			return auth.Tokens{}, marcasSesion{}, err
		}
	}
	guardados, err := cargar()
	if err != nil {
		return auth.Tokens{}, marcasSesion{}, err
	}
	e := ajustes.Leer()
	if e.EpocaConfirmada != e.Sesion && confirmar {
		identidad := auth.IdentidadWidgets(guardados)
		if almacen != nil {
			identidad = almacen.IdentidadWidgets(guardados)
		}
		if err := ajustes.MarcarIdentidad(identidad); err != nil {
			slog.Warn("sesion: no se ha podido confirmar la época de los widgets", "error", err)
		}
		e = ajustes.Leer()
	}
	return guardados, marcasSesion{generacion: e.Sesion, epoca: e.Epoca}, nil
}

// migrarYLeerSesion migra (si hace falta) y lee la sesión en una sola toma del
// almacén seguro, confirmando la época de los widgets como leerSesion.
//
//nolint:contextcheck // El llavero usa callbacks sin contexto y un plazo propio para D-Bus.
func (s *Suite) migrarYLeerSesion(ctx context.Context, permitirSinEmisor bool) (auth.Tokens, marcasSesion, error) {
	if s.almacen == nil {
		return s.leerSesion(ctx)
	}
	// La misma toma del cerrojo debe cubrir los tokens y su marca. Si otra
	// app cambia de cuenta entre ambos, el vigilante cree haber visto ya la
	// nueva generación y la ventana se queda con los tokens anteriores.
	retenida := s.sinSesionPropia()
	cargar := func() (auth.Tokens, error) {
		tokens, err := s.almacen.MigrarYCargarBajoCerrojo(permitirSinEmisor, cargarAlmacen)
		if retenida {
			// Antes de pasar el bloqueo de la escena, migrar la entrada legada
			// sin adoptar la cuenta ni confirmar la época en su nombre.
			return auth.Tokens{}, err
		}
		return tokens, err
	}
	guardados, marcas, err := leerSesionGuardada(ctx, cargar, s.almacen, !retenida)
	if err != nil {
		slog.Warn("sesion: no se pudo migrar la sesión guardada", "error", err)
		return s.leerSesion(ctx)
	}
	return guardados, marcas, nil
}

// guardarSesion guarda los tokens en el almacén seguro y apunta en memoria la marca
// recién escrita para que vigilarAjustes no vuelva a cargar y sincronizar nuestra
// propia renovación (lo que invalidaba en vuelo la intención de PuertaBoveda).
func (s *Suite) guardarSesion(t auth.Tokens) error {
	if s.almacen == nil {
		return nil
	}
	if err := s.almacen.Guardar(t); err != nil {
		return err
	}
	// auth.Session aún tiene su mutex y el cerrojo del llavero. Estado toma
	// primero Suite.mu y luego Session.mu. Esperar aquí a Suite.mu atascaría
	// ambos hilos al renovar durante el arranque o al volver del navegador.
	e := ajustes.Leer()
	s.marcaPropia.Store(&marcasSesion{generacion: e.Sesion, epoca: e.Epoca})
	return nil
}

// Con Suite.mu tomado. La marca y la época siempre se publican juntas.
func (s *Suite) aplicarMarcaPropia() {
	if m := s.marcaPropia.Swap(nil); m != nil {
		s.generacionSesion, s.epocaSesion = m.generacion, m.epoca
		s.visto.Sesion, s.visto.Epoca = m.generacion, m.epoca
	}
}

func (s *Suite) cargarSesion() (auth.Tokens, error) {
	if s.sinSesionPropia() {
		return auth.Tokens{}, nil
	}
	if s.almacen != nil {
		return cargarAlmacen(s.almacen)
	}
	return auth.Load()
}

// cargarAlmacen es AlmacenSesion.Cargar. Las pruebas lo hacen fallar como falla el
// llavero de iOS con el teléfono bloqueado: en Linux, sin bus de sesión, auth cae al
// fichero cifrado y nunca da ese error.
var cargarAlmacen = (*auth.AlmacenSesion).Cargar

// Salir cierra la sesión en LAS TRECE apps: borra la entrada compartida del llavero y
// deja la marca que hace que las otras doce lo vean en menos de dos segundos.
//
// Y cierra de verdad, no solo aquí: el refresh token se revoca en Sytue ID —borrado de
// este equipo seguía valiendo para quien tuviera una copia— y la caché de respuestas de
// trabajar sin conexión se vacía, que es lo que hace la web al salir.
func (s *Suite) Salir() {
	if err := s.SalirConError(); err != nil {
		slog.Warn("sesion: no se ha podido completar el cierre compartido", "error", err)
	}
}

// SalirConError permite avisar y reintentar si el dispositivo no dejó retirar
// la sesión compartida. El estado local nunca readopta los tokens no borrados.
func (s *Suite) salirClasico(ctx context.Context) error { return s.salirClasicoConGuardia(ctx, nil) }

func (s *Suite) salirClasicoConGuardia(ctx context.Context, guard func() error) error {
	return s.salirClasicoConLimpieza(ctx, guard, nil)
}

// apagarDespertaresAlSalir es lo que las dos salidas (la clásica y la protegida de
// trabajo_privado.go) hacen con el despertar de los widgets, con la sesión que aún vale
// y antes de revocarla. Primero los aparatos de iOS de las quince apps de aquí, que el
// Hub despertaba para su widget (despertar.go); después el interruptor, que es el
// consentimiento de quien lo encendió y no del aparato: quien entre después lo encuentra
// apagado, y nadie lo registra sin que lo pida.
func (s *Suite) apagarDespertaresAlSalir() {
	s.olvidarDespertares(context.Background(), false) //nolint:contextcheck // se avisa a los aparatos aunque se cancele la salida: no puede quedar uno despertando a una cuenta cerrada.
	if a := ajustes.Leer(); a.DespertarWidgets || a.DespertarDe != "" {
		// Sin contexto a propósito: apagarlo no puede abandonarse a medias porque se
		// cancele la salida; quien entre después lo encontraría encendido.
		if err := ajustes.Cambiar(func(a *ajustes.Ajustes) { a.DespertarWidgets, a.DespertarDe = false, "" }); err != nil {
			slog.Warn("sesion: no se ha podido apagar el despertar de los widgets", "error", err)
		}
	}
}

// salirClasicoConLimpieza es salirClasicoConGuardia con `limpiar`, si está, dentro de la
// limpieza del cierre y antes de vaciar el almacén: lo que la salida sin testigo borra
// de los diarios privados (salidaLegada) solo se borra si la sesión se cierra.
func (s *Suite) salirClasicoConLimpieza(ctx context.Context, guard func() error, limpiar func(context.Context) error) error {
	// The legacy cleanup removes secrets without the private-work shutdown
	// protocol. Never run it while a private presenter is registered.
	s.privateWorkMu.Lock()
	if s.privateTransitionBusyLocked() || len(s.privateTransitions) != 0 || len(s.privateWork) != 0 {
		s.privateWorkMu.Unlock()
		return ErrTransicionPrivada
	}
	s.privateTransitionActive = true
	s.privateWorkMu.Unlock()
	defer func() {
		s.privateWorkMu.Lock()
		s.privateTransitionActive = false
		s.privateWorkMu.Unlock()
	}()
	// De quién son los dispositivos de Matrix que se cierran abajo: se lee antes de que
	// el logout vacíe la sesión en memoria.
	sujeto := s.Sesion.SnapshotIdentity().Subject
	if guard != nil {
		if err := guard(); err != nil {
			return err
		}
		ctx = s.Sesion.WithAuthorizationIntent(ctx)
		if err := guard(); err != nil {
			return err
		}
	}
	s.apagarDespertaresAlSalir() //nolint:contextcheck // sin el contexto de la salida a propósito: ni el aviso a los aparatos ni el interruptor pueden quedar a medias si se cancela.
	// La contraseña del proveedor de archivos de Drive, que sigue valiendo sin sesión. La
	// primera: su token puede necesitar el refresh que se revoca justo debajo.
	s.revocarArchivos(ctx)
	// Lo guardado y no lo que haya en memoria: es el token que vale para las trece, y
	// otra app puede haberlo rotado. Se lee ANTES de olvidarlo.
	guards := []func() error{}
	if guard != nil {
		guards = append(guards, guard)
	}
	if guardados, err := s.leerSesionCompartida(ctx, guards...); err == nil && guardados.Refresh != "" && s.oidc != nil {
		// Aparte y con plazo: sin red se sale igual, y el token caduca solo.
		go func() {
			ctx, parar := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
			defer parar()
			if err := s.oidc.Revocar(ctx, guardados.Refresh); err != nil {
				slog.Warn("sesion: el token no se ha podido revocar en Sytue ID; caducará solo", "error", err)
			}
		}()
	}
	s.retirarDriveDelSistema(ctx)
	// Las tareas de almacenamiento se paran ANTES del logout y se reabren al
	// volver: una subida en curso no puede recrear diarios con las claves ya
	// olvidadas (composición con sytue-native, IniciarTareaAlmacenamiento).
	reabrirAlmacen := s.detenerTareasAlmacenamiento()
	defer reabrirAlmacen()
	errCierre := s.Sesion.LogoutConGuardia(ctx, guard, func() error {
		if limpiar != nil {
			if err := limpiar(ctx); err != nil {
				return err
			}
		}
		if err := s.vaciarAlmacenCon(ctx); err != nil {
			return err
		}
		// Olvidar del llavero la sesión de un dispositivo de Matrix sin cerrarlo dejaba
		// uno vivo en el homeserver por cada entrada (Mail, Hub, ERP…; solo Rooms lo
		// cerraba): con su token, antes de olvidarlo, y sin esperar a un homeserver caído.
		cerrarDispositivosMatrix(ctx, sujeto)
		return errors.Join(auth.OlvidarSecretos("notes-"), auth.OlvidarSecretos("rooms-matrix-"))
	})
	if errCierre != nil {
		if guard != nil {
			return errCierre
		}
		s.reidentificando.Store(true)
	}
	s.aplicarSesionCerrada(ctx)
	return errCierre
}

// retirarDriveDelSistema quita Drive del gestor de ficheros y de «Archivos» y revoca su
// contraseña de aplicación (documentos.Retirar). Revocarla pide el token, que se coge
// AQUÍ, antes de olvidar la sesión; la revocación sigue aparte, con plazo.
func (s *Suite) retirarDriveDelSistema(parent context.Context) {
	if !documentos.Guardada() {
		return
	}
	cuentaSesion := ""
	if s.almacen != nil {
		cuentaSesion = s.almacen.Identificador()
	}
	identidad := identidadDocumentos(s.Sesion.SnapshotIdentity(), cuentaSesion)
	ctx, parar := context.WithTimeout(parent, 2*time.Second)
	tok, err := s.Sesion.AccessToken(ctx)
	parar()
	if err != nil {
		tok = "" // sin token se desmonta y se borra igual; la revocación queda pendiente
	}
	cuenta := api.NewAccount(s.URL("id"), tokenFijo(tok), nil)
	go func() {
		ctx, parar := context.WithTimeout(context.WithoutCancel(parent), 10*time.Second)
		defer parar()
		if err := documentos.RetirarIdentidad(ctx, cuenta, identidad); err != nil {
			slog.Warn("sesion: la contraseña de Drive en el sistema no se ha podido revocar; se revocará al volver a entrar", "error", err)
		}
	}()
}

// tokenFijo es un token ya pedido, para lo que sigue después de [Session.Logout].
type tokenFijo string

func (t tokenFijo) AccessToken(context.Context) (string, error) {
	if t == "" {
		return "", errors.New("sesion: sin token")
	}
	return string(t), nil
}

func (tokenFijo) Invalidate(string) {}

// Poner cambia las preferencias compartidas y las aplica. El tema se ve al momento aquí
// y en las otras doce apps abiertas; el idioma, al siguiente arranque.
func (s *Suite) Poner(cambio func(*ajustes.Ajustes)) error {
	if err := ajustes.Cambiar(cambio); err != nil {
		return err
	}
	s.aplicar(ajustes.Leer())
	return nil
}

// Arrancar lanza las dos goroutines de fondo y vuelve enseguida: la que mira si otra app
// ha cambiado algo, y la que mantiene viva la presencia. Mueren con ctx. La presencia,
// los avisos y el enchufe de URL esperan a que haya escena (CuandoHayaEscena): con la
// app lanzada por iOS solo para el widget, solo corren el widget y el vigilante.
func (s *Suite) Arrancar(ctx context.Context) {
	// Desde aquí, un refresco sin ventana en este proceso (Android) se lo deja a esta
	// suite, que ya sigue al servidor (fondo_sinventana.go).
	suiteViva.Store(s)
	s.iniciarWidgets(ctx)
	s.iniciarRefrescoEnFondo()
	s.iniciarDespertar() //nolint:contextcheck // vive lo que el proceso, no lo que el arranque; cada petición lleva su plazo
	s.iniciarDriveSistemaNoApple(ctx)
	s.mu.Lock()
	desde := s.visto
	s.mu.Unlock()
	if s.finArranque() {
		s.NoEncontrado()
	}
	if s.app.Driver().Device().IsMobile() {
		registrarAtras()
	}
	s.arranque.Go(func() { s.vigilarAjustes(ctx, cadaVistazo, desde) })
	// Lanzada solo para el widget (iOS, sin escena), la app no está «En línea», no pide
	// permisos ni escucha enlaces: todo eso espera a que haya interfaz (fondo.go).
	s.CuandoHayaEscena(func() {
		s.arranque.Go(func() { s.latir(ctx) })
		s.seguirSuspension()
		if s.Sesion.Subject() != "" {
			s.prepararAvisos()
		}
		// El enchufe se abre AQUÍ y no en Abrir: para entonces cada app ya ha registrado
		// sus receptores, así que lo que llegue tiene a quién ir.
		if id := s.app.Metadata().ID; id != "" && !s.app.Driver().Device().IsMobile() {
			s.arranque.Go(func() {
				escuchar(ctx, id, func(u *url.URL) {
					fyne.Do(func() {
						s.recibirURL(u)
						aparecer(s.app)
					})
				})
			})
		}
	})
}

// vigilarAjustes vigila los ajustes compartidos y, en iOS (PausaEnFondo), deja de
// sondear mientras la app está en segundo plano o el teléfono bloqueado: evita abrir
// ficheros protegidos (EPERM) y tomar el cerrojo del App Group justo al suspenderse
// (0xdead10cc). Al volver al primer plano comprueba enseguida.
func (s *Suite) vigilarAjustes(ctx context.Context, cada time.Duration, _ ajustes.Estado) {
	if !s.PausaEnFondo() {
		reloj := time.NewTicker(cada)
		defer reloj.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-reloj.C:
				if ahora, ok := ajustes.LeerSiLegible(); ok && s.vistoDistinto(ahora) {
					s.aplicar(ahora) //nolint:contextcheck // el del vigilante: el llavero lleva su propio plazo
				}
			}
		}
	}
	vuelta := s.senalVueltaVigilar()
	comprobar := func() { //nolint:contextcheck // el del vigilante: el llavero lleva su propio plazo
		if s.enFondo.Load() || !s.conductor().ProtectedDataAvailable() {
			return
		}
		if ahora, ok := ajustes.LeerSiLegible(); ok && s.vistoDistinto(ahora) {
			s.aplicar(ahora)
		}
	}
	for {
		if s.enFondo.Load() {
			select {
			case <-ctx.Done():
				return
			case <-vuelta:
				comprobar()
			}
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-vuelta:
			comprobar()
		case <-time.After(cada):
			comprobar()
		}
	}
}

// esperarArranque es SOLO para pruebas: espera, como mucho hasta ctx, a que acaben las
// goroutines de Arrancar, que acaban cuando se cancela el ctx con que se arrancó.
func (s *Suite) esperarArranque(ctx context.Context) {
	hecho := make(chan struct{})
	go func() {
		s.arranque.Wait()
		close(hecho)
	}()
	select {
	case <-hecho:
	case <-ctx.Done():
	}
}

// prepararAvisos pide en Android el permiso de avisos en cuanto hay alguien dentro, que
// es cuando empieza a haber de qué avisar: sin él, Android 13+ se calla todos los avisos
// de la app sin dar ningún error. Antes de entrar no se pregunta: nadie sabría por qué.
func (s *Suite) prepararAvisos() {
	if !s.app.Driver().Device().IsMobile() {
		return
	}
	go func() {
		if err := escritorio.PrepararAvisos(s.app.Metadata().Name); err != nil {
			slog.Info("sesion: los avisos del sistema no se han podido preparar", "error", err)
		}
	}()
}

// aplicar es lo que hay que hacer cuando lo compartido cambia, venga de esta app o de
// otra. Corre en la goroutine del vigilante, y también en la del refresco de fondo y en
// Poner: de uno en uno (aplicando), y la sesión se vuelve a leer del almacén dentro,
// así que la que se adopta es la de ahora y no la de quien leyó `e` antes.
func (s *Suite) aplicar(e ajustes.Estado) {
	s.aplicando.Lock()
	defer s.aplicando.Unlock()
	s.aplicarYa(e)
}

// trasLeerAlAplicar no hace nada: las pruebas paran aquí a aplicar, entre leer la sesión y
// adoptarla (TestElVigilanteNoVaciaLaSesionTrasFaceID).
var trasLeerAlAplicar = func() {}

// aplicarYa es aplicar con `aplicando` ya tomado.
func (s *Suite) aplicarYa(e ajustes.Estado) {
	s.mu.Lock()
	s.aplicarMarcaPropia()
	// También cuando solo cambia la época: es otra app confirmando o rotando la
	// identidad de una sesión que escribió una compilación anterior.
	cambioSesion := e.Sesion != s.visto.Sesion || e.Epoca != s.visto.Epoca
	pendiente := s.bloqueoPendiente
	s.mu.Unlock()
	// Sin haber pasado el bloqueo (iOS, lanzada sin escena): si ahora se lee puesto, la
	// sesión no se adopta y la que hubiera se suelta; si ahora se lee quitado, se adopta.
	if pendiente && s.retenerSiBloqueada(e) {
		cambioSesion = true
	}
	var guardados auth.Tokens
	var marcas marcasSesion
	var err error
	if cambioSesion {
		guardados, marcas, err = s.leerSesion(context.Background())
		trasLeerAlAplicar()
	}
	s.mu.Lock()
	anterior := s.generacionSesion
	vistoAnterior := s.visto
	s.visto = e
	if cambioSesion && err == nil {
		s.Sesion.Sincronizar(guardados)
		s.generacionSesion, s.epocaSesion = marcas.generacion, marcas.epoca
		s.visto.Sesion, s.visto.Epoca = marcas.generacion, marcas.epoca
	}
	if cambioSesion && errors.Is(err, auth.ErrSesionNoDisponible) {
		s.Sesion.Sincronizar(auth.Tokens{})
		s.generacionSesion, s.epocaSesion = "", ""
		s.visto.Sesion, s.visto.Epoca = "", ""
	}
	falloPasajero := cambioSesion && err != nil && !errors.Is(err, auth.ErrSesionNoDisponible)
	if falloPasajero {
		// Un fallo pasajero del llavero (p. ej. dispositivo bloqueado) no puede dar por
		// aplicado un cambio de sesión de otra app: se conservan las marcas anteriores para
		// reintentar en el siguiente vistazo.
		s.visto.Sesion, s.visto.Epoca = vistoAnterior.Sesion, vistoAnterior.Epoca
	}
	cambioGeneracion := cambioSesion && s.generacionSesion != anterior
	s.mu.Unlock()
	if cambioGeneracion {
		s.cancelarTareasAlmacenamiento()
	}
	if err != nil {
		slog.Warn("sesion: el almacén seguro no se deja leer", "error", err)
	}

	s.repintar(e.Ajustes)
	if !falloPasajero || e.Ajustes != vistoAnterior.Ajustes {
		s.avisar()
	}
}

// color es el color EN VIGOR: el que eligió la persona y, si no ha elegido, el de su
// organización, que llega con la sesión (reclamo `org_color` del ID token). Sin ambos, el
// de cada app. Es la misma cuenta que hace la web con su cookie de organización.
func (s *Suite) color(a ajustes.Ajustes) string {
	if s.Sesion == nil {
		return cmp.Or(a.Color, tokens.ColorDeCadaApp)
	}
	return cmp.Or(a.Color, s.Sesion.ColorDeOrg(), tokens.ColorDeCadaApp)
}

// elegirApariencia pone el tema y el color en vigor —y el «más contraste» que pida el
// sistema, como hace el navegador con `prefers-contrast`— y dice si ha cambiado algo.
func (s *Suite) elegirApariencia(a ajustes.Ajustes) bool {
	// Todos, siempre: con `||` un cambio de tema se saltaría los demás.
	cambiaTema, cambiaColor := tema.Elegir(a.Tema), tema.ElegirColor(s.color(a))
	cambiaContraste := tema.ElegirMasContraste(sistema.MasContraste())
	return cambiaTema || cambiaColor || cambiaContraste
}

// repintar aplica la apariencia y, si ha cambiado, refresca todos los lienzos.
// `SetTheme` no cambia la variante de Fyne —de eso ya se encarga `tema.De`—, pero sí es
// lo que hace que Fyne los refresque.
func (s *Suite) repintar(a ajustes.Ajustes) {
	if s.elegirApariencia(a) {
		fyne.Do(func() { s.app.Settings().SetTheme(tema.Sytue{}) })
	}
}

// latir mantiene viva la presencia y, de paso, se entera de si la han cambiado desde
// otra app, desde la web o desde el teléfono: son la misma vuelta al Hub.
//
// ponytail: si otra ventana la cambia, esta puede volver a latir el estado viejo una
// vez antes de enterarse —hasta un latido de desfase, ~22 s—. Se arregla de verdad
// cuando el Hub empuje la presencia por su SSE (hoy solo manda `ready` y
// `notification`); mientras tanto, un sondeo más corto solo gastaría más peticiones.
func (s *Suite) latir(ctx context.Context) {
	vuelta := s.senalVuelta()
	for {
		// En segundo plano en iOS no se late: la app suspendida vuelve a correr cuando el
		// sistema la despierta para su widget, y el latido vencido publicaría «En línea»
		// sin que nadie la mire (ADR 0078, enmienda del refresco). Se espera a volver.
		if s.latidoEnPausa() {
			select {
			case <-ctx.Done():
				return
			case <-vuelta:
			}
			continue
		}
		if s.Sesion.Subject() != "" {
			s.latido(ctx)
		}
		s.mu.Lock()
		cada, caduca := s.haciaDonde, s.caduca
		s.mu.Unlock()
		if cada <= 0 {
			cada = 20 * time.Second // hasta que el Hub diga el suyo
		}
		if !caduca.IsZero() { // el mensaje de estado se quita a su hora y no un latido después
			cada = min(cada, max(time.Until(caduca), time.Second))
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(cada):
		case <-vuelta: // de vuelta al primer plano, se late ya
		}
	}
}

// latido es una vuelta al Hub: se entera de la presencia que tiene y la vuelve a poner,
// con el mensaje que diga decidirEstado (mensaje_estado.go).
func (s *Suite) latido(ctx context.Context) {
	s.turnoEstado.Lock()
	defer s.turnoEstado.Unlock()
	persona, propio := s.PorPersona().Persona(), s.estadoPropio(time.Now())
	s.mu.Lock()
	estado := s.presencia
	var previo *mensajeAnunciado
	if s.anunciadoDe == persona {
		previo = &mensajeAnunciado{Texto: s.mensaje, Adoptado: s.adoptado}
	}
	s.mu.Unlock()
	// «Desconectada» es también lo que dice el Hub de quien no ha latido en un rato: solo
	// se adopta si alguien de este equipo lo eligió (ajustes.Invisible). Si no, abrir una
	// ventana es estar en línea y se publica eso.
	var vivo *mensajeVivo
	if quien, err := s.Hub.Presencias(ctx); err == nil && len(quien) == 1 {
		vivo = &mensajeVivo{Viva: quien[0].Estado != api.Desconectado, Mensaje: quien[0].Mensaje}
		if vivo.Viva || ajustes.Leer().Invisible {
			estado = quien[0].Estado
		}
	}
	if estado == "" {
		estado = api.EnLinea // abrir una ventana es estar en línea
	}
	if s.PorPersona().Persona() != persona {
		return // salió, o entró otra persona, mientras se preguntaba
	}
	m, olvidar := decidirEstado(vivo, propio, previo)
	var caduca time.Time
	if olvidar {
		s.guardarEstado("", caduca)
	} else if !m.Adoptado {
		caduca = propio.hasta()
	}
	s.mu.Lock()
	cambia := estado != s.presencia || m.Texto != s.mensaje || !caduca.Equal(s.caduca)
	s.presencia, s.mensaje, s.adoptado, s.caduca = estado, m.Texto, m.Adoptado, caduca
	s.anunciadoDe = persona
	s.mu.Unlock()
	if cambia {
		s.avisar()
	}
	if s.latidoEnPausa() {
		return // pasó al fondo mientras se preguntaba: no se publica
	}
	if nueva, err := s.Hub.PonerPresencia(ctx, estado, m.Texto, zonaPropia()); err == nil {
		s.mu.Lock()
		s.haciaDonde = nueva
		s.mu.Unlock()
	} else if !errors.Is(err, context.Canceled) {
		slog.Debug("sesion: no se ha podido latir la presencia", "error", err)
	}
}

// abrir lleva una URL al navegador del sistema. Solo http(s): lo que llega aquí sale del
// discovery del IdP, pero al sistema no se le pasa lo que no se ha mirado.
func abrir(a fyne.App, destino string) error {
	// La puerta es la de todas las apps (`api.AbrirFuera`); `fyne.App.OpenURL` es lo
	// mismo en los cinco destinos —`open`, `xdg-open`, `rundll32`, un Intent,
	// `UIApplication`— y ahorra el fichero por plataforma que tenía la versión de Gio.
	if err := api.AbrirFuera(a, destino); err != nil {
		return errors.New("sesion: no es una URL que abrir: " + destino)
	}
	return nil
}

// sinGraficos cierra la app con un aviso del sistema si el equipo no sabe pintar su
// ventana (`escritorio.Graficos`): sin esto se quedaba viva, invisible, con su icono en
// la bandeja y sin decir nada.
func sinGraficos(a fyne.App, e ajustes.Estado) {
	if a.Driver().Device().IsMobile() {
		return
	}
	err := escritorio.Graficos()
	if err == nil {
		return
	}
	// Sin OpenGL 2.1 del sistema, el Mesa que trae el instalador de Windows: la app se
	// abre otra vez con él y esta, que ya cargó el del sistema, se va.
	if escritorio.RelanzarConReserva() {
		slog.Info("sesion: sin OpenGL 2.1 del sistema; se abre con el de reserva", "error", err)
		os.Exit(0) //nolint:revive // deep-exit: la app sigue en el proceso relanzado
	}
	slog.Error("sesion: no se puede abrir la ventana", "error", err)
	detalle := err.Error()
	if sg, ok := errors.AsType[*escritorio.SinGraficos](err); ok {
		detalle = sg.Detalle
	}
	texto := detalle
	if t, e2 := i18n.New(i18n.Negotiate(sistema.Idioma(), e.Idioma), i18n.Common()); e2 == nil {
		texto = t.T("shell.graphics.unsupported", i18n.Vars{"detalle": detalle})
	}
	titulo := a.Metadata().Name
	if titulo == "" {
		titulo = "Sytue"
	}
	escritorio.AvisarSinGraficos(titulo, texto)
	// Salir aquí y no en `main`: lo comparten las trece apps y, sin ventana, seguir
	// viva es quedarse invisible con el icono en la bandeja (medido en Windows).
	os.Exit(1) //nolint:revive // deep-exit: ver arriba
}

func (s *Suite) aplicarSesionCerrada(ctx context.Context) {
	guardados, marcas, errLectura := s.leerSesion(ctx)
	s.mu.Lock()
	s.aplicarMarcaPropia()
	if errLectura == nil {
		s.Sesion.Sincronizar(guardados)
		s.generacionSesion, s.epocaSesion = marcas.generacion, marcas.epoca
	}
	s.visto, s.presencia, s.mensaje = ajustes.Leer(), "", ""
	s.caduca, s.adoptado, s.anunciadoDe = time.Time{}, false, ""
	s.visto.Sesion, s.visto.Epoca = s.generacionSesion, s.epocaSesion
	visto := s.visto.Ajustes
	s.mu.Unlock()
	s.repintar(visto) // sin sesión no hay organización que diga color ni forma
	s.avisar()
	s.quitarRecordatoriosDeOtras()
}
