// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Paridad web: apps/frontend/apps/notes/src/components/NoteCard.tsx.

// UNA NOTA DEL LIENZO. Un solo tipo para los doce tipos de nota y no doce tipos: lo
// que cambia entre una nota de texto y un evento vinculado es el CUERPO; el marco, el
// menú, las etiquetas y el foco son idénticos. Es la misma decisión que la web.
//
// Medidas, de la hoja de NoteCard.tsx con el rem de 16:
//
//	marco     `rounded-lg border p-3 gap-1.5 shadow-sm`   → radio 8, relleno 12
//	cabecera  `flex items-start gap-1.5`, glifo de 15
//	título    text-base peso 500 (`font-medium`)
//	cuerpo    text-base, interlineado `leading-relaxed`
//	pie       estados en `<Badge>`, `flex-wrap gap-1`
//
// # ES UN WIDGET Y NO UN CONTENEDOR
//
// Porque es SELECCIONABLE y enfocable: sin la cáscara no llega un clic —`walkObjectTree`
// solo desciende en contenedores y widgets— y el lector de pantalla anunciaría
// «Container» en lugar del título de la nota. Es la regla 1 del patrón de `ui.go`.
type Tarjeta struct {
	widget.BaseWidget

	tr   *i18n.Translator
	nota Nota

	// Seleccionada pinta el anillo fino de `ring-primary/50` y sube la sombra.
	Seleccionada bool
	// Diario presenta la nota como FILA (`.notes-stream-note`): en un día y en cualquier
	// cuaderno en lista. Sin caja ni raya; la elegida es un fondo.
	Diario bool
	// Nivel es la profundidad de la nota dentro de su sublista (0 en la raíz): la fila
	// se sangra `1.75rem` por nivel, hasta cuatro.
	Nivel int
	// Bloqueada es el cuaderno cifrado y cerrado: en vez del cuerpo va el aviso de
	// desbloquear, que es lo que hace la web.
	Bloqueada bool
	// SoloLectura apaga las acciones. Se enciende sin conexión Y cuando el documento
	// no vuelve entero (`Nota.Editable`), que es la regla que manda sobre todo.
	SoloLectura bool
	// Llenar es la vista de árbol: la tarjeta ocupa el panel entero.
	Llenar bool
	// Tamano es por cuánto se multiplica la letra del cuerpo (tamano_texto.go); 0, tal cual.
	Tamano float32
	// SinAcciones quita el «…»: es el `!soloLectura` de la web, que allí es solo «sin
	// conexión». No es SoloLectura, que además se enciende cuando el documento no
	// vuelve entero: una nota así se puede fijar, mover o etiquetar igual.
	SinAcciones bool
	// SinMenu quita SOLO el «…»: renombrar y escribir siguen (ver Lienzo.SinMenu).
	SinMenu bool
	// Recordatorio es el mío en esta nota, y AlRecordatorio lo abre al pulsar su
	// indicador (recordatorios.go).
	Recordatorio   *api.NoteReminder
	AlRecordatorio func()
	// Renombrar es el campo del título mientras se renombra; nil, no se renombra. Lo
	// guarda el lienzo, que es quien sobrevive a los repintados: el campo tiene el foco
	// y lo escrito.
	Renombrar *CampoEnLinea
	// Editor es el editor abierto en esta nota; nil, se lee.
	Editor *EditorNota
	// Ancha es la nota que se escribe, ensanchada: `min-h-[70dvh]` y el cuerpo estirado.
	// AlEnsanchar es su botón, que solo sale mientras se escribe.
	Ancha       bool
	AlEnsanchar func()

	// AlRenombrar empieza a renombrar: pulsar el título. nil, el título es texto.
	AlRenombrar func()
	// AlEditar abre el editor: pulsar el cuerpo, como una ficha de papel. AlEnlace sigue
	// un enlace pulsado en el cuerpo.
	AlEditar func()
	// AlEditarEn es lo mismo sabiendo sobre qué letra se ha pulsado.
	AlEditarEn func(Pos)
	AlEnlace   func(href string)
	// AlImagen amplía una imagen, AlCopiarCodigo copia un bloque de código y AlTitulo lleva a
	// un título de la nota (lectura.go). Indice es el índice de la hoja abierto; AlIndice lo
	// abre o lo cierra y AlAncho cambia entre ancho de lectura y completo.
	AlImagen       func(img image.Image, alt string)
	AlCopiarCodigo func(codigo string)
	AlTitulo       func(slug string)
	// AlCopiarTitulo copia el enlace a ese título: nil en un cuaderno cifrado y en la edición
	// local. AlEstado filtra el cuaderno por un estado, y FiltroEstado es el que ya filtra.
	AlCopiarTitulo func(slug string)
	AlEstado       func(estado string)
	FiltroEstado   string
	filasIndice    []*filaDeIndice
	Indice         bool
	AlIndice       func()
	AlAncho        func()
	// AlPlegar pliega una lista del cuerpo al pulsar su viñeta, y Previa da la ficha de un
	// enlace a otra nota (plegar.go y previa.go).
	AlPlegar      func(i int)
	AlMarcarTarea func(bloque int, marcada bool)
	AlCambiarAlto func()
	Previa        func(href string, listo func()) (VistaPrevia, bool)
	portal        *portal
	// pagina es el desplazador del lienzo: lo necesitan los bloques de código que se
	// desplazan de lado, en la prosa y en el editor (codigo.go).
	pagina        func() fyne.Scrollable
	AlSeleccionar func()
	// AlMantener entra en la selección múltiple del cuaderno con esta nota marcada.
	AlMantener func()
	AlMarcar   func(bool)
	// AlConvertir hace tarea una línea de texto al pulsar su raya (convertir.go); nil, la
	// raya es solo dibujo.
	AlConvertir func()
	AlMenu      func(disparador fyne.CanvasObject)
	// AlSoltar es el final de un arrastre en el lienzo libre, con la esquina de la
	// tarjeta en coordenadas de su contenedor. Con él puesto, la tarjeta lleva el asa.
	AlSoltar func(fyne.Position)
	// Las filas se arrastran por el asa sin mover el texto bajo el dedo.
	arrastreEnSitio    bool
	alArrastrar        func(fyne.Position)
	alSoltarEn         func(fyne.Position)
	alCancelarArrastre func()
	punteroArrastre    fyne.Position
	inicioArrastre     fyne.Position
	insercion          int // -1 antes, +1 después, 0 sin destino
	// Imagen es la imagen de una dirección tal como vaya (la de una nota de imagen), y
	// Documento el HTML de un documento de Docs (la vista previa de una nota `doc`).
	Imagen    func(url string) imagenRemota
	Documento func(id string) docRemoto
	// ImagenAdjunta es la imagen que la nota de imagen lleva dentro (N-06), tal como
	// vaya. Nil: no se busca.
	ImagenAdjunta func(Adjunto) imagenRemota
	// SinBajar: la imagen de su dirección no se pide sola (Sytue Office, imagen_url.go);
	// sin ella dentro, la tarjeta lo dice y ofrece CargarImagen (nil: no se puede), que da
	// vueltas mientras CargandoImagen.
	SinBajar       bool
	CargarImagen   func()
	CargandoImagen bool
	// AlDescargar y AlQuitarAdjunto son los dos botones de cada adjunto.
	AlDescargar     func(Adjunto)
	AlQuitarAdjunto func(Adjunto)
	// AlTecla recibe las letras sueltas con la tarjeta enfocada: son los atajos de
	// estado y la `n`, que en la web escucha `document` y aquí no llegarían al lienzo.
	AlTecla func(rune)
	// AlTeclaEspecial recibe las demás teclas (Escape).
	AlTeclaEspecial func(*fyne.KeyEvent)

	encima, enfocado bool
	// sobreRaya es el puntero en la raya pulsable: la fila sigue «encima» (su velo, su
	// «…»), como el `:hover` de la web, que también vale sobre lo que hay dentro.
	sobreRaya bool
	// raya es la última pintada en la columna de las marcas: la recoge su renderer.
	raya *canvas.Rectangle
	mas  *botonMas
	// arrastre es dónde iría la tarjeta sin el recorte a cero: el `clientX - dx` de la
	// web, que sigue al puntero aunque salga por la izquierda.
	arrastre    fyne.Position
	arrastrando bool
	// puntoLibre es dónde se pinta en el tablero libre (posicionesLibres): lo guardado,
	// o en cascada si otra nota anterior ya ocupa ese punto.
	puntoLibre fyne.Position
	// alEmpezar es el principio de un arrastre: el lienzo la sube por encima de todas.
	alEmpezar func()
	// prosa es el cuerpo que se ve, si es prosa: donde están los títulos para un `h=`.
	prosa *Prosa
	// render es el renderer de la tarjeta, si ya tiene: sus piezas son las que se miden.
	render *tarjetaRenderer
	// clave y reutilizable son con qué se hizo, para que el lienzo la reutilice en el
	// repintado siguiente si nada ha cambiado (Lienzo.tarjeta).
	clave        claveTarjeta
	reutilizable bool
	// fuera es que su columna no la tiene colgada porque no se ve (virtual.go), y
	// medidas, su alto por ancho mientras no tiene renderer: con ellas se reparte la
	// columna entera sin montarla.
	fuera   bool
	medidas map[float32]float32
	// alEnfocar la pone su columna: trae la tarjeta a la vista si el foco llega a ella
	// sin que se vea (columnaVirtual.mostrar).
	alEnfocar func()
}

