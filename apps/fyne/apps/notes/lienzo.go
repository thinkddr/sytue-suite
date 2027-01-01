// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"image"
	"image/color"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Paridad web: apps/frontend/apps/notes/src/components/NoteCanvas.tsx.

// EL LIENZO: donde viven las notas de un cuaderno, en la disposición que ese cuaderno
// tenga —libre, columnas, lista o árbol—.
//
// Las cuatro comparten tipo porque comparten todo lo que cuesta: cargar, filtrar,
// descifrar, seleccionar. Lo único que cambia es DÓNDE se pinta cada tarjeta, y eso son
// las quince líneas de `reparto`. Es la misma decisión de la web, literal.
//
// Medidas, de la hoja:
//
//	lista      `grid gap-2.5 p-4`, y `mx-auto max-w-3xl` salvo en árbol
//	columnas   `grid grid-cols-3 items-start gap-3 p-4`, columnas con `gap-2.5`
//	libre      `relative min-h-full p-4`, cada nota en su (x, y) y con su ancho
const (
	// MargenLienzo es `p-4`, HuecoLista es `gap-2.5` y HuecoColumnas es `gap-3`.
	MargenLienzo  = 4 * 0.25 * tema.Rem
	HuecoLista    = 2.5 * 0.25 * tema.Rem
	HuecoColumnas = 3 * 0.25 * tema.Rem
	// La columna exterior mide 46 rem con sus 3 rem de margen horizontal.
	AnchoLectura = 43 * tema.Rem
)

// Lienzo es el panel principal del cuaderno abierto.
type Lienzo struct {
	tr *i18n.Translator

	// AnchoVentana decide el `px-4 sm:px-6` de la columna del día; 0 es escritorio.
	AnchoVentana float32

	Cuaderno Cuaderno
	Notas    []Nota
	// Recordatorios son los míos, por nota; AlRecordatorio abre el diálogo.
	Recordatorios  map[string]api.NoteReminder
	AlRecordatorio func(Nota)
	Fase           Fase
	// Seleccionada es el ID de la nota con el anillo.
	Seleccionada string
	// Bloqueado es el cuaderno cifrado y cerrado; SinRed y SoloLectura apagan lo que
	// escribe.
	Bloqueado   bool
	SoloLectura bool
	// SinMenu quita el «…» de las tarjetas sin apagar la escritura: una nota que me han
	// compartido con edición (`sinMenu` de NoteCard.tsx).
	SinMenu bool
	// Llenar es la vista de árbol: UNA nota a todo el panel.
	Llenar bool
	// Tamano es por cuánto se multiplica la letra del cuerpo (tamano_texto.go); 0, tal cual.
	Tamano float32
	// Renombrando es la nota cuyo título se está cambiando, y CampoTitulo su campo, que
	// sobrevive a los repintados con el foco y lo escrito.
	Renombrando string
	CampoTitulo *CampoEnLinea
	// Editando es la nota abierta en el editor, y Editor el editor, que sobrevive a los
	// repintados con el foco, el cursor y lo escrito.
	Editando string
	Editor   *EditorNota
	// Ancha es la nota que se escribe, ensanchada (`ancha` de NoteCard.tsx); se olvida
	// al cerrar el editor.
	Ancha bool

	AlSeleccionar func(string)
	AlMantener    func(string)
	AlMarcar      func(Nota, bool)
	// AlConvertir hace tarea una línea de texto al pulsar su raya.
	AlConvertir func(Nota)
	// AlPlegarLista pliega el elemento de lista i de una nota (plegar.go) y Previa da la
	// ficha de un enlace a otra nota (previa.go).
	AlPlegarLista  func(Nota, int)
	AlMarcarTarea  func(Nota, int, bool)
	AlCambiarAlto  func()
	Previa         func(href string, listo func()) (VistaPrevia, bool)
	portal         *portal
	AlMenuNota     func(Nota, fyne.CanvasObject)
	AlCrearPrimera func()
	// AlQuitarFiltro está puesto cuando HAY notas pero el filtro las oculta todas: el
	// vacío dice «ninguna nota coincide» y ofrece quitarlo, en vez de fingir que el
	// cuaderno está vacío (`onQuitarFiltro` de NoteCanvas).
	AlQuitarFiltro  func()
	AlReintentar    func()
	AlTecla         func(rune)
	AlTeclaEspecial func(*fyne.KeyEvent)
	AlRenombrar     func(Nota)
	AlEditar        func(Nota)
	AlEnlace        func(href string)
	// AlImagen, AlCopiarCodigo y AlTitulo son los de Tarjeta (lectura.go). Indice es la nota
	// con el índice abierto, y AlIndice y AlAncho, sus botones en la hoja.
	AlImagen       func(img image.Image, alt string)
	AlCopiarCodigo func(codigo string)
	AlTitulo       func(slug string)
	Indice         string
	// AlCopiarTitulo, AlEstado y FiltroEstado son los de Tarjeta.
	AlCopiarTitulo func(Nota, string)
	AlEstado       func(estado string)
	FiltroEstado   string
	AlIndice       func(id string)
	AlAncho        func(Nota)
	AlEnsanchar    func()
	Imagen         func(url string) imagenRemota
	Documento      func(id string) docRemoto
	// ImagenAdjunta es la imagen que una nota de imagen lleva dentro (Sytue Office,
	// N-06). Nil: no se busca.
	ImagenAdjunta func(Adjunto) imagenRemota
	// SinBajar: la imagen de una dirección no se pide sola (Sytue Office); la tarjeta
	// ofrece CargarImagen, si lo hay, y CargandoImagen dice si ya se está bajando.
	SinBajar       bool
	CargarImagen   func(Nota)
	CargandoImagen func(id string) bool
	// vivas son las tarjetas del último repintado, por nota: a las que llevar la vista.
	// previas son las del repintado anterior mientras se reparte el nuevo: una tarjeta
	// cuya nota y forma no han cambiado (`claveTarjeta`) se REUTILIZA, con su renderer,
	// su prosa ya maquetada y sus medidas, en vez de rehacerse.
	vivas   map[string]*Tarjeta
	previas map[string]*Tarjeta
	// reenfoque es la tarjeta del repintado anterior que tenía el foco y la que la
	// sustituye en este, para pasárselo (devolverFoco).
	reenfoque [2]*Tarjeta
	// libre es el contenedor del lienzo libre del último repintado (nil en las demás
	// vistas). Su orden es el de dibujo: la tarjeta de más atrás es la que se ve encima
	// (y `alFrente` lleva ahí la que se arrastra). Ver tarjetasDeArribaAbajo.
	libre          *fyne.Container
	columnas       []fyne.CanvasObject
	marcasColumnas []*canvas.Rectangle
	// desplazador es el del lienzo (lo pone la Pantalla): con él, las columnas y la lista
	// cuelgan solo las tarjetas que se ven (virtual.go). virtuales son esas columnas, las
	// del último repintado, y anchos el de cada una la última vez que se colocó.
	desplazador *container.Scroll
	// pulsado es la letra sobre la que se ha pulsado, mientras se abre el editor por ello.
	pulsado   *Pos
	virtuales []*columnaVirtual
	anchos    map[claveColumna]float32
	// AlMoverLibre es soltar una nota arrastrada en el lienzo libre, en su nuevo (x, y).
	AlMoverLibre       func(Nota, fyne.Position)
	AlArrastrarNota    func(Nota, fyne.Position)
	AlSoltarNota       func(Nota, fyne.Position)
	AlCancelarArrastre func()
	// AlSoltarEnDia es soltar el asa de una nota del diario, con el puntero en
	// coordenadas absolutas: sobre un día de la barra de semana, se mueve allí.
	AlSoltarEnDia   func(Nota, fyne.Position)
	AlDescargar     func(Adjunto)
	AlQuitarAdjunto func(Nota, Adjunto)
}

