// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/gif"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Sala es Sytue Rooms CON DATOS: habla con el servicio y rellena la Pantalla. Es el
// `ChatApp.tsx` de la web sin su marcado —el marcado ya es la Pantalla— y cada flujo
// lleva al lado el efecto de allí del que sale.
//
// # En qué hilo corre cada cosa
//
// Todo el estado se toca en el hilo de la interfaz. Lo único que sale de él es la
// llamada al servicio, que corre en `Lanzar` y vuelve con `fyne.Do`, igual que el
// buzón de Mail. Una respuesta que llega tarde —el canal de antes, cuando ya se ha
// abierto otro— se tira por la VISTA: cada apertura sube el número, y lo que vuelve
// con un número viejo no pinta. Es el `live = false` de cada efecto de la web.

// Servicio es lo que Sytue Rooms le pide al servidor. Lo cumple *api.Rooms; los
// guardianes le pasan un doble en memoria.
type Servicio interface {
	Teams(ctx context.Context) ([]api.RoomsTeam, error)
	Channels(ctx context.Context, equipo string) ([]api.RoomsChannel, error)
	Unread(ctx context.Context, equipo string) ([]api.RoomsUnread, error)
	ExternalChannels(ctx context.Context) ([]api.RoomsChannel, []api.RoomsUnread, error)
	Categories(ctx context.Context) ([]api.RoomsCategory, error)
	Messages(ctx context.Context, canal string, antes time.Time, limite int) ([]api.RoomsMessage, error)
	Post(ctx context.Context, canal, texto string) (api.RoomsMessage, error)
	PostWith(ctx context.Context, canal, texto string, o api.RoomsSend) (api.RoomsMessage, error)
	ReplyWith(ctx context.Context, raiz, texto string, o api.RoomsSend) (api.RoomsMessage, error)
	Schedule(ctx context.Context, canal, texto string, fileIDs []string, cuando time.Time) (api.RoomsScheduled, error)
	Reschedule(ctx context.Context, id string, cuando time.Time) (api.RoomsScheduled, error)
	Ack(ctx context.Context, mensaje string) (int, error)
	Readers(ctx context.Context, mensaje string) ([]api.RoomsReader, int, error)
	VoteCard(ctx context.Context, mensaje, valor string, poner bool) ([]api.RoomsCardVote, error)
	UpdateChannel(ctx context.Context, canal string, cambio api.RoomsChannelPatch) (api.RoomsChannel, error)
	LeaveChannel(ctx context.Context, canal string) error
	AddTeamMember(ctx context.Context, equipo, persona, nombre string) error
	RemoveTeamMember(ctx context.Context, equipo, persona string) error
	Commands(ctx context.Context) ([]api.RoomsCommand, error)
	ExecuteCommand(ctx context.Context, canal, linea string) (api.RoomsCommandResult, error)
	NotifyPrefs(ctx context.Context) (api.RoomsNotifyPrefs, error)
	SetNotifyPause(ctx context.Context, hasta time.Time) (api.RoomsNotifyPrefs, error)
	PutNotifyPrefs(ctx context.Context, p api.RoomsNotifyPrefs) (api.RoomsNotifyPrefs, error)
	MarkRead(ctx context.Context, canal string) error
	React(ctx context.Context, mensaje, emoji string, poner bool) error
	SetFavorite(ctx context.Context, canal string, favorito bool) error
	SetNotifyLevel(ctx context.Context, canal, nivel string) error
	SetChannelCategory(ctx context.Context, canal, categoria string) error
	ArchiveChannel(ctx context.Context, canal string) error
	DeleteChannel(ctx context.Context, canal string) error
	HideDirect(ctx context.Context, canal string) error
	CreateCategory(ctx context.Context, nombre string) (api.RoomsCategory, error)
	UpdateCategory(ctx context.Context, id string, cambio api.RoomsCategoryPatch) error
	DeleteCategory(ctx context.Context, id string) error
	Drafts(ctx context.Context) ([]api.RoomsDraft, error)
	Scheduled(ctx context.Context) ([]api.RoomsScheduled, error)
	CancelScheduled(ctx context.Context, id string) error
	PutDraft(ctx context.Context, canal, raiz, texto string) error
	Edit(ctx context.Context, mensaje, texto string) (api.RoomsMessage, error)
	Delete(ctx context.Context, mensaje string) error
	Pin(ctx context.Context, mensaje string, poner bool) error
	Save(ctx context.Context, mensaje string, poner bool) error
	MarkUnread(ctx context.Context, mensaje string) error
	Pins(ctx context.Context, canal string) ([]api.RoomsMessage, error)
	Saved(ctx context.Context) ([]api.RoomsMessage, error)
	MyThreads(ctx context.Context, antes string) ([]api.RoomsThreadSummary, string, error)
	Search(ctx context.Context, q string, limite int) ([]api.RoomsMessage, error)
	CreateChannel(ctx context.Context, equipo, nombre, asunto string, privado bool) (api.RoomsChannel, error)
	Browse(ctx context.Context, equipo, q string) ([]api.RoomsChannel, error)
	ArchivedChannels(ctx context.Context, equipo string) ([]api.RoomsChannel, error)
	OpenDirect(ctx context.Context, equipo string, personas []string) (api.RoomsChannel, error)
	TeamMembers(ctx context.Context, equipo string) ([]api.RoomsMember, error)
	ResolvePerson(ctx context.Context, consulta string) (api.RoomsPerson, error)
	ChannelMembers(ctx context.Context, canal string) ([]api.RoomsMember, error)
	AddChannelMember(ctx context.Context, canal, persona, nombre string) (api.RoomsMember, error)
	RemoveChannelMember(ctx context.Context, canal, persona string) error
	SetChannelMemberRole(ctx context.Context, canal, persona, rol string) (api.RoomsMember, error)
	Join(ctx context.Context, canal string) (api.RoomsChannel, error)
	Around(ctx context.Context, canal, mensaje string, limite int) ([]api.RoomsMessage, string, error)
	Thread(ctx context.Context, raiz string) (api.RoomsThread, error)
	Follow(ctx context.Context, raiz string, seguir bool) error
	Listen(ctx context.Context, canales []string, alLlegar func(api.RoomsEvent)) error
	Typing(ctx context.Context, canal string) error
}

var _ Servicio = (*api.Rooms)(nil)

// Los números de la web.
const (
	// PorPagina es `PAGE_SIZE` de `ChatApp.tsx`.
	PorPagina = 50
	// VidaEscribiendo es lo que dura «X está escribiendo…» sin otra trama: 5 s.
	VidaEscribiendo = 5 * time.Second
	// ReconectarBase y ReconectarTope son el respaldo exponencial del tiempo real de
	// `connectRealtime` (1 s que se dobla hasta 30 s).
	ReconectarBase = time.Second
	ReconectarTope = 30 * time.Second
)

// Sala es el estado de Sytue Rooms con datos.
type Sala struct {
	P       *Pantalla
	S       Servicio
	Cifrado *Cifrado
	// AlCambiarDatos avisa al widget nativo de que el vivo ha traído un cambio que
	// puede verse en él (un mensaje, un canal): su Fuente vuelve a contar (ADR 0078,
	// enmienda del 2026-11-06). nil: nadie escucha.
	AlCambiarDatos func()
	cargaCanales   uint64
	// Yo es el `sub` de quien ha entrado: decide qué reacciones y qué mensajes son
	// suyos.
	Yo string
	// AdminOrg dice si quien mira administra la ORGANIZACIÓN (rol owner o admin del
	// token): le abre la cola de denuncias aunque no administre ningún equipo.
	AdminOrg bool
	// Account consent is shared with Hub/Drive; provider secrets stay in the gateway.
	CuentasApps             *api.Integraciones
	AutorizarApp            func(context.Context, string, string) (string, error)
	AutorizarAppNueva       func(context.Context, string) (string, error)
	AutorizarCanalesTeams   func(context.Context, string) (string, error)
	AutorizarConversaciones func(context.Context, string, string) (string, error)
	AutorizarReunion        func(context.Context, string, string) (string, error)
	GeneracionSesion        func() string
	comprobarWhatsApp       func(string)
	cerrarConexionApps      func()
	pararAvisosExternos     context.CancelFunc
	// Apex es el dominio de la suite, del que sale el enlace a un mensaje.
	Apex string
	// Org es la organización activa de la sesión, leída VIVA del token: encabeza el
	// enlace de un mensaje (ADR 0056), como `orgActual` en la web. Lo pone el `main`
	// con `s.Sesion.Organizacion`; nil es «no la sé», y el enlace sale sin org.
	Org func() string
	// AlPonerPresencia publica la presencia en el Hub (la sesión transversal) con el
	// mensaje que hubiera, y AlPonerEstado, con otro y cuándo se quita solo; corren fuera
	// del hilo de la interfaz.
	AlPonerPresencia func(ctx context.Context, e api.EstadoPresencia) error
	AlPonerEstado    func(ctx context.Context, e api.EstadoPresencia, texto string, caduca time.Time) error
	// Ahora es el reloj de la caducidad del estado; los guardianes lo congelan.
	Ahora func() time.Time
	// Copiar deja un texto en el portapapeles del sistema; los guardianes lo apuntan.
	Copiar func(string)
	// Abridor invoca a otra app de la suite por su esquema (Notepads, al guardar un
	// mensaje en ella); los guardianes lo apuntan.
	Abridor api.Abridor
	// IA es Sytue AI, para «Ponme al día»; sin ella, el resumen dice que el asistente
	// no está configurado, como la web sin `SYTUE_AI_URL`.
	IA Asistente
	// Almacen guarda lo que la web deja en `localStorage`, por persona.
	Almacen Almacen
	// Presencias pregunta al Hub por la de los demás (el punto de un directo).
	Presencias Presencias
	// PrefsAviso y PonerPrefAviso son las reglas de silencio del Hub: «Activar avisos de
	// mensajes directos».
	PrefsAviso     func(ctx context.Context) ([]api.HubNotificationPref, error)
	PonerPrefAviso func(ctx context.Context, p api.HubNotificationPref) (api.HubNotificationPref, error)
	// Ficheros es Sytue Drive, donde viven los adjuntos de cada canal. ElegirFicheros es
	// el selector del sistema (BLOQUEA); Revelar y AbrirFichero, el gestor de ficheros y
	// la aplicación asociada. Los guardianes los sustituyen.
	Ficheros       Ficheros
	adjuntosEpoch  uint64
	ElegirFicheros func() ([]string, error)
	// SinPresencia es que nadie reparte presencia (Sytue Office, sin Hub): los directos
	// no dicen «Sin conexión» de quien no se sabe.
	SinPresencia bool
	// AbrirEnlace abre un enlace en el navegador del sistema (las vistas previas).
	AbrirEnlace func(*url.URL) error
	// ListarDrive es el selector de la suite en modo Drive (`api.Elegir.Listar`).
	ListarDrive  func(ctx context.Context, carpeta, q, cursor string) (api.PaginaSuite, error)
	Revelar      func(string) error
	AbrirFichero func(string) error
	// Lanzar corre una llamada fuera del hilo de la interfaz; Esperar es el
	// temporizador. Los guardianes los hacen síncronos.
	Lanzar  func(func())
	Esperar func(time.Duration, func()) (parar func())
	// Conectar abre la llamada nativa con el SFU (`llamada.Entrar` con la tarjeta del
	// sistema). nil: las llamadas se abren en la web, como antes.
	Conectar Conector
	// Camara y Pantalla abren la cámara y la pantalla del sistema para la llamada
	// (`camara.Abrir`, `camara.AbrirPantalla`); nil, no se ofrecen.
	Camara, Pantalla func() (camara.Fuente, error)
	// MicroElegido, AltavozElegido y CamaraElegida son los dispositivos que se eligieron
	// en «Dispositivos» de la llamada; vacíos, los de por omisión.
	MicroElegido, AltavozElegido, CamaraElegida string
	// Dispositivos lista los micros, altavoces y cámaras (`altavoz.Dispositivos`,
	// `camara.Dispositivos`) y AudioDe abre la tarjeta con los elegidos; nil, «Configuración
	// de dispositivos» no se ofrece.
	Dispositivos func() (micros, altavoces, camaras []Opcion)
	AudioDe      func(micro, altavoz string) llamada.Dispositivo
	// AlCambiarNoLeidos recibe el total de no leídos de la sala (`TotalNoLeidos`)
	// cada vez que cambia: es el número que va sobre el icono de la app, como el
	// «(3)» del título de la pestaña en la web. Nil, nadie lo escucha.
	AlCambiarNoLeidos func(int)
	// Timbre hace sonar el de una llamada entrante por un directo y devuelve quien lo
	// para (`llamada.SonarTimbre` con la tarjeta del sistema); nil, no suena.
	Timbre func() (parar func())
	// SonarAviso toca una vez el aviso de un mensaje (`llamada.SonarAviso`); nil, no suena
	// ni se ofrece su ajuste. Ver sonidoaviso.go.
	SonarAviso func()
	// Directorio es la agenda de la organización, de donde sale el correo de la ficha de
	// una persona (`api.Directorio.AgendaEntera`); nil, va sin correo.
	Directorio func(context.Context) ([]api.Miembro, error)
	// AvisarSistema saca el aviso del sistema operativo de una llamada entrante con la
	// ventana sin foco (`escritorio.Avisar`); nil, no sale.
	AvisarSistema func(titulo, cuerpo string)
	// El sondeo es el respaldo de la campana. Al pulsar solo abre el proveedor
	// en la misma sesión que recibió el aviso.
	AvisarExterno func(servicio, titulo, cuerpo string, desde time.Time, abrir func())
	// LlamarAtencion hace saltar o parpadear el icono cuando sale ese aviso
	// (`ventana.LlamarAtencion`); nil, no lo hace.
	LlamarAtencion func()
	// PedirMicro pide el permiso del micrófono al abrir la antesala (Android); nil, no
	// hace falta.
	PedirMicro func() error

	// extras es lo que comparten las filas del canal y las del hilo; borrandose, los
	// mensajes que esperan su «Deshacer»; recordatorios y respuestas, lo guardado en este
	// dispositivo. Ver extrasfila.go, borradopendiente.go, recordar.go y respuestas.go.
	extras             *ExtrasFila
	borrandose         *BorradosPendientes
	recordatorios      []Recordatorio
	pararRecordatorios func()
	respuestas         []Respuesta
	// voz es la grabación en curso (grabadora.go); sonando, lo que se escucha, con lo que
	// lo para. medidor es el del micrófono de la llamada (llamadavoz.go).
	voz          *grabadora
	sonando      string
	cerrarSonido func()
	finSonido    func()
	medidor      medidorMicro
	// GuardarEnMiDrive cifra un fichero ya descifrado aquí y lo sube al Drive de la bóveda.
	// `motivo` es la clave del texto que dice por qué no se pudo, si se sabe. nil, lo copia
	// el servicio, que es lo que hace la edición local.
	GuardarEnMiDrive func(ctx context.Context, nombre, tipo string, datos []byte) (motivo string, err error)

	ctx     context.Context
	equipo  string
	canales []api.RoomsChannel
	// reunionEnCurso: se está creando una reunión de proveedor (reunion_enlace.go); un
	// segundo clic no crea otra.
	reunionEnCurso bool
	// retiradas invalida el deshacer de una acción cuando llega una baja más reciente.
	retiradas map[string]uint64
	pend      map[string]api.RoomsUnread
	abierto   string
	// enlace es el canal (y el mensaje) de un aviso que llegó antes que la lista.
	enlace   [2]string
	mensajes []api.RoomsMessage
	vista    int
	// escribiendo es quién escribe en cada canal (canal → sub → nombre) y el
	// temporizador que lo borra.
	escribiendo map[string]map[string]string
	// avisoEscribiendo es cuándo salió el último «escribiendo» propio.
	avisoEscribiendo time.Time
	// borradores es lo escrito y no enviado por canal o hilo; subidas, el rebote de
	// cada uno hacia el servidor; restaurando calla a la caja mientras se le pone uno.
	borradores   map[ambito]string
	subidas      map[ambito]func()
	restaurando  bool
	canalHilo    string
	caducan      map[string]func()
	pararEscucha func()
	espera       time.Duration
	// hilo es el panel del hilo, que se crea la primera vez que se abre uno;
	// raizHilo, la raíz del abierto ("" si no hay), y vistaHilo su número de vista.
	hilo      *PanelHilo
	raizHilo  string
	vistaHilo int
	// fijados y guardados son los ids fijados en el canal abierto y los que quien
	// mira ha guardado: deciden «Fijar/Desfijar» y «Guardar/Quitar de guardados».
	fijados, guardados map[string]bool
	// bloqueados es a quién tiene bloqueado quien mira (ADR 0073); mostrados, los
	// mensajes de esas personas que se ha pedido ver. Ver moderacion.go.
	bloqueados []api.RoomsBlock
	// denunciasPendientes: llegó el enlace de la cola antes de arrancar.
	denunciasPendientes bool
	// crearPendiente: llegó la orden de «Nuevo canal» antes de arrancar.
	crearPendiente bool
	// invitacionesPorEnlace: el aviso de una invitación pide la lista, no el aviso que
	// lleva a ella (COM-15).
	invitacionesPorEnlace bool
	servicioPorEnlace     api.DestinoServicioRooms
	mostrados             map[string]bool
	// separador es el mensaje ante el que va «Nuevos mensajes», o "".
	separador string
	// roster es el del canal abierto; adminEquipo, si quien mira administra el equipo.
	roster      []Miembro
	adminEquipo bool
	miembros    *PanelRoster
	menuCanal   *ui.Menu
	menuFila    *ui.Menu
	menuCat     *ui.Menu
	emojis      *SelectorEmoji
	pregunta    *ui.Dialogo
	// reuniones es el panel «Reuniones» abierto; integraciones, el diálogo de «Apps e
	// integraciones».
	reuniones     *HojaReuniones
	integraciones *CuerpoIntegraciones
	gif           *SelectorGif
	// ventanaLlamada es la ventana de la llamada en curso (una a la vez) y llamada, su
	// vista ya conectada.
	ventanaLlamada fyne.Window
	llamada        *VistaLlamada
	// arrancada es Arrancar ya hecho, y reunionPendiente la reunión de un enlace que
	// llegó antes.
	arrancada          bool
	reunionPendiente   string
	compartirPendiente *api.Compartir
	// claves son las de los enlaces de las reuniones sueltas que se conocen (id →
	// clave): la de la lista, la de la que se acaba de convocar y la del enlace por el
	// que se entró. Se toca solo desde el hilo de la interfaz.
	claves map[string]string
	// canalLlamada es el canal de la llamada en curso, si lo hay: su chat.
	canalLlamada string
	// llamadasVivas son los canales con una llamada empezada (`llamadasVivas` de la
	// web): el punto de su fila. pararLlamadaActiva es el sondeo de cuántos hay
	// dentro de la del canal abierto. Ver franjallamada.go.
	llamadasVivas      map[string]bool
	pararLlamadaActiva func()
	// entrante es el aviso de llamada entrante puesto (CanalID vacío: ninguno) y
	// pararTimbre, lo que calla su timbre. Ver llamada_entrante.go.
	entrante    AvisoEntrante
	pararTimbre func()
	// imagenesEmoji son las imágenes del catálogo de la organización ya bajadas, por
	// fichero, y pidiendoEmoji las que están en camino o no bajaron.
	imagenesEmoji map[string]image.Image
	pidiendoEmoji map[string]bool
	// gifsEmoji son los GIF del catálogo ya descodificados enteros para animarlos, y
	// pidiendoGif los que están en camino o no bajaron.
	gifsEmoji   map[string]*gif.GIF
	pidiendoGif map[string]bool
	// pesanGifs es lo que ocupan, y turnoGif deja bajar unos pocos a la vez: ver gifEmoji.
	pesanGifs atomic.Int64
	turnoGif  chan struct{}
	// noLeidoAbierto enseña el contador del canal abierto: lo pide «Marcar como no
	// leído» y dura hasta cambiar de canal.
	noLeidoAbierto bool
	// lista es el panel de lista abierto (fijados, guardados o búsqueda) y panel su
	// clave; vistaLista descarta la respuesta de una búsqueda vieja.
	lista      *PanelLista
	panel      string
	vistaLista int
	// seguidos es la vista «Hilos» (`threadsList`): se carga al arrancar para la
	// pastilla del carril y el panel la recarga al abrirse. seguidosSig es el cursor
	// de la página siguiente.
	seguidos         []api.RoomsThreadSummary
	seguidosSig      string
	cargandoSeguidos bool
	// seguir son los seguimientos que el servidor ha confirmado en esta sesión
	// (`followOverrides`): mandan sobre la página de «Hilos».
	seguir     map[string]bool
	pararBusca func()
	// conmutador y crearCanal son los últimos diálogos abiertos (para los guardianes).
	bloqueEstado *ui.BloqueEstado
	conmutador   *Conmutador
	crearCanal   *CrearCanal
	explorar     *Explorar
	// noLeidos es el último total dicho a AlCambiarNoLeidos; -1, aún ninguno.
	noLeidos int
	// enFondo dice que la app no está en primer plano; noVistos, los ids de los
	// mensajes que llegaron entretanto al canal abierto (`SumaNoVisto`), que suman al
	// icono. Por id, como `noVistosRef` en la web: una trama repetida tras una
	// reconexión no cuenta dos veces.
	enFondo  bool
	noVistos map[string]struct{}
	// pausa es el fin de «Pausar avisos» en nanosegundos Unix; 0, sin pausa.
	pausa atomic.Int64
	// pausaTurno sube con cada escritura de la pausa (al pedirla y al confirmarla): una
	// lectura lanzada antes de la última escritura llega con datos viejos y se descarta.
	pausaTurno atomic.Int64
	// pausaGuardando es `pauseSaving`: hay una escritura de la pausa en vuelo.
	pausaGuardando bool
	// edicionConFlecha dice que la edición abierta se pidió con ↑ desde el compositor:
	// al cerrarla, el foco vuelve allí (`volverFocoRef` de MessageView).
	edicionConFlecha bool
	// archivados es la pestaña «Archivados» de explorar; archivadosCrudos, lo que dio
	// el servicio, para devolver un canal a la barra tal cual al desarchivarlo.
	archivados       *Archivados
	archivadosCrudos []api.RoomsChannel
	directo          *NuevoDirecto
	reenviar         *Reenviar
	compartir        *Compartir
	selectorDrive    *ui.SelectorSuite
	// directosCallados es la regla del Hub que calla los avisos de los directos.
	directosCallados bool
	// presencias es lo último que dijo el Hub de cada `sub`; pararPresencia, el sondeo.
	presencias     map[string]api.Presencia
	pararPresencia func()
	// directorioOrg es la agenda ya pedida, por `sub` (nil: aún no), y persona, la última
	// ficha abierta (para los guardianes).
	directorioOrg map[string]api.Miembro
	persona       *TarjetaPersona
	// envios son los mensajes sin confirmar (porenviar.go) y enviados, los que han salido, que
	// les da su identificador.
	envios   []*envio
	enviados int
	// leidos es hasta cuándo ha leído cada persona del directo abierto (visto.go).
	leidos     []api.RoomsReceipt
	pararVisto func()
	// ultimoAviso es cuándo sonó el último mensaje: una ráfaga suena una vez.
	ultimoAviso time.Time
	// prefsAviso son las últimas guardadas y ajustesAviso el diálogo abierto.
	prefsAviso   api.RoomsNotifyPrefs
	ajustesAviso *AjustesAviso
	menuMas      *ui.Menu
	// guardandoAdjunto frena el doble clic en «Guardar en mi Drive»; locales numera las
	// fichas de lo que se sube.
	guardandoAdjunto string
	locales          int
	// miniaturas son las de los adjuntos ya pedidas (nil: pedida y sin llegar).
	miniaturas ui.Ultimas
	// enlaces son las vistas previas ya pedidas, por enlace.
	enlaces map[string]vistaEnlace
	// resumen es el último «Ponme al día» enseñado (para los guardianes).
	resumen string
	// viendoHistorial es el modo de la web tras saltar a un mensaje viejo: el final
	// del canal no se recarga solo y sale «Ir a mensajes recientes».
	viendoHistorial bool
	pararResalte    func()
	pararCifrado    func()
	// hiloIlegible: en el hilo abierto hay algo que este dispositivo no pudo abrir.
	hiloIlegible bool
}

