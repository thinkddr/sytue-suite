// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"runtime"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// La barra transversal de la suite: la marca de la app a la izquierda, el buscador
// centrado y los avisos y el menú de cuenta a la derecha, en las trece aplicaciones.
//
// # Qué es y qué no
//
// Es la `TopBar` de la web (`packages/ui/src/components/TopBar.tsx` con lo que monta
// `SytueShell.tsx`) SIN el selector de aplicaciones. No lo lleva porque en nativo cada
// producto es su propia aplicación y de una a otra se va por el sistema, no dentro de
// una ventana (`docs/CONVENTIONS.md` §13.6, excepción 1). Hasta el 2026-09-22 esa
// sección decía que la barra no se portaba; lo corrigió el dueño y esto es la
// corrección.
//
// Lo que SÍ queda del selector es su cara: la marca de la app y su nombre, en el hueco
// `brand` de la web. Allí es el disparador del selector con la marca de la
// organización; aquí es la marca del PRODUCTO —la de la tesela del selector de
// aplicaciones, `ProductIcon`—, sin galón porque no hay nada que desplegar (dueño,
// 2026-09-23: «a las apps de Fyne les falta su logotipo de cada app»).
//
// # Por qué es MÁS FINA, y de cuánto a cuánto
//
// Medido en producción el 2026-09-22 (`test/e2e/auditar-topbar.mjs`, Sytue Mail a
// 1440×900): la barra de la web mide **56** y todos sus controles **31,5**, repartidos
// con **12,3 arriba y 12,3 abajo** —los 12,25 de `py-3.5`, que es lo que hay que dejar
// para que respire una barra que lleva el logotipo de la suite (una imagen de 28 en un
// botón de 31,5) y el nombre del producto—.
//
// Sin el selector, la marca va suelta y no dentro de un botón: sus 28 caben en la fila
// de 31,5 de los controles, y el aire que les corresponde es `py-2`. O sea
// **45,5 = 31,5 + 2×7**, que son
// **10,5 px menos, un 18,75 %**. Y 45,5 cae en medio píxel, así que a ×2 —cualquier
// Retina y cualquier teléfono— son 91 filas de dispositivo CLAVADAS (`tema/medidas.go`).
//
// Con el DEDO no se adelgaza, y no es una excepción sino la misma regla: la web le
// pone a estos botones un suelo de 44 px (`pointer-coarse:min-h-[max(44px,2.75rem)]`)
// porque un blanco de 31,5 no se acierta con el pulgar, y 44 + 2×7 son 58. En un
// teléfono la barra mide eso.
const (
	// LadoControlPuntero es el `h-9 w-9` de los botones de la barra.
	LadoControlPuntero = 9 * 0.25 * tema.Rem
	// SueloTactilBarra es el `pointer-coarse:min-h-[max(44px,2.75rem)]`.
	SueloTactilBarra float32 = 44
	// RellenoBarraY es el `py-2` de escritorio (52 px); en táctil `RellenoBarraYTactil`
	// (6 px) deja los controles de 44 dentro de los 56 px canónicos de `TopBar.tsx`.
	RellenoBarraY       = 2 * 0.25 * tema.Rem
	RellenoBarraYTactil = 1.5 * 0.25 * tema.Rem
	// CanalonBarra es el `px-4` y CanalonBarraLG el `lg:px-6`, que entra a partir de
	// CorteCanalonBarra. El canalón crece con la ventana por la misma razón que en la
	// web: a 14 px del cristal en un monitor de 1440 el cromo se lee como pinchado
	// contra el borde.
	CanalonBarra               = 4 * 0.25 * tema.Rem
	CanalonBarraLG             = 6 * 0.25 * tema.Rem
	CorteCanalonBarra          = 1024                  // el `lg:` de la hoja, que mide la VENTANA y en px
	HuecoAccionesBarra         = 1 * 0.25 * tema.Rem   // `gap-1` entre las acciones
	HuecoBarra                 = 3 * 0.25 * tema.Rem   // `gap-3` entre las zonas
	HuecoBarraMovil            = 2 * 0.25 * tema.Rem   // `max-md:gap-2` en <768 px (TopBar.tsx)
	MargenDivisorBarra         = 1 * 0.25 * tema.Rem   // el `mx-1` del filete vertical
	AltoDivisorBarra           = 6 * 0.25 * tema.Rem   // su `h-6`
	MargenCuentaBarra          = 0.5 * 0.25 * tema.Rem // el `ml-0.5` del avatar
	AnchoBuscadorBarra         = 30 * tema.Rem         // el `max-w-[30rem]`: 480 con el rem de 16
	TamGlifoBarra      float32 = 20                    // `<Icon size={20}>`
	// El punto de aviso: `h-2 w-2` en `top-2 right-2` con `ring-2` del fondo de la
	// barra, que es lo que lo despega del glifo de la campana.
	LadoPuntoAviso           = 2 * 0.25 * tema.Rem
	MargenPuntoAviso         = 2 * 0.25 * tema.Rem
	AnilloPuntoAviso float32 = 2
	// AroCarril es el aro de lo que va directo sobre la barra DE COLOR —el punto de aviso y
	// el avatar de la cuenta—: `.sytue-aro-carril` de appearance.css,
	// `box-shadow: 0 0 0 1.5px var(--sytue-sidebar-fg)`. La barra puede ser del mismo tono
	// que el punto o que el disco de la persona (con el color de Mail, rojo sobre rojo).
	AroCarril float32 = 1.5
)

// fondoBarra es el token que pinta la barra: `topbar-bg`, el `bg-topbar` de la web.
//
// Con la forma Carril el color de marca vive en el menú lateral y la barra es clara
// (dueño, 2026-10-04: las nativas van igual que la web). Hasta entonces la barra llevaba
// el color del menú —regla del 2026-09-23, de cuando los dos eran el mismo cromo en L—,
// y con el carril de color eso daba una barra de color con su contenido oscuro encima.
// Lo usa también el anillo del punto de aviso, porque tiene que ser el fondo que hay
// detrás: con otro, el anillo se ve como un aro.
const fondoBarra = "topbar-bg"

// fondoEsquina es el token de la ESQUINA DE MARCA: la zona de la marca pintada del color
// del carril (`rail` en TopBar.tsx, que le pone `bg-sidebar`). Encima va el nombre del
// producto en `sidebar-fg`.
const fondoEsquina = "sidebar-bg"

// La esquina de marca, con las medidas de TopBar.tsx: `ps-4 pe-3` —el `px-4` del menú
// lateral a la izquierda, para que la marca caiga en la vertical del botón de su
// cabecera— y, desde `md:`, el ancho del menú (`md:w-[var(--spacing-sidebar)]`).
const (
	RellenoEsquinaDer         = 3 * 0.25 * tema.Rem
	CorteEsquinaMarca float32 = 768
)

// AnchoEsquinaMarca es lo que RESERVA la esquina de marca en una ventana de ese ancho,
// con una marca que ocupa `marca`: el carril entero desde 768 y, por debajo, lo que pida
// la marca con su relleno. Lo que PINTA puede ser menos: ver `esquinaCenida`.
func AnchoEsquinaMarca(ventana, marca float32) float32 {
	if ventana >= CorteEsquinaMarca {
		return tema.AnchoLateral
	}
	return esquinaCenida(marca)
}

// esquinaCenida es la esquina de marca ceñida a su contenido, la marca con su `ps-4
// pe-3`: la de <768 y, en Carril, la que PINTA una app sin menú lateral
// (`.sytue-esquina-marca { width: fit-content }` en appearance.css). Pintar ahí el ancho
// de un menú que no existe dejaba un bloque de color suelto.
func esquinaCenida(marca float32) float32 {
	return canalonMenu - RellenoMarcaIzq + marca + RellenoEsquinaDer
}

// comun es el catálogo común en el idioma de la app, para los textos PROPIOS de las
// piezas de `ui` que en la web salen de ese catálogo: el aspa de un aviso
// (`ui.dismissNotification`), la de un diálogo (`ui.close`), la presencia de un avatar,
// la casilla de una fila, la tabla vacía. Lo deja la barra, que cada app monta al
// arrancar y que es la pieza que ya sabe el idioma. Estaban escritos a mano en
// castellano y así salían en los veintiséis idiomas.
var comun atomic.Pointer[i18n.Translator]

// comunPorDefecto es el respaldo sin barra —los guardianes—: el inglés de la suite.
var comunPorDefecto = sync.OnceValue(func() *i18n.Translator {
	t, _ := i18n.New(i18n.Default, i18n.Common())
	return t
})

// textoComun es la clave del catálogo común en el idioma de la app.
func textoComun(clave string) string {
	t := comun.Load()
	if t == nil {
		t = comunPorDefecto()
	}
	return t.T(clave, nil)
}

// LadoControlBarra es el lado de los botones de la barra: 31,5 con puntero y el suelo
// táctil de 44 en un teléfono.
func LadoControlBarra() float32 {
	if EsTactil() {
		return SueloTactilBarra
	}
	return LadoControlPuntero
}

// AltoBarraSuite es lo que mide la barra: 52 px con puntero y 56 px en táctil (igual que
// `--spacing-topbar: 56px` en la web).
func AltoBarraSuite() float32 {
	if EsTactil() {
		return LadoControlBarra() + 2*RellenoBarraYTactil
	}
	return LadoControlBarra() + 2*RellenoBarraY
}

// EsTactil es el `pointer: coarse` de la hoja. Fyne no tiene consultas de medio, pero
// sí sabe si corre en un teléfono, que es donde la suite se maneja con el dedo.
//
// Por el sistema y no por `EsTactil()`, que dice lo mismo pero
// necesita la app: hay medidas que se calculan en el `init` de un paquete, antes de
// `app.New`, y ahí `CurrentDevice` es un puntero nulo (tumbaba Sytue Mail al arrancar).
// Es la ÚNICA pregunta de «¿teléfono?» de la suite: las trece apps la importan en vez
// de llamar a `fyne.CurrentDevice()`, que revienta sin app (lo vigila
// `TestNadiePreguntaAlDispositivo`).
func EsTactil() bool {
	if tactilDePrueba != nil {
		return *tactilDePrueba
	}
	return runtime.GOOS == "android" || runtime.GOOS == "ios"
}

// tactilDePrueba hace de teléfono en un guardián: el driver de pruebas es de escritorio.
var tactilDePrueba *bool

// TactilDePrueba hace de teléfono (o de escritorio) en los guardianes de OTROS paquetes,
// que no llegan a tactilDePrueba; devuelve con qué volver a como estaba. Solo pruebas: en
// una app, quien decide es el sistema.
func TactilDePrueba(si bool) (restaurar func()) {
	antes := tactilDePrueba
	tactilDePrueba = &si
	return func() { tactilDePrueba = antes }
}

// ElegirCatalogoComun deja `t` como catálogo común sin montar la barra, que es quien lo
// elige en las apps. Para lo que enseña piezas de `ui` sin ser una app —el muestrario y
// sus pruebas—: sin él, sus textos se quedaban en el inglés de los guardianes. Devuelve
// con qué volver al de antes.
func ElegirCatalogoComun(t *i18n.Translator) (restaurar func()) {
	previo := comun.Load()
	comun.Store(t)
	return func() { comun.Store(previo) }
}

// BarraSuiteDePrueba monta el mismo cromo que la app sin una sesión de red real.
// Devuelve con qué parar sus recursos y restaurar el catálogo común y el producto
// de la prueba anterior. Solo pruebas, como TactilDePrueba.
func BarraSuiteDePrueba(t *i18n.Translator, p iconos.Producto) (*BarraSuite, func()) {
	previo, producto := comun.Load(), tema.AppElegida()
	b := NuevaBarraSuite(t, nil, p)
	return b, func() {
		b.Parar()
		comun.Store(previo)
		tema.ElegirApp(producto)
	}
}

// CanalonDeBarra es el relleno lateral para esa anchura de ventana (`px-4 lg:px-6`).
func CanalonDeBarra(ancho float32) float32 {
	if ancho >= CorteCanalonBarra {
		return CanalonBarraLG
	}
	return CanalonBarra
}