// pagina es el desplazador del lienzo, o nil si no lo tiene.
func (l *Lienzo) pagina() fyne.Scrollable {
	if l.desplazador == nil {
		return nil
	}
	return l.desplazador
}

// NuevoLienzo crea el lienzo vacío.
func NuevoLienzo(tr *i18n.Translator) *Lienzo { return &Lienzo{tr: tr} }

// Objeto arma el panel en la fase en la que esté.
//
// LOS SEIS ESTADOS, cada uno con su clave de catálogo y su salida:
//
//	carga            la rueda centrada (`<Spinner size={24}>` de la web)
//	vacío            el estado vacío con «nueva nota», si se puede crear
//	error            el estado vacío con «reintentar»
//	sin conexión     lo mismo, sin botón: reintentar sin red no arregla nada
//	permiso denegado el texto de `forbidden.*` del catálogo COMÚN, sin acción
//	éxito            las notas
//
// La sesión caducada es el séptimo, y la web la distingue del error de red porque lo
// que hay que hacer es otro: volver a entrar.
func (l *Lienzo) Objeto(v tema.Variante) fyne.CanvasObject {
	t := l.tr.T
	if l.Llenar && len(l.Notas) == 0 && (l.Fase != Cargando || l.Seleccionada == "") {
		// La vista de árbol sin nota elegida. Va ANTES que las fases, como en la web
		// (`enArbol && !notaSeleccionada`): el panel de la derecha no carga nada por su
		// cuenta, enseña la nota que se elija en el árbol.
		return centrar(l.elige(v), v)
	}
	switch l.Fase {
	case Cargando:
		// La forma de lo que va a llegar, no una rueda: así no salta nada al cargar.
		return l.esqueleto()
	case Fallo:
		return centrar(l.vacio(t("error.loadFailed", nil), "", t("common.retry", nil),
			l.AlReintentar, v), v)
	case SinConexion:
		// Sin botón: reintentar sin red no arregla nada y ofrecerlo es prometer algo
		// que no se puede cumplir.
		return centrar(l.vacio(t("offline.status", nil), t("offline.description", nil),
			"", nil, v), v)
	case SinSesion:
		return centrar(l.vacio(t("error.sessionExpired", nil), t("error.signInAgain", nil),
			"", nil, v), v)
	case Prohibida:
		return centrar(l.vacio(t("forbidden.title", nil), t("forbidden.description", nil),
			"", nil, v), v)
	case Exito:
		// Las notas: se reparten debajo del switch.
		if len(l.Notas) == 0 && l.AlQuitarFiltro != nil {
			return centrar(l.sinCoincidencias(), v)
		}
	case Vacia:
		if l.diario() {
			// Un día vacío no es un hueco que adornar: la captura está justo encima
			// (`mx-auto max-w-[51rem] px-4 py-6 sm:px-6`, una línea en `text-subtle`).
			p := ui.NuevoParrafo(t("empty.noNotes.title", nil), tema.TextoBase, ui.Normal, "text-subtle", v)
			return container.New(&acotado{ancho: AnchoLectura + 2*tema.Espacio(6)},
				container.New(ui.Margen{Izq: l.margenDiario(), Der: l.margenDiario(), Arr: tema.Espacio(4), Abj: tema.Espacio(4)}, p))
		}
		return l.vacioSinNotas(v)
	}
	return l.reparto(v)
}

// LadoIlustracion es el `size = 160` por defecto de `Illustration`: el ancho máximo al
// que la web pinta el dibujo (el SVG declara 200).
const LadoIlustracion = 160

// elige es el panel de la vista en ÁRBOL sin ninguna nota elegida: el mismo vacío que
// Mail («Selecciona una conversación») y Contacts, con la ilustración de la suite y el
// botón de crear que la frase ofrece («…o crea una nueva»). Era un panel en blanco; la
// web tenía un glifo de 40 sin botón hasta el PR #841.
func (l *Lienzo) elige(v tema.Variante) *ui.Vacio {
	t := l.tr.T
	x := ui.NuevoVacio(t("tree.pick", nil), t("tree.pickHint", nil))
	x.Ilustracion = iconos.Pintar(iconos.VacioNotas, v).A(LadoIlustracion).Objeto()
	if l.AlCrearPrimera != nil && !l.SoloLectura && !l.Bloqueado {
		b := ui.NuevoBoton(t("note.new", nil), l.AlCrearPrimera).Con(ui.Primario, ui.TallaSM)
		b.Icono = iconos.Mas
		x.Accion = b
	}
	return x
}

