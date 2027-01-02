// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// paridad-web: apps/frontend/apps/photos/src/pages/index.astro
// paridad-web: apps/frontend/apps/photos/src/pages/favorites.astro
// paridad-web: apps/frontend/apps/photos/src/pages/albums.astro
// paridad-web: apps/frontend/apps/photos/src/pages/album.astro
// paridad-web: apps/frontend/apps/photos/src/pages/duplicates.astro
// paridad-web: apps/frontend/apps/photos/src/pages/trash.astro
// paridad-web: apps/frontend/apps/photos/src/pages/similar.astro
// paridad-web: apps/frontend/apps/photos/src/pages/nearby.astro
// paridad-web: apps/frontend/apps/photos/src/pages/shared.astro

package photos

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"weak"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/autorizacion"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/exif"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/puntas"
)

// # La app viva
//
// Las pantallas de este paquete son funciones de sus datos (ver photos.go). App es lo
// que las anima: guarda el estado que en la web vive en los `useState` de PhotosApp.tsx
// y de sus hermanas, llama a syphotos por `apps/nucleo/api` y, cada vez que algo cambia,
// vuelve a construir la pantalla con la función que toca.
//
// Rehacer la pantalla entera es lo que hace Preact con un `setState`, y aquí cuesta poco
// porque lo caro —decodificar y remuestrear fotos— está en la Fototeca y no se repite.
// Lo que NO se rehace son los campos donde se escribe: viven en App y se vuelven a
// colgar de la pantalla nueva, para que el foco y lo escrito no se pierdan a media
// palabra.
//
// Todo lo que toca el estado corre en el hilo de la interfaz: las llamadas al servicio
// van a una goroutine (`lanzar`) y vuelven con `fyne.Do`. Así no hay cerrojos.

// Ruta es la pantalla en la que está la app: las ocho de la web que tienen sesión y el
// álbum compartido (`/p/{token}`), que no la tiene. El editor (`/edit`) no es
// navegación: ver `abrirEditor`.
type Ruta uint8

// Las seis primeras van en el mismo orden que las secciones del carril.
const (
	RutaFotos Ruta = iota
	RutaFavoritas
	RutaAlbumes
	// RutaCompartidos es «Compartido conmigo» (`/shared`): los álbumes que otras
	// personas me han dado. Uno de ellos abierto es RutaCompartido.
	RutaCompartidos
	RutaRepetidas
	RutaPapelera
	RutaAlbum
	RutaParecidas
	RutaCerca
	// RutaPublica es el álbum compartido por enlace: se entra por AbrirPublico.
	RutaPublica
	// RutaCompartido es un álbum compartido conmigo (`/shared?album=`): se entra por
	// AbrirCompartido.
	RutaCompartido
)

// Tamaños de página y topes de la web.
const (
	// PaginaLinea es el `limite = 100` de `lineaDeTiempo`.
	PaginaLinea = 100
	// AntesDelFinal es el `rootMargin: '800px'` del centinela: la página siguiente se
	// pide una pantalla antes de llegar abajo, no cuando ya se ve el hueco.
	AntesDelFinal = 800
	// EsperaBusqueda es el `setTimeout(…, 250)` entre teclear y pedir.
	EsperaBusqueda = 250 * time.Millisecond
	// TopeParecidas es el `slice(0, 12)` de «Más como estas».
	TopeParecidas = 12
)