// NuevaSala cablea la Pantalla con el servicio. No pide nada: eso es Arrancar.
func NuevaSala(p *Pantalla, s Servicio, yo string) *Sala {
	sa := &Sala{
		P: p, S: s, Yo: yo,
		Lanzar:      func(f func()) { go f() },
		Esperar:     esperar,
		ctx:         context.Background(),
		pend:        map[string]api.RoomsUnread{},
		noLeidos:    -1,
		retiradas:   map[string]uint64{},
		escribiendo: map[string]map[string]string{},
		caducan:     map[string]func(){},
		fijados:     map[string]bool{},
		guardados:   map[string]bool{},
		seguir:      map[string]bool{},
		presencias:  map[string]api.Presencia{},
		enlaces:     map[string]vistaEnlace{},
		borradores:  map[ambito]string{},
		subidas:     map[ambito]func(){},
		Copiar:      func(s string) { fyne.CurrentApp().Clipboard().SetContent(s) },
		// Las imágenes del catálogo de la organización.
		imagenesEmoji: map[string]image.Image{},
		pidiendoEmoji: map[string]bool{},
		gifsEmoji:     map[string]*gif.GIF{},
		pidiendoGif:   map[string]bool{},
		turnoGif:      make(chan struct{}, 3),
	}
	// El registro de paquete es de ESTA Sala: su catálogo llega al arrancar y sus
	// imágenes, de su Drive.
	PonerCatalogoOrg(nil)
	catalogoOrg.imagen = sa.imagenEmoji
	if a := fyne.CurrentApp(); a != nil {
		sa.Abridor, sa.AbrirEnlace = a, func(u *url.URL) error { return api.AbrirFuera(a, u.String()) }
	}
	sa.borrandose = NuevosBorradosPendientes(func(d time.Duration, f func()) func() { return sa.Esperar(d, f) },
		func(id string) { sa.Borrar(Mensaje{ID: id}) }, sa.repintarFilas)
	sa.extras = &ExtrasFila{
		AlCanal: sa.abrirCitado, AlElegir: sa.alternarElegido,
		AlPersona:  sa.AbrirPersona,
		Borrandose: sa.borrandose.Espera, AlDeshacer: func(id string) { sa.borrandose.Deshacer(id) },
		AlReintentar: sa.ReintentarEnvio, AlDescartar: sa.DescartarEnvio, AlMostrar: sa.MostrarPlegado,
	}
	p.Canal.Historial.Extras = sa.extras
	l := p.Lateral
	l.AlSoloSinLeer = sa.SoloSinLeer
	l.AlElegirCanal = sa.Elegir
	l.AlReintentar = sa.cargarCanales
	l.Refresco.Actualizar = sa.cargarCanales
	l.Refresco.Puede = func() bool {
		return sa.S != nil && sa.ctx != nil && sa.ctx.Err() == nil && l.EstadoCanales != Cargando
	}
	l.Refresco.Revision = func() uint64 { return sa.cargaCanales }
	l.AlFavorito = sa.Favorito
	l.AlMenuCanal = sa.MenuFila
	l.AlPlegarSeccion = sa.PlegarSeccion
	l.AlNuevaCategoria = sa.NuevaCategoria
	l.AlMenuCategoria = sa.MenuCategoria
	p.Canal.Historial.AlReintentar = func() { sa.cargarMensajes(sa.abierto, 0) }
	p.Canal.Historial.AlAbrirHilo = sa.AbrirHilo
	p.Canal.Historial.AlAcusar = sa.Acusar
	p.Canal.Historial.AlVotar = sa.Votar
	p.Canal.Historial.Cifrado = sa.conCifrado
	p.Canal.Compositor.Cifrado = sa.conCifrado
	p.Canal.Historial.AdjuntosDe = sa.adjuntosParaFila
	p.Canal.Historial.EnlacesDe = sa.tarjetasEnlace
	p.Canal.Historial.AlCargarAnteriores = sa.CargarAnteriores
	p.Canal.Historial.Menu = sa.menuDe
	p.Canal.Historial.AlGuardarEdicion = sa.GuardarEdicion
	p.Canal.Historial.AlCancelarEdicion = sa.CancelarEdicion
	p.Canal.Compositor.AlEnviar = sa.Enviar
	p.Canal.Compositor.AlEditarUltimo = sa.EditarUltimo
	p.Canal.Compositor.AlNavegar = sa.Navegar
	p.Canal.Compositor.AlComando = sa.Comando
	p.Canal.Compositor.AlComandoRemoto = sa.ComandoRemoto
	p.Canal.Compositor.AlFormato = sa.guardarFormato
	p.Canal.Compositor.AlMas = sa.MenuMas
	p.Canal.Compositor.AlPegarFicheros = sa.pegarFicheros
	p.Canal.Historial.AlEmojis = func(m Mensaje, d fyne.CanvasObject) {
		sa.AbrirEmojis(d, func(e string) { sa.Reaccionar(m, e) })
	}
	p.Canal.Historial.AlReaccionar = func(m Mensaje, e string) {
		sa.anotarEmoji(e)
		sa.Reaccionar(m, e)
	}
	p.Canal.Compositor.AlEmoji = func() {
		c := sa.P.Canal.Compositor
		sa.AbrirEmojis(c.BotonEmoji(), c.Insertar)
	}
	p.Canal.Compositor.AlCambiarTexto = func(s string) { sa.alTeclear(ambito{canal: sa.abierto}, s) }
	p.Canal.Cabecera.AlAbrirPanel = sa.AbrirPanel
	p.Canal.Cabecera.AlAbrirMenu = sa.MenuCanal
	p.Canal.Cabecera.AlVerArchivos = sa.VerArchivos
	p.Canal.Cabecera.AlResumir = sa.PonmeAlDia
	p.Canal.Cabecera.AlEditarTema = sa.EditarTema
	p.Canal.Cabecera.AlGuardarTema = sa.GuardarTema
	p.Canal.Cabecera.AlCancelarTema = sa.CancelarTema
	p.Canal.Cabecera.AlLlamar = sa.LlamarEnCanal
	p.Canal.Historial.AlEntrarEnLlamada = func(Mensaje) { sa.LlamarEnCanal() }
	p.Canal.Llamada.AlUnirse = sa.LlamarEnCanal
	p.Entrante.AlContestar = sa.ContestarEntrante
	p.Entrante.AlRechazar = sa.RechazarEntrante
	p.Canal.AlIrAlFinal = sa.IrAlFinal
	l.AlIrACanal = sa.AbrirConmutador
	l.AlCrearCanal = sa.AbrirCrearCanal
	l.AlExplorar = sa.AbrirExplorar
	l.AlNuevoDirecto = sa.AbrirNuevoDirecto
	l.AlCambiarEstado = sa.AbrirEstado
	l.AlAbrirPanel = sa.AbrirPanel
	l.AlSoltarCanal = sa.SoltarCanal
	l.AlSoltarCategoria = func(k, destino Categoria) { sa.ReordenarCategoria(k.ID, destino.ID) }
	return sa
}

func (sa *Sala) ahora() time.Time {
	if sa.Ahora != nil {
		return sa.Ahora()
	}
	return time.Now()
}

func esperar(d time.Duration, f func()) func() {
	t := time.AfterFunc(d, func() { fyne.Do(f) })
	return func() { t.Stop() }
}

// pedir hace una llamada fuera del hilo de la interfaz y vuelve a él con el
// resultado. Es la única puerta al servicio.
func pedir[T any](sa *Sala, peticion func(context.Context) (T, error), luego func(T, error)) {
	pedirEn(sa.ctx, sa, peticion, luego)
}

// pedirEn permite cancelar una búsqueda sin cerrar la sala ni duplicar la puerta
// común al servicio. El contexto debe derivarse del ciclo de vida de la sala.
func pedirEn[T any](ctx context.Context, sa *Sala, peticion func(context.Context) (T, error), luego func(T, error)) {
	sa.Lanzar(func() {
		v, err := peticion(ctx)
		fyne.Do(func() {
			if ctx == nil || ctx.Err() == nil {
				if sa.Cifrado != nil {
					sa.Cifrado.siSinVerificar(err) //nolint:contextcheck // Fyne dialog actions use the current device lifecycle; this callback only renders them.
				}
				luego(v, err)
			}
		})
	})
}

// Arrancar pide los canales —que abren el primero— y abre el tiempo real.
func (sa *Sala) Arrancar(ctx context.Context) {
	sa.ctx = ctx
	sa.restaurarPreferencias()
	sa.cargarCanales() //nolint:contextcheck // el contexto viaja en sa.ctx: cargarCanales es también el «Reintentar» del carril, que no tiene uno
	sa.cargarGuardados()
	sa.cargarSeguidos()
	sa.cargarBorradores()
	sa.cargarComandos()
	sa.cargarAvisosDirectos()
	sa.cargarPausa()
	noMolestar() // en Linux empieza a escuchar ahora, para saberlo cuando llegue la llamada
	sa.cargarBloqueados()
	sa.cargarEmojisOrg()
	sa.arrancada = true
	if destino := sa.servicioPorEnlace; destino.Servicio != "" {
		sa.servicioPorEnlace = api.DestinoServicioRooms{}
		sa.AbrirServicioPorEnlace(destino)
	}
	if sa.denunciasPendientes {
		sa.denunciasPendientes = false
		sa.AbrirDenuncias()
	}
	if sa.crearPendiente {
		sa.crearPendiente = false
		sa.AbrirCrearCanal() //nolint:contextcheck // el contexto viaja en sa.ctx, como el de cargarCanales
	}
	if id := sa.reunionPendiente; id != "" {
		sa.reunionPendiente = ""
		sa.EntrarPorEnlace(id, sa.claves[id]) //nolint:contextcheck // el contexto viaja en sa.ctx, como el de cargarCanales
	}
	if comp := sa.compartirPendiente; comp != nil {
		sa.compartirPendiente = nil
		sa.Compartir(*comp) //nolint:contextcheck // el contexto viaja en sa.ctx, como el de cargarCanales
	}
}

// Parar cierra el tiempo real y los temporizadores. Es el `return () => …` del efecto.
func (sa *Sala) Parar() {
	sa.detenerAvisosExternos()
	sa.MandarBorrados()
	sa.cancelarAdjuntos()
	sa.pararSonido()
	if sa.pararRecordatorios != nil {
		sa.pararRecordatorios()
		sa.pararRecordatorios = nil
	}
	if sa.pararCifrado != nil {
		sa.pararCifrado()
		sa.pararCifrado = nil
	}
	if sa.cerrarConexionApps != nil {
		sa.cerrarConexionApps()
	}
	sa.ColgarLlamada()
	if sa.pararEscucha != nil {
		sa.pararEscucha()
		sa.pararEscucha = nil
	}
	for k, parar := range sa.caducan {
		parar()
		delete(sa.caducan, k)
	}
	if sa.pararPresencia != nil {
		sa.pararPresencia()
		sa.pararPresencia = nil
	}
	sa.pararSondeoVisto()
}

// PresenciaDe es el punto del carril que le toca a un estado del servicio; uno que no
// conozca no pinta punto. Es la tabla del menú de cuenta (`ui.PresenciaDe`).
func PresenciaDe(e api.EstadoPresencia) ui.Presencia {
	p, _ := ui.PresenciaDe(e)
	return p
}

// estadoDe traduce el error de una llamada al estado que se pinta: un 403 es «sin
// permiso», otra respuesta del servidor es «error», y una petición que no llegó a
// tener respuesta es «sin conexión».
func estadoDe(err error) Estado {
	var e *api.Error
	switch {
	case errors.As(err, &e) && e.Status == http.StatusForbidden:
		return SinPermiso
	case errors.As(err, &e), errors.Is(err, context.Canceled):
		return Error
	}
	return SinConexion
}

// ---- Canales: `listChannels` ----

// lista es lo que vuelve de pedir los canales: el equipo, los suyos y los de fuera, y
// lo pendiente de todos. Los contadores y las categorías degradan a vacío si su
// llamada falla, como en la web: los canales cargan igual.
type lista struct {
	equipo                                string
	adminEquipo                           bool
	canales                               []api.RoomsChannel
	pend                                  []api.RoomsUnread
	categorias                            []api.RoomsCategory
	canalesCompletos, pendientesCompletos bool
}

func (sa *Sala) pedirLista(ctx context.Context) (lista, error) {
	equipos, err := sa.S.Teams(ctx)
	if err != nil {
		return lista{}, err
	}
	if len(equipos) == 0 {
		if fuera, pf, errExt := sa.S.ExternalChannels(ctx); errExt == nil && len(fuera) > 0 {
			out := lista{canales: fuera, pend: pf, canalesCompletos: true, pendientesCompletos: true}
			out.categorias, _ = sa.S.Categories(ctx)
			return out, nil
		}
		return lista{}, errors.New("rooms: no teams found")
	}
	out := lista{equipo: equipos[0].ID}
	for _, e := range equipos {
		out.adminEquipo = out.adminEquipo || e.Role == "admin" // `isWorkspaceAdmin`
	}
	if out.canales, err = sa.S.Channels(ctx, out.equipo); err != nil {
		return lista{}, err
	}
	out.pend, err = sa.S.Unread(ctx, out.equipo)
	out.pendientesCompletos = err == nil
	if fuera, pf, err := sa.S.ExternalChannels(ctx); err == nil {
		out.canalesCompletos = true
		out.canales = append(out.canales, fuera...)
		out.pend = append(out.pend, pf...)
	}
	out.categorias, _ = sa.S.Categories(ctx)
	return out, nil
}

func (sa *Sala) cargarCanales() {
	sa.cargaCanales++
	l := sa.P.Lateral
	l.EstadoCanales = Cargando
	sa.P.Refrescar()
	pedir(sa, sa.pedirLista, func(r lista, err error) {
		if err != nil {
			l.EstadoCanales = Error
			sa.P.Refrescar()
			return
		}
		sa.equipo, sa.canales = r.equipo, slices.DeleteFunc(r.canales, func(c api.RoomsChannel) bool { return c.Archived })
		sa.adminEquipo = r.adminEquipo
		l.PuedeGestionarApps = r.adminEquipo // `canManageIntegrations`: admin de algún equipo
		sa.ponerPendientes(r.pend)
		l.Categorias = l.Categorias[:0]
		for _, c := range r.categorias {
			l.Categorias = append(l.Categorias, Categoria{ID: c.ID, Nombre: c.Name, Orden: c.SortOrder, Plegada: c.Collapsed})
		}
		l.EstadoCanales = Listo
		sa.pintarCanales()
		sa.mirarInvitaciones()
		sa.escuchar()
		sa.refrescarPresencia()
		sa.vigilarRecordatorios() // ya se sabe de qué canal es cada uno
		e := sa.enlace
		sa.enlace = [2]string{}
		if slices.ContainsFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == e[0] }) {
			sa.IrAEnlace(e[0], e[1])
			return
		}
		// `setActiveId((prev) => prev ?? list[0]?.id ?? null)`: el primero de la lista
		// del servicio, no el primero del carril.
		if sa.abierto == "" && len(sa.canales) > 0 {
			sa.Elegir(sa.canalDe(sa.canales[0]))
			return
		}
		sa.P.Refrescar()
	})
}

// RefrescarCanales vuelve a pedir la lista de canales y la pinta SIN pasar por
// «Cargando» (los esqueletos), sin volver a escuchar y sin cambiar el canal abierto (sí
// su cabecera, si cambió): es para cuando el servicio sabe que hay una conversación que
// no estaba (en Sytue Office, un chat de Teams o un espacio de Google Chat que se abrió
// en otro sitio). Con la lista cargando no hace nada (la carga la trae); en error, es
// «Reintentar». Nada de la suite lo llama.
func (sa *Sala) RefrescarCanales() {
	l := sa.P.Lateral
	switch l.EstadoCanales {
	case Cargando:
		return // la carga en curso ya la trae
	case Listo:
	default:
		sa.cargarCanales()
		return
	}
	pedir(sa, sa.pedirLista, func(r lista, err error) {
		if err != nil || l.EstadoCanales != Listo {
			return
		}
		sa.canales = slices.DeleteFunc(r.canales, func(c api.RoomsChannel) bool { return c.Archived })
		sa.ponerPendientes(r.pend)
		l.Categorias = l.Categorias[:0]
		for _, c := range r.categorias {
			l.Categorias = append(l.Categorias, Categoria{ID: c.ID, Nombre: c.Name, Orden: c.SortOrder, Plegada: c.Collapsed})
		}
		// El abierto también puede haber cambiado (el nombre de un directo recién
		// abierto, que el proveedor sabe mejor que el selector).
		sa.repintarCanalAbierto()
		sa.refrescarPresencia()
	})
}

func (sa *Sala) ponerPendientes(ps []api.RoomsUnread) {
	clear(sa.pend)
	for _, p := range ps {
		sa.pend[p.ChannelID] = p
	}
}

// pintarCanales pasa los canales del servicio al carril. El canal abierto no cuenta
// como pendiente: se está leyendo.
func (sa *Sala) pintarCanales() {
	l := sa.P.Lateral
	l.Canales = l.Canales[:0]
	for _, c := range sa.canales {
		l.Canales = append(l.Canales, sa.canalDe(c))
	}
	sa.ponerSuyas()
	sa.decirNoLeidos()
}

// decirNoLeidos pasa el total a AlCambiarNoLeidos si ha cambiado: el de los canales
// más lo que llegó al abierto con la app en segundo plano.
func (sa *Sala) decirNoLeidos() {
	if n := TotalNoLeidos(sa.P.Lateral.Canales) + len(sa.noVistos); n != sa.noLeidos {
		sa.noLeidos = n
		if sa.AlCambiarNoLeidos != nil {
			sa.AlCambiarNoLeidos(n)
		}
	}
}

// SumaNoVisto es `sumaNoVisto` de lib/totalNoLeidos.ts: con la app en segundo plano,
// un mensaje de otro que llega al canal abierto, fuera de un hilo y en un canal que no
// está silenciado, suma al total: nadie lo está leyendo. «Segundo plano» en escritorio
// es que la ventana pierde el foco (`AlFondo`), no que deje de verse como la pestaña
// oculta de la web: el driver no lo distingue (ver el comentario de `sumaNoVisto`).
func SumaNoVisto(enFondo bool, m api.RoomsMessage, yo string, c Canal) bool {
	if !enFondo || m.AuthorSub == yo || m.ParentID != nil {
		return false
	}
	return !c.Silenciado && c.Nivel != AvisarNada
}

// EnSegundoPlano apunta que la app ha dejado el primer plano (en escritorio, que la
// ventana ha perdido el foco): desde ahora lo que llega al canal abierto suma al icono.
//
// El sondeo de la llamada del canal abierto se para: la franja no la ve nadie.
func (sa *Sala) EnSegundoPlano() {
	sa.enFondo = true
	sa.iniciarAvisosExternos()
	sa.pararSondeoLlamada()
	sa.pararSondeoVisto()
	if sa.llamada != nil {
		sa.llamada.Callar() // «Mantener Espacio para hablar» no sigue con la ventana detrás
	}
	// En un teléfono, irse puede ser no volver: el sistema para la app cuando quiere. Y
	// grabar con la app guardada sería grabar sin que se vea.
	if ui.EsMovil() {
		if sa.voz != nil {
			sa.voz.terminar(false)
		}
		for _, id := range sa.borrandose.Sacar() {
			sa.Borrar(Mensaje{ID: id})
		}
	}
}

// contarNoVisto suma al icono un mensaje del canal abierto si nadie lo está viendo.
func (sa *Sala) contarNoVisto(carga json.RawMessage) {
	var m api.RoomsMessage
	if !sa.enFondo || json.Unmarshal(carga, &m) != nil {
		return
	}
	i := slices.IndexFunc(sa.P.Lateral.Canales, func(c Canal) bool { return c.ID == sa.abierto })
	if i < 0 || !SumaNoVisto(sa.enFondo, m, sa.Yo, sa.P.Lateral.Canales[i]) {
		return
	}
	if sa.noVistos == nil {
		sa.noVistos = map[string]struct{}{}
	}
	sa.noVistos[m.ID] = struct{}{}
	sa.decirNoLeidos()
}

// TotalNoLeidos es `totalNoLeidos` de lib/totalNoLeidos.ts: los mensajes sin leer de
// todos los canales menos los SILENCIADOS, que pidieron no llamar la atención.
func TotalNoLeidos(cs []Canal) int {
	total := 0
	for _, c := range cs {
		if c.Silenciado || c.Nivel == AvisarNada {
			continue
		}
		total += max(0, c.SinLeer)
	}
	return total
}

// canalDe es `toChannel` con sus contadores.
func (sa *Sala) canalDe(c api.RoomsChannel) Canal {
	out := Canal{
		ID: c.ID, Nombre: c.Title(), Tema: c.Topic, Proposito: c.Purpose, CategoriaID: c.CategoryID,
		Orden: c.SortOrder, Favorito: c.Favorite, Silenciado: c.Muted, Externo: c.External,
		CreadoPor: c.CreatedBy, Creado: c.CreatedAt,
	}
	switch c.Kind {
	case "direct":
		out.Clase = Directo
	case "private":
		out.Clase = Privado
	}
	sa.presenciaDe(c, &out)
	out.SinPresencia = sa.SinPresencia
	out.EnLlamada = sa.llamadasVivas[c.ID]
	switch c.NotifyLevel {
	case "mentions":
		out.Nivel = AvisarMenciones
	case "none":
		out.Nivel = AvisarNada
	}
	if p, hay := sa.pend[c.ID]; hay && (c.ID != sa.abierto || sa.noLeidoAbierto) {
		out.SinLeer, out.Menciones = p.Unread, p.Mentions
	}
	return out
}

// refrescarPendientes vuelve a pedir los contadores, sin tocar la lista ni el canal.
func (sa *Sala) refrescarPendientes() {
	if sa.equipo == "" {
		return
	}
	type resultado struct {
		pend     []api.RoomsUnread
		completo bool
	}
	pedir(sa, func(ctx context.Context) (resultado, error) {
		ps, err := sa.S.Unread(ctx, sa.equipo)
		if err != nil {
			return resultado{}, err
		}
		_, pf, err := sa.S.ExternalChannels(ctx)
		if err == nil {
			ps = append(ps, pf...)
		}
		return resultado{pend: ps, completo: err == nil}, nil
	}, func(r resultado, err error) {
		if err != nil {
			return
		}
		sa.ponerPendientes(r.pend)
		sa.pintarCanales()
		sa.P.Refrescar()
	})
}

// Favorito conmuta la estrella de un canal: se pinta ya y se deshace si el servicio
// dice que no, que es lo que hace `toggleFavorite`.
func (sa *Sala) Favorito(c Canal) {
	poner := !c.Favorito
	sa.cambiarCanal(c.ID, func(x *api.RoomsChannel) { x.Favorite = poner }, func(x *api.RoomsChannel) { x.Favorite = !poner },
		func(ctx context.Context) error { return sa.S.SetFavorite(ctx, c.ID, poner) })
}