// vacioSinNotas es el cuaderno vacío de NoteCanvas.tsx: la ilustración de la suite, el
// botón de crear —un `<button>` suelto `bg-primary rounded-md px-3 py-1.5 text-base
// font-medium`, que NO es ninguna talla de `Button`: 29,75 de alto— y, debajo, la pista
// de soltar o pegar (`sytue-meta text-center`) con `gap-2`.
func (l *Lienzo) vacioSinNotas(v tema.Variante) fyne.CanvasObject {
	t := l.tr.T
	x := ui.NuevoVacio(t("empty.noNotes.title", nil), t("empty.noNotes.body", nil))
	x.Ilustracion = iconos.Pintar(iconos.VacioNotas, v).A(LadoIlustracion).Objeto()
	if l.SoloLectura {
		return x
	}
	if l.AlCrearPrimera != nil && !l.Bloqueado {
		rotulo := t("note.new", nil)
		b := NuevaOpcion(rotulo, lineaTok(rotulo, tema.TextoBase, ui.Medio, "on-primary", v), l.AlCrearPrimera)
		b.PX, b.PY = 3*0.25*tema.Rem, 1.5*0.25*tema.Rem
		b.Activa, b.FondoActivo, b.BordeActivo = true, tema.Color("primary", v), tema.Color("primary", v)
		x.Accion = b
	}
	pista := lineaTok(t("capture.hint", nil), tema.TextoXS, ui.Normal, "text-subtle", v)
	return container.New(&vacioConPista{v: x}, x, pista)
}

// vacioConPista coloca un estado vacío y, `gap-2` debajo, una línea centrada; los dos
// juntos en medio del panel, que es el `grid justify-items-center gap-2` de la web.
type vacioConPista struct{ v *ui.Vacio }

func (l *vacioConPista) MinSize(objs []fyne.CanvasObject) fyne.Size {
	p := objs[1].MinSize()
	return fyne.NewSize(p.Width, l.v.MedidaVacio(p.Width)+2*0.25*tema.Rem+p.Height)
}

func (l *vacioConPista) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	pista := objs[1].MinSize()
	alto := l.v.MedidaVacio(t.Width)
	y := max((t.Height-alto-2*0.25*tema.Rem-pista.Height)/2, 0)
	objs[0].Move(fyne.NewPos(0, y))
	objs[0].Resize(fyne.NewSize(t.Width, alto))
	objs[1].Move(fyne.NewPos((t.Width-pista.Width)/2, y+alto+2*0.25*tema.Rem))
	objs[1].Resize(pista)
}

// vacio arma un estado vacío con su ilustración y, si la hay, su acción.
func (l *Lienzo) vacio(titulo, cuerpo, cta string, accion func(), v tema.Variante) *ui.Vacio {
	x := ui.NuevoVacio(titulo, cuerpo)
	x.Ilustracion = Glifo(NotaD, 40, "text-subtle", v)
	if cta != "" && accion != nil {
		x.Accion = ui.NuevoBoton(cta, accion)
	}
	return x
}

// sinCoincidencias es el vacío POR EL FILTRO: el `EmptyState` con solo el título y
// «Quitar el filtro» (`Button size="sm" variant="secondary"`). Ofrecer «Nueva nota»
// aquí mentiría: el cuaderno no está vacío.
func (l *Lienzo) sinCoincidencias() *ui.Vacio {
	t := l.tr.T
	x := ui.NuevoVacio(t("filter.noMatches", nil), "")
	x.Accion = ui.NuevoBoton(t("filter.clear", nil), l.AlQuitarFiltro).Con(ui.Secundario, ui.TallaSM)
	return x
}

// reparto coloca las tarjetas según la disposición del cuaderno.
func (l *Lienzo) reparto(v tema.Variante) fyne.CanvasObject {
	l.previas, l.vivas = l.vivas, make(map[string]*Tarjeta, len(l.Notas))
	defer func() { l.previas = nil }()
	l.columnas, l.marcasColumnas, l.virtuales, l.libre = nil, nil, nil, nil
	tarjetas := make([]*Tarjeta, 0, len(l.Notas))
	var arrastrables []*Tarjeta
	// En lista, cada sublista va justo debajo de su nota y sangrada (`conSangria` de la web).
	notas, niveles := l.Notas, map[string]int(nil)
	if l.filas() {
		notas, niveles = conSangria(l.Notas)
	}
	for _, n := range notas {
		t, reusada := l.tarjetaEn(n, v)
		t.Nivel = niveles[n.ID]
		t.fuera = false
		if l.engancharArrastre(t, n, reusada) {
			arrastrables = append(arrastrables, t)
		}
		tarjetas = append(tarjetas, t)
	}
	switch l.Cuaderno.Vista {
	case Libre:
		// Cada nota donde se soltó, con su propio ancho. El lienzo CRECE con lo que
		// haya abajo del todo (`min-h-full`): con un alto fijo, una nota arrastrada al
		// fondo quedaría fuera de alcance.
		puntos := posicionesLibres(notas)
		for _, t := range tarjetas {
			t.puntoLibre = puntos[t.nota.ID]
		}
		c := container.New(&libre{}, objetosDe(tarjetas)...)
		for _, t := range arrastrables {
			t.alEmpezar = func() { alFrente(c, t) }
		}
		l.libre = c
		return c
	case Columnas:
		cols := make([]fyne.CanvasObject, NumColumnas)
		for i := range cols {
			var dentro []*Tarjeta
			for j, n := range l.Notas {
				// Una columna fuera de rango cae en la última en vez de desaparecer,
				// que es lo que hace el `Math.min(Math.max(...))` de la web.
				if min(max(n.Col, 0), NumColumnas-1) == i {
					dentro = append(dentro, tarjetas[j])
				}
			}
			// Con destino: vacía sigue siendo un sitio visible y alcanzable para el asa.
			columna := l.nuevaColumnaVirtual(claveColumna(i), HuecoLista, true, dentro)
			marca := canvas.NewRectangle(color.Transparent)
			marca.StrokeWidth, marca.StrokeColor, marca.CornerRadius = tema.AnilloFoco, tema.Color("primary", v), tema.RadioMD
			marca.Hide()
			cols[i] = container.New(pilaColumna{}, columna, marca)
			l.columnas = append(l.columnas, cols[i])
			l.marcasColumnas = append(l.marcasColumnas, marca)
		}
		// `grid-cols-1 md:grid-cols-2 lg:grid-cols-3`: en el teléfono las tres columnas
		// van una debajo de otra, y en una tableta la tercera baja a la segunda fila.
		return conMargen(container.New(&rejillaVentana{hueco: HuecoColumnas, cortes: ui.Cortes{1, 0, 2, 3, 0, 0}}, cols...))
	case Lista, VistaArbol:
	}
	if l.Llenar {
		// En árbol la nota LLENA el panel y es una HOJA, sin tarjeta ni margen alrededor
		// (`.notes-sheet`): se estira hasta abajo y, si es más larga, crece con el
		// desplazador (`min-h-full grid-rows-[minmax(min-content,1fr)]`).
		if len(tarjetas) == 1 {
			// «Ancho de lectura» (`.notes-sheet--lectura`): la hoja se estrecha a la
			// columna de lectura y se centra; sigue estirándose hasta abajo.
			if anchoLectura(notas[0].Datos) {
				return container.New(&acotado{ancho: AnchoHojaLectura}, tarjetas[0])
			}
			return tarjetas[0]
		}
		return container.New(columnaTarjetas{}, objetosDe(tarjetas)...)
	}
	if !l.filas() {
		// Un árbol que no llena el panel: tarjetas en columna, como siempre.
		return conMargen(container.New(&acotado{ancho: AnchoLectura}, l.nuevaColumnaVirtual(columnaArbol, HuecoLista, false, tarjetas)))
	}
	// Las filas, en la columna de lectura (`.notes-col`) y sangradas 8 px hacia fuera
	// (`.notes-stream -mx-2`): el glifo de cada una cae en el borde de la columna, bajo el
	// título, con `gap-1` entre filas y `pb-10`.
	filas := l.nuevaColumnaVirtual(columnaLista, tema.Espacio(1), false, tarjetas)
	margen := max(l.margenDiario()-RellenoFilaX, 0)
	return container.New(&acotado{ancho: AnchoLectura + 2*tema.Espacio(6)},
		container.New(ui.Margen{Izq: margen, Der: margen, Abj: tema.Espacio(10)}, filas))
}