// BarraSuite es la barra transversal.
type BarraSuite struct {
	widget.BaseWidget

	marca    *marcaBarra
	buscador *buscadorBarra
	avisos   *avisosBarra
	cuenta   *cuentaBarra

	t *i18n.Translator
	s *suiteSesion
	// sinSesionPropia: la app pinta ella misma lo que ve quien no ha entrado (ver
	// ConSinSesionPropia) y Montar no pone la página «Iniciar sesión».
	sinSesionPropia bool
	// hojaASangre: en la forma Marco la hoja de esta app va sin separación del borde y
	// conserva sus cuatro esquinas redondeadas (ver ConHojaASangre).
	hojaASangre bool
	// cabeceraMovilLimpia sustituye en el teléfono (<768) la barra completa de la suite
	// por la cabecera móvil limpia (estilos modernized): con armazón superpone el selector
	// circular de apps (si el conjunto lo tiene) y el avatar de cuenta a la derecha de
	// BarraMovil; sin armazón pinta la cabecera completa de 56 px con el título del
	// producto y los mismos botones circulares. En >=768 no cambia nada.
	cabeceraMovilLimpia bool
	enCabeceraLimpia    bool
	cabeceraConApp      bool
	// montado es lo que devolvió Montar: la barra le avisa cuando cambia la apariencia,
	// que es cuando hay que volver a colocar el marco y la hoja.
	montado *fyne.Container
	// recolocando: hay un recolocarMontaje pendiente en el hilo de la interfaz.
	recolocando bool
	// pintada es la apariencia con la que se colocó el montaje por última vez.
	pintada aparienciaVista
	// LA BARRA ÚNICA DEL TELÉFONO (TopBar.tsx con `movil`). Por debajo de 768 la barra
	// tiene dos caras: la de la app —[☰] título [acciones] [entrada]— y, al tocar la
	// entrada (el avatar de la cuenta, en su sitio de siempre), la de la suite con un ✕
	// delante. `suiteAbierta` es la segunda; `barraApp`, que la barra móvil del armazón
	// va debajo y pone ella el ☰, el título y las acciones (la barra de la suite solo
	// pinta la entrada encima). Sin armazón con barra, el título es el del producto.
	suiteAbierta bool
	barraApp     bool
	cerrarSuite  *BotonIcono
	tituloApp    *canvas.Text
	// portalPistas es el portal de la pantalla para las pistas (ver `portalesPista`):
	// un contenedor sin layout y de lado cero, el ÚLTIMO de la barra, que es lo último
	// que pinta el montaje. Así la burbuja de un botón queda encima del contenido y de
	// la propia barra, y no la recorta ningún desplazador.
	portalPistas *fyne.Container
	// atajosDeApp son los grupos que la app enseña en la hoja de «?» (ConAtajosDeApp);
	// ayudaUna engancha «?» al lienzo una sola vez, en cuanto lo hay.
	atajosDeApp func() []GrupoDeAtajos
	ayudaUna    sync.Once
	// paleta es la de la suite (⌘K): la abre el atajo y las apps le ponen sus capas.
	paleta *PaletaDeLaSuite

	// LO DE UN CONJUNTO (apps/fyne/conjunto: Sytue One con sus secciones). Una app suelta
	// no toca nada de esto, y su barra es la de siempre.
	//
	// contenido es lo que va bajo la barra con sesión, o sin ella si la app no la pide: lo
	// que se le dio a Montar o, después, a PonerContenido. base es lo que se le dio a
	// Montar y envuelto lo que montó de verdad (con la franja del fallo anterior), para
	// que volver a la principal la vuelva a poner tal cual.
	contenido, base, envuelto fyne.CanvasObject
	// poner cambia lo que hay bajo la barra; sinSesion es la página «Iniciar sesión».
	// Los dos los pone Montar.
	poner     func(fyne.CanvasObject)
	sinSesion func() fyne.CanvasObject
	// alFrente es el lienzo de la sección al frente (PonerSeccionAlFrente).
	alFrente fyne.Canvas
	// lateral e inferior son la navegación entre secciones (ConNavegacion).
	lateral, inferior fyne.CanvasObject
	// alPulsarMarca hace de la marca un botón (AlPulsarMarca o AlPulsarMarcaEnBarra),
	// que es botonMarca. Con marcaEnBarra el selector compacto se muestra en TODOS los
	// anchos (sin nombre, con galón), sin carril ni pestañas aparte.
	alPulsarMarca func()
	rotuloMarca   string
	marcaEnBarra  bool
	botonMarca    *botonMarca
}

// aparienciaVista es lo que decide cómo se pinta el marco: el tema, el color y la forma.
type aparienciaVista struct {
	v     tema.Variante
	color string
	marco bool
}

func aparienciaDeAhora() aparienciaVista {
	return aparienciaVista{tema.De(fyne.CurrentApp().Settings().ThemeVariant()), tema.ColorElegido(), tema.EsMarco()}
}

var (
	_ fyne.Widget         = (*BarraSuite)(nil)
	_ fyne.DoubleTappable = (*BarraSuite)(nil)
	_ fyne.Accessible     = (*BarraSuite)(nil)
)

// NuevaBarraSuite construye la barra sobre lo transversal de esta app.
//
// `s` puede ser nil —en los guardianes lo es— y entonces la barra no pide nada: cada
// pieza enseña su estado de «sin sesión», que es parte del encargo y no un respaldo.
// Una barra que solo se ve bien con datos es una barra que no se ha probado, y hoy
// las trece arrancan sin nadie dentro.
//
// `p` es el producto de la app, que pone su marca y su nombre a la izquierda: el
// `currentApp` de la web (Docus es `iconos.Docs`, Calcus `iconos.Sheets`, Diapos
// `iconos.Slides`, CertiPDF `iconos.PDF` y el Hub, que es el portal, `iconos.One`).
func NuevaBarraSuite(t *i18n.Translator, s *suiteSesion, p iconos.Producto) *BarraSuite {
	// Los textos de la barra salen SOLO del catálogo común, en el idioma de la app: en
	// la web la monta `SytueShell` con su propio `I18nProvider`. Con el traductor de la
	// app ganaban las claves que la app redefine, y el buscador de la SUITE decía
	// «Buscar mensajes» en Rooms y «Título, descripción, lugar o invitado…» en Calendar.
	if c, err := i18n.New(t.Locale(), i18n.Common()); err == nil {
		t = c
		comun.Store(c)
	}
	// Cada app nativa es UN producto: es el `data-app` de la web, que con el color «el de
	// cada app» decide el carril y la acción. La barra es quien sabe cuál.
	tema.ElegirApp(p.Clave())
	b := &BarraSuite{t: t, s: s, cabeceraMovilLimpia: true}
	b.marca = nuevaMarcaBarra(p)
	b.buscador = nuevoBuscadorBarra(t, s)
	b.paleta = NuevaPaletaDeLaSuite(t)
	if b.buscador.hub != nil {
		b.paleta.BuscarEnHub = b.buscador.buscarParaPaleta
	}
	b.buscador.paleta = b.paleta
	// En el teléfono el buscador ocupa la fila mientras tiene el foco: la barra se vuelve a
	// colocar al ganarlo y al perderlo.
	b.buscador.alCambiarFoco = func() {
		if b.Size().Width > 0 && b.Size().Width < Estrecho {
			b.Refresh()
		}
	}
	b.avisos = nuevoAvisosBarra(t, s)
	b.cuenta = nuevaCuentaBarra(t, s)
	// La foto cambia EN VIVO: el aviso llega por el flujo de la campana y la cuenta
	// vuelve a pedir la ficha, que trae la versión nueva (o ninguna, si la quitó).
	b.avisos.alFoto = func() { go b.cuenta.pedirFicha() }
	b.cerrarSuite = NuevoBotonIcono(iconos.Cerrar, t.T("ui.suiteClose", nil), func() {})
	b.cerrarSuite.TamIcono = TamGlifoBarra
	b.cerrarSuite.Hide()
	b.tituloApp = Texto(p.NombreCorto(), tallaTituloModernized, SemiNegrita, color.NRGBA{})
	b.ExtendBaseWidget(b)
	return b
}

