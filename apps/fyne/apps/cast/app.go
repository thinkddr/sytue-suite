// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"context"
	"errors"
	"io"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # La app viva
//
// Las pantallas son funciones de sus datos. App guarda el estado, pide al servicio y
// vuelve a construir la pantalla cuando algo cambia. Todo lo que toca el estado corre
// en el hilo de la interfaz: las llamadas van a una goroutine (`lanzar`) y vuelven con
// `hilo`, que tira la respuesta si entretanto se cambió de pantalla.

// Ruta es la pantalla en la que está la app.
type Ruta uint8

// Las siete pantallas.
const (
	RutaInicio Ruta = iota
	RutaExplorar
	RutaEmitir
	RutaSubir
	RutaVer
	RutaGestionar
	RutaCanal
	// RutaDesdeDrive es «Subir a Cast» de un vídeo de Drive (/upload?drive=<id>).
	RutaDesdeDrive
	// RutaModeracion es «Denuncias y bloqueos» (/moderation).
	RutaModeracion
)

// Sala es la llamada del directo, para ver o para emitir; la cumple *llamada.Llamada.
type Sala interface {
	Participantes() []llamada.Participante
	Camara(encendida bool) error
	Pantalla(encendida bool) error
	Micro(abierto bool) error
	Colgar()
}

// Fuente es un fichero de vídeo abierto por rangos: lo que lee el reproductor.
type Fuente interface {
	io.ReadSeeker
	io.Closer
}

// App es Sytue Cast en marcha. El cero no vale: se crea con Nueva.
type App struct {
	cli *api.Cast
	w   fyne.Window
	v   Vista

	// ConSesion dice si hay alguien dentro. nil: nadie.
	ConSesion func() bool
	// Yo es el `sub` de quien ha entrado, o "": lo propio no se denuncia ni se bloquea.
	Yo func() string
	// AlEntrar abre Sytue ID.
	AlEntrar func()
	// Elegir abre el selector de ficheros del sistema y devuelve la ruta elegida.
	Elegir func() ([]string, error)
	// ElegirImagen es Elegir para el póster.
	ElegirImagen func() (string, error)
	// AbrirFichero abre un fichero local para subirlo.
	AbrirFichero func(ruta string) (io.ReadCloser, int64, error)
	// Grabaciones es donde se guarda lo grabado hasta que se sube; nil, solo mientras la app
	// esté abierta (grabaciones.go).
	Grabaciones *Grabaciones
	// Guardar deja una descarga en la carpeta de descargas y dice dónde.
	Guardar func(nombre string, r io.Reader) (string, error)
	// WebDe compone la dirección de una página de la web de Cast (`/watch/<id>`).
	WebDe func(ruta string) string
	// AbrirMedia abre un fichero de /media para el reproductor; nil usa el cliente.
	AbrirMedia func(ctx context.Context, ruta string) (Fuente, error)
	// Audio es la tarjeta de sonido del reproductor y del directo; nil, sin sonido.
	Audio llamada.Dispositivo
	// AbrirDrive abre Sytue Drive (la app o su web): «Abrir Sytue Drive» de Subir a Cast.
	AbrirDrive func()
	// Conectar entra en la sala de LiveKit de un directo; nil, no se ve el directo.
	Conectar func(url, token string, o llamada.Opciones) (Sala, error)
	// Camara y Pantalla abren la cámara y la pantalla para emitir; nil, no se ofrecen.
	// Camara abre la elegida con CamaraElegida (en el teléfono, delantera o trasera).
	Camara, Pantalla func() (camara.Fuente, error)

	// Lo del teléfono (app_movil.go). Movil es que la app corre en un teléfono o una
	// tableta: la pantalla completa es la del reproductor y «atrás» vuelve de página.
	Movil bool
	// PantallaEncendida pide al sistema que no apague la pantalla mientras se ve o se
	// emite (`Driver.SetDisableScreenBlanking`); nil, no se pide.
	PantallaEncendida func(bool)
	// PedirMicro pide el permiso del micrófono (Android); nil, no hace falta.
	PedirMicro func() error
	// Camaras son las cámaras que hay; CamaraConcedida dice, sin preguntar, si ya hay
	// permiso para usarlas. nil: no se ofrece cambiar de cámara ni se espera al permiso.
	Camaras         func() []camara.Dispositivo
	CamaraConcedida func() bool
	// PiPMovil es la imagen dentro de imagen del sistema en el teléfono
	// (sesion.ImagenEnImagen); nil, el teléfono no la tiene y no se ofrece.
	PiPMovil PiPSistema
	// SoltarCopia borra la copia temporal que deja el selector del teléfono de un fichero
	// elegido, cuando ya no se va a subir (sesion.SoltarElegido); nil, no hay copias.
	SoltarCopia func(ruta string)

	// Lo de Sytue Office, la edición local (PLAN-EDICION-LOCAL §6.10). Todo es opcional:
	// a cero, la app es la de siempre.
	//
	// Importar sustituye a la pantalla «Subir» (el carril, el botón flotante y los de
	// Inicio): en local no hay servicio al que subir, se elige un fichero del equipo.
	Importar func()
	// MandosVer son botones de más junto a los de la página de un vídeo (convertir, abrir
	// con el reproductor del sistema, publicar…).
	MandosVer func(api.CastVideo) []fyne.CanvasObject
	// SinComentarios quita el panel de comentarios de la página de un vídeo.
	SinComentarios bool
	// AvisoVer es el texto del reproductor cuando el vídeo aún no se puede ver; "" (o
	// nil), el de siempre según el estado.
	AvisoVer func(api.CastVideo) string
	// HojaPropia: sin la barra de la suite, la hoja «?» solo lleva los atajos de Cast.
	HojaPropia bool

	// Almacen son las preferencias de este dispositivo para quien está dentro: los gustos
	// del reproductor, «Ver después» y las notas. nil, no se recuerda nada y las listas no
	// se ofrecen.
	Almacen Almacen
	// ElegirSubtitulos abre el selector para un .srt o .vtt; nil, no se ofrecen.
	ElegirSubtitulos func() (string, error)
	// Microfonos son los que hay, y AudioDe, la tarjeta con ese elegido («» el de por
	// omisión). nil, no se elige micrófono ni se mide.
	Microfonos func() []camara.Dispositivo
	AudioDe    func(micro string) llamada.Dispositivo

	lanzar func(func())
	// enLaInterfaz es `fyne.Do`: lleva al hilo de la interfaz lo que llega de otras
	// rutinas. Es un campo por los tests: el driver de pruebas de Fyne ejecuta `fyne.Do`
	// en la MISMA goroutine que lo llama, y lo que llega de las rutinas del reproductor
	// correría a la vez que el test pinta. El test del reproductor pone una cola que
	// vacía él.
	enLaInterfaz func(func())
	raiz         *fyne.Container
	avisos       *ui.PilaAvisos
	scroll       *container.Scroll
	ruta         Ruta
	gen          int

	buscador      *ui.Entrada
	buscaInicio   *ui.Entrada
	tituloSubida  *ui.Entrada
	tituloDirecto *ui.Entrada
	descDirecto   *ui.AreaTexto
	tituloAhora   *ui.Entrada
	tituloDrive   *ui.Entrada
	comentario    *ui.AreaTexto
	mensaje       *ui.Entrada
	chatLista     *container.Scroll
	gTitulo       *ui.Entrada
	gDescripcion  *ui.AreaTexto
	gPersona      *ui.Entrada
	// medidor es el micrófono abierto en la antesala, y grabadora, su diálogo; microID, el
	// elegido, y camaras y micros, los que hay (aparatos.go).
	medidor         *medidor
	microID         string
	camaras, micros []camara.Dispositivo
	grabadora       *grabadora
	// cierreAceptado: ya se ha dicho que sí a cerrar con una grabación sin subir.
	cierreAceptado bool
	// gCapitulo es el título del capítulo que se añade, y gCapitulos los de los que hay.
	gCapitulo  *ui.Entrada
	gCapitulos []*ui.Entrada
	visor      *Visor
	previa     *Previa
	// previaCam y previaPant son la cámara y la pantalla abiertas ANTES de emitir,
	// para la vista previa; al empezar se sueltan y las abre la sala.
	previaCam, previaPant camara.Fuente
	pararPrevia           chan struct{}
	reproductor           *video.Reproductor
	// pip es la ventana de imagen dentro de imagen, dueña de su reproductor mientras
	// está abierta; pendiente, la que se cerró con «volver» y espera a que la página
	// de su vídeo la recoja.
	pip, pendiente *ventanaPiP
	medios         mediosPuestos
	esperaBusqueda *time.Timer
	pararReloj     chan struct{}
	// Seguir donde se dejó (reanudar.go): los puntos de quien está dentro (y de quién
	// son), el vídeo de la página que se está recordando y cuándo se guardó por última vez.
	puntos      Puntos
	puntosDe    string
	reanudo     string
	guardadoEn  time.Time
	pararSondeo chan struct{}
	sinSondeo   bool
	// tras hace algo pasado un rato (time.AfterFunc); en las pruebas, en el acto.
	tras   func(time.Duration, func())
	fuente Fuente
	sala   Sala
	// emiSala es la sala en la que se EMITE desde aquí; sobrevive a cambiar de pantalla.
	emiSala         Sala
	chat            *api.CastChat
	ctxChat         context.CancelFunc
	arrastrando     bool
	ultimoEnlace    string
	ultimaInsercion string
	// posters es de dónde se pide el póster de cada vídeo visto (id → /media/…).
	posters sync.Map
	movil   estadoMovil
	// apagado es el temporizador; cine, si el vídeo va a lo ancho; seguido, el vídeo que
	// se abre desde «Ver después» y por eso empieza solo (reproductor_mas.go, siguiente.go).
	apagado apagado
	cine    bool
	seguido string
	// empieza es el «?t=» del enlace que se está abriendo; AbrirVideo se lo queda.
	empieza time.Duration
	nota    *ui.AreaTexto
	busca   *ui.Entrada // la de los comentarios

	ini estadoInicio
	exp estadoExplorar
	can estadoCanal
	ver estadoVer
	mod estadoModeracion
	// bloqueados son las personas que se han bloqueado en esta sesión (por su sub).
	bloqueados map[string]bool
	sub        estadoSubir
	ges        estadoGestionar
	dri        estadoDrive
	emi        estadoEmitir
}