// App es Sytue Photos en marcha. El cero no vale: se crea con Nueva.
type App struct {
	cli *api.Photos
	w   fyne.Window
	v   Vista

	lapiz deLapiz // el del editor (lapiz.go)

	// anyadir es el «+» flotante (`BotonFlotante` en la web), en todos los anchos: añadir
	// fotos en la galería y en un álbum, y crear uno en «Álbumes». capaAnyadir lo coloca y
	// se esconde en las demás páginas y sin sesión.
	anyadir     *ui.BotonFlotante
	capaAnyadir *fyne.Container

	// Drive es el cliente de Sytue Drive, donde viven los originales: subir es dejar el
	// fichero en «/Fotos» y luego indexarlo. nil: no se puede subir.
	Drive *api.Drive
	// DriveDeSubida es el Drive donde suben «Añadir fotos» y la copia, preguntado en
	// cada subida: el del servidor mientras admita escrituras y, cuando ya no (está en
	// almacenamiento privado, la bóveda de la ADR 0086), el Drive privado de la
	// persona. Lo que se sube a uno privado va cifrado y la galería del servidor no lo
	// indexa. nil: siempre [App.Drive].
	DriveDeSubida func(context.Context) (*api.Drive, error)
	// GaleriaCifrada es el Drive de la bóveda para la galería cifrada (ADR 0086), con el
	// índice que comparte con la web (`nucleo/photos/galeriacifrada`). (nil, nil): el
	// Drive de la persona no está en la bóveda. Sin `abrir`, no pide desbloquearlo:
	// [ErrDriveCifradoCerrado] si aún no lo está. nil: no hay galería cifrada.
	GaleriaCifrada func(ctx context.Context, abrir bool) (*api.Drive, error)
	// ClaveEnDispositivo dice si la clave de desbloqueo de Sytue ID está en este
	// dispositivo (con la sesión, en el almacén seguro del sistema): con ella, la puerta
	// de la bóveda abre sola el Drive cifrado, así que la galería se lo pide al entrar
	// (galeria_cifrada.go) y la copia con la app cerrada también (copia_fondo.go). Solo
	// pregunta; la clave no sale de la sesión. nil: no.
	ClaveEnDispositivo func() bool
	// AlEntrar abre Sytue ID. Es lo que ofrece la pantalla cuando no hay sesión.
	AlEntrar func()
	// AbrirWeb abre una dirección en el navegador del sistema: el editor de la web, el
	// mapa. nil: no se ofrece.
	AbrirWeb func(url string)
	// WebDe compone la dirección de una página de la WEB de Fotos: el editor
	// (`/edit?id=`) y el álbum compartido (`/p/{token}`).
	WebDe func(ruta string) string
	// Guardar deja una descarga en la carpeta de descargas y dice dónde.
	Guardar func(nombre string, datos []byte) (string, error)
	// Elegir abre el selector de ficheros del sistema y devuelve lo elegido. nil: no
	// hay selector, y «Añadir fotos» solo admite soltar.
	Elegir func() ([]string, error)
	// ElegirDelEditor es el de lo que se trae al editor: una tabla de color (`.cube`…) o una selección. nil, el del
	// sistema.
	ElegirDelEditor func() ([]string, error)
	// RutaPinceles es el fichero de los pinceles de quien ha entrado ([RutaPinceles]). nil: valen
	// mientras no se cierre la app.
	RutaPinceles func() (string, error)
	// ImportarVideo mete en la fototeca un VÍDEO elegido con «Añadir fotos» o soltado en
	// la ventana (Sytue Office: copiado, con su duración y su póster, FO-09); con él,
	// «Añadir fotos» y soltar admiten además los vídeos de `carrete.TipoDe`. nil, como en
	// la conectada: solo imágenes.
	// Devuelve el id de la foto, para meterlo en el álbum en el que se añadió.
	ImportarVideo func(ctx context.Context, ruta string) (string, error)
	// AbrirApp abre otra app de la suite por su esquema (con la web de respaldo): la
	// vuelta del editor a la carpeta de Drive de la que se vino.
	AbrirApp func(producto, ruta string)
	// IA es el cliente de Sytue AI (`*api.IA`) o, en Sytue Office, la IA que la persona
	// configuró: describir, preguntar, ampliar una búsqueda y editar. nil: se dice lo
	// mismo que dice la web cuando no está configurada.
	IA api.Asistente
	// ExportarFototeca es «Exportar la fototeca» en la barra de la galería: Rotulo y qué
	// hace al pulsarlo. nil, como en la conectada: no se ofrece.
	ExportarFototeca *AccionExtra
	// ImportarFototeca es «Importar» en la barra de la galería (Sytue Office: del carrete,
	// de una carpeta, carpetas vigiladas; FO-04 y FO-09). nil, como en la conectada.
	ImportarFototeca *AccionExtra
	// Directorio traduce el correo que se escribe al compartir un álbum al `sub` con que
	// se guarda, y de vuelta para decir quién lo compartió. nil: no se ofrece compartir
	// con personas, y quien comparte conmigo sale como «alguien de tu organización».
	Directorio *api.Directorio

	// Galeria es la galería DEL SISTEMA (`apps/nucleo/carrete`): de donde lee la copia de
	// seguridad. nil, o sin galería en este sistema: no se ofrece la copia.
	Galeria GaleriaSistema
	// Copia es la copia de seguridad de este dispositivo, con su registro. nil: no hay.
	Copia *Copia
	// AlCambiarCopia recibe los ajustes de la copia cada vez que cambian (y al arrancar):
	// es quien le dice al sistema cuándo despertar a la app para copiar con ella cerrada.
	// nil: no hay copia con la app cerrada.
	AlCambiarCopia func(AjustesCopia)
	// FondoDisponible: la copia sigue con la app cerrada en este sistema (Android, iOS), y
	// el diálogo lo dice.
	FondoDisponible bool
	// DestinoGaleria es a qué galería del sistema llevan «Añadir a Fotos» (macOS) y
	// «Guardar en Imágenes» (Windows, Linux), en el visor y en la selección.
	DestinoGaleria DestinoGaleria
	// SeguirEnFondo pide al sistema tiempo para acabar una subida al pasar a segundo plano
	// (sistema.SeguirEnFondo). nil: no hace falta.
	SeguirEnFondo func(nombre string) (terminar func())
	// PausaEnFondo: este sistema cierra la app que sigue trabajando fuera de la pantalla
	// (iOS), así que la copia y la galería cifrada esperan a que vuelva (EnPausa).
	PausaEnFondo bool

	// Reproductor monta, para el visor, el reproductor de un VÍDEO de la galería
	// (api.Photo.EsVideo) en vez de su póster: el objeto y con qué pararlo al pasar a
	// otra o cerrar el visor (Sytue Office, FO-09). nil, como en la conectada: un vídeo
	// se enseña como una foto.
	Reproductor func(api.Photo) (fyne.CanvasObject, func())
	// AvisoDeFoto es lo que el visor dice por su cuenta de una foto (Sytue Office: que su
	// original enlazado ya no está, FO-09); "" o nil, nada.
	AvisoDeFoto func(api.Photo) string

	// Almacen guarda en este dispositivo cómo mira cada persona su galería (vista.go).
	// nil: vale lo elegido mientras la app siga abierta.
	Almacen Almacen

	// NoEncontrado enseña la página «no encontrada» de la suite y dice si había quién.
	// Es lo que contesta la web a un enlace `/p/` que no existe (un 404). nil, o si
	// devuelve false, la pantalla dice «error» como cualquier otra.
	NoEncontrado func() bool

	// lanzar ejecuta una llamada al servicio. En la app va a una goroutine; los
	// guardianes la ponen en línea para leer el estado sin carreras.
	lanzar                  func(func())
	vida                    context.Context
	cancelarVida            context.CancelFunc
	identidad               string
	identidadAdoptada       bool
	refrescando             bool
	cerrada                 bool
	reanudandoImportaciones bool
	// espera es el retardo de la búsqueda; cero en los guardianes.
	espera time.Duration

	raiz *fyne.Container
	// arm es el armazón de la suite —carril, barra del teléfono— y encima, la caja de la
	// cabecera de la vista, quieta sobre el desplazamiento.
	arm         *ui.Armazon
	encima      *fyne.Container
	carril      carrilPuesto
	scroll      *container.Scroll
	buscador    *ui.Entrada
	recientes   ui.Sugerencias // las búsquedas recientes, bajo él (recientes.go)
	ruta        Ruta
	corte       int
	gen         int
	temporizado *time.Timer
	albumes     []api.Album // la lista para los selectores; nil, sin pedir
	huellas     sync.Map    // id → huella de la receta tras girar

	// sinAlmacen es lo elegido en «Vista» cuando no hay [App.Almacen].
	sinAlmacen ComoSeVe
	// personal es lo mismo para lo demás que se recuerda (personal.go).
	personal map[string]string
	// ajustes son los de «Copiar ajustes», para pegarlos en otras; nil, ninguno.
	ajustes *api.Receta
	// recetas recuerda lo que no se sabe si llegó, para poder repetir girar y pegar.
	recetas recetasEnLote
	// sub es la subida en marcha; nil, ninguna.
	sub *subidaEnCurso
	// enCola son las tandas pedidas con otra en marcha: suben detrás, en orden.
	enCola []encargoSubida
	// eligiendo es el diálogo de añadir fotos al álbum; nil, cerrado.
	eligiendo *anyadirAlAlbum

	// arrastrando es que hay ficheros arrastrándose por encima de la ventana.
	arrastrando bool

	// Los buscadores de lo ya cargado: los álbumes, el álbum abierto y el cifrado abierto
	// (albumes_menu.go). Viven aquí por lo mismo que `buscador`.
	campoBuscarAlbum, campoEnAlbum, campoEnCifrado *ui.Entrada

	// atajos son los Ctrl/⌘ puestos en la ventana (pegar_imagen.go).
	atajos []fyne.Shortcut

	// avisos son los toasts de la casa (Toast.tsx): lo acabado y el «Deshacer» de la
	// papelera. El progreso sigue en línea.
	avisos *ui.PilaAvisos
	// tirando son las fotos de camino a la papelera (ver tirarSinRepetir).
	tirando map[string]bool

	g   estadoGaleria
	alb estadoAlbumes
	uno estadoAlbum
	pap estadoPapelera
	rep estadoRepetidas
	enc estadoEncontradas
	vis *estadoVisor
	ed  *estadoEditor
	peg estadoPegado
	rec estadoRecuerdos
	// pinceles son los que se ha hecho quien edita (pinceles.go).
	pinceles puntas.Biblioteca
	// tomas son los ajustes de la toma ya leídos de los originales; el cero, que no los trae.
	tomas map[string]exif.Toma
	// cif es la galería cifrada (galeria_cifrada.go); minisCif descifra sus miniaturas
	// para las Fototecas, y cifDesviadas dice que ya se les enseñó a pedírselas.
	cif          estadoCifradas
	minisCif     *miniaturasCifradas
	cifDesviadas bool
	// aperturaCif despierta a quien espera a que se abra el Drive de la bóveda (la
	// galería cifrada y las subidas, App.abrirDriveCifrado).
	aperturaCif aperturaCifrada
	// anyos son los años con fotos de la vista abierta: la barra para saltar a uno.
	anyos []api.TimelineYear
	pub   estadoPublico
	cmp   estadoCompartidos
	aj    api.PhotosSettings
	cop   estadoCopia
	// terminarFondo cierra el tiempo pedido con SeguirEnFondo; nil, no se ha pedido.
	terminarFondo func()
	// enFondo: la app ha dejado la pantalla (AlFondo) y no ha vuelto (AlVolver).
	enFondo atomic.Bool
	// abiertoEnPausa: el Drive cifrado se abrió con la app fuera de la pantalla (EnPausa).
	abiertoEnPausa bool

	// cuenta es `identidad` para leerla desde otras goroutines: la descarga que guarda en
	// la galería del sistema marca la foto en el registro de la copia de esa cuenta.
	cuenta atomic.Value
}