// cambiarCanal es el patrón de las preferencias de una fila: el cambio se ve ya, se
// pide, y si el servicio dice que no se deshace SOLO ese campo.
func (sa *Sala) cambiarCanal(id string, hacer, deshacer func(*api.RoomsChannel), peticion func(context.Context) error) {
	aplicar := func(f func(*api.RoomsChannel)) {
		if i := slices.IndexFunc(sa.canales, func(x api.RoomsChannel) bool { return x.ID == id }); i >= 0 {
			f(&sa.canales[i])
			sa.pintarCanales()
			sa.P.Refrescar()
		}
	}
	aplicar(hacer)
	pedir(sa, func(ctx context.Context) (struct{}, error) { return struct{}{}, peticion(ctx) },
		func(_ struct{}, err error) {
			if err != nil {
				aplicar(deshacer)
			}
		})
}

// nivelesAviso son los tres de `levelItem`, en el orden de Aviso, con su nombre en el
// servicio y su clave.
var nivelesAviso = [...]struct{ api, clave string }{
	AvisarTodo: {"all", "notify.levelAll"}, AvisarMenciones: {"mentions", "notify.levelMentions"},
	AvisarNada: {"none", "notify.levelNone"},
}

// MenuFila es el «…» de una fila del carril (`renderChannelRow`): favorito, el nivel
// de aviso con el tic en el vigente, mover a otra categoría —no a una conversación de
// otra organización, que no es de las tuyas—, salir y, a quien administra, archivar y
// borrar. En un directo, «Borrar chat».
func (sa *Sala) MenuFila(c Canal, disparador fyne.CanvasObject) {
	t := sa.P.T
	fav := t.T("channel.favourite", nil)
	if c.Favorito {
		fav = t.T("channel.unfavourite", nil)
	}
	var es []fyne.CanvasObject
	// «Marcar como leído» sin abrirlo, solo con algo pendiente, como la web.
	if p := sa.pend[c.ID]; p.Unread > 0 || p.Mentions > 0 {
		es = append(es, ui.NuevoElementoMenu(t.T("channel.markRead", nil), iconos.Tic, func() { sa.MarcarCanalLeido(c) }))
	}
	es = append(es, ui.NuevoElementoMenu(fav, iconos.Ninguno, func() { sa.Favorito(c) }),
		// El enlace al canal, para pegarlo fuera: abre la conversación a quien ya está dentro.
		ui.NuevoElementoMenu(t.T("channel.copyLink", nil), iconos.Enlace, func() { sa.CopiarEnlaceDeCanal(c) }))
	// La conversación ABIERTA en un .txt, con lo cargado (ya descifrado aquí).
	if c.ID == sa.abierto && len(sa.mensajes) > 0 {
		es = append(es, ui.NuevoElementoMenu(t.T("channel.download", nil), iconos.Descargar, func() { sa.DescargarConversacion(c) }))
	}
	if c.ID == sa.abierto {
		es = append(es, ui.NuevoElementoMenu(t.T("goDate.action", nil), iconos.Reloj, sa.AbrirIrAFecha))
		es = append(es, sa.elementoReunion()...)
	}
	es = append(es, ui.NuevoSeparadorMenu())
	for n := AvisarTodo; n <= AvisarNada; n++ {
		it := ui.NuevoElementoMenu(t.T(nivelesAviso[n].clave, nil), iconos.Ninguno, func() { sa.PonerAviso(c, n) })
		it.Marcada = c.Nivel == n
		es = append(es, it)
	}
	if !c.Externo {
		cats := slices.Clone(sa.P.Lateral.Categorias)
		slices.SortStableFunc(cats, func(a, b Categoria) int {
			return cmp.Or(cmp.Compare(a.Orden, b.Orden), strings.Compare(a.Nombre, b.Nombre))
		})
		cats = slices.DeleteFunc(cats, func(k Categoria) bool { return k.ID == c.CategoriaID })
		if len(cats) > 0 || c.CategoriaID != "" {
			es = append(es, ui.NuevoSeparadorMenu())
		}
		for _, k := range cats {
			es = append(es, ui.NuevoElementoMenu(t.T("channel.moveTo", i18n.Vars{"name": k.Nombre}), iconos.Ninguno,
				func() { sa.MoverA(c, k.ID) }))
		}
		if c.CategoriaID != "" {
			es = append(es, ui.NuevoElementoMenu(t.T("channel.removeFromCategory", nil), iconos.Ninguno,
				func() { sa.MoverA(c, "") }))
		}
	}
	// Cerrarlo al equipo, aparte de lo que solo te afecta a ti y antes de la salida:
	// cambia quién lo lee, pero no lo saca del carril de nadie que esté dentro.
	if sa.puedeHacerPrivado(c) {
		es = append(es, ui.NuevoSeparadorMenu(),
			ui.NuevoElementoMenu(t.T("channel.makePrivate", nil), iconos.Ninguno, func() { sa.PedirHacerPrivado(c) }))
	}
	// Lo que la saca de tu carril, al final: salir, archivar y borrar en un canal;
	// «Borrar chat», que solo lo quita para ti, en un directo.
	es = append(es, ui.NuevoSeparadorMenu())
	if c.Clase == Directo {
		borrar := ui.NuevoElementoMenu(t.T("dm.delete", nil), iconos.Ninguno, func() { sa.PedirBorrarCanal(c) })
		borrar.Peligro = true
		es = append(es, borrar)
	} else {
		es = append(es, ui.NuevoElementoMenu(t.T("channel.leave", nil), iconos.Ninguno, func() { sa.PedirSalir(c) }))
		if sa.adminEquipo && !c.Externo {
			archivar := ui.NuevoElementoMenu(t.T("channel.archive", nil), iconos.Ninguno, func() { sa.PedirArchivar(c) })
			archivar.Peligro = true
			es = append(es, archivar)
		}
		if sa.puedeBorrar(c) {
			borrar := ui.NuevoElementoMenu(t.T("channel.delete", nil), iconos.Ninguno, func() { sa.PedirBorrarCanal(c) })
			borrar.Peligro = true
			es = append(es, borrar)
		}
	}
	m := ui.NuevoMenu(es...)
	m.Rotulo = t.T("channel.actions", i18n.Vars{"name": c.Nombre})
	sa.menuFila = m
	m.Mostrar(disparador)
}

// ---- Las categorías del carril ----

// PlegarSeccion es `toggleGroupCollapse`: una personalizada se guarda en el servidor
// (y vuelve si falla); una por defecto, en el almacén de la persona, que es el
// `localStorage` de la web.
func (sa *Sala) PlegarSeccion(s Seccion) {
	l := sa.P.Lateral
	if s.Categoria == nil {
		if l.Plegadas == nil {
			l.Plegadas = map[string]bool{}
		}
		l.Plegadas[s.Clave] = !l.Plegadas[s.Clave]
		sa.guardarPlegadas()
		sa.P.Refrescar()
		return
	}
	plegar := !s.Categoria.Plegada
	sa.cambiarCategoria(s.Categoria.ID, func(k *Categoria) { k.Plegada = plegar }, func(k *Categoria) { k.Plegada = !plegar },
		api.RoomsCategoryPatch{Collapsed: &plegar})
}

// cambiarCategoria es cambiarCanal para una categoría.
func (sa *Sala) cambiarCategoria(id string, hacer, deshacer func(*Categoria), cambio api.RoomsCategoryPatch) {
	l := sa.P.Lateral
	aplicar := func(f func(*Categoria)) {
		if i := slices.IndexFunc(l.Categorias, func(k Categoria) bool { return k.ID == id }); i >= 0 {
			f(&l.Categorias[i])
			sa.P.Refrescar()
		}
	}
	aplicar(hacer)
	pedir(sa, func(ctx context.Context) (struct{}, error) { return struct{}{}, sa.S.UpdateCategory(ctx, id, cambio) },
		func(_ struct{}, err error) {
			if err != nil {
				aplicar(deshacer)
			}
		})
}

// preguntar abre `usePrompt` con «Guardar»; lo escrito llega recortado.
func (sa *Sala) preguntar(mensaje, valor string, al func(string)) {
	t := sa.P.T
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if lienzo == nil {
		return
	}
	d := ui.Pregunta(mensaje, valor, t.T("ui.cancel", nil), t.T("ui.save", nil), t.T("ui.required", nil),
		func(s string) { al(strings.TrimSpace(s)) })
	d.RotuloCerrar = t.T("action.close", nil)
	sa.pregunta = d
	d.Mostrar(lienzo)
}

// NuevaCategoria es `createNewCategory`: el nombre por la pregunta y, si el servicio la
// crea, entra al final. Un nombre que no valga no añade nada, como en la web.
func (sa *Sala) NuevaCategoria() {
	sa.preguntar(sa.P.T.T("category.newPrompt", nil), "", func(nombre string) {
		if nombre == "" {
			return
		}
		pedir(sa, func(ctx context.Context) (api.RoomsCategory, error) { return sa.S.CreateCategory(ctx, nombre) },
			func(k api.RoomsCategory, err error) {
				if err != nil {
					return
				}
				l := sa.P.Lateral
				l.Categorias = append(l.Categorias, Categoria{ID: k.ID, Nombre: k.Name, Orden: k.SortOrder, Plegada: k.Collapsed})
				sa.P.Refrescar()
			})
	})
}

// MenuCategoria es `categoryMenu`: renombrar, subir, bajar y borrar.
func (sa *Sala) MenuCategoria(k Categoria, disparador fyne.CanvasObject) {
	t := sa.P.T
	borrar := ui.NuevoElementoMenu(t.T("category.delete", nil), iconos.Ninguno, func() { sa.PedirBorrarCategoria(k) })
	borrar.Peligro = true
	m := ui.NuevoMenu(
		ui.NuevoElementoMenu(t.T("category.rename", nil), iconos.Ninguno, func() { sa.RenombrarCategoria(k) }),
		ui.NuevoElementoMenu(t.T("category.moveUp", nil), iconos.Ninguno, func() { sa.MoverCategoria(k, -1) }),
		ui.NuevoElementoMenu(t.T("category.moveDown", nil), iconos.Ninguno, func() { sa.MoverCategoria(k, 1) }),
		ui.NuevoSeparadorMenu(), borrar)
	m.Rotulo = t.T("category.actions", i18n.Vars{"name": k.Nombre})
	sa.menuCat = m
	m.Mostrar(disparador)
}

// RenombrarCategoria es `renameCategory`.
func (sa *Sala) RenombrarCategoria(k Categoria) {
	sa.preguntar(sa.P.T.T("category.renamePrompt", nil), k.Nombre, func(nombre string) {
		if nombre == "" || nombre == k.Nombre {
			return
		}
		sa.cambiarCategoria(k.ID, func(x *Categoria) { x.Nombre = nombre }, func(x *Categoria) { x.Nombre = k.Nombre },
			api.RoomsCategoryPatch{Name: &nombre})
	})
}

// categoriasEnOrden son las categorías por su orden y, a igualdad, por nombre.
func categoriasEnOrden(ks []Categoria) []Categoria {
	orden := slices.Clone(ks)
	slices.SortStableFunc(orden, func(a, b Categoria) int {
		return cmp.Or(cmp.Compare(a.Orden, b.Orden), strings.Compare(a.Nombre, b.Nombre))
	})
	return orden
}

// MoverCategoria es `moveCategory`, el camino de teclado de reordenar: la pone en el
// puesto de la de al lado.
func (sa *Sala) MoverCategoria(k Categoria, paso int) {
	orden := categoriasEnOrden(sa.P.Lateral.Categorias)
	j := slices.IndexFunc(orden, func(x Categoria) bool { return x.ID == k.ID }) + paso
	if j < 0 || j >= len(orden) || j-paso < 0 {
		return
	}
	sa.ReordenarCategoria(k.ID, orden[j].ID)
}

// ReordenarCategoria es `reorderCategoryBefore`, lo que hace soltar una categoría sobre
// otra: la saca de su puesto, la mete en el de la de destino y renumera todas desde
// cero, guardando solo las que cambian. Si una falla, vuelve el orden de antes.
func (sa *Sala) ReordenarCategoria(arrastrada, destino string) {
	l := sa.P.Lateral
	orden := categoriasEnOrden(l.Categorias)
	i := slices.IndexFunc(orden, func(x Categoria) bool { return x.ID == arrastrada })
	j := slices.IndexFunc(orden, func(x Categoria) bool { return x.ID == destino })
	if i < 0 || j < 0 || i == j {
		return
	}
	k := orden[i]
	orden = slices.Insert(slices.Delete(orden, i, i+1), j, k)
	antes := slices.Clone(l.Categorias)
	type cambio struct {
		id    string
		orden int
	}
	var cambios []cambio
	for n := range orden {
		if orden[n].Orden != n {
			orden[n].Orden = n
			cambios = append(cambios, cambio{orden[n].ID, n})
		}
	}
	l.Categorias = orden
	sa.P.Refrescar()
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		for _, c := range cambios {
			if err := sa.S.UpdateCategory(ctx, c.id, api.RoomsCategoryPatch{SortOrder: &c.orden}); err != nil {
				return struct{}{}, err
			}
		}
		return struct{}{}, nil
	}, func(_ struct{}, err error) {
		if err != nil {
			l.Categorias = antes
			sa.P.Refrescar()
		}
	})
}

// PedirBorrarCategoria es el `confirmar` de `removeCategory`.
func (sa *Sala) PedirBorrarCategoria(k Categoria) {
	t := sa.P.T
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if lienzo == nil {
		return
	}
	var d *ui.Dialogo
	cuerpo := ui.NuevoParrafo(t.T("category.confirmDelete", i18n.Vars{"name": k.Nombre}), tema.TextoSM, ui.Normal, "text",
		tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	d = ui.Confirmacion(t.T("category.delete", nil), t.T("action.cancel", nil), t.T("category.delete", nil), true,
		cuerpo, func() { d.Cerrar() }, func() {
			d.Cerrar()
			sa.BorrarCategoria(k)
		})
	d.RotuloCerrar = t.T("action.close", nil)
	sa.pregunta = d
	d.Mostrar(lienzo)
}

// BorrarCategoria es `removeCategory`: sale ya y sus canales vuelven a su sección; si
// el servicio dice que no, vuelve todo.
func (sa *Sala) BorrarCategoria(k Categoria) {
	l := sa.P.Lateral
	cats, canales := slices.Clone(l.Categorias), slices.Clone(sa.canales)
	l.Categorias = slices.DeleteFunc(l.Categorias, func(x Categoria) bool { return x.ID == k.ID })
	for i := range sa.canales {
		if sa.canales[i].CategoryID == k.ID {
			sa.canales[i].CategoryID = ""
		}
	}
	sa.pintarCanales()
	sa.P.Refrescar()
	pedir(sa, func(ctx context.Context) (struct{}, error) { return struct{}{}, sa.S.DeleteCategory(ctx, k.ID) },
		func(_ struct{}, err error) {
			if err != nil {
				l.Categorias, sa.canales = cats, canales
				sa.pintarCanales()
				sa.P.Refrescar()
			}
		})
}

// SoltarCanal es `dropChannelOnGroup`: soltado en una categoría, va a ella; en una
// sección por defecto, vuelve a la suya, y en «Favoritos» además se marca como tal.
func (sa *Sala) SoltarCanal(c Canal, s Seccion) {
	if s.Categoria != nil {
		sa.MoverA(c, s.Categoria.ID)
		return
	}
	sa.MoverA(c, "")
	if s.Clave == ClaveFavoritos && !c.Favorito {
		sa.Favorito(c)
	}
}

// PonerAviso es `setNotifyLevel`: «nada» es también silenciarla, y la fila se atenúa.
func (sa *Sala) PonerAviso(c Canal, n Aviso) {
	if c.Nivel == n {
		return
	}
	poner := func(a Aviso) func(*api.RoomsChannel) {
		return func(x *api.RoomsChannel) { x.NotifyLevel, x.Muted = nivelesAviso[a].api, a == AvisarNada }
	}
	sa.cambiarCanal(c.ID, poner(n), poner(c.Nivel),
		func(ctx context.Context) error { return sa.S.SetNotifyLevel(ctx, c.ID, nivelesAviso[n].api) })
}

// MoverA es `moveChannelToCategory`: "" la devuelve a su sección por defecto.
func (sa *Sala) MoverA(c Canal, categoria string) {
	if c.CategoriaID == categoria {
		return
	}
	sa.cambiarCanal(c.ID, func(x *api.RoomsChannel) { x.CategoryID = categoria },
		func(x *api.RoomsChannel) { x.CategoryID = c.CategoriaID },
		func(ctx context.Context) error { return sa.S.SetChannelCategory(ctx, c.ID, categoria) })
}

// PedirArchivar es el `ConfirmDialog` de archivar: destructivo para quien usa el canal,
// y dice cuál.
func (sa *Sala) PedirArchivar(c Canal) {
	t := sa.P.T
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if lienzo == nil {
		return
	}
	var d *ui.Dialogo
	cuerpo := ui.NuevoParrafo(t.T("channel.confirmArchive", i18n.Vars{"name": c.Nombre}), tema.TextoSM, ui.Normal, "text",
		tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	d = ui.Confirmacion(t.T("channel.archive", nil), t.T("action.cancel", nil), t.T("channel.archive", nil), true,
		cuerpo, func() { d.Cerrar() }, func() {
			d.Cerrar()
			sa.Archivar(c)
		})
	d.RotuloCerrar = t.T("action.close", nil)
	d.Mostrar(lienzo)
}

// Archivar es `archiveChannel`: sale del carril ya y vuelve si el servicio dice que no.
// Si era el abierto se abre el primero que quede.
//
// ponytail: la web deja la vista sin canal; aquí no hay vista sin canal con la lista
// llena, y abrir el primero es lo que hace la carga inicial.
func (sa *Sala) Archivar(c Canal) {
	antes := slices.Clone(sa.canales)
	sa.canales = slices.DeleteFunc(sa.canales, func(x api.RoomsChannel) bool { return x.ID == c.ID })
	sa.pintarCanales()
	if c.ID == sa.abierto && len(sa.P.Lateral.Canales) > 0 {
		sa.Elegir(sa.P.Lateral.Canales[0])
	}
	sa.P.Refrescar()
	pedir(sa, func(ctx context.Context) (struct{}, error) { return struct{}{}, sa.S.ArchiveChannel(ctx, c.ID) },
		func(_ struct{}, err error) {
			if err != nil {
				sa.canales = antes
				sa.pintarCanales()
				sa.P.Refrescar()
			}
		})
}

// PedirSalir es «Salir del canal» de los menús: lo mismo que /leave, tras confirmarlo.
func (sa *Sala) PedirSalir(c Canal) {
	t := sa.P.T
	sa.confirmar(t.T("channel.confirmLeave", i18n.Vars{"name": c.Nombre}), t.T("channel.leave", nil), true,
		func() { sa.SalirDe(c.ID) })
}

// puedeBorrar dice si se ofrece «Borrar canal»: a quien administra el equipo (no en
// una conversación de otra organización) o el canal —eso solo se sabe del abierto,
// por su roster—. Un directo nunca: lo suyo es «Borrar chat». La verja de verdad es
// la del servicio.
func (sa *Sala) puedeBorrar(c Canal) bool {
	if c.Clase == Directo {
		return false
	}
	if sa.adminEquipo && !c.Externo {
		return true
	}
	return c.ID == sa.abierto && slices.ContainsFunc(sa.roster, func(m Miembro) bool { return m.ID == sa.Yo && m.Admin })
}

// PedirBorrarCanal confirma «Borrar canal» (para todos) o, en un directo, «Borrar
// chat» (solo para ti), y lo hace.
func (sa *Sala) PedirBorrarCanal(c Canal) {
	t := sa.P.T
	mensaje, accion := t.T("channel.confirmDelete", i18n.Vars{"name": c.Nombre}), t.T("channel.delete", nil)
	if c.Clase == Directo {
		mensaje, accion = t.T("dm.confirmDelete", i18n.Vars{"name": c.Nombre}), t.T("dm.delete", nil)
	}
	sa.confirmar(mensaje, accion, true, func() { sa.BorrarCanal(c) })
}

// BorrarCanal borra el canal o, en un directo, lo oculta solo para ti: sale del carril
// ya y vuelve, con su aviso, si el servicio dice que no.
func (sa *Sala) BorrarCanal(c Canal) {
	directo := c.Clase == Directo
	deshacer := sa.quitarCanal(c.ID)
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		if directo {
			return struct{}{}, sa.S.HideDirect(ctx, c.ID)
		}
		return struct{}{}, sa.S.DeleteChannel(ctx, c.ID)
	}, func(_ struct{}, err error) {
		if err == nil {
			sa.olvidarCanal(c.ID)
			return
		}
		deshacer()
		clave := "channel.deleteFailed"
		if directo {
			clave = "dm.deleteFailed"
		}
		sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T(clave, nil))
	})
}

// ---- Mensajes: el efecto de `activeId` ----

// Elegir abre un canal: carga su final, marca el separador de no leídos con el
// contador que tenía AL ABRIRLO y lo da por leído.
func (sa *Sala) Elegir(c Canal) {
	cuantos := sa.pend[c.ID].Unread
	sa.abrir(c)
	delete(sa.pend, c.ID)
	sa.pintarCanales()
	sa.P.Refrescar()
	sa.cargarMensajes(c.ID, cuantos)
	sa.darPorLeido(c.ID)
}

// abrir es lo común a elegir un canal y a saltar a un mensaje suyo.
//
// El panel de la derecha se queda abierto al cambiar de canal, como en la web (el
// estado del panel no depende del canal); el de fijados se rehace con los del nuevo.
func (sa *Sala) abrir(c Canal) {
	cambia := c.ID != sa.abierto
	if cambia {
		sa.cancelarAdjuntos()
	}
	sa.abierto, sa.noLeidoAbierto, sa.viendoHistorial = c.ID, false, false
	if cambia && sa.panel == PanelFijados && sa.lista != nil {
		sa.lista.Subtitulo = "#" + c.Nombre
		defer sa.cargarLista()
	}
	sa.P.Canal.ViendoHistorial = false
	sa.P.Canal.Escribiendo = sa.nombresEscribiendo()
	sa.P.Canal.Historial.EditandoID = ""
	// `isTeamAdmin && !active.external`: el tema lo edita quien administra el equipo, y
	// no en una conversación de otra organización.
	cab := sa.P.Canal.Cabecera
	cab.PuedeEditarTema, cab.EditandoTema = sa.adminEquipo && c.Clase != Directo && !c.Externo, false
	sa.prepararReunion(c)
	sa.P.Abrir(c)
	sa.cargarFijados(c.ID)
	if cambia {
		sa.soltarSeleccion()
		// Abrir el canal que está llamando es darse por enterado: ya lo cuenta su franja.
		if c.ID == sa.entrante.CanalID {
			sa.retirarEntrante()
		}
		sa.abrirLlamadaActiva()
		sa.abrirVisto()
		sa.cargarRoster(c)
		sa.restaurar(ambito{canal: c.ID}, sa.P.Canal.Compositor)
	}
}

func (sa *Sala) darPorLeido(canal string) {
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.MarkRead(ctx, canal)
	}, func(struct{}, error) {})
}