// estadoCarga es lo común a las pantallas que piden algo al entrar.
type estadoCarga struct {
	cargando bool
	fallo    error
}

type estadoInicio struct {
	estadoCarga
	d           Inicio
	pedidos     bool
	cursor      string
	masCargando bool
	// Lo de inicio_mios.go: las fichas de lo que recuerda este dispositivo, por id; si
	// «Ver después» se enseña entero; cómo se ordena y filtra lo mío; los marcados (nil,
	// no se está eligiendo) y cómo va lo que se hace con ellos.
	fichas         map[string]api.CastVideo
	despuesEntero  bool
	filtro         FiltroMios
	elegidos       map[string]bool
	lote           bool
	hechos, deLote int
}

type estadoExplorar struct {
	estadoCarga
	directos, videos []api.CastVideo
	cursor           string
	mas              bool
	pedidos          bool
}

type estadoCanal struct {
	estadoCarga
	org     string
	canal   api.CastChannel
	pedidos bool
	mas     bool
}

type estadoVer struct {
	estadoCarga
	id           string
	video        api.CastVideo
	play         *api.CastPlay
	comentarios  []api.CastComment
	cargandoCom  bool
	errorCom     string
	respondiendo *api.CastComment
	enviando     bool
	mensajes     []api.CastChatMessage
	conectado    bool
	errorChat    string
	viendo       int
	// descAbierta es el «Mostrar más» de la descripción.
	descAbierta bool
	// reanudado: ya se miró dónde se dejó (cambiar de calidad no vuelve a saltar); desde
	// es adónde se saltó, cero si empezó desde el principio.
	reanudado bool
	desde     time.Duration
	// directo es cómo va el directo que se mira, y sinSonido, si se ha silenciado (directo.go).
	directo   estadoDirecto
	sinSonido bool
	// inicio es el «?t=» del enlace con que se llegó: manda sobre lo recordado.
	inicio time.Duration
	// diapositivas es la presentación de Diapos (diapositivas.go); nil, ninguna.
	// pidiendoDiapos evita amontonar sondeos si el servicio tarda más que el intervalo.
	diapositivas   *api.CastPresentacion
	pidiendoDiapos bool
	// cursorCom es la página siguiente de comentarios; errorCargaCom, que la primera
	// no se pudo leer.
	cursorCom     string
	errorCargaCom bool
	// compartir es el diálogo abierto, para repintarlo al copiar.
	compartir *ui.Dialogo
	copiado   string
	// momento es por dónde iba el vídeo al abrir Compartir, y enMomento si se comparte
	// desde ahí («Empezar en…», el «?t=» de la web).
	momento   time.Duration
	enMomento bool
	// descargas es el menú «Descargar» abierto (la hoja en el teléfono), y conv, el
	// original y las conversiones que enseña (conversiones_app.go).
	descargas *ui.Dialogo
	conv      estadoConversiones
	// La calidad (calidad_ver.go): la elegida en el menú (0, «Automática»), la del
	// WebM que suena, si se está cambiando, cuándo cambió «Automática» por última vez,
	// su espera tras un cambio de tamaño y el medidor del ritmo de descarga.
	calidad, enUso int
	cambiando      bool
	repetir        bool
	// tramo es el A–B; frases, los subtítulos abiertos y subtitulos, su fichero.
	tramo      Tramo
	frases     []Frase
	subtitulos string
	// solo: empieza a sonar sin pulsar nada; acabado: ya se hizo lo que toca al acabar;
	// cuenta para la cuenta atrás del siguiente.
	solo, acabado bool
	cuenta        chan struct{}
	// Las notas (notas_ver.go): el minuto de la que se escribe (nil, sin empezar) y cuál
	// se está cambiando.
	notaEn     *time.Duration
	notaCambia string
	// ordenCom es el orden de los comentarios; «», del más antiguo al más nuevo.
	// paginasCom son las que se han traído solas para ordenar o buscar.
	ordenCom   string
	paginasCom int
	// inserta son las opciones del código de inserción.
	inserta OpcionesInsercion
	// Los cortes de red (corte.go): el que hay, por dónde iba el vídeo y si sonaba, el
	// aviso puesto y las vueltas del reloj que lleva sin avanzar.
	corte      *corte
	va, tic    time.Duration
	sonando    bool
	carga      string
	quieto     int
	ultimoAuto time.Time
	esperaAuto *time.Timer
	medida     *fuenteMedida
}