// estadoCarga es lo común a las pantallas que piden UNA cosa al entrar.
type estadoCarga struct {
	cargando bool
	fallo    error
	aviso    string
	error    string
}

type estadoGaleria struct {
	estadoCarga
	fotos   []api.Photo
	cursor  string
	fin     bool
	texto   string
	tambien []string
	marcas
	// desde es la fecha a la que se saltó, `AAAA`, `AAAA-MM` o `AAAA-MM-DD` (la primera
	// página empieza en ella); "", desde lo más reciente. Vive en la galería para que
	// buscar —que la rehace— la olvide.
	desde string
	// buscada es la foto de «Ver en la galería» que aún no ha llegado, y masPaginas las que
	// quedan por pedir para dar con ella.
	buscada    string
	masPaginas int
	lote       *[2]int // describiendo: hechas, total
	parar      bool
	ampliando  bool
	// pendiente es la búsqueda que espera al temporizador: aún no se ha pedido, así que
	// cuenta como cargando y no dice «Ninguna foto coincide con…» mientras se teclea.
	pendiente bool
	// siguienteAlLlegar abre la foto siguiente en el visor en cuanto llegue la página:
	// es el `cargarMas().then(() => setAbierta(abierta + 1))` de la web.
	siguienteAlLlegar bool
}

type estadoAlbumes struct {
	estadoCarga
	lista    []api.Album
	montones [][]api.Photo
	buscando bool
	creando  bool
	// organizando: se ha pedido «Organizar con IA» en el «…» y se ve su sección.
	organizando bool
	// org es «Organizar con IA» (organizar.go).
	org estadoOrganizar
}

type estadoAlbum struct {
	estadoCarga
	marcas
	id    string
	album api.Album
	fotos []api.Photo
	// buscada es la foto con la que se vuelve del editor (enfocarBuscada).
	buscada string
}

type estadoPapelera struct {
	estadoCarga
	marcas
	fotos []api.Photo
	// retencion son los días antes de la purga; 0, la papelera no caduca.
	retencion int
}

type estadoRepetidas struct {
	estadoCarga
	// grupos son los que llegaron y tiradas, lo que ya no está en ellos: deshacer es sacarlo
	// de ahí, y el grupo vuelve a su sitio con sus fotos en su orden.
	grupos     [][]api.Photo
	tiradas    map[string]bool
	trabajando bool
	// conDescartados enseña también los que se han descartado en este dispositivo.
	conDescartados bool
}

type estadoEncontradas struct {
	estadoCarga
	ids         []string
	referencias []api.Photo
	fotos       []api.Photo
	coordenadas string
}

type estadoPublico struct {
	estadoCarga
	token string
	album api.PublicAlbum
	// teca y grande piden por el enlace, sin sesión: son otras que las de la galería
	// porque la puerta es otra (PublicVariant con el token).
	teca, grande *Fototeca
	// abierta es la foto enseñada sola; real, su tamaño real.
	abierta *api.Photo
	real    bool
	capa    *capaVisor
}

type estadoRecuerdos struct {
	lista   []api.Memory
	pedidos bool
	// abierto es el año por el que pasa el visor (desdeRecuerdo).
	abierto int
}

// Nueva monta la app contra ese cliente. `w` es la ventana: de ella salen el lienzo de
// los diálogos y el portapapeles. Sin cliente (nil) pinta lo que tenga y no pide nada.
func Nueva(cli *api.Photos, v Vista, w fyne.Window) *App {
	a := &App{
		cli: cli, w: w, v: v, espera: EsperaBusqueda,
		lanzar:   func(f func()) { go f() },
		avisos:   ui.NuevaPilaAvisos(),
		minisCif: &miniaturasCifradas{},
	}
	a.vida, a.cancelarVida = context.WithCancel(context.Background())
	a.prepararBuscador()
	a.campoBuscarAlbum = a.nuevoBuscadorDe("albums.search")
	a.campoEnAlbum = a.nuevoBuscadorDe("album.search")
	a.campoEnCifrado = a.nuevoBuscadorDe("album.search")
	a.scroll = container.NewVScroll(container.NewStack())
	a.scroll.OnScrolled = func(fyne.Position) { a.quizaMas(); a.pegar() }
	a.peg.capa = container.NewWithoutLayout()
	refresco := ui.RefrescarAlTirar(a.scroll, &ui.RefrescoLista{
		Arriba:     func() bool { return a.scroll.Offset.Y <= 0.5 },
		Puede:      a.puedeRefrescarLista,
		Revision:   func() uint64 { return ui.RevisionLista(a.gen) },
		Actualizar: a.refrescarLista,
	})
	a.anyadir = ui.NuevoBotonFlotante(v.Traduce("gallery.add"), a.elegirFicheros)
	a.capaAnyadir = container.New(ui.CapaFlotante{}, a.anyadir)
	a.capaAnyadir.Hide()
	// La pila de avisos es HERMANA del contenido, no una capa (ver ui/aviso.go).
	a.encima = container.NewStack()
	// Lo pegado va entre las fotos y la cabecera: al salir por arriba pasa por debajo.
	hoja := container.New(&hojaLayout{}, refresco, a.peg.capa, a.encima)
	a.arm = ui.NuevoArmazon(hoja)
	a.raiz = container.New(&raizLayout{a: a}, a.arm, a.capaAnyadir, a.avisos)
	a.corte = claseVentana(v.Ventana)
	// El tema se cambia en caliente desde el menú de cuenta (o desde otra app de la
	// suite): las pantallas de Photos se arman con colores ya resueltos, así que hay que
	// rehacerlas. Sin esto se quedaban en la variante con la que arrancó la app.
	if application := fyne.CurrentApp(); application != nil {
		reference := weak.Make(a)
		application.Settings().AddListener(func(fyne.Settings) {
			fyne.Do(func() {
				current := reference.Value()
				if current == nil || current.cerrada {
					return
				}
				if varianteActual() != current.v.Variante {
					current.pintar()
					if current.vis != nil {
						current.pintarVisor()
					}
				}
			})
		})
	}
	return a
}