func (sa *Sala) cargarMensajes(canal string, noLeidos int) {
	if canal == "" {
		return
	}
	sa.vista++
	vista := sa.vista
	h := sa.P.Canal.Historial
	h.Estado, h.Mensajes, h.IndiceNoLeidos, h.HayAnteriores = Cargando, nil, -1, false
	sa.separador = ""
	// Otro separador: «Saltar a no leído» vuelve a ofrecerse (el `setJumpUsed(false)`
	// al cambiar `unreadDividerId`).
	h.SaltoUsado = false
	h.Refresh()
	pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
		return sa.S.Messages(ctx, canal, time.Time{}, PorPagina)
	}, func(ms []api.RoomsMessage, err error) {
		if vista != sa.vista {
			return
		}
		if err != nil {
			h.Estado = estadoDe(err)
			h.Refresh()
			return
		}
		sa.mensajes = ms
		sa.pintarMensajes()
		h.HayAnteriores = len(ms) >= PorPagina // heurística de la web: página llena, hay más
		// El separador se ancla al MENSAJE (`unreadDividerId`), no a su posición: lo que
		// entre arriba o abajo después no lo mueve.
		sa.separador = ""
		if i := IndiceSeparadorNoLeidos(noLeidos, len(sa.mensajes)); i >= 0 {
			sa.separador = sa.mensajes[i].ID
		}
		sa.pintarMensajes()
		h.Refresh()
	})
}

// RecargarMensajes recarga los mensajes del canal abierto (p. ej. al verificar cifrado).
func (sa *Sala) RecargarMensajes() {
	sa.recargarMensajes()
}

// recargarMensajes trae otra vez el final del canal abierto SIN pasar por el
// esqueleto: es lo que pide una trama del tiempo real.
//
// ponytail: la web mete el mensaje de la trama en la lista; aquí se pide la página
// entera (una GET de 50 por trama). Se cambia por el `payload` de la trama cuando el
// volumen de un canal lo note.
func (sa *Sala) recargarMensajes() {
	canal, vista := sa.abierto, sa.vista
	if canal == "" || sa.viendoHistorial {
		return // viendo historial, el final no se trae solo: para eso está la barra
	}
	pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
		return sa.S.Messages(ctx, canal, time.Time{}, PorPagina)
	}, func(ms []api.RoomsMessage, err error) {
		if err != nil || vista != sa.vista {
			return
		}
		sa.mensajes = unirPaginas(sa.mensajes, ms)
		sa.recortarAbajo()
		sa.pintarMensajes()
		sa.P.Canal.Historial.Refresh()
	})
}

// unirPaginas pone la página del final (`nuevos`) sobre lo que ya había: se conserva lo
// más viejo que la página, que se cargó hacia atrás, y lo demás lo manda la página
// (lo editado, lo borrado, lo nuevo).
func unirPaginas(antes, nuevos []api.RoomsMessage) []api.RoomsMessage {
	if len(nuevos) == 0 {
		return nuevos
	}
	desde := nuevos[0].CreatedAt
	out := make([]api.RoomsMessage, 0, len(antes)+len(nuevos))
	for _, m := range antes {
		if m.CreatedAt.Before(desde) {
			out = append(out, m)
		}
	}
	return append(out, nuevos...)
}

// CargarAnteriores es `loadOlder`: pide la página de antes del mensaje más viejo y la
// pone arriba sin repetir ninguno. Menos de una página es que ya no hay más; un fallo
// se reintenta solo al volver a subir.
func (sa *Sala) CargarAnteriores() {
	h := sa.P.Canal.Historial
	if sa.abierto == "" || len(sa.mensajes) == 0 || !h.HayAnteriores || h.CargandoAnteriores {
		return
	}
	canal, vista, antes := sa.abierto, sa.vista, sa.mensajes[0].CreatedAt
	h.CargandoAnteriores = true
	h.Refresh()
	pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
		return sa.S.Messages(ctx, canal, antes, PorPagina)
	}, func(ms []api.RoomsMessage, err error) {
		if vista != sa.vista {
			return
		}
		h.CargandoAnteriores = false
		if err == nil {
			h.HayAnteriores = len(ms) >= PorPagina
			vistos := map[string]bool{}
			for _, m := range sa.mensajes {
				vistos[m.ID] = true
			}
			nuevos := slices.DeleteFunc(ms, func(m api.RoomsMessage) bool { return vistos[m.ID] })
			sa.mensajes = append(nuevos, sa.mensajes...)
			sa.pintarMensajes()
		}
		h.Refresh()
	})
}

func (sa *Sala) pintarMensajes() {
	h := sa.P.Canal.Historial
	h.Mensajes = h.Mensajes[:0]
	h.UltimaLlamadaID = ""
	h.IndiceNoLeidos = -1
	for i, m := range sa.mensajes {
		if m.ID == sa.separador && sa.separador != "" {
			h.IndiceNoLeidos = i
		}
		h.Mensajes = append(h.Mensajes, sa.mensajeDe(m))
		if m.Type == "call" {
			h.UltimaLlamadaID = m.ID
		}
	}
	if !sa.viendoHistorial {
		h.Mensajes = sa.sinConfirmar(h.Mensajes, sa.abierto, "")
	}
	sa.ponerVisto(h.Mensajes)
	h.Estado = Listo
	if len(h.Mensajes) == 0 {
		h.Estado = Vacio
	}
	h.Inicio = sa.inicioCanal()
	sa.ponerVoz()
	sa.pintarLote() // puede faltar algo de lo elegido: lo ha borrado otra persona
}

// inicioCanal es el `<InicioDelCanal>` que ChatApp pasa a MessageView: el canal abierto,
// quién lo creó según el roster y las acciones que quien mira puede usar.
func (sa *Sala) inicioCanal() *InicioCanal {
	c := sa.P.Canal.Cabecera.Canal
	if c.ID == "" {
		return nil
	}
	in := &InicioCanal{Canal: c, Yo: sa.Yo}
	if i := slices.IndexFunc(sa.roster, func(m Miembro) bool { return m.ID == c.CreadoPor }); i >= 0 && c.CreadoPor != "" {
		in.NombreCreador = sa.roster[i].Nombre
	}
	if c.Clase != Directo && sa.gestiona() {
		in.AlAnadirPersonas = sa.AnadirPersonas
	}
	if sa.P.Canal.Cabecera.PuedeEditarTema {
		in.AlEditarTema = sa.EditarTema
	}
	return in
}

// AnadirPersonas es «Añadir personas» del inicio del canal: el panel de personas ya en
// la vista de añadir, sin el segundo clic.
func (sa *Sala) AnadirPersonas() {
	sa.abrirMiembros()
	if sa.miembros != nil {
		sa.miembros.CambiarModo(true)
	}
}

// mensajeDe es `toChatMessage`. Una tarjeta de llamada con el cuerpo vacío es «inició
// una llamada»; con un entero, «llamada finalizada» y el entero son sus segundos
// (`callEndedSeconds`).
func (sa *Sala) mensajeDe(m api.RoomsMessage) Mensaje {
	nombre := m.AuthorName
	if nombre == "" {
		nombre = m.AuthorSub
	}
	out := Mensaje{
		ID: m.ID, CanalID: m.ChannelID, Autor: Autor{ID: m.AuthorSub, Nombre: nombre, Bot: m.IsBot},
		Cuerpo: m.Body, Creado: m.CreatedAt.Local(), Editado: m.EditedAt != nil,
		Respuestas: m.ReplyCount,
		Siguiendo:  m.ParentID == nil && sa.sigue(m.ID),
		Mio:        sa.Yo != "" && m.AuthorSub == sa.Yo,
	}
	if m.LastReplyAt != nil {
		out.UltimaRespuesta = m.LastReplyAt.Local()
	}
	for _, p := range m.ThreadParticipants {
		out.Participantes = append(out.Participantes, cmp.Or(p.Name, p.Sub))
	}
	if m.ParentID != nil && m.AlsoInChannel {
		out.RaizHilo = *m.ParentID
	}
	if label := sa.seguridadMensaje(m); label != "" {
		out.Cuerpo = label + "\n" + out.Cuerpo
	}
	switch m.Priority {
	case "important":
		out.Prioridad = Importante
	case "urgent":
		out.Prioridad = Urgente
	}
	out.PideAcuse, out.Acuses, out.Acusado = m.RequiresAck, m.AckCount, m.Acked
	out.Tarjeta = tarjetaDe(m.Card, sa.Yo)
	out.Adjuntos = adjuntosDe(m.Attachments)
	if m.Type == "call" {
		out.Tipo = Llamada
		if s, err := strconv.Atoi(strings.TrimSpace(m.Body)); err == nil && s >= 0 {
			out.Terminada, out.Segundos = true, s
		}
	}
	for _, sub := range m.Mentions {
		nombre := sub // `memberNames?.[s] ?? s`
		if i := slices.IndexFunc(sa.roster, func(x Miembro) bool { return x.ID == sub }); i >= 0 {
			nombre = sa.roster[i].Nombre
		}
		out.Menciones = append(out.Menciones, nombre)
	}
	// De una persona bloqueada: plegado. Se queda quién y cuándo; el contenido no
	// se enseña hasta que se pide («Mostrar», debajo).
	if out.Tipo != Llamada && sa.plegado(m.AuthorSub, m.ID) {
		out.Cuerpo, out.Menciones, out.Adjuntos = sa.P.T.T("block.folded", nil), nil, nil
		out.Tarjeta, out.Plegado = nil, true
	}
	for _, r := range m.Reactions {
		out.Reacciones = append(out.Reacciones, Reaccion{
			Emoji: r.Emoji, Veces: r.Count, Mia: slices.Contains(r.Subs, sa.Yo),
			Quien: QuienReacciono(sa.P.T, sa.P.Locale, r.Emoji, r.Subs, sa.nombresRoster()),
		})
	}
	return out
}

// Enviar publica lo escrito en el canal abierto con sus @menciones y las opciones de
// la caja (prioridad, acuse), o lo PROGRAMA si la caja tiene hora. La caja se vacía YA y
// el mensaje se ve ya, sin esperar al servicio (porenviar.go).
func (sa *Sala) Enviar(texto string) {
	canal := sa.abierto
	if canal == "" || (strings.TrimSpace(texto) == "" && len(sa.P.Canal.Compositor.Subidos()) == 0) {
		return
	}
	if MencionaATodos(texto) && len(sa.roster) >= UmbralAvisoMasivo {
		sa.confirmarATodos(func() { sa.enviar(canal, texto) })
		return
	}
	sa.enviar(canal, texto)
}

// enviar es `sendBody` ya confirmado.
func (sa *Sala) enviar(canal, texto string) {
	c := sa.P.Canal.Compositor
	o := api.RoomsSend{Mentions: MencionesEn(texto, sa.roster), Priority: prioridadAPI[c.Prioridad], RequiresAck: c.Acuse && sa.puede(AccionPedirAcuse)}
	adjuntos := c.Subidos()
	for _, a := range adjuntos {
		o.FileIDs = append(o.FileIDs, a.FileID)
	}
	cuando := c.ProgramarA
	if !sa.puede(AccionProgramar) {
		cuando = time.Time{}
	}
	c.Vaciar()
	if !cuando.IsZero() {
		sa.programar(canal, texto, o.FileIDs, cuando)
		return
	}
	if sa.viendoHistorial {
		sa.IrAlFinal() // lo que se escribe va al final del canal: se vuelve a él para verlo
	}
	sa.mandar(canal, "", texto, adjuntos, o)
}

// anadirEnviado enseña en el canal abierto lo que el servicio acaba de confirmar, si no
// llegó ya por el tiempo real. Con el canal aún cargando no: `mensajes` es todavía lo de
// antes, y lo trae la propia carga.
func (sa *Sala) anadirEnviado(m api.RoomsMessage) {
	if e := sa.P.Canal.Historial.Estado; e != Listo && e != Vacio {
		return
	}
	if !slices.ContainsFunc(sa.mensajes, func(x api.RoomsMessage) bool { return x.ID == m.ID }) {
		sa.mensajes = append(sa.mensajes, m)
		sa.recortarAbajo()
	}
	sa.pintarMensajes()
	sa.P.Canal.Historial.Refresh()
}

// recortarAbajo es `capAtBottom` de la web: deja los mensajes cargados en TopeHistorial
// quitando los más viejos, y solo con la vista abajo, porque recortar mientras se lee lo
// de arriba movería el contenido bajo los ojos. Lo recortado sigue en el servidor, así
// que vuelve a haber anteriores aunque el canal estuviera agotado.
//
// Faltaba: el tope estaba declarado y nadie lo aplicaba, y un canal abierto con mensajes
// llegando crecía sin fin (585 en el banco tras 400 mensajes), con cada repintado más
// caro que el anterior.
func (sa *Sala) recortarAbajo() {
	h := sa.P.Canal.Historial
	if len(sa.mensajes) <= TopeHistorial || !h.Abajo() {
		return
	}
	sa.mensajes = slices.Clone(sa.mensajes[len(sa.mensajes)-TopeHistorial:])
	h.HayAnteriores = true
}

// Reaccionar pone o quita la reacción de quien mira: la suya se conmuta.
func (sa *Sala) Reaccionar(m Mensaje, emoji string) {
	poner := !slices.ContainsFunc(m.Reacciones, func(r Reaccion) bool { return r.Emoji == emoji && r.Mia })
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.React(ctx, m.ID, emoji, poner)
	}, func(_ struct{}, err error) {
		if err == nil {
			sa.recargarMensajes()
		}
	})
}

// ---- Tiempo real: `connectRealtime` ----

// escuchar (re)abre el WebSocket suscrito a todos los canales conocidos. Cuando se
// cae, espera y vuelve a abrir con respaldo exponencial, como la web.
func (sa *Sala) escuchar() {
	if sa.pararEscucha != nil {
		sa.pararEscucha()
	}
	ids := make([]string, 0, len(sa.canales))
	for _, c := range sa.canales {
		ids = append(ids, c.ID)
	}
	ctx, cancelar := context.WithCancel(sa.ctx)
	var pararEspera func()
	sa.pararEscucha = func() {
		cancelar()
		if pararEspera != nil {
			pararEspera()
		}
	}
	var abrir func()
	abrir = func() {
		sa.Lanzar(func() {
			err := sa.S.Listen(ctx, ids, func(ev api.RoomsEvent) {
				fyne.Do(func() { sa.alLlegar(ev) })
			})
			fyne.Do(func() {
				if ctx.Err() != nil || err == nil {
					return
				}
				sa.ponerConexion(false)
				sa.espera = min(max(2*sa.espera, ReconectarBase), ReconectarTope)
				// Tras el corte se relee también la pausa: pudo cambiar mientras tanto.
				pararEspera = sa.Esperar(sa.espera, func() {
					sa.cargarPausa()
					abrir()
				})
			})
		})
	}
	abrir()
}

// ---- Borradores: lo escrito y no enviado, por canal o por hilo ----

// ambito es de dónde es un borrador: el canal y, si es de un hilo, su raíz.
type ambito struct{ canal, raiz string }

// EsperaBorrador es el `SYNC_DELAY_MS` de `lib/drafts.ts`: una ráfaga de tecleo es UNA
// petición al servidor, no una por pulsación.
const EsperaBorrador = 1500 * time.Millisecond

// alTeclear es lo que hace la caja en cada cambio: el borrador de su ámbito y, en la
// del canal, `onTyping` si no está en blanco.
func (sa *Sala) alTeclear(a ambito, texto string) {
	if sa.restaurando {
		return
	}
	if a.raiz == "" && strings.TrimSpace(texto) != "" {
		sa.Escribiendo()
	}
	sa.guardarBorrador(a, texto)
}

// guardarBorrador apunta lo escrito —en blanco lo quita—, pone al día la cuenta del
// carril y lo sube al servidor tras la espera. Un fallo no importa: la copia de aquí
// sigue y el siguiente guardado reintenta.
func (sa *Sala) guardarBorrador(a ambito, texto string) {
	if a.canal == "" {
		return
	}
	antes, habia := sa.borradores[a]
	if strings.TrimSpace(texto) == "" {
		if !habia {
			return
		}
		delete(sa.borradores, a)
	} else {
		if antes == texto {
			return
		}
		sa.borradores[a] = texto
	}
	sa.contarBorradores()
	if parar := sa.subidas[a]; parar != nil {
		parar()
	}
	sa.subidas[a] = sa.Esperar(EsperaBorrador, func() {
		delete(sa.subidas, a)
		sa.Lanzar(func() { _ = sa.S.PutDraft(sa.ctx, a.canal, a.raiz, texto) })
	})
}

// restaurar pone en la caja el borrador de su ámbito, o la vacía, sin que cuente como
// escribir.
func (sa *Sala) restaurar(a ambito, c *Compositor) {
	sa.restaurando = true
	defer func() { sa.restaurando = false }()
	// Las opciones de envío son de la caja de ESTE canal: la web remonta el compositor
	// al cambiar de ámbito y se van con él.
	c.QuitarOpciones()
	if texto := sa.borradores[a]; texto != "" {
		c.PonerTexto(texto)
		return
	}
	c.Vaciar()
}

// cargarBorradores trae los del servidor al arrancar: es lo que hace que lo empezado
// en otro dispositivo siga ahí. Lo que ya se haya escrito aquí manda.
func (sa *Sala) cargarBorradores() {
	pedir(sa, sa.S.Drafts, func(ds []api.RoomsDraft, err error) {
		if err != nil {
			return
		}
		for _, d := range ds {
			a := ambito{canal: d.ChannelID}
			if d.ParentID != nil {
				a.raiz = *d.ParentID
			}
			if _, hay := sa.borradores[a]; !hay && strings.TrimSpace(d.Body) != "" {
				sa.borradores[a] = d.Body
			}
		}
		sa.contarBorradores()
		if c := sa.P.Canal.Compositor; c.Texto() == "" {
			sa.restaurar(ambito{canal: sa.abierto}, c)
		}
	})
}

// contarBorradores lleva la cuenta al carril —la fila «Borradores» sale con uno— y
// repinta el panel si está abierto.
func (sa *Sala) contarBorradores() {
	if l := sa.P.Lateral; l.Borradores != len(sa.borradores) {
		l.Borradores = len(sa.borradores)
		sa.P.Refrescar()
	}
	if sa.panel == PanelBorradores && sa.lista != nil {
		sa.lista.Borradores = sa.listaBorradores()
		sa.lista.Refresh()
	}
}

// listaBorradores son los borradores para el panel, del canal por nombre y los de un
// hilo detrás de los del canal.
func (sa *Sala) listaBorradores() []Borrador {
	out := make([]Borrador, 0, len(sa.borradores))
	for a, texto := range sa.borradores {
		out = append(out, Borrador{Canal: a.canal, Raiz: a.raiz, Texto: texto})
	}
	nombres := sa.nombresDeCanal()
	slices.SortFunc(out, func(x, y Borrador) int {
		return cmp.Or(strings.Compare(nombres[x.Canal], nombres[y.Canal]), strings.Compare(x.Canal, y.Canal),
			strings.Compare(x.Raiz, y.Raiz))
	})
	return out
}

// IrABorrador es `goToDraft`: al canal y, si era de un hilo, al hilo, donde la caja
// ya trae el texto.
//
// ponytail: del borrador de un hilo solo se sabe la raíz; si no está en la ventana
// cargada del canal se pide el hilo, que es una lectura más, como en la web.
func (sa *Sala) IrABorrador(b Borrador) {
	sa.cerrarDerecho()
	if b.Canal != sa.abierto {
		if i := slices.IndexFunc(sa.P.Lateral.Canales, func(c Canal) bool { return c.ID == b.Canal }); i >= 0 {
			sa.Elegir(sa.P.Lateral.Canales[i])
		}
	}
	if b.Raiz == "" {
		return
	}
	if i := slices.IndexFunc(sa.P.Canal.Historial.Mensajes, func(m Mensaje) bool { return m.ID == b.Raiz }); i >= 0 {
		sa.AbrirHilo(sa.P.Canal.Historial.Mensajes[i])
		return
	}
	pedir(sa, func(ctx context.Context) (api.RoomsThread, error) { return sa.S.Thread(ctx, b.Raiz) },
		func(h api.RoomsThread, err error) {
			if err != nil {
				sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T("thread.loadFailed", nil))
				return
			}
			sa.AbrirHilo(sa.mensajeDe(h.Root))
		})
}

// DescartarBorrador es `discardDraft`: fuera de aquí y del servidor; si era el de la
// caja abierta, la caja se vacía.
func (sa *Sala) DescartarBorrador(b Borrador) {
	a := ambito{b.Canal, b.Raiz}
	sa.guardarBorrador(a, "")
	switch {
	case b.Raiz == "" && b.Canal == sa.abierto:
		sa.restaurar(a, sa.P.Canal.Compositor)
	case b.Raiz != "" && b.Raiz == sa.raizHilo && sa.hilo != nil:
		sa.restaurar(a, sa.hilo.Compositor)
	}
}

// EsperaEscribiendo es el `3000` de `onTyping`: como mucho un aviso cada 3 s.
const EsperaEscribiendo = 3 * time.Second

// Escribiendo es `onTyping`: avisa a los demás de que se escribe en el canal abierto,
// una vez cada 3 s como mucho. Es efímero, y un fallo no importa.
func (sa *Sala) Escribiendo() {
	ahora := sa.ahora()
	if sa.abierto == "" || ahora.Sub(sa.avisoEscribiendo) < EsperaEscribiendo {
		return
	}
	sa.avisoEscribiendo = ahora
	canal := sa.abierto
	sa.Lanzar(func() { _ = sa.S.Typing(sa.ctx, canal) })
}

// avisaAlWidget dice qué tramas del vivo pueden cambiar lo que enseña el widget de
// Rooms: un mensaje (o su baja), un cambio de canal y `ready`, que también llega al
// RECONECTAR: lo que pasó durante el corte (mensajes, pendientes) no ha llegado como
// trama, y Rooms no usa offline.Monitor, así que el Online de la suite no le avisa.
func avisaAlWidget(tipo string) bool {
	return tipo == api.RoomsReady || tipo == "message" || tipo == "message_deleted" || strings.HasPrefix(tipo, "channel_")
}

// ponerConexion apunta si el tiempo real está abierto. Caído, tu presencia se enseña como
// «Sin conexión»: el Hub ya no la recibe. Al volver se pide lo que llegó mientras tanto, que
// ninguna trama va a repetir.
func (sa *Sala) ponerConexion(abierta bool) {
	l := sa.P.Lateral
	if l.SinTiempoReal == !abierta {
		return
	}
	l.SinTiempoReal = !abierta
	sa.P.Refrescar()
	if abierta {
		sa.recargarMensajes()
		sa.refrescarPendientes()
	}
}

// alLlegar reparte una trama: lo del canal abierto recarga su final; lo de otro
// canal, los contadores; y «escribiendo» apunta el nombre durante 5 s.
func (sa *Sala) alLlegar(ev api.RoomsEvent) {
	sa.chatDeLaLlamada(ev)
	if sa.AlCambiarDatos != nil && avisaAlWidget(ev.Type) {
		sa.AlCambiarDatos()
	}
	switch ev.Type {
	case api.RoomsReady:
		sa.espera = 0
		sa.ponerConexion(true)
	case "message", "message_edited", "message_deleted", "reaction", "call_started", "call_ended":
		if ev.Type == "message" {
			sa.subirSeguido(ev.Payload)
			sa.sonarSiToca(ev)
		}
		if ev.Type == "call_started" || ev.Type == "call_ended" {
			sa.alEmpezarOAcabarLlamada(ev.ChannelID, ev.Type == "call_started")
			sa.alLlamadaEntrante(ev.ChannelID, ev.Type == "call_started")
		}
		if sa.raizHilo != "" {
			sa.cargarHilo(false)
		}
		if ev.ChannelID == sa.abierto {
			sa.recargarMensajes()
			if ev.Type == "message" {
				sa.borrarEscribiendo(ev.ChannelID, ev.Subject)
				sa.contarNoVisto(ev.Payload)
			}
			return
		}
		if ev.Type == "message" {
			sa.refrescarPendientes()
		}
	case "channel_member_removed":
		sa.alQuitarMiembro(ev)
	case "channel_deleted":
		// Lo ha borrado quien lo administra: fuera del carril y sin texto descifrado.
		sa.quitarCanal(ev.ChannelID)
		sa.olvidarCanal(ev.ChannelID)
	case "channel_made_private":
		sa.alHacersePrivado(ev.ChannelID)
	case "typing":
		sa.alEscribir(ev)
	}
}