type estadoSubir struct {
	cuota       *api.CastQuota
	errorCuota  bool
	visibilidad string
	cola        []Envio
	siguiente   int
	cancelar    map[int]context.CancelFunc
	// preparados esperan a que se confirmen las calidades; calidades es la
	// elección, y tocadas dice si alguien la cambió (si no, va la recomendada).
	preparados []Preparado
	calidades  []int
	tocadas    bool
}

type estadoDrive struct {
	estadoCarga
	id          string
	fichero     *api.CastDriveFile
	libres      int64
	visibilidad string
	enviando    bool
	errorEnvio  string
	// estimacion es la de las calidades (solo del tamaño: aproximada).
	estimacion      *api.CastEstimate
	errorEstimacion bool
	calidades       []int
	tocadas         bool
}

type estadoGestionar struct {
	estadoCarga
	id            string
	video         api.CastVideo
	personas      []api.CastPerson
	errorPersona  string
	guardando     bool
	posterOcupado bool
	// cambiadoPintado: la última pantalla pintada tenía cambios sin guardar. Al teclear
	// solo se repinta cuando eso cambia.
	cambiadoPintado bool
	// capitulos son los de la descripción al pintar; capituloLargo, que el último no cupo.
	capitulos     []Capitulo
	capituloLargo bool
	cal           estadoCalidades
	// conv es la sección «Conversiones».
	conv estadoConversiones
}

type estadoEmitir struct {
	clave       *api.CastStreamKey
	visible     bool
	errorClave  string
	regenerando bool
	visibilidad string
	programando bool
	fuente      string
	// directos es nil mientras llegan; sinConexion, que no llegarán; estado, el de la
	// página (sin permiso para emitir).
	directos    []api.CastVideo
	sinConexion bool
	estado      Estado
	ahora       ahoraEmision
}

// ahoraEmision es «Emitir desde aquí»: lo elegido y cómo va.
type ahoraEmision struct {
	elegido                 *api.CastVideo
	visibilidad             string
	camara, pantalla, micro bool
	fase                    FaseEmision
	denegado                bool
	// video es el directo que se está emitiendo (el elegido o el recién programado).
	video api.CastVideo
}