// Montar envuelve el contenido de la aplicación con la barra encima y arranca sus
// peticiones. Es lo que cada `main` pone en `SetContent`, en UNA línea.
//
// El contenido va PRIMERO en la lista y la barra después, aunque la barra se pinte
// arriba: en Fyne el orden de la lista es el orden de pintado, y los paneles que
// cuelgan de la barra —los resultados de la búsqueda— tienen que quedar POR ENCIMA del
// contenido. Con la barra primero, la bandeja de Mail se pintaba encima de ellos.
//
// Y se apunta a enseñar la página «no encontrada» (`sesion.AlNoEncontrar`): la pone EN
// LUGAR del contenido, con la barra encima, y su botón devuelve el contenido tal como
// estaba, que es el inicio de la app.
//
// En la forma Marco, además, pinta el marco y la HOJA de lo que no trae armazón —el Hub,
// los editores, la página «Iniciar sesión»—; con armazón, la hoja es suya (ver marco.go).
func (b *BarraSuite) Montar(contenido fyne.CanvasObject) fyne.CanvasObject {
	b.base = contenido
	// Los avisos, su SSE y la ficha, cuando haya interfaz: lanzada por iOS solo para el
	// widget, la app no los pide (sesion.Suite.CuandoHayaEscena).
	if b.s != nil {
		b.s.CuandoHayaEscena(b.Arrancar)
		// Si la vez anterior la app se cayó, lo dice encima del contenido, con el
		// informe para copiarlo (sesion/fallos.go, franjafallo.go).
		contenido = conFalloAnterior(b.t, fyne.CurrentApp().Metadata().Name, b.s.FalloAnterior(), b.s.OlvidarFallo, contenido)
	} else {
		b.Arrancar()
	}
	b.envuelto, b.contenido = contenido, contenido
	m := &montaje{
		marco: nuevoMarco(), aSangre: b.hojaASangre, barra: b, lateral: b.lateral, inferior: b.inferior,
		baseSegura:       canvas.NewRectangle(color.NRGBA{}),
		superior:         canvas.NewRectangle(color.NRGBA{}),
		esquinaSuperior:  canvas.NewRectangle(color.NRGBA{}),
		laterales:        [2]*canvas.Rectangle{canvas.NewRectangle(color.NRGBA{}), canvas.NewRectangle(color.NRGBA{})},
		navegacionSegura: [2]*canvas.Rectangle{canvas.NewRectangle(color.NRGBA{}), canvas.NewRectangle(color.NRGBA{})},
	}
	objetos := []fyne.CanvasObject{m.baseSegura}
	for i := range m.cuerpoSeguro {
		m.cuerpoSeguro[i] = NuevoFondoSuite(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		objetos = append(objetos, m.cuerpoSeguro[i])
	}
	objetos = append(objetos, m.navegacionSegura[0], m.navegacionSegura[1], m.superior, m.esquinaSuperior, m.laterales[0], m.laterales[1])
	objetos = append(objetos, m.marco.detras()...)
	objetos = append(objetos, contenido)
	m.contenido = len(objetos) - 1
	objetos = append(objetos, m.marco.delante()...)
	// La navegación de un conjunto, encima del contenido y de la hoja y debajo de la
	// barra, que sigue siendo la última: sus paneles cuelgan sobre todo lo demás.
	for _, o := range []fyne.CanvasObject{b.lateral, b.inferior} {
		if o != nil {
			objetos = append(objetos, o)
		}
	}
	c := container.New(m, append(objetos, b)...)
	b.montado, b.pintada = c, aparienciaDeAhora()
	poner := func(o fyne.CanvasObject) {
		c.Objects[m.contenido] = o
		c.Refresh()
	}
	b.poner = poner
	if b.s != nil {
		// El botón de la página «no encontrada» devuelve lo que está montado AHORA: en un
		// conjunto, la sección al frente.
		b.s.AlNoEncontrar(func() {
			poner(NuevaPaginaNoEncontrada(b.t, func() { poner(b.contenido) }))
		})
		b.s.AlConfirmarSubidaLocal(b.confirmarSubidaLocal)
		b.montarSinSesion(poner)
	}
	raiz := conGestosMoviles(c)
	if gestos, ok := raiz.(*raizGestos); ok && b.s != nil {
		b.s.AlFondo(func() {
			gestos.primerPlano = false
			gestos.gestos.cancelar()
			sincronizarExclusionMenuMovil(gestos.canvas)
			if runtime.GOOS == "ios" {
				VaciarCacheSombras()
			}
		})
		b.s.AlVolver(func() {
			gestos.primerPlano = true
			sincronizarExclusionMenuMovil(gestos.canvas)
		})
	}
	return raiz
}

// confirmarSubidaLocal pregunta antes de subir al servicio un fichero local abierto desde
// el sistema, con una casilla para recordar la elección en este dispositivo (FYP-02).
func (b *BarraSuite) confirmarSubidaLocal(w fyne.Window, nombre string, aceptar func(recordar bool)) {
	var lienzo fyne.Canvas
	if w != nil {
		lienzo = w.Canvas()
	}
	if lienzo == nil && b.montado != nil {
		lienzo = fyne.CurrentApp().Driver().CanvasForObject(b.montado)
	}
	if lienzo == nil {
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	escalon := tema.Escalon{Tam: tema.TextoSM.Tam, Linea: 1.625 * tema.TextoSM.Tam}
	parrafo := NuevoParrafo(b.t.T("localFile.confirmUpload.body", i18n.Vars{"name": nombre}), escalon, Normal, "text", v)
	casilla := NuevaCasilla(b.t.T("localFile.confirmUpload.remember", nil), nil)
	casilla.Escalon = tema.TextoSM
	cuerpo := container.New(Columna{Hueco: tema.Espacio(3)}, parrafo, casilla)
	var d *Dialogo
	d = Confirmacion(
		b.t.T("localFile.confirmUpload.title", nil),
		b.t.T("ui.cancel", nil),
		b.t.T("localFile.confirmUpload.confirm", nil),
		false,
		cuerpo,
		func() { d.Cerrar() },
		func() {
			recordar := casilla.Marcada
			d.Cerrar()
			aceptar(recordar)
		},
	)
	d.RotuloCerrar = b.t.T("ui.close", nil)
	ancho := AnchoCuerpoDialogo(d, lienzo.Size())
	parrafo.A(ancho)
	casilla.AnchoEtiqueta = max(ancho-LadoEleccion-HuecoEleccion, 1)
	d.Mostrar(lienzo)
}

// barraSuiteDe es la barra de la suite montada en ese lienzo, si la hay: la que acoge la
// barra móvil del armazón en un teléfono. Lo pregunta el armazón al colocarse, y no se
// lo dice el montaje, porque las apps REHACEN su armazón a menudo (Calendar en cada
// pintado) sin que el montaje se vuelva a colocar.
func barraSuiteDe(c fyne.Canvas) *BarraSuite {
	if c == nil {
		return nil
	}
	o := c.Content()
	if g, es := o.(*raizGestos); es {
		o = g.content
	}
	if cont, es := o.(*fyne.Container); es {
		if m, es := cont.Layout.(*montaje); es {
			return m.barra
		}
	}
	return nil
}

// RecolocarBarraSuite lo llama quien cambia lo que hay bajo la barra de la suite (un
// hueco que pasa de «cargando» a la app, o de la app a un aviso): el montaje no se
// vuelve a colocar solo, y en el teléfono tiene que decidir otra vez si la barra es
// única. El paso a una app con barra ya lo avisa su armazón; el de vuelta, no. Sin
// barra de la suite en ese lienzo, nada.
func RecolocarBarraSuite(o fyne.CanvasObject) {
	if b := barraSuiteDe(lienzoDe(o)); b != nil {
		b.recolocarMontaje()
	}
}

// recolocarMontaje vuelve a colocar lo que devolvió Montar, FUERA del Layout que lo
// pide (el de un armazón de dentro): decide otra vez si la barra es única. Una vez por
// vuelta del hilo de la interfaz, aunque lo pidan varios.
func (b *BarraSuite) recolocarMontaje() {
	c := b.montado
	if c == nil || b.recolocando {
		return
	}
	b.recolocando = true
	fyne.Do(func() {
		b.recolocando = false
		if m, es := c.Layout.(*montaje); es {
			m.Layout(c.Objects, c.Size())
		}
	})
}

// ContenidoMontado es lo que hay ahora mismo bajo la barra en lo que devolvió Montar: el
// contenido de la app, o la página que Montar haya puesto en su lugar.
func ContenidoMontado(montado fyne.CanvasObject) fyne.CanvasObject {
	c, es := montado.(*fyne.Container)
	if !es {
		return nil
	}
	m, es := c.Layout.(*montaje)
	if !es {
		return nil
	}
	return c.Objects[m.contenido]
}

// conMenuLateral dice si lo montado bajo la barra lleva menú lateral o carril de iconos:
// es el `:has(nav:is(.bg-sidebar, .bg-rail))` de appearance.css.
func (b *BarraSuite) conMenuLateral() bool {
	if b.montado == nil {
		return false
	}
	c := ContenidoMontado(b.montado)
	if lateralEn(c) != nil {
		return true
	}
	a := armazonEn(c)
	return a != nil && (a.Menu != nil || a.Carril != nil)
}

// ConHojaASangre fuerza que en la forma Marco la hoja vaya a sangre —sin separación del
// borde ni sombra, con las cuatro esquinas redondeadas— en cualquier ancho. Hoy todas las
// apps de la suite (incluidos Docus, Calcus, Diapos y CertiPDF) flotan con `sheet-gap`
// en >= 768 px y pasan solas a sangre por debajo de `Estrecho`.
func (b *BarraSuite) ConHojaASangre() *BarraSuite {
	b.hojaASangre = true
	return b
}

// ConSinSesionPropia es para las apps que SÍ sirven sin sesión y lo dicen ellas: los
// editores (Docus, Calcus, Diapos y CertiPDF) abren ficheros del equipo, y su portada
// ofrece entrar donde iría la lista de recientes. Las demás no tienen nada que enseñar
// sin sesión, y Montar pone la página «Iniciar sesión» en lugar del contenido.
func (b *BarraSuite) ConSinSesionPropia() *BarraSuite {
	b.sinSesionPropia = true
	return b
}

// ConCabeceraMovilLimpia activa la cabecera móvil minimalista (estilos modernized, por
// defecto encendida en toda la suite): en <768 px superpone los controles circulares a la
// derecha de BarraMovil o pinta la cabecera limpia con el nombre del producto.
func (b *BarraSuite) ConCabeceraMovilLimpia() *BarraSuite {
	b.cabeceraMovilLimpia = true
	return b
}

const (
	discoCuentaMovil float32 = 40
	huecoMovilLimpia float32 = 8
	tamMarcaCircular float32 = 26
)

// pintarDiscoCircular tiñe el disco de 40 de la cabecera móvil limpia con el estado del
// botón que lleva encima: es `claseBotonCircular` de BarraMovil.tsx —`surface-raised` en
// reposo, `bg-subtle` bajo el puntero y `selected` abierto o apretado—. Se tiñe el DISCO,
// como en la web, y no un velo del botón: el botón no mide lo que el disco (31,5 con
// puntero, 44 con el dedo) y el de la marca va encima del icono de la app.
func pintarDiscoCircular(d *canvas.Rectangle, v tema.Variante, encima, activo bool) {
	if d == nil {
		return
	}
	token := "surface-raised"
	switch {
	case activo:
		token = "selected"
	case encima:
		token = "bg-subtle"
	}
	if c := tema.Color(token, v); c != d.FillColor {
		d.FillColor = c
		d.Refresh()
	}
}

func (b *BarraSuite) anchoControlesMovilLimpia() float32 {
	n := float32(1)
	if b.alPulsarMarca != nil {
		n = 2
	}
	control := max(LadoControlBarra(), discoCuentaMovil)
	ancho := n*discoCuentaMovil + (n-1)*huecoMovilLimpia
	extra := max(control-discoCuentaMovil, 0) / 2
	return ancho + tema.Espacio(4) + tema.Espacio(1) + extra
}

// montarSinSesion cambia el contenido por la página «Iniciar sesión» mientras no haya
// nadie dentro, y lo devuelve al entrar. Solo cuando CAMBIA el estar dentro: AlCambiar
// también llama por el tema o la presencia, y eso no puede quitar la página «no
// encontrada» que hubiera.
//
// Con ConSinSesionPropia no hace nada. Se mira al cambiar y no solo al montar porque en
// un conjunto la barra pasa de una sección que la pide (Drive) a otra que no (Docus); y
// lo que vuelve al entrar es lo que hay montado AHORA (`b.contenido`). La página se crea
// la primera vez que hace falta.
func (b *BarraSuite) montarSinSesion(poner func(fyne.CanvasObject)) {
	var pagina fyne.CanvasObject
	b.sinSesion = func() fyne.CanvasObject {
		if pagina == nil {
			pagina = NuevaPaginaSinSesion(b.t, entrarDesde(b.s))
		}
		return pagina
	}
	dentro := b.s.Estado().Dentro()
	if !dentro && !b.sinSesionPropia {
		poner(b.sinSesion())
	}
	b.s.AlCambiar(func(e estadoSesion) {
		if e.Dentro() == dentro {
			return
		}
		dentro = e.Dentro()
		if b.sinSesionPropia {
			return
		}
		if dentro {
			poner(b.contenido)
		} else {
			poner(b.sinSesion())
		}
	})
}

// ---- un conjunto: varias secciones bajo UNA barra ----

// CambiarProducto pasa la barra a otro producto: la de un conjunto (Sytue One) cuando
// cambia de sección. Pone su marca y su nombre, le dice al tema de qué app es ahora
// (`tema.ElegirApp`, que pinta el color «el de cada app») y devuelve a lo de serie lo
// que cada app configura para lo suyo —ConSinSesionPropia, ConHojaASangre,
// ConAtajosDeApp y CederAtajoSi—, que la sección vuelve a poner con su `Montada.Barra`
// antes de PonerContenido. La cabecera móvil limpia (estilos modernized) permanece activa
// en todas las secciones. Lo de los avisos (PonerInsignia, CallarAvisosSi,
// AlCambiarSinLeer) se queda: la campana es una para todo el proceso, y el número de la
// bandeja del Hub tiene que seguir al día con otra sección al frente.
func (b *BarraSuite) CambiarProducto(p iconos.Producto) *BarraSuite {
	tema.ElegirApp(p.Clave())
	b.marca.producto = p
	b.tituloApp.Text = p.NombreCorto()
	b.sinSesionPropia, b.hojaASangre, b.atajosDeApp = false, false, nil
	b.cabeceraMovilLimpia, b.enCabeceraLimpia, b.cabeceraConApp = true, false, false
	b.buscador.alAtajoSi = nil
	// Desplegada la suite en el teléfono, se cambia desde ella: la sección llega con la
	// cara de su app.
	b.suiteAbierta = false
	b.marca.Refresh()
	b.Refresh()
	return b
}

// Producto es el producto cuya marca lleva la barra: el de NuevaBarraSuite o el último
// de CambiarProducto.
func (b *BarraSuite) Producto() iconos.Producto { return b.marca.producto }

// PonerContenido cambia lo que va bajo la barra ya montada: es como volver a llamar a
// Montar con otro contenido, sin rehacer la barra (la de un conjunto, al cambiar de
// sección). Sin sesión y sin ConSinSesionPropia pone la página «Iniciar sesión», que al
// entrar vuelve a esto. Antes de Montar no hace nada.
func (b *BarraSuite) PonerContenido(o fyne.CanvasObject) {
	if o == b.base && b.envuelto != nil {
		o = b.envuelto // la principal, con la franja del fallo anterior si sigue puesta
	}
	b.contenido = o
	if b.poner == nil {
		return
	}
	if m, es := b.montado.Layout.(*montaje); es {
		m.aSangre = b.hojaASangre
	}
	if b.s != nil && !b.sinSesionPropia && b.sinSesion != nil && !b.s.Estado().Dentro() {
		o = b.sinSesion()
	}
	b.poner(o)
	b.Refresh()
}

// ConNavegacion pone, a los lados de lo montado, la navegación entre las secciones de
// un conjunto: `lateral` a la izquierda, bajo la barra, desde 768 de ancho (el carril
// de iconos de macOS y del iPad), e `inferior` abajo por debajo de 768 (la barra de
// pestañas del iPhone). Cualquiera puede ser nil. El contenido se aparta lo que ocupen; en
// la forma Marco el carril es parte del marco y la hoja empieza en su borde, como la de
// un armazón con carril. Se llama antes de Montar.
func (b *BarraSuite) ConNavegacion(lateral, inferior fyne.CanvasObject) *BarraSuite {
	b.lateral, b.inferior = lateral, inferior
	return b
}

// AlPulsarMarca hace de la marca un BOTÓN en el teléfono (por debajo de 768): `f` es lo
// que hace —en un conjunto con más secciones de las que caben en una barra de pestañas,
// abrir la hoja de secciones— y `rotulo` su nombre accesible, ya traducido. Con la suite
// desplegada la marca va además detrás del ✕, como el selector de la web. En ancho la
// marca sigue siendo identidad: ahí está el carril. Se llama antes de Montar; una app
// suelta no lo llama, y su marca no se pulsa.
func (b *BarraSuite) AlPulsarMarca(rotulo string, f func()) *BarraSuite {
	b.alPulsarMarca, b.rotuloMarca, b.marcaEnBarra = f, rotulo, false
	return b
}

// AlPulsarMarcaEnBarra hace de la marca un selector compacto en TODOS los anchos (sin
// nombre, con un galón discreto junto a la marca): en conjuntos sin carril ni barra de
// pestañas (Sytue Mail con Contacts), la propia marca de la barra abre el menú de
// secciones sin restar sitio al contenido. Se llama antes de Montar.
func (b *BarraSuite) AlPulsarMarcaEnBarra(rotulo string, f func()) *BarraSuite {
	b.alPulsarMarca, b.rotuloMarca, b.marcaEnBarra = f, rotulo, f != nil
	b.marca.conNombre, b.marca.conGalon = !b.marcaEnBarra, b.marcaEnBarra
	switch {
	case f != nil && b.botonMarca == nil:
		b.botonMarca = nuevoBotonMarca(rotulo, func() {
			if b.alPulsarMarca != nil {
				b.alPulsarMarca()
			}
		})
	case b.botonMarca != nil:
		b.botonMarca.Nombre = rotulo
	}
	return b
}

// DisparadorMarca devuelve el botón de la marca (de AlPulsarMarca o
// AlPulsarMarcaEnBarra) para anclar el menú de secciones, o nil si la marca no se pulsa.
func (b *BarraSuite) DisparadorMarca() fyne.CanvasObject {
	if b.botonMarca == nil {
		return nil
	}
	return b.botonMarca
}

// Arrancar pide los avisos y se apunta a lo transversal. Sin sesión no pide nada.
//
// La presencia y el tema NO se arrancan aquí: los mantiene `sesion.Suite.Arrancar`,
// que ya llama cada `main`, y esta barra solo se entera por `AlCambiar`.
func (b *BarraSuite) Arrancar() {
	b.avisos.arrancar()
	b.cuenta.arrancar()
}

// PonerInsignia deja `n` sobre el icono de la app en lugar de lo que cuentan los avisos
// del Hub. Es para la app que sabe contar lo suyo mejor que ellos: en Rooms, los
// mensajes sin leer de todos sus canales, que es el «(3)» del título de la pestaña en
// la web; los avisos del Hub solo cuentan menciones y directos. Desde la primera
// llamada el número es siempre el de la app.
func (b *BarraSuite) PonerInsignia(n int) {
	a := b.avisos
	a.mu.Lock()
	a.propia = &n
	a.mu.Unlock()
	a.ponerInsignia()
}

// AlCambiarSinLeer avisa, en el hilo de la interfaz, cada vez que cambia el número de
// avisos sin leer. Es para el Hub, que lo pone en su menú de la bandeja del sistema
// («Avisos (3)»); se avisa enseguida con el número de ahora.
func (b *BarraSuite) AlCambiarSinLeer(f func(int)) {
	a := b.avisos
	a.mu.Lock()
	a.alSinLeer, a.avisado = f, -1
	a.mu.Unlock()
	a.refrescar()
}

// CallarAvisosSi deja que la app calle sus avisos al sistema mientras `f` diga que sí:
// es «Pausar avisos» de Rooms. La campana los sigue mostrando; lo que no hacen es
// interrumpir. Se llama desde la rutina del flujo del Hub, así que `f` ha de poder
// correr fuera del hilo de la interfaz.
func (b *BarraSuite) CallarAvisosSi(f func() bool) {
	a := b.avisos
	a.mu.Lock()
	a.callar = f
	a.mu.Unlock()
}

// Paleta es la paleta de la suite de esta ventana: ⌘K la abre, y cada app le pone sus
// capas (`PonerCapa`) y la abre desde sus botones (`Abrir`).
func (b *BarraSuite) Paleta() *PaletaDeLaSuite { return b.paleta }

// CederAtajoSi cede ⌘K solo cuando la app lo quiere: f devuelve si lo atendió y, si no,
// se abre la paleta de la suite. Es el `defaultPrevented` de la web: Notepads lleva ⌘K a su
// captura con un día abierto, y el segundo ⌘K (con la captura ya enfocada) busca.
func (b *BarraSuite) CederAtajoSi(f func() bool) { b.buscador.alAtajoSi = f }

// ConAtajosDeApp le da a la hoja de «?» los atajos de la app (`useAtajosDeApp` de la
// web). Es una función porque los textos y las teclas se leen al abrir la hoja.
func (b *BarraSuite) ConAtajosDeApp(f func() []GrupoDeAtajos) *BarraSuite {
	b.atajosDeApp = f
	return b
}

// VerAtajos abre la hoja de «?» de la suite sobre el lienzo: los atajos de la app y los
// de la suite. Devuelve el diálogo, o nil sin lienzo.
func (b *BarraSuite) VerAtajos(c fyne.Canvas) *Dialogo {
	if c == nil {
		return nil
	}
	var app []GrupoDeAtajos
	if b.atajosDeApp != nil {
		app = b.atajosDeApp()
	}
	return MostrarHojaAtajosDeSuite(c, b.t.Locale(), app)
}

// registrarAyuda engancha «?» al lienzo, UNA vez, como ⌘K (`registrarAtajo`). Lo que
// hubiera en la ranura de runas sigue DELANTE: la app va primero, como con
// `defaultPrevented` en la web. Si con su «?» abrió su propia hoja (o cualquier capa),
// la de la suite no se abre encima. `SetOnTypedRune` solo llega sin nada enfocado, así
// que dentro de un campo «?» sigue siendo texto.
func (b *BarraSuite) registrarAyuda() {
	c := lienzoDe(b)
	if c == nil {
		return
	}
	b.ayudaUna.Do(func() {
		ayudasDeSuite.poner(c, b)
		previa := c.OnTypedRune()
		c.SetOnTypedRune(func(r rune) {
			if previa != nil {
				previa(r)
			}
			b.AtenderAyuda(c, r)
		})
	})
}

// ayudasDeSuite es la barra de cada ventana, para `RanuraDeRunas`.
var ayudasDeSuite porLienzo[BarraSuite]

// RanuraDeRunas le da a la app la ranura de runas del lienzo SIN quitarle «?» a la barra
// de la suite. La barra engancha su «?» al montarse, detrás de lo que hubiera; una app
// que se queda la ranura después (lo normal: cuando ya hay sesión) la pisaba, y en las
// pantallas sin hoja propia —«Mis bases», los álbumes de Photos, la bóveda cerrada—
// «?» no abría nada, cuando en la web abre la de la suite (`HojaDeAtajos.tsx`). Con
// esto la app va primero y, si no ha abierto ninguna capa, la abre la barra. Sin barra
// (Sytue Office no la monta) es `SetOnTypedRune` sin más; `f` puede ser nil.
func RanuraDeRunas(c fyne.Canvas, f func(rune)) {
	c.SetOnTypedRune(func(r rune) {
		if f != nil {
			f(r)
		}
		if b := ayudasDeSuite.de(c); b != nil {
			b.AtenderAyuda(c, r)
		}
	})
}

// AtenderAyuda abre la hoja de la suite si `r` es «?» y no hay ninguna capa delante.
// Devuelve si lo hizo. Lo llaman su propia ranura y `RanuraDeRunas`.
func (b *BarraSuite) AtenderAyuda(c fyne.Canvas, r rune) bool {
	if r != '?' || c == nil || c.Overlays().Top() != nil {
		return false
	}
	return b.VerAtajos(c) != nil
}

// Parar suelta el flujo de avisos y la búsqueda que estuviera esperando. La llama
// quien cierre la ventana; sin ella siguen hasta que muere el proceso, que en una
// aplicación de una sola ventana es lo mismo.
func (b *BarraSuite) Parar() {
	if c := lienzoDe(b); c != nil && portalesPista.de(c) == b.portalPistas {
		portalesPista.quitar(c)
	}
	b.avisos.parar()
	b.buscador.parar()
	b.paleta.Parar()
}

// suiteDesplegada es siempre falsa: en móvil la barra muestra el buscador y el selector
// directamente, sin cara plegada ni botón ✕.
func (b *BarraSuite) suiteDesplegada() bool { return false }
func (b *BarraSuite) desplegar(bool)        {}

// DoubleTapped alterna el maximizado de la ventana en el escritorio al pulsar dos veces
// sobre la zona libre de la barra superior. Los controles interactivos de la barra
// (buscador, avisos, cuenta y la marca clicable de un conjunto) reciben sus propios clics
// porque Fyne entrega el evento al objeto interactivo más profundo bajo el puntero.
func (b *BarraSuite) DoubleTapped(*fyne.PointEvent) { AlternarMaximizarVentana(b) }

// AccessibilityLabel: es el `role="banner"` de la web.
func (b *BarraSuite) AccessibilityLabel() string { return b.t.T("shell.apps", nil) }

// AccessibilityRole: la barra agrupa.
func (b *BarraSuite) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// MedidaBarraSuite es lo que ocupa la barra: de alto, el de la barra; de ancho, lo
// mínimo para que quepan las cuatro piezas con sus huecos y su canalón.
func MedidaBarraSuite() fyne.Size {
	lado := LadoControlBarra()
	ancho := CanalonBarra + // el canalón estrecho: el mínimo es el del teléfono
		AnchoEsquinaMarca(0, MedidaMarcaBarra(0, false).Width) + HuecoBarra + // sin nombre, que es el mínimo
		MedidaEntrada(CampoMD, 0, true).Width + HuecoBarra +
		lado + HuecoAccionesBarra + 2*MargenDivisorBarra + tema.Borde +
		HuecoAccionesBarra + MargenCuentaBarra + lado
	return fyne.NewSize(ancho, AltoBarraSuite())
}

// CreateRenderer construye el fondo, el filete, la esquina de marca y las tres piezas.
func (b *BarraSuite) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	nuevoAro := func() *canvas.Rectangle {
		a := canvas.NewRectangle(tema.Color("surface-raised", v))
		a.StrokeWidth = tema.Borde
		a.StrokeColor = tema.Color("border-subtle", v)
		a.CornerRadius = discoCuentaMovil / 2
		a.Hidden = true
		return a
	}
	r := &barraSuiteRenderer{
		b:         b,
		fondo:     canvas.NewRectangle(tema.Color(fondoBarra, v)),
		filete:    canvas.NewRectangle(BordeSobre("border", fondoBarra, v)),
		esquina:   canvas.NewRectangle(tema.Color(fondoEsquina, v)),
		divisor:   canvas.NewRectangle(tema.Color("chrome-divider", v)),
		aroMarca:  nuevoAro(),
		aroCuenta: nuevoAro(),
		marco:     nuevoFondoMarco(),
	}
	// La esquina va DESPUÉS del filete: lo tapa, y así la línea de la barra no cruza el
	// carril (la zona de marca de la web se estira a todo el alto por lo mismo).
	r.objetos = append([]fyne.CanvasObject{r.fondo}, r.marco.objetos()...)
	// La pista del atajo va DESPUÉS del campo: se pinta encima de su borde derecho,
	// que es donde la pone la hoja (`absolute right-3`).
	r.objetos = append(r.objetos, r.filete, r.esquina, r.divisor, b.tituloApp, b.cerrarSuite, r.aroMarca, b.marca)
	// El botón de la marca, si la marca se pulsa (AlPulsarMarca o AlPulsarMarcaEnBarra):
	// justo detrás de ella, que es su sitio en el orden del foco.
	if b.alPulsarMarca != nil && b.botonMarca == nil {
		b.botonMarca = nuevoBotonMarca(b.rotuloMarca, func() {
			if b.alPulsarMarca != nil {
				b.alPulsarMarca()
			}
		})
	}
	if b.botonMarca != nil {
		r.objetos = append(r.objetos, b.botonMarca)
	}
	r.objetos = append(r.objetos, b.buscador.campo, b.buscador.atajo, b.buscador.limpiar)
	r.objetos = append(r.objetos, b.avisos.objetos()...)
	// El panel de resultados va el ÚLTIMO: cuelga por debajo de la barra y se pinta
	// sobre todo lo demás.
	r.objetos = append(r.objetos, r.aroCuenta, b.cuenta.boton, b.buscador.panel)
	// Y el portal de las pistas, el último: una ayuda se lee encima de cualquier cosa.
	if b.portalPistas == nil {
		b.portalPistas = container.NewWithoutLayout()
	}
	r.objetos = append(r.objetos, b.portalPistas)
	r.Refresh() // regla 7: el campo de búsqueda envuelve un `widget.Entry`
	return r
}

type barraSuiteRenderer struct {
	b                                                    *BarraSuite
	fondo, filete, esquina, divisor, aroMarca, aroCuenta *canvas.Rectangle
	objetos                                              []fyne.CanvasObject
	titulo                                               tituloPuesto
	// carril: la barra ENTERA es de color. En la forma Marco lo es siempre —la barra y
	// el menú son un solo marco—, y en Carril por debajo de 768, donde no hay menú
	// lateral a la vista: la web la pinta del color de marca, con el texto claro y el
	// buscador en velo oscuro (`.sytue-topbar-carril` de appearance.css).
	carril bool
	// limpia: cabecera móvil minimalista (estilos modernized); conApp indica si va
	// superpuesta sobre BarraMovil o pintando su propia cabecera de 56 px con título.
	limpia bool
	conApp bool
	// marco es el fondo de la barra en la forma Marco: el mismo color continuo —o el
	// mismo degradado, de lado a lado de la ventana— que pinta el cuerpo, para que casen
	// sin costura.
	marco *fondoMarco
}

// tokenFondo es el que pinta la barra: el suyo, el del carril cuando es estrecha, o el
// del marco.
func (r *barraSuiteRenderer) tokenFondo() string {
	return tokenFondoBarra(r.carril)
}

func tokenFondoBarra(carril bool) string {
	switch {
	case tema.EsMarco():
		return "frame-from"
	case carril:
		return fondoEsquina
	}
	return fondoBarra
}

func barraDeCarril(ancho float32) bool {
	return ancho > 0 && (ancho < CorteEsquinaMarca || tema.EsMarco())
}

// anchoEsquinaPintada es lo que PINTA la esquina de marca: el ancho del menú con menú
// lateral debajo y, sin él, la marca ceñida. Con el cromo «papel» y sin menú lateral, nada:
// ahí la esquina es el fondo de la página (`sidebar-bg` es `bg`) junto a una barra de
// `topbar-bg`, y quedaba un bloque pálido suelto a la izquierda de una barra blanca
// (Hub, Docus, Calcus, Diapos y CertiPDF; auditoría del 2026-11-24). Sin esquina la barra
// es continua y la marca va sobre ella con la misma tinta (`sidebar-fg` es `text`).
func (b *BarraSuite) anchoEsquinaPintada(ancho, marca float32) float32 {
	if !b.conMenuLateral() {
		if tema.EsPapel() {
			return 0
		}
		return esquinaCenida(marca)
	}
	return AnchoEsquinaMarca(ancho, marca)
}

func (r *barraSuiteRenderer) pintarAroMovil(aro *canvas.Rectangle, v tema.Variante, ver bool) {
	aro.FillColor = tema.Color("surface-raised", v)
	aro.StrokeColor = tema.Color("border-subtle", v)
	aro.StrokeWidth = tema.Borde
	aro.CornerRadius = discoCuentaMovil / 2
	aro.Hidden = !ver
	aro.Refresh()
}

func (r *barraSuiteRenderer) pintarLimpia(v tema.Variante) {
	conSelector := r.b.alPulsarMarca != nil && r.b.botonMarca != nil
	r.pintarAroMovil(r.aroCuenta, v, true)
	r.pintarAroMovil(r.aroMarca, v, conSelector)
	r.b.cuenta.boton.pintarDisco(v)
	if bm := r.b.botonMarca; bm != nil {
		pintarDiscoCircular(bm.disco, v, bm.encima, bm.pulsado)
	}
	r.fondo.FillColor = tema.Color("surface", v)
	r.fondo.Hidden = r.conApp
	r.fondo.Refresh()
	r.marco.esconder()
	for _, o := range []*canvas.Rectangle{r.filete, r.esquina, r.divisor} {
		o.Hidden = true
		o.Refresh()
	}
	r.b.tituloApp.Color = tema.Color("text", v)
	r.b.tituloApp.TextSize = tallaTituloModernized.Tam
	r.b.tituloApp.Hidden = r.conApp
	r.b.tituloApp.Refresh()
	if c := r.b.cuenta.boton; c.carril || !c.circular {
		c.carril = false
		c.circular = true
		c.Refresh()
	}
	if r.b.marca.circular != conSelector {
		r.b.marca.circular = conSelector
		r.b.marca.Refresh()
	}
	if bm := r.b.botonMarca; bm != nil && bm.circular != conSelector {
		bm.circular = conSelector
		bm.Refresh()
	}
}

// pintar pone los colores de la barra y de sus piezas según sea clara o carril.
func (r *barraSuiteRenderer) pintar(v tema.Variante) {
	if r.limpia {
		r.pintarLimpia(v)
		return
	}
	r.pintarAroMovil(r.aroCuenta, v, false)
	r.pintarAroMovil(r.aroMarca, v, false)
	if c := r.b.cuenta.boton; c.circular {
		c.circular = false
		c.Refresh()
	}
	if r.b.marca.circular {
		r.b.marca.circular = false
		r.b.marca.Refresh()
	}
	if bm := r.b.botonMarca; bm != nil && bm.circular {
		bm.circular = false
		bm.Refresh()
	}
	r.fondo.FillColor = tema.Color(r.tokenFondo(), v)
	r.fondo.Hidden = tema.EsMarco()
	r.fondo.Refresh()
	if tema.EsMarco() {
		r.marco.pintar(v)
	} else {
		r.marco.esconder()
	}
	// Sin línea de abajo (`box-shadow: none`) y sin esquina propia: ya va sobre la
	// barra de color, y en el traslúcido se apilarían dos velos.
	r.filete.FillColor = BordeSobre("border", fondoBarra, v)
	r.esquina.FillColor = tema.Color(fondoEsquina, v)
	r.divisor.FillColor = tema.Color("chrome-divider", v)
	// En Marco la cabecera es continua: se conserva el hueco, sin la raya de cuenta.
	r.divisor.Hidden = tema.EsMarco()
	if r.carril {
		r.divisor.FillColor = BordeSobre("sidebar-border", fondoEsquina, v)
	}
	for _, o := range []*canvas.Rectangle{r.filete, r.esquina} {
		o.Hidden = r.carril
		o.Refresh()
	}
	r.divisor.Refresh()
	r.b.avisos.enCarril(r.carril)
	r.b.avisos.repintar(v)
	if c := r.b.cuenta.boton; c.carril != r.carril {
		c.carril = r.carril
		c.Refresh()
	}
	if c := r.b.buscador.campo; c.EnCarril != r.carril {
		c.EnCarril = r.carril
		c.Refresh()
	}
	r.b.buscador.enCarril(r.carril)
	r.b.tituloApp.Color = tema.Color("sidebar-fg", v)
	r.b.tituloApp.Refresh()
	// El ✕ con los tonos de la campana, su vecina en la barra de color.
	c := r.b.cerrarSuite
	c.Trazo, c.TrazoEncima, c.FondoEncima, c.FondoActivo, c.FondoPulsado, c.TokenAro = "sidebar-fg", "sidebar-fg", "sidebar-hover-bg", "sidebar-active-bg", "sidebar-active-bg", "sidebar-focus"
	c.Radio = tema.Forma("radius-control")
	c.Refresh()
}

func (r *barraSuiteRenderer) MinSize() fyne.Size           { return MedidaBarraSuite() }
func (r *barraSuiteRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *barraSuiteRenderer) Destroy()                     {}

func (r *barraSuiteRenderer) layoutLimpia(t fyne.Size, lado float32) {
	r.verSuite(false)
	esconder(r.b.cerrarSuite, true)
	r.b.avisos.apartar(true)
	r.marco.esconder()
	r.filete.Hidden = true
	r.esquina.Hidden = true
	r.divisor.Hidden = true

	ax := max(t.Width-tema.Espacio(4)-discoCuentaMovil, 0)
	ay := max((t.Height-discoCuentaMovil)/2, 0)
	r.aroCuenta.Hidden = false
	r.b.cuenta.boton.disco = r.aroCuenta
	r.aroCuenta.Move(fyne.NewPos(ax, ay))
	r.aroCuenta.Resize(fyne.NewSize(discoCuentaMovil, discoCuentaMovil))
	r.aroCuenta.CornerRadius = discoCuentaMovil / 2
	esconder(r.b.cuenta.boton, false)
	r.b.cuenta.boton.entrada, r.b.cuenta.boton.Nombre = false, r.b.cuenta.rotulo()
	r.b.cuenta.boton.Move(fyne.NewPos(ax+(discoCuentaMovil-lado)/2, ay+(discoCuentaMovil-lado)/2))
	r.b.cuenta.boton.Resize(fyne.NewSize(lado, lado))

	limiteIzq := ax
	if r.b.alPulsarMarca != nil && r.b.botonMarca != nil {
		mx := max(ax-huecoMovilLimpia-discoCuentaMovil, 0)
		r.aroMarca.Hidden = false
		r.aroMarca.Move(fyne.NewPos(mx, ay))
		r.aroMarca.Resize(fyne.NewSize(discoCuentaMovil, discoCuentaMovil))
		r.aroMarca.CornerRadius = discoCuentaMovil / 2
		r.b.marca.circular, r.b.marca.conNombre, r.b.marca.conGalon = true, false, false
		esconder(r.b.marca, false)
		r.b.marca.Move(fyne.NewPos(mx, ay))
		r.b.marca.Resize(fyne.NewSize(discoCuentaMovil, discoCuentaMovil))
		r.b.marca.Refresh()
		r.b.botonMarca.circular, r.b.botonMarca.disco = true, r.aroMarca
		r.colocarBotonMarca(true, fyne.NewPos(mx+(discoCuentaMovil-lado)/2, ay+(discoCuentaMovil-lado)/2), fyne.NewSize(lado, lado))
		limiteIzq = mx
	} else {
		r.aroMarca.Hidden = true
		r.colocarBotonMarca(false, fyne.Position{}, fyne.Size{})
	}

	if r.conApp {
		r.fondo.Hidden = true
		esconder(r.b.tituloApp, true)
		return
	}
	r.fondo.Hidden = false
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	esconder(r.b.tituloApp, false)
	izq := tema.Espacio(4)
	libre := max(limiteIzq-izq-tema.Espacio(3), 0)
	Truncar(r.b.tituloApp, r.b.Producto().NombreCorto(), tallaTituloModernized, SemiNegrita, libre)
	ColocarTexto(r.b.tituloApp, tallaTituloModernized, izq, (t.Height-tallaTituloModernized.Linea)/2)
}

// Layout es el `flex items-center gap-3` de TopBar.tsx: la marca a la izquierda y las
// acciones a la derecha, las dos `shrink-0`, y el buscador CENTRADO en el hueco que
// dejan (`flex min-w-0 flex-1 justify-center` con `max-w-[30rem]` dentro), que encoge
// si no cabe. Hasta el 2026-09-23 el buscador iba pegado a las acciones y salía
// corrido a la derecha.
//
// Las acciones van de fuera hacia dentro, como en la web: el avatar con su `ml-0.5`,
// el filete con su `mx-1` y la campana, con `gap-1` entre ellas.
func (r *barraSuiteRenderer) Layout(t fyne.Size) {
	if c := lienzoDe(r.b); c != nil && portalesPista.de(c) != r.b.portalPistas {
		portalesPista.poner(c, r.b.portalPistas)
	}
	r.b.registrarAyuda()
	limpia := r.b.enCabeceraLimpia
	conApp := r.b.cabeceraConApp
	carril := !limpia && barraDeCarril(t.Width)
	if limpia != r.limpia || conApp != r.conApp || carril != r.carril {
		r.limpia, r.conApp, r.carril = limpia, conApp, carril
		r.pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	}
	lado := LadoControlBarra()
	if r.limpia {
		r.layoutLimpia(t, lado)
		return
	}
	r.aroCuenta.Hidden = true
	r.aroMarca.Hidden = true
	y := (AltoBarraSuite() - lado) / 2
	// Lo que aparta el buscador del teléfono vuelve en cualquier otra cara (ver abajo).
	r.b.avisos.apartar(false)
	esconder(r.b.cuenta.boton, false)
	if t.Width > 0 && t.Width < Estrecho {
		r.layoutTelefono(t, lado, y)
		return
	}
	r.verSuite(true)
	esconder(r.b.cerrarSuite, true)
	esconder(r.b.tituloApp, true)
	r.reponerFondo()
	r.b.cuenta.boton.entrada, r.b.cuenta.boton.Nombre = false, r.b.cuenta.rotulo()
	if r.b.marcaEnBarra {
		m := medidaMarcaBarra(r.b.marca.producto, false, true)
		ancho := max(m.Width, lado)
		izquierda := canalonMenu - RellenoMarcaIzq
		r.layoutAncho(t, lado, y, (ancho-m.Width)/2, CanalonDeBarra(t.Width), -1)
		r.colocarBotonMarca(true, fyne.NewPos(izquierda, y), fyne.NewSize(ancho, lado))
	} else {
		r.colocarBotonMarca(false, fyne.Position{}, fyne.Size{})
		r.layoutAncho(t, lado, y, 0, CanalonDeBarra(t.Width), -1)
	}
}

// reponerFondo devuelve el fondo, el marco, la esquina y el filete que la cara de la
// app del teléfono pudo esconder: lo mismo que deja `pintar`.
func (r *barraSuiteRenderer) reponerFondo() {
	r.fondo.Hidden = tema.EsMarco()
	if tema.EsMarco() {
		r.marco.pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	}
	r.filete.Hidden = r.carril
	r.esquina.Hidden = r.carril
}

// verSuite enseña o esconde lo de la suite: marca, buscador, campana y filete. El
// buscador vuelve a decidir su pista y su aspa al colocarse.
func (r *barraSuiteRenderer) verSuite(si bool) {
	b := r.b
	esconder(b.marca, !si)
	esconder(b.buscador.campo, !si)
	esconder(b.avisos.boton, !si)
	if !si {
		esconder(b.buscador.atajo, true)
		esconder(b.buscador.limpiar, true)
		esconder(r.divisor, true)
	} else {
		r.divisor.Hidden = tema.EsMarco()
	}
}

// layoutTelefono muestra directamente el selector (en conjunto) y el buscador junto con
// avisos y cuenta, sin cara plegada ni ✕.
func (r *barraSuiteRenderer) layoutTelefono(t fyne.Size, lado, y float32) {
	b := r.b
	r.verSuite(true)
	esconder(b.tituloApp, true)
	esconder(b.cerrarSuite, true)
	r.reponerFondo()
	b.cuenta.boton.entrada, b.cuenta.boton.Nombre = false, b.cuenta.rotulo()
	if b.alPulsarMarca != nil {
		// Conjunto (Sytue One, Sytue Mail): selector directo a la izquierda y buscador al lado.
		x := canalonBarraUnica
		conNombre := !b.marcaEnBarra && t.Width >= CorteNombreMarca
		m := medidaMarcaBarra(b.marca.producto, conNombre, b.marcaEnBarra)
		ancho := max(m.Width, lado)
		r.layoutAncho(t, lado, y, x+(ancho-m.Width)/2-(canalonMenu-RellenoMarcaIzq), canalonBarraUnica, x+ancho+HuecoBarraMovil)
		r.colocarBotonMarca(true, fyne.NewPos(x, y), fyne.NewSize(ancho, lado))
	} else {
		// App suelta sin selector de apps: buscador directo desde el canalón izquierdo.
		r.layoutAncho(t, lado, y, 0, canalonBarraUnica, canalonBarraUnica)
		esconder(b.marca, true)
		r.colocarBotonMarca(false, fyne.Position{}, fyne.Size{})
	}
	// Mientras se escribe en el buscador (`data-buscando` de TopBar.tsx), aparta marca,
	// selector, campana y cuenta para aprovechar toda la fila de canalón a canalón.
	if b.buscador.campo.Enfocado() {
		esconder(b.marca, true)
		r.colocarBotonMarca(false, fyne.Position{}, fyne.Size{})
		b.avisos.apartar(true)
		esconder(b.cuenta.boton, true)
		esconder(r.divisor, true)
		desde := canalonBarraUnica
		b.buscador.colocar(desde, (AltoBarraSuite()-AltoCampo(CampoMD))/2, max(t.Width-2*canalonBarraUnica, 0), t)
	}
}

// colocarBotonMarca pone el botón de la marca (AlPulsarMarca) sobre ella, o lo esconde.
func (r *barraSuiteRenderer) colocarBotonMarca(ver bool, pos fyne.Position, tam fyne.Size) {
	bm := r.b.botonMarca
	if bm == nil {
		return
	}
	esconder(bm, !ver)
	if ver {
		bm.Move(pos)
		bm.Resize(tam)
	}
}

// layoutAncho coloca la barra completa: marca (o selector), buscador y acciones.
// `desdeBuscador` >= 0 fija directamente el borde izquierdo del hueco del buscador en móvil.
func (r *barraSuiteRenderer) layoutAncho(t fyne.Size, lado, y, desplaza, canalonDer, desdeBuscador float32) {
	r.fondo.Resize(t)
	r.marco.colocar(fyne.NewPos(0, 0), t)
	// `shadow-[inset_0_-1px_0_var(--color-border)]`: la línea va DENTRO del alto y no
	// participa en el reparto. Con un borde de verdad, el contenido queda un píxel
	// alto —medido en las once apps de la web antes de arreglarlo allí—.
	r.filete.Move(fyne.NewPos(0, AltoBarraSuite()-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))

	x := t.Width - canalonDer

	x -= lado
	r.b.cuenta.boton.Move(fyne.NewPos(x, y))
	r.b.cuenta.boton.Resize(fyne.NewSize(lado, lado))

	x -= MargenCuentaBarra + HuecoAccionesBarra + MargenDivisorBarra + tema.Borde
	r.divisor.Move(fyne.NewPos(x, (AltoBarraSuite()-AltoDivisorBarra)/2))
	r.divisor.Resize(fyne.NewSize(tema.Borde, AltoDivisorBarra))

	x -= MargenDivisorBarra + HuecoAccionesBarra + lado
	r.b.avisos.colocar(fyne.NewPos(x, y), lado)

	// La marca, con su nombre solo desde `sm:` (640 de ventana, con el rem de 16), salvo
	// con selector en barra, donde es siempre un icono compacto con galón.
	r.b.marca.conNombre = !r.b.marcaEnBarra && t.Width >= CorteNombreMarca
	r.b.marca.conGalon = r.b.marcaEnBarra
	m := medidaMarcaBarra(r.b.marca.producto, r.b.marca.conNombre, r.b.marca.conGalon)
	// `-ml-1`: la marca VISIBLE a un canalón del cristal; el `pl-1` del disparador se sale
	// al canalón. El canalón es SIEMPRE el `px-4` del menú lateral y no el de la barra,
	// que crece con la ventana: la marca cae sobre el botón de la cabecera del menú.
	izquierda := canalonMenu - RellenoMarcaIzq + desplaza
	r.b.marca.Move(fyne.NewPos(izquierda, y))
	r.b.marca.Resize(fyne.NewSize(m.Width, lado))
	r.b.marca.Refresh()
	// La esquina RESERVA siempre lo mismo y, sin menú lateral debajo, PINTA solo lo que
	// ocupa la marca: el buscador no se mueve al pasar de una app a otra (las dos cajas
	// de TopBar.tsx).
	reserva := AnchoEsquinaMarca(t.Width, m.Width) + desplaza
	pintada := r.b.anchoEsquinaPintada(t.Width, m.Width)
	r.esquina.Resize(fyne.NewSize(pintada, AltoBarraSuite()))
	if pintada <= 0 {
		r.esquina.Hide()
	}

	// El buscador, centrado en lo que queda entre las dos, hasta su ancho canónico.
	huecoZona := float32(HuecoBarra)
	if t.Width > 0 && t.Width < Estrecho {
		huecoZona = float32(HuecoBarraMovil)
	}
	desde, hasta := reserva+huecoZona, x-huecoZona
	if desdeBuscador >= 0 {
		desde = desdeBuscador
	}
	hueco := max(hasta-desde, 0)
	ancho := min(AnchoBuscadorBarra, hueco)
	r.b.buscador.colocar(desde+(hueco-ancho)/2, (AltoBarraSuite()-AltoCampo(CampoMD))/2, ancho, t)
	r.pintarTitulo()
}

func (r *barraSuiteRenderer) Refresh() {
	r.pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.Layout(r.b.Size())
	// Si ha cambiado la apariencia —el tema, el color o la forma—, el montaje tiene que
	// volver a colocar el marco y la hoja: es un contenedor, y a un contenedor Fyne no
	// le avisa de un cambio de tema. Se apunta ANTES de refrescarlo, que su refresco
	// vuelve a pasar por aquí.
	if ahora := aparienciaDeAhora(); r.b.montado != nil && ahora != r.b.pintada {
		r.b.pintada = ahora
		r.b.montado.Refresh()
	}
}

// montaje es el reparto de `Montar`: la barra ocupa su alto arriba y el contenido se
// lleva el resto. Los objetos van en orden de PINTADO y no en orden visual: el marco y
// el papel de la hoja, el contenido, las máscaras y la sombra de la hoja, y la barra.
type montaje struct {
	marco            *marco
	superior         *canvas.Rectangle    // el área segura sobre la barra de Carril
	laterales        [2]*canvas.Rectangle // bordes seguros del marco o de la cabecera
	contenido        int                  // dónde va el contenido en los objetos
	aSangre          bool
	barra            *BarraSuite
	baseSegura       *canvas.Rectangle
	esquinaSuperior  *canvas.Rectangle
	cuerpoSeguro     [3]*FondoSuite // izquierda, derecha y pie, sin solaparse
	navegacionSegura [2]*canvas.Rectangle
	// lateral e inferior son la navegación de un conjunto (ConNavegacion): el carril a la
	// izquierda en ancho y las pestañas abajo en el teléfono. nil en una app suelta.
	lateral, inferior fyne.CanvasObject
}

var _ fyne.Layout = (*montaje)(nil)

func (m *montaje) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) <= m.contenido {
		return
	}
	contenido, barra := objs[m.contenido], objs[len(objs)-1]
	a := armazonEn(contenido)
	if a != nil {
		a.suite = m.barra
	}
	cabeceraLimpia := m.barra.cabeceraMovilLimpia && t.Width > 0 && t.Width < Estrecho
	conApp := cabeceraLimpia && a.tieneBarraMovil()
	cambioLimpia := m.barra.enCabeceraLimpia != cabeceraLimpia || m.barra.cabeceraConApp != conApp
	m.barra.enCabeceraLimpia, m.barra.cabeceraConApp = cabeceraLimpia, conApp
	if cabeceraLimpia {
		altoContenido := float32(0)
		if !conApp {
			altoContenido = AltoBarraMovilCircular
		}
		izq, abajo := m.colocarNavegacion(t, altoContenido)
		pos, tam := fyne.NewPos(izq, altoContenido), fyne.NewSize(max(t.Width-izq, 0), max(t.Height-altoContenido-abajo, 0))
		if conApp {
			anchoControles := m.barra.anchoControlesMovilLimpia()
			barra.Move(fyne.NewPos(max(t.Width-anchoControles, 0), 0))
			barra.Resize(fyne.NewSize(anchoControles, AltoBarraMovilCircular))
		} else {
			barra.Move(fyne.NewPos(0, 0))
			barra.Resize(fyne.NewSize(t.Width, AltoBarraMovilCircular))
		}
		if cambioLimpia {
			m.barra.Refresh()
		}
		m.marco.esconder()
		m.colocarFondoSeguro(barra, t)
		contenido.Move(pos)
		contenido.Resize(tam)
		return
	}
	alto := barra.MinSize().Height
	// Lo que ocupa la navegación de un conjunto a la izquierda y abajo; en una app
	// suelta, nada.
	izq, abajo := m.colocarNavegacion(t, alto)
	pos, tam := fyne.NewPos(izq, alto), fyne.NewSize(max(t.Width-izq, 0), max(t.Height-alto-abajo, 0))
	// En móvil la barra de la suite muestra buscador y selector directamente; el armazón
	// conserva su propia barra móvil debajo sin solaparse con la de la suite.
	if m.barra.barraApp || cambioLimpia {
		m.barra.barraApp = false
		m.barra.Refresh()
	}
	barra.Move(fyne.NewPos(0, 0))
	barra.Resize(fyne.NewSize(t.Width, alto))
	// En Carril no hay marco. Con armazón la hoja es suya, pero el montaje sigue
	// pintando el fondo exterior: iOS deja las áreas seguras fuera del contenido.
	if !tema.EsMarco() || a != nil {
		m.marco.esconder()
		m.colocarFondoSeguro(barra, t)
		contenido.Move(pos)
		contenido.Resize(tam)
		return
	}
	// Sin menú a su izquierda, la hoja se separa de los tres bordes (el de arriba es la
	// barra, que es parte del marco). A sangre —los editores, y cualquiera por debajo
	// de 768— ocupa todo y conserva las cuatro esquinas.
	aSangre := m.aSangre || t.Width < Estrecho
	hojaPos, hojaTam := pos, tam
	if !aSangre {
		// Con el carril de un conjunto a la izquierda, la hoja empieza en su borde: el
		// carril es parte del marco, como el de un armazón (`colocarMarco`).
		separa := tema.Forma("sheet-gap")
		izquierda := separa
		if izq > 0 {
			izquierda = 0
		}
		hojaPos.X += izquierda
		hojaTam = fyne.NewSize(max(tam.Width-izquierda-separa, 0), max(tam.Height-separa, 0))
	}
	// El marco va de lado a lado bajo la barra, también detrás del carril.
	origen, total := fyne.NewPos(0, alto), fyne.NewSize(t.Width, max(t.Height-alto, 0))
	m.marco.colocar(origen, total, hojaPos, hojaTam, aSangre, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	m.colocarFondoSeguro(barra, t)
	contenido.Move(hojaPos)
	contenido.Resize(hojaTam)
}