// alEscribir apunta a quien escribe durante VidaEscribiendo; una trama nueva de la
// misma persona alarga el plazo en vez de sumar otro temporizador.
func (sa *Sala) alEscribir(ev api.RoomsEvent) {
	if ev.Subject == "" || ev.Subject == sa.Yo {
		return
	}
	nombre := ev.Name
	if nombre == "" {
		nombre = ev.Subject
	}
	if sa.escribiendo[ev.ChannelID] == nil {
		sa.escribiendo[ev.ChannelID] = map[string]string{}
	}
	sa.escribiendo[ev.ChannelID][ev.Subject] = nombre
	clave := ev.ChannelID + ":" + ev.Subject
	if parar := sa.caducan[clave]; parar != nil {
		parar()
	}
	canal, sub := ev.ChannelID, ev.Subject
	sa.caducan[clave] = sa.Esperar(VidaEscribiendo, func() { sa.borrarEscribiendo(canal, sub) })
	sa.pintarEscribiendo()
}

// alQuitarMiembro cierra la conversación si la baja afecta a esta persona.
func (sa *Sala) alQuitarMiembro(ev api.RoomsEvent) {
	var member struct {
		Subject string `json:"subject"`
		Channel string `json:"channel_id"`
	}
	if json.Unmarshal(ev.Payload, &member) != nil || member.Subject == "" {
		return
	}
	if member.Subject == sa.Yo {
		channel := ev.ChannelID
		if member.Channel != "" {
			channel = member.Channel
		}
		if channel != "" {
			sa.quitarCanal(channel)
			sa.olvidarCanal(channel)
		}
	} else if ev.ChannelID == sa.abierto {
		sa.roster = slices.DeleteFunc(sa.roster, func(m Miembro) bool { return m.ID == member.Subject })
		sa.P.Canal.Cabecera.Miembros = len(sa.roster)
		sa.P.Canal.Cabecera.Refresh()
	}
}

func (sa *Sala) borrarEscribiendo(canal, sub string) {
	clave := canal + ":" + sub
	if parar := sa.caducan[clave]; parar != nil {
		parar()
		delete(sa.caducan, clave)
	}
	if _, hay := sa.escribiendo[canal][sub]; !hay {
		return
	}
	delete(sa.escribiendo[canal], sub)
	sa.pintarEscribiendo()
}

func (sa *Sala) pintarEscribiendo() {
	sa.P.Canal.Escribiendo = sa.nombresEscribiendo()
	sa.P.Canal.Refresh()
}

// nombresEscribiendo son los del canal abierto, en un orden estable.
func (sa *Sala) nombresEscribiendo() []string {
	out := make([]string, 0, len(sa.escribiendo[sa.abierto]))
	for _, n := range sa.escribiendo[sa.abierto] {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// ---- El hilo: `openThread`, `handleSendReply` y `toggleFollow` ----

// AbrirHilo abre el panel con la raíz y el esqueleto, y lo rellena con lo que conteste
// el servicio. El hilo y los demás paneles de la derecha se excluyen.
func (sa *Sala) AbrirHilo(m Mensaje) {
	if m.Enviando || m.Fallido {
		return // solo mensajes que ya están en el servidor
	}
	if m.RaizHilo != "" {
		m = sa.raizDe(m)
	}
	if sa.panel != "" {
		sa.lista, sa.panel, sa.miembros = nil, "", nil
		sa.P.Canal.Cabecera.Panel = ""
		sa.P.Canal.Cabecera.Refresh()
		sa.soltarHilos()
	}
	sa.verSeguido(m.ID)
	if sa.hilo == nil {
		h := NuevoPanelHilo(sa.P.T, sa.P.Locale)
		h.Cifrado = sa.conCifrado()
		h.AlCerrar = sa.CerrarHilo
		h.AlReintentar = func() { sa.cargarHilo(true) }
		h.AlSeguir = sa.SeguirHilo
		h.Compositor.AlEnviar = sa.Responder
		h.Compositor.AlCambiarTexto = func(s string) { sa.alTeclear(ambito{sa.canalHilo, sa.raizHilo}, s) }
		h.Compositor.AlEmoji = func() { sa.AbrirEmojis(h.Compositor.BotonEmoji(), h.Compositor.Insertar) }
		h.Compositor.Remotos = sa.P.Canal.Compositor.Remotos
		h.Compositor.Suyas, h.Compositor.ConCtrl = sa.P.Canal.Compositor.Suyas, sa.P.Canal.Compositor.ConCtrl
		h.Compositor.AlMas = func(d fyne.CanvasObject) { sa.mostrarMenuMas(sa.entradasDeEscribir(h.Compositor), d) }
		h.Extras = sa.extras
		h.Compositor.FormatoVisible = sa.P.Canal.Compositor.FormatoVisible
		h.Compositor.AlFormato = sa.guardarFormato
		h.AlReaccionar = func(m Mensaje, e string) {
			sa.anotarEmoji(e)
			sa.ReaccionarEnHilo(m, e)
		}
		h.AlEmojis = func(m Mensaje, d fyne.CanvasObject) {
			sa.AbrirEmojis(d, func(e string) { sa.ReaccionarEnHilo(m, e) })
		}
		h.Menu = sa.menuHiloDe
		h.AlGuardarEdicion = sa.GuardarEdicionHilo
		h.AlCancelarEdicion = sa.CancelarEdicionHilo
		sa.hilo = h
	}
	h := sa.hilo
	h.Compositor.Miembros = sa.roster
	sa.raizHilo, sa.canalHilo = m.ID, cmp.Or(m.CanalID, sa.abierto)
	sa.restaurar(ambito{sa.canalHilo, m.ID}, h.Compositor)
	h.Raiz, h.Respuestas, h.Siguiendo, h.EditandoID, h.TambienAlCanal = m, nil, false, "", false
	h.NombreCanal = sa.P.Canal.Cabecera.Canal.Nombre
	if n := sa.nombresDeCanal()[m.CanalID]; n != "" {
		h.NombreCanal = n // uno de «Hilos» puede ser de otro canal
	}
	sa.P.PonerDerecho(h)
	sa.cargarHilo(true)
}

// cargarHilo pide el hilo abierto. Con `esqueleto`, el panel enseña la carga mientras
// tanto; sin él —una trama del tiempo real— se queda como está hasta que llegue.
func (sa *Sala) cargarHilo(esqueleto bool) {
	raiz, h := sa.raizHilo, sa.hilo
	if raiz == "" {
		return
	}
	sa.vistaHilo++
	vista := sa.vistaHilo
	if esqueleto {
		h.Estado = Cargando
		h.Refresh()
	}
	pedir(sa, func(ctx context.Context) (api.RoomsThread, error) {
		return sa.S.Thread(ctx, raiz)
	}, func(hilo api.RoomsThread, err error) {
		if vista != sa.vistaHilo || raiz != sa.raizHilo {
			return
		}
		if err != nil {
			if esqueleto {
				h.Estado = Error
				h.Refresh()
			}
			return
		}
		cambia := sa.sigue(hilo.Root.ID) != hilo.Following
		sa.seguir[hilo.Root.ID] = hilo.Following // el dato del servidor, para el canal
		if cambia {
			sa.repintarSiguiendo()
		}
		h.Raiz, h.Siguiendo, h.Estado = sa.mensajeDe(hilo.Root), hilo.Following, Listo
		h.Respuestas = h.Respuestas[:0]
		sa.hiloIlegible = hilo.Root.EncryptionError
		for _, r := range hilo.Replies {
			h.Respuestas = append(h.Respuestas, sa.mensajeDe(r))
			sa.hiloIlegible = sa.hiloIlegible || r.EncryptionError
		}
		sa.enviosDelHilo()
		h.Refresh()
	})
}

// CerrarHilo es `closeThread`.
func (sa *Sala) CerrarHilo() {
	sa.raizHilo = ""
	sa.vistaHilo++
	sa.P.PonerDerecho(nil)
}

// raizDe es la raíz del hilo de una respuesta mandada «también al canal»: la del feed
// si está cargada y, si no, la propia respuesta con el id de la raíz, para que la caja
// y su borrador sean ya los del hilo correcto mientras llega lo del servicio.
func (sa *Sala) raizDe(m Mensaje) Mensaje {
	for _, r := range sa.mensajes {
		if r.ID == m.RaizHilo {
			return sa.mensajeDe(r)
		}
	}
	m.ID, m.RaizHilo, m.Respuestas = m.RaizHilo, "", 0
	return m
}

// Responder publica en el hilo abierto. Como en el canal, la caja se vacía y la respuesta se
// ve al momento.
func (sa *Sala) Responder(texto string) {
	raiz := sa.raizHilo
	if raiz == "" || strings.TrimSpace(texto) == "" {
		return
	}
	if MencionaATodos(texto) && len(sa.roster) >= UmbralAvisoMasivo {
		sa.confirmarATodos(func() { sa.responder(raiz, texto) })
		return
	}
	sa.responder(raiz, texto)
}

// responder es la respuesta ya confirmada.
func (sa *Sala) responder(raiz, texto string) {
	h := sa.hilo
	h.Compositor.Vaciar()
	o := api.RoomsSend{Mentions: MencionesEn(texto, sa.roster), AlsoInChannel: h.TambienAlCanal}
	// Como en la web, la casilla se desmarca tras cada envío: difundir es la excepción.
	h.PonerTambienAlCanal(false)
	sa.mandar(sa.canalHilo, raiz, texto, nil, o)
}

// SeguirHilo conmuta «Seguir»: se pinta ya y se deshace si el servicio dice que no.
func (sa *Sala) SeguirHilo() {
	if sa.raizHilo != "" {
		sa.AlternarSeguir(sa.raizHilo, sa.hilo.Siguiendo)
	}
}

// sigue dice si se sigue el hilo de un mensaje, de lo que se sabe: lo confirmado en
// esta sesión y, si no, la página cargada de «Hilos».
//
// ponytail: el mensaje del canal no trae `following`, así que un hilo seguido más
// viejo que esa página no enseña «Siguiendo» hasta que se abre. Como en la web.
func (sa *Sala) sigue(id string) bool {
	if v, ok := sa.seguir[id]; ok {
		return v
	}
	return slices.ContainsFunc(sa.seguidos, func(h api.RoomsThreadSummary) bool { return h.Root.ID == id })
}

// AlternarSeguir es `toggleFollow`: se apunta ya —en el canal y en el hilo si es el
// abierto—, se pide, y «Hilos» se recarga; si el servicio dice que no, se deshace.
func (sa *Sala) AlternarSeguir(id string, siguiendo bool) {
	poner := func(v bool) {
		sa.seguir[id] = v
		if sa.raizHilo == id && sa.hilo != nil {
			sa.hilo.Siguiendo = v
			sa.hilo.Refresh()
		}
		sa.repintarSiguiendo()
	}
	poner(!siguiendo)
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.Follow(ctx, id, !siguiendo)
	}, func(_ struct{}, err error) {
		if err != nil {
			poner(siguiendo)
			return
		}
		sa.cargarSeguidos()
	})
}

// ---- Fijados y guardados ----

// cargarFijados pide los fijados del canal abierto: el número de la chincheta de la
// cabecera y el «Fijar/Desfijar» del menú. Degrada a ninguno si falla, como la web.
func (sa *Sala) cargarFijados(canal string) {
	pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
		return sa.S.Pins(ctx, canal)
	}, func(ms []api.RoomsMessage, err error) {
		if err != nil || canal != sa.abierto {
			return
		}
		clear(sa.fijados)
		for _, m := range ms {
			sa.fijados[m.ID] = true
		}
		sa.P.Canal.Cabecera.Fijados = len(ms)
		sa.P.Canal.Cabecera.Refresh()
	})
}

// cargarGuardados pide los guardados de quien mira, para el «Guardar/Quitar» del menú.
//
// ponytail: solo la primera página (el servicio pagina con `next_before`); un mensaje
// guardado hace muchas páginas saldría como «Guardar». Se pagina cuando exista el
// panel de guardados, que es quien lo necesita entero.
func (sa *Sala) cargarGuardados() {
	pedir(sa, sa.S.Saved, func(ms []api.RoomsMessage, err error) {
		if err != nil {
			return
		}
		clear(sa.guardados)
		for _, m := range ms {
			sa.guardados[m.ID] = true
		}
	})
}

// ---- El «…» de un mensaje: `menuItems` de MessageView.tsx ----

// menuDe son las entradas del menú de un mensaje, en el orden de la web: fijar,
// guardar, seguir, copiar el texto, copiar el enlace, marcar como no leído y, en los
// propios, editar y borrar tras un separador. El hilo usa el mismo menú (menuHiloDe).
//
// Tras copiar el enlace van «Guardar en Notepads» y «Reenviar…»; y «Visto por», SOLO en
// los propios: saber quién ha leído lo que escribió otro no ayuda a trabajar y sí
// convierte el chat en un panel de control sobre los compañeros.
func (sa *Sala) menuDe(m Mensaje) []fyne.CanvasObject { return sa.menuMensaje(m, false) }

// menuHiloDe es el «…» de un mensaje del panel del hilo, raíz o respuesta: el mismo
// del canal (`entradasDelMenu` de AccionesDeMensaje.tsx) sin lo que es del canal y no
// del hilo —«Seguir mensaje», que ya está en la cabecera del panel, «Marcar como no
// leído» y «Visto por»—, y editando y borrando dentro del hilo.
func (sa *Sala) menuHiloDe(m Mensaje) []fyne.CanvasObject { return sa.menuMensaje(m, true) }

// menuMensaje construye el «…» de un mensaje del canal o, con `enHilo`, del hilo.
func (sa *Sala) menuMensaje(m Mensaje, enHilo bool) []fyne.CanvasObject {
	t := sa.P.T
	canal := sa.abierto
	if enHilo {
		canal = cmp.Or(m.CanalID, sa.canalHilo, sa.abierto)
	}
	fijado, guardado := sa.fijados[m.ID], sa.guardados[m.ID]
	fijar, guardar := t.T("message.pin", nil), t.T("action.save", nil)
	if fijado {
		fijar = t.T("message.unpin", nil)
	}
	if guardado {
		guardar = t.T("message.unsave", nil)
	}
	// «Seguir mensaje», solo en los RAÍZ: el servicio no deja seguir una respuesta, y en
	// el canal solo hay raíces.
	seguir := t.T("message.follow", nil)
	if m.Siguiendo {
		seguir = t.T("thread.unfollowShort", nil)
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// Cada entrada con su glifo de `glyphs.tsx`, en `text-muted` como el `MenuItem`.
	con := func(rotulo, cuerpo string, al func()) *ui.ElementoMenu {
		it := ui.NuevoElementoMenu(rotulo, iconos.Ninguno, al)
		it.Glifo = dibujoRelleno(cuerpo, iconos.TallaSM, "text-muted", v)
		return it
	}
	icono := ui.NuevoElementoMenu
	out := make([]fyne.CanvasObject, 0, 16)
	out = append(out,
		con(fijar, glifoChincheta, func() { sa.Fijar(m, !fijado) }),
		con(guardar, glifoMarcador, func() { sa.Guardar(m, !guardado) }),
	)
	if !enHilo {
		out = append(out, con(seguir, glifoHilos, func() { sa.AlternarSeguir(m.ID, m.Siguiendo) }))
		// El de una persona bloqueada, plegado, no se cita: no se ha pedido verlo.
		if !sa.plegado(m.Autor.ID, m.ID) {
			out = append(out, icono(t.T("message.quote", nil), iconos.Cita, func() { sa.Citar(m) }))
		}
	}
	if sa.recordado(m.ID) {
		out = append(out, icono(t.T("remind.cancel", nil), iconos.Reloj, func() { sa.QuitarRecordatorio(m.ID) }))
	} else {
		out = append(out, icono(t.T("remind.action", nil), iconos.Reloj, func() { sa.PedirRecordar(canal, m.ID) }))
	}
	out = append(out,
		con(t.T("message.copyText", nil), glifoCopiar, func() {
			sa.Copiar(m.Cuerpo)
			sa.P.Avisar(ui.AvisoExito, t.T("message.copied", nil))
		}),
		con(t.T("message.copyLink", nil), glifoEnlace, func() {
			sa.Copiar(sa.enlaceEn(canal, m))
			sa.P.Avisar(ui.AvisoExito, t.T("message.linkCopied", nil))
		}),
		con(t.T("message.saveToNotes", nil), glifoNota, func() { sa.GuardarEnNotes(m) }),
		con(t.T("message.forward", nil), glifoReenviar, func() { sa.AbrirReenviar(m) }),
	)
	if !enHilo {
		out = append(out, con(t.T("message.markUnread", nil), glifoNoLeido, func() { sa.MarcarNoLeido(m) }),
			icono(t.T("select.action", nil), iconos.Tic, func() { sa.alternarElegido(m) }))
	}
	if m.Autor.ID != sa.Yo || sa.Yo == "" {
		return append(out, sa.entradasModeracion(m, canal)...)
	}
	editar := func() { sa.Editar(m) }
	if enHilo {
		editar = func() { sa.EditarEnHilo(m) }
	} else {
		out = append(out, con(t.T("message.readersTitle", nil), glifoVisto, func() { sa.AbrirLectores(m) }))
	}
	borrar := con(t.T("action.delete", nil), glifoPapelera, func() { sa.PedirBorrar(m) })
	borrar.Peligro = true
	borrar.Glifo = dibujoRelleno(glifoPapelera, iconos.TallaSM, "danger-text", v)
	return append(out, ui.NuevoSeparadorMenu(), con(t.T("action.edit", nil), glifoLapiz, editar), borrar)
}

// enlaceA es `messageLink`: la página del canal con el mensaje, en la web de Rooms, con
// la organización detrás del prefijo (ADR 0056): el enlace canónico dice a qué
// organización apunta, y quien lo reenvía comparte ESA.
func (sa *Sala) enlaceA(m Mensaje) string { return sa.enlaceEn(sa.abierto, m) }

// enlaceEn es el enlace al mensaje en ese canal: el del hilo puede no ser el abierto
// (un hilo abierto desde «Hilos»).
func (sa *Sala) enlaceEn(canal string, m Mensaje) string {
	return api.AppURL(sa.Apex, "rooms", sa.org(), "/channels/"+url.PathEscape(canal)+"?message="+url.QueryEscape(m.ID))
}

// enlaceDeCanal es el `channelLink` de la web: el de `enlaceEn` sin el mensaje.
func (sa *Sala) enlaceDeCanal(canal string) string {
	return api.AppURL(sa.Apex, "rooms", sa.org(), "/channels/"+url.PathEscape(canal))
}

// CopiarEnlaceDeCanal lleva el enlace del canal al portapapeles y lo dice.
func (sa *Sala) CopiarEnlaceDeCanal(c Canal) {
	sa.Copiar(sa.enlaceDeCanal(c.ID))
	sa.P.Avisar(ui.AvisoExito, sa.P.T.T("channel.linkCopied", nil))
}

// org es la organización activa de la sesión, o "" sin sesión y en el guardián.
func (sa *Sala) org() string {
	if sa.Org == nil {
		return ""
	}
	return sa.Org()
}

// Fijar fija o desfija un mensaje: se apunta ya y se deshace EN SILENCIO si el servicio
// dice que no, como `togglePin`. El número de la cabecera sigue al conjunto.
func (sa *Sala) Fijar(m Mensaje, poner bool) {
	sa.marcar(sa.fijados, m.ID, poner)
	sa.P.Canal.Cabecera.Fijados = len(sa.fijados)
	sa.P.Canal.Cabecera.Refresh()
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.Pin(ctx, m.ID, poner)
	}, func(_ struct{}, err error) {
		if err != nil {
			sa.marcar(sa.fijados, m.ID, !poner)
			sa.P.Canal.Cabecera.Fijados = len(sa.fijados)
			sa.P.Canal.Cabecera.Refresh()
		}
	})
}

// Guardar guarda o quita de guardados, con el mismo deshacer.
func (sa *Sala) Guardar(m Mensaje, poner bool) {
	sa.marcar(sa.guardados, m.ID, poner)
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.Save(ctx, m.ID, poner)
	}, func(_ struct{}, err error) {
		if err != nil {
			sa.marcar(sa.guardados, m.ID, !poner)
		}
	})
}

func (sa *Sala) marcar(conjunto map[string]bool, id string, poner bool) {
	if poner {
		conjunto[id] = true
		return
	}
	delete(conjunto, id)
}

// MarcarNoLeido es `markMessageUnread`: el canal pasa a tener sin leer los mensajes
// ajenos desde ese, se pinta ya y se deshace si el servicio dice que no. Como en la
// web, el contador se ve aunque sea el canal abierto, hasta que se cambia de canal.
func (sa *Sala) MarcarNoLeido(m Mensaje) {
	canal := sa.abierto
	cuenta, desde := 0, false
	for _, x := range sa.mensajes {
		desde = desde || x.ID == m.ID
		if desde && x.AuthorSub != sa.Yo {
			cuenta++
		}
	}
	antes := sa.pend[canal]
	nuevo := antes
	nuevo.ChannelID, nuevo.Unread = canal, max(antes.Unread, max(cuenta, 1))
	sa.pend[canal], sa.noLeidoAbierto = nuevo, true
	sa.pintarCanales()
	sa.P.Refrescar()
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.MarkUnread(ctx, m.ID)
	}, func(_ struct{}, err error) {
		if err == nil || canal != sa.abierto {
			return
		}
		sa.pend[canal] = antes
		sa.pintarCanales()
		sa.P.Refrescar()
	})
}

// ---- Editar y borrar ----

// Editar cambia el texto del mensaje por su caja de editar.
func (sa *Sala) Editar(m Mensaje) {
	h := sa.P.Canal.Historial
	h.EditandoID = m.ID
	sa.edicionConFlecha = false
	h.Refresh()
}

// EditarUltimo es el `onEditLast` del compositor del canal: ↑ con la caja vacía abre
// en edición el último mensaje propio, lo trae a la vista y le pasa el foco.
func (sa *Sala) EditarUltimo() bool {
	h := sa.P.Canal.Historial
	// Uno que está a punto de borrarse no se edita: el siguiente.
	quedan := slices.DeleteFunc(slices.Clone(h.Mensajes), func(m Mensaje) bool { return sa.borrandose.Espera(m.ID) })
	m, ok := UltimoEditable(quedan, sa.Yo)
	if !ok {
		return false
	}
	// Si ya está en edición, solo se le devuelve el foco: Editar repinta las filas y
	// la caja nacería otra vez con el texto original, perdiendo lo que se llevaba escrito.
	if !EditandoYa(h.EditandoID, m.ID) {
		sa.Editar(m)
	}
	sa.edicionConFlecha = true
	h.EnfocarEdicion(fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto()))
	return true
}

