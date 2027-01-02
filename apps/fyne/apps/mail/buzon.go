// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"golang.org/x/text/collate"

	"git.sytue.eu/sytue/one/apps/fyne/peticion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/portapapeles"
)

// Buzón es Sytue Mail CON DATOS: habla con el servicio y rellena la Pantalla. Es el
// `MailApp.tsx` de la web sin su marcado —el marcado ya es la Pantalla— y cada flujo
// de aquí lleva al lado el nombre de la función de allí de la que sale.
//
// # En qué hilo corre cada cosa
//
// Todo el estado se toca en el hilo de la interfaz. Lo único que sale de él es la
// llamada al servicio, que corre en `Lanzar` y vuelve con `fyne.Do`. Así no hay
// cerrojos: un Buzón es de una ventana, y la ventana tiene un hilo.
//
// Una respuesta que llega tarde —la carpeta de antes, cuando ya se ha elegido otra—
// se tira por la VISTA: cada cambio de carpeta, etiqueta o búsqueda sube el número, y
// lo que vuelve con un número viejo no pinta. Es el `active = false` de cada efecto
// de la web.

// Servicio es lo que Sytue Mail le pide al servidor. Lo cumple *api.Mail; los
// guardianes le pasan un doble en memoria.
type Servicio interface {
	Mailboxes(ctx context.Context) ([]api.Mailbox, error)
	// Ilegibles es cuánto hay en el buzón que no se puede leer, y por eso no sale.
	Ilegibles(ctx context.Context) (int, error)
	Messages(ctx context.Context, carpeta, cursor string, limite int) ([]api.MailMessage, string, error)
	LabelMessages(ctx context.Context, etiqueta, cursor string, limite int) ([]api.MailMessage, string, error)
	Search(ctx context.Context, q string, desde, limite int) ([]api.MailMessage, error)
	Thread(ctx context.Context, hilo string) ([]api.MailMessage, error)
	Raw(ctx context.Context, id string) (io.ReadCloser, error)
	SetFlagMany(ctx context.Context, ids []string, marca string, poner bool) error
	Labels(ctx context.Context) ([]api.MailLabel, error)
	Quota(ctx context.Context) (api.MailQuota, error)
	Changes(ctx context.Context, desde string) (api.MailCambios, error)
	// Llegadas es el aviso de correo nuevo por SSE: no vuelve hasta que se corta.
	Llegadas(ctx context.Context, alLlegar func()) error
	// El triaje: mover y etiquetar en lote, y el borrado definitivo. DeleteMany dice
	// cuántos ya no están, también cuando falla a medias.
	MoveMany(ctx context.Context, ids []string, carpeta string) error
	ApplyLabel(ctx context.Context, etiqueta string, ids []string, poner bool) error
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) (int, error)
	// La baja de una lista de correo (List-Unsubscribe): el servidor la ejecuta.
	Unsubscribe(ctx context.Context, id string) (api.MailBaja, error)
	DoUnsubscribe(ctx context.Context, id string) (string, error)
	// Escribir: firma, direcciones «De», enviar, guardar y deshacer.
	Remitente
	// El gestor de «Etiquetas».
	GestorEtiquetas
	// La autorespuesta de vacaciones.
	Vacaciones
	// El gestor de «Carpetas».
	GestorCarpetas
	// Los «Alias de correo».
	GestorAlias
	// Las «Reglas de correo».
	GestorReglas
	// La firma S/MIME: bajar el ancla y subir el certificado propio.
	Firma
	// Buzones compartidos y delegación.
	GestorCompartidos
}

var _ Servicio = (*api.Mail)(nil)

// Los números de la web.
const (
	// PorPagina es `PAGE_SIZE`: lo que se pide de una vez, en carpeta y en búsqueda.
	PorPagina = 50
	// EsperaBusqueda es el debounce de la búsqueda: no se pregunta por cada tecla.
	EsperaBusqueda = 300 * time.Millisecond
	// SondeoBase y SondeoTope son `POLL_BASE_MS` y `POLL_MAX_MS`: cada cuánto se
	// pregunta por el delta de la bandeja abierta, y hasta dónde se espacia tras
	// errores seguidos.
	SondeoBase = 10 * time.Second
	SondeoTope = 120 * time.Second
	// TopeLlegadas es lo más que se espera para reabrir el flujo de llegadas caído.
	TopeLlegadas = time.Minute
	// casiAlFinal es cuántas filas antes del final se pide la página siguiente. La web
	// observa un centinela con `rootMargin: 200px`, que a 75,75 por fila son 2,6 filas.
	casiAlFinal = 3
)

// ordenRoles es `ROLE_ORDER`: las carpetas del sistema van primero y en este orden.
var ordenRoles = []string{"inbox", "drafts", "sent", "archive", "junk", "trash"}