// colocarNavegacion pone la navegación de un conjunto: el carril (`lateral`) bajo la
// barra desde 768 de ancho y las pestañas (`inferior`) abajo por debajo. Devuelve lo que
// ocupan a la izquierda y abajo.
func (m *montaje) colocarNavegacion(t fyne.Size, alto float32) (izq, abajo float32) {
	estrecha := t.Width < Estrecho
	if l := m.lateral; l != nil {
		esconder(l, estrecha)
		if !estrecha {
			izq = l.MinSize().Width
			l.Move(fyne.NewPos(0, alto))
			l.Resize(fyne.NewSize(izq, max(t.Height-alto, 0)))
		}
	}
	if i := m.inferior; i != nil {
		esconder(i, !estrecha)
		if estrecha {
			abajo = i.MinSize().Height
			i.Move(fyne.NewPos(0, max(t.Height-abajo, 0)))
			i.Resize(fyne.NewSize(t.Width, abajo))
		}
	}
	return izq, abajo
}

func (m *montaje) colocarFondoSeguro(barra fyne.CanvasObject, t fyne.Size) {
	pos, total := fyne.NewPos(0, 0), t
	if c := lienzoDe(barra); EsTactil() && c != nil {
		// Instala el retorno compartido también cuando no se abrió aún ningún
		// diálogo o cajón y el driver entregaría Atrás directamente al sistema.
		asegurarTeclas(c)
		pos, _ = c.InteractiveArea()
		total = c.Size()
	}
	m.colocarFondo(t, pos, total)
}