// CancelarEdicion la cierra sin tocar nada. Si se abrió con ↑, el foco vuelve al
// compositor (design.md §2.6, retorno de foco al cerrar): la caja de editar desaparece
// y, sin esto, lo siguiente que se teclea no va a ninguna parte.
func (sa *Sala) CancelarEdicion() {
	h := sa.P.Canal.Historial
	h.EditandoID = ""
	h.Refresh()
	if sa.edicionConFlecha {
		sa.edicionConFlecha = false
		sa.P.Canal.Compositor.enfocar()
	}
}

// GuardarEdicion es `saveEdit` + `handleEdit`: un texto vacío o igual al de antes no
// se manda, solo cierra la caja. El texto nuevo y «(editado)» se pintan YA y se
// deshacen si el servicio dice que no.
func (sa *Sala) GuardarEdicion(m Mensaje, texto string) {
	sa.CancelarEdicion()
	i := slices.IndexFunc(sa.mensajes, func(x api.RoomsMessage) bool { return x.ID == m.ID })
	if i < 0 || strings.TrimSpace(texto) == "" || texto == m.Cuerpo {
		return
	}
	antes := sa.mensajes[i]
	ahora := time.Now()
	sa.mensajes[i].Body, sa.mensajes[i].EditedAt = texto, &ahora
	sa.pintarMensajes()
	sa.P.Canal.Historial.Refresh()
	pedir(sa, func(ctx context.Context) (api.RoomsMessage, error) {
		return sa.S.Edit(ctx, m.ID, texto)
	}, func(nuevo api.RoomsMessage, err error) {
		j := slices.IndexFunc(sa.mensajes, func(x api.RoomsMessage) bool { return x.ID == m.ID })
		if j < 0 {
			return
		}
		if err != nil {
			sa.mensajes[j] = antes
		} else {
			sa.mensajes[j].Body, sa.mensajes[j].EditedAt = nuevo.Body, nuevo.EditedAt
		}
		sa.pintarMensajes()
		sa.P.Canal.Historial.Refresh()
	})
}

// PedirBorrar empieza el plazo de «Deshacer»: el mensaje dice que se va a borrar y sale de
// verdad al acabar (borradopendiente.go). Sin preguntar antes: deshacer es la pregunta.
func (sa *Sala) PedirBorrar(m Mensaje) {
	if h := sa.P.Canal.Historial; h.EditandoID == m.ID {
		h.EditandoID = ""
	}
	if h := sa.hilo; h != nil && h.EditandoID == m.ID {
		h.EditandoID = ""
	}
	sa.borrandose.Pedir(m.ID)
}

// Borrar quita el mensaje: sale de la lista cuando el servicio lo confirma. Si no puede,
// se dice: quien lo borró ya no lo estaba mirando.
func (sa *Sala) Borrar(m Mensaje) {
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.Delete(ctx, m.ID)
	}, func(_ struct{}, err error) {
		if err != nil {
			sa.P.Avisar(ui.AvisoPeligro, sa.P.T.T("message.deleteFailed", nil))
			return
		}
		antes := len(sa.mensajes)
		sa.mensajes = slices.DeleteFunc(sa.mensajes, func(x api.RoomsMessage) bool { return x.ID == m.ID })
		sa.pintarMensajes()
		sa.P.Canal.Historial.Refresh()
		// Una respuesta de un hilo que ya no está abierto no sale de ninguna lista, pero
		// la raíz cuenta una menos.
		if !sa.quitarDelHilo(m.ID) && len(sa.mensajes) == antes {
			sa.recargarMensajes()
		}
	})
}

// esperaAlCerrar es lo que el cierre de la app aguanta por los borrados que quedaban.
const esperaAlCerrar = 3 * time.Second

// MandarBorrados manda ya, y espera a que salgan, los borrados que estaban en su plazo. Es
// para el cierre: antes de soltar el dispositivo cifrado, que es quien los puede mandar.
func (sa *Sala) MandarBorrados() {
	ids := sa.borrandose.Sacar()
	if len(ids) == 0 {
		return
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(sa.ctx), esperaAlCerrar)
	defer cancelar()
	ui.EnTandas(ids, func(id string) error { return sa.S.Delete(ctx, id) }, ui.EnParalelo)
}

// repintarFilas vuelve a pintar los mensajes del canal y los del hilo abierto.
func (sa *Sala) repintarFilas() {
	sa.pintarLote()
	sa.P.Canal.Historial.Refresh()
	if sa.hilo != nil && sa.raizHilo != "" {
		sa.hilo.Refresh()
	}
}

// quitarDelHilo saca del hilo abierto el mensaje borrado. Si era la raíz, el hilo se
// cierra: ya no hay de qué colgar. Si era una respuesta, sale ya del panel y el canal
// relee su final para bajar el «N respuestas» de la raíz. Dice si estaba.
func (sa *Sala) quitarDelHilo(id string) bool {
	h := sa.hilo
	if h == nil || sa.raizHilo == "" {
		return false
	}
	if id == sa.raizHilo {
		sa.CerrarHilo()
		return true
	}
	antes := len(h.Respuestas)
	h.Respuestas = slices.DeleteFunc(h.Respuestas, func(x Mensaje) bool { return x.ID == id })
	if len(h.Respuestas) == antes {
		return false
	}
	if h.EditandoID == id {
		h.EditandoID = ""
	}
	h.Refresh()
	sa.recargarMensajes()
	return true
}

// ---- Las acciones sobre los mensajes del hilo ----

// ReaccionarEnHilo es reaccionar desde el panel del hilo: el mismo conmutador del
// canal, y luego se relee el hilo. Si es la raíz, también el canal, que la enseña.
func (sa *Sala) ReaccionarEnHilo(m Mensaje, emoji string) {
	raiz := sa.raizHilo
	poner := !slices.ContainsFunc(m.Reacciones, func(r Reaccion) bool { return r.Emoji == emoji && r.Mia })
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, sa.S.React(ctx, m.ID, emoji, poner)
	}, func(_ struct{}, err error) {
		if err != nil || raiz == "" || raiz != sa.raizHilo {
			return
		}
		sa.cargarHilo(false)
		if m.ID == raiz {
			sa.recargarMensajes()
		}
	})
}

// EditarEnHilo cambia el texto de ese mensaje del hilo por su caja de editar, con el
// foco dentro.
func (sa *Sala) EditarEnHilo(m Mensaje) {
	h := sa.hilo
	if h == nil {
		return
	}
	h.EditandoID = m.ID
	h.Refresh()
	h.EnfocarEdicion()
}

// CancelarEdicionHilo la cierra sin tocar nada, y el foco vuelve a la barra de acciones
// de la fila, de donde salió (design.md §2.6).
func (sa *Sala) CancelarEdicionHilo() {
	h := sa.hilo
	if h == nil || h.EditandoID == "" {
		return
	}
	id := h.EditandoID
	h.EditandoID = ""
	h.Refresh()
	h.EnfocarAcciones(id)
}

// GuardarEdicionHilo es `saveEdit` en el hilo: un texto vacío o igual al de antes no se
// manda; si no, el texto nuevo y «(editado)» se pintan YA y se deshacen si el servicio
// dice que no. Con la respuesta se relee el hilo y, si era la raíz, el canal.
func (sa *Sala) GuardarEdicionHilo(m Mensaje, texto string) {
	sa.CancelarEdicionHilo()
	h, raiz := sa.hilo, sa.raizHilo
	if h == nil || strings.TrimSpace(texto) == "" || texto == m.Cuerpo {
		return
	}
	cambiar := func(nuevo Mensaje) bool {
		if h.Raiz.ID == nuevo.ID {
			h.Raiz = nuevo
			return true
		}
		for i := range h.Respuestas {
			if h.Respuestas[i].ID == nuevo.ID {
				h.Respuestas[i] = nuevo
				return true
			}
		}
		return false
	}
	editado := m
	editado.Cuerpo, editado.Editado = texto, true
	if !cambiar(editado) {
		return
	}
	h.Refresh()
	pedir(sa, func(ctx context.Context) (api.RoomsMessage, error) {
		return sa.S.Edit(ctx, m.ID, texto)
	}, func(_ api.RoomsMessage, err error) {
		if raiz != sa.raizHilo {
			return
		}
		if err != nil {
			if cambiar(m) {
				h.Refresh()
			}
			return
		}
		sa.cargarHilo(false)
		if m.ID == raiz {
			sa.recargarMensajes()
		}
	})
}

// ---- Los paneles de lista: fijados, guardados y búsqueda ----

// AbrirPanel es el `toggle…Panel` de cada botón de la cabecera: abre su panel, o lo
// cierra si ya era el abierto. El hilo y los paneles se excluyen.
//
// «Hilos» y «Borradores» vienen del carril y abren la misma hoja.
//
// «Reuniones» es su propia hoja (reuniones.go) y «Apps», el diálogo de integraciones
// (integraciones.go), como la web.
func (sa *Sala) AbrirPanel(clave string) {
	if sa.abrirDialogo(clave) {
		return
	}
	if sa.panel == clave {
		sa.cerrarDerecho()
		return
	}
	switch clave {
	case PanelFijados, PanelGuardados, PanelBusqueda, PanelHilos, PanelBorradores, PanelProgramado, PanelMenciones, PanelRecordatorios:
	case PanelMiembros:
		sa.abrirMiembros()
		return
	case PanelReuniones:
		sa.cerrarDerecho()
		sa.abrirReuniones()
		return
	default:
		return
	}
	sa.CerrarHilo()
	t := sa.P.T
	var l *PanelLista
	switch clave {
	case PanelFijados:
		l = NuevoPanelLista(t, sa.P.Locale, t.T("panel.pinned", nil))
		l.Subtitulo = "#" + sa.P.Canal.Cabecera.Canal.Nombre
		l.Vacio, l.RotuloQuitar = t.T("panel.pinnedEmpty", nil), t.T("panel.unpin", nil)
		l.AlQuitar = func(m Mensaje) { sa.Fijar(m, false) }
		l.AlReintentar = sa.cargarLista
	case PanelGuardados:
		l = NuevoPanelLista(t, sa.P.Locale, t.T("panel.saved", nil))
		l.Canales = sa.nombresDeCanal()
		l.Vacio, l.RotuloQuitar = t.T("panel.savedEmpty", nil), t.T("panel.unsave", nil)
		l.AlQuitar = func(m Mensaje) { sa.Guardar(m, false) }
		l.AlReintentar = sa.cargarLista
	case PanelBusqueda:
		l = NuevoPanelLista(t, sa.P.Locale, t.T("search.title", nil))
		l.Busqueda, l.Canales, l.Estado = true, sa.nombresDeCanal(), Listo
		l.RotuloCerrar = t.T("search.close", nil)
		l.AlBuscar = sa.Buscar
		l.AlReintentar = func() { sa.Buscar(l.Consulta()) }
	case PanelHilos:
		l = NuevoPanelLista(t, sa.P.Locale, t.T("threads.title", nil))
		l.DeHilos, l.RotuloCerrar = true, t.T("threads.close", nil)
		l.AlReintentar = sa.cargarLista
	case PanelMenciones:
		l = NuevoPanelLista(t, sa.P.Locale, t.T("mentions.title", nil))
		l.Subtitulo, l.Vacio = t.T("mentions.help", nil), t.T("mentions.empty", nil)
		l.Canales, l.AlReintentar = sa.nombresDeCanal(), sa.cargarLista
	case PanelRecordatorios:
		l = NuevoPanelLista(t, sa.P.Locale, t.T("remind.list", nil))
		l.DeRecordatorios, l.Estado, l.Canales = true, Listo, sa.nombresVisibles()
		l.Recordatorios = sa.recordatorios
		l.AlIrARecordatorio = func(r Recordatorio) { sa.IrAMensaje(r.Canal, r.Mensaje) }
		l.AlQuitarRecordatorio = func(r Recordatorio) { sa.QuitarRecordatorio(r.Mensaje) }
	case PanelProgramado:
		l = NuevoPanelLista(t, sa.P.Locale, t.T("scheduled.title", nil))
		l.DeProgramados, l.RotuloCerrar, l.Canales = true, t.T("scheduled.close", nil), sa.nombresDeCanal()
		l.AlReintentar, l.AlEnviarYa, l.AlCancelarYa = sa.cargarLista, sa.EnviarYa, sa.CancelarProgramado
		l.AlReprogramar = sa.Reprogramar
	case PanelBorradores:
		// Sin carga ni error: los borradores ya están aquí, no hay petición que esperar.
		l = NuevoPanelLista(t, sa.P.Locale, t.T("drafts.title", nil))
		l.DeBorradores, l.Estado, l.Canales = true, Listo, sa.nombresDeCanal()
		l.Borradores = sa.listaBorradores()
		l.AlIrABorrador, l.AlDescartar = sa.IrABorrador, sa.DescartarBorrador
	}
	if l.RotuloCerrar == "" {
		l.RotuloCerrar = t.T("action.closeNamed", i18n.Vars{"name": l.Titulo})
	}
	l.AlCerrar = sa.cerrarDerecho
	l.AlElegir = func(m Mensaje) { sa.IrAMensaje(m.CanalID, m.ID) }
	l.AlCopiar = func(m Mensaje) {
		sa.Copiar(sa.enlaceEn(cmp.Or(m.CanalID, sa.abierto), m)) // puede ser de otro canal
		sa.P.Avisar(ui.AvisoExito, t.T("message.linkCopied", nil))
	}
	if clave == PanelHilos {
		l.AlElegir = sa.AbrirHilo // `onSelect={(th) => openThread(th.root)}`
	}
	sa.lista, sa.panel, sa.miembros = l, clave, nil
	sa.P.Canal.Cabecera.Panel = clave
	sa.soltarHilos()
	if panelDelCarril(clave) {
		sa.P.Lateral.Panel = clave
		sa.P.Refrescar()
	}
	sa.P.PonerDerecho(l)
	switch clave {
	case PanelBusqueda:
		l.Enfocar()
	case PanelBorradores, PanelRecordatorios:
	default:
		sa.cargarLista()
	}
}

// VerArchivos es `openChannelFiles`: la búsqueda con `in:#canal has:file`.
func (sa *Sala) VerArchivos() {
	sa.cerrarDerecho()
	sa.AbrirPanel(PanelBusqueda)
	if sa.lista != nil {
		sa.lista.archivosDe = sa.abierto
		sa.lista.PonerConsulta("in:#" + sa.P.Canal.Cabecera.Canal.Nombre + " has:file ")
	}
}

// cerrarDerecho cierra el panel de la derecha que haya, lista o hilo.
func (sa *Sala) cerrarDerecho() {
	if sa.pararBusca != nil {
		sa.pararBusca()
		sa.pararBusca = nil
	}
	sa.lista, sa.panel, sa.miembros, sa.reuniones = nil, "", nil, nil
	sa.vistaLista++
	sa.P.Canal.Cabecera.Panel = ""
	sa.soltarHilos()
	sa.CerrarHilo()
}

// panelDelCarril dice si ese panel se abre desde una fila del carril, que se enciende.
func panelDelCarril(clave string) bool {
	switch clave {
	case PanelHilos, PanelBorradores, PanelReuniones, PanelMenciones, PanelRecordatorios:
		return true
	}
	return false
}

// soltarHilos apaga «Hilos», «Borradores»… en el carril cuando su panel deja de estar
// abierto.
func (sa *Sala) soltarHilos() {
	if panelDelCarril(sa.P.Lateral.Panel) {
		sa.P.Lateral.Panel = ""
		sa.P.Refrescar()
	}
}

// nombresDeCanal es id → nombre de los canales conocidos: el «#canal» de cada fila.
func (sa *Sala) nombresDeCanal() map[string]string {
	out := make(map[string]string, len(sa.canales))
	for _, c := range sa.canales {
		out[c.ID] = c.Title()
	}
	return out
}

// cargarLista pide los fijados del canal o los guardados de quien mira.
func (sa *Sala) cargarLista() {
	l, clave, canal := sa.lista, sa.panel, sa.abierto
	if l == nil {
		return
	}
	switch clave {
	case PanelHilos:
		sa.cargarSeguidos()
		return
	case PanelProgramado:
		sa.cargarProgramados()
		return
	case PanelMenciones:
		sa.cargarMenciones()
		return
	}
	sa.vistaLista++
	vista := sa.vistaLista
	l.Estado = Cargando
	l.Refresh()
	pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
		if clave == PanelFijados {
			return sa.S.Pins(ctx, canal)
		}
		return sa.S.Saved(ctx)
	}, func(ms []api.RoomsMessage, err error) {
		if vista != sa.vistaLista {
			return
		}
		sa.ponerEnLista(ms, err)
	})
}

func (sa *Sala) ponerEnLista(ms []api.RoomsMessage, err error) {
	l := sa.lista
	if err != nil {
		l.Estado = Error
		l.Refresh()
		return
	}
	l.Mensajes = l.Mensajes[:0]
	for _, m := range ms {
		l.Mensajes = append(l.Mensajes, sa.mensajeDe(m))
	}
	l.Estado = Listo
	l.Refresh()
}

// ---- «Programados» ----

// cargarProgramados es `loadScheduled`.
func (sa *Sala) cargarProgramados() {
	l := sa.lista
	sa.vistaLista++
	vista := sa.vistaLista
	l.Estado = Cargando
	l.Refresh()
	pedir(sa, sa.S.Scheduled, func(ps []api.RoomsScheduled, err error) {
		if vista != sa.vistaLista || sa.lista != l {
			return
		}
		if err != nil {
			l.Estado = Error
			l.Refresh()
			return
		}
		l.Programados = l.Programados[:0]
		for _, p := range ps {
			l.Programados = append(l.Programados, Programado{
				ID: p.ID, Canal: p.ChannelID, Autor: cmp.Or(p.AuthorName, p.AuthorSub), Cuerpo: p.Body,
				ConAdjuntos: len(p.FileIDs) > 0, Adjuntos: p.FileIDs, Cuando: p.SendAt.Local(),
				Raiz: raizDe(p), AlCanal: p.AlsoInChannel,
			})
		}
		l.Estado = Listo
		l.Refresh()
	})
}

// raizDe es el mensaje del hilo al que responde un programado, o "".
func raizDe(p api.RoomsScheduled) string {
	if p.ParentID == nil {
		return ""
	}
	return *p.ParentID
}

// quitarProgramado lo saca de la lista, que es lo primero que hacen «Cancelar» y
// «Enviar ya».
func (sa *Sala) quitarProgramado(m Programado) {
	if l := sa.lista; l != nil && sa.panel == PanelProgramado {
		l.Programados = slices.DeleteFunc(l.Programados, func(x Programado) bool { return x.ID == m.ID })
		l.Refresh()
	}
}

// CancelarProgramado es `cancelScheduledMsg`: sale ya y, si el servicio falla, la
// lista se vuelve a pedir.
func (sa *Sala) CancelarProgramado(m Programado) {
	sa.quitarProgramado(m)
	pedir(sa, func(ctx context.Context) (struct{}, error) { return struct{}{}, sa.S.CancelScheduled(ctx, m.ID) },
		func(_ struct{}, err error) {
			if err != nil && sa.panel == PanelProgramado {
				sa.cargarProgramados()
			}
		})
}

// EnviarYa es `sendScheduledNow`: cancela el programado y lo publica al momento.
func (sa *Sala) EnviarYa(m Programado) {
	t := sa.P.T
	sa.quitarProgramado(m)
	pedir(sa, func(ctx context.Context) (struct{}, error) {
		if err := sa.S.CancelScheduled(ctx, m.ID); err != nil {
			return struct{}{}, err
		}
		if m.Raiz != "" {
			// Una respuesta programada sale en su hilo, y en el canal si se pidió: publicarla
			// como mensaje de canal la sacaba del hilo.
			_, err := sa.S.ReplyWith(ctx, m.Raiz, m.Cuerpo, api.RoomsSend{FileIDs: m.Adjuntos, AlsoInChannel: m.AlCanal})
			return struct{}{}, err
		}
		_, err := sa.S.PostWith(ctx, m.Canal, m.Cuerpo, api.RoomsSend{FileIDs: m.Adjuntos})
		return struct{}{}, err
	}, func(_ struct{}, err error) {
		if err != nil {
			sa.P.Avisar(ui.AvisoPeligro, t.T("message.sendFailed", nil))
			if sa.panel == PanelProgramado {
				sa.cargarProgramados()
			}
			return
		}
		sa.P.Avisar(ui.AvisoExito, t.T("message.sent", nil))
		if m.Canal == sa.abierto {
			sa.recargarMensajes()
		}
	})
}

// ---- «Hilos»: los que sigues, de todos los canales ----

// paginaHilos es lo que devuelve una página de «Hilos».
type paginaHilos struct {
	hilos []api.RoomsThreadSummary
	sig   string
}

// panelHilos es el panel «Hilos» si está abierto.
func (sa *Sala) panelHilos() *PanelLista {
	if sa.panel == PanelHilos {
		return sa.lista
	}
	return nil
}

// cargarSeguidos es `loadThreads`: la primera página. Al arrancar va en silencio —es
// solo para la pastilla del carril, y un fallo no se enseña—; con el panel abierto,
// este pinta la carga y el error con «Reintentar».
func (sa *Sala) cargarSeguidos() {
	if l := sa.panelHilos(); l != nil {
		sa.vistaLista++
		l.Estado = Cargando
		l.Refresh()
	}
	vista := sa.vistaLista
	pedir(sa, func(ctx context.Context) (paginaHilos, error) {
		hs, sig, err := sa.S.MyThreads(ctx, "")
		return paginaHilos{hs, sig}, err
	}, func(pg paginaHilos, err error) {
		if vista != sa.vistaLista {
			return
		}
		if err != nil {
			if l := sa.panelHilos(); l != nil && vista == sa.vistaLista {
				l.Estado = Error
				l.Refresh()
			}
			return
		}
		sa.seguidos, sa.seguidosSig = pg.hilos, pg.sig
		sa.pintarSeguidos()
		sa.repintarSiguiendo()
	})
}

// repintarSiguiendo vuelve a pintar el canal cuando cambia QUÉ hilos se siguen: el
// «Siguiendo» de la tira y el «Seguir el hilo» del «…» salen de ahí.
func (sa *Sala) repintarSiguiendo() {
	if sa.abierto != "" {
		sa.pintarMensajes()
		sa.P.Canal.Historial.Refresh()
	}
}

// CargarMasSeguidos es `loadMoreThreads`: la página siguiente, sin repetir los que ya
// están. Un fallo deja la lista como estaba.
func (sa *Sala) CargarMasSeguidos() {
	if sa.seguidosSig == "" || sa.cargandoSeguidos {
		return
	}
	sa.cargandoSeguidos = true
	sa.pintarSeguidos()
	sig := sa.seguidosSig
	pedir(sa, func(ctx context.Context) (paginaHilos, error) {
		hs, sig, err := sa.S.MyThreads(ctx, sig)
		return paginaHilos{hs, sig}, err
	}, func(pg paginaHilos, err error) {
		sa.cargandoSeguidos = false
		if err == nil {
			for _, h := range pg.hilos {
				if !slices.ContainsFunc(sa.seguidos, func(x api.RoomsThreadSummary) bool { return x.Root.ID == h.Root.ID }) {
					sa.seguidos = append(sa.seguidos, h)
				}
			}
			sa.seguidosSig = pg.sig
		}
		sa.pintarSeguidos()
		sa.repintarSiguiendo()
	})
}