// engancharArrastre pone a la tarjeta los avisos de su arrastre: en el lienzo libre se
// suelta donde se deja (y dice que es de las que suben al frente); en las columnas y en
// la lista se reordena. La reutilizada fuera del libre ya los tiene, y valen igual: no
// dependen más que de la nota, que es la misma (Lienzo.tarjetaEn).
//
// Los avisos van en funciones aparte porque capturan la nota, y eso la copia al montón:
// aquí, en cada vuelta del repintado y aunque la tarjeta se reutilizara.
func (l *Lienzo) engancharArrastre(t *Tarjeta, n Nota, reusada bool) (libre bool) {
	switch {
	case reusada && l.Cuaderno.Vista != Libre:
	case l.Cuaderno.Vista == Libre && !l.SoloLectura && !l.Bloqueado:
		l.arrastreLibre(t, n)
		return true
	case !l.Llenar && !l.SoloLectura && !l.Bloqueado && l.AlSoltarNota != nil:
		l.arrastreEnSitio(t, n)
	}
	return false
}

// arrastreLibre suelta la nota donde se deja, en el lienzo libre.
func (l *Lienzo) arrastreLibre(t *Tarjeta, n Nota) {
	t.AlSoltar = func(p fyne.Position) {
		llamar2(l.AlMoverLibre, n, fyne.NewPos(max(p.X-MargenLienzo, 0), max(p.Y-MargenLienzo, 0)))
	}
}

// arrastreEnSitio reordena la nota en su columna o en la lista.
func (l *Lienzo) arrastreEnSitio(t *Tarjeta, n Nota) {
	t.AlSoltar = func(fyne.Position) {}
	t.arrastreEnSitio = true
	t.alArrastrar = func(en fyne.Position) { llamar2(l.AlArrastrarNota, n, en) }
	t.alSoltarEn = func(en fyne.Position) { l.AlSoltarNota(n, en) }
	t.alCancelarArrastre = l.AlCancelarArrastre
}

// objetosDe son las tarjetas como objetos del lienzo.
func objetosDe(ts []*Tarjeta) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, len(ts))
	for i, t := range ts {
		out[i] = t
	}
	return out
}

// conSangria devuelve las notas en el orden en que se pintan en una lista —cada sublista
// justo debajo de su nota, respetando el orden que llega entre hermanas— y la profundidad
// de cada una. Lo que cuelga de algo que no está a la vista (filtrado, o un ciclo en los
// datos) se queda en la raíz. Es `conSangria` de client/arbol.ts.
//
// Va por índices y no copia ninguna nota hasta la lista final; sin ninguna sublista a la
// vista devuelve las mismas notas, todas en la raíz. Copiar cada nota a tres mapas eran
// ~4 MB por repintado de una lista de mil.
func conSangria(notas []Nota) ([]Nota, map[string]int) {
	porID := make(map[string]int, len(notas))
	for i, n := range notas {
		porID[n.ID] = i
	}
	sube := func(desde int, id string) bool {
		vistos := map[string]bool{}
		for actual, ok := desde, true; ok && !vistos[notas[actual].ID]; actual, ok = porID[notas[actual].Grupo] {
			if notas[actual].ID == id {
				return true
			}
			vistos[notas[actual].ID] = true
			if notas[actual].Grupo == "" {
				break
			}
		}
		return false
	}
	var hijos map[string][]int
	raices := make([]int, 0, len(notas))
	for i, n := range notas {
		if padre, ok := porID[n.Grupo]; ok && n.Grupo != "" && notas[padre].ID != n.ID && !sube(padre, n.ID) {
			if hijos == nil {
				hijos = map[string][]int{}
			}
			hijos[notas[padre].ID] = append(hijos[notas[padre].ID], i)
			continue
		}
		raices = append(raices, i)
	}
	if hijos == nil {
		return notas, nil
	}
	out := make([]Nota, 0, len(notas))
	niveles := make(map[string]int, len(notas))
	var bajar func(i, nivel int)
	bajar = func(i, nivel int) {
		out = append(out, notas[i])
		niveles[notas[i].ID] = nivel
		for _, h := range hijos[notas[i].ID] {
			bajar(h, nivel+1)
		}
	}
	for _, r := range raices {
		bajar(r, 0)
	}
	return out, niveles
}