// colocarFondo prolonga solo la pintura fuera del área segura, sin mover ningún
// control. El degradado conserva el ancho de las barras; los márgenes laterales
// prolongan sus extremos para que también encaje al girar el teléfono.
func (m *montaje) colocarFondo(t fyne.Size, segura fyne.Position, total fyne.Size) {
	m.superior.Hide()
	m.baseSegura.Hide()
	m.esquinaSuperior.Hide()
	for _, o := range m.cuerpoSeguro {
		o.Hide()
	}
	for _, o := range m.navegacionSegura {
		o.Hide()
	}
	for _, o := range m.laterales {
		o.Hide()
	}
	if !tema.EsMarco() || m.barra.enCabeceraLimpia {
		m.marco.fondo.esconder()
		m.colocarFondoCarril(t, segura, total)
		return
	}
	f := m.marco.fondo
	f.pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	f.colocar(fyne.NewPos(0, -segura.Y), fyne.NewSize(t.Width, total.Height))
	for i, lado := range []struct {
		x, ancho float32
		color    color.NRGBA
	}{{-segura.X, segura.X, f.desde}, {t.Width, max(total.Width-segura.X-t.Width, 0), f.hasta}} {
		o := m.laterales[i]
		o.FillColor = lado.color
		o.Move(fyne.NewPos(lado.x, -segura.Y))
		o.Resize(fyne.NewSize(lado.ancho, total.Height))
		esconder(o, lado.ancho <= 0)
		o.Refresh()
	}
}