// Nueva monta la app contra ese cliente. `w` es la ventana (diálogos, portapapeles,
// pantalla completa).
func Nueva(cli *api.Cast, v Vista, w fyne.Window) *App {
	a := &App{
		cli: cli, w: w, v: v, lanzar: func(f func()) { go f() }, enLaInterfaz: fyne.Do,
		tras: func(d time.Duration, f func()) { time.AfterFunc(d, f) },
	}
	// El buscador común de la suite (`md`, con lupa): el `sm` de 24 con letra de 12 era
	// el único así de pequeño (auditoría del 2026-11-24).
	a.buscador = ui.NuevoBuscador(v.Traduce("explore.search"))
	a.buscador.AlCambiar(func(s string) {
		if a.ruta == RutaExplorar {
			a.pintar()
		}
	})
	a.buscaInicio = ui.NuevoBuscador(v.Traduce("home.search"))
	a.buscaInicio.AlCambiar(func(string) {
		if a.ruta != RutaInicio {
			return
		}
		if a.esperaBusqueda != nil {
			a.esperaBusqueda.Stop()
		}
		gen := a.gen
		a.esperaBusqueda = time.AfterFunc(250*time.Millisecond, func() { a.hilo(gen, a.pedirInicio) })
	})
	a.tituloSubida = ui.NuevaEntrada(v.Traduce("upload.titleField")).Con(tallaCampo())
	a.tituloDirecto = ui.NuevaEntrada("").Con(tallaCampo())
	a.tituloDirecto.AlCambiar(alVaciarse(a.pintarSiEmitir))
	a.descDirecto = ui.NuevaAreaTexto("")
	a.descDirecto.Con(tallaCampo())
	a.tituloAhora = ui.NuevaEntrada("").Con(tallaCampo())
	a.tituloDrive = ui.NuevaEntrada("").Con(tallaCampo())
	a.tituloDrive.AlCambiar(alVaciarse(func() {
		if a.ruta == RutaDesdeDrive {
			a.pintar()
		}
	}))
	a.tituloAhora.AlCambiar(alVaciarse(a.pintarSiEmitir))
	a.comentario = ui.NuevaAreaTexto(v.Traduce("comments.placeholder"))
	a.comentario.Filas = 2
	a.comentario.Con(tallaCampo())
	a.comentario.AlAtajo = alCtrlIntro(a.comentar)
	a.comentario.AlCambiar(a.acortarComentario)
	a.busca = ui.NuevoBuscador(v.Traduce("comments.search")).Con(tallaCampo())
	a.busca.AlCambiar(func(string) { a.filtrarComentarios() })
	a.nota = ui.NuevaAreaTexto(v.Traduce("notes.placeholder"))
	a.nota.Filas = 2
	a.nota.Con(tallaCampo())
	a.nota.AlCambiar(a.notaEscrita)
	a.nota.AlAtajo = alCtrlIntro(a.ponerNota)
	a.mensaje = ui.NuevaEntrada(v.Traduce("chat.placeholder")).Con(tallaCampo())
	a.mensaje.AlTeclear = alIntro(a.enviarChat)
	a.chatLista = container.NewVScroll(container.NewStack())
	a.gTitulo = ui.NuevaEntrada("").Con(tallaCampo())
	a.gTitulo.AlCambiar(func(string) { a.pintarSiGestionar() })
	a.gDescripcion = ui.NuevaAreaTexto("")
	a.gDescripcion.Con(tallaCampo())
	a.gDescripcion.AlCambiar(a.descripcionTecleada)
	a.gCapitulo = ui.NuevaEntrada(v.Traduce("chapters.new")).Con(tallaCampo())
	a.gCapitulo.AlCambiar(alVaciarse(func() {
		if a.ruta == RutaGestionar {
			a.pintar()
		}
	}))
	a.gCapitulo.AlTeclear = alIntro(a.anadirCapitulo)
	a.gPersona = ui.NuevaEntrada(v.Traduce("manage.people.placeholder")).Con(tallaCampo())
	a.gPersona.AlTeclear = alIntro(a.anadirPersona)
	a.sub.visibilidad = api.CastOrg
	a.sub.cancelar = map[int]context.CancelFunc{}
	a.emi.visibilidad, a.emi.fuente = api.CastOrg, "rtmp"
	a.emi.ahora = ahoraEmision{visibilidad: api.CastOrg, micro: true}
	a.scroll = container.NewVScroll(container.NewStack())
	a.raiz = container.NewStack()
	a.avisos = ui.NuevaPilaAvisos()
	if app := fyne.CurrentApp(); app != nil {
		app.Settings().AddListener(func(fyne.Settings) {
			if varianteActual() != a.v.Variante {
				fyne.Do(a.pintar)
			}
		})
	}
	return a
}

// alVaciarse llama a `f` solo cuando el campo pasa de vacío a escrito o al revés: lo
// que habilita un botón, sin repintar la página a cada tecla.
func alVaciarse(f func()) func(string) {
	vacio := true
	return func(s string) {
		if v := strings.TrimSpace(s) == ""; v != vacio {
			vacio = v
			f()
		}
	}
}

// alIntro dispara `f` con Intro en un campo de una línea.
func alIntro(f func()) func(*fyne.KeyEvent) bool {
	return func(e *fyne.KeyEvent) bool {
		if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
			f()
			return true
		}
		return false
	}
}

// alCtrlIntro dispara `f` con Ctrl/⌘+Intro en un campo de varias líneas, donde Intro a
// secas es un salto de línea.
func alCtrlIntro(f func()) func(fyne.Shortcut) bool {
	return func(s fyne.Shortcut) bool {
		c, es := s.(*desktop.CustomShortcut)
		if !es || (c.KeyName != fyne.KeyReturn && c.KeyName != fyne.KeyEnter) ||
			c.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) == 0 {
			return false
		}
		f()
		return true
	}
}

// Objeto es lo que se cuelga de la ventana, debajo de la barra de la suite.
func (a *App) Objeto() fyne.CanvasObject { return a.raiz }

// Ruta dice en qué pantalla está.
func (a *App) Ruta() Ruta { return a.ruta }

// Arrancar enchufa el teclado y pide la primera pantalla: Inicio con sesión, Explorar
// sin ella (la portada pública es lo que se puede ver sin entrar).
func (a *App) Arrancar() {
	if a.w != nil {
		a.w.Canvas().SetOnTypedKey(a.tecla)
		ui.RanuraDeRunas(a.w.Canvas(), a.runa)
		a.w.SetOnDropped(a.soltado)
		a.w.Canvas().AddShortcut(&fyne.ShortcutPaste{}, func(fyne.Shortcut) { a.pegarFicheros() })
		// Después de la ranura de teclas: AlAtras la envuelve.
		ui.AlAtras(a.w.Canvas(), a.atras)
	}
	a.pedirAbiertas()
	if a.dentro() {
		a.ofrecerGrabaciones()
	}
	if a.gen > 0 {
		return // un enlace llegó antes y ya puso su pantalla
	}
	if a.dentro() {
		a.Ir(RutaInicio)
	} else {
		a.Ir(RutaExplorar)
	}
}

func (a *App) dentro() bool { return a.ConSesion != nil && a.ConSesion() }

// nuevaPantalla invalida lo que seguía en vuelo o sondeando de la pantalla anterior.
func (a *App) nuevaPantalla() {
	a.gen++
	a.soltarAntesala()
	if a.pararSondeo != nil {
		close(a.pararSondeo)
		a.pararSondeo = nil
	}
}

// Ir cambia a una de las pantallas sin parámetro.
func (a *App) Ir(r Ruta) {
	a.apuntar(lugar{ruta: r})
	a.salirDeVer()
	a.ruta = r
	a.nuevaPantalla()
	a.scroll.Offset = fyne.NewPos(0, 0)
	switch r {
	case RutaInicio:
		a.ini.fichas, a.ini.despuesEntero = nil, false
		if !a.ini.lote {
			a.ini.elegidos = nil
		}
		a.pedirInicio()
		a.pedirMiosDeAqui()
		// Lo que se procesa o está en directo cambia solo: cada 20 s, como la web.
		a.sondear(20*time.Second, a.hayVivoEnInicio, a.pedirInicio)
	case RutaExplorar:
		a.pedirExplorar(false)
	case RutaEmitir:
		a.pedirEmitir()
		gen := a.gen
		a.pedirAparatos(func() bool { return a.gen == gen }, a.pintarSiEmitir)
		a.sondear(15*time.Second, a.dentro, a.pedirDirectos)
	case RutaSubir:
		a.pedirCuota()
	case RutaModeracion:
		a.pedirModeracion()
	case RutaVer, RutaGestionar, RutaCanal, RutaDesdeDrive:
		// Llevan parámetro: AbrirVideo, AbrirGestionar y AbrirCanal.
	}
	a.pintar()
}