var (
	_ fyne.Widget       = (*Tarjeta)(nil)
	_ fyne.Tappable     = (*Tarjeta)(nil)
	_ fyne.Focusable    = (*Tarjeta)(nil)
	_ desktop.Hoverable = (*Tarjeta)(nil)
)

// Medidas de la tarjeta, de las clases de `<article>`.
const (
	// RellenoTarjeta es `p-3`, HuecoTarjeta es `gap-1.5` y RadioTarjeta es
	// `rounded-lg`.
	RellenoTarjeta = 3 * 0.25 * tema.Rem
	HuecoTarjeta   = 1.5 * 0.25 * tema.Rem
	// GlifoTarjeta es el `size={20}` del icono de tipo o el elegido, en la cabecera.
	GlifoTarjeta = 20
	// AnchoTarjetaLibre es el `note.width` por defecto del lienzo libre cuando el
	// servicio no da ninguno.
	AnchoTarjetaLibre = 260
	// PuntoEstado es el `h-2 w-2` del punto de color de un estado de etiqueta.
	PuntoEstado = 2 * 0.25 * tema.Rem
)

// Las filas (`.notes-stream-note` de app.css): `px-2 py-1` sin borde y otro `py-1` en su
// cabecera, que son los 8 px de `RellenoFilaY`; la cabecera en
// `gap-2`, el glifo en su columna de `size-6` y el cuerpo con el `pl-8` que lo alinea con el
// título. La hoja de un árbol (`.notes-sheet`) es `px-4 py-6 sm:px-10 sm:py-8`, también sin borde.
const (
	RellenoFilaX      = 2 * 0.25 * tema.Rem
	RellenoFilaY      = 2 * 0.25 * tema.Rem
	HuecoFila         = 2 * 0.25 * tema.Rem
	ColumnaGlifoFila  = 6 * 0.25 * tema.Rem
	SangriaCuerpoFila = 8 * 0.25 * tema.Rem
	VinetaFila        = 1.5 * 0.25 * tema.Rem
	SangriaSublista   = 1.75 * tema.Rem
	RellenoHojaX      = 10 * 0.25 * tema.Rem // `sm:px-10` (40 px)
	RellenoHojaXMovil = 4 * 0.25 * tema.Rem  // `px-4` (16 px)
	RellenoHojaY      = 8 * 0.25 * tema.Rem  // `sm:py-8` (32 px)
	RellenoHojaYMovil = 6 * 0.25 * tema.Rem  // `py-6` (24 px)
)

// hoja es la nota de un árbol, que llena su panel: una página, no una tarjeta.
func (t *Tarjeta) hoja() bool { return t.Llenar && !t.Diario }

// anchoVentana es el ancho útil de la ventana de esta tarjeta (o el de la app).
func (t *Tarjeta) anchoVentana() float32 {
	if app := fyne.CurrentApp(); app != nil && app.Driver() != nil {
		if c := app.Driver().CanvasForObject(t); c != nil {
			if _, tam := c.InteractiveArea(); tam.Width > 0 {
				return tam.Width
			}
			if s := c.Size(); s.Width > 0 {
				return s.Width
			}
		}
	}
	return anchoApp()
}

// margenY es el relleno vertical: el `py-2` de la fila, el `py-6 sm:py-8` de la hoja o el
// `p-3` de la tarjeta, este dentro de su borde.
func (t *Tarjeta) margenY() float32 {
	switch {
	case t.Diario:
		return RellenoFilaY
	case t.hoja():
		if t.anchoVentana() < ui.CorteSM {
			return RellenoHojaYMovil
		}
		return RellenoHojaY
	}
	return RellenoTarjeta + tema.Borde
}

// sangriaPie es el `pl-8` del pie de una fila: las etiquetas van bajo el texto, no bajo
// el glifo.
func (t *Tarjeta) sangriaPie() float32 {
	if t.Diario {
		return SangriaCuerpoFila
	}
	return 0
}

// sangriaNivel es lo que la fila se mete por su profundidad en la sublista.
func (t *Tarjeta) sangriaNivel() float32 {
	if !t.Diario {
		return 0
	}
	return float32(min(t.Nivel, 4)) * SangriaSublista
}

// geometria es el relleno horizontal, el hueco de la cabecera y la sangría del cuerpo:
// los de la tarjeta, los de la fila o los de la hoja.
func (t *Tarjeta) geometria() (mx, hueco, sangria float32) {
	switch {
	case t.hoja():
		if t.anchoVentana() < ui.CorteSM {
			return RellenoHojaXMovil, HuecoTarjeta, 0
		}
		return RellenoHojaX, HuecoTarjeta, 0
	case !t.Diario:
		return RellenoTarjeta + tema.Borde, HuecoTarjeta, 0
	}
	if !t.enLinea() {
		sangria = SangriaCuerpoFila
	}
	return RellenoFilaX, HuecoFila, sangria
}

// soloRaya es el contenido de una nota que es solo un separador (`---`).
var soloRaya = expresion.Perezosa(`(?i)^\s*<hr\s*/?>\s*$`)

// esSeparador dice si la fila es solo una raya: se pinta como tal, sin viñeta.
func (t *Tarjeta) esSeparador() bool {
	return t.enLinea() && t.Editor == nil && soloRaya.MatchString(t.nota.Contenido)
}

// enLinea es el texto sin título de un diario: la fila entera es su cuerpo, en la línea
// del glifo, sin el «Sin título» que se repetiría en cada captura.
func (t *Tarjeta) enLinea() bool {
	return t.Diario && t.nota.Titulo == "" && t.nota.Tipo == "text" && !t.Bloqueada && t.Renombrar == nil
}

// NuevaTarjeta crea la tarjeta de una nota.
func NuevaTarjeta(tr *i18n.Translator, n Nota) *Tarjeta {
	t := &Tarjeta{tr: tr, nota: n}
	t.ExtendBaseWidget(t)
	return t
}

// Nota es la que pinta, para que quien la tenga no la busque en otro sitio.
func (t *Tarjeta) Nota() Nota { return t.nota }

// AccessibilityLabel es el `aria-label` del `<article>`: el título, o «nota nueva».
func (t *Tarjeta) AccessibilityLabel() string { return t.nota.Rotulo(t.tr) }

// AccessibilityRole: la nota es lo que se pulsa para abrirla, así que se anuncia como
// botón. Fyne no tiene rol de artículo ni de región con nombre.
func (t *Tarjeta) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// MedidaTarjetaNota es lo que va a ocupar. Es LA cuenta: el `MinSize` del renderer la
// llama y el guardián compara contra ella y contra los píxeles.
//
// Con la tarjeta ya montada mide SUS piezas, y recuerda el alto de cada ancho mientras
// no se rehagan (`medible`). Antes rehacía cabecera, cuerpo y pie —y maquetaba la
// prosa— en cada `MinSize` y en cada `Layout`: era un tercio de lo que costaba repintar.
func MedidaTarjetaNota(t *Tarjeta, ancho float32) fyne.Size {
	r := t.render
	conRenderer := r != nil && r.t == t
	if t.medible() {
		altos := t.medidas
		if conRenderer {
			altos = r.altos
		}
		if alto, ok := altos[ancho]; ok {
			return fyne.NewSize(ancho, alto)
		}
	}
	var pz piezasTarjeta
	if conRenderer {
		pz = piezasTarjeta{izq: r.izq, titulo: r.titulo, der: r.der, resumen: r.resumen, cuerpo: r.cuerpo, pie: r.pie}
	} else {
		pz.izq, pz.titulo, pz.der, _ = t.cabecera(tema.Claro)
		pz.resumen, pz.cuerpo, pz.pie = t.resumen(tema.Claro), t.cuerpo(tema.Claro), t.pie(tema.Claro)
	}
	mx, _, sangria := t.geometria()
	interior := max(ancho-2*mx, 0)
	alto := t.altoCabeceraCon(pz, interior)
	if pz.resumen != nil {
		alto += HuecoTarjeta + altoDe(pz.resumen, interior)
	}
	if c := altoCuerpo(pz.cuerpo, interior-sangria); c > 0 || t.estirada() {
		alto += HuecoTarjeta + c
	}
	if pz.pie != nil {
		alto += HuecoTarjeta + altoDe(pz.pie, interior-t.sangriaPie())
	}
	alto += 2 * t.margenY()
	if t.Editor != nil && t.Ancha {
		alto = max(alto, AltoAncha*ventana([]fyne.CanvasObject{t}).Height)
	}
	if t.medible() {
		// Sin renderer también: la tarjeta que su columna no cuelga se mide una vez por
		// ancho, con unas piezas que se tiran (virtual.go).
		altos := &t.medidas
		if conRenderer {
			altos = &r.altos
		}
		if *altos == nil || len(*altos) > 8 {
			*altos = map[float32]float32{}
		}
		(*altos)[ancho] = alto
	}
	return fyne.NewSize(ancho, alto)
}

// piezasTarjeta son las piezas que se miden: las del renderer o unas recién hechas.
type piezasTarjeta struct {
	izq, der    []pieza
	titulo      fyne.CanvasObject
	resumen     fyne.CanvasObject
	cuerpo, pie fyne.CanvasObject
}

// medible dice si el alto de la tarjeta a un ancho es fijo mientras no se rehagan sus
// piezas: el editor y el campo de renombrar crecen al escribir, y la hoja de un árbol
// mide la ventana.
func (t *Tarjeta) medible() bool {
	return t.Editor == nil && t.Renombrar == nil && !t.hoja()
}