// Buzon es el estado de Sytue Mail con datos.
type Buzon struct {
	P               *Pantalla
	S               Servicio
	ilegibleDicho   bool // el aviso de lo que no se puede leer ya salió
	porRevisarDicho bool // el aviso de envíos saltados o retenidos ya salió
	// AlCambiarDatos avisa al widget nativo de que el vivo ha traído cambios (el
	// sondeo o el flujo de eventos): lo que se ve en él lo lee su propia Fuente, que
	// mira siempre Recibidos (ADR 0078, enmienda del 2026-11-06). nil: nadie escucha.
	AlCambiarDatos func()
	// AlCambiarNoLeidos recibe los no leídos de «Todos los buzones de entrada» (Sytue
	// y las cuentas externas) cada vez que se rehace el árbol del lateral: es el número
	// del icono de la app. Sin él, el icono contaba los AVISOS de correo del Hub, que
	// suelen ser uno, y enseñaba un «1» tuviera los que tuviera. nil: nadie escucha.
	AlCambiarNoLeidos func(int)
	// Lanzar corre una llamada al servicio fuera del hilo de la interfaz. Los
	// guardianes la hacen síncrona: así no dependen de cuándo acabe una goroutine.
	Lanzar func(func())
	// Esperar es el temporizador del debounce y del sondeo. Los guardianes lo
	// sustituyen para no dormir.
	Esperar func(time.Duration, func()) (parar func())
	// Fondo corre lo que vive mientras la ventana está abierta —el flujo de
	// llegadas—. Los guardianes lo sustituyen para no dejar nada vivo.
	Fondo func(func())
	// Hub resuelve los intents entre apps («Crear evento») y Abridor abre el enlace en
	// la app que toca. Sin cualquiera de los dos, el botón no se ofrece.
	Hub     Intents
	Abridor api.Abridor
	// SinRooms omite «Compartir en Rooms» del lector (p. ej. en Sytue Office, donde no
	// hay Rooms de la suite a la que compartir).
	SinRooms bool
	// Apex es el dominio de la suite (vacío: producción) y Org la organización de la
	// sesión: con ellos se escribe el enlace de un correo que se comparte en Rooms.
	Apex string
	Org  func() string
	// Almacen es donde el redactor deja su copia local (`sesion.Almacen`, cifrado y por
	// persona y organización): lo escrito sin red o antes de un cierre forzado. Nil: sin
	// copia, como antes.
	Almacen *offline.Store
	// Drive guarda un adjunto como fichero de Drive, por un acto explícito. Sin él, el
	// botón «Guardar en Drive» no se ofrece.
	Drive Guardador
	// Explorador navega Drive para «Adjuntar de Drive», y URLDrive es su dirección
	// pública, con la que se escribe el enlace. Llegan con ConDrive.
	Explorador ExploradorDrive
	URLDrive   string
	// driveCifrado es el Drive de la bóveda del buzón privado (ConDriveCifrado), que es
	// también Drive y Explorador; nil con el del servidor.
	driveCifrado *driveCifrado
	// Invitaciones lee y contesta las invitaciones de calendario del lector, y fmto es
	// el estado del lector con formato (formato_lector.go). Nil: como siempre.
	Invitaciones Invitaciones
	fmto         *estadoFormato
	// Contactos sugiere direcciones al escribir en Para, CC y CCO. Sin él, se escriben
	// a mano. Libreta es «Elegir de Contactos», y URLContactos, la de la app.
	Contactos    Buscador
	Libreta      Libreta
	URLContactos string
	// fichas son los remitentes que ya tienen ficha en Contacts (correo en minúsculas →
	// id), y anadiendoFicha, las altas en camino: «Añadir a Contactos» (libreta.go).
	fichas         map[string]string
	anadiendoFicha map[string]bool
	// ElegirFicheros es el panel de abrir del sistema («Adjuntar del equipo»). BLOQUEA:
	// se llama desde `pedir`. Los guardianes lo sustituyen.
	ElegirFicheros func() ([]string, error)
	// ElegirImagenes es el mismo panel filtrado a imágenes, para la imagen del cuerpo.
	ElegirImagenes func() ([]string, error)
	// Asistir es Sytue AI (`api.IA.Asistir`): con él, el redactor lleva el asistente al
	// final de su barra. Sin él (sin servicio), no sale.
	Asistir func(context.Context, api.PeticionIA) (string, error)
	// LeerHTML es el HTML del portapapeles del sistema, para pegar con formato. Los
	// guardianes lo sustituyen.
	LeerHTML func() (string, error)
	// Nombre es cómo se llama quien ha entrado (`session.user.name`), para el «De». Sin él,
	// el correo sale con la dirección sola.
	Nombre func(context.Context) (string, error)
	// Entrar vuelve a iniciar sesión en Sytue ID (`sesion.Suite.Entrar`). BLOQUEA hasta
	// volver del navegador. Sin él, una sesión caducada se dice pero no se ofrece botón.
	Entrar              func(context.Context) error
	CorreoExterno       CorreoExterno
	AutorizarCorreo     func(context.Context, string, string, ...string) (string, error)
	cerrarCorreoExterno func()
	correoAbierto       *correoExterno
	// cuentasDialogo son las cuentas que listó el diálogo: una recién conectada se
	// abre antes de que el resumen la traiga (cuentaExterna).
	cuentasDialogo []api.ExternalMailAccount
	// externa es la carpeta externa, o el buzón unificado, a la vista
	// (buzon_externo.go); nil, una vista de Sytue. mezcla es lo pedido y no enseñado de
	// cada carpeta del buzón unificado; mezclaCaida, que alguna no contestó; errorExterno, lo que dijo
	// el proveedor al no dejar leer; masExternos, que se pidió más de una página (el
	// refresco de 30 s ya no reemplaza la lista), y pararExterno, ese refresco.
	externa      *VistaExterna
	mezcla       []fuenteMezcla
	mezclaCaida  bool
	errorExterno string
	masExternos  bool
	pararExterno func()
	// resumenExternas es el último `GET /external-mail/summary`: las cuentas con buzón,
	// cada una con su estado y sus carpetas, de donde sale el lateral (arbolDeBuzones).
	resumenExternas []api.ExternalMailAccountSummary
	// cargandoExternas dice si hay un resumen en camino; externasPendientes es la
	// última lista del diálogo que llegó mientras tanto (useExternalAccounts en la web).
	cargandoExternas   bool
	externasPendientes *api.ExternalMailAccounts
	// esperandoCarpeta dice que la carpeta recordada es de una cuenta externa, o un
	// buzón unificado, y se abre al llegar el resumen (carpeta_recordada.go).
	esperandoCarpeta bool
	// NotificarSistema entrega al sistema operativo los avisos de correo nuevo
	// (Sytue en bóveda y cuentas externas, notificaciones.go). Nil: no anuncia.
	NotificarSistema    func(AvisoCorreo)
	avisadosSytue       map[string]bool
	baseSytueLista      bool
	pidiendoBaseSytue   bool
	externasBase        map[string]*vigiliaBuzon
	avisoExterno        *api.MailMessage
	pararVigiliaExterna func()

	ctx         context.Context
	cancelar    context.CancelFunc
	ciclo       uint64
	identidad   string
	redacciones map[string]redaccionSuspendida

	carpetas []api.Mailbox
	// logos son los del avatar de cada dominio remitente (logos.go), y
	// pendienteLogos, que ya hay un repintado esperando a la tanda que llega.
	logos          map[string]*estadoLogo
	pendienteLogos bool
	etiquetas      []api.MailLabel
	carpetaID      string
	etiquetaID     string
	// compartidos son los buzones ajenos con acceso; compartido, el que se ve (nil,
	// el propio) y carpetaComp, su Recibidos.
	// peticion es la franja del buzón compartido abierto; buzonDelAviso, el del aviso
	// de una petición que se atiende; reabrir, el que se vuelve a abrir al llegar la
	// lista (compartidos.go).
	peticion      peticion.Estado
	buzonDelAviso string
	reabrir       string
	compartidos   []api.MailShared
	compartido    *api.MailShared
	carpetaComp   string
	// mensajes es la carpeta o la etiqueta, y resultados la búsqueda. Se guardan los
	// sobres del SERVICIO y no las conversaciones: el triaje, el delta y la
	// paginación trabajan por mensaje, y plegarlos es barato.
	mensajes   []api.MailMessage
	resultados []api.MailMessage
	cursor     string
	pidiendo   bool // hay una página siguiente en camino
	consulta   string
	// buscaMas es `searchHasMore`: la última página de resultados vino llena.
	buscaMas bool
	// hiloID es la conversación abierta, hilo su versión COMPLETA (atraviesa
	// carpetas) y cuerpos lo que ya se ha leído del .eml, por id de mensaje.
	hiloID  string
	hilo    []api.MailMessage
	cuerpos map[string]Cuerpo
	// juntando es cuántas veces se están leyendo varios a la vez (conCuerpos).
	juntando int

	// leyendoTodo es «Marcar todo como leído» en camino (leertodo.go).
	leyendoTodo bool

	// cursorAtajo es la fila donde se quedó j/k: tras archivar, la siguiente ocupa su
	// sitio y j/k sigue desde ahí.
	cursorAtajo int
	// irPendiente es cuándo se pulsó la «g» de «ir a» (cero, ninguna): la tecla
	// siguiente elige la carpeta (atajos.go, `atajoDeIr`).
	irPendiente time.Time
	// vuelven es cuándo vuelve cada hilo de «Pospuestos» (posponer.go); nil fuera de
	// ella, donde cada fila lleva su fecha de llegada.
	vuelven map[string]time.Time
	// ultimoTriaje es el último movimiento que se puede deshacer —el del «Deshacer» de su
	// aviso—, para «z». Uno solo, como Gmail: «z» deshace el último, no la historia.
	ultimoTriaje *triajeDeshacible
	// avanceTrasCargar es el hilo cuyo «Más antigua» (o j) pidió la página siguiente
	// desde la última conversación cargada: al llegar, se abre la de detrás.
	avanceTrasCargar string
	// paginasFiltro son las páginas pedidas seguidas por un filtro que no deja ver
	// nada (tope TopePaginasFiltro).
	paginasFiltro int
	// listaCaducada dice que la carpeta de debajo de una búsqueda cambió (se deshizo un
	// movimiento) y que al salir de la búsqueda hay que volver a pedirla.
	listaCaducada bool
	// ancla es la fila del último clic en una casilla: de ahí sale el rango de
	// Mayúsculas + clic. -1 es ninguna.
	ancla int

	// La identidad del redactor —firma y direcciones «De»— y el redactor abierto.
	firma, principal, nombre string
	// plantillas son las de respuesta de la cuenta, para el menú del redactor (plantillas.go).
	plantillas []api.MailTemplate
	alias      []string
	redaccion  *redaccion
	// escrito es el texto tal cual (original o adjunto) en el que se ha elegido algo, y
	// escritoVivo, si su diálogo sigue abierto (vista_previa.go).
	escrito     *textoLargo
	escritoVivo func() bool
	// porAdjuntar son los ficheros que esperan a su tanda, y pararAdjuntar esa espera
	// (AdjuntarANuevo).
	porAdjuntar   []string
	pararAdjuntar func()
	// copiasEnVuelo son las copias locales de redactores ya cerrados cuyo guardado aún
	// no ha contestado: «Redactar» no las recupera, o el borrador saldría dos veces.
	copiasEnVuelo map[string]bool
	// respuestas son los envíos retenidos en la ventana de deshacer que contestan a un
	// correo, por id del envío: el original se marca respondido al cumplirse el plazo.
	respuestas map[string]*respuestaRetenida
	// AjustesOcultos son las filas de la página de ajustes que no se ofrecen, por su
	// clave (PaginaAjustes.Ocultas). Nil: todas.
	AjustesOcultos map[string]bool
	// Preferencias es donde se guardan «Deshacer el envío» y «Lectura» (preferencias.go):
	// el almacén por persona de la sesión. Nil: valen lo que dure la ventana, y se
	// quedan en deshacerSinAlmacen y lecturaSinAlmacen.
	Preferencias       AlmacenAjustes
	deshacerSinAlmacen int
	lecturaSinAlmacen  lecturaGuardada
	sinAlmacen         map[string]string // lo demás del dispositivo, por clave (en_el_dispositivo.go)
	// sinResponder son los envíos vencidos que nadie ha contestado (recordatorios.go).
	sinResponder []AvisoDeRespuesta
	// bajasHechas son los mensajes de cuya lista ya se pidió la baja aquí.
	bajasHechas map[string]bool
	// AjustesDelDispositivo dice que esas dos filas se guardan en este dispositivo y no
	// en la cuenta, y la página lo dice («En este dispositivo»). Solo con el correo en
	// la bóveda, que es cuando en la web dejan de ser de la cuenta.
	AjustesDelDispositivo bool
	// autorespuestas es lo que contestó el servidor de cada cuenta sobre su respuesta
	// automática la última vez que se abrieron los Ajustes, por cuenta; solo con un
	// servicio que cumple api.MailRespuestas (la edición local, respuesta_cuenta.go).
	// vueltaAutorespuestas descarta lo que llega de una pregunta anterior.
	autorespuestas       map[string]autorespuesta
	vueltaAutorespuestas int
	// URLCuenta es «Clientes de correo»: dónde se crean las contraseñas de aplicación,
	// en Sytue ID (`${idBaseUrl}/account#app-passwords`). Vacía, no se ofrece.
	URLCuenta string

	vista        int
	hiloPedido   string // el de un aviso que llegó antes que la primera lista
	pararBusca   func()
	pararSondeo  func()
	estadoDelta  string
	esperaSondeo time.Duration
	// deltaEnCurso dice que hay un delta en camino, y otraVuelta, que llegó correo
	// mientras tanto: al volver se pregunta otra vez sin esperar.
	deltaEnCurso, otraVuelta bool
	segundoPlano             bool
	// sinRed es lo que dijo la última respuesta (sin_red.go), y vistaSoloLectura, si la vista
	// ya lo era con red: un buzón compartido o una cuenta POP3.
	sinRed, vistaSoloLectura bool
	// pararLeido para el reloj de «Tras 3 segundos» (al_abrir.go); nil, no corre.
	pararLeido func()
	// conocidos es lo encontrado de cada dirección al mirar si es la primera vez que
	// escribe, una vez por sesión; nil, en camino.
	conocidos map[string][][]Encontrado
	// recordados son los recordatorios que ya han llegado (recuerdame.go).
	recordados []AvisoDeRecordatorio
	// bajada es la descarga de la selección en marcha (lote.go).
	bajada *bajadaEnLote
	// falloMas dice que la última página que se pidió no vino: el cursor se conserva.
	falloMas bool
	// soloCarpeta acota los resultados de la búsqueda a la carpeta de debajo.
	soloCarpeta bool
	// enPantalla es la clave de la vista que se enseña, sitios dónde se quedó la lista de
	// cada una y porVolver, que la de ahora aún no se ha puesto en el suyo; arriba pide que
	// la próxima carga la deje al principio (sitio.go).
	enPantalla string
	sitios     map[string]sitioLista
	porVolver  bool
	arriba     bool
}