// filas dice si las notas se pintan como FILAS: en lista, sea un día o un cuaderno
// corriente; la nota de un árbol, que llena su panel, es una hoja.
func (l *Lienzo) filas() bool { return l.Cuaderno.Vista == Lista && !l.Llenar }

// diario es la lista de un día: líneas de libreta en vez de tarjetas.
func (l *Lienzo) diario() bool { return l.Cuaderno.Crudo.DailyDate != "" && l.Cuaderno.Vista == Lista }

// margenDiario es el `px-4 sm:px-6` de la columna del día.
func (l *Lienzo) margenDiario() float32 {
	if l.AnchoVentana == 0 || l.AnchoVentana >= ui.CorteSM {
		return tema.Espacio(6)
	}
	return tema.Espacio(4)
}

func (l *Lienzo) tarjeta(n Nota) *Tarjeta {
	t, _ := l.tarjetaEn(n, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	return t
}

// tarjetaEn es la tarjeta de `n` en este repintado, y si es la del anterior reutilizada.
//
// La reutilizada se queda como estaba: misma clave y misma nota son los mismos campos, y
// sus avisos leen los del lienzo al llamarlos, que no cambian de un repintado a otro.
// Volver a ponérselos eran una docena de cierres por nota y repintado, que en un
// cuaderno de mil notas eran casi todo lo que se asignaba.
func (l *Lienzo) tarjetaEn(n Nota, v tema.Variante) (*Tarjeta, bool) {
	clave, reutilizable := l.claveDe(n, v)
	if l.vivas == nil {
		l.vivas = map[string]*Tarjeta{}
	}
	if t := l.previas[n.ID]; t != nil && reutilizable && t.reutilizable && t.clave == clave && igualNota(t.nota, n) {
		t.nota, t.insercion = n, 0
		l.vivas[n.ID] = t
		return t, true
	}
	return l.tarjetaNueva(n, clave, reutilizable), false
}

func (l *Lienzo) engancharSeleccionYRecordatorio(t *Tarjeta, n Nota) {
	if l.AlMantener != nil && !l.Bloqueado {
		t.AlMantener = func() { l.AlMantener(n.ID) }
	} else {
		t.AlMantener = nil
	}
	if r, ok := l.Recordatorios[n.ID]; ok {
		t.Recordatorio = &r
		if !l.SoloLectura && l.AlRecordatorio != nil {
			t.AlRecordatorio = func() { l.AlRecordatorio(n) }
		}
	}
}

// tarjetaNueva hace y engancha la tarjeta de `n`. Va aparte de tarjetaEn porque sus
// avisos capturan la nota, y eso la copia al montón: así solo se copia al hacerla.
func (l *Lienzo) tarjetaNueva(n Nota, clave claveTarjeta, reutilizable bool) *Tarjeta {
	t := NuevaTarjeta(l.tr, n)
	if prev := l.previas[n.ID]; prev != nil && prev.enfocado {
		l.reenfoque = [2]*Tarjeta{prev, t}
	}
	t.nota, t.clave, t.reutilizable = n, clave, reutilizable
	t.insercion = 0
	t.Diario = l.filas()
	l.vivas[n.ID] = t
	t.Seleccionada = n.ID == l.Seleccionada
	t.Bloqueada = l.Bloqueado
	// AQUÍ es donde la regla de «los documentos no se corrompen» llega a la pantalla:
	// una nota cuyo HTML no vuelve entero se abre en SOLO LECTURA, aunque haya red y
	// el cuaderno esté abierto.
	t.SoloLectura = !n.Editable(l.SoloLectura, l.Bloqueado)
	t.Llenar, t.Tamano = l.Llenar, l.Tamano
	t.SinAcciones = l.SoloLectura
	t.SinMenu = l.SinMenu
	t.AlSeleccionar = func() { llamar1(l.AlSeleccionar, n.ID) }
	l.engancharSeleccionYRecordatorio(t, n)
	t.AlMarcar = func(m bool) { llamar2(l.AlMarcar, n, m) }
	if l.AlConvertir != nil {
		t.AlConvertir = func() { l.AlConvertir(n) }
	}
	t.AlMenu = func(d fyne.CanvasObject) { llamar2(l.AlMenuNota, n, d) }
	t.AlTecla, t.AlTeclaEspecial = l.AlTecla, l.AlTeclaEspecial
	t.AlRenombrar = func() { llamar1(l.AlRenombrar, n) }
	if l.AlEditar != nil {
		t.AlEditar = func() { l.AlEditar(n) }
		t.AlEditarEn = func(q Pos) {
			l.pulsado = &q
			l.AlEditar(n)
			l.pulsado = nil
		}
	}
	t.AlEnlace, t.AlImagen, t.AlCopiarCodigo, t.AlTitulo = l.AlEnlace, l.AlImagen, l.AlCopiarCodigo, l.AlTitulo
	if l.AlCopiarTitulo != nil {
		t.AlCopiarTitulo = func(slug string) { l.AlCopiarTitulo(n, slug) }
	}
	t.AlEstado, t.FiltroEstado = l.AlEstado, l.FiltroEstado
	t.Indice = l.Indice == n.ID
	t.AlIndice = func() { llamar1(l.AlIndice, n.ID) }
	if l.AlAncho != nil && !l.SoloLectura {
		t.AlAncho = func() { l.AlAncho(n) }
	}
	t.Previa, t.portal, t.pagina = l.Previa, l.portal, l.pagina
	t.AlPlegar = func(i int) { llamar2(l.AlPlegarLista, n, i) }
	if l.AlMarcarTarea != nil {
		t.AlMarcarTarea = func(bloque int, marcada bool) { l.AlMarcarTarea(n, bloque, marcada) }
	}
	t.AlCambiarAlto = l.AlCambiarAlto
	t.AlDescargar, t.Imagen, t.Documento = l.AlDescargar, l.Imagen, l.Documento
	t.ImagenAdjunta, t.SinBajar = l.ImagenAdjunta, l.SinBajar
	// Cargarla es guardar un adjunto: no en un cuaderno de solo lectura ni cerrado. (La
	// nota de imagen no se «edita» como un texto: Editable no vale aquí.)
	if l.CargarImagen != nil && n.Tipo == "image" && !l.SoloLectura && !l.Bloqueado && !n.Cifrada {
		t.CargarImagen = func() { l.CargarImagen(n) }
		t.CargandoImagen = l.CargandoImagen != nil && l.CargandoImagen(n.ID)
	}
	t.AlQuitarAdjunto = func(a Adjunto) { llamar2(l.AlQuitarAdjunto, n, a) }
	if n.ID == l.Renombrando {
		t.Renombrar = l.CampoTitulo
	}
	if n.ID == l.Editando {
		t.Editor, t.Ancha, t.AlEnsanchar = l.Editor, l.Ancha, l.AlEnsanchar
	}
	return t
}

// claveTarjeta es lo que, además de su nota, decide las piezas de una tarjeta: si dos
// repintados dan la misma, la del anterior vale tal cual.
type claveTarjeta struct {
	v                                                        tema.Variante
	diario, seleccionada, bloqueada, soloLectura, llenar     bool
	indice, copiarTitulo, conFiltroEstado                    bool
	filtroEstado                                             string
	sinAcciones, sinMenu, alConvertir, alEditar, alRenombrar bool
	// estrecha es el corte del teléfono: al girarlo cambian los márgenes y la cabecera.
	estrecha                 bool
	arrastre                 int
	tamano                   float32
	imagenLista, imagenFallo bool
	imagen                   image.Image
	docListo, docFallo       bool
	docHTML                  string
}

// claveDe es la clave de la tarjeta de `n` en este repintado, y si se puede reutilizar:
// la que se escribe o se renombra lleva un campo vivo, y la de un recordatorio dice
// cuánto falta, que cambia solo con el reloj.
func (l *Lienzo) claveDe(n Nota, v tema.Variante) (claveTarjeta, bool) {
	c := claveTarjeta{
		v: v, diario: l.filas(),
		seleccionada: n.ID == l.Seleccionada, bloqueada: l.Bloqueado,
		soloLectura: !n.Editable(l.SoloLectura, l.Bloqueado), llenar: l.Llenar,
		indice: l.Indice == n.ID, tamano: l.Tamano, copiarTitulo: l.AlCopiarTitulo != nil,
		conFiltroEstado: l.AlEstado != nil,
		sinAcciones:     l.SoloLectura, sinMenu: l.SinMenu, alConvertir: l.AlConvertir != nil,
		alEditar: l.AlEditar != nil, alRenombrar: l.AlRenombrar != nil,
		estrecha: l.AnchoVentana > 0 && l.AnchoVentana < ui.CorteSM,
	}
	if len(n.Estados) > 0 {
		c.filtroEstado = l.FiltroEstado
	}
	switch {
	case l.Cuaderno.Vista == Libre && !l.SoloLectura && !l.Bloqueado:
		c.arrastre = 1
	case !l.Llenar && !l.SoloLectura && !l.Bloqueado && l.AlSoltarNota != nil:
		c.arrastre = 2
	}
	if n.Tipo == "image" && l.Imagen != nil && esWeb(n.URL) {
		r := l.Imagen(n.URL)
		c.imagenLista, c.imagenFallo, c.imagen = r.lista, r.err != nil, r.img
	}
	if n.Tipo == "doc" && l.Documento != nil && len(n.Enlaces) > 0 {
		r := l.Documento(n.Enlaces[0].TargetID)
		c.docListo, c.docFallo, c.docHTML = r.listo, r.err != nil, r.html
	}
	_, conRecordatorio := l.Recordatorios[n.ID]
	return c, n.ID != l.Editando && n.ID != l.Renombrando && !conRecordatorio
}

// devolverFoco pasa el foco de la tarjeta que lo tenía a la que la sustituye en este
// repintado. Enfocar una tarjeta la elige, elegirla le cambia la clave (el anillo) y el
// repintado la rehace: el foco se quedaba en la vieja, que ya no está en el árbol, y el
// gestor de foco, sin encontrarla, mandaba el tabulador al principio de la ventana. Solo
// si la vieja lo sigue teniendo: lo que haya pasado el foco a otra parte manda. La nueva
// ya nace elegida, así que enfocarla no vuelve a elegir (Tarjeta.FocusGained).
func (l *Lienzo) devolverFoco(c fyne.Canvas) {
	de, a := l.reenfoque[0], l.reenfoque[1]
	l.reenfoque = [2]*Tarjeta{}
	if de == nil || c == nil || c.Focused() != de || l.vivas[a.nota.ID] != a {
		return
	}
	ui.Enfocar(c, a)
}

// igualNota dice si dos versiones de una nota se pintan igual y escriben igual: todo
// lo de la vista y la nota tal como llegó (`Crudo`), de la que parte cada escritura. El
// documento sale del contenido, así que basta con comparar este.
func igualNota(a, b Nota) bool {
	return igualTexto(a, b) && igualSitio(a, b) && igualCrudo(a.Crudo, b.Crudo)
}

func igualTexto(a, b Nota) bool {
	return a.ID == b.ID && a.Cuaderno == b.Cuaderno && a.Tipo == b.Tipo && a.Titulo == b.Titulo &&
		a.Contenido == b.Contenido && bytes.Equal(a.Datos, b.Datos) && a.Cifrada == b.Cifrada &&
		a.Icono == b.Icono && a.URL == b.URL && slices.Equal(a.Estados, b.Estados) &&
		slices.Equal(a.Enlaces, b.Enlaces) && slices.Equal(a.Adjuntos, b.Adjuntos) &&
		a.Papelera == nil && b.Papelera == nil
}

func igualSitio(a, b Nota) bool {
	return a.Grupo == b.Grupo && a.X == b.X && a.Y == b.Y && a.Col == b.Col && a.Posicion == b.Posicion &&
		a.Ancho == b.Ancho && a.Plegada == b.Plegada && a.Marcada == b.Marcada && a.Cancelada == b.Cancelada &&
		a.Traslados == b.Traslados && a.TrasladadaDe == b.TrasladadaDe && a.Fijada == b.Fijada && a.Tocada.Equal(b.Tocada) && a.Creada.Equal(b.Creada)
}

func igualCrudo(a, b api.Note) bool {
	return a.ID == b.ID && a.OwnerSub == b.OwnerSub && a.NotebookID == b.NotebookID && a.Kind == b.Kind &&
		a.Title == b.Title && a.Content == b.Content && a.ContentCipher == b.ContentCipher &&
		bytes.Equal(a.Data, b.Data) && a.DataJSON == b.DataJSON && a.Visibility == b.Visibility &&
		slices.Equal(a.States, b.States) && slices.Equal(a.Links, b.Links) && igualCrudoSitio(a, b)
}

func igualCrudoSitio(a, b api.Note) bool {
	return a.X == b.X && a.Y == b.Y && a.Col == b.Col && a.Position == b.Position && a.Width == b.Width &&
		igualPuntero(a.GroupID, b.GroupID) && a.Collapsed == b.Collapsed && a.Checked == b.Checked &&
		igualHora(a.CheckedAt, b.CheckedAt) && igualHora(a.CancelledAt, b.CancelledAt) && a.Pinned == b.Pinned &&
		igualPuntero(a.Indexable, b.Indexable) && a.CreatedAt.Equal(b.CreatedAt) &&
		a.UpdatedAt.Equal(b.UpdatedAt) && igualPuntero(a.RepeatedInto, b.RepeatedInto)
}

func igualPuntero[T comparable](a, b *T) bool { return a == b || (a != nil && b != nil && *a == *b) }

func igualHora(a, b *time.Time) bool { return a == b || (a != nil && b != nil && a.Equal(*b)) }

// Cartel es el aviso de solo lectura de la nota abierta, o nil si no hace falta.
//
// Dice las DOS cosas por separado, que es el contrato de Diapos: qué no se dibuja
// (`NoPintado`) y si se puede guardar (`Fiel`). Un documento puede tener lo uno sin lo
// otro, y juntarlos en una sola frase perdería la mitad de la información.
func Cartel(tr *i18n.Translator, n Nota, v tema.Variante) fyne.CanvasObject {
	if n.Doc == nil || n.Cifrada {
		return nil
	}
	fiel, sinPintar := n.Doc.Fiel(), n.Doc.NoPintado()
	if fiel && len(sinPintar) == 0 {
		return nil
	}
	titulo := tr.T("public.readOnly", nil)
	var partes []string
	for _, c := range sinPintar {
		partes = append(partes, tr.T(c, nil))
	}
	descripcion := ""
	if len(partes) > 0 {
		descripcion = juntar(partes)
	}
	a := ui.NuevoAviso(ui.AvisoAdvertencia, titulo, descripcion)
	_ = v
	return a
}

// juntar une los rótulos en una línea, como el `Resumen` de Diapos.
func juntar(s []string) string {
	var out strings.Builder
	for i, x := range s {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(x)
	}
	return out.String()
}

// rejillaVentana es una `ui.Rejilla` con cortes que se resuelven AL COLOCAR contra la
// VENTANA, como una media query: redimensionar la recoloca sin esperar a un repintado.
type rejillaVentana struct {
	hueco  float32
	cortes ui.Cortes
}

func (r *rejillaVentana) rejilla(objs []fyne.CanvasObject) ui.Rejilla {
	return ui.RejillaTarjetas(anchoVentana(objs), r.hueco, r.cortes)
}

func (r *rejillaVentana) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return r.rejilla(objs).MinSize(objs)
}