// invalidarAltura borra los altos recordados de la tarjeta cuando su cuerpo cambia de
// altura al leer (p. ej. al abrir o cerrar un desplegable) y recoloca sus hijos incluso
// si el desplazador padre no cambia de alto total (sin eso Prosa queda congelada en la
// altura anterior y lo desplegado queda fuera de su caja de pulsación).
func (t *Tarjeta) invalidarAltura() {
	t.medidas = nil
	if t.render != nil && t.render.t == t {
		t.render.altos = nil
		if w := t.Size().Width; w > 0 {
			h := MedidaTarjetaNota(t, w).Height
			if t.Llenar && t.Size().Height > h {
				h = t.Size().Height
			}
			t.Resize(fyne.NewSize(w, h))
			t.render.Layout(t.Size())
		}
	}
	t.Refresh()
}

// AltoAncha es el `min-h-[70dvh]` de la nota ensanchada.
const AltoAncha = 0.7

// estirada es `llenar || (editando && ancha)`: el cuerpo crece hasta abajo.
func (t *Tarjeta) estirada() bool { return t.Llenar || (t.Editor != nil && t.Ancha) }

// altoCuerpo es lo que ocupa el cuerpo a ese ancho: la prosa se maqueta, un párrafo se
// reparte, y lo demás mide lo suyo.
func altoCuerpo(o fyne.CanvasObject, ancho float32) float32 {
	switch x := o.(type) {
	case *Prosa:
		return x.AltoPara(ancho)
	case *EditorNota:
		return x.AltoPara(ancho)
	case *ui.Parrafo:
		if ancho <= 0 {
			return x.MinSize().Height
		}
		return ui.AltoParrafo(x, ancho)
	}
	return altoDe(o, ancho)
}

// altoCabecera es la fila de icono, título y «…»: `items-start`, así que manda el más
// alto. Con el «…» son sus 24; sin él —sin conexión—, el título, que ahí PARTE en líneas
// (`break-words`); y mientras se renombra, el campo (24,75).
func (t *Tarjeta) altoCabecera(interior float32) float32 {
	var pz piezasTarjeta
	pz.izq, pz.titulo, pz.der, _ = t.cabecera(tema.Claro)
	return t.altoCabeceraCon(pz, interior)
}

// altoCabeceraCon es altoCabecera con unas piezas ya hechas.
func (t *Tarjeta) altoCabeceraCon(pz piezasTarjeta, interior float32) float32 {
	alto := tema.TextoBase.Linea
	izq, titulo, der := pz.izq, pz.titulo, pz.der
	_, hueco, _ := t.geometria()
	switch p := titulo.(type) {
	case *ui.Parrafo:
		alto = max(alto, ui.AltoParrafo(p, huecoTitulo(izq, der, interior, hueco)))
	case *Prosa:
		alto = max(alto, p.AltoPara(huecoTitulo(izq, der, interior, hueco)))
	case *EditorNota:
		alto = max(alto, p.AltoPara(huecoTitulo(izq, der, interior, hueco)))
	case *BotonTitulo:
		alto = max(alto, p.AltoPara(huecoTitulo(izq, der, interior, hueco)))
	}
	if !t.SinAcciones && !t.SinMenu {
		alto = max(alto, ui.LadoIconoSM)
	}
	if t.Renombrar != nil {
		alto = max(alto, AltoCampoEnLinea(PYCampoTarjeta))
	}
	if t.Editor != nil {
		alto = max(alto, LadoBotonEd)
	}
	if t.AlSoltar != nil {
		alto = max(alto, ladoAsa()-2*t.margenY())
	}
	return alto
}

// CreateRenderer construye la geometría. Solo primitivas y widgets de `ui`.
func (t *Tarjeta) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// `rounded-md` la fila, `rounded-lg` la tarjeta.
	radio := float32(tema.RadioLG)
	if t.Diario {
		radio = tema.RadioMD
	}
	r := &tarjetaRenderer{
		t:      t,
		sombra: ui.NuevaSombra(tema.SombraSM, radio),
		caja:   ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), radio),
		aro:    ui.NuevoAro(radio, ui.SinHueco, v),
	}
	// Sombra, aro y caja, en ese orden: el aro es relleno y la caja opaca le tapa el
	// centro. Pintado encima de la caja, la nota enfocada salía del color del anillo.
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.aro.Antes(r.caja.Objetos()...)...)
	r.rehacerHijos(v)
	t.render = r
	// Regla 7: el renderer termina refrescando, o nace a medias y se pinta invisible.
	r.Refresh()
	return r
}

type tarjetaRenderer struct {
	t        *Tarjeta
	asa      *asaArrastre
	sombra   *ui.Sombra
	caja     *ui.Caja
	aro      *ui.Aro
	izq, der []pieza
	titulo   fyne.CanvasObject
	// tituloCompleto es el del título cuando es un texto suelto: colocarTitulo recorta
	// desde él y no desde lo que pintó la vez anterior, que a un ancho estrecho ya iba
	// recortado.
	tituloCompleto string
	// resumen es lo de debajo del título de una hoja: cuánto es y su índice (lectura.go).
	resumen fyne.CanvasObject
	cuerpo  fyne.CanvasObject
	pie     fyne.CanvasObject
	objetos []fyne.CanvasObject
	marca   *canvas.Rectangle
	// raya es la marca de una cosa, que se aviva con la fila encima.
	raya *canvas.Rectangle
	// altos son los de MedidaTarjetaNota por ancho, de estas piezas.
	altos map[float32]float32
}

func (r *tarjetaRenderer) rehacerHijos(v tema.Variante) {
	t := r.t
	r.altos = nil
	t.raya = nil
	r.izq, r.titulo, r.der, t.mas = t.cabecera(v)
	r.raya = t.raya
	if tx, ok := r.titulo.(*canvas.Text); ok {
		r.tituloCompleto = tx.Text
	}
	r.resumen, r.cuerpo, r.pie = t.resumen(v), t.cuerpo(v), t.pie(v)
	if p, ok := r.cuerpo.(*Prosa); ok {
		t.prosa = p
	} else {
		t.prosa, _ = r.titulo.(*Prosa)
	}
	r.objetos = r.objetos[:cantidadFija(r)]
	for _, p := range r.izq {
		r.objetos = append(r.objetos, p.o)
	}
	r.objetos = append(r.objetos, r.titulo)
	for _, p := range r.der {
		r.objetos = append(r.objetos, p.o)
	}
	if r.resumen != nil {
		r.objetos = append(r.objetos, r.resumen)
	}
	r.objetos = append(r.objetos, r.cuerpo)
	if r.pie != nil {
		r.objetos = append(r.objetos, r.pie)
	}
	r.asa = nil
	for _, p := range r.der {
		if a, ok := p.o.(*asaArrastre); ok {
			r.asa = a
		}
	}
	r.marca = canvas.NewRectangle(tema.Color("primary", v))
	r.objetos = append(r.objetos, r.marca)
}

// cantidadFija son los objetos de fondo (sombra, caja, aro) que van SIEMPRE los
// primeros y nunca se rehacen.
func cantidadFija(r *tarjetaRenderer) int {
	return 1 + len(r.caja.Objetos()) + len(r.aro.Objetos())
}

// huecoTitulo es lo que queda para el título entre lo de los dos lados.
func huecoTitulo(izq, der []pieza, interior, hueco float32) float32 {
	for _, p := range slices.Concat(izq, der) {
		interior -= p.o.MinSize().Width + hueco
	}
	return max(interior, 0)
}

// Lo que la cabecera tiene a cada lado del título, y su desplazamiento vertical.
//
// `items-start`: todo va arriba, y el icono de tipo y la casilla llevan `mt-0.5`. En una fila
// no: su columna mide lo que la primera línea.
const (
	bajaGlifoTarjeta = 0.5 * 0.25 * tema.Rem
	// GlifoFijada es el `size={16}` de la chincheta y el candado de la cabecera.
	GlifoFijada = 16
)

// pieza es un objeto de la cabecera con su desplazamiento vertical.
type pieza struct {
	o    fyne.CanvasObject
	baja float32
}