func (m *montaje) colocarFondoCarril(t fyne.Size, segura fyne.Position, total fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// La misma base opaca que el canvas, también bajo la cabecera, y el lienzo de la
	// suite prolongado en los insets: la hoja conserva su pintura.
	ponerFondoSeguro(m.baseSegura, fyne.NewPos(-segura.X, -segura.Y), total, tema.Color("bg", v))
	alto := m.barra.MinSize().Height
	if m.barra.enCabeceraLimpia {
		alto = AltoBarraMovilCircular
	}
	derecha, pie := max(total.Width-segura.X-t.Width, 0), max(total.Height-segura.Y-t.Height, 0)
	referencia := fyne.NewSize(t.Width, max(t.Height-alto, 0))
	for i, zona := range []struct {
		pos fyne.Position
		tam fyne.Size
	}{
		{fyne.NewPos(-segura.X, alto), fyne.NewSize(segura.X, referencia.Height+pie)},
		{fyne.NewPos(t.Width, alto), fyne.NewSize(derecha, referencia.Height+pie)},
		{fyne.NewPos(0, t.Height), fyne.NewSize(t.Width, pie)},
	} {
		f := m.cuerpoSeguro[i]
		f.PonerVariante(v)
		f.Move(zona.pos)
		f.Resize(zona.tam)
		esconder(f, zona.tam.Width <= 0 || zona.tam.Height <= 0)
		f.Refresh()
	}
	m.colocarCabeceraSegura(t, segura, total, alto, v)
	m.colocarNavegacionSegura(t, segura, referencia.Height+pie, pie, alto, v)
}