// pintarSeguidos lleva los hilos al carril —la pastilla cuenta los hilos con
// respuestas sin leer, no las respuestas— y al panel si está abierto.
//
// ponytail: como en la web, la pastilla cuenta solo la página cargada; los hilos con
// actividad reciente van primero, que son los que la tienen.
func (sa *Sala) pintarSeguidos() {
	n := 0
	for _, h := range sa.seguidos {
		if h.UnreadReplies > 0 {
			n++
		}
	}
	if sa.P.Lateral.HilosSinLeer != n {
		sa.P.Lateral.HilosSinLeer = n
		sa.P.Refrescar()
	}
	l := sa.panelHilos()
	if l == nil {
		return
	}
	hs := make([]ResumenHilo, 0, len(sa.seguidos))
	for _, h := range sa.seguidos {
		hs = append(hs, ResumenHilo{Raiz: sa.mensajeDe(h.Root), Actividad: h.LastActivity.Local(), SinLeer: h.UnreadReplies})
	}
	l.Hilos, l.Canales, l.Estado = hs, sa.nombresDeCanal(), Listo
	l.AlCargarMas, l.CargandoMas = nil, sa.cargandoSeguidos
	if sa.seguidosSig != "" {
		l.AlCargarMas = sa.CargarMasSeguidos
	}
	l.Refresh()
}

// verSeguido baja a cero las no leídas de un hilo al abrirlo: el servidor lo da por
// visto, y la pastilla se pone al día sin esperar a recargar.
func (sa *Sala) verSeguido(raiz string) {
	for i := range sa.seguidos {
		if sa.seguidos[i].Root.ID == raiz && sa.seguidos[i].UnreadReplies > 0 {
			sa.seguidos[i].UnreadReplies = 0
			sa.pintarSeguidos()
			return
		}
	}
}

// subirSeguido es «Hilos» en vivo: una respuesta a un hilo que se sigue sube su
// actividad y su cuenta, y sus no leídas si no es el hilo abierto, y lo reordena. Uno
// que no está en la página cargada no se toca.
func (sa *Sala) subirSeguido(carga json.RawMessage) {
	var m api.RoomsMessage
	if json.Unmarshal(carga, &m) != nil || m.ParentID == nil {
		return
	}
	i := slices.IndexFunc(sa.seguidos, func(h api.RoomsThreadSummary) bool { return h.Root.ID == *m.ParentID })
	if i < 0 {
		return
	}
	h := &sa.seguidos[i]
	h.LastActivity = m.CreatedAt
	h.Root.ReplyCount++
	if *m.ParentID != sa.raizHilo {
		h.UnreadReplies++
	}
	slices.SortStableFunc(sa.seguidos, func(a, b api.RoomsThreadSummary) int { return b.LastActivity.Compare(a.LastActivity) })
	sa.pintarSeguidos()
}

// Buscar es el efecto de la caja: con dos letras o más espera 250 ms sin teclear y
// pregunta; lo que vuelve de una consulta vieja no pinta.
func (sa *Sala) Buscar(q string) {
	l := sa.lista
	if sa.pararBusca != nil {
		sa.pararBusca()
		sa.pararBusca = nil
	}
	sa.vistaLista++
	vista := sa.vistaLista
	l.EnDispositivo = false
	if len([]rune(strings.TrimSpace(q))) < MinConsulta {
		l.Mensajes, l.Estado = nil, Listo
		l.Refresh()
		return
	}
	l.Estado = Cargando
	l.Refresh()
	sa.pararBusca = sa.Esperar(EsperaBusqueda, func() {
		pedir(sa, func(ctx context.Context) ([]api.RoomsMessage, error) {
			return sa.S.Search(ctx, strings.TrimSpace(q), PorBusqueda)
		}, func(ms []api.RoomsMessage, err error) {
			if vista != sa.vistaLista || sa.lista != l {
				return
			}
			if cifradoImpideBuscar(err) {
				sa.buscarAqui(l, strings.TrimSpace(q))
				return
			}
			sa.ponerEnLista(ms, err)
		})
	})
}

// PorBusqueda es el `limit=30` de `searchAll`.
const PorBusqueda = 30

// cifradoImpideBuscar: con el cifrado de extremo a extremo el servidor no puede leer
// los mensajes, así que no puede buscarlos. No es un fallo —repetir no cambia nada—: se
// busca en lo de este dispositivo. Llega de dos maneras: el servicio cifrado de la app
// (`mx.RoomsService`, el de producción) la rechaza sin preguntar con
// `mx.ErrUnsupported`, igual que la web con `MatrixSecurityError('unsupported')`; y
// si alguien pregunta al servicio a pelo, `/api/search` contesta 409
// `encrypted_client_required`.
func cifradoImpideBuscar(err error) bool {
	if rechazadoPorCifrado(err) {
		return true
	}
	var e *api.Error
	return errors.As(err, &e) && e.Status == http.StatusConflict && e.Code() == "encrypted_client_required"
}

// ---- Saltar a un mensaje: `goToMessage` ----

// IrAEnlace es la llegada por el esquema a un canal, y a un mensaje si lo trae: el aviso
// de una mención o de un mensaje directo (`hubnotify.EnlaceMensaje`). Si la lista de
// canales aún no ha llegado, espera a ella. Un canal que no es del usuario, silencio,
// como en la web.
func (sa *Sala) IrAEnlace(canal, mensaje string) {
	if len(sa.canales) == 0 {
		sa.enlace = [2]string{canal, mensaje}
		return
	}
	if mensaje != "" {
		sa.IrAMensaje(canal, mensaje)
		return
	}
	if i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == canal }); i >= 0 {
		sa.Elegir(sa.canalDe(sa.canales[i]))
	}
}

// IrAMensaje abre el canal del mensaje con una ventana CENTRADA en él y lo resalta
// 2,5 s. No da el canal por leído (los no leídos de después siguen ahí) y deja la
// vista en «viendo historial». Si el mensaje era una respuesta, la ventana llega
// anclada en su raíz, y se abre ese hilo.
func (sa *Sala) IrAMensaje(canal, id string) {
	i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == canal })
	if i < 0 {
		return
	}
	sa.cerrarDerecho()
	sa.abrir(sa.canalDe(sa.canales[i]))
	sa.pintarCanales()
	sa.P.Refrescar()
	sa.vista++
	vista := sa.vista
	h := sa.P.Canal.Historial
	h.Estado, h.Mensajes, h.IndiceNoLeidos = Cargando, nil, -1
	sa.separador = ""
	h.SaltoUsado = false
	h.Refresh()
	pedir(sa, func(ctx context.Context) (ventana, error) {
		ms, raiz, err := sa.S.Around(ctx, canal, id, PorPagina)
		return ventana{ms, raiz}, err
	}, func(v ventana, err error) {
		if vista != sa.vista {
			return
		}
		if err != nil {
			h.Estado = estadoDe(err)
			h.Refresh()
			return
		}
		sa.mensajes = v.mensajes
		sa.P.Canal.Historial.HayAnteriores = len(v.mensajes) > 0 // ventana centrada: hay a los dos lados
		sa.viendoHistorial = true
		sa.P.Canal.ViendoHistorial = true
		sa.pintarMensajes()
		objetivo := id
		if v.raiz != "" {
			objetivo = v.raiz
		}
		sa.resaltar(objetivo)
		sa.P.Canal.Refresh()
		if j := slices.IndexFunc(sa.mensajes, func(m api.RoomsMessage) bool { return m.ID == v.raiz }); v.raiz != "" && j >= 0 {
			sa.AbrirHilo(sa.mensajeDe(sa.mensajes[j]))
		}
	})
}

type ventana struct {
	mensajes []api.RoomsMessage
	raiz     string
}

// resaltar marca el mensaje (`bg-selected ring-2 ring-primary`) y lo apaga a los
// 2,5 s, como `highlightMessage`.
func (sa *Sala) resaltar(id string) {
	h := sa.P.Canal.Historial
	if sa.pararResalte != nil {
		sa.pararResalte()
	}
	h.Resaltado = id
	h.Refresh()
	sa.pararResalte = sa.Esperar(DuracionResalte, func() {
		sa.pararResalte = nil
		if h.Resaltado == id {
			h.Resaltado = ""
			h.QuitarResalte()
		}
	})
}

// DuracionResalte es lo que dura el resalte de un mensaje enlazado.
const DuracionResalte = 2500 * time.Millisecond

// IrAlFinal es `jumpToPresent`: vuelve al final del canal y lo da por leído.
func (sa *Sala) IrAlFinal() {
	sa.viendoHistorial = false
	sa.P.Canal.ViendoHistorial = false
	sa.P.Canal.Refresh()
	sa.cargarMensajes(sa.abierto, 0)
	sa.darPorLeido(sa.abierto)
}

// ---- «Ir a un canal» (Ctrl+G) ----

// AbrirConmutador es `setSwitcherOpen(true)`: el diálogo `sm` con la caja enfocada.
// Elegir un canal lo abre y cierra el diálogo.
func (sa *Sala) AbrirConmutador() {
	c := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if c == nil {
		return
	}
	t := sa.P.T
	con := NuevoConmutador(t, sa.P.Locale, sa.P.Lateral.Canales, sa.abierto)
	con.Marca = func(canal Canal) fyne.CanvasObject {
		return sa.P.Lateral.marca(canal, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	}
	d := ui.NuevoDialogo(t.T("switcher.title", nil), con).Con(ui.DialogoSM, nil)
	d.RotuloCerrar = t.T("action.close", nil)
	d.Foco = con.Caja()
	con.AlElegir = func(canal Canal) {
		d.Cerrar()
		sa.Elegir(canal)
	}
	sa.conmutador = con
	d.Mostrar(c)
}

// Atajos engancha Ctrl+G (y ⌘G), Alt+↑/↓ y «?» al lienzo de la ventana, que es donde la web los
// escucha (`document`).
func (sa *Sala) Atajos(c fyne.Canvas) {
	ui.AlAtras(c, sa.atras)
	for _, m := range []fyne.KeyModifier{fyne.KeyModifierControl, fyne.KeyModifierSuper} {
		c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyG, Modifier: m},
			func(fyne.Shortcut) { sa.AbrirConmutador() })
	}
	// Alt+↑/↓ y Alt+Mayús+↑/↓ sin nada enfocado (o con algo que no los quiere). Con la
	// caja enfocada los atiende el compositor, que mira si está vacía.
	for _, k := range []fyne.KeyName{fyne.KeyUp, fyne.KeyDown} {
		for _, m := range []fyne.KeyModifier{fyne.KeyModifierAlt, fyne.KeyModifierAlt | fyne.KeyModifierShift} {
			c.AddShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: m},
				func(s fyne.Shortcut) { sa.AtajoNavegar(c, s) })
		}
	}
	// Las runas sueltas: lo que hubiera en la ranura sigue detrás, para no pisarle a
	// nadie una tecla que no es nuestra.
	previa := c.OnTypedRune()
	c.SetOnTypedRune(func(r rune) {
		if !sa.Atajo(c, r) && previa != nil {
			previa(r)
		}
	})
}

// AtajoNavegar atiende Alt+↑/↓ y Alt+Mayús+↑/↓ en el lienzo; devuelve si se movió.
// Con un diálogo o un menú delante el teclado es de la capa.
func (sa *Sala) AtajoNavegar(c fyne.Canvas, s fyne.Shortcut) bool {
	if c == nil || c.Overlays().Top() != nil {
		return false
	}
	paso, solo, ok := PasoDeNavegacion(s)
	return ok && sa.Navegar(paso, solo)
}

// Navegar es Alt+↑/↓ (paso ±1) y, con soloPendientes, Alt+Mayús+↑/↓: abre el canal
// vecino en el orden del carril tal como se ve. Devuelve si se movió.
func (sa *Sala) Navegar(paso int, soloPendientes bool) bool {
	c, ok := sa.P.Lateral.Vecino(paso, soloPendientes)
	if !ok {
		return false
	}
	sa.Elegir(c)
	return true
}

// Atajo atiende una tecla suelta del lienzo; devuelve si era suya. Fyne solo la entrega
// sin nada enfocado —escribiendo en la caja «?» es texto, como en la web, que la ignora
// en `INPUT`/`TEXTAREA`—, y con un diálogo o un menú abiertos el teclado es de la capa
// (el `closest('[role="dialog"]')` de la web).
func (sa *Sala) Atajo(c fyne.Canvas, r rune) bool {
	if r != '?' || c == nil || c.Overlays().Top() != nil {
		return false
	}
	sa.VerAtajos(c)
	return true
}

// VerAtajos abre la hoja de atajos (`ShortcutsModal` de `ChatApp.tsx`) con sus dos
// grupos y las mismas filas de la web. Las teclas de Ctrl+G van tal cual las pinta
// la web, que es la referencia.
func (sa *Sala) VerAtajos(c fyne.Canvas) *ui.Dialogo {
	t := sa.P.T
	return ui.MostrarHojaAtajos(c, t.T("shortcuts.title", nil), t.T("action.close", nil), sa.gruposDeAtajos())
}

// gruposDeAtajos es el contenido de la hoja, ya traducido.
func (sa *Sala) gruposDeAtajos() []ui.GrupoDeAtajos {
	t := sa.P.T
	fila := func(descripcion string, teclas ...string) ui.AtajoDeTeclado {
		return ui.AtajoDeTeclado{Teclas: teclas, Descripcion: t.T(descripcion, nil)}
	}
	return []ui.GrupoDeAtajos{
		{Titulo: t.T("shortcuts.group.move", nil), Atajos: []ui.AtajoDeTeclado{
			fila("shortcuts.switcher", "Ctrl", "G"),
			fila("shortcuts.nextChannel", "Alt", "↑/↓"),
			fila("shortcuts.nextUnread", "Alt", t.T("key.shift", nil), "↑/↓"),
			fila("shortcuts.close", "Esc"),
			fila("shortcuts.help", "?"),
		}},
		{Titulo: t.T("shortcuts.group.write", nil), Atajos: []ui.AtajoDeTeclado{
			fila("composer.hintSend", t.T("key.enter", nil)),
			fila("shortcuts.editLast", "↑"),
			fila("composer.hintMention", "@"),
			fila("composer.hintChannel", "#"),
			fila("composer.hintEmoji", ":"),
			fila("composer.hintCommands", "/"),
		}},
		{Titulo: t.T("shortcuts.group.call", nil), Atajos: []ui.AtajoDeTeclado{
			fila("meet.muteMic", "M"),
			fila("meet.cameraOff", "V"),
			fila("meet.raiseHand", "H"),
			fila("meet.pushToTalk", t.T("key.space", nil)),
		}},
	}
}

// AbrirCrearCanalPorEnlace es la orden «Nuevo canal» de Sytue One (`?action=create`):
// solo abre el formulario. Con la app recién abierta espera a que arranque.
func (sa *Sala) AbrirCrearCanalPorEnlace() {
	if !sa.arrancada {
		sa.crearPendiente = true
		return
	}
	sa.AbrirCrearCanal()
}

// ---- «Crear canal» ----

// AbrirCrearCanal es el `CreateChannelModal`: al crear, el canal entra en el carril y
// se abre (`handleChannelCreated`); los errores del nombre vuelven al formulario.
func (sa *Sala) AbrirCrearCanal() {
	c := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if c == nil {
		return
	}
	t := sa.P.T
	f := NuevoCrearCanal(t)
	var d *ui.Dialogo
	cancelar := ui.NuevoBoton(t.T("action.cancel", nil), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, f.BotonCrear())
	d = ui.NuevoDialogo(t.T("createChannel.title", nil), f).Con(ui.DialogoMD, pie)
	d.RotuloCerrar, d.Foco = t.T("action.close", nil), f.Nombre()
	sa.alimentarSelector(f.Personas)
	f.Personas.AlCambiar = func() {
		f.Refresh()
		d.Recolocar()
	}
	if cc, ok := sa.S.(CuentasCreables); ok {
		f.RotuloCuentas, f.Cuentas = cc.CuentasParaCrear()
		if len(f.Cuentas) > 0 {
			f.Cuenta = f.Cuentas[0].ID
		}
	}
	f.AlCrear = func(nombre, asunto string, privado bool, personas []Persona) {
		equipo := sa.equipo
		if f.Cuenta != "" {
			equipo = f.Cuenta
		}
		pedir(sa, func(ctx context.Context) (api.RoomsChannel, error) {
			return sa.S.CreateChannel(ctx, equipo, nombre, asunto, privado)
		}, func(canal api.RoomsChannel, err error) {
			if err != nil {
				f.Ocupado = false
				f.ErrorNombre, f.Fallo = errorDeCrear(t, err)
				f.Refresh()
				d.Recolocar() // el error suma líneas
				return
			}
			// `addInitialMembers`: el canal ya existe; cada persona entra (o se la
			// invita) una tras otra, y las que fallan se dicen sin deshacer nada.
			pedir(sa, func(ctx context.Context) ([]string, error) {
				return anadirPersonas(ctx, sa.S.AddChannelMember, canal.ID, personas), nil
			}, func(faltan []string, _ error) {
				f.Ocupado = false
				d.Cerrar()
				sa.entrarEn(canal)
				if len(faltan) > 0 {
					sa.P.Avisar(ui.AvisoAdvertencia, t.T("createChannel.membersMissing",
						i18n.Vars{"names": strings.Join(faltan, ", ")}))
				}
			})
		})
	}
	sa.crearCanal = f
	d.Mostrar(c)
}

// CuentasCreables lo cumple un servicio que junta varias cuentas (el de Sytue Office):
// «Crear canal» deja elegir en cuál, con el rótulo que dé, y la elegida llega como el
// equipo de CreateChannel. El servicio de la suite no la cumple: un solo equipo.
type CuentasCreables interface {
	CuentasParaCrear() (rotulo string, cuentas []api.RoomsTeam)
}

// anadirMiembro es la firma de `AddChannelMember`.
type anadirMiembro = func(ctx context.Context, canal, persona, nombre string) (api.RoomsMember, error)

// anadirPersonas añade al canal a cada persona, en orden, y devuelve los nombres de las
// que no se pudieron añadir. Un fallo no corta a las demás.
func anadirPersonas(ctx context.Context, anadir anadirMiembro, canal string, personas []Persona) []string {
	var faltan []string
	for _, p := range personas {
		if _, err := anadir(ctx, canal, p.ID, p.Nombre); err != nil {
			faltan = append(faltan, p.Nombre)
		}
	}
	return faltan
}

// errorDeCrear reparte el fallo de crear: 409, 400 y 403 van junto al nombre; lo
// demás es el aviso genérico de debajo.
func errorDeCrear(t *i18n.Translator, err error) (string, bool) {
	if e, ok := errors.AsType[*api.Error](err); ok {
		switch e.Status {
		case http.StatusConflict:
			return t.T("createChannel.duplicate", nil), false
		case http.StatusBadRequest:
			return t.T("createChannel.invalidName", nil), false
		case http.StatusForbidden:
			return t.T("createChannel.forbidden", nil), false
		}
	}
	return "", true
}

// entrarEn pone en el carril un canal que acaba de aparecer (creado o un directo
// abierto) y lo abre.
func (sa *Sala) entrarEn(canal api.RoomsChannel) {
	sa.sumar(canal)
	sa.Elegir(sa.canalDe(canal))
}

// sumar pone el canal en el carril y lo suma al tiempo real (`handleJoined`).
func (sa *Sala) sumar(canal api.RoomsChannel) {
	if i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == canal.ID }); i >= 0 {
		sa.canales[i] = canal
	} else {
		sa.canales = append(sa.canales, canal)
	}
	sa.escuchar()
	sa.pintarCanales()
	sa.P.Refrescar()
}

// ---- «Explorar canales» ----