// irSubir va a «Subir», o a Importar si la app la tiene (la edición local).
func (a *App) irSubir() {
	if a.Importar != nil {
		a.Importar()
		return
	}
	a.Ir(RutaSubir)
}

func (a *App) irSeccion(s Seccion) {
	switch s {
	case SecInicio:
		a.Ir(RutaInicio)
	case SecExplorar:
		a.Ir(RutaExplorar)
	case SecEmitir:
		a.Ir(RutaEmitir)
	case SecSubir:
		a.irSubir()
	case SecModeracion:
		a.Ir(RutaModeracion)
	}
}

// hilo lleva `f` al hilo de la interfaz si la pantalla no ha cambiado.
func (a *App) hilo(gen int, f func()) {
	a.enLaInterfaz(func() {
		if gen == a.gen {
			f()
		}
	})
}

// ctx es el de una llamada al servicio: con tope.
func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 60*time.Second)
}

// ---- Pintar ----

// vistaDe decide en cuál de los estados está una pantalla.
func (a *App) vistaDe(e estadoCarga, sinDatos, vacia bool, reintentar func()) Vista {
	v := a.v
	v.AlEntrar = a.AlEntrar
	v.AlReintentar = reintentar
	v.Visto = a.visto
	if a.recuerda() {
		v.EnDespues, v.AlDespues = a.enDespues, a.alternarDespues
	}
	switch {
	case e.fallo != nil && sinDatos:
		v.Estado = estadoDeFallo(e.fallo)
		var ae *api.Error
		if errors.As(e.fallo, &ae) && ae.Message() != "" && v.Estado == Error {
			v.Detalle = ae.Message()
		}
	case e.cargando && sinDatos:
		v.Estado = Cargando
	case vacia:
		v.Estado = Vacia
	}
	return v
}

// sinSesion es la vista de una pantalla que la necesita cuando no la hay.
func (a *App) sinSesion() Vista {
	v := a.v
	v.AlEntrar, v.Estado = a.AlEntrar, SinSesion
	return v
}

// pantallaDeLaRuta es lo que se ve en la ruta actual y la sección del carril que le toca.
func (a *App) pantallaDeLaRuta() (fyne.CanvasObject, Seccion) {
	const ninguna = Seccion(255)
	switch a.ruta {
	case RutaInicio:
		return a.pantallaInicio(), SecInicio
	case RutaExplorar:
		return a.pantallaExplorar(), SecExplorar
	case RutaCanal:
		return a.pantallaCanal(), ninguna
	case RutaDesdeDrive:
		return a.pantallaDesdeDrive(), SecSubir
	case RutaVer:
		return a.pantallaVer(), ninguna
	case RutaSubir:
		return a.pantallaSubir(), SecSubir
	case RutaGestionar:
		return a.pantallaGestionar(), ninguna
	case RutaEmitir:
		return a.pantallaEmitir(), SecEmitir
	case RutaModeracion:
		return a.pantallaModeracion(), SecModeracion
	}
	return nil, ninguna
}

// pintar rehace la pantalla de la ruta actual.
func (a *App) pintar() {
	// La primera rejilla ya debe corresponder a la ventana. Si nace con el
	// ancho de escritorio, medirVentana la sustituye durante el primer gesto.
	if a.w != nil {
		if ancho := ui.AreaUtil(a.w.Canvas()).Width; ancho > 0 {
			a.v.Ventana = ancho
		}
	}
	a.v.Variante = varianteActual()
	if a.visor != nil {
		a.visor.ponerVariante(a.v.Variante)
	}
	if g := a.grabadora; g != nil && g.lo.visor != nil {
		g.lo.visor.ponerVariante(a.v.Variante)
	}
	if a.v.Teca != nil {
		a.v.Teca.Olvidar()
	}
	o, activa := a.pantallaDeLaRuta()
	conFab := (a.ruta == RutaInicio || a.ruta == RutaExplorar) && a.dentro()
	if conFab {
		o = ui.ConReservaFlotante(o) // que el «+» flotante no tape lo último
	}
	ui.Reponer(a.scroll, container.New(&a.movil.hueco, o))
	refresco := ui.RefrescarAlTirar(a.scroll, &ui.RefrescoLista{
		Arriba:     func() bool { return a.scroll.Offset.Y <= 0.5 },
		Puede:      a.puedeRefrescarLista,
		Revision:   func() uint64 { return ui.RevisionLista(a.gen) },
		Actualizar: a.refrescarLista,
	})
	cuerpo := refresco
	if barra := a.barraDeLote(); barra != nil {
		cuerpo, conFab = container.New(bandaArriba{}, barra, refresco), false
	}
	arm := ui.NuevoArmazon(container.New(&medirVentana{a: a}, cuerpo))
	arm.Menu = Lateral(a.v, activa, a.irSeccion)
	// Sin título: la barra única dice el nombre de marca del producto, como la web.
	a.raiz.Objects = []fyne.CanvasObject{arm}
	if conFab {
		// «Subir» es el «+» flotante (`BotonFlotante` de Marco.tsx, `fab` en Inicio y
		// Explorar), abajo a la derecha y en todos los anchos: la acción de crear de
		// Cast, como «Redactar» en Mail. En Sytue Office importa (irSubir).
		fab := ui.NuevoBotonFlotante(a.v.Traduce("nav.upload"), a.irSubir)
		capa := container.New(ui.CapaFlotante{}, fab)
		// Con el cajón abierto no se ve: el velo del cajón tapa la página, y el botón
		// quedaba encima de los dos (visto en el emulador).
		arm.AlCajon = func(abierto bool) {
			if abierto {
				capa.Hide()
			} else {
				capa.Show()
			}
		}
		a.raiz.Objects = append(a.raiz.Objects, capa)
	}
	if a.movil.ampliado == nil {
		a.raiz.Objects = append(a.raiz.Objects, a.avisos)
	}
	a.raiz.Refresh()
	a.actualizarEncendido()
}

// avisar es el `toast.notify` de la web: un aviso abajo que se va solo (el de peligro
// se queda hasta cerrarlo).
func (a *App) avisar(tono ui.TonoAviso, titulo string) {
	a.avisos.Notificar(ui.NuevoAviso(tono, titulo, ""))
}

// medirVentana ocupa todo y avisa a la app cuando el ancho cruza un corte: las rejillas
// cambian de columnas y hay que reconstruir.
type medirVentana struct{ a *App }