// cabecera es el icono de tipo (o la casilla de una tarea) a la izquierda del título, y
// la chincheta y el «…» a su derecha. El título es `flex-1`: se queda con lo que sobre.
//
// El «…» sale también aparte: es el que la tarjeta enciende al pasar, y quien solo mide
// (`MedidaTarjetaNota`) no debe quitarle el suyo.
func (t *Tarjeta) cabecera(v tema.Variante) (izq []pieza, titulo fyne.CanvasObject, der []pieza, mas *botonMas) {
	if t.AlSoltar != nil {
		der = append(der, pieza{o: nuevaAsa(t), baja: -t.margenY()})
	}
	izq = t.glifosCabecera(v)
	titulo = t.titulo(v)
	letra, _ := t.letraTitulo()
	enPrimeraLinea := func(o fyne.CanvasObject) pieza { return pieza{o, (letra.Linea - o.MinSize().Height) / 2} }
	switch {
	case t.esSeparador():
		// La raya a media altura de la línea, de lado a lado de lo que deja la cabecera.
		// ponytail: el mínimo «enorme» hace que colocarTitulo le dé todo el hueco; si la
		// cabecera gana más casos, darle su propio `case` allí.
		titulo = container.New(&rayaFila{}, canvas.NewRectangle(tema.Color("border", v)))
	case t.enLinea():
		titulo = t.cuerpoContenido(v)
	}
	if t.nota.Traslados > 0 && !t.nota.Terminada() && t.anchoVentana() >= ui.CorteSM {
		// `notes-carry` (`max-sm:hidden`): cuántas veces ha pasado de un día al siguiente.
		veces := lineaTok(t.tr.T("task.carried", i18n.Vars{"count": t.nota.Traslados}), tema.TextoXS, ui.Normal, "text-subtle", v)
		if dia, err := time.Parse(time.DateOnly, t.nota.TrasladadaDe); err == nil {
			// Al pasar, para qué día era.
			veces = ui.NuevaPista(t.tr.T("task.carriedFrom", i18n.Vars{"date": i18n.FormatDate(t.tr.Locale(), dia)}), veces)
		}
		der = append(der, pieza{veces, bajaGlifoTarjeta})
	}
	if t.nota.Fijada {
		// En una línea, en gris: la chincheta está, no llama.
		tinta := "primary-text"
		if t.Diario {
			tinta = "text-subtle"
		}
		der = append(der, enPrimeraLinea(Glifo(FijarD, GlifoFijada, tinta, v)))
	}
	if t.nota.Protegida() {
		der = append(der, enPrimeraLinea(Icono(iconos.Candado, GlifoFijada, "text-subtle", v)))
	}
	if t.Recordatorio != nil {
		der = append(der, enPrimeraLinea(indicadorRecordatorio(t.tr, *t.Recordatorio, t.AlRecordatorio, v)))
	}
	if t.Editor != nil {
		// Ensanchar: `h-7 w-7 rounded-md`, el glifo de 14. No toma el foco, como el
		// `preventDefault` del `mousedown` en la web: si se lo llevara, la tarjeta
		// creería que te has ido de la nota.
		d, rotulo := SangrarD, t.tr.T("note.widen", nil)
		if t.Ancha {
			d, rotulo = DesangrarD, t.tr.T("note.narrow", nil)
		}
		b := nuevoBotonBarra(d, iconos.Ninguno, rotulo, func() { llamar0(t.AlEnsanchar) })
		b.Glifo, b.Radio = GlifoFijada, tema.Forma("radius-control")
		der = append(der, pieza{b, 0})
	}
	if !t.SinAcciones && !t.SinMenu {
		// El «…» solo se ve con la tarjeta encima o enfocada: hasta entonces va su hueco,
		// que mide lo mismo, y el botón nace la primera vez que hace falta (ponerMas). Un
		// cuaderno de mil notas eran mil botones que nadie veía.
		if t.quiereMas() {
			mas = t.nuevoMas()
			der = append(der, pieza{mas, 0})
		} else {
			der = append(der, pieza{nuevoHuecoMas(), 0})
		}
	}
	return izq, titulo, der, mas
}

// nuevoMas es el «…» de la tarjeta, que abre su menú.
func (t *Tarjeta) nuevoMas() *botonMas {
	mas := nuevoBotonMas(t.tr.T("common.more", nil), t.Refresh)
	mas.AlPulsar = func() { llamar1(t.AlMenu, fyne.CanvasObject(mas)) }
	return mas
}

// huecoMas guarda el sitio del «…» mientras no se ha creado: mide lo mismo y no se pinta.
type huecoMas struct{ canvas.Rectangle }

func nuevoHuecoMas() *huecoMas {
	h := &huecoMas{}
	h.SetMinSize(ui.MedidaBotonIcono(ui.LadoIconoSM))
	h.Hide()
	return h
}

// quiereMas dice si el «…» se tiene que ver ya, antes de que exista (ver verMas).
func (t *Tarjeta) quiereMas() bool {
	if t.encima || t.sobreRaya || t.enfocado {
		return true
	}
	if ui.EsTactil() {
		// En una fila de libreta/diario (`.notes-stream-note`) el «…» solo aparece en la
		// línea elegida o enfocada (`app.css`); en tarjetas y hojas, siempre.
		return !t.Diario || t.Seleccionada || t.Editor != nil
	}
	return false
}

// ponerMas crea el «…» en el sitio que le guardaba su hueco, la primera vez que la tarjeta
// lo enseña: al pasar el ratón o al llegar el foco. Se crea ANTES de que el puntero
// pueda llegar a él —está dentro de la tarjeta, y la tarjeta recibe antes su `MouseIn`—,
// así que pasar al botón sigue sin parpadeo (botonMas).
func (r *tarjetaRenderer) ponerMas() {
	t := r.t
	for i, p := range r.der {
		h, ok := p.o.(*huecoMas)
		if !ok {
			continue
		}
		mas := t.nuevoMas()
		mas.Move(h.Position())
		mas.Resize(h.Size())
		r.der[i].o = mas
		if j := slices.Index(r.objetos, fyne.CanvasObject(h)); j >= 0 {
			r.objetos[j] = mas
		}
		t.mas = mas
		return
	}
}

// glifosCabecera conserva la columna de icono o casilla de cada tipo de nota.
func (t *Tarjeta) glifosCabecera(v tema.Variante) (izq []pieza) {
	switch {
	case t.nota.Icono != "" && GlifoPorNombre(t.nota.Icono) != "":
		izq = append(izq, pieza{Glifo(GlifoPorNombre(t.nota.Icono), GlifoTarjeta, "primary-text", v), bajaGlifoTarjeta})
	case t.nota.Tipo == "todo":
		c := ui.NuevaCasilla(cmp.Or(t.nota.Titulo, t.tr.T("note.newTodo", nil)),
			func(marcada bool) { llamar1(t.AlMarcar, marcada) })
		// El título ya va al lado: solo se anuncia.
		c.SinEtiqueta, c.Marcada, c.Lado = true, t.nota.Marcada, LadoCasilla
		if t.Diario {
			// Hecha, se apaga con su texto: lo terminado se retira, no se celebra
			// (`accent-color: var(--sytue-text-subtle)` en `.notes-stream-glyph`).
			c.Acento = "text-subtle"
		}
		if t.SoloLectura || t.Bloqueada {
			c.Disable()
		}
		// Su caja mide la línea —y 44 con el dedo—: se sube lo que sobra, para que el
		// cuadradito caiga donde los glifos.
		izq = append(izq, pieza{c, bajaGlifoTarjeta - (c.MinSize().Height-LadoCasilla)/2})
	default:
		if d := GlifoDeTipo(t.nota.Tipo); d != "" {
			izq = append(izq, pieza{Glifo(d, GlifoTarjeta, "text-subtle", v), bajaGlifoTarjeta})
		}
	}
	if t.Diario {
		// La columna fija de las marcas (`.notes-stream-glyph`, `size-6` centrada): cada
		// fila empieza por su marca en el mismo sitio, y un texto lleva la raya corta.
		t.raya = raya(v)
		dentro := fyne.CanvasObject(t.raya)
		switch {
		case len(izq) > 0:
			dentro = izq[0].o
		case t.esSeparador():
			// Un separador es solo su raya: la columna del glifo se queda vacía.
			dentro = canvas.NewRectangle(color.NRGBA{})
		case t.convertible():
			// La raya de una cosa es su casilla por marcar: pulsarla la hace tarea.
			dentro = t.rayaPulsable(t.raya, v)
		}
		izq = []pieza{{container.New(&celdaGlifo{lado: ColumnaGlifoFila}, dentro), (tema.TextoMD.Linea - ColumnaGlifoFila) / 2}}
	}
	return izq
}

// convertible dice si la raya de la fila se pulsa para hacerla tarea: una línea de
// texto que se puede editar entera (`puedeConvertir` de NoteCard.tsx). Quien tiene una
// nota solo por compartida cambia su texto y nada más (el servicio no le deja cambiar el
// tipo), y un separador no es una cosa apuntada.
func (t *Tarjeta) convertible() bool {
	return t.AlConvertir != nil && t.nota.Tipo == "text" && !t.SoloLectura && !t.SinMenu && !t.Bloqueada &&
		!soloRaya.MatchString(t.nota.Contenido)
}

// LadoRayaPulsable es el botón de la raya: 24 px para el dedo (`.notes-stream-bullet-btn`,
// en px para que no dependa del tamaño de la raíz).
const LadoRayaPulsable = 24

// rayaPulsable es la raya de una línea de texto hecha botón. Mide 24, lo que la columna de
// las marcas. Al pasar por encima o con el foco, la raya se vuelve la casilla vacía en la que
// se va a convertir, que es la misma pieza que la de una tarea; sin la transición de 120 ms,
// que Fyne no anima.
func (t *Tarjeta) rayaPulsable(r *canvas.Rectangle, v tema.Variante) fyne.CanvasObject {
	sitio := canvas.NewRectangle(color.Transparent)
	sitio.SetMinSize(fyne.NewSquareSize(LadoCasilla))
	c := container.NewStack(sitio, container.NewWithoutLayout(casillaNativa(Adorno{An: LadoCasilla, Al: LadoCasilla}, v)...))
	c.Hide()
	rotulo := t.tr.T("note.toTodo", nil)
	resumen := cmp.Or(resumenNota(t.nota.Titulo, t.nota.Contenido, 60), t.tr.T("note.new", nil))
	// La raya y la casilla en el mismo cuadrado de la casilla: el botón no cambia de
	// medida al pasar de una a otra.
	o := NuevaOpcion(rotulo+": "+resumen, container.New(&celdaGlifo{lado: LadoCasilla}, r, c),
		func() { llamar0(t.AlConvertir) })
	o.SinFondo, o.Radio = true, ui.RadioCasillaNativa
	o.PX, o.PY = (LadoRayaPulsable-LadoCasilla)/2, (LadoRayaPulsable-LadoCasilla)/2
	o.AlCambiarEstado(func() {
		if o.Encima() || o.Enfocado() {
			r.Hide()
			c.Show()
		} else {
			c.Hide()
			r.Show()
		}
		t.sobreRaya = o.Encima()
		t.Refresh()
	})
	return o
}