// Cuerpo es lo que se enseña de un mensaje abierto.
type Cuerpo struct {
	Texto string
	// ConFormato dice que el correo traía HTML: lo que se ve es texto y no su maqueta,
	// y el lector lo avisa con `reader.plainTextOnly`.
	ConFormato bool
	// TextoPropio dice que Texto es la parte de texto que el propio correo trae, y no el
	// HTML pasado a texto: solo entonces el lector con formato ofrece «Ver como texto sin
	// formato», como la web (`CuerpoConFormato`), que no se la inventa desde el HTML.
	TextoPropio bool
	// Fallo dice que el .eml no se pudo bajar: se queda el extracto del sobre. SinRed, que
	// fue por falta de conexión.
	Fallo, SinRed bool
	// HTML es el cuerpo con formato ya saneado (`SanearHTML`), solo cuando el lector
	// pinta formato (ConFormato, formato_lector.go). Vacío: se pinta Texto, como siempre.
	HTML string
	// original es el HTML tal como vino, para pintarlo con sus cajas (paraPantalla), y medios,
	// las condiciones de sus `@media`. Sin él se pinta HTML.
	original string
	medios   []string
	// Adjuntos son las partes que no son el cuerpo, con sus bytes: salen del mismo
	// .eml, así que descargarlos o guardarlos en Drive no pide nada más al servidor.
	Adjuntos []eml.Adjunto
	// Baja es lo que anuncia su List-Unsubscribe (bajaPropia).
	Baja eml.Unsubscribe
	Hallazgos
}

// textoLeido es el texto que se ve en el lector: si pinta el HTML, el suyo, sin los destinos
// de los enlaces que Texto lleva escritos y ahí no salen.
func (c Cuerpo) textoLeido() string {
	if c.HTML != "" && !c.TextoPropio {
		return htmltext.Text(c.HTML)
	}
	return c.Texto
}

// NuevoBuzon cablea la Pantalla con el servicio. No pide nada: eso es Arrancar.
func NuevoBuzon(p *Pantalla, s Servicio) *Buzon {
	b := &Buzon{
		P: p, S: s,
		Lanzar:         func(f func()) { go f() },
		Fondo:          func(f func()) { go f() },
		ElegirFicheros: ficheros.Elegir,
		ElegirImagenes: func() ([]string, error) { return ficheros.ElegirImagenes(p.T.T("editor.image", nil)) },
		LeerHTML:       portapapeles.HTML,
		Esperar:        esperar,
		ctx:            context.Background(),
		cuerpos:        map[string]Cuerpo{},
		ancla:          -1,
	}
	p.Menu.AlElegirCarpeta = b.ElegirCarpeta
	p.Menu.AlElegirEtiqueta = b.ElegirEtiqueta
	p.Menu.AlElegirCompartido = b.ElegirCompartido
	// Una carpeta se abre en el panel principal; sin carpeta, la cuenta en el diálogo,
	// para volver a iniciar sesión.
	p.Menu.AlAbrirExterna = func(id, carpeta string) {
		if carpeta != "" {
			b.ElegirExterna(id, carpeta)
			return
		}
		b.P.CerrarCajon()
		b.abrirCorreoExternoEn(id)
	}
	p.Menu.AlAbrirUnificado = b.ElegirUnificado
	p.Menu.AlPlegarRama = b.plegarRama
	p.Menu.AlPlegarCuenta = b.plegarCuenta
	p.Menu.CuentasAbiertas = cuentasRecordadas()
	p.Menu.LogoCuenta = b.logoDeCuenta
	p.Menu.AlAnadirExterna = func() { b.P.CerrarCajon(); b.abrirCorreoExterno() }
	p.Menu.AlReintentarExternas = b.cargarExternas
	p.Menu.AlReintentarCarpetas = b.cargarCarpetas
	p.Menu.AlRefrescar = b.Refrescar
	p.Menu.AlGestionarEtiquetas = func() { b.P.CerrarCajon(); b.verEtiquetas() }
	p.Menu.AlGestionarCarpetas = func() { b.P.CerrarCajon(); b.verCarpetas() }
	p.Menu.AlAjustes = b.verAjustes
	p.Bandeja.AlElegir = b.Abrir
	p.Bandeja.Logo, p.Lector.Logo = b.LogoDe, b.LogoDe
	p.Bandeja.AlBuscar = b.Buscar
	p.Bandeja.AlFiltrar = b.ElegirFiltro
	p.Bandeja.AlCategoria = b.ElegirCategoria
	p.Bandeja.AlSeguirFiltro = b.seguirFiltrando
	p.AlCambiarModoMovil = func(bool) {
		if b.hayLista() {
			b.pintarLista()
		} else {
			b.P.Bandeja.Refresh()
		}
	}
	p.Bandeja.AlReintentar = b.Reintentar
	p.Bandeja.Refresco.Actualizar = b.actualizarAlTirar
	p.Bandeja.Refresco.Puede = func() bool {
		return b.S != nil && b.ctx != nil && b.ctx.Err() == nil && !b.segundoPlano &&
			p.Bandeja.Estado != Cargando && p.Bandeja.Estado != SinPermiso &&
			!p.Bandeja.CargandoMas && p.Bandeja.CuantasMarcadas() == 0
	}
	p.Bandeja.Refresco.Revision = func() uint64 { return ui.RevisionLista(b.vista) }
	p.Bandeja.AlFinal = b.MasPagina
	p.Bandeja.AlMarcar = b.marcarFila
	p.Bandeja.AlVaciar = b.pedirVaciado
	p.Bandeja.AlLeerTodo = b.leerTodo
	p.Lector.AlDesplegar = b.pedirCuerpo
	p.Lector.Cuerpo = b.cuerpo
	p.Lector.AlDarseDeBaja = b.darseDeBaja
	p.Menu.AlRedactar, p.Bandeja.AlRedactar, p.Lector.AlRedactar = b.Redactar, b.Redactar, b.Redactar
	p.Lector.AlResponder = b.responder
	p.Lector.AlCitar = func(m Mensaje, texto string) { b.responderCitando(m, Responder, texto) }
	p.Lector.AlEnviarRapida, p.Lector.AlResponderCon, p.Lector.AlDescartarRapida = b.enviarRapida, b.responderCon, b.descarteRapido
	p.Lector.EsPropia = func(d string) bool {
		return slices.ContainsFunc(b.direccionesPropias(), func(p string) bool { return mismaDireccion(p) == mismaDireccion(d) })
	}
	p.Lector.AlNavegar = func(siguiente bool) { b.moverCursor(siguiente, false) }
	p.Menu.AlAbrir = b.abrirAjuste
	p.AlVolver = b.cerrarLector
	p.Lector.AlDescargarAdjunto = b.descargarAdjunto
	p.Lector.AlCopiarDireccion = func(d string) {
		fyne.CurrentApp().Clipboard().SetContent(d)
		b.avisar(ui.AvisoExito, "reader.addressCopied", nil)
	}
	p.Lector.AlOriginal = b.descargarOriginal
	p.Bandeja.AlAbrirAviso, p.Bandeja.AlQuitarAviso = b.AbrirHilo, b.quitarAviso
	p.Bandeja.Busquedas = b.busquedas
	p.Bandeja.AlCambiarBusquedas = b.cambiarBusquedas
	p.Bandeja.NombreDeBusqueda = func(q string) string { return nombreDeBusqueda(q, b.nombresDeBusqueda()) }
	p.Menu.AlIrA = func() { b.verIrA() }
	p.Menu.AlCrearEtiqueta = b.crearEtiqueta
	p.Menu.AlReintentarEtiquetas, p.Menu.AlReintentarCuota = b.cargarEtiquetas, b.cargarCuota
	p.Menu.AlVerLoQueOcupa = func() { b.verLoQueOcupa() }
	p.Menu.AlBuscarGuardada, p.Menu.AlRenombrarBusqueda, p.Menu.AlQuitarBusqueda = b.buscarGuardada, b.renombrarBusqueda, b.quitarBusqueda
	p.Lector.AlVerAdjunto, p.Lector.AlDescargarTodo = b.verAdjunto, b.descargarTodo
	p.Lector.AlCopiarCodigo = b.copiarCodigo
	p.Lector.AlReenviarAdjunto, p.Lector.AlUsarComoNuevo, p.Lector.AlVerOriginal = b.reenviarComoAdjunto, b.usarComoNuevo, b.verOriginal
	p.Lector.AlAbrirEnlace, p.Lector.AlCopiarEnlace = b.abrirEnlace, b.copiar
	p.Lector.AlReintentar, p.Lector.AlReleer = b.reintentarHilo, b.releerCuerpo
	p.Lector.VaAMas = func(m Mensaje) bool { return MasDestinatarios(m, b.direccionesPropias()) }
	p.Lector.AlTamano = b.ponerTamanoTexto
	p.Lector.PrimeraVez = b.esPrimeraVez
	p.Lector.AlAdjuntosDelHilo, p.Lector.AlCopiarConversacion = b.verAdjuntosDelHilo, b.copiarConversacion
	p.Lector.AlImprimir = b.imprimirConversacion
	p.Lector.AlEnlaces = b.verEnlaces
	p.Lector.Importante, p.Lector.AlImportante = b.esImportante, b.marcarImportante
	p.Lector.AlLimpiar = b.limpiarRemitente
	p.Lector.AlCrearEtiqueta = b.crearEtiqueta
	p.Bandeja.AlQuitarRecordatorio = b.quitarRecordatorio
	p.Bandeja.AlAcotar = b.acotarBusqueda
	return b
}

// ConDrive engancha Drive: con él aparece «Guardar en Drive» junto a cada adjunto.
//
// Si además sabe navegar (*api.Drive sí), el redactor ofrece «Adjuntar de Drive».
func (b *Buzon) ConDrive(d Guardador) *Buzon {
	b.Drive, b.Explorador, b.driveCifrado = d, nil, nil
	b.P.Lector.AlGuardarEnDrive = nil
	if d != nil {
		b.P.Lector.AlGuardarEnDrive = b.guardarEnDrive
	}
	if e, ok := d.(ExploradorDrive); ok {
		b.Explorador = e
	}
	return b
}

// ConImportar engancha «Trae tu correo» (`ImportData domains={['mail','contacts']}`,
// la pieza común `ui.ImportarDatos`) al pie del menú: aparece si la organización tiene
// conectado Google o Microsoft 365, y al acabar una importación la lista se recarga
// sola. alPolitica abre la política de privacidad del DataFlow.
func (b *Buzon) ConImportar(i *api.Integraciones, alPolitica func()) *Buzon {
	d := ui.NuevoImportarDatos(b.P.T, i, "mail", "contacts")
	d.AlPolitica = alPolitica
	d.AlTerminar = b.cargarLista
	d.AlCambiar = b.P.Refrescar
	b.P.Menu.Importar = d
	return b
}