// AbrirExplorar es el `BrowseChannelsModal`: busca con 250 ms de espera (también al
// abrir, como el efecto de la web) y «Unirse» suma el canal al carril SIN abrirlo ni
// cerrar el diálogo, para poder unirse a varios seguidos.
func (sa *Sala) AbrirExplorar() {
	c := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if c == nil {
		return
	}
	t := sa.P.T
	e := NuevoExplorar(t)
	a := sa.nuevosArchivados()
	// Las dos pestañas de BrowseChannelsModal: explorar y «Archivados», que se piden al
	// elegirla, como el panel de la web, que solo se monta activo.
	pest := ui.NuevasPestanas([]string{t.T("browse.tabChannels", nil), t.T("archived.tab", nil)},
		[]fyne.CanvasObject{e, a})
	pest.Fondo = "surface" // el del diálogo
	var d *ui.Dialogo
	pest.AlCambiar = func(i int) {
		if i == 1 {
			sa.cargarArchivados(a)
		}
		d.Recolocar()
	}
	// Lo que llega cambia de alto —la rueda, una lista, un aviso— y el diálogo con ello.
	pintar := func() { e.Refresh(); d.Recolocar() }
	a.AlMedir = func() { d.Recolocar() }
	a.Pestana = func() fyne.Focusable {
		if p := pest.PestanaActiva(); p != nil {
			return p
		}
		return nil
	}
	cerrar := ui.NuevoBoton(t.T("action.close", nil), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	d = ui.NuevoDialogo(t.T("browse.title", nil), pest).Con(ui.DialogoMD, cerrar)
	d.RotuloCerrar, d.Foco = t.T("action.close", nil), e.Caja()
	vista, parar := 0, func() {}
	buscar := func(q string) {
		parar()
		vista++
		v := vista
		e.Estado = Cargando
		pintar()
		parar = sa.Esperar(EsperaBusqueda, func() {
			equipo := sa.equipo
			pedir(sa, func(ctx context.Context) ([]api.RoomsChannel, error) {
				return sa.S.Browse(ctx, equipo, q)
			}, func(cs []api.RoomsChannel, err error) {
				if v != vista {
					return
				}
				e.Estado, e.Canales = Listo, e.Canales[:0]
				if err != nil {
					e.Estado = Error
				}
				for _, x := range cs {
					e.Canales = append(e.Canales, sa.canalDe(x))
				}
				pintar()
			})
		})
	}
	e.AlBuscar = buscar
	e.AlReintentar = func() { buscar(e.Caja().Texto()) }
	e.AlUnirse = func(canal Canal) {
		e.Uniendo = canal.ID
		pintar()
		pedir(sa, func(ctx context.Context) (api.RoomsChannel, error) {
			return sa.S.Join(ctx, canal.ID)
		}, func(unido api.RoomsChannel, err error) {
			e.Uniendo = ""
			if err == nil {
				e.Canales = slices.DeleteFunc(e.Canales, func(x Canal) bool { return x.ID == canal.ID })
				sa.sumar(unido)
			}
			pintar()
		})
	}
	sa.explorar, sa.archivados = e, a
	d.Mostrar(c)
	buscar("")
}

// nuevosArchivados es la pestaña «Archivados» con sus dos acciones cableadas.
func (sa *Sala) nuevosArchivados() *Archivados {
	t := sa.P.T
	a := NuevosArchivados(t)
	a.AlReintentar = func() { sa.cargarArchivados(a) }
	// Al terminar, la fila deja de estar ocupada y el aviso dice qué falló, si falló.
	cambiar := func(canal Canal, cambio api.RoomsChannelPatch, hecho func(api.RoomsChannel)) {
		a.Ocupado[canal.ID], a.Aviso = true, ""
		a.repintar()
		pedir(sa, func(ctx context.Context) (api.RoomsChannel, error) {
			return sa.S.UpdateChannel(ctx, canal.ID, cambio)
		}, func(nuevo api.RoomsChannel, err error) {
			delete(a.Ocupado, canal.ID)
			if err != nil {
				a.Aviso = t.T(ClaveErrorArchivado(err), nil)
			} else {
				hecho(nuevo)
			}
			a.repintar()
		})
	}
	a.AlDesarchivar = func(canal Canal) {
		no := false
		// Si falla, el foco vuelve a su «Desarchivar»; si sale bien, a la fila que ocupa
		// su sitio, o a la pestaña si la lista se queda vacía.
		a.EnfocarTras(canal.ID, focoDesarchivar)
		cambiar(canal, api.RoomsChannelPatch{Archived: &no}, func(nuevo api.RoomsChannel) {
			i := slices.IndexFunc(sa.archivadosCrudos, func(c api.RoomsChannel) bool { return c.ID == canal.ID })
			if i < 0 {
				return
			}
			ids := make([]string, len(sa.archivadosCrudos))
			for j, c := range sa.archivadosCrudos {
				ids[j] = c.ID
			}
			a.EnfocarTras(FilaTrasQuitar(ids, canal.ID), focoDesarchivar)
			vuelto := sa.archivadosCrudos[i]
			vuelto.Archived = false
			if nuevo.Name != "" {
				vuelto.Name = nuevo.Name
			}
			sa.archivadosCrudos = slices.Delete(sa.archivadosCrudos, i, i+1)
			sa.pintarArchivados(a)
			sa.sumar(vuelto)
		})
	}
	a.AlRenombrar = func(canal Canal, escrito string) {
		nombre := NombreNuevo(canal.Nombre, escrito)
		if nombre == "" {
			return
		}
		cambiar(canal, api.RoomsChannelPatch{Name: &nombre}, func(nuevo api.RoomsChannel) {
			for i := range sa.archivadosCrudos {
				if sa.archivadosCrudos[i].ID == canal.ID {
					sa.archivadosCrudos[i].Name = cmp.Or(nuevo.Name, nombre)
				}
			}
			sa.archivadosCrudos = SoloArchivados(sa.P.Locale, sa.archivadosCrudos)
			sa.pintarArchivados(a)
		})
	}
	return a
}

// cargarArchivados pide los canales archivados del equipo y los pinta.
func (sa *Sala) cargarArchivados(a *Archivados) {
	a.Estado, a.Aviso, a.Renombrando, a.Borrador = Cargando, "", "", ""
	a.repintar()
	equipo := sa.equipo
	pedir(sa, func(ctx context.Context) ([]api.RoomsChannel, error) {
		return sa.S.ArchivedChannels(ctx, equipo)
	}, func(cs []api.RoomsChannel, err error) {
		if err != nil {
			a.Estado = Error
			a.repintar()
			return
		}
		sa.archivadosCrudos = SoloArchivados(sa.P.Locale, cs)
		sa.pintarArchivados(a)
	})
}

// pintarArchivados pasa los canales crudos a la pestaña.
func (sa *Sala) pintarArchivados(a *Archivados) {
	a.Estado, a.Canales = Listo, a.Canales[:0]
	for _, c := range sa.archivadosCrudos {
		a.Canales = append(a.Canales, sa.canalDe(c))
	}
	a.repintar()
}

// ---- «Nuevo mensaje» ----

// AbrirNuevoDirecto es el `NewDmModal`. La gente del equipo se pide al abrirlo; al
// abrir el directo se le pone de nombre el de las personas elegidas, como
// `onOpened`, y se entra en él.
func (sa *Sala) AbrirNuevoDirecto() {
	c := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if c == nil {
		return
	}
	t := sa.P.T
	nd := NuevoNuevoDirecto(t, nil)
	var d *ui.Dialogo
	cancelar := ui.NuevoBoton(t.T("action.cancel", nil), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	pie := container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, cancelar, nd.BotonAbrir())
	d = ui.NuevoDialogo(t.T("dm.title", nil), nd).Con(ui.DialogoSM, pie)
	d.RotuloCerrar, d.Foco = t.T("action.close", nil), nd.Caja()
	equipo := sa.equipo
	if sa.AdminOrg && sa.Apex != "" {
		nd.AlInvitar = func() { sa.abrirURL(api.AppURL(sa.Apex, "console", sa.org(), "users")) }
	}
	sa.alimentarSelector(nd)
	nd.AlAbrir = func(elegidas []Persona) {
		ids, nombres := make([]string, 0, len(elegidas)), make([]string, 0, len(elegidas))
		for _, p := range elegidas {
			// Sin la cuenta detrás: el directo ya va en la sección de su cuenta, y es el
			// nombre que le dará ella en cuanto se vuelva a pedir la lista.
			ids, nombres = append(ids, p.ID), append(nombres, p.NombreDePersona())
		}
		pedir(sa, func(ctx context.Context) (api.RoomsChannel, error) {
			return sa.S.OpenDirect(ctx, equipo, ids)
		}, func(canal api.RoomsChannel, err error) {
			nd.Ocupado = false
			if err != nil {
				nd.Fallo, nd.FalloFuera = true, CerradoAFuera(err)
				nd.Refresh()
				d.Recolocar() // el error suma líneas
				return
			}
			canal.Name, canal.Peers = strings.Join(nombres, ", "), nombres
			d.Cerrar()
			sa.entrarEn(canal)
		})
	}
	sa.directo = nd
	d.Mostrar(c)
}

// alimentarSelector da al selector de personas la gente del equipo (sin quien mira) y
// la búsqueda en Sytue One; lo comparten «Nuevo mensaje» y «Crear canal».
func (sa *Sala) alimentarSelector(nd *NuevoDirecto) {
	t, equipo := sa.P.T, sa.equipo
	nd.Yo = sa.Yo
	pedir(sa, func(ctx context.Context) ([]api.RoomsMember, error) {
		return sa.S.TeamMembers(ctx, equipo)
	}, func(ms []api.RoomsMember, err error) {
		if err != nil {
			return // como la web: sin lista, se puede seguir buscando por @usuario
		}
		nd.Equipo = nd.Equipo[:0]
		for _, m := range ms {
			if m.Subject != sa.Yo {
				nd.Equipo = append(nd.Equipo, Persona{ID: m.Subject, Nombre: nombreDe(m.Name, m.Subject), NombreSinCuenta: m.PlainName})
			}
		}
		nd.cambiado()
	})
	nd.AlBuscarPersona = func(q string) {
		nd.Buscando, nd.ErrorBuscar = true, ""
		nd.cambiado() // se va el error de antes: dentro de «Crear canal», a remedir
		pedir(sa, func(ctx context.Context) (api.RoomsPerson, error) {
			return sa.S.ResolvePerson(ctx, q)
		}, func(p api.RoomsPerson, err error) {
			nd.Buscando = false
			if err != nil {
				nd.ErrorBuscar = t.T(ClaveFalloBusqueda(err), nil)
				nd.cambiado() // una fila más: el diálogo de «Crear canal» se remide
				return
			}
			nombre := p.Name
			if nombre == "" && p.Username != "" {
				nombre = "@" + p.Username
			}
			if p.UserID == sa.Yo {
				nd.Caja().PonerTexto("")
				return
			}
			nd.Encontrada(Persona{ID: p.UserID, Nombre: nombreDe(nombre, p.UserID), NombreSinCuenta: p.PlainName})
		})
	}
}

// nombreDe es el nombre, o el identificador si no lo hay.
func nombreDe(nombre, id string) string {
	if nombre != "" {
		return nombre
	}
	return id
}

// ---- Miembros ----

// cargarRoster pide el roster del canal abierto: la pila de caras de la cabecera y el
// panel de «Miembros». Un directo no lleva roster en la cabecera.
func (sa *Sala) cargarRoster(c Canal) {
	cab := sa.P.Canal.Cabecera
	sa.roster, cab.Miembros, cab.Caras = nil, 0, nil
	if c.Clase == Directo {
		return
	}
	if sa.miembros != nil {
		sa.miembros.Estado = Cargando
		sa.miembros.Refresh()
	}
	pedir(sa, func(ctx context.Context) ([]api.RoomsMember, error) {
		return sa.S.ChannelMembers(ctx, c.ID)
	}, func(ms []api.RoomsMember, err error) {
		if c.ID != sa.abierto {
			return
		}
		if err != nil {
			if sa.miembros != nil {
				sa.miembros.Estado = Error
				sa.miembros.Refresh()
			}
			return // la cabecera enseña el icono sin número, como la web
		}
		sa.roster = sa.roster[:0]
		for _, m := range ms {
			sa.roster = append(sa.roster, miembroDe(m))
		}
		OrdenarMiembros(sa.P.Locale, sa.roster)
		sa.pintarRoster()
		if sa.miembros != nil {
			sa.refrescarPresencia() // la gente nueva del panel, sin esperar al minuto
		}
	})
}

// nombresRoster es `memberNames`: sub → nombre de la gente del canal abierto.
func (sa *Sala) nombresRoster() map[string]string {
	out := make(map[string]string, len(sa.roster))
	for _, m := range sa.roster {
		out[m.ID] = m.Nombre
	}
	return out
}

func miembroDe(m api.RoomsMember) Miembro {
	return Miembro{ID: m.Subject, Nombre: nombreDe(m.Name, m.Subject), Admin: m.Role == "admin", Externo: m.External, Pendiente: m.Pending, NombreSinCuenta: m.PlainName}
}

// pintarRoster lleva el roster a la cabecera y al panel.
func (sa *Sala) pintarRoster() {
	cab := sa.P.Canal.Cabecera
	cab.Miembros, cab.Caras = len(sa.roster), nil
	for _, m := range sa.roster[:min(3, len(sa.roster))] {
		cab.Caras = append(cab.Caras, m.Nombre)
	}
	cab.Refresh()
	sa.P.Canal.Compositor.Miembros = sa.roster
	if sa.hilo != nil {
		sa.hilo.Compositor.Miembros = sa.roster
	}
	// Los nombres de las menciones y de «quién reaccionó» salen del roster: con él
	// recién llegado, el historial se vuelve a escribir.
	if len(sa.mensajes) > 0 {
		sa.pintarMensajes()
		sa.P.Canal.Historial.Refresh()
	} else if h := sa.P.Canal.Historial; h.Estado == Vacio {
		// Con el roster se sabe quién creó el canal y si se puede añadir gente.
		h.Inicio = sa.inicioCanal()
		h.Refresh()
	}
	if p := sa.miembros; p != nil {
		sa.presenciaRoster()
		p.Roster, p.Estado, p.Gestiona = sa.roster, Listo, sa.gestiona()
		p.Refresh()
	}
}

// gestiona es `canManageMembers`: admin del canal, o del equipo si la conversación es
// de la casa (en una de otra organización solo cuenta el rol en ese canal).
func (sa *Sala) gestiona() bool {
	externo := false
	if i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == sa.abierto }); i >= 0 {
		externo = sa.canales[i].External
	}
	if sa.adminEquipo && !externo {
		return true
	}
	return slices.ContainsFunc(sa.roster, func(m Miembro) bool { return m.ID == sa.Yo && m.Admin })
}

// abrirMiembros es `toggleMembersPanel`: el panel con el roster ya cargado y la gente
// del equipo para «Añadir personas».
func (sa *Sala) abrirMiembros() {
	sa.CerrarHilo()
	t := sa.P.T
	p := NuevoPanelRoster(t, sa.P.Locale)
	p.NombreCanal, p.Yo, p.Roster, p.Gestiona = sa.P.Canal.Cabecera.Canal.Nombre, sa.Yo, sa.roster, sa.gestiona()
	p.Estado = Listo
	p.AlCerrar = sa.cerrarDerecho
	canal := sa.abierto
	p.AlReintentar = func() {
		if i := slices.IndexFunc(sa.canales, func(c api.RoomsChannel) bool { return c.ID == canal }); i >= 0 {
			sa.cargarRoster(sa.canalDe(sa.canales[i]))
		}
	}
	accion := func(m Miembro, llamada func(context.Context) (*api.RoomsMember, error), hecho string) {
		p.Ocupado, p.Aviso, p.ErrorAccion = m.ID, "", ""
		p.Refresh()
		pedir(sa, llamada, func(nuevo *api.RoomsMember, err error) {
			p.Ocupado = ""
			if err != nil {
				p.ErrorAccion = t.T(ClaveErrorMiembros(err), nil)
				p.Refresh()
				return
			}
			// De otra organización: es una invitación, entra al aceptar (ChatApp.tsx).
			if nuevo != nil && nuevo.Pending {
				p.Aviso = t.T("members.invited", i18n.Vars{"name": nuevo.Name})
				p.Refresh()
				return
			}
			sa.roster = slices.DeleteFunc(sa.roster, func(x Miembro) bool { return x.ID == m.ID })
			if nuevo != nil {
				sa.roster = append(sa.roster, miembroDe(*nuevo))
				OrdenarMiembros(sa.P.Locale, sa.roster)
			}
			p.Aviso = hecho
			sa.pintarRoster()
		})
	}
	p.AlAnadir = func(m Miembro) {
		accion(m, func(ctx context.Context) (*api.RoomsMember, error) {
			n, err := sa.S.AddChannelMember(ctx, canal, m.ID, m.Nombre)
			return &n, err
		}, t.T("members.added", i18n.Vars{"name": m.Nombre}))
	}
	p.AlPersona = sa.AbrirPersona
	if sa.denuncias() != nil {
		p.Bloqueado = sa.bloqueado
		p.AlDenunciar = func(m Miembro) { sa.AbrirDenuncia("", canal, m.ID, m.Nombre) }
		p.AlBloquear = func(m Miembro) { sa.AlternarBloqueo(canal, m.ID, m.Nombre, sa.bloqueado(m.ID)) }
	}
	p.AlQuitar = func(m Miembro) {
		accion(m, func(ctx context.Context) (*api.RoomsMember, error) {
			return nil, sa.S.RemoveChannelMember(ctx, canal, m.ID)
		}, t.T("members.removed", i18n.Vars{"name": m.Nombre}))
	}
	p.AlRol = func(m Miembro, admin bool) {
		rol, hecho := "member", t.T("members.adminRemoved", i18n.Vars{"name": m.Nombre})
		if admin {
			rol, hecho = "admin", t.T("members.adminGranted", i18n.Vars{"name": m.Nombre})
		}
		accion(m, func(ctx context.Context) (*api.RoomsMember, error) {
			n, err := sa.S.SetChannelMemberRole(ctx, canal, m.ID, rol)
			return &n, err
		}, hecho)
	}
	p.AlBuscarPersona = func(q string) {
		p.Buscando, p.ErrorBuscar = true, ""
		p.Refresh()
		pedir(sa, func(ctx context.Context) (api.RoomsPerson, error) {
			return sa.S.ResolvePerson(ctx, q)
		}, func(per api.RoomsPerson, err error) {
			p.Buscando = false
			if err != nil {
				p.ErrorBuscar = t.T(ClaveFalloBusqueda(err), nil)
				p.Refresh()
				return
			}
			p.Caja().PonerTexto("")
			p.AlAnadir(Miembro{ID: per.UserID, Nombre: nombreDe(per.Name, per.UserID), Externo: true, NombreSinCuenta: per.PlainName})
		})
	}
	equipo := sa.equipo
	pedir(sa, func(ctx context.Context) ([]api.RoomsMember, error) {
		return sa.S.TeamMembers(ctx, equipo)
	}, func(ms []api.RoomsMember, err error) {
		if err != nil {
			return // «No se pudo cargar el equipo» sale del propio panel
		}
		p.Equipo = p.Equipo[:0]
		for _, m := range ms {
			p.Equipo = append(p.Equipo, miembroDe(m))
		}
		sa.presenciaRoster()
		p.Refresh()
	})
	sa.miembros, sa.panel = p, PanelMiembros
	sa.presenciaRoster() // lo que ya se sabe (los directos), antes de pintar
	sa.P.Canal.Cabecera.Panel = PanelMiembros
	sa.P.PonerDerecho(p)
	sa.refrescarPresencia() // la del canal, al abrir y no al siguiente minuto
}

// MenuCanal es `channelHeaderMenuItems`: el menú del nombre del canal, que en un
// teléfono es la única puerta a los paneles que la banda esconde.
//
// Tras los paneles van «Ajustes de notificación» y, para quien administra el equipo
// en un canal de la casa, «Editar el tema» tras un separador. Cada entrada con su glifo.
func (sa *Sala) MenuCanal(disparador fyne.CanvasObject) {
	if c := sa.P.Canal.Cabecera.Canal; c.Clase == Directo && c.ID != "" {
		// El menú de fila ya contiene «Borrar chat», solo para esta persona.
		sa.MenuFila(c, disparador)
		return
	}
	t := sa.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	con := func(rotulo, cuerpo string, al func()) *ui.ElementoMenu {
		it := ui.NuevoElementoMenu(rotulo, iconos.Ninguno, al)
		it.Glifo = dibujo(cuerpo, iconos.TallaSM, "text-muted", v)
		return it
	}
	m := ui.NuevoMenu(
		ui.NuevoElementoMenu(t.T("channel.members", nil), iconos.Usuarios, func() { sa.AbrirPanel(PanelMiembros) }),
		con(t.T("panel.pinned", nil), glifoChincheta, func() { sa.AbrirPanel(PanelFijados) }),
		con(t.T("channel.saved", nil), glifoMarcador, func() { sa.AbrirPanel(PanelGuardados) }),
		con(t.T("channel.scheduledMessages", nil), glifoReloj, func() { sa.AbrirPanel(PanelProgramado) }),
		ui.NuevoElementoMenu(t.T("goDate.action", nil), iconos.Reloj, sa.AbrirIrAFecha),
	)
	m = ui.NuevoMenu(append(append(m.Elementos, sa.elementoReunion()...),
		ui.NuevoElementoMenu(t.T("notify.openSettings", nil), iconos.Campana, sa.AbrirAjustesAviso))...)
	if sa.denuncias() != nil {
		m.Elementos = append(m.Elementos,
			ui.NuevoElementoMenu(t.T("block.list", nil), iconos.Ninguno, sa.AbrirBloqueados))
		// La cola, para quien administra el equipo o la organización; al resto el
		// servicio le daría una cola vacía y no se le enseña la puerta.
		if sa.adminEquipo || sa.AdminOrg {
			m.Elementos = append(m.Elementos,
				ui.NuevoElementoMenu(t.T("moderation.title", nil), iconos.Ninguno, sa.AbrirDenuncias))
		}
		m = ui.NuevoMenu(m.Elementos...)
	}
	if sa.P.Lateral.PuedeGestionarApps { // la misma verja que su entrada del carril
		m = ui.NuevoMenu(append(m.Elementos,
			ui.NuevoElementoMenu(t.T("integrations.open", nil), iconos.Codigo, sa.AbrirIntegraciones))...)
	}
	// Lo que administra el canal: el tema y cerrarlo al equipo (pasarlo a privado).
	var gestion []fyne.CanvasObject
	if sa.P.Canal.Cabecera.PuedeEditarTema {
		gestion = append(gestion, ui.NuevoElementoMenu(t.T("channel.editTopic", nil), iconos.Ninguno, sa.EditarTema))
	}
	if c := sa.P.Canal.Cabecera.Canal; c.ID != "" && sa.puedeHacerPrivado(c) {
		gestion = append(gestion, ui.NuevoElementoMenu(t.T("channel.makePrivate", nil), iconos.Ninguno, func() { sa.PedirHacerPrivado(c) }))
	}
	if len(gestion) > 0 {
		m.Elementos = append(append(m.Elementos, ui.NuevoSeparadorMenu()), gestion...)
		m = ui.NuevoMenu(m.Elementos...)
	}
	// Salir y borrar también aquí, como en la web: en un teléfono el nombre del canal
	// es el camino a todo lo del canal.
	if c := sa.P.Canal.Cabecera.Canal; c.ID != "" {
		m.Elementos = append(m.Elementos, ui.NuevoSeparadorMenu(),
			ui.NuevoElementoMenu(t.T("channel.leave", nil), iconos.Ninguno, func() { sa.PedirSalir(c) }))
		if sa.puedeBorrar(c) {
			borrar := ui.NuevoElementoMenu(t.T("channel.delete", nil), iconos.Ninguno, func() { sa.PedirBorrarCanal(c) })
			borrar.Peligro = true
			m.Elementos = append(m.Elementos, borrar)
		}
		m = ui.NuevoMenu(m.Elementos...)
	}
	m.Rotulo = t.T("channel.menuAria", i18n.Vars{"name": sa.P.Canal.Cabecera.Canal.Nombre})
	m.AlInicio = true
	sa.menuCanal = m
	m.Mostrar(disparador)
}

// Olvidar removes decrypted process state when the Sytue account/tenant changes.
func (sa *Sala) Olvidar() {
	sa.Parar()
	sa.retirarEntrante()
	for key, stop := range sa.subidas {
		stop()
		delete(sa.subidas, key)
	}
	sa.cerrarDerecho()
	if sa.hilo != nil {
		sa.hilo.Compositor.Vaciar()
		sa.hilo = nil
	}
	sa.vista++
	sa.vistaHilo++
	sa.mensajes = nil
	// Lo del dispositivo es de cada persona: nada de la anterior se queda puesto.
	sa.recordatorios, sa.respuestas, sa.envios, sa.leidos = nil, nil, nil, nil
	sa.directorioOrg, sa.persona, sa.ultimoAviso = nil, nil, time.Time{}
	sa.extras.Recientes, sa.extras.desplegados = nil, nil
	sa.soltarSeleccion()
	sa.P.Canal.Compositor.ConCtrl = false
	sa.P.Lateral.Recordatorios, sa.P.Lateral.SoloSinLeer = 0, false
	sa.borradores = map[ambito]string{}
	sa.canales = nil
	clear(sa.retiradas)
	sa.roster = nil
	sa.equipo = ""
	sa.abierto = ""
	sa.raizHilo = ""
	sa.arrancada = false
	sa.Yo = ""
	sa.miniaturas.Vaciar()
	clear(sa.enlaces)
	clear(sa.claves)
	sa.resumen = ""
	sa.P.Canal.Cabecera.Canal = Canal{}
	sa.P.Canal.Compositor.NombreCanal = ""
	sa.P.Canal.Historial.NombreCanal = ""
	sa.P.Canal.Compositor.Vaciar()
	sa.P.Canal.Historial.Mensajes = nil
	sa.P.Canal.Derecho = nil
	sa.P.Canal.HayCanales = false
	sa.P.Canal.EstadoCanales = Cargando
	sa.P.Lateral.Canales = nil
	sa.P.Lateral.CanalID = ""
	sa.P.Lateral.Borradores = 0
	sa.P.SinCanal()
	sa.P.PonerPagina(nil)
	sa.P.Refrescar()
}

func (sa *Sala) seguridadMensaje(m api.RoomsMessage) string {
	if sa.Cifrado == nil {
		return ""
	}
	key := ""
	switch {
	case m.EncryptionError && sa.Cifrado.Preparando():
		key = "matrix.unlocking" // no es que no se pueda leer: todavía no
	case m.EncryptionError && m.RequiresOriginalDevice:
		key = "matrix.originalDeviceRequired"
	case m.EncryptionError:
		key = "matrix.unreadable"
	case m.MatrixEvent == nil && m.Type != "call":
		key = "matrix.legacy"
	case m.MatrixEvent != nil && !m.AuthenticityVerified:
		key = "matrix.senderUnverified"
	case m.MatrixEvent != nil && !m.IdentityVerified:
		key = "matrix.identityUnverified"
	}
	if key == "" {
		return ""
	}
	return sa.P.T.T(key, nil)
}

// Dialogs own their visibility; list panels keep the channel sidebar selection.
func (sa *Sala) abrirDialogo(clave string) bool {
	switch clave {
	case PanelCifrado:
		if sa.Cifrado != nil {
			sa.Cifrado.AbrirPanel()
		}
	case PanelExternas:
		sa.AbrirConversacionesExternas()
	case PanelIntegracion:
		sa.AbrirIntegraciones()
	default:
		return false
	}
	return true
}