// titulo es lo que va en el `<h3>`, en uno de sus cuatro estados: el candado de un
// cuaderno cerrado, el campo de renombrar, el botón que lo abre, o el texto a secas en
// solo lectura. Sin título, el rótulo del enlace o «Sin título».
func (t *Tarjeta) titulo(v tema.Variante) fyne.CanvasObject {
	if t.Bloqueada {
		// `text-text-subtle inline-flex items-center gap-1`: el candado de 14 y
		// «Bloqueado».
		return container.New(ui.Fila{Hueco: 1 * 0.25 * tema.Rem},
			Icono(iconos.Candado, GlifoFijada, "text-subtle", v),
			lineaTok(t.tr.T("crypto.locked", nil), tema.TextoBase, ui.Medio, "text-subtle", v))
	}
	if t.Renombrar != nil {
		return t.Renombrar
	}
	tinta := "text"
	if t.nota.Terminada() {
		// `text-text-muted line-through`: el `<h3>` y, desde que se puede elegir entre
		// ocultar o tachar las completadas, también el botón del título.
		tinta = "text-muted"
	}
	texto := t.nota.Titulo
	if texto == "" {
		texto = t.nota.nombreDeSuEnlace()
	}
	escalon, peso := t.letraTitulo()
	if t.SinAcciones || t.AlRenombrar == nil {
		// Texto suelto en el `<h3>`: parte en líneas (`break-words`), medido en la web, y
		// el de una tarea hecha va tachado en cada una.
		p := ui.NuevoParrafo(texto, escalon, peso, tinta, v)
		if t.nota.Terminada() {
			p.Tachada()
		}
		return p
	}
	if texto == "" {
		texto = t.tr.T("note.untitled", nil)
	}
	b := NuevoBotonTitulo(texto, tinta, t.tr.T("note.rename", nil), t.AlRenombrar).ConLetra(escalon, peso)
	b.Tachada = t.nota.Terminada()
	if t.Diario {
		b.Partido() // la libreta parte la línea larga, no la corta
	}
	return b
}

// letraTitulo es la letra del título según la forma: `text-base font-medium` en una
// tarjeta, `font-normal` en una fila —ahí el título es el texto de la nota, no un
// encabezado— y `text-2xl font-semibold` en la hoja de un árbol (`.notes-sheet-title`).
func (t *Tarjeta) letraTitulo() (tema.Escalon, ui.Peso) {
	switch {
	case t.Diario:
		return tema.TextoMD, ui.Normal
	case t.hoja():
		return tema.Texto2XL, ui.SemiNegrita
	}
	return tema.TextoBase, ui.Medio
}

// rayaFila pone la raya de un separador a media altura de una línea de texto.
type rayaFila struct{}

func (rayaFila) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(1<<14, tema.TextoBase.Linea)
}

func (rayaFila) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, (t.Height-tema.Borde)/2))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
}

// botonMas es el «…» de la tarjeta: un `ui.BotonIcono` que además avisa a su tarjeta
// cuando el puntero o el foco entran y salen de él.
//
// Hace falta por cómo reparte Fyne el `:hover`: al pasar de la tarjeta a un hijo que
// también atiende el puntero, la tarjeta recibe `MouseOut`. El «…» solo se ve con la
// tarjeta encima (`group-hover:opacity-100`), así que sin este aviso se escondía justo
// al llegar a él, y al esconderse la tarjeta volvía a recibir el puntero: un parpadeo
// por cada movimiento del ratón. Es el mismo botón del catálogo con dos métodos más.
type botonMas struct {
	ui.BotonIcono
	alCambiar       func()
	dentro, enfoque bool
}

func nuevoBotonMas(rotulo string, alCambiar func()) *botonMas {
	b := &botonMas{alCambiar: alCambiar}
	// Los de `ui.NuevoBotonIcono`, que no se puede usar aquí porque devuelve el botón
	// ya hecho y un widget no se copia.
	b.Icono, b.Rotulo, b.Radio = iconos.Puntos, rotulo, tema.RadioSM
	b.Lado, b.TamIcono = ui.LadoIconoSM, GlifoAccion
	b.Trazo, b.TrazoEncima, b.FondoEncima, b.FondoPulsado = "text-muted", "text", "bg-subtle", "selected"
	b.ExtendBaseWidget(b)
	return b
}

// MouseIn y MouseOut avisan a la tarjeta además de pintar el botón.
func (b *botonMas) MouseIn(e *desktop.MouseEvent) {
	b.BotonIcono.MouseIn(e)
	b.dentro = true
	llamar0(b.alCambiar)
}

func (b *botonMas) MouseOut() {
	b.BotonIcono.MouseOut()
	b.dentro = false
	llamar0(b.alCambiar)
}

// FocusGained y FocusLost son el `group-focus-within` de la web.
func (b *botonMas) FocusGained() {
	b.BotonIcono.FocusGained()
	b.enfoque = true
	llamar0(b.alCambiar)
}

func (b *botonMas) FocusLost() {
	b.BotonIcono.FocusLost()
	b.enfoque = false
	llamar0(b.alCambiar)
}

// verMas dice si el «…» se ve: con la tarjeta encima o enfocada, con el puntero o el
// foco en el propio botón, y en táctil siempre en tarjetas/hojas o cuando la fila está
// elegida/enfocada (`.notes-stream-note:not(:focus-within, .notes-stream-note--selected)`).
func (t *Tarjeta) verMas() bool {
	if t.mas == nil {
		return false
	}
	if t.encima || t.sobreRaya || t.enfocado || t.mas.dentro || t.mas.enfoque {
		return true
	}
	if ui.EsTactil() {
		return !t.Diario || t.Seleccionada || t.Editor != nil
	}
	return false
}

// cuerpo es lo que va debajo del título, según el tipo de nota y el estado del cifrado:
// el `Cuerpo` de NoteCard.tsx.
func (t *Tarjeta) cuerpo(v tema.Variante) fyne.CanvasObject {
	if t.enLinea() {
		return container.NewWithoutLayout()
	}
	// Una tarea sin texto es su renglón y nada más, en la libreta Y en la tarjeta
	// (`note.kind === 'todo' && !contenido && !seleccionada ? null` de NoteCard.tsx). Aquí
	// solo se callaba en la libreta, y cada tarea suelta de un cuaderno en columnas
	// llevaba debajo un «Escribe algo…» que doblaba su alto. Elegida, lo enseña.
	if t.nota.Tipo == "todo" && t.nota.Doc.Vacio() && !t.Seleccionada && t.Editor == nil {
		return container.NewWithoutLayout()
	}
	return t.cuerpoContenido(v)
}

func (t *Tarjeta) cuerpoContenido(v tema.Variante) fyne.CanvasObject {
	if t.Bloqueada {
		// Un cuaderno cerrado no enseña texto: enseña por qué no lo enseña.
		return ui.NuevoParrafo(t.tr.T("crypto.unlockHint", nil), tema.TextoBase, ui.Normal, "text-subtle", v)
	}
	n := t.nota
	switch n.Tipo {
	case "color":
		// `h-12 rounded-md border` con el color de la nota, que es un dato.
		c := hexO(datoCadena(n.Datos, "color"), hexO("#86198f", tema.Color("primary", v)))
		caja := ui.NuevaCaja(c, tema.Color("border", v), tema.RadioMD)
		return ui.DentroDeCaja(caja, ui.Margen{}, container.New(ui.AltoFijo(12*0.25*tema.Rem)))
	case "image":
		return t.cuerpoImagen(v)
	case "link", "drive", "file", "event", "room", "crossref", "launcher", "doc":
		return t.cuerpoEnlace(v)
	}
	if t.Editor != nil {
		t.Editor.Estirado, t.Editor.Pagina = t.estirada(), t.pagina
		// La hoja del árbol y la fila de lista o diario son papel: sin aro (NoteCard.tsx).
		t.Editor.SinAro = t.Llenar || t.Diario
		return t.Editor
	}
	// Texto y tarea. Sin contenido y editable, se dice qué hacer (`note.placeholder`),
	// y pulsarlo abre el editor como pulsar el texto.
	// Los #hashtags, pulsables: solo al pintar, sobre una copia (hashtags.go).
	if n.Doc != nil && n.Doc.rotuloExpandir == "" && t.tr != nil {
		n.Doc.rotuloExpandir = t.tr.T("editor.expand", nil)
	}
	if n.Doc != nil {
		n.Doc.franjaCodigo = t.AlCopiarCodigo != nil
	}
	p := NuevaProsa(conHashtags(n.Doc))
	if t.Diario {
		// La letra de la libreta: el texto de la línea a 16 px y lo que cuelga, en gris.
		letra := LetraDebajo
		if t.enLinea() {
			letra = LetraLinea
		}
		p.Letra = new(letra.a(t.Tamano))
	} else if t.Tamano != 0 && t.Tamano != 1 {
		p.Letra = new(letraCuerpo.a(t.Tamano))
	}
	if n.Doc.Vacio() && !t.SoloLectura {
		p.Marca = t.tr.T("note.placeholder", nil)
	}
	p.Llenar = t.Llenar
	if !t.SoloLectura {
		p.AlPulsar, p.AlPulsarEn = t.AlEditar, t.AlEditarEn
		p.AlPlegar = t.AlPlegar
		p.AlMarcarTarea = t.AlMarcarTarea
	}
	p.AlCambiarAlto = func() {
		t.invalidarAltura()
		llamar0(t.AlCambiarAlto)
	}
	p.AlEnlace, p.AlImagen, p.AlCopiarCodigo = t.AlEnlace, t.AlImagen, t.AlCopiarCodigo
	p.Previa, p.tr, p.portal, p.Pagina = t.Previa, t.tr, t.portal, t.pagina
	return p
}