func ponerFondoSeguro(o *canvas.Rectangle, pos fyne.Position, tam fyne.Size, tinta color.NRGBA) {
	o.FillColor = tinta
	o.Move(pos)
	o.Resize(tam)
	esconder(o, tam.Width <= 0 || tam.Height <= 0)
	o.Refresh()
}

func (m *montaje) colocarCabeceraSegura(t fyne.Size, segura fyne.Position, total fyne.Size, alto float32, v tema.Variante) {
	if m.barra.enCabeceraLimpia {
		sup := tema.Color("surface", v)
		ponerFondoSeguro(m.superior, fyne.NewPos(-segura.X, -segura.Y), fyne.NewSize(total.Width, segura.Y), sup)
		ponerFondoSeguro(m.laterales[0], fyne.NewPos(-segura.X, 0), fyne.NewSize(segura.X, alto), sup)
		ponerFondoSeguro(m.laterales[1], fyne.NewPos(t.Width, 0), fyne.NewSize(max(total.Width-segura.X-t.Width, 0), alto), sup)
		return
	}
	fondo := tema.Color(tokenFondoBarra(barraDeCarril(t.Width)), v)
	marca := tema.Color(fondoEsquina, v)
	esquina := float32(0)
	if !barraDeCarril(t.Width) {
		conNombre := !m.barra.marcaEnBarra && t.Width >= CorteNombreMarca
		anchoMarca := medidaMarcaBarra(m.barra.marca.producto, conNombre, m.barra.marcaEnBarra).Width
		esquina = min(m.barra.anchoEsquinaPintada(t.Width, anchoMarca), t.Width)
		ponerFondoSeguro(m.esquinaSuperior, fyne.NewPos(-segura.X, -segura.Y), fyne.NewSize(segura.X+esquina, segura.Y), marca)
	}
	x, ancho := -segura.X, total.Width
	if esquina > 0 {
		x, ancho = esquina, max(total.Width-segura.X-esquina, 0)
	}
	ponerFondoSeguro(m.superior, fyne.NewPos(x, -segura.Y), fyne.NewSize(ancho, segura.Y), fondo)
	ponerFondoSeguro(m.laterales[0], fyne.NewPos(-segura.X, 0), fyne.NewSize(segura.X, alto), marca)
	ponerFondoSeguro(m.laterales[1], fyne.NewPos(t.Width, 0), fyne.NewSize(max(total.Width-segura.X-t.Width, 0), alto), fondo)
}

func (m *montaje) colocarNavegacionSegura(t fyne.Size, segura fyne.Position, altoCuerpo, pie, altoBarra float32, v tema.Variante) {
	if t.Width < Estrecho {
		return
	}
	ancho, token := float32(0), fondoEsquina
	a := armazonEn(ContenidoMontado(m.barra.montado))
	switch {
	case m.lateral != nil: // el carril de un conjunto va pegado al borde, delante del armazón
		ancho, token = m.lateral.MinSize().Width, "rail"
	case a == nil:
		return
	case a.Carril != nil:
		ancho, token = a.Carril.MinSize().Width, "rail"
	case a.Menu != nil:
		ancho = a.Menu.MinSize().Width
	}
	if ancho <= 0 {
		return
	}
	tinta := tema.Color(token, v)
	ponerFondoSeguro(m.navegacionSegura[0], fyne.NewPos(-segura.X, altoBarra), fyne.NewSize(segura.X, altoCuerpo), tinta)
	ponerFondoSeguro(m.navegacionSegura[1], fyne.NewPos(0, t.Height), fyne.NewSize(min(ancho, t.Width), pie), tinta)
}

func (m *montaje) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) <= m.contenido {
		return fyne.NewSize(0, 0)
	}
	c, b := objs[m.contenido].MinSize(), objs[len(objs)-1].MinSize()
	return fyne.NewSize(max(c.Width, b.Width), c.Height+b.Height)
}

// ---- el botón del avatar ----

// botonAvatar es el disparador del menú de cuenta: el avatar dentro de un botón del
// cromo. No es un `BotonIcono` porque lo que lleva dentro no es un glifo del catálogo
// sino un `Avatar`, con sus iniciales y su punto de presencia.
type botonAvatar struct {
	pulsable

	avatar *Avatar
	// estaAbierto dice si el menú que cuelga del botón está puesto, para teñirlo
	// mientras tanto (`aria-expanded ? 'bg-chrome-hover' : ''`).
	estaAbierto func() bool
	// carril: el botón va sobre la barra de color (la estrecha) y su velo y su foco son
	// los del carril. Lo pone la barra.
	carril bool
	// circular: el botón va dentro del aro circular de la cabecera móvil limpia, y
	// disco es ese aro, donde se pinta su estado (ver pintarDiscoCircular).
	circular bool
	disco    *canvas.Rectangle
	// entrada: es la entrada a la suite de la cara de la app del teléfono, con su propio
	// nombre (`ui.suiteOpen`). Lo pone la barra, y mientras tanto la ficha no lo pisa.
	entrada bool
}

var (
	_ fyne.Widget       = (*botonAvatar)(nil)
	_ fyne.Tappable     = (*botonAvatar)(nil)
	_ fyne.Focusable    = (*botonAvatar)(nil)
	_ desktop.Hoverable = (*botonAvatar)(nil)
)