func (r *rejillaVentana) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	r.rejilla(objs).Layout(objs, t)
}

// anchoVentana es el ancho del lienzo en el que están, o el de escritorio si todavía no
// están en ninguno.
func anchoVentana(objs []fyne.CanvasObject) float32 { return ventana(objs).Width }

// ventana es el tamaño de la ventana en la que están: el `vw`/`dvh` de la hoja. Fuera
// de una, el escritorio de referencia.
func ventana(objs []fyne.CanvasObject) fyne.Size {
	for _, o := range objs {
		if c := fyne.CurrentApp().Driver().CanvasForObject(o); c != nil {
			return c.Size()
		}
	}
	return fyne.NewSize(1280, 800)
}

// centrar pone un objeto en el centro del panel con el `p-6` de la web.
func centrar(o fyne.CanvasObject, _ tema.Variante) fyne.CanvasObject {
	// Un estado vacío se centra SOLO, y necesita el ancho del panel para repartir su
	// frase en `max-w-sm`: encogido a su mínimo, «Escoge una del árbol de la izquierda,
	// o crea una nueva.» salía en cuatro líneas donde la web pone una.
	if _, ok := o.(*ui.Vacio); ok {
		return o
	}
	return container.New(&centrado{margen: 6 * 0.25 * tema.Rem}, o)
}