func (t *Tarjeta) cuerpoEnlace(v tema.Variante) fyne.CanvasObject {
	n := t.nota
	// `grid gap-1`: el texto que traiga, en apagado, y el enlace para abrirlo. El
	// `doc` es `grid gap-1.5` con la vista previa encima (doc.go).
	var piezas []fyne.CanvasObject
	if texto := htmltext.Text(n.Contenido); texto != "" && n.Tipo != "doc" {
		piezas = append(piezas, ui.NuevoParrafo(texto, tema.TextoBase, ui.Normal, "text-muted", v))
	}
	url, rotulo := n.URL, ""
	if len(n.Enlaces) > 0 {
		if n.Enlaces[0].URL != "" {
			url = n.Enlaces[0].URL
		}
		rotulo = n.Enlaces[0].Label
	}
	hueco := float32(1 * 0.25 * tema.Rem)
	if n.Tipo == "doc" {
		rotulo, hueco = t.tr.T("docs.openViewer", nil), 1.5*0.25*tema.Rem
		id := ""
		if len(n.Enlaces) > 0 {
			id = n.Enlaces[0].TargetID
		}
		piezas = append(piezas, t.vistaDoc(id, v))
	}
	if e := t.enlaceExterno(url, rotulo, v); e != nil {
		piezas = append(piezas, e)
	}
	return container.New(ui.Columna{Hueco: hueco}, piezas...)
}

// enlaceExterno es `EnlaceExterno`: solo http(s), con la flecha de 14 y el rótulo (o la
// dirección) en `primary-text`. nil si no hay dirección que abrir.
func (t *Tarjeta) enlaceExterno(url, rotulo string, v tema.Variante) fyne.CanvasObject {
	if !esWeb(url) {
		return nil
	}
	if rotulo == "" {
		rotulo = url
	}
	// En una línea de la libreta, en gris: es la nota de la cosa (`.notes-stream-body a`).
	tinta := "primary-text"
	if t.Diario {
		tinta = "text-muted"
	}
	fila := container.New(filaCentro{hueco: 1 * 0.25 * tema.Rem},
		Icono(iconos.FlechaArribaDerecha, GlifoFijada, tinta, v),
		lineaTok(rotulo, tema.TextoBase, ui.Normal, tinta, v))
	o := NuevaOpcion(rotulo, fila, func() { llamar1(t.AlEnlace, url) })
	o.SinFondo = true // en una fila no hay tarjeta debajo
	return o
}

// esWeb dice si una dirección es http(s): una fila antigua o un `data.url` de otra ruta
// no debe convertirse aquí en algo pulsable que no sea una página.
func esWeb(u string) bool {
	l := strings.ToLower(u)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://")
}

// altoFijo pide un alto fijo y da a su contenido el ancho que le den y su propio alto,
// sin pasar del fijo: la marca de agua (`min-h-[24px]`). No es ui.AltoFijo, que estira
// lo de dentro a todo el alto.
type altoFijo struct{ alto float32 }

func (a *altoFijo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, a.alto) }

func (a *altoFijo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(fyne.NewSize(t.Width, min(o.MinSize().Height, t.Height)))
	}
}

// pie es lo que va debajo del cuerpo: los adjuntos y los estados de etiqueta puestos
// en la nota (`flex flex-wrap gap-1` de insignias). nil si no hay nada.
func (t *Tarjeta) pie(v tema.Variante) fyne.CanvasObject {
	var partes []fyne.CanvasObject
	if len(t.nota.Adjuntos) > 0 {
		partes = append(partes, t.bloqueAdjuntos(v))
	}
	if len(t.nota.Estados) > 0 {
		out := make([]fyne.CanvasObject, 0, len(t.nota.Estados))
		for _, e := range t.nota.Estados {
			o := insigniaEstado(e, v)
			if t.AlEstado != nil && t.Editor == nil && !t.Bloqueada {
				o = t.insigniaPulsable(e.StateID, e.Name, t.tr.T("tags.filterBy", nil), o, v)
			}
			out = append(out, o)
		}
		partes = append(partes, container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: len(out), Partir: true, SaltoFila: tema.Espacio(1)}, out...))
	}
	switch len(partes) {
	case 0:
		return nil
	case 1:
		return partes[0]
	}
	return container.New(ui.Columna{Hueco: HuecoTarjeta}, partes...)
}

// escalonInsignia es `text-xs leading-none`: la caja de línea es el tamaño de la letra.
var escalonInsignia = tema.Escalon{Tam: tema.TextoXS.Tam, Linea: tema.TextoXS.Tam}

// insigniaEstado es un estado en el pie: `<Badge tone="neutral" class="gap-1">` con el
// punto de SU color (`h-2 w-2`), el emoji si lo trae y el nombre. El color del estado es
// un DATO y va en el punto; el texto se queda en el tono neutro, que es el que lee.
//
// El punto va CENTRADO con el nombre (`inline-flex items-center` de `Badge`): en una
// `ui.Fila`, que alinea arriba, sus 8 px quedaban 2 por encima del centro de la letra.
func insigniaEstado(e api.NoteState, v tema.Variante) fyne.CanvasObject {
	rotulo := e.Name
	if e.Emoji != "" {
		rotulo = e.Emoji + " " + e.Name
	}
	fondo := tema.Color("bg-subtle", v)
	caja := ui.NuevaCaja(fondo, color.NRGBA{}, tema.RadioSM)
	return ui.DentroDeCaja(caja, ui.MargenXY(ui.MargenInsignia, ui.AltoInsignia),
		container.New(filaCentro{hueco: 1 * 0.25 * tema.Rem},
			punto(PuntoEstado, tonoO(e.Color, tema.Color("text-muted", v))),
			linea(rotulo, escalonInsignia, ui.SemiNegrita, tema.Color("text-muted", v))))
}

// punto es un círculo lleno de un color de datos (el `rounded-full` de un estado o de
// un cuaderno).
func punto(lado float32, c color.NRGBA) fyne.CanvasObject {
	r := canvas.NewRectangle(c)
	r.CornerRadius = lado / 2
	r.SetMinSize(fyne.NewSize(lado, lado))
	return r
}

func (r *tarjetaRenderer) MinSize() fyne.Size {
	return MedidaTarjetaNota(r.t, r.t.Size().Width)
}

func (r *tarjetaRenderer) Objects() []fyne.CanvasObject { return r.objetos }

// Destroy suelta las piezas: Fyne lo llama cuando la tarjeta lleva un rato sin pintarse,
// que es lo que le pasa a la que su columna ya no cuelga (virtual.go). Sus altos quedan
// en la tarjeta, que se sigue repartiendo sin montarse; al volver a la vista, Fyne le
// hace otro renderer.
func (r *tarjetaRenderer) Destroy() {
	t := r.t
	if t.render != r {
		return
	}
	if t.medible() {
		for w, h := range r.altos {
			if t.medidas == nil {
				t.medidas = map[float32]float32{}
			}
			t.medidas[w] = h
		}
	}
	t.render, t.prosa, t.mas = nil, nil, nil
}

// Layout coloca cabecera y cuerpo dentro del relleno.
func (r *tarjetaRenderer) Layout(t fyne.Size) {
	// Ninguna forma lleva sombra ya (`shadow-none`): lo que separa es el aire. Y la
	// sombra es una imagen opaca por dentro: con la fila sin fondo se veía como una caja gris.
	// No se ajusta: desenfocarla para no enseñarla era la mitad de lo que costaba colocar
	// cada tarjeta.
	r.sombra.Objeto().Hide()
	r.caja.Redimensionar(t)
	r.aro.Colocar(t)

	// El relleno va DENTRO del borde (`border p-3` con `box-sizing: border-box`).
	margen, hueco, sangria := r.t.geometria()
	my := r.t.margenY()
	interior := max(t.Width-2*margen, 0)
	// Cabecera: lo de la izquierda, el título elástico y lo de la derecha, todo arriba.
	y := my
	altoC := r.t.altoCabeceraCon(piezasTarjeta{izq: r.izq, titulo: r.titulo, der: r.der}, interior)
	x, der := margen, t.Width-margen
	for _, p := range r.izq {
		r.colocarPieza(p, x, y)
		x += p.o.MinSize().Width + hueco
	}
	for _, p := range slices.Backward(r.der) {
		der -= p.o.MinSize().Width
		r.colocarPieza(p, der, y)
		der -= hueco
	}
	r.colocarTitulo(x, y, max(der-x, 0))
	y += altoC
	if r.resumen != nil {
		h := altoDe(r.resumen, interior)
		r.resumen.Move(fyne.NewPos(margen, y+HuecoTarjeta))
		r.resumen.Resize(fyne.NewSize(interior, h))
		y += HuecoTarjeta + h
	}
	alto := altoCuerpo(r.cuerpo, interior-sangria)
	if alto > 0 || r.t.estirada() {
		y += HuecoTarjeta
	}
	var altoPie float32
	sangriaPie := r.t.sangriaPie()
	if r.pie != nil {
		altoPie = altoDe(r.pie, interior-sangriaPie)
	}
	if r.t.estirada() {
		// La tarjeta estirada: el cuerpo crece (`flex-1`) y el pie queda abajo.
		resto := t.Height - my - y
		if r.pie != nil {
			resto -= HuecoTarjeta + altoPie
		}
		alto = max(alto, resto)
	}
	yMarca := float32(0)
	if r.t.insercion > 0 {
		yMarca = max(t.Height-tema.AnilloFoco, 0)
	}
	r.marca.Move(fyne.NewPos(0, yMarca))
	r.marca.Resize(fyne.NewSize(t.Width, tema.AnilloFoco))
	r.cuerpo.Move(fyne.NewPos(margen+sangria, y))
	r.cuerpo.Resize(fyne.NewSize(interior-sangria, alto))
	y += alto
	if r.pie != nil {
		r.pie.Move(fyne.NewPos(margen+sangriaPie, y+HuecoTarjeta))
		r.pie.Resize(fyne.NewSize(interior-sangriaPie, altoPie))
	}
}