// ConHub engancha el Hub y el abridor de apps: con ellos aparece «Crear evento».
func (b *Buzon) ConHub(h Intents, a api.Abridor) *Buzon {
	b.Hub, b.Abridor = h, a
	b.P.Lector.AlCrearEvento, b.P.Lector.AlCompartirEnRooms = nil, nil
	if h != nil && a != nil {
		b.P.Lector.AlCrearEvento = b.crearEvento
	}
	if a != nil && !b.SinRooms {
		b.P.Lector.AlCompartirEnRooms = b.compartirEnRooms
	}
	return b
}

func esperar(d time.Duration, f func()) func() {
	t := time.AfterFunc(d, func() { fyne.Do(f) })
	return func() { t.Stop() }
}

// pedir hace una llamada fuera del hilo de la interfaz y vuelve a él con el
// resultado. Es la única puerta al servicio: todo lo que tarda pasa por aquí.
func pedir[T any](b *Buzon, llamada func(context.Context) (T, error), luego func(T, error)) {
	ctx, ciclo := b.ctx, b.ciclo
	b.Lanzar(func() {
		if ctx.Err() != nil {
			return
		}
		v, err := llamada(ctx)
		fyne.Do(func() {
			if ctx.Err() == nil && ciclo == b.ciclo {
				luego(v, err)
			}
		})
	})
}

// Arrancar pide lo que la pantalla necesita para empezar: carpetas —que eligen
// Recibidos y cargan su lista—, etiquetas y espacio.
func (b *Buzon) Arrancar(ctx context.Context) {
	if b.cancelar != nil {
		b.cancelar()
	}
	ctx, b.cancelar = context.WithCancel(ctx)
	b.ctx = ctx
	ciclo := b.ciclo + 1
	b.ciclo = ciclo
	// Los callbacks del ciclo anterior ya no pueden soltar sus peticiones.
	b.pidiendoBaseSytue = false
	for _, v := range b.externasBase {
		v.enCurso = false
	}
	b.juntando = 0 // los del ciclo anterior ya no contestan
	// Los guardados del ciclo anterior ya no contestan: sus copias vuelven a ser de
	// «Redactar».
	b.copiasEnVuelo = nil
	// Un ciclo nuevo descarta lo pedido en el anterior, logos incluidos: sin esto, un
	// dominio que se pidió y no llegó a contestar se quedaba sin logo toda la sesión.
	b.logos = nil
	//nolint:contextcheck // Estas cargas toman el contexto de vida guardado en b.ctx.
	b.cargarCarpetas()
	//nolint:contextcheck // Estas cargas toman el contexto de vida guardado en b.ctx.
	b.cargarEtiquetas()
	//nolint:contextcheck // Estas cargas toman el contexto de vida guardado en b.ctx.
	b.cargarCuota()
	//nolint:contextcheck // La firma y los alias usan la misma vida guardada en b.ctx mediante pedir.
	b.cargarIdentidad()
	//nolint:contextcheck // Estas cargas toman el contexto de vida guardado en b.ctx.
	b.cargarProgramados()
	//nolint:contextcheck // Estas cargas toman el contexto de vida guardado en b.ctx.
	b.cargarCompartidos()
	//nolint:contextcheck // Usa la vida guardada en b.ctx.
	b.cargarExternas()
	b.sondear()
	if d := b.P.Menu.Importar; d != nil {
		d.CargarCon(ctx)
	}
	b.Fondo(func() {
		api.Escuchar(ctx, TopeLlegadas, func(ctx context.Context) error {
			return b.S.Llegadas(ctx, func() {
				fyne.Do(func() {
					if ctx.Err() == nil && ciclo == b.ciclo {
						//nolint:contextcheck // El evento usa la vida del buzón guardada en b.ctx, ya contrastada con este SSE.
						b.llegada()
					}
				})
			})
		})
	})
}

// ---- Carpetas, etiquetas y espacio ----

// ordenarCarpetas es `sortMailboxes`: las del sistema por su rol y las de la persona
// por nombre con el orden del idioma (la Ä alemana y la Ñ no se colocan igual).
func ordenarCarpetas(l i18n.Locale, cs []api.Mailbox) []api.Mailbox {
	return ordenarPorRol(l, cs, func(m api.Mailbox) (string, string) { return m.Role, m.Name })
}

// ordenarCarpetasExternas es el mismo `sortMailboxes` sobre las carpetas de una cuenta
// externa, que llegan en el orden del proveedor —Gmail da la Papelera antes que
// Recibidos— y con el mismo vocabulario de roles. Los casos que comparte con la web
// están en `testdata/carpetas-externas.json`.
func ordenarCarpetasExternas(l i18n.Locale, cs []api.ExternalMailFolder) []api.ExternalMailFolder {
	return ordenarPorRol(l, cs, func(f api.ExternalMailFolder) (string, string) { return f.Role, f.Name })
}

// ordenarPorRol ordena cualquier carpeta que sepa decir su rol y su nombre.
func ordenarPorRol[C any](l i18n.Locale, cs []C, rolYNombre func(C) (string, string)) []C {
	pos := func(c C) float64 {
		rol, _ := rolYNombre(c)
		// «Pospuestos» justo debajo de Recibidos, como `sortMailboxes`: es la Entrada
		// en espera. Fuera de ordenRoles porque no es un buzón que se unifique.
		if rol == "snoozed" {
			return 0.5
		}
		if rol != "" {
			if i := slices.Index(ordenRoles, rol); i >= 0 {
				return float64(i)
			}
		}
		return 99
	}
	col := collate.New(l.Tag())
	out := slices.Clone(cs)
	slices.SortStableFunc(out, func(a, c C) int {
		if d := cmp.Compare(pos(a), pos(c)); d != 0 {
			return d
		}
		_, na := rolYNombre(a)
		_, nc := rolYNombre(c)
		return col.CompareString(na, nc)
	})
	return out
}

func (b *Buzon) cargarCarpetas() {
	b.P.Menu.EstadoCarpetas = Cargando
	// Sin nada a la vista, la lista espera por las carpetas y TAMBIÉN está cargando:
	// recién abierta la bóveda descifrarlas tarda, y hasta que llegaban se quedaba en el
	// «sin acceso» de olvidarBuzon.
	if b.sinVista() {
		b.P.Bandeja.Estado = Cargando
	}
	b.P.Refrescar()
	pedir(b, b.S.Mailboxes, func(cs []api.Mailbox, err error) {
		b.mirarRed(err)
		if err != nil {
			b.P.Menu.EstadoCarpetas = Error
			// La lista TAMBIÉN lo dice: en un teléfono el menú es un cajón cerrado y
			// su aviso no se ve (medido en la web el 2026-09-09 a 390 px).
			b.P.Bandeja.Estado = estadoDe(err)
			b.P.Refrescar()
			return
		}
		b.ponerCarpetas(cs)
		b.avisarDeLoIlegible()
		b.avisarEnviosPorRevisar()
		// La última carpeta elegida en este dispositivo; sin ella, Recibidos.
		if b.sinVista() && b.abrirLaRecordada() {
			return
		}
		b.P.Refrescar()
	})
}

// avisarDeLoIlegible dice, una vez, que en el buzón hay algo que no se puede enseñar.
func (b *Buzon) avisarDeLoIlegible() {
	if b.ilegibleDicho {
		return
	}
	pedir(b, b.S.Ilegibles, func(n int, err error) {
		if err == nil && n > 0 && !b.ilegibleDicho {
			b.ilegibleDicho = true
			b.P.Avisar(ui.AvisoAdvertencia, b.P.T.T("list.unreadable", nil), "")
		}
	})
}

// ponerCarpetas deja las carpetas en el menú y el contador de Recibidos donde el
// sistema lo enseñe (el Dock en macOS): `ponerBadge` de la web.
func (b *Buzon) ponerCarpetas(cs []api.Mailbox) {
	b.carpetas = ordenarCarpetas(b.P.Locale, cs)
	b.P.Menu.Carpetas = b.P.Menu.Carpetas[:0]
	for _, c := range b.carpetas {
		b.P.Menu.Carpetas = append(b.P.Menu.Carpetas, carpetaDe(c))
	}
	b.P.Menu.EstadoCarpetas = Listo
	if len(b.carpetas) == 0 {
		b.P.Menu.EstadoCarpetas = Vacio
	}
	b.ponerArbol()    // los no leídos de Sytue cuentan en «Buzones»
	b.ponerAcciones() // los destinos del triaje salen de las carpetas
	b.iniciarBaseSytue()
}

// refrescarContadores es `refreshMailboxCounts`: vuelve a pedir las carpetas para
// que el número del lateral diga la verdad, sin tocar la selección ni la lista.
// `luego` corre al volver, haya ido bien o no: el gestor de carpetas se repinta ahí.
func (b *Buzon) refrescarContadores(luego ...func()) {
	pedir(b, b.S.Mailboxes, func(cs []api.Mailbox, err error) {
		if err == nil {
			b.ponerCarpetas(cs)
			b.P.Refrescar()
		}
		for _, f := range luego {
			f()
		}
	})
	if b.P.Menu.Programados > 0 {
		b.cargarProgramados() // alguno puede haber salido ya
	}
}

// cargarProgramados cuenta los envíos que esperan su hora; si no se puede, sin número.
func (b *Buzon) cargarProgramados() {
	pedir(b, b.S.Scheduled, func(xs []api.MailScheduled, err error) {
		if err != nil {
			xs = nil
		}
		b.P.Menu.Programados = len(xs)
		b.P.Refrescar()
	})
}