// conMargen envuelve con el `p-4` del lienzo: `ui.Margen`.
func conMargen(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: MargenLienzo, Arr: MargenLienzo, Der: MargenLienzo, Abj: MargenLienzo}, o)
}

// centrado centra su único hijo en las dos direcciones (`grid place-items-center`).
type centrado struct{ margen float32 }

var _ fyne.Layout = (*centrado)(nil)

func (c *centrado) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+2*c.margen, m.Height+2*c.margen)
}

func (c *centrado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) == 0 {
		return
	}
	m := objs[0].MinSize()
	objs[0].Resize(m)
	objs[0].Move(fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2))
}

// acotado es `mx-auto max-w-3xl`: el hijo se queda como mucho con ese ancho y va
// centrado.
type acotado struct{ ancho float32 }

var _ fyne.Layout = (*acotado)(nil)

func (a *acotado) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	return objs[0].MinSize()
}

func (a *acotado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) == 0 {
		return
	}
	w := min(t.Width, a.ancho)
	objs[0].Move(fyne.NewPos((t.Width-w)/2, 0))
	objs[0].Resize(fyne.NewSize(w, max(objs[0].MinSize().Height, t.Height)))
}

// libre coloca cada nota en su punto (posicionesLibres) con su ancho, que es la
// disposición de corcho.
//
// La nota de cada objeto sale de su tarjeta y no del orden: la que se arrastra pasa al
// final para pintarse encima (`z-10`), y mientras se arrastra se queda donde la lleva el
// puntero aunque algo vuelva a colocar el lienzo.
type libre struct{}