// colocarPieza pone en x una pieza de la cabecera que empieza en y. Con el ratón baja lo
// suyo. Con el dedo, las que se pulsan miden 44 y todas van centradas con la primera línea
// del título: sobresalen de la cabecera por igual sin estirarla (`pointer-coarse:-my-2.5`).
// Puestas arriba, como con el ratón, la casilla caía 9 px por debajo de su texto y el asa,
// la chincheta y el «…» iban cada uno a su altura.
func (r *tarjetaRenderer) colocarPieza(p pieza, x, y float32) {
	m := p.o.MinSize()
	if ui.EsTactil() {
		e, _ := r.t.letraTitulo()
		linea := e.Linea
		if r.t.Renombrar != nil {
			linea = AltoCampoEnLinea(PYCampoTarjeta)
		}
		y += (linea - m.Height) / 2
	} else {
		y += p.baja
	}
	if _, ok := p.o.(*ui.Eleccion); ok {
		ui.ColocarDiana(p.o, fyne.NewPos(x, y), m) // la casilla mide 16 de ancho
		return
	}
	p.o.Move(fyne.NewPos(x, y))
	p.o.Resize(m)
}

// colocarTitulo pone el título en su hueco de la cabecera.
//
// En la libreta el botón del título PARTE en líneas, como la web, y la cabecera crece;
// en las tarjetas se recorta con elipsis en una (`truncate`).
func (r *tarjetaRenderer) colocarTitulo(x, y, cabe float32) {
	switch o := r.titulo.(type) {
	case *canvas.Text:
		e, peso := r.t.letraTitulo()
		ui.Truncar(o, r.tituloCompleto, e, peso, cabe)
		ui.ColocarTexto(o, e, x, y)
	case *CampoEnLinea:
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(cabe, AltoCampoEnLinea(PYCampoTarjeta)))
	case *ui.Parrafo:
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(cabe, ui.AltoParrafo(o, cabe)))
	case *Prosa:
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(cabe, o.AltoPara(cabe)))
	case *EditorNota:
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(cabe, o.AltoPara(cabe)))
	case *BotonTitulo:
		w := min(o.MinSize().Width, cabe)
		o.colocar(x, y, w, o.AltoPara(w), cabe)
	default:
		m := o.MinSize()
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(min(m.Width, cabe), m.Height))
	}
}

// Refresh repinta los colores del estado sin rehacer la geometría.
func (r *tarjetaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	t := r.t
	r.sombra.Objeto().Hide()
	r.pintarFondo(v)
	r.marca.FillColor = tema.Color("primary", v)
	yMarca := float32(0)
	if t.insercion > 0 {
		yMarca = max(t.Size().Height-tema.AnilloFoco, 0)
	}
	r.marca.Move(fyne.NewPos(0, yMarca))
	r.marca.Resize(fyne.NewSize(t.Size().Width, tema.AnilloFoco))
	if t.insercion != 0 {
		r.marca.Show()
	} else {
		r.marca.Hide()
	}
	r.aro.Pintar(v)
	// La hoja no lleva aro (pintarFondo), y sin caja que lo tape la llenaría entera.
	r.aro.Ver(t.enfocado && !t.hoja())
	if r.raya != nil {
		r.raya.FillColor = tema.Color(map[bool]string{true: "text-muted", false: "text-subtle"}[t.encima || t.enfocado || t.Editor != nil], v)
		r.raya.Refresh()
	}
	if t.mas == nil && t.quiereMas() {
		r.ponerMas()
	}
	if t.mas != nil {
		if t.verMas() {
			t.mas.Show()
		} else {
			t.mas.Hide()
		}
	}
	if r.asa != nil {
		// `opacity-0 group-hover:opacity-100 group-focus-within:opacity-100`, y en táctil
		// siempre (al 60 %, que pinta `nuevaAsa`).
		if t.encima || t.sobreRaya || t.enfocado || r.asa.enfocada || t.arrastrando || t.Editor != nil || ui.EsTactil() {
			r.asa.Show()
		} else {
			r.asa.Hide()
		}
	}
}

// pintarFondo aplica los colores de fila, hoja o tarjeta sin cambiar la geometría.
func (r *tarjetaRenderer) pintarFondo(v tema.Variante) {
	t := r.t
	// Tres formas (NoteCard.tsx): fila, hoja y tarjeta. Solo la tarjeta lleva borde.
	var fondo, borde color.NRGBA
	switch {
	case t.Diario:
		// La elegida es un velo, no un anillo ni el tinte de marca: la tinta del texto al
		// 7 % y, al pasar por encima, al 4 % (`--notes-velo-*` de styles/app.css), sobre
		// el papel de la hoja.
		switch {
		case t.Seleccionada && t.Editor == nil:
			fondo = veloLibreta(0.07, v)
		case t.encima || t.sobreRaya || t.enfocado:
			fondo = veloLibreta(0.04, v)
		}
	case t.hoja():
		// La hoja es lo único que hay en su panel: ni caja ni anillo.
	default:
		fondo, borde = tema.Color("surface", v), tema.Color("border-subtle", v)
		switch {
		case t.Seleccionada && t.Editor == nil:
			// `ring-primary/50`: UN anillo fino y no dos píxeles de marca.
			borde = velo(tema.Color("primary", v), 0.5)
		case t.encima:
			borde = tema.Color("border", v)
		}
	}
	r.caja.Pintar(fondo, borde)
	if t.arrastrando {
		r.caja.Pintar(tema.Color("selected", v), borde)
	}
}

// veloLibreta es la tinta del texto con ese alfa, ya compuesta sobre la hoja: oscurece el
// papel en claro y lo aclara en oscuro.
func veloLibreta(alfa float64, v tema.Variante) color.NRGBA {
	return tokens.SobreSRGB(tokens.ConAlfa(tema.Color("text", v), alfa), tema.Color(ui.FondoHoja, v))
}

const (
	GlifoAsa = 16
	// AnchoAsaTactil es el `width: 1.5rem` (24 px) del asa de una fila en táctil
	// (`.notes-stream-note > header > button.cursor-grab`, app.css), con 44 px de alto.
	AnchoAsaTactil = 1.5 * tema.Rem
)

func ladoAsa() float32 {
	return ui.SueloTactil(ui.LadoIconoSM)
}

// asaArrastre es el asa de la tarjeta en el lienzo libre: el `drag` en `text-subtle`.
// Arrastrarla mueve la tarjeta, que sigue al puntero y va por encima de las demás
// (`z-10`: `alFrente` del lienzo), y soltarla la coloca con una sola escritura. La
// alternativa de teclado es Alt+flechas (`moverConTeclado`).
type asaArrastre struct {
	ui.Boton
	t         *Tarjeta
	enfocada  bool
	cancelada bool
}

var (
	_ fyne.Draggable     = (*asaArrastre)(nil)
	_ fyne.Focusable     = (*asaArrastre)(nil)
	_ fyne.Tappable      = (*asaArrastre)(nil)
	_ desktop.Cursorable = (*asaArrastre)(nil)
)

// Cursor es `cursor-grab`, y mientras se arrastra el `cursor-grabbing` que la web pone
// en la tarjeta (`arr && 'cursor-grabbing'`). El puntero no se separa del asa durante el
// arrastre —la tarjeta lo sigue—, y el driver pregunta el cursor en cada movimiento.
func (a *asaArrastre) Cursor() desktop.Cursor {
	if a.t.arrastrando {
		return cursorAgarrando{}
	}
	return cursorAgarre{}
}

// cursorAgarre es la mano ABIERTA de `cursor-grab` y cursorAgarrando la CERRADA de
// `cursor-grabbing`. Fyne no trae ninguna de las dos, así que se pintan como las pinta
// el sistema: el dibujo en tinta con un halo blanco de un píxel para que se lea sobre
// cualquier fondo, con la punta en el centro. La abierta es la `hand` del catálogo
// compartido; la cerrada no es un icono de la web —allí es el cursor del sistema—, así
// que su trazo vive aquí y no en el espejo de `Icon.tsx` ni en el de `glyphs.tsx`.
type (
	cursorAgarre    struct{}
	cursorAgarrando struct{}
)

// LadoCursor es el lado de la imagen del cursor, en píxeles.
const LadoCursor = 24

// ManoCerradaD es el puño de `cursor-grabbing`: los cuatro nudillos doblados sobre la
// palma, en la rejilla de 24 y con el mismo trazo que la `hand` abierta.
const ManoCerradaD = "M9 11.5V9.5a1.5 1.5 0 0 1 3 0v1.5M12 10V8.5a1.5 1.5 0 0 1 3 0V11M15 10.5a1.5 1.5 0 0 1 3 0V15a6 6 0 0 1-6 6h-1a5 5 0 0 1-3.5-1.5l-2.2-2.7a1.5 1.5 0 0 1 .3-2.1l.4-.3V11a1.5 1.5 0 0 1 3 0v1.5"