func (b *Buzon) cargarEtiquetas() {
	pedir(b, b.S.Labels, func(es []api.MailLabel, err error) {
		if err != nil {
			// Sin etiquetas la bandeja sigue; el lateral dice que no se han podido leer.
			if b.etiquetas == nil {
				b.P.Menu.EstadoEtiquetas = Error
				b.P.Refrescar()
			}
			return
		}
		b.P.Menu.EstadoEtiquetas = Listo
		b.etiquetas = es
		registro := make([]Etiqueta, 0, len(es))
		for _, e := range es {
			registro = append(registro, Etiqueta{ID: e.ID, Nombre: e.Name, Color: e.Color, SinLeer: e.UnreadEmails})
		}
		// Un solo registro para las tres: el menú, los chips de la lista y los menús
		// «Etiquetar» del lector.
		b.P.Menu.Etiquetas, b.P.Bandeja.Etiquetas, b.P.Acciones.Etiquetas = registro, registro, registro
		b.ponerLote() // la barra de selección lleva las suyas
		b.P.Refrescar()
	})
}

// cargarCuota alimenta el medidor del pie: `StorageMeter.tsx`.
func (b *Buzon) cargarCuota() {
	pedir(b, b.S.Quota, func(q api.MailQuota, err error) {
		m := b.P.Menu
		if err != nil {
			m.EstadoCuota = Error
		} else {
			m.EstadoCuota, m.CuotaFraccion, m.CuotaPorcentaje, m.CuotaUso, m.CuotaNota = Cuota(b.P.T, b.P.Locale, q)
			m.CuotaDe = b.P.T.T("storage.of", i18n.Vars{"total": i18n.FormatBytes(b.P.Locale, float64(q.QuotaBytes))})
		}
		b.P.Refrescar()
	})
}

// ---- La vista: carpeta, etiqueta o búsqueda ----

// ElegirCarpeta abre una carpeta. Borra la búsqueda y la etiqueta, como el `onClick`
// de un SidebarItem de carpeta.
func (b *Buzon) ElegirCarpeta(c Carpeta) {
	b.recordarCarpeta(carpetaRecordada{Tipo: recordadaBuzon, ID: c.ID, Rol: c.Rol})
	b.verCarpeta(c)
}

// verCarpeta abre la carpeta sin recordarla: lo que se abre solo (al arrancar, o al
// desconectarse la cuenta a la vista) no pisa la que eligió la persona.
func (b *Buzon) verCarpeta(c Carpeta) {
	b.P.Bandeja.Filtro = FiltroTodas // otra vista empieza sin filtro
	b.P.Bandeja.Categoria = CategoriaPrincipal
	b.P.CerrarCajon()
	b.dejarAjustes()
	b.dejarCompartido()
	b.dejarExterna()
	b.arriba = c.ID == b.carpetaID
	b.carpetaID, b.etiquetaID = c.ID, ""
	b.P.Menu.CarpetaID, b.P.Menu.EtiquetaID = c.ID, ""
	b.P.Bandeja.Titulo = RotuloCarpeta(b.P.T, c.Nombre, c.Rol)
	b.limpiarBusqueda()
	b.cargarLista()
}

// ElegirEtiqueta abre la vista de una etiqueta, que cruza carpetas.
//
// Suelta la carpeta, como el `setSelectedMailbox(null)` de la web: con una etiqueta
// no se está EN ninguna carpeta, así que el triaje ofrece todas y el hilo esconde lo
// de Papelera y Spam.
func (b *Buzon) ElegirEtiqueta(e Etiqueta) {
	b.P.Bandeja.Filtro = FiltroTodas // otra vista empieza sin filtro
	b.P.Bandeja.Categoria = CategoriaPrincipal
	b.P.CerrarCajon()
	b.dejarAjustes()
	b.dejarCompartido()
	b.dejarExterna()
	b.arriba = e.ID == b.etiquetaID
	b.etiquetaID, b.carpetaID = e.ID, ""
	b.P.Menu.EtiquetaID, b.P.Menu.CarpetaID = e.ID, ""
	b.P.Bandeja.Titulo = e.Nombre
	b.limpiarBusqueda()
	b.cargarLista()
}

func (b *Buzon) limpiarBusqueda() {
	if b.pararBusca != nil {
		b.pararBusca()
	}
	b.ponerConsulta("")
	b.resultados, b.soloCarpeta = nil, false
	b.P.Bandeja.Buscando, b.P.Bandeja.Consulta, b.P.Bandeja.BusquedaMovilAbierta = false, "", false
}

// ponerConsulta cambia lo que se busca y, con ello, cuál de las guardadas va marcada en el
// lateral, que se rehace con el próximo Refrescar.
func (b *Buzon) ponerConsulta(q string) { b.consulta, b.P.Menu.BusquedaActiva = q, q }

// cargarLista pide la primera página de la vista. Es el efecto de `[viewKind, viewId,
// listTry]`: cambiar de vista suelta la conversación abierta y la selección.
func (b *Buzon) cargarLista() {
	b.cambiarDeVista()
	b.vista++
	vista := b.vista
	b.falloMas = false
	b.cerrarHilo()
	b.mensajes, b.cursor, b.pidiendo = nil, "", false
	b.P.Bandeja.Marcadas, b.ancla = map[string]bool{}, -1
	b.cursorAtajo = 0 // otra lista: j empieza por arriba
	b.paginasFiltro, b.listaCaducada = 0, false
	b.P.Bandeja.Estado = Cargando
	b.P.Bandeja.Conversaciones = nil
	b.P.Bandeja.ConteosFiltro = nil
	b.P.Refrescar()
	b.estadoDelta = "" // otra vista, otro arranque del delta
	b.cargarVuelven()
	if v := b.externa; v != nil {
		b.cargarListaExterna(vista, *v)
		return
	}

	carpeta, etiqueta, comp := b.carpetaID, b.etiquetaID, b.compartido
	pedir(b, func(ctx context.Context) (pagina, error) {
		if comp != nil {
			return b.paginaCompartida(ctx, comp.AccountID, "", "")
		}
		return b.pagina(ctx, carpeta, etiqueta, "")
	}, func(p pagina, err error) {
		b.mirarRed(err)
		if vista != b.vista {
			return
		}
		if err != nil {
			b.P.Bandeja.Estado = estadoDe(err)
			b.P.Refrescar()
			return
		}
		if comp != nil {
			b.carpetaComp = p.carpeta
		} else if etiqueta == "" {
			b.registrarBaseSytue(carpeta, p.mensajes)
		}
		b.mensajes, b.cursor = p.mensajes, p.siguiente
		b.pintarLista()
		b.leerRecordatorios()
		if h := b.hiloPedido; h != "" {
			b.hiloPedido = ""
			b.AbrirHilo(h)
		}
	})
}

// AbrirHilo abre una conversación por su id: la de un aviso del Hub
// (`sytue-mail:/mail/?thread=`). Como en la web (`hiloPedido`), espera a la primera
// lista, porque cargarla suelta la conversación abierta.
func (b *Buzon) AbrirHilo(id string) {
	// Un aviso del Hub lleva a la conversación aunque la página de ajustes esté
	// abierta: si no, el lector la abriría escondido detrás de ella.
	b.dejarAjustes()
	if b.P.Bandeja.Estado == Cargando {
		b.hiloPedido = id
		return
	}
	for _, c := range b.P.Bandeja.Conversaciones {
		if c.HiloID == id {
			b.Abrir(c)
			return
		}
	}
	b.Abrir(Conversacion{HiloID: id}) // fuera de esta carpeta: el lector pide el hilo
}

type pagina struct {
	mensajes  []api.MailMessage
	siguiente string
	// carpeta es la del buzón compartido, que la primera página tiene que buscar.
	carpeta string
}

func (b *Buzon) pagina(ctx context.Context, carpeta, etiqueta, cursor string) (pagina, error) {
	var (
		p   pagina
		err error
	)
	if etiqueta != "" {
		p.mensajes, p.siguiente, err = b.S.LabelMessages(ctx, etiqueta, cursor, PorPagina)
	} else {
		p.mensajes, p.siguiente, err = b.S.Messages(ctx, carpeta, cursor, PorPagina)
	}
	return p, err
}

// Reintentar es el botón de los estados de error: lo que falló fueron las carpetas,
// la búsqueda o la lista, y se reintenta eso.
func (b *Buzon) Reintentar() {
	switch {
	case b.P.Menu.EstadoCarpetas == Error:
		b.cargarCarpetas()
	case b.consulta != "":
		b.buscarYa(b.consulta)
	default:
		b.cargarLista()
	}
}

// Refrescar es el botón de actualizar de la carpeta activa: vuelve a pedir la lista, desde
// arriba, y con ella lo del lateral que cambia desde otro sitio (el `listTry` de la web).
func (b *Buzon) Refrescar() {
	b.arriba = true
	b.cargarLista()
	b.cargarProgramados()
	b.cargarCuota()
}

// MasPagina es el scroll infinito: `handleLoadMore`. No hace nada si ya hay una en
// camino o no quedan. En búsqueda pagina por posición (lo ya recibido), en carpeta y
// etiqueta por cursor.
func (b *Buzon) MasPagina() {
	if b.consulta != "" {
		b.masResultados()
		return
	}
	if v := b.externa; v != nil {
		b.masExterna(*v)
		return
	}
	if b.pidiendo || b.cursor == "" {
		return
	}
	b.pedirPagina()
	vista, carpeta, etiqueta, cursor, comp, carpetaComp := b.vista, b.carpetaID, b.etiquetaID, b.cursor, b.compartido, b.carpetaComp
	pedir(b, func(ctx context.Context) (pagina, error) {
		if comp != nil {
			return b.paginaCompartida(ctx, comp.AccountID, carpetaComp, cursor)
		}
		return b.pagina(ctx, carpeta, etiqueta, cursor)
	}, func(p pagina, err error) {
		if vista != b.vista {
			return
		}
		b.pidiendo = false
		b.P.Bandeja.CargandoMas = false
		if err != nil {
			b.noVinoLaPagina()
			return
		}
		b.mensajes = sinRepetir(b.mensajes, p.mensajes)
		b.cursor = p.siguiente
		b.pintarLista()
	})
}

// pedirPagina apunta que hay una página en camino.
func (b *Buzon) pedirPagina() {
	b.pidiendo, b.falloMas = true, false
	b.P.Bandeja.CargandoMas, b.P.Bandeja.FalloMas = true, false
	b.P.Bandeja.Refresh()
}