// varianteActual es la de la suite ahora mismo: la elegida en el menú de cuenta o, si no,
// la del sistema.
func varianteActual() tema.Variante { return tema.De(fyne.CurrentApp().Settings().ThemeVariant()) }

// Objeto es lo que se cuelga de la ventana (debajo de la barra de la suite).
func (a *App) Objeto() fyne.CanvasObject { return a.raiz }

// Ruta dice en qué pantalla está.
func (a *App) Ruta() Ruta { return a.ruta }

// Arrancar enchufa el teclado y pide la primera pantalla.
func (a *App) Arrancar() {
	if a.cerrada {
		return
	}
	a.desviarCifradas()
	if a.w != nil {
		a.w.Canvas().SetOnTypedKey(a.teclaSuelta)
		// «?» fuera de la galería y del visor (álbumes, personas…) es de la suite.
		ui.RanuraDeRunas(a.w.Canvas(), a.runaSuelta)
		ui.AlAtras(a.w.Canvas(), a.atras)
		a.w.SetOnDropped(a.soltado)
		a.engancharAtajos()
	}
	// Un enlace a un álbum compartido puede haber llegado ANTES: con la app cerrada, el
	// sistema la arranca con él y la sesión lo entrega en cuanto hay receptor.
	if a.ruta != RutaPublica && a.ruta != RutaCompartido {
		a.Ir(RutaFotos)
		a.reanudarImportaciones()
	}
	a.iniciarCopia()
}

// Ir cambia de pantalla y pide lo que esa pantalla necesita, como un `href` de la web.
func (a *App) Ir(r Ruta) { a.irCon(r, estadoGaleria{}) }

// irCon es Ir diciendo con qué se entra en la galería: vacía o ya en una fecha.
func (a *App) irCon(r Ruta, g estadoGaleria) {
	a.cancelarFotos()
	a.cerrarVisor()
	a.cerrarEditor()
	a.cerrarPublica()
	a.cerrarEleccion()
	a.ruta = r
	a.gen++
	a.recetas.olvidar()
	a.scroll.Offset = fyne.NewPos(0, 0)
	switch r {
	case RutaFotos, RutaFavoritas:
		if a.temporizado != nil {
			a.temporizado.Stop()
		}
		a.g = g
		// Los años de la otra vista (todas o favoritas) no valen: fuera hasta que lleguen.
		a.anyos = nil
		a.buscador.PonerTexto("") // dispara AlCambiar con "", que no cambia nada
		a.recientes.Cerrar()
		a.pintar()
		a.cargarMas()
		a.pedirRecuerdos()
		a.pedirAnyos()
		a.entrarEnCifradas()
	case RutaAlbumes:
		a.campoBuscarAlbum.PonerTexto("") // antes de vaciar: repinta con lo que había
		a.cif.marcas = marcas{}
		a.alb = estadoAlbumes{cargando: true}
		a.pintar()
		a.pedirAlbumes()
		a.pedirAjustes()
		a.entrarEnCifradas()
	case RutaRepetidas:
		a.rep = estadoRepetidas{cargando: true}
		a.pintar()
		a.pedirRepetidas()
		a.pedirAjustes()
	case RutaPapelera:
		a.pap = estadoPapelera{cargando: true}
		a.pintar()
		a.pedirPapelera()
	case RutaCompartidos:
		a.cmp = estadoCompartidos{cargando: true}
		a.pintar()
		a.pedirCompartidos()
	case RutaCompartido:
		a.pedirCompartido()
	case RutaAlbum, RutaParecidas, RutaCerca:
		// Estas tres llevan parámetro: se entra por AbrirAlbum, AbrirParecidas y
		// AbrirCerca.
		a.pintar()
	case RutaPublica:
		a.pedirPublico()
	}
}

// cancelarFotos retira las colas de la pantalla anterior, sin vaciar las cachés.
func (a *App) cancelarFotos() {
	vistas := map[*Fototeca]bool{}
	for _, f := range []*Fototeca{a.v.Teca, a.v.TecaGrande, a.pub.teca, a.pub.grande, a.cmp.teca} {
		if f != nil && !vistas[f] {
			vistas[f] = true
			f.Cancelar()
		}
	}
}

// AlFondo cancela descargas y preparaciones que ya no se ven, también al cerrar.
func (a *App) AlFondo() {
	a.enFondo.Store(true)
	a.cancelarFotos()
	a.AlFondoCopia()
}

// AlVolver reconstruye los rasters retirados al salir de primer plano.
func (a *App) AlVolver() {
	a.enFondo.Store(false)
	a.soltarFondo()
	if a.cerrada {
		return
	}
	a.pintar()
	if a.vis != nil {
		a.pintarVisor()
	}
	if a.pub.abierta != nil {
		a.pintarPublica()
	}
	// Lo fotografiado mientras la app estaba en segundo plano, y lo que quedó a medias.
	a.rondaCopia()
	if a.abiertoEnPausa {
		a.abiertoEnPausa = false
		a.seguirConDriveAbierto()
	}
}

// irSeccion es lo que hace un destino del carril, que en el teléfono es un cajón.
func (a *App) irSeccion(s Seccion) {
	a.arm.CerrarCajon()
	a.Ir(Ruta(s))
}

// hilo lleva `f` al hilo de la interfaz si la generación no ha cambiado: una respuesta
// que llega después de cambiar de pantalla es de otra pantalla y se tira.
func (a *App) hilo(gen int, f func()) {
	fyne.Do(func() {
		if !a.cerrada && gen == a.gen {
			f()
		}
	})
}

// ctx es el de una llamada al servicio: con tope, para que una red colgada no deje la
// rueda girando para siempre.
func ctx(vida context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(vida, 60*time.Second)
}