var _ fyne.Layout = (*libre)(nil)

func (l *libre) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho, alto float32
	for _, o := range objs {
		t, ok := o.(*Tarjeta)
		if !ok {
			continue
		}
		x, y := t.puntoLibre.X, t.puntoLibre.Y
		m := o.MinSize()
		ancho = max(ancho, x+anchoLibre(t.nota, m.Width))
		alto = max(alto, y+m.Height)
	}
	return fyne.NewSize(ancho+2*MargenLienzo, alto+2*MargenLienzo)
}

func (l *libre) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	for _, o := range objs {
		t, ok := o.(*Tarjeta)
		if !ok {
			continue
		}
		if !t.arrastrando {
			o.Move(fyne.NewPos(MargenLienzo+t.puntoLibre.X, MargenLienzo+t.puntoLibre.Y))
		}
		o.Resize(fyne.NewSize(anchoLibre(t.nota, o.MinSize().Width), o.MinSize().Height))
	}
}

// PasoCascada es lo que baja y se aparta en el tablero libre la nota que cae donde ya
// hay otra: el mismo paso que las notas nuevas (`PASO_CASCADA` de client/libre.ts).
const PasoCascada = 28

// posicionesLibres es dónde se PINTA cada nota en el tablero libre (client/libre.ts).
// Una nota que nunca se ha colocado —creada en columnas o en lista, importada— trae
// (0, 0), y al pasar el cuaderno a libre todas caían en el mismo punto: un montón del
// que solo se veía la de arriba. La que cae donde ya hay otra baja PasoCascada a la
// derecha y abajo hasta dar con un sitio libre. Solo al pintar: lo guardado no cambia
// hasta que alguien la mueve. Va en el orden de las notas y no en el de pintado (la
// que se arrastra se pinta la última), para que arrastrar una no recoloque a las demás.
//
// Las coordenadas se acotan a cero por arriba y por la izquierda: una nota guardada con
// una posición negativa quedaría inalcanzable, y aquí no hay «deshacer» que la traiga.
func posicionesLibres(notas []Nota) map[string]fyne.Position {
	type punto struct{ x, y int }
	ocupados := make(map[punto]bool, len(notas))
	out := make(map[string]fyne.Position, len(notas))
	for _, n := range notas {
		p := punto{max(n.X, 0), max(n.Y, 0)}
		for ocupados[p] {
			p.x, p.y = p.x+PasoCascada, p.y+PasoCascada
		}
		ocupados[p] = true
		out[n.ID] = fyne.NewPos(float32(p.x), float32(p.y))
	}
	return out
}

// PuntoLibre es dónde está pintada la nota id en el tablero libre, si lo está.
// Alt+flechas parte de ahí y no de lo guardado: si no, la nota en cascada saltaría a la
// posición de la que tiene debajo.
func (l *Lienzo) PuntoLibre(id string) (fyne.Position, bool) {
	t, ok := l.vivas[id]
	if !ok || l.Cuaderno.Vista != Libre {
		return fyne.Position{}, false
	}
	return t.puntoLibre, true
}

// anchoLibre es el `note.width` guardado, o el de una tarjeta nueva si el servicio no lo da.
func anchoLibre(n Nota, minimo float32) float32 {
	if n.Ancho > 0 {
		return float32(n.Ancho)
	}
	return max(minimo, AnchoTarjetaLibre)
}

// columnaTarjetas es el `grid gap-2.5` de tarjetas: cada una con el alto que pide A SU
// ANCHO. `ui.Columna` coloca por el mínimo, y el mínimo de una tarjeta que aún no tenía
// ancho no parte ninguna línea ni sabe cuánto mide su imagen: hasta el fotograma
// siguiente (el `EnsureMinSize` del driver), su contenido se salía por debajo.
type columnaTarjetas struct{ hueco float32 }

func (c columnaTarjetas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return ui.Columna{Hueco: c.hueco}.MinSize(objs)
}

func (c columnaTarjetas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var y float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		// Una fila de una sublista entra `1.75rem` por nivel (Tarjeta.sangriaNivel).
		var x float32
		if tj, ok := o.(*Tarjeta); ok {
			x = min(tj.sangriaNivel(), t.Width/2)
		}
		alto := altoDe(o, t.Width-x)
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(t.Width-x, alto))
		y += alto + c.hueco
	}
}

// alFrente pasa un objeto al final de su contenedor, que es pintarlo encima de todos.
// tarjetasDeArribaAbajo son las tarjetas vivas con la que se ve encima primero. En el
// lienzo libre se superponen, y la que se ve es la que se dibuja después; en columnas,
// lista y árbol no se superponen y el orden da igual. Recorrer `vivas`, que es un mapa,
// daba una al azar: un fichero soltado sobre dos notas superpuestas caía a veces en la
// de debajo (y TestSoltarFicherosEnLaNotaOEnElCuaderno fallaba de vez en cuando en el CI).
func (l *Lienzo) tarjetasDeArribaAbajo() []*Tarjeta {
	if l.libre == nil {
		out := make([]*Tarjeta, 0, len(l.vivas))
		for _, t := range l.vivas {
			out = append(out, t)
		}
		return out
	}
	out := make([]*Tarjeta, 0, len(l.libre.Objects))
	for _, o := range slices.Backward(l.libre.Objects) {
		if t, ok := o.(*Tarjeta); ok && l.vivas[t.nota.ID] == t {
			out = append(out, t)
		}
	}
	return out
}

func alFrente(c *fyne.Container, o fyne.CanvasObject) {
	if i := slices.Index(c.Objects, o); i >= 0 && i < len(c.Objects)-1 {
		c.Objects = append(slices.Delete(c.Objects, i, i+1), o)
		c.Refresh()
	}
}