// noVinoLaPagina deja el pie diciendo que no se ha podido y con qué repetirlo. El cursor se
// conserva —sin él parecería que la lista acaba ahí— y no se vuelve a pedir sola: con la red
// caída, llegar al final sería pedir en bucle.
func (b *Buzon) noVinoLaPagina() {
	b.falloMas = true
	b.P.Bandeja.FalloMas, b.P.Bandeja.SinAutoPagina = true, true
	b.P.Bandeja.Refresh()
	b.seguirTrasPagina()
}

// masResultados es la rama de búsqueda de `handleLoadMore`: la página que sigue a lo
// ya recibido; una más corta que PorPagina es la última.
func (b *Buzon) masResultados() {
	if b.pidiendo || !b.buscaMas {
		return
	}
	b.pedirPagina()
	vista, q, desde := b.vista, b.consulta, len(b.resultados)
	pedir(b, func(ctx context.Context) ([]api.MailMessage, error) {
		return b.S.Search(ctx, q, desde, PorPagina)
	}, func(ms []api.MailMessage, err error) {
		if vista != b.vista {
			return
		}
		b.pidiendo = false
		b.P.Bandeja.CargandoMas = false
		if err != nil {
			b.noVinoLaPagina()
			return
		}
		b.buscaMas = len(ms) == PorPagina
		b.resultados = sinRepetir(b.resultados, ms)
		b.pintarLista()
	})
}

// sinRepetir es `appendUnique`: dos páginas pueden solaparse si entra correo entre una
// y otra, y un mensaje no puede salir dos veces.
func sinRepetir(antes, nuevos []api.MailMessage) []api.MailMessage {
	vistos := make(map[string]bool, len(antes))
	for _, m := range antes {
		vistos[m.ID] = true
	}
	out := slices.Clone(antes)
	for _, m := range nuevos {
		if !vistos[m.ID] {
			out = append(out, m)
		}
	}
	return out
}

// Buscar es el campo de la lista: vacío vuelve a la carpeta, y lo demás pregunta
// cuando se deja de teclear 300 ms.
func (b *Buzon) Buscar(q string) {
	if b.pararBusca != nil {
		b.pararBusca()
		b.pararBusca = nil
	}
	b.P.Bandeja.Consulta = q
	if strings.TrimSpace(q) == "" {
		b.ponerConsulta("")
		b.resultados, b.soloCarpeta = nil, false
		b.P.Bandeja.Buscando = false
		if b.listaCaducada {
			b.cargarLista()
			return
		}
		b.cambiarDeVista()
		b.vista++
		b.pidiendo, b.falloMas = false, false
		b.P.Bandeja.CargandoMas = false
		b.pintarLista()
		b.leerRecordatorios()
		return
	}
	b.pararBusca = b.Esperar(EsperaBusqueda, func() { b.buscarYa(q) })
}

func (b *Buzon) buscarYa(q string) {
	q = strings.TrimSpace(q)
	b.vista++
	vista := b.vista
	b.ponerConsulta(q)
	b.cambiarDeVista()
	b.cerrarHilo()
	b.P.Bandeja.Buscando = true
	b.P.Bandeja.Estado = Cargando
	b.P.Refrescar()
	b.buscaMas, b.pidiendo, b.falloMas = false, false, false
	b.paginasFiltro = 0
	pedir(b, func(ctx context.Context) ([]api.MailMessage, error) {
		return b.S.Search(ctx, q, 0, PorPagina)
	}, func(ms []api.MailMessage, err error) {
		b.mirarRed(err)
		if vista != b.vista {
			return
		}
		if err != nil {
			// Una búsqueda que FALLA no es una búsqueda sin resultados: decir «no hay
			// nada» da por cierto que ese correo no existe.
			b.resultados = nil
			b.P.Bandeja.Estado = estadoDe(err)
			b.P.Refrescar()
			return
		}
		b.resultados = ms
		b.buscaMas = len(ms) == PorPagina
		b.pintarLista()
		b.recordarBusqueda(q, len(ms) > 0)
	})
}

// visibles es lo que la lista enseña: los resultados en búsqueda y la vista si no.
func (b *Buzon) visibles() []api.MailMessage {
	if b.consulta != "" {
		return b.resultados
	}
	return b.mensajes
}

// ElegirCategoria cambia la categoría móvil activa de la bandeja de entrada y repinta.
// Si había un filtro que cruza categorías (destacados, adjuntos, importantes), lo quita
// antes de repintar para no filtrar dos veces.
func (b *Buzon) ElegirCategoria(cat CategoriaBandeja) {
	if cat == "" {
		cat = CategoriaPrincipal
	}
	b.P.Bandeja.Categoria = cat
	if b.P.Bandeja.Filtro.cruzaCategorias() {
		b.P.Bandeja.Filtro = FiltroTodas
	}
	b.P.Bandeja.Marcadas, b.ancla = map[string]bool{}, -1
	b.cursorAtajo = 0
	b.paginasFiltro = 0
	if !b.hayLista() {
		b.P.Bandeja.Refresh()
		return
	}
	b.pintarLista()
}

func (b *Buzon) noLeidosVista(todas []Conversacion) int {
	n := 0
	for _, c := range todas {
		if c.SinLeer {
			n++
		}
	}
	if b.consulta == "" && b.externa == nil && b.carpetaID != "" {
		for _, m := range b.carpetas {
			if m.ID == b.carpetaID {
				return max(m.UnreadEmails, n)
			}
		}
	}
	// Una carpeta externa y «Todos los recibidos» también dicen el total, no lo cargado.
	if v := b.externa; b.consulta == "" && v != nil {
		if f, hay := b.carpetaExterna(v.Cuenta, func(f api.ExternalMailFolder) bool { return f.ID == v.Carpeta }); hay {
			return max(int(f.Unread), n)
		}
		if v.Unificado == "inbox" {
			return max(noLeidosDeEntrada(ArbolDeBuzones{Unificados: b.P.Menu.Unificados}), n)
		}
	}
	return n
}

// plegadas son los sobres que tocan —en una búsqueda acotada, los de su carpeta— plegados en
// conversaciones, con las de remitentes importantes señaladas.
func (b *Buzon) plegadas(acotada bool) []Conversacion {
	vis := b.visibles()
	mensajes := make([]Mensaje, 0, len(vis))
	for _, x := range vis {
		// Aquí y no en la búsqueda: con el buzón privado no se puede buscar en una carpeta.
		if m := MensajeDe(x); !acotada || m.CarpetaID == b.carpetaID {
			mensajes = append(mensajes, m)
		}
	}
	todas := AgruparPorHilo(mensajes)
	importantes := b.importantes()
	for i := range todas {
		todas[i].Importante = slices.Contains(importantes, mismaDireccion(remitenteDe(todas[i])))
	}
	return todas
}

// quedaMas dice si hay otra página de lo que se mira.
func (b *Buzon) quedaMas() bool {
	if b.consulta != "" {
		return b.buscaMas
	}
	if v := b.externa; v != nil && v.Mezclada() {
		return quedanEnMezcla(b.mezcla)
	}
	return b.cursor != ""
}

// hayLista dice si lo que se ve es la lista, con o sin correos, y no el esqueleto ni un
// fallo: lo que llega tarde solo puede repintarla entonces.
func (b *Buzon) hayLista() bool {
	return b.P.Bandeja.Estado == Listo || b.P.Bandeja.Estado == Vacio
}

// pintarLista pasa a la bandeja las conversaciones que tocan.
func (b *Buzon) pintarLista() {
	b.P.Bandeja.ModoMovil = b.P.esMovil()
	acotada := b.soloCarpeta && b.consulta != ""
	todas := b.plegadas(acotada)
	b.P.Bandeja.ConImportantes = len(b.importantes()) > 0
	b.P.Bandeja.SoloCarpeta, b.P.Bandeja.CarpetaDeBusqueda = b.soloCarpeta, b.carpetaDeBusqueda()
	conteos := ContarFiltros(todas)
	b.P.Bandeja.ConteosFiltro = &conteos
	b.P.Bandeja.CategoriaNoLeidos = NoLeidosPorCategoria(todas)
	b.P.Bandeja.TotalNoLeidos = b.noLeidosVista(todas)
	filtradas := todas
	conCategoria := b.P.Bandeja.ModoMovil && b.rolDeLaVista() == "inbox" &&
		!b.P.Bandeja.Filtro.cruzaCategorias()
	if conCategoria {
		b.P.Bandeja.SinLeerCarpeta = nil
		filtradas = FiltrarPorCategoria(todas, b.P.Bandeja.categoriaActiva(), b.hiloID)
	} else {
		b.P.Bandeja.SinLeerCarpeta = b.sinLeerDeLaVista()
	}
	b.P.Bandeja.Conversaciones = FiltrarConversaciones(filtradas, b.P.Bandeja.Filtro, b.hiloID)
	b.ponerRecordatorios()
	b.P.Bandeja.HayMas, b.P.Bandeja.Vuelven = b.quedaMas(), b.vuelven
	b.ponerAcciones()
	b.P.Bandeja.Estado = Listo
	if len(b.P.Bandeja.Conversaciones) == 0 {
		b.P.Bandeja.Estado = Vacio
	}
	// Una lista sin NADA a la vista no tiene filas que lleguen al final, así que nadie pediría
	// la página siguiente: se pide aquí, hasta TopePaginasFiltro seguidas; después el vacío
	// ofrece «Cargar más». Con un filtro y sin él: «Social» en el teléfono decía que no había
	// nada con el correo en la segunda página, y archivar la primera entera, que ya estabas
	// al día. Igual con un filtro, una categoría o una búsqueda acotada que dejan ver pocas:
	// el final está siempre a la vista, y sin el tope tres destacados en un buzón enorme se
	// traían la carpeta entera. Ahí «Cargar más» lo ofrece el pie.
	catActiva := conCategoria && (b.P.Bandeja.categoriaActiva() != CategoriaPrincipal || len(filtradas) < len(todas))
	filtrada := acotada || catActiva || b.P.Bandeja.Filtro != FiltroTodas
	pocas := b.P.Bandeja.Estado == Vacio || filtrada && len(b.P.Bandeja.Conversaciones) < pocosResultados
	pedirMas := pocas && b.P.Bandeja.HayMas
	b.P.Bandeja.FiltroTope = pedirMas && !b.pidiendo && b.paginasFiltro >= TopePaginasFiltro
	b.P.Bandeja.FalloMas, b.P.Bandeja.SinAutoPagina = b.falloMas, b.falloMas || pedirMas
	b.pintarHilo()
	b.P.Refrescar()
	b.volverAlSitio()
	b.seguirTrasPagina()
	if !pedirMas {
		b.paginasFiltro = 0
		return
	}
	// Con una página ya en camino `MasPagina` no pediría nada, y contarla gastaría el
	// tope sin pedir: repintar (abrir, un movimiento optimista, un refresco) no es
	// pedir. Es la web, donde el efecto no cuenta mientras `cargandoMas`.
	if b.pidiendo || b.falloMas || b.P.Bandeja.FiltroTope {
		return
	}
	b.paginasFiltro++
	b.MasPagina()
}