func (cursorAgarre) Image() (image.Image, int, int) {
	return manoAgarre(), LadoCursor / 2, LadoCursor / 2
}

func (cursorAgarrando) Image() (image.Image, int, int) {
	return manoCerrada(), LadoCursor / 2, LadoCursor / 2
}

var (
	manoAgarre = sync.OnceValue(func() image.Image {
		return imagenCursor(func(c color.NRGBA) *iconos.Dibujo { return iconos.TrazoConTinta(iconos.Mano, LadoCursor-2, c) })
	})
	manoCerrada = sync.OnceValue(func() image.Image {
		return imagenCursor(func(c color.NRGBA) *iconos.Dibujo { return iconos.TrazoDeRuta(ManoCerradaD, LadoCursor-2, c) })
	})
)

// imagenCursor pinta un dibujo en negro sobre su halo blanco, en la imagen del cursor.
func imagenCursor(dibujo func(color.NRGBA) *iconos.Dibujo) image.Image {
	pintar := func(c color.NRGBA) image.Image {
		r, _ := dibujo(c).Objeto().(*canvas.Raster)
		return r.Generator(LadoCursor-2, LadoCursor-2)
	}
	tinta, halo := pintar(color.NRGBA{A: 255}), pintar(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	out := image.NewNRGBA(image.Rect(0, 0, LadoCursor, LadoCursor))
	for _, d := range []image.Point{{0, 1}, {2, 1}, {1, 0}, {1, 2}, {0, 0}, {2, 2}, {0, 2}, {2, 0}} {
		draw.Draw(out, halo.Bounds().Add(d), halo, image.Point{}, draw.Over)
	}
	draw.Draw(out, tinta.Bounds().Add(image.Pt(1, 1)), tinta, image.Point{}, draw.Over)
	return out
}

func nuevaAsa(t *Tarjeta) *asaArrastre {
	a := &asaArrastre{
		t:        t,
		Rotulo:   t.tr.T("history.move", nil) + ": " + t.nota.Rotulo(t.tr),
		Variante: ui.Fantasma, Talla: ui.TallaSM,
		Icono: iconos.Arrastrar, TamIcono: GlifoAsa, SoloIcono: true, Atenuado: true,
	}
	if t.Diario && ui.EsTactil() {
		a.Ancho = AnchoAsaTactil
	}
	a.AlPulsar = func() { llamar1(t.AlMenu, fyne.CanvasObject(a)) }
	a.ExtendBaseWidget(a)
	return a
}

func (a *asaArrastre) FocusLost() {
	a.enfocada = false
	if a.t.arrastrando {
		ui.TrasSoltar(func() {
			if !a.enfocada {
				a.CancelarArrastre()
			}
		})
	}
	a.Boton.FocusLost()
	a.t.Refresh()
}

func (a *asaArrastre) FocusGained() {
	a.enfocada = true
	a.Boton.FocusGained()
	a.t.Refresh()
}

func (a *asaArrastre) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyEscape:
		a.CancelarArrastre()
	default:
		a.Boton.TypedKey(e)
	}
}

// CancelarArrastre descarta el gesto aunque el sistema aún entregue Dragged y DragEnd.
func (a *asaArrastre) CancelarArrastre() {
	a.MouseUp(nil)
	if !a.t.arrastrando {
		return
	}
	a.cancelada = true
	a.t.cancelarArrastre()
	llamar0(a.t.alCancelarArrastre)
}

func (a *asaArrastre) Dragged(e *fyne.DragEvent) {
	if a.cancelada {
		return
	}
	t := a.t
	if !t.arrastrando {
		if c := fyne.CurrentApp().Driver().CanvasForObject(a); c != nil {
			ui.Enfocar(c, a)
		}
		t.arrastrando, t.arrastre = true, t.Position()
		t.inicioArrastre = t.Position()
		llamar0(t.alEmpezar)
		t.Refresh()
	}
	t.punteroArrastre = e.AbsolutePosition
	t.arrastre = t.arrastre.Add(e.Dragged)
	// Recortado a cero por la izquierda y por arriba: una nota soltada fuera del
	// lienzo quedaría inalcanzable.
	if !t.arrastreEnSitio {
		t.Move(fyne.NewPos(max(t.arrastre.X, MargenLienzo), max(t.arrastre.Y, MargenLienzo)))
	}
	llamar1(t.alArrastrar, e.AbsolutePosition)
}

func (t *Tarjeta) cancelarArrastre() {
	if !t.arrastrando {
		return
	}
	t.arrastrando = false
	if !t.arrastreEnSitio {
		t.Move(t.inicioArrastre)
	}
	t.Refresh()
}

func (a *asaArrastre) DragEnd() {
	if a.cancelada {
		a.cancelada = false
		return
	}
	t := a.t
	if !t.arrastrando {
		return
	}
	t.arrastrando = false
	t.Refresh()
	if t.alSoltarEn != nil {
		t.alSoltarEn(t.punteroArrastre)
	} else {
		llamar1(t.AlSoltar, t.Position())
	}
}

func (a *asaArrastre) MouseDown(e *desktop.MouseEvent) {
	a.cancelada = false
	a.Boton.MouseDown(e)
}

// velo baja el alfa de un color, que es el `/50` de Tailwind: `tokens.ConAlfa`, que
// redondea el alfa como el navegador (esta truncaba).
func velo(c color.NRGBA, f float32) color.NRGBA { return tokens.ConAlfa(c, float64(f)) }

// Tapped selecciona la nota. Editar es pulsarla, como una ficha de papel: no hay «modo
// edición» ni botón de lápiz, que es la decisión de la web.
func (t *Tarjeta) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		ui.Enfocar(c, t)
	}
	llamar0(t.AlSeleccionar)
}

// TappedSecondary entra en la selección múltiple con esta nota ya marcada.
func (t *Tarjeta) TappedSecondary(*fyne.PointEvent) {
	if t.AlMantener != nil {
		t.AlMantener()
	}
}

// MantenerDisponible dice al filtro móvil si mantener pulsada la nota entra en selección.
func (t *Tarjeta) MantenerDisponible() bool { return t.AlMantener != nil }

// MouseIn, MouseMoved y MouseOut son el `:hover` que sube la sombra.
func (t *Tarjeta) MouseIn(*desktop.MouseEvent)    { t.encima = true; t.Refresh() }
func (t *Tarjeta) MouseMoved(*desktop.MouseEvent) {}
func (t *Tarjeta) MouseOut()                      { t.encima = false; t.Refresh() }

// FocusGained y FocusLost encienden y apagan el aro. Seleccionar SIGUE al foco, que es
// el `onFocusCapture` de la web: los atajos de etiqueta actúan sobre la nota enfocada.
// La que ya está elegida no se vuelve a elegir: elegir repinta y rehace la tarjeta, y
// el foco que le pasa el repintado (Lienzo.devolverFoco), o el que le devuelve la
// ventana al volver a ella, se quedaría otra vez en una que ya no está. Antes de
// elegir, se trae a la vista (alEnfocar): la que la sustituya nace en el mismo sitio.
func (t *Tarjeta) FocusGained() {
	t.enfocado = true
	llamar0(t.alEnfocar)
	if !t.Seleccionada {
		llamar0(t.AlSeleccionar)
	}
	t.Refresh()
}

func (t *Tarjeta) FocusLost() { t.enfocado = false; t.Refresh() }

// TypedRune y TypedKey: espacio e Intro seleccionan, como un elemento de lista.
func (t *Tarjeta) TypedRune(r rune) {
	if r == ' ' {
		llamar0(t.AlSeleccionar)
		return
	}
	llamar1(t.AlTecla, r)
}

func (t *Tarjeta) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(t, e) { // Escape y «atrás» son del diálogo de encima
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		// Intro sobre la nota la abre para escribir, como el `role="button"` de su
		// cuerpo en la web; si no se puede escribir, la elige.
		if t.AlEditar != nil && !t.SoloLectura && !t.Bloqueada {
			t.AlEditar()
			return
		}
		llamar0(t.AlSeleccionar)
		return
	}
	llamar1(t.AlTeclaEspecial, e)
}

// hexO es el color de un dato (`#rrggbb` de una etiqueta o de un cuaderno) o el de
// reserva si no se entiende. Los colores de datos NO son tokens y por eso no pasan por
// `tema.Color`, que entra en pánico con un nombre que no conoce.
func hexO(s string, reserva color.NRGBA) color.NRGBA {
	if c, ok := tokens.ParseColor(s); ok {
		return c
	}
	return reserva
}

// tonoO es el color con que se PINTA un color elegido por la gente (el de un cuaderno o
// el de un estado de etiqueta): su tono de la paleta de colores de usuario, el más
// cercano si se guardó con la paleta de antes (`colorDeUsuario` de la web), o el de
// reserva si no hay o no se entiende. Lo guardado no se reescribe.
func tonoO(s string, reserva color.NRGBA) color.NRGBA {
	if c, ok := tokens.TonoDeUsuario(s); ok {
		return c.NRGBA()
	}
	return reserva
}

// celdaGlifo pone su único hijo en el centro de un cuadrado de `lado`: la columna del
// glifo de la fila del diario (`flex h-5 w-5 items-center justify-center`).
type celdaGlifo struct{ lado float32 }

func (c *celdaGlifo) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(c.lado, c.lado) }

func (c *celdaGlifo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		m := o.MinSize()
		pos := fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2)
		if _, ok := o.(fyne.Tappable); ok {
			ui.ColocarDiana(o, pos, m) // la casilla o la raya que se pulsa
			continue
		}
		o.Resize(m)
		o.Move(pos)
	}
}