func nuevoBotonAvatar(nombre, rotulo string, alPulsar func()) *botonAvatar {
	// `xs` (24) y no `sm` (32): el botón mide 31,5, así que el avatar grande lo
	// desbordaba medio píxel. Lo dice AccountMenu.tsx con su medida.
	av := NuevoAvatar(nombre).Con(AvatarXS)
	av.Redondo = true
	b := &botonAvatar{avatar: av}
	b.Nombre = rotulo
	b.AlPulsar = alPulsar
	// SU PISTA, como la campana: el `TopBarButton` de AccountMenu.tsx la lleva debajo
	// (la barra está arriba del todo). Era el único control de la barra que no decía
	// qué era al pasar el ratón o al llegar con el tabulador, en la web y aquí. Va en
	// una caja de lado cero dentro del botón, como la de serie de `BotonIcono`: el
	// puntero no la encuentra nunca y el `:hover` sigue siendo del botón.
	b.pista = NuevaPista(rotulo, canvas.NewRectangle(color.NRGBA{}))
	b.pista.ancla, b.pista.Abajo = b.Size, true
	b.ExtendBaseWidget(b)
	return b
}

// abierto dice si el menú de la cuenta está puesto (`aria-expanded`).
func (b *botonAvatar) abierto() bool { return b.estaAbierto != nil && b.estaAbierto() }

// pintarDisco pone en su disco el estado del botón circular: encima, o abierto o apretado.
func (b *botonAvatar) pintarDisco(v tema.Variante) {
	pintarDiscoCircular(b.disco, v, b.Encima(), b.pulsado || b.abierto())
}

// alDia pone la pista al día antes de abrirla: dice el nombre del botón de ahora —la
// cuenta de quién es, o la entrada a la suite en el teléfono— y sale por el portal de la
// pantalla en la que está, que la pinta por encima del contenido.
func (b *botonAvatar) alDia() {
	if p := b.pista; p != nil && !p.Abierta() {
		p.Rotulo = b.Nombre
		p.Portal = portalDePistas(b)
	}
}

// MouseIn es `:hover`, con la pista al día.
func (b *botonAvatar) MouseIn(e *desktop.MouseEvent) {
	b.alDia()
	b.pulsable.MouseIn(e)
}

// FocusGained enciende el anillo y abre la pista al día.
func (b *botonAvatar) FocusGained() {
	b.alDia()
	b.pulsable.FocusGained()
}

func (b *botonAvatar) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	lado := LadoControlBarra()
	return fyne.NewSize(lado, lado)
}

func (b *botonAvatar) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonAvatarRenderer{
		b:    b,
		aro:  NuevoAroCon("chrome-focus", tema.RadioMD, SinHueco, v).Abierto(), // transparente en reposo
		caja: NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioMD),
		// El aro del disco sobre la barra de color (`sytue-aro-carril` en AccountMenu.tsx).
		anillo: canvas.NewRectangle(color.NRGBA{}),
	}
	r.objetos = append(r.aro.Antes(r.caja.Objetos()...), r.anillo, b.avatar)
	if b.pista != nil {
		// La última: la burbuja se pinta encima del disco (sin portal, en los guardianes).
		b.pista.Move(fyne.NewPos(0, 0))
		b.pista.Resize(fyne.NewSize(0, 0))
		r.objetos = append(r.objetos, b.pista)
	}
	r.Refresh()
	return r
}

type botonAvatarRenderer struct {
	b       *botonAvatar
	aro     *Aro
	caja    *Caja
	anillo  *canvas.Rectangle
	objetos []fyne.CanvasObject
}

func (r *botonAvatarRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonAvatarRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonAvatarRenderer) Destroy()                     {}

func (r *botonAvatarRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	a := MedidaAvatar(AvatarXS)
	r.b.avatar.Move(fyne.NewPos((t.Width-a.Width)/2, (t.Height-a.Height)/2))
	r.b.avatar.Resize(a)
	r.anillo.Move(r.b.avatar.Position().SubtractXY(AroCarril, AroCarril))
	r.anillo.Resize(a.AddWidthHeight(2*AroCarril, 2*AroCarril))
	r.anillo.CornerRadius = a.Height/2 + AroCarril
}

func (r *botonAvatarRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	velo, aro := "chrome-hover", "chrome-focus"
	if r.b.carril {
		velo, aro = "sidebar-hover-bg", "sidebar-focus"
	}
	// `rounded-control`, como los demás botones de la barra: de la forma.
	radio := tema.Forma("radius-control")
	fondo := color.NRGBA{}
	switch {
	case r.b.circular:
		// Sobre la superficie y no sobre el cromo: el anillo es el de la hoja y el
		// estado va en el disco (`claseBotonCircular` de BarraMovil.tsx).
		radio, aro = LadoControlBarra()/2, "focus-ring"
		r.b.pintarDisco(v)
	case r.b.Encima() || r.b.pulsado || r.b.abierto():
		fondo = tema.Color(velo, v)
	}
	r.caja.CambiarRadio(radio)
	r.aro.CambiarRadio(radio)
	r.caja.Pintar(fondo, color.NRGBA{})
	r.aro.CambiarToken(aro)
	r.aro.Pintar(v)
	r.anillo.FillColor = tema.Color("sidebar-fg", v)
	esconder(r.anillo, !r.b.carril)
	r.anillo.Refresh()
	r.aro.Ver(r.b.Enfocado())
	r.b.avatar.Refresh()
	r.Layout(r.b.Size())
}

// ---- la marca de la app ----

// Medidas de la marca: el disparador del selector de aplicaciones de la web
// (AppSwitcher.tsx) SIN el selector. `pl-1`, la marca de 28, `gap-1.5`, el nombre en
// `text-sm font-semibold` y `pr-1.5`. El galón no está porque no hay nada que abrir.
const (
	RellenoMarcaIzq = 1 * 0.25 * tema.Rem   // pl-1
	RellenoMarcaDer = 1.5 * 0.25 * tema.Rem // pr-1.5
	HuecoMarca      = 1.5 * 0.25 * tema.Rem // gap-1.5
	// HuecoGalonMarca es el hueco entre la marca (o su nombre) y el galón selector.
	HuecoGalonMarca = 0.5 * 0.25 * tema.Rem
	// TamGalonMarca es el lado del galón discreto cuando la marca abre el selector.
	TamGalonMarca = iconos.TallaXS
	// CorteNombreMarca es el `max-sm:hidden` del nombre: `sm:` mide la VENTANA, y con
	// el rem de 16 de las consultas de medio son 640 px.
	CorteNombreMarca float32 = 640
)

// MedidaMarcaBarra es lo que ocupa la marca, con su nombre o sin él. De alto, la fila
// de los controles.
func MedidaMarcaBarra(p iconos.Producto, conNombre bool) fyne.Size {
	return medidaMarcaBarra(p, conNombre, false)
}

func medidaMarcaBarra(p iconos.Producto, conNombre, conGalon bool) fyne.Size {
	ancho := RellenoMarcaIzq + iconos.MarcaMD + RellenoMarcaDer
	if conNombre {
		ancho += HuecoMarca + Medir(p.NombreCorto(), tema.TextoSM, SemiNegrita).Width
	}
	if conGalon {
		ancho += HuecoGalonMarca + TamGalonMarca
	}
	return fyne.NewSize(ancho, LadoControlBarra())
}

// marcaBarra es la marca del producto y su nombre corto («Mail»), sin «Sytue» delante
// porque ya lo dice la marca de al lado. No se pulsa: es identidad, no navegación.
type marcaBarra struct {
	widget.BaseWidget
	producto  iconos.Producto
	conNombre bool
	conGalon  bool
	circular  bool
}

var (
	_ fyne.Widget     = (*marcaBarra)(nil)
	_ fyne.Accessible = (*marcaBarra)(nil)
)

func nuevaMarcaBarra(p iconos.Producto) *marcaBarra {
	m := &marcaBarra{producto: p, conNombre: true}
	m.ExtendBaseWidget(m)
	return m
}

// AccessibilityLabel es la marca con su prefijo, «Sytue Mail», que es lo que se lee
// aunque el nombre no quepa a la vista.
func (m *marcaBarra) AccessibilityLabel() string { return m.producto.Nombre() }

// AccessibilityRole: se lee, no se pulsa.
func (m *marcaBarra) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

func (m *marcaBarra) MinSize() fyne.Size {
	m.ExtendBaseWidget(m)
	if m.circular {
		return fyne.NewSize(discoCuentaMovil, discoCuentaMovil)
	}
	return medidaMarcaBarra(m.producto, m.conNombre, m.conGalon)
}

func (m *marcaBarra) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &marcaBarraRenderer{
		m:        m,
		placa:    canvas.NewRectangle(color.NRGBA{}),
		dibujo:   iconos.Marca(m.producto, iconos.MarcaMD, v),
		nombre:   Texto(m.producto.NombreCorto(), tema.TextoSM, SemiNegrita, tema.Color("sidebar-fg", v)),
		galon:    iconos.Trazo(iconos.ChevronAbajo, TamGalonMarca, "sidebar-fg", v),
		producto: m.producto,
	}
	r.placa.CornerRadius = tema.RadioMD
	r.Refresh()
	return r
}

// RebordePlacaMarca es el `p-0.5` de la placa blanca de la marca.
const RebordePlacaMarca = 0.5 * 0.25 * tema.Rem

type marcaBarraRenderer struct {
	m *marcaBarra
	// placa es la placa BLANCA redondeada sobre la que va la tesela del producto cuando
	// el color de la suite es «el de cada app»: el carril es entonces del color de la
	// propia tesela —la de Mail, roja sobre rojo— y sin placa se funde con él. Es lo que
	// la web hace con el logo de una organización (`rounded-md bg-white p-0.5`).
	placa  *canvas.Rectangle
	dibujo *iconos.Dibujo
	nombre *canvas.Text
	galon  *iconos.Dibujo
	// producto es el del dibujo: en un conjunto la barra cambia de producto
	// (CambiarProducto) y la marca se vuelve a dibujar.
	producto iconos.Producto
}

func (r *marcaBarraRenderer) MinSize() fyne.Size { return r.m.MinSize() }
func (r *marcaBarraRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.placa, r.dibujo.Objeto(), r.nombre, r.galon.Objeto()}
}
func (r *marcaBarraRenderer) Destroy() {}

// Layout centra la marca, el nombre y el galón en la fila (`items-center`).
func (r *marcaBarraRenderer) Layout(t fyne.Size) {
	if r.m.circular {
		r.dibujo.Colocar((t.Width-tamMarcaCircular)/2, (t.Height-tamMarcaCircular)/2, tamMarcaCircular)
		return
	}
	lado := iconos.MarcaMD + 2*RebordePlacaMarca
	r.placa.Move(fyne.NewPos(RellenoMarcaIzq-RebordePlacaMarca, (t.Height-lado)/2))
	r.placa.Resize(fyne.NewSize(lado, lado))
	r.dibujo.Colocar(RellenoMarcaIzq, (t.Height-iconos.MarcaMD)/2, iconos.MarcaMD)
	x := RellenoMarcaIzq + iconos.MarcaMD
	if r.m.conNombre {
		x += HuecoMarca
		ColocarTexto(r.nombre, tema.TextoSM, x, (t.Height-tema.TextoSM.Linea)/2)
		x += Medir(r.m.producto.NombreCorto(), tema.TextoSM, SemiNegrita).Width
	}
	if r.m.conGalon {
		r.galon.Colocar(x+HuecoGalonMarca, (t.Height-TamGalonMarca)/2, TamGalonMarca)
	}
}

// Refresh sigue al tema: el anillo de la tesela solo se enciende en oscuro.
func (r *marcaBarraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.producto != r.m.producto {
		r.producto = r.m.producto
		r.dibujo = iconos.Marca(r.producto, iconos.MarcaMD, v)
		r.nombre.Text = r.producto.NombreCorto()
	}
	r.dibujo.TenirCon(tema.Color("product-tile-ring", v))
	r.placa.FillColor = tema.Color("neutral-0", v)
	r.placa.Hidden = r.m.circular || tema.ColorElegido() != tokens.ColorDeCadaApp
	r.placa.Refresh()
	// Sobre la esquina de marca, que es carril: `text-sidebar-fg`.
	r.nombre.Color = tema.Color("sidebar-fg", v)
	r.nombre.Hidden = r.m.circular || !r.m.conNombre
	r.nombre.Refresh()
	r.galon.Tenir("sidebar-fg", v)
	r.galon.Ver(!r.m.circular && r.m.conGalon)
	r.Layout(r.m.Size())
}