func (m *medirVentana) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (m *medirVentana) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
	a := m.a
	// La ventana es el contenido más el carril: lo que miden los cortes es la ventana.
	ventana := t.Width
	if a.w != nil {
		ventana = ui.AreaUtil(a.w.Canvas()).Width
		a.orientacion(a.w.Canvas().Size())
	}
	if ventana <= 0 || ventana == a.v.Ventana {
		return
	}
	antes := a.v.Ventana
	a.v.Ventana = ventana
	if ColumnasRejilla(ventana) != ColumnasRejilla(antes) || (ventana >= ui.CorteLG) != (antes >= ui.CorteLG) ||
		(ventana >= ui.CorteSM) != (antes >= ui.CorteSM) {
		go fyne.Do(a.pintar)
		return
	}
	go fyne.Do(a.scroll.Refresh)
}

// ---- Inicio ----

func (a *App) pedirInicio() {
	if !a.dentro() || a.cli == nil {
		return
	}
	a.ini.cargando, a.ini.fallo = true, nil
	gen, q := a.gen, strings.TrimSpace(a.buscaInicio.Texto())
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		// La búsqueda va al servicio (`q`) y solo acota lo mío, como en la web.
		mios, err := a.cli.Videos(c, api.CastMine, "", q, "", 24)
		var org, vivos, comp api.CastPage
		if err == nil {
			org, err = a.cli.Videos(c, api.CastOrgScope, api.CastStatusReady, "", "", 12)
		}
		if err == nil {
			vivos, _ = a.cli.Videos(c, api.CastOrgScope, api.CastStatusLive, "", "", 8)
			comp, _ = a.cli.Shared(c, "")
		}
		a.hilo(gen, func() {
			a.ini.cargando, a.ini.fallo, a.ini.pedidos = false, err, a.ini.pedidos || err == nil
			if err == nil {
				a.ini.d.Mios, a.ini.d.EnDirecto, a.ini.d.Compartidos = mios.Videos, vivos.Videos, comp.Videos
				a.ini.d.Organizacion = quitarDe(org.Videos, mios.Videos, vivos.Videos)
				if len(a.ini.d.Organizacion) > 8 {
					a.ini.d.Organizacion = a.ini.d.Organizacion[:8]
				}
				a.ini.cursor = mios.NextCursor
				a.recordarPosters(mios.Videos, org.Videos, vivos.Videos, comp.Videos)
			}
			a.pintar()
		})
	})
}

// masMios pide la página siguiente de «Mis vídeos».
func (a *App) masMios() {
	if a.cli == nil || a.ini.cursor == "" || a.ini.masCargando {
		return
	}
	a.ini.masCargando = true
	a.pintar()
	gen, q, cursor := a.gen, strings.TrimSpace(a.buscaInicio.Texto()), a.ini.cursor
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		p, err := a.cli.Videos(c, api.CastMine, "", q, cursor, 24)
		a.hilo(gen, func() {
			a.ini.masCargando = false
			if err == nil {
				a.ini.d.Mios = append(a.ini.d.Mios, p.Videos...)
				a.ini.cursor = p.NextCursor
				a.recordarPosters(p.Videos)
			}
			a.pintar()
		})
	})
}

// hayVivoEnInicio: algo de Inicio cambia solo (se procesa, se emite): se sondea.
func (a *App) hayVivoEnInicio() bool {
	if a.ini.elegidos != nil {
		return false // la lista no se mueve debajo de lo que se está marcando
	}
	for _, v := range a.ini.d.Mios {
		switch v.Status {
		case api.CastStatusUploading, api.CastStatusProcessing, api.CastStatusLive, api.CastStatusScheduled:
			return true
		}
	}
	return len(a.ini.d.EnDirecto) > 0
}

// sondear repite `f` cada `cada` mientras se siga en la misma pantalla y `hace`
// diga que hace falta (useSondeo de la web).
func (a *App) sondear(cada time.Duration, hace func() bool, f func()) {
	if a.sinSondeo {
		return
	}
	if a.pararSondeo == nil {
		a.pararSondeo = make(chan struct{})
	}
	a.sondearHasta(a.pararSondeo, cada, hace, f)
}

// sondearHasta es sondear con su propio `parar`: lo de un diálogo, que deja de
// sondearse al cerrarlo aunque se siga en la misma pantalla. Cambiar de pantalla
// también lo para.
func (a *App) sondearHasta(parar chan struct{}, cada time.Duration, hace func() bool, f func()) {
	if a.sinSondeo {
		return
	}
	gen := a.gen
	go func() {
		t := time.NewTicker(cada)
		defer t.Stop()
		for {
			select {
			case <-parar:
				return
			case <-t.C:
			}
			seguir := make(chan bool, 1)
			a.enLaInterfaz(func() {
				select {
				case <-parar:
					seguir <- false
					return
				default:
				}
				if gen != a.gen {
					seguir <- false
					return
				}
				if hace() {
					f()
				}
				seguir <- true
			})
			select {
			case <-parar:
				return
			case ok := <-seguir:
				if !ok {
					return
				}
			}
		}
	}()
}

// quitarDe deja de `vs` los que no están en ninguna de las otras listas: lo último de
// la organización sin repetir lo mío ni lo que está en directo.
func quitarDe(vs []api.CastVideo, otras ...[]api.CastVideo) []api.CastVideo {
	visto := map[string]bool{}
	for _, l := range otras {
		for _, x := range l {
			visto[x.ID] = true
		}
	}
	var out []api.CastVideo
	for _, x := range vs {
		if !visto[x.ID] {
			out = append(out, x)
		}
	}
	return out
}

func (a *App) pantallaInicio() fyne.CanvasObject {
	if !a.dentro() {
		return PantallaInicio(a.sinSesion(), Inicio{})
	}
	d := a.ini.d
	d.Busqueda, d.Texto = a.buscaInicio, strings.TrimSpace(a.buscaInicio.Texto())
	d.HayMas, d.CargandoMas, d.AlMas = a.ini.cursor != "", a.ini.masCargando, a.masMios
	vacia := d.Texto == "" && len(d.Mios)+len(d.EnDirecto)+len(d.Compartidos)+len(d.Organizacion) == 0
	v := a.vistaDe(a.ini.estadoCarga, !a.ini.pedidos, a.ini.pedidos && vacia, a.pedirInicio)
	a.completarInicio(&d)
	d.AlAbrir = a.abrir
	d.AlSubir = a.irSubir
	d.AlEmitir = func() { a.Ir(RutaEmitir) }
	return PantallaInicio(v, d)
}