// ---- Pintar ----

// pintar rehace la pantalla de la ruta actual con su estado.
func (a *App) pintar() {
	a.v.Variante = varianteActual()
	a.v.Escala = a.comoSeVe().Escala()
	if a.v.Teca != nil {
		a.v.Teca.Olvidar()
	}
	if a.v.TecaGrande != nil {
		a.v.TecaGrande.Olvidar()
	}
	if a.pub.teca != nil {
		a.pub.teca.Olvidar()
		a.pub.grande.Olvidar()
	}
	a.peg.pila, a.peg.barra, a.peg.meses, a.peg.cual, a.peg.copiaMes, a.peg.copiaBarra = nil, nil, a.peg.meses[:0], -1, nil, nil
	a.encima.Objects = nil
	var o fyne.CanvasObject
	switch a.ruta {
	case RutaFotos, RutaFavoritas:
		o = a.pantallaGaleria()
	case RutaAlbumes:
		o = a.conPegado(PantallaAlbumes(a.vistaDe(a.alb.estadoCarga, a.alb.lista == nil, len(a.alb.lista) == 0), a.datosAlbumes()))
	case RutaAlbum:
		o = a.pantallaAlbum()
	case RutaPapelera:
		o = a.pantallaPapelera()
	case RutaRepetidas:
		d := a.datosRepetidas()
		o = PantallaRepetidas(a.vistaDe(a.rep.estadoCarga, a.rep.grupos == nil, len(d.Grupos) == 0), d)
	case RutaParecidas, RutaCerca:
		o = PantallaEncontradas(a.vistaDe(a.enc.estadoCarga, a.enc.fotos == nil, len(a.enc.fotos) == 0), a.datosEncontradas())
	case RutaPublica:
		o = a.pantallaPublica()
	case RutaCompartidos:
		v := a.vistaDe(a.cmp.estadoCarga, a.cmp.lista == nil, len(a.cmp.lista) == 0)
		v.Teca = a.cmp.teca
		o = PantallaCompartidos(v, a.datosCompartidos())
	case RutaCompartido:
		o = a.pantallaCompartido()
	}
	a.ponerAnyadir()
	if a.capaAnyadir.Visible() {
		o = ui.ConReservaFlotante(o) // que el «+» no tape la última fila de fotos
	}
	a.ponerCarril()
	a.encima.Refresh()
	a.arm.Contenido.Refresh() // la cabecera nueva puede medir otra cosa
	ui.Reponer(a.scroll, o)
	a.pegar()
	if a.vis != nil {
		a.pintarVisor()
	}
	if a.ed != nil {
		a.pintarEditor()
		if x := a.ed.otras.eligiendo; x != nil {
			x.pintar()
		}
	}
	if a.eligiendo != nil {
		a.eligiendo.pintar()
	}
}

// carrilPuesto es con qué se armó el carril: cada página que llega repinta, y rehacerlo
// con el cajón abierto le quitaría el foco a quien lo recorre.
type carrilPuesto struct {
	activa   Seccion
	variante tema.Variante
	visible  bool
}

// seccionActiva es la del carril en la que cae la página; un álbum es de «Álbumes».
func (a *App) seccionActiva() Seccion {
	switch a.ruta {
	case RutaFotos, RutaFavoritas, RutaAlbumes, RutaCompartidos, RutaRepetidas, RutaPapelera:
		return Seccion(a.ruta)
	case RutaAlbum:
		return SecAlbumes
	case RutaCompartido:
		return SecCompartidos
	case RutaParecidas, RutaCerca, RutaPublica:
	}
	return SecFotos
}

// ponerCarril enseña el carril con la sección de ahora. El álbum de un enlace no lo lleva:
// se ve sin sesión.
func (a *App) ponerCarril() {
	c := carrilPuesto{activa: a.seccionActiva(), variante: a.v.Variante, visible: a.ruta != RutaPublica}
	if c == a.carril {
		return
	}
	a.carril = c
	a.arm.Menu, a.arm.Titulo = nil, ""
	if c.visible {
		a.arm.Menu, a.arm.Titulo = Lateral(a.v, c.activa, a.irSeccion), tituloDeSeccion(a.v, c.activa)
	}
	a.arm.Refresh()
}

// hojaLayout pone la cabecera de la vista arriba y, debajo, el desplazamiento y lo que se
// le pega.
type hojaLayout struct{ cabecera cabeceraEncima }