// ---- La conversación abierta ----

// Abrir es `handleSelectConversation`: abre el hilo, lo marca leído en UNA llamada y
// pide la conversación completa y el cuerpo del último mensaje. En Borradores no abre
// el lector: reabre el redactor para seguir escribiendo; en «Todos los borradores»,
// también con uno de Sytue (abreRedactor), y el de una cuenta se lee. Un resultado de
// búsqueda siempre se lee.
func (b *Buzon) Abrir(c Conversacion) {
	b.abrirConversacion(c, nil)
}

// Si se pulsó un aviso antiguo, el sobre puede estar fuera de la página visible.
func (b *Buzon) abrirConversacion(c Conversacion, hilo []api.MailMessage) {
	if abreRedactor(b.externa, b.rolVista(), c.Ultimo.ID, b.consulta != "") {
		b.abrirBorrador(c.Ultimo)
		return
	}
	b.soltarLeidos(c)
	b.hiloID = c.HiloID
	b.hilo = hilo
	b.ponerLector(esExterno(c.Ultimo.ID))
	// Uno de una cuenta POP3 mezclado en un buzón unificado se lee sin triaje.
	b.P.Lector.SoloLectura = b.P.Bandeja.SoloLectura || b.sinAcciones(c.Ultimo.ID)
	b.P.Bandeja.AbiertaID = c.HiloID
	b.P.Lector.Estado = Listo
	if b.P.Bandeja.Filtro != FiltroTodas {
		// Con un filtro, la que estaba abierta sale si ya no lo cumple (el `useMemo`
		// de la web sobre `selectedThreadId`), aunque la nueva ya estuviera leída.
		b.pintarLista()
	}
	sinLeer := b.apuntarSinLeer(c.Mensajes)
	b.P.Lector.FalloHilo = false
	b.pintarHilo()
	b.P.DetalleAbierto(true)
	b.P.Refrescar()
	b.preguntarFicha(c)
	b.leerAlAbrir(sinLeer)
	// En un buzón compartido no se pide el hilo: sería de otra cuenta y el servicio,
	// que responde por la propia, lo devolvería vacío.
	if !strings.HasPrefix(c.HiloID, "msg:") && b.compartido == nil {
		b.cargarEstadoHilo(c.HiloID)
		b.pedirHilo(c.HiloID)
	}
	if len(c.Mensajes) > 0 {
		b.pedirDesplegados()
		b.consultarBaja(c.Mensajes[0].ID)
	}
}

// cerrarHilo suelta la conversación abierta: la lista vuelve a mandar en estrecho.
func (b *Buzon) cerrarHilo() {
	b.anularLeido()
	b.hiloID, b.hilo = "", nil
	b.P.Lector.FalloHilo = false
	b.P.Bandeja.AbiertaID = ""
	b.P.Lector.Conversacion = Conversacion{}
	b.P.Lector.Estado = Vacio
	b.P.Lector.Baja, b.P.Lector.DandoDeBaja = false, false
	b.P.Lector.Silenciada, b.P.Lector.PospuestaHasta = false, time.Time{}
	b.P.DetalleAbierto(false)
}

// ocultosEnHilo es `hiddenInThread`: lo tirado a la papelera o al spam no reaparece
// dentro de un hilo de Recibidos, salvo estando EN esa carpeta.
func (b *Buzon) ocultosEnHilo() map[string]bool {
	ocultos := map[string]bool{}
	for _, m := range b.carpetas {
		if (m.Role == "trash" || m.Role == "junk") && m.ID != b.carpetaID {
			ocultos[m.ID] = true
		}
	}
	return ocultos
}

// pintarHilo pone en el lector la conversación abierta: la de la lista y, si ya ha
// llegado, fundida con el hilo completo (`mergeThread`).
func (b *Buzon) pintarHilo() {
	b.ponerNavegacion()
	if b.hiloID == "" {
		return
	}
	var c Conversacion
	for _, x := range b.P.Bandeja.Conversaciones {
		if x.HiloID == b.hiloID {
			c = x
			break
		}
	}
	if len(b.hilo) > 0 {
		c = FundirHilo(c, b.hilo, b.ocultosEnHilo())
	}
	if len(c.Mensajes) == 0 {
		return // el hilo ya no está a la vista (movido, borrado): se queda el anterior
	}
	b.P.Lector.Conversacion = c
	b.ponerSeguimientoDelHilo()
}

// FundirHilo es `mergeThread` + `conversacionAbierta`: los mensajes del hilo entero,
// con la versión LOCAL de los que la lista ya tiene (lleva el triaje optimista) y sin
// los que viven en carpetas ocultas. Si la lista no tenía el hilo —se llegó por
// enlace—, se arma solo con el completo.
func FundirHilo(c Conversacion, hilo []api.MailMessage, ocultos map[string]bool) Conversacion {
	local := make(map[string]Mensaje, len(c.Mensajes))
	for _, m := range c.Mensajes {
		local[m.ID] = m
	}
	var ms []Mensaje
	for _, m := range hilo {
		if l, ya := local[m.ID]; ya {
			ms = append(ms, l)
			continue
		}
		if !ocultos[m.MailboxID] {
			ms = append(ms, MensajeDe(m))
		}
	}
	if len(ms) == 0 {
		return c
	}
	slices.SortStableFunc(ms, func(a, x Mensaje) int { return x.FechaDeOrden().Compare(a.FechaDeOrden()) })
	f := AgruparPorHilo(ms)[0]
	f.HiloID = cmp.Or(c.HiloID, f.HiloID)
	return f
}

// marcar aplica una marca a unos mensajes en las dos listas, sin esperar al servidor.
func (b *Buzon) marcar(ids []string, marca string, poner bool) {
	cual := make(map[string]bool, len(ids))
	for _, id := range ids {
		cual[id] = true
	}
	for _, lista := range [][]api.MailMessage{b.mensajes, b.resultados, b.hilo} {
		for i := range lista {
			if cual[lista[i].ID] {
				lista[i].Keywords = conMarca(lista[i].Keywords, marca, poner)
			}
		}
	}
	if !b.hayLista() { // leyendo desde un aviso con la lista aún cargando o caída
		b.pintarHilo()
		b.P.Refrescar()
		return
	}
	b.pintarLista()
}

func conMarca(ks []string, marca string, poner bool) []string {
	ks = slices.DeleteFunc(slices.Clone(ks), func(k string) bool { return strings.EqualFold(k, marca) })
	if poner {
		ks = append(ks, marca)
	}
	return ks
}

// pedirCuerpo baja el .eml de un mensaje y se queda con su texto. Una vez por mensaje:
// al plegar y volver a desplegar no se pide otra vez.
func (b *Buzon) pedirCuerpo(id string) {
	if _, ya := b.cuerpos[id]; ya || id == "" {
		return
	}
	b.bajarCuerpo(id, nil)
}

// bajarCuerpo lee un mensaje, aunque ya se hubiera intentado, y luego llama a `luego`.
func (b *Buzon) bajarCuerpo(id string, luego func()) {
	if o, ok := origenExterno(id); ok {
		if b.CorreoExterno != nil {
			b.pedirCuerpoExterno(id, o, luego)
		}
		return
	}
	var vistos Hallazgos
	pedir(b, func(ctx context.Context) (eml.Mensaje, error) {
		m, err := b.leerMensaje(ctx, id)
		vistos = hallazgosDe(m.Asunto, CuerpoDe(m, err).Texto, m.HTML)
		return m, err
	}, func(m eml.Mensaje, err error) {
		c := CuerpoDe(m, err)
		c.Baja, c.Hallazgos = m.Baja, vistos
		if b.fmto != nil {
			c = b.conFormatoCuerpo(id, c, m.HTML)
		}
		b.cuerpos[id] = c
		if u := b.P.Lector.Conversacion; len(u.Mensajes) > 0 && u.Mensajes[0].ID == id {
			b.consultarBaja(id) // con la bóveda, lo dice este mismo mensaje
		}
		b.P.Lector.Refresh()
		if luego != nil {
			luego()
		}
	})
}

// conCuerpos lee, de uno en uno, los mensajes que falten y dice si están todos. Uno que
// falló antes se vuelve a intentar: quien lo pide los necesita enteros.
func (b *Buzon) conCuerpos(ids []string, luego func(todos bool)) {
	b.juntando++
	b.leerLosQueFalten(ids, func(todos bool) {
		b.juntando--
		luego(todos)
	})
}

func (b *Buzon) leerLosQueFalten(ids []string, luego func(todos bool)) {
	for i, id := range ids {
		if c, ya := b.cuerpos[id]; ya && !c.Fallo {
			continue
		}
		b.bajarCuerpo(id, func() {
			if b.cuerpos[id].Fallo {
				luego(false)
				return
			}
			b.leerLosQueFalten(ids[i+1:], luego)
		})
		return
	}
	luego(true)
}

// leerMensaje baja y lee el .eml de un mensaje.
func (b *Buzon) leerMensaje(ctx context.Context, id string) (eml.Mensaje, error) {
	r, err := b.S.Raw(ctx, id)
	if err != nil {
		return eml.Mensaje{}, err
	}
	defer r.Close()
	return leerMIME(ctx, b.S, r)
}