// ---- Explorar ----

func (a *App) pedirExplorar(mas bool) {
	if a.cli == nil {
		return
	}
	if !mas {
		a.exp = estadoExplorar{}
	}
	a.exp.cargando, a.exp.fallo = true, nil
	gen, cursor := a.gen, a.exp.cursor
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		e, err := a.cli.Explore(c, cursor, 24)
		a.hilo(gen, func() {
			a.exp.cargando, a.exp.fallo = false, err
			if err == nil {
				a.exp.pedidos = true
				if !mas {
					a.exp.directos = e.Live
				}
				a.exp.videos = append(a.exp.videos, e.Videos...)
				a.exp.cursor, a.exp.mas = e.NextCursor, e.NextCursor != ""
				a.recordarPosters(e.Live, e.Videos)
			}
			a.pintar()
		})
	})
}

func (a *App) pantallaExplorar() fyne.CanvasObject {
	e := a.exp
	vacia := len(e.directos)+len(e.videos) == 0
	v := a.vistaDe(e.estadoCarga, !e.pedidos, e.pedidos && vacia, func() { a.pedirExplorar(false) })
	return PantallaExplorar(v, Explorar{
		Directos: e.directos, Videos: e.videos, Buscador: a.buscador, Texto: a.buscador.Texto(),
		HayMas: e.mas, CargandoMas: e.cargando && e.pedidos,
		AlMas: func() { a.pedirExplorar(true) }, AlAbrir: a.abrir,
	})
}

// ---- Canal ----

// AbrirCanal enseña el canal público de una organización.
func (a *App) AbrirCanal(org string) {
	a.apuntar(lugar{ruta: RutaCanal, param: org})
	a.salirDeVer()
	a.ruta = RutaCanal
	a.nuevaPantalla()
	a.scroll.Offset = fyne.NewPos(0, 0)
	a.can = estadoCanal{org: org}
	a.pedirCanal(false)
	a.pintar()
}

func (a *App) pedirCanal(mas bool) {
	if a.cli == nil {
		return
	}
	a.can.cargando, a.can.fallo = true, nil
	gen, org, cursor := a.gen, a.can.org, ""
	if mas {
		cursor = a.can.canal.NextCursor
	}
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		ch, err := a.cli.Channel(c, org, cursor)
		a.hilo(gen, func() {
			a.can.cargando, a.can.fallo = false, err
			if err == nil {
				a.can.pedidos = true
				previos := a.can.canal.Videos
				a.can.canal = ch
				if mas {
					a.can.canal.Videos = slices.Concat(previos, ch.Videos)
				}
				a.can.mas = ch.NextCursor != ""
				a.recordarPosters(ch.Videos)
			}
			a.pintar()
		})
	})
}

func (a *App) pantallaCanal() fyne.CanvasObject {
	c := a.can
	v := a.vistaDe(c.estadoCarga, !c.pedidos, c.pedidos && len(c.canal.Videos) == 0, func() { a.pedirCanal(false) })
	d := Canal{
		Org: c.org, Nombre: c.canal.Name, Videos: c.canal.Videos, HayMas: c.mas, CargandoMas: c.cargando && c.pedidos,
		AlMas: func() { a.pedirCanal(true) }, AlAbrir: a.abrir,
		AlDenunciar: func() { a.AbrirDenuncia(api.CastNewReport{Kind: api.CastReportChannel, Org: c.org}, "") },
	}
	// Sin moderación en el carril (Sytue Office) no hay a quién denunciar el canal.
	if !a.v.Tiene(SecModeracion) {
		d.AlDenunciar = nil
	}
	return PantallaCanal(v, d)
}

// ---- Los pósters ----

// recordarPosters apunta de dónde se pide el póster de cada vídeo: la clave de la caché
// es el id (la ruta lleva un token que cambia en cada respuesta).
func (a *App) recordarPosters(listas ...[]api.CastVideo) {
	for _, l := range listas {
		for _, x := range l {
			if x.PosterURL != "" {
				a.posters.Store(x.ID, x.PosterURL)
			}
		}
	}
}

// PedirPoster es la puerta de la caché de pósters a la red.
func (a *App) PedirPoster(c context.Context, id, _ string) ([]byte, error) {
	ruta, ok := a.posters.Load(id)
	if !ok || a.cli == nil {
		return nil, errors.New("cast: póster desconocido")
	}
	s, _ := ruta.(string)
	return a.cli.Poster(c, s)
}

// abrir es lo que hace una tarjeta.
func (a *App) abrir(x api.CastVideo) { a.AbrirVideo(x.ID) }

// ---- El teclado y soltar ----

// tecla recibe lo que se pulsa sin nada enfocado: en la página de un vídeo, los atajos
// del reproductor (espacio o K, ←/→ 5 s, J/L 10 s, Inicio y Fin, 0–9, F, M), como la
// web.
func (a *App) tecla(e *fyne.KeyEvent) {
	if a.ruta != RutaVer || a.tapado() {
		return
	}
	a.despertarMandos()
	r := a.mando()
	switch e.Name {
	case fyne.KeySpace, fyne.KeyK:
		if r != nil {
			r.Alternar()
		}
	case fyne.KeyLeft:
		if r != nil {
			r.Buscar(max(r.Posicion()-5*time.Second, 0))
		}
	case fyne.KeyRight:
		if r != nil {
			r.Buscar(r.Posicion() + 5*time.Second)
		}
	case fyne.KeyF:
		a.pantallaCompleta()
	case fyne.KeyM:
		a.alternarSilencio()
	case fyne.KeyP:
		a.alternarPiP()
	case fyne.KeyT:
		a.alternarCine()
	default:
		if !a.irConTecla(e.Name) {
			return
		}
	}
	if a.visor != nil {
		a.visor.Rehacer()
	}
}

// irConTecla lleva el vídeo adonde manda la tecla (J/L, Inicio/Fin, 0–9); false si la
// tecla no lleva a ningún sitio o no hay vídeo.
func (a *App) irConTecla(k fyne.KeyName) bool {
	r := a.mando()
	if r == nil {
		return false
	}
	destino, ok := DestinoDeTecla(k, r.Posicion(), r.Duracion())
	if ok {
		r.Buscar(destino)
	}
	return ok
}