func (l *hojaLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (l *hojaLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	encima, h := objs[2], float32(0)
	if c, es := encima.(*fyne.Container); es && len(c.Objects) > 0 {
		h = l.cabecera.alto(c.Objects[0], t.Width)
	}
	encima.Move(fyne.NewPos(0, 0))
	encima.Resize(fyne.NewSize(t.Width, h))
	for _, o := range objs[:2] {
		o.Move(fyne.NewPos(0, h))
		o.Resize(fyne.NewSize(t.Width, max(t.Height-h, 0)))
	}
}

// ponerAnyadir enseña el «+» flotante donde la web lo pinta, con lo que añade en cada
// página: fotos en la galería, un álbum en «Álbumes» y fotos al álbum en el suyo.
// Mientras se seleccionan fotos se esconde para no tapar la esquina inferior derecha.
func (a *App) ponerAnyadir() {
	if a.marcas().seleccion != nil {
		a.capaAnyadir.Hide()
		return
	}
	clave, al, inerte := "", a.elegirFicheros, a.sub != nil || a.reanudandoImportaciones
	switch a.ruta {
	case RutaFotos, RutaFavoritas:
		if a.vistaDe(a.g.estadoCarga, false, false).Estado != SinSesion {
			clave = "gallery.add"
		}
	case RutaAlbumes:
		if a.vistaDe(a.alb.estadoCarga, false, false).Estado != SinSesion {
			clave, al, inerte = "albums.new", a.nuevoAlbum, a.alb.creando
		}
	case RutaAlbum:
		if a.uno.fotos != nil {
			clave, al, inerte = "album.addPhotos", a.anyadirDesdeElAlbum, false
		}
	case RutaCompartidos, RutaRepetidas, RutaPapelera, RutaParecidas, RutaCerca, RutaPublica, RutaCompartido:
	}
	if clave == "" {
		a.capaAnyadir.Hide()
		return
	}
	a.capaAnyadir.Show()
	if rotulo := a.v.Traduce(clave); a.anyadir.Nombre != rotulo || a.anyadir.Inerte != inerte {
		a.anyadir.Nombre, a.anyadir.Inerte = rotulo, inerte
		a.anyadir.Refresh()
	}
	a.anyadir.AlPulsar = al
}

// vistaDe decide en cuál de los seis estados está una pantalla.
func (a *App) vistaDe(e estadoCarga, sinDatos, vacia bool) Vista {
	v := a.v
	v.AlEntrar = a.AlEntrar
	v.Desplaza = a.scroll
	v.AlReintentar = a.reintentar
	v.AlCabecera = func(c *ui.CabeceraApp) { a.encima.Objects = []fyne.CanvasObject{c} }
	switch {
	case e.fallo != nil && sinDatos:
		v.Estado = estadoDeFallo(e.fallo)
	case e.cargando && sinDatos:
		v.Estado = Cargando
	case vacia:
		v.Estado = Vacia
	}
	return v
}

// reintentar vuelve a pedir lo que la pantalla de ahora no llegó a cargar. Las que
// llevan parámetro se reabren con el suyo; la galería pide la misma página otra vez
// sin perder la búsqueda escrita (`Ir` la borraría).
func (a *App) reintentar() {
	switch a.ruta {
	case RutaFotos, RutaFavoritas:
		a.g.fallo, a.g.error = nil, ""
		a.cargarMas()
	case RutaAlbum:
		a.AbrirAlbum(a.uno.id)
	case RutaParecidas:
		a.AbrirParecidas(a.enc.ids)
	case RutaCerca:
		if len(a.enc.ids) > 0 {
			a.AbrirCerca(a.enc.ids[0])
		}
	default:
		a.Ir(a.ruta)
	}
}

// estadoDeFallo traduce un error del servicio a uno de los estados de la pantalla.
func estadoDeFallo(err error) Estado {
	var e *api.Error
	switch {
	// Un 401 es la sesión, no el permiso: el cliente ya ha renovado y reintentado, así
	// que el servicio no acepta a esta persona y lo que toca es volver a entrar. Antes
	// salía «No tienes acceso» (el 403) y la persona buscaba un permiso que tenía.
	case errors.Is(err, autorizacion.ErrLoginRequired), errors.As(err, &e) && e.Status == 401:
		return SinSesion
	case errors.As(err, &e) && e.Status == 403:
		return SinPermiso
	case errors.As(err, &e):
		return Error
	}
	return SinConexion
}

// textoDeFallo es el `role="alert"` de un fallo que NO vacía la pantalla (una favorita
// que no se guardó, una foto que no se fue a la papelera).
func (a *App) textoDeFallo(err error) string {
	// 507: lo que se añade a un álbum de otra persona se copia a su Drive, y no cabe.
	if e := (*api.Error)(nil); errors.As(err, &e) && e.Status == http.StatusInsufficientStorage {
		return a.v.Traduce("sharedAlbum.quotaFull")
	}
	switch estadoDeFallo(err) {
	case SinConexion:
		return a.v.Traduce("offline.description")
	case SinPermiso:
		return a.v.Traduce("forbidden.description")
	default:
		return a.v.Traduce("error.connection")
	}
}

// ---- La galería ----

func (a *App) soloFavoritas() bool { return a.ruta == RutaFavoritas }

func (a *App) pantallaGaleria() fyne.CanvasObject {
	v, d := a.datosGaleria()
	a.recoger(&d)
	return a.conPegado(PantallaGaleria(v, d))
}

// datosGaleria es lo que la galería enseña, sin montarla todavía.
func (a *App) datosGaleria() (Vista, Galeria) {
	g := a.g
	// La línea que se ve: la del servidor con las cifradas por fecha (ADR 0086).
	linea := a.lineaMezclada()
	esperando := g.cargando || g.pendiente
	v := a.vistaDe(g.estadoCarga, len(linea) == 0, !esperando && len(linea) == 0 && g.fallo == nil && g.texto == "")
	aviso := g.aviso
	if aviso == "" {
		aviso = a.avisoCopia()
	}
	if a.reanudandoImportaciones && a.sub == nil {
		aviso = a.v.Traduce("ui.loading")
	}
	consulta, ampliar := sinResultados(g.texto, esperando, len(linea), g.fallo != nil, len(g.tambien))
	d := Galeria{
		Grupos:      Agrupar(linea, a.comoSeVe().Agrupar, a.v.T),
		Buscador:    a.buscador,
		Busqueda:    g.texto,
		Desde:       g.desde,
		AlRecientes: func() { a.saltarA("") },
		Ver:         a.comoSeVe(),
		AlVer: func(cambio func(*ComoSeVe)) {
			a.guardarComoSeVe(cambio)
			a.pintar()
		},
		SoloFavoritas: a.soloFavoritas(),
		EnSeleccion:   g.seleccion != nil,
		Seleccion:     g.seleccion,
		Aviso:         aviso,
		Subida:        a.progresoSubida(),
		Arrastrando:   a.arrastrando,
		Error:         g.error,
		Cargando:      g.cargando,
		Subiendo:      a.sub != nil || a.reanudandoImportaciones,
		// Solo cuando la búsqueda literal no encuentra NADA: ampliar siempre gastaría una
		// llamada por búsqueda sin mejorar las que ya funcionan.
		Ampliar:          ampliar,
		SinResultados:    consulta,
		AlBorrarBusqueda: a.borrarBusqueda,
		Ampliando:        g.ampliando,
		AlAmpliar:        a.ampliarBusqueda,
		AlAbrir:          a.abrirDeLinea,
		AlAlternar:       a.alternar,
		AlMantener:       a.empezarSeleccion,
		AlFavorita:       a.favoritaDeLinea,
		AlIr:             a.irSeccion,
		AlAnyadir:        a.elegirFicheros,
		Copiando:         a.cop.progreso != nil && a.cop.progreso.Total > 0,
		AlComoEstas:      a.parecidasALosResultados,
		AlSeleccionar:    a.entrarEnSeleccion,
		AlSalir:          a.salirDeSeleccion,
		AlAlternarMes:    a.alternarMes,
		Afuera:           func() fyne.Scrollable { return a.scroll },
	}
	if haySaltos(a.anyos) {
		d.AlSaltar = a.abrirSaltos
	}
	if !ui.EsTactil() {
		d.AlAtajos = a.verAtajos
	}
	a.contarGrupos(d.Grupos)
	d.Lote = a.loteDeGaleria(linea)
	if a.HayCopia() {
		d.AlCopia = a.abrirCopia
	}
	d.Exportar = a.ExportarFototeca
	d.Importar = a.ImportarFototeca
	// Solo en la de todas y sin búsqueda: un recuerdo entre los resultados de «playa»
	// no es un recuerdo, es ruido.
	d.Cifradas = a.seccionCifradas()
	if !a.soloFavoritas() && g.texto == "" && len(a.rec.lista) > 0 && v.Estado == Exito {
		d.Recuerdos = SeccionRecuerdos(a.v, a.rec.lista, time.Now(), accionesRecuerdos{
			AlAbrir: a.abrirRecuerdo, AlPase: a.pasarRecuerdo, AlGuardar: a.guardarRecuerdo, AlOcultar: a.ocultarRecuerdos,
		})
	}
	return v, d
}

// contarGrupos quita el número a los grupos que solo se ven en parte: el último, mientras
// queden páginas, y el primero si se ha saltado a un día de en medio.
func (a *App) contarGrupos(grupos []GrupoMes) {
	for i := range grupos {
		grupos[i].Cuantas = len(grupos[i].Fotos)
	}
	if n := len(grupos); n > 0 && !a.g.fin {
		grupos[n-1].Cuantas = 0
	}
	dia, err := time.Parse(time.DateOnly, a.g.desde)
	if err != nil || len(grupos) == 0 || a.g.texto != "" {
		return
	}
	corte, primera := corteDeGrupo(a.comoSeVe().Agrupar), grupos[0].Fotos[0].TakenAt
	if dia.Format(corte) == primera.Format(corte) && dia.AddDate(0, 0, 1).Format(corte) == dia.Format(corte) {
		grupos[0].Cuantas = 0
	}
}

// cargarMas pide la página siguiente de la línea de tiempo.
func (a *App) cargarMas() {
	a.g.pendiente = false
	if a.cli == nil || a.g.fin || a.g.cargando {
		return
	}
	a.g.cargando = true
	a.pintar()
	gen, cursor, texto, solo, tambien, desde := a.gen, a.g.cursor, a.g.texto, a.soloFavoritas(), a.g.tambien, a.g.desde
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		var (
			fotos     []api.Photo
			siguiente string
			err       error
		)
		// Sin cursor y con una fecha elegida, la primera página empieza en ella.
		if cursor == "" && desde != "" && texto == "" {
			fotos, siguiente, err = a.cli.TimelineDesde(c, desde, PaginaLinea, solo)
		} else {
			fotos, siguiente, err = a.cli.Timeline(c, cursor, PaginaLinea, solo, texto, tambien...)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			a.g.cargando = false
			if err != nil {
				a.g.fallo, a.g.error = err, a.textoDeFallo(err)
				a.pintar()
				return
			}
			a.g.fallo, a.g.error = nil, ""
			a.g.fotos = append(a.g.fotos, fotos...)
			a.g.cursor, a.g.fin = siguiente, siguiente == ""
			if a.g.siguienteAlLlegar && a.vis != nil {
				a.g.siguienteAlLlegar = false
				// La lista del visor es la mezclada: la siguiente puede ser una cifrada que
				// entra ahora que la línea del servidor ha llegado a su fecha.
				a.vis.i = min(a.vis.i+1, len(a.vis.lista())-1)
				a.vis.nuevaFoto()
			}
			a.pintar()
			a.seguirBuscando()
			a.quizaMas()
		})
	})
}