// CuerpoDe elige qué se enseña de un .eml leído. El TEXTO primero y el HTML pasado a
// texto después: aquí no hay visor de HTML (ver `TarjetaMensaje`), y el texto que el
// remitente escribió dice más que el que sale de quitarle las etiquetas a su maqueta.
func CuerpoDe(m eml.Mensaje, err error) Cuerpo {
	conFormato := strings.TrimSpace(m.HTML) != ""
	if texto := strings.TrimSpace(m.Texto); texto != "" {
		return Cuerpo{Texto: strings.ReplaceAll(texto, "\r\n", "\n"), ConFormato: conFormato, TextoPropio: true, Adjuntos: m.Adjuntos}
	}
	if conFormato {
		// Con sus destinos: sin ellos, «Restablece tu contraseña» no llevaba a ningún sitio.
		return Cuerpo{Texto: htmltext.TextoConEnlaces(m.HTML), ConFormato: true, Adjuntos: m.Adjuntos}
	}
	return Cuerpo{Fallo: err != nil, SinRed: err != nil && estadoDe(err) == SinConexion, Adjuntos: m.Adjuntos}
}

// cuerpo es lo que el lector pregunta por cada tarjeta.
func (b *Buzon) cuerpo(id string) (Cuerpo, bool) {
	c, ya := b.cuerpos[id]
	return c, ya
}

// ---- El delta de la bandeja abierta ----

// sondear es el refresco en vivo: pregunta por el delta cada diez segundos y aplica
// SOLO lo cambiado, sin recargar la bandeja. Tras errores seguidos se espacia hasta
// dos minutos, y con una página cortada (`has_more`) vuelve a preguntar ya. El aviso
// de llegada (llegada) lo adelanta: el sondeo queda de respaldo si el flujo se cae.
func (b *Buzon) sondear() {
	if b.segundoPlano || b.ctx.Err() != nil {
		return
	}
	if b.esperaSondeo == 0 {
		b.esperaSondeo = SondeoBase
	}
	b.pararSondeo = b.Esperar(b.esperaSondeo, b.vueltaDelta)
}

// llegada es el `llegada` del flujo: pregunta por el delta YA, sin esperar a la vuelta
// del sondeo. Si ya hay uno en camino no se lanza otro —serían dos cadenas de
// sondeo—: se pide otra vuelta en cuanto acabe.
func (b *Buzon) llegada() {
	if b.segundoPlano || b.ctx.Err() != nil {
		return
	}
	if b.deltaEnCurso {
		b.otraVuelta = true
		return
	}
	if b.pararSondeo != nil {
		b.pararSondeo()
	}
	b.vueltaDelta()
}

func (b *Buzon) vueltaDelta() {
	if b.segundoPlano || b.ctx.Err() != nil {
		return
	}
	// En búsqueda no aplica: es una vista de paso. Sin red se pregunta igual, que es como se
	// sabe que ha vuelto.
	aplica := b.consulta == "" && (b.carpetaID != "" || b.etiquetaID != "")
	if !aplica && !b.sinRed {
		b.sondear()
		return
	}
	vista, desde := b.vista, b.estadoDelta
	b.deltaEnCurso = true
	pedir(b, func(ctx context.Context) (api.MailCambios, error) {
		return b.S.Changes(ctx, desde)
	}, func(c api.MailCambios, err error) {
		b.deltaEnCurso = false
		if b.otraVuelta && !b.segundoPlano {
			b.otraVuelta = false
			defer func() { b.pararSondeo(); b.vueltaDelta() }()
		}
		b.mirarRed(err)
		if err != nil {
			// Sin red no se espacia: la pregunta no llega a nadie a quien aliviar, y es lo que
			// dice que ha vuelto.
			if !b.sinRed {
				b.esperaSondeo = min(b.esperaSondeo*2, SondeoTope)
			}
			b.sondear()
			return
		}
		b.esperaSondeo = SondeoBase
		if aplica && vista == b.vista {
			arrancado := b.estadoDelta != ""
			b.estadoDelta = c.State
			if arrancado && (len(c.Changed) > 0 || len(c.Destroyed) > 0) {
				b.aplicarDelta(c)
			}
		}
		if c.HasMore {
			b.esperaSondeo = time.Millisecond // drena la ráfaga sin esperar al intervalo
		}
		b.sondear()
	})
}

// aplicarDelta es el `apply` del sondeo: quita lo borrado, pone o quita lo cambiado
// según pertenezca a la vista, y reordena del más nuevo al más viejo.
func (b *Buzon) aplicarDelta(c api.MailCambios) {
	if b.AlCambiarDatos != nil && (len(c.Changed) > 0 || len(c.Destroyed) > 0) {
		b.AlCambiarDatos()
	}
	// Con la lista cargando o caída, lo cambiado no es la lista: pintarlo quitaba el
	// esqueleto o el «Reintentar» y dejaba dos correos como si fueran todos.
	if b.hayLista() {
		b.mensajes = AplicarDelta(b.mensajes, c, b.carpetaID, b.etiquetaID)
		b.pintarLista()
	}
	b.refrescarContadores()
}

// AplicarDelta es la cuenta pura del sondeo, aparte para que el guardián la mire.
func AplicarDelta(ms []api.MailMessage, c api.MailCambios, carpeta, etiqueta string) []api.MailMessage {
	fuera := make(map[string]bool, len(c.Destroyed))
	for _, id := range c.Destroyed {
		fuera[id] = true
	}
	porID := map[string]api.MailMessage{}
	for _, m := range ms {
		if !fuera[m.ID] {
			porID[m.ID] = m
		}
	}
	for _, m := range c.Changed {
		if fuera[m.ID] {
			continue
		}
		dentro := m.MailboxID == carpeta
		if etiqueta != "" {
			dentro = slices.Contains(m.Keywords, etiqueta)
		}
		if dentro {
			porID[m.ID] = m
		} else {
			delete(porID, m.ID) // salió de esta vista: movido a otra carpeta
		}
	}
	out := make([]api.MailMessage, 0, len(porID))
	for _, m := range porID {
		out = append(out, m)
	}
	slices.SortFunc(out, porOrdenDeLista)
	return out
}

// porOrdenDeLista ordena por la fecha de orden, como el servicio: lo vuelto de «Pospuestos» no
// baja a su sitio de antes con el primer delta.
func porOrdenDeLista(a, x api.MailMessage) int {
	if d := x.FechaDeOrden().Compare(a.FechaDeOrden()); d != 0 {
		return d
	}
	return strings.Compare(x.ID, a.ID)
}

// Parar suelta los temporizadores: la ventana se cierra.
func (b *Buzon) Parar() {
	b.ciclo++
	if b.cancelar != nil {
		b.cancelar()
	}
	if d := b.P.Menu.Importar; d != nil {
		d.Parar()
	}
	if b.cerrarCorreoExterno != nil {
		b.cerrarCorreoExterno()
	}
	b.pararRefrescoExterno()
	b.pararVigiliaExternas()
	for _, f := range []func(){b.pararBusca, b.pararSondeo} {
		if f != nil {
			f()
		}
	}
	if b.redaccion != nil && b.redaccion.pararAuto != nil {
		b.redaccion.pararAuto()
	}
}

// ---- Traducciones del servicio a la pantalla ----

// MensajeDe traduce un sobre del servicio a lo que pinta la pantalla. Es
// `toEmailSummary` de `lib/mailrest.ts`: las marcas de IMAP pasan a ser estado y el
// resto de keywords son ids de etiqueta. Las fechas llegan en UTC y pasan a la hora de aquí.
func MensajeDe(m api.MailMessage) Mensaje {
	x := Mensaje{
		ID: m.ID, MessageID: m.MessageID, HiloID: m.ThreadID, CarpetaID: m.MailboxID,
		Asunto: m.Subject, Extracto: m.Preview, Recibido: m.ReceivedAt.Local(),
		Leido: m.Has(api.MailFlagSeen), Destacado: m.Has(api.MailFlagFlagged),
		Respondido: m.Has(api.MailFlagAnswered),
		ConAdjunto: m.HasAttachment, EnHilo: m.ThreadCount,
		Autenticacion: Autenticacion{SPF: m.AuthSPF, DKIM: m.AuthDKIM, DMARC: m.AuthDMARC},
	}
	if m.UnsnoozedAt != nil {
		x.Vuelto = m.UnsnoozedAt.Local()
	}
	if m.From != "" {
		x.De = []Direccion{{Nombre: m.FromName, Correo: m.From}}
	}
	for _, d := range m.To {
		x.Para = append(x.Para, Direccion{Correo: d})
	}
	for _, d := range m.Cc {
		x.CC = append(x.CC, Direccion{Correo: d})
	}
	for _, d := range m.Bcc {
		x.CCO = append(x.CCO, Direccion{Correo: d})
	}
	for _, k := range m.Keywords {
		if !strings.HasPrefix(k, `\`) && !strings.HasPrefix(k, "$") {
			if x.Etiquetas == nil {
				x.Etiquetas = map[string]bool{}
			}
			x.Etiquetas[k] = true
		}
	}
	return x
}

func carpetaDe(m api.Mailbox) Carpeta {
	return Carpeta{ID: m.ID, Nombre: m.Name, Rol: m.Role, SinLeer: m.UnreadEmails, Total: m.TotalEmails}
}

// estadoDe decide qué estado vacío dice la verdad sobre un error: un 403 es falta de
// permiso, un fallo de la RED (no se llegó al servidor: `net.Error` o `*url.Error`, que
// es como los devuelve `http.Client`) es «sin conexión», y lo demás es un fallo con
// reintento. Antes todo lo que no era una respuesta HTTP se daba por falta de red, así
// que un error del servidor dentro de una respuesta (`serverFail` de JMAP, un JSON
// ilegible) salía como «Sin conexión» con la red funcionando. Es la regla de
// `diapos.EstadoDe`.
func estadoDe(err error) Estado {
	var e *api.Error
	var red net.Error
	var ue *url.Error
	switch {
	case errors.As(err, &e) && e.Status == http.StatusForbidden:
		return SinPermiso
	case errors.As(err, &e):
		return Error
	case errors.Is(err, context.Canceled):
		return Error
	case errors.As(err, &red), errors.As(err, &ue):
		return SinConexion
	}
	return Error
}