// pantallaCompleta es el botón y la F: en la página de un vídeo, el reproductor a toda la
// pantalla (ampliado.go); en Gestionar, donde el vídeo es para elegir el póster, la ventana.
func (a *App) pantallaCompleta() {
	if a.Movil || a.ruta == RutaVer {
		a.alternarAmpliado()
		return
	}
	if a.w != nil {
		a.w.SetFullScreen(!a.w.FullScreen())
	}
}

func (a *App) alternarSilencio() {
	if r := a.deVer(); r != nil {
		r.Silenciar(!r.Silenciado())
		a.anotarGusto(func(g *Gustos) { g.Silencio = r.Silenciado() })
	}
	if a.visor != nil {
		if a.visor.Directo {
			a.silenciarDirecto()
		}
		a.visor.Rehacer()
	}
}

// soltado: soltar ficheros encima de la ventana los pone en la cola de subida, desde
// cualquier pantalla (la zona de soltar de la web, que en la app es la ventana entera).
func (a *App) soltado(_ fyne.Position, us []fyne.URI) {
	if len(us) == 0 || !a.dentro() {
		return
	}
	rutas := make([]string, 0, len(us))
	for _, u := range us {
		rutas = append(rutas, u.Path())
	}
	a.subirRutas(rutas)
}

func (a *App) subirRutas(rutas []string) {
	if a.ruta != RutaSubir {
		a.Ir(RutaSubir)
	}
	a.anadir(rutas)
}

// ficherosCopiados es [portapapeles.Ficheros]; las pruebas no leen el del sistema.
var ficherosCopiados = portapapeles.Ficheros

// pegarFicheros es ⌘/Ctrl+V fuera de un campo: los vídeos copiados en el gestor de ficheros se
// suben como si se soltaran. Lo que no lo es se deja estar: puede haberse copiado para otra app.
func (a *App) pegarFicheros() {
	if a.w.Canvas().Overlays().Top() != nil || !a.dentro() {
		return
	}
	gen := a.gen
	a.lanzar(func() {
		c, fin := ctx()
		defer fin()
		videos := slices.DeleteFunc(ficherosCopiados(c), func(r string) bool { return !esVideo(r) })
		a.hilo(gen, func() {
			if len(videos) > 0 {
				a.subirRutas(videos)
			}
		})
	})
}

// esVideo mira la extensión: lo que el transcodificador sabe leer
// (api.CastExtensionesOriginal).
func esVideo(nombre string) bool { return api.CastEsOriginal(nombre) }

// AbrirEnlace atiende una dirección de la web de Cast o `sytue-cast:`: `/watch/<id>`,
// `/manage/<id>`, `/c/<org>`, `/explore`, `/studio`, `/upload` y `/moderation` (a donde
// lleva el aviso de una denuncia). Dice si la entendió.
func (a *App) AbrirEnlace(u *url.URL) bool {
	partes := partesDeEnlace(u)
	if len(partes) == 0 || partes[0] == "" {
		a.Ir(RutaInicio)
		return true
	}
	if r, hay := rutasSinParametro[partes[0]]; hay {
		a.Ir(r)
		return true
	}
	switch {
	case (partes[0] == "watch" || partes[0] == "embed") && len(partes) > 1:
		a.empieza, _ = InicioDeEnlace(u.Query().Get("t"))
		a.AbrirVideo(partes[1])
	case partes[0] == "manage" && len(partes) > 1:
		a.AbrirGestionar(partes[1])
	case partes[0] == "c" && len(partes) > 1:
		a.AbrirCanal(partes[1])
	case partes[0] == "upload" && u.Query().Has("drive"):
		a.AbrirDesdeDrive(u.Query().Get("drive"))
	case partes[0] == "upload":
		a.Ir(RutaSubir)
	default:
		return false
	}
	return true
}

// partesDeEnlace son los trozos de la ruta de un enlace a Cast sin el prefijo `/cast` de
// la web ni la organización que va detrás de él (la forma canónica, ADR 0056).
func partesDeEnlace(u *url.URL) []string {
	partes := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(partes) > 0 && partes[0] == "cast" {
		partes = partes[1:]
	}
	if len(partes) > 1 && !esRutaDeCast(partes[0]) && esRutaDeCast(partes[1]) {
		partes = partes[1:]
	}
	return partes
}

// VideoDeEnlace es el vídeo que abre un enlace `/watch/<id>` (o `/embed/<id>`), o "": lo
// que hace AbrirEnlace con él, sin abrir nada. Lo usa la prueba de las filas del widget.
func VideoDeEnlace(u *url.URL) string {
	partes := partesDeEnlace(u)
	if len(partes) > 1 && (partes[0] == "watch" || partes[0] == "embed") {
		return partes[1]
	}
	return ""
}

// rutasSinParametro son las páginas que se abren solo con su nombre.
var rutasSinParametro = map[string]Ruta{"explore": RutaExplorar, "studio": RutaEmitir, "moderation": RutaModeracion}

func esRutaDeCast(s string) bool {
	switch s {
	case "watch", "embed", "manage", "c", "explore", "studio", "upload", "moderation":
		return true
	}
	return false
}

// Repintar vuelve a pedir el pintado de lo que hay, sin reconstruir: lo que llama la
// caché de pósters cuando llega uno.
func (a *App) Repintar() {
	if a.scroll.Content != nil {
		a.scroll.Content.Refresh()
	}
}

// Recargar vuelve a pedir la pantalla actual: al entrar o salir de la sesión, lo que
// había era de otra persona (o de nadie).
func (a *App) Recargar() {
	// El contador de denuncias es de quien acaba de entrar (o de nadie).
	a.v.Denuncias = 0
	a.pedirAbiertas()
	switch a.ruta {
	case RutaVer:
		a.empieza = a.ver.inicio
		a.AbrirVideo(a.ver.id)
	case RutaGestionar:
		a.AbrirGestionar(a.ges.id)
	case RutaCanal:
		a.AbrirCanal(a.can.org)
	default:
		a.Ir(a.ruta)
	}
}

// EsEnlaceDeCast dice si una dirección es de esta app: `sytue-cast:` o una página de
// la web de Cast que la app sabe enseñar.
func EsEnlaceDeCast(u *url.URL) bool {
	if u.Scheme != api.Esquema("cast") && !strings.HasPrefix(u.Host, "cast.") {
		return false
	}
	partes := strings.Split(strings.Trim(u.Path, "/"), "/")
	if slices.ContainsFunc(partes, esRutaDeCast) {
		return true
	}
	return len(partes) <= 1
}