// quizaMas pide otra página si el final ya está a menos de una pantalla: es lo que hace
// el IntersectionObserver del centinela, también cuando la primera página no llena la
// ventana y no hay nada que desplazar.
func (a *App) quizaMas() {
	if a.ruta != RutaFotos && a.ruta != RutaFavoritas || a.g.fin || a.g.cargando || a.g.fallo != nil {
		return
	}
	if a.scroll.Content == nil || a.scroll.Size().Height <= 0 {
		return
	}
	falta := a.scroll.Content.MinSize().Height - (a.scroll.Offset.Y + a.scroll.Size().Height)
	if a.capaAnyadir.Visible() {
		// Lo que falta es hasta la última foto, no hasta el final del hueco del «+».
		falta -= ui.ReservaFlotante
	}
	if falta < AntesDelFinal {
		a.cargarMas()
	}
}

// sinResultados es cuándo la galería dice «Ninguna foto coincide con…» y si ofrece
// ampliar (`sinResultados.ts`): una búsqueda hecha, ya cargada, sin fotos y sin fallo.
// Con los términos ya ampliados, ampliar no se vuelve a ofrecer. "" es que no toca.
func sinResultados(texto string, cargando bool, fotos int, fallo bool, tambien int) (consulta string, ampliar bool) {
	consulta = strings.TrimSpace(texto)
	if consulta == "" || cargando || fotos > 0 || fallo {
		return "", false
	}
	return consulta, tambien == 0
}

// borrarBusqueda es «Borrar búsqueda» del vacío de una búsqueda: vacía el buscador —que
// vuelve a pedir la galería entera— y le devuelve el foco, que es donde se va a escribir.
func (a *App) borrarBusqueda() {
	a.buscador.PonerTexto("")
	if a.w != nil {
		a.w.Canvas().Focus(a.buscador)
	}
}

// saltarA es pulsar un año o un mes de la barra, o elegir un día ("" es «Recientes»): la
// línea empieza de nuevo, vacía y sin cursor, arriba del todo, y su primera página la
// sitúa `desde=`. En un mes sin fotos, empieza en la anterior más cercana.
func (a *App) saltarA(desde string) {
	if desde == a.g.desde && len(a.g.fotos) > 0 {
		return
	}
	a.cancelarFotos()
	a.gen++
	a.g = estadoGaleria{desde: desde}
	a.scroll.Offset = fyne.NewPos(0, 0)
	a.pintar()
	a.cargarMas()
}

// pedirAnyos pide los años de la barra. Sin bloquear la galería: si falla, se queda la
// que hubiera (o ninguna).
//
// La respuesta vale mientras se siga en la MISMA vista (todas o favoritas), y no se ata
// a `gen` como la línea: buscar o saltar de año suben `gen`, y escribir en el buscador
// antes de que llegasen los años los tiraba, con lo que al borrar la búsqueda la galería
// se quedaba sin barra hasta salir y volver.
func (a *App) pedirAnyos() {
	if a.cli == nil {
		return
	}
	ruta, solo := a.ruta, a.soloFavoritas()
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		anyos, err := a.cli.TimelineYears(c, solo)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if err != nil || a.ruta != ruta {
				return
			}
			a.anyos = anyos
			a.pintar()
		})
	})
}

// buscar es el `onInput` del buscador: se empieza otra línea, vacía y sin cursor, y se
// pide al cabo de un cuarto de segundo sin teclear.
func (a *App) buscar(texto string) {
	if texto == a.g.texto {
		return
	}
	a.cancelarFotos()
	a.gen++
	gen := a.gen
	a.g = estadoGaleria{texto: texto, pendiente: a.espera > 0}
	a.pintar()
	if a.temporizado != nil {
		a.temporizado.Stop()
	}
	if a.espera <= 0 {
		a.cargarMas()
		return
	}
	a.temporizado = time.AfterFunc(a.espera, func() { a.hilo(gen, a.cargarMas) })
}

// cambiarFavorita marca o desmarca AL VOLVER la llamada, no antes: en «Favoritas»
// desmarcar saca la foto de la lista, y hacerlo optimista la haría desaparecer para
// reaparecer si la llamada falla.
func (a *App) cambiarFavorita(f api.Photo, valor bool) {
	if a.cli == nil {
		return
	}
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		err := a.cli.SetFavorite(c, f.ID, valor)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.hilo(gen, func() {
			if err != nil {
				a.falloAqui(err)
				a.pintar()
				return
			}
			a.ponerFavoritas([]string{f.ID}, valor)
			a.pintar()
		})
	})
}

// ponerFavoritas cambia el corazón de esas fotos en todas las listas donde estén. En
// «Favoritas», quitarlo las saca de la línea.
func (a *App) ponerFavoritas(ids []string, valor bool) {
	a.cambiarLista(func() {
		a.g.fotos = conFavoritas(a.g.fotos, ids, valor, a.soloFavoritas())
		for _, l := range append(a.listasDeRecuerdos(), a.uno.fotos, a.enc.fotos, a.vistaSuelta()) {
			for i := range l {
				if slices.Contains(ids, l[i].ID) {
					l[i].Favorite = valor
				}
			}
		}
	})
}

// quitarFoto devuelve la lista sin esa foto.
func quitarFoto(l []api.Photo, id string) []api.Photo {
	out := l[:0:0]
	for _, f := range l {
		if f.ID != id {
			out = append(out, f)
		}
	}
	return out
}

// posicion es dónde está una foto en una lista, o -1.
func posicion(l []api.Photo, id string) int {
	for i, f := range l {
		if f.ID == id {
			return i
		}
	}
	return -1
}

// ---- El teclado ----

// teclaSuelta recibe lo que se pulsa sin nada enfocado: con el visor abierto son sus
// atajos, y en la galería Escape sale de la selección (la tabla de atajos.go).
func (a *App) teclaSuelta(e *fyne.KeyEvent) {
	if a.ed != nil {
		a.teclaEditor(e)
		return
	}
	if a.vis != nil {
		a.teclaVisor(e)
		return
	}
	if a.pub.capa != nil {
		// Las flechas pasan de foto, como en `VisorCompartido` de la web.
		if paso, es := map[fyne.KeyName]int{fyne.KeyLeft: -1, fyne.KeyRight: 1}[e.Name]; es {
			if f := a.vecinaCompartida(paso); f != nil {
				f()
			}
			return
		}
		// E Inicio y Fin, a la primera y la última, como en el de la galería.
		if !a.saltoCompartido(e.Name) && e.Name == fyne.KeyEscape {
			a.cerrarPublicaYVolver()
		}
		return
	}
	if hayCapa(a.w) {
		return
	}
	accion := accionDe(atajosGaleria, string(e.Name))
	if accion == atajoPapelera && a.hayMarcadas() {
		a.quitarLoMarcado()
		return
	}
	switch {
	case accion != atajoSalirDeSeleccion:
	case a.marcas().seleccion != nil:
		a.salirDeSeleccion()
	case a.ruta == RutaAlbumes && a.cif.album != "":
		a.elegirAlbumCifrado(a.cif.album) // cierra el abierto y vuelve a su tarjeta
	}
}

// runaSuelta: «/» enfoca el buscador de la página, «u» añade fotos (el atajo que pulsa el menú de la app de escritorio), «?»
// abre la hoja de atajos y, con el visor abierto, Espacio, «i» y «z». Solo llega sin nada
// enfocado, que es la mitad de `esAtajoDeApp`: escribir en un campo nunca dispara un
// atajo.
func (a *App) runaSuelta(r rune) {
	if a.ed != nil {
		a.runaEditor(r)
		return
	}
	if a.vis != nil {
		a.runaVisor(r)
		return
	}
	if hayCapa(a.w) {
		return
	}
	accion := accionDe(atajosGaleria, teclaDeRuna(r))
	if accion == atajoBuscar {
		// El buscador de la página, con lo escrito seleccionado para reemplazarlo.
		if e := a.buscadorDeLaPantalla(); e != nil && a.w != nil {
			a.enfocar(e)
			a.revelarFoco()
			e.TypedShortcut(&fyne.ShortcutSelectAll{})
		}
		return
	}
	if accion == atajoFavorita && a.hayMarcadas() {
		a.favoritasDeLaSeleccion()
		return
	}
	if !a.enLineaDeTiempo() {
		return
	}
	switch accion {
	case atajoSubir:
		a.elegirFicheros()
	case atajoAyuda:
		a.verAtajos()
	default:
	}
}

// enLineaDeTiempo dice si se está en la línea de tiempo o en Favoritas: donde valen los
// atajos de la galería.
func (a *App) enLineaDeTiempo() bool { return a.ruta == RutaFotos || a.ruta == RutaFavoritas }

// hayCapa dice si hay un diálogo o un menú puesto: con una capa abierta, el teclado es
// de la capa (la otra mitad de `esAtajoDeApp`).
func hayCapa(w fyne.Window) bool {
	return w != nil && w.Canvas().Overlays().Top() != nil
}

// ---- La ventana ----

// claseVentana es en qué tramo de `sm:`/`md:`/`xl:` cae un ancho: lo único de la ventana
// que cambia cómo se construye una pantalla. Lo demás lo recolocan los layouts solos.
func claseVentana(ancho float32) int {
	switch {
	case ancho >= ui.CorteXL:
		return 3
	case ancho >= ui.CorteMD:
		return 2
	case ancho >= ui.CorteSM:
		return 1
	}
	return 0
}

// raizLayout ocupa la ventana con el desplazamiento y avisa a la app cuando el ancho
// cruza un corte, que es cuando hay que reconstruir (las teselas crecen de 9 a 11 y a
// 13rem, los rótulos de los botones aparecen).
type raizLayout struct{ a *App }

func (r *raizLayout) MinSize(objs []fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }

func (r *raizLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
	a := r.a
	if t.Width <= 0 || t.Width == a.v.Ventana {
		return
	}
	a.v.Ventana = t.Width
	// Fuera del Layout: rehacer la pantalla aquí dentro cambiaría los hijos del
	// contenedor que se está colocando.
	if c := claseVentana(t.Width); c != a.corte {
		a.corte = c
		go fyne.Do(a.pintar)
		return
	}
	// Sin cruzar un corte basta con que el desplazamiento vuelva a preguntar el alto:
	// al ancho nuevo caben otras columnas y la galería mide otra cosa.
	go fyne.Do(func() {
		a.scroll.Refresh()
		a.quizaMas()
		// El buscador de la cabecera llena el ancho del teléfono.
		if a.v.Ventana < ui.CorteMD {
			a.pintar()
		}
		// Las capas fijan el ancho al que medir sus párrafos y mandos. También se
		// actualizan entre dos anchos del mismo corte (320 ↔ 568, por ejemplo).
		if a.vis != nil {
			a.pintarVisor()
		}
		if a.ed != nil {
			a.pintarEditor()
		}
	})
}
