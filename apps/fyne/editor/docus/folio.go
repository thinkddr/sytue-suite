// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fmt"
	"html"
	"image"
	"image/color"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El formato nativo es HTML, y lo que no se entiende no se toca
//
// Lo mismo que se decidió para Notepads: el HTML no es una exportación, es EL modelo. La
// web lo dice con todas las letras en `editor/types.ts` (`document: 'doc:html' — HTML del
// lienzo (el HTML ES el modelo)`), así que el mismo documento se abre en el navegador y
// aquí, y guardar desde cualquiera de los dos tiene que dejarlo igual.
//
// De eso se encarga `rico`: edita el árbol del HTML tocando SOLO el bloque editado, y
// declara editable un documento únicamente si entiende cada etiqueta, cada atributo y
// cada propiedad de estilo que trae, y si escribirlo y volverlo a leer da el mismo árbol.
// Lo demás —una imagen, una tabla, el control de cambios— se ABRE y se lee, en solo
// lectura, y la franja lo dice.

// Las medidas del folio, de `canvas/metrics.ts` y `editor.css`. Van en PÍXELES en la hoja,
// así que el rem no las toca.
const (
	// AnchoPagina y AltoPagina son el A4 a 96 dpi y zoom 100 (210 × 297 mm).
	AnchoPagina float32 = 794
	AltoPagina  float32 = 1123
	// MargenPagina es el `Normal` de los tres de Disposición (48 / 96 / 128).
	MargenPagina float32 = 96
	// AireFolio es el `PAGE_GAP` de 32 del lienzo, arriba y abajo. En la web se divide
	// por el zoom dentro de la caja escalada para que en pantalla mida siempre 32.
	AireFolio float32 = 32
)

// Los colores de CONTENIDO del folio. No son tokens de la suite y no deben serlo: son
// locales de `editor.css` porque el papel es BLANCO en los dos temas.
var (
	// PapelBlanco es `--editor-page-bg`.
	PapelBlanco = rico.Papel
	// TintaContenido es el `color: #0a0a0a` de `.sytue-page`.
	TintaContenido = rico.Tinta
	// LienzoClaro y LienzoOscuro son `--editor-canvas-bg` en los dos temas: los mismos
	// del esqueleto de carga del editor, que es donde viven.
	LienzoClaro  = editor.MesaClara
	LienzoOscuro = editor.MesaOscura
	// LienzoSepia es `--editor-canvas-bg-sepia`, el «Sepia» de Vista. Solo está en el
	// `:root` claro de la hoja, así que en oscuro vale lo mismo.
	LienzoSepia = color.NRGBA{R: 0xEC, G: 0xE4, B: 0xD2, A: 0xFF}
	// CortePagina es `--editor-page-break`: rgba(15, 23, 42, 0.3), la raya de dos
	// píxeles que marca cada alto de A4 cuando el documento pasa de una página.
	CortePagina = color.NRGBA{R: 15, G: 23, B: 42, A: 77}
)

// anchoContenido es lo que queda del A4 vertical entre sus dos márgenes `Normal`.
const anchoContenido = AnchoPagina - 2*MargenPagina

// Pagina es el `PageSetup` de la web más la decoración de «Disposición»: márgenes,
// orientación, tamaño, color del papel y numeración. Todo salvo la numeración se guarda en
// el documento, en la capa de la página ([rico.PaginaDoc]), como en la web.
type Pagina struct {
	Margen   float32 // 48, 96 o 128
	Apaisada bool
	Tamano   string      // una clave de TamanosPagina; "" con papel a medida
	Papel    color.NRGBA // A == 0: el blanco de siempre
	Numerar  bool
	// Ancho, Alto y Margenes son los de un documento que trae su página (un .docx importado):
	// mandan sobre Tamano, Apaisada y Margen mientras no se elija otro en la cinta.
	Ancho, Alto float32
	Margenes    [4]float32 // arriba, derecha, abajo, izquierda; todo 0 es Margen en los cuatro
	// Idioma es el del documento (`data-lang`); "" es el de la interfaz.
	Idioma string
}

// margenes son los cuatro márgenes: arriba, derecha, abajo, izquierda.
func (p Pagina) margenes() [4]float32 {
	if p.Margenes != ([4]float32{}) {
		return p.Margenes
	}
	return [4]float32{p.Margen, p.Margen, p.Margen, p.Margen}
}

// paginaDe es la página que guarda el documento, sobre la de ahora (de ella queda la numeración).
func paginaDe(d *rico.PaginaDoc, ahora Pagina) Pagina {
	p := PaginaPorDefecto()
	p.Numerar = ahora.Numerar
	if d == nil {
		return p
	}
	p.Ancho, p.Alto, p.Margenes, p.Apaisada = d.Ancho, d.Alto, d.Margenes, d.Ancho > d.Alto
	if m := d.Margenes; m[0] == m[1] && m[1] == m[2] && m[2] == m[3] {
		p.Margen, p.Margenes = m[0], [4]float32{}
	}
	cerca := func(a, b float32) bool { return a-b < 2 && b-a < 2 }
	for nombre, t := range TamanosPagina {
		if (cerca(t[0], d.Ancho) && cerca(t[1], d.Alto)) || (cerca(t[1], d.Ancho) && cerca(t[0], d.Alto)) {
			p.Tamano, p.Ancho, p.Alto = nombre, 0, 0
		}
	}
	if c, ok := editor.Hex(d.Color); ok {
		p.Papel = c
	}
	p.Idioma = d.Idioma
	return p
}

// paginaDoc es lo que se guarda de p: la página entera, o nil si es la de por defecto.
func paginaDoc(p Pagina) *rico.PaginaDoc {
	p.Numerar = false
	if p == PaginaPorDefecto() {
		return nil
	}
	ancho, alto := p.medidas()
	d := &rico.PaginaDoc{Ancho: ancho, Alto: alto, Margenes: p.margenes(), Idioma: p.Idioma}
	if p.Papel.A > 0 {
		d.Color = hexDe(p.Papel)
	}
	return d
}

// TamanosPagina son los de `PAGE_SIZES`, en px a 96 dpi y vertical.
var TamanosPagina = map[string][2]float32{
	"a4": {AnchoPagina, AltoPagina}, "a3": {1123, 1587}, "a5": {559, 794}, "b5": {665, 945},
	"carta": {816, 1056}, "legal": {816, 1344},
}

// PaginaPorDefecto es la de la web al abrir: A4 vertical con el margen `Normal`.
func PaginaPorDefecto() Pagina { return Pagina{Margen: MargenPagina, Tamano: "a4"} }

// medidas son el ancho y el alto del folio con esa orientación.
func (p Pagina) medidas() (ancho, alto float32) {
	if p.Ancho > 0 && p.Alto > 0 {
		return p.Ancho, p.Alto
	}
	t, ok := TamanosPagina[p.Tamano]
	if !ok {
		t = TamanosPagina["a4"]
	}
	if p.Apaisada {
		return t[1], t[0]
	}
	return t[0], t[1]
}

// Folio es el lienzo de Docus: la página A4 sobre el fondo greige, con su regla, y el
// editor de texto enriquecido que la web tiene en su contenteditable.
//
// Implementa [editor.Lienzo], que es la única costura con el cromo.
type Folio struct {
	widget.BaseWidget

	ctx *editor.Contexto
	doc *rico.Documento
	// crudo es el HTML tal cual llegó: lo que se devuelve si el documento no se entiende.
	crudo string

	bloques []rico.Bloque
	cajas   []caja
	alto    float32 // el del contenido, sin los márgenes de la página

	// cur es donde está el cursor y anc donde empezó la selección; iguales, no hay.
	cur, anc punto
	// ed es el bloque del cursor abierto para editar. Se conserva entre teclas porque
	// guarda la marca pedida con el cursor quieto («negrita» y a escribir).
	ed *rico.Edicion
	// xObjetivo es la columna a la que vuelven las flechas arriba y abajo.
	xObjetivo    float32
	hayObjetivo  bool
	mayus        bool // Mayús pulsada: las flechas y el clic extienden la selección
	enfocado     bool
	conCursor    bool // alguien ha puesto el cursor: hasta entonces la cinta no refleja nada
	caretVisible bool
	parpadeo     *fyne.Animation
	porRaton     bool // el último clic ya colocó el cursor en MouseDown

	// GuardarFichero deja en las descargas lo que se exporta aquí mismo (un dibujo); nil, no se
	// ofrece.
	GuardarFichero func(nombre string, datos []byte)
	// ComentarDibujo manda un comentario anclado al dibujo con ese identificador; nil, no se
	// ofrece.
	ComentarDibujo func(id string, d destinoDibujo, cuerpo string, listo func(error))

	hist    historial
	cambios int

	// pagina es la disposición de la página; ver [Pagina].
	pagina Pagina
	// caja, si no es nil, es el folio SIN página: el texto de una caja de otro lienzo
	// (ver [Caja]). Manda sobre `pagina`.
	caja *Caja
	// zoomPuesto es el último zoom que puso el ajuste al ancho: si `ctx.Zoom` ya no es
	// este, lo ha cambiado la persona y el ajuste se retira. -1 marca una elección
	// explícita incluso cuando coincide con el último porcentaje automático.
	zoomPuesto int
	// ajustandoZoom distingue la actualización automática de una elección manual
	// del mismo porcentaje. La elección manual siempre retira el ajuste al ancho.
	ajustandoZoom bool

	// resaltes son las coincidencias de «Buscar» y activa la que se está viendo;
	// ocultos, que el panel está cerrado y no se pintan, y buscado, la última consulta,
	// para repintarlas al volver a abrirlo.
	resaltes []coincidencia
	activa   int
	ocultos  bool
	buscado  struct {
		q              string
		mayus, palabra bool
		expresion      bool
		fallo          string // la clave de por qué la expresión no vale, o ""
	}
	// esquema es el estado del panel «Esquema» (esquema.go).
	esquema esquema
	// ancla es lo anclado al comentario que se señala en el panel, y revisado el cambio
	// en foco del panel «Revisión».
	ancla    []coincidencia
	revisado []coincidencia
	buscador *editor.Buscador
	ajustes  *panelAjustes // el cuerpo de «Ajustes», hecho la primera vez que se pide
	revisor  *revisor

	// Autor es quien firma las marcas del control de cambios: el de la sesión. Vacío, la
	// reserva de la web.
	Autor rico.Autor

	// sel es la imagen seleccionada (su bloque y su runa) y arrastre, el de uno de sus
	// tiradores o el de moverla (imagen.go).
	sel      *punto
	arrastre *arrastreImagen
	// tiradorTexto es el de la selección que lleva el dedo en un táctil (`tactil.go`).
	tiradorTexto int
	// previa es el registro de la combinación que se está viendo (la vista previa), o nil.
	previa *int

	// laminas son las imágenes pintadas la última vez, por su src (y cuántas van antes
	// con el mismo): ver [Folio.lamina]. Con su cerrojo: en las pruebas se repinta desde
	// más de una rutina.
	laminas   map[string]*canvas.Image
	laminasMu sync.Mutex

	pag *pagina
	pr  *paginaRenderer
	// palabras/ultimaPag cachean el recuento de palabras y la última página vista para que
	// desplazarse no serialice ni relea el documento en cada evento de rueda.
	palabras        int
	palabrasValidas bool
	ultimaPagUnidad int
	ultimaPagTotal  int
	// enlaceAbierto es el panel del enlace que abrió Ctrl+K, o nil (lo miran las pruebas).
	enlaceAbierto *ui.Emergente
	scroll        *container.Scroll
	autoArrastre  ui.AutoScrollArrastre
	envoltorio    *container.ThemeOverride

	// AlEditar se llama tras CADA cambio del documento: quien lo pone programa el
	// guardado. nil en solo lectura.
	AlEditar func()
	// AlGuardarYa es Ctrl/Cmd+S: adelantar el guardado que ya está programado.
	AlGuardarYa func()
	// AlCursor se llama cuando el cursor, la selección o el documento cambian (como el
	// `selectionchange` de la web): la coedición manda el cursor propio y recoloca los
	// ajenos. avisado es lo último que se avisó.
	AlCursor func(editado bool)
	avisado  estadoCursor
	// pares son los cursores de los demás que se pintan (`cursores.go`).
	pares []parFolio
	// LeerHTML lee el HTML del portapapeles del sistema para pegar con formato (`pegar.go`);
	// nil, `portapapeles.HTML`. Lanzar lo corre fuera del hilo de la interfaz; nil, en una
	// rutina. Las pruebas cambian los dos.
	LeerHTML func() (string, error)
	Lanzar   func(func())
	// PonerHTML copia con formato (`copiar.go`); nil, `portapapeles.CopiarConFormato`. Las
	// pruebas lo cambian para no pisar lo que tenga copiado quien las corre.
	PonerHTML func(html, texto string) error
	// Programar corre f dentro de d en el hilo de la interfaz. Las pruebas lo cambian
	// para no depender del reloj.
	Programar        func(d time.Duration, f func())
	formatoPendiente bool
	ultimoFormato    editor.Formato
	// campoPuesto es el texto que lleva ahora el número de página, o "" si no hay.
	campoPuesto string
	// brocha es «Copiar formato» armado: el estilo copiado, o nil. brochaDe es la
	// selección de la que se copió (ver `brocha.go`).
	brocha   *rico.Estilo
	brochaDe [2]punto
	// rellenando es el modo «Rellenar formulario» (`formularios.go`): el folio no se escribe y
	// sus campos responden. campoFoco es el campo con el foco del teclado (-1, ninguno), y
	// panelCampo el menú del desplegable o el campo del texto que esté abierto; opcionesCampo
	// y entradaCampo son lo que lleva, para las pruebas.
	rellenando    bool
	campoFoco     int
	panelCampo    *ui.Emergente
	opcionesCampo []*ui.ElementoMenu
	entradaCampo  *ui.Entrada
	// modoMovil activa el reflujo de lectura/edición al ancho de la vista (OnlyOffice Mobile)
	// sin modificar `pagina` ni el HTML serializado; modoLectura bloquea la edición.
	modoMovil    bool
	modoLectura  bool
	anchoReflujo float32
}

var (
	_ fyne.Widget   = (*Folio)(nil)
	_ editor.Lienzo = (*Folio)(nil)
)

// NuevoFolio crea el lienzo. El contexto se guarda para leer el zoom, la regla y el
// permiso; puede ser nil en un guardián.
func NuevoFolio(ctx *editor.Contexto) *Folio {
	f := &Folio{ctx: ctx, doc: rico.Parse(""), caretVisible: true, pagina: PaginaPorDefecto(), zoomPuesto: 100, campoFoco: -1}
	f.ExtendBaseWidget(f)
	f.pag = &pagina{f: f}
	f.pag.ExtendBaseWidget(f.pag)
	f.scroll = container.NewScroll(f.pag)
	// Sin las sombras que `container.Scroll` pinta en el borde por donde sigue el
	// contenido: la web no las tiene, y sobre el greige se ven como una raya oscura.
	f.envoltorio = container.NewThemeOverride(f.scroll, tema.SinSombras{})
	if ctx != nil {
		f.modoMovil = ctx.ModoMovil
		f.modoLectura = ctx.ModoLectura
		ctx.AlModoMovil = func(reflujo, lectura bool) {
			f.PonerModoMovil(reflujo)
			f.PonerModoLectura(lectura)
		}
	}
	f.scroll.OnScrolled = func(off fyne.Position) {
		unidad, total := f.paginas()
		cambioPag := unidad != f.ultimaPagUnidad || total != f.ultimaPagTotal
		if cambioPag {
			f.ultimaPagUnidad, f.ultimaPagTotal = unidad, total
		}
		rehecho := false
		if cambioPag && f.campoPuesto != "" && f.textoCampo() != f.campoPuesto {
			f.actualizarCampoPagina()
			rehecho = true
		}
		if !rehecho && f.pr != nil && f.pr.necesitaVentana(off.Y) {
			f.pr.repintarVentana()
		}
		if cambioPag && f.ctx != nil && f.ctx.RefrescarEstado != nil {
			f.ctx.RefrescarEstado()
		}
	}
	f.Programar = func(d time.Duration, fn func()) {
		time.AfterFunc(d, func() { fyne.Do(fn) })
	}
	f.remaquetar()
	return f
}

// Objeto es el propio folio: el cromo lo coloca sin envolverlo.
func (f *Folio) Objeto() fyne.CanvasObject { return f }

// Cargar lee el HTML y dice si lo entiende ENTERO. Uno que no se entiende se abre y se
// lee, pero en solo lectura: el cromo enseña la franja y no deja guardar.
func (f *Folio) Cargar(contenido string) bool {
	f.crudo = contenido
	f.doc = rico.ParseCon(contenido, f.hoja())
	entendido := f.doc.Editable()
	switch {
	case f.ctx == nil:
	case entendido:
		f.ctx.SinMotivo() // el de la carga anterior no vale para esta
	default:
		f.ctx.NoSabeEditar("docus", f.doc.NoEntendido())
	}
	if entendido {
		f.doc.Asegurar()
	}
	f.cur, f.anc, f.ed, f.conCursor = punto{}, punto{}, nil, false
	f.resaltes, f.revisado, f.sel, f.arrastre, f.previa = nil, nil, nil, nil, nil
	if f.revisor != nil {
		f.revisor.activa = -1
		f.revisor.pintar()
	}
	f.hist = historial{}
	f.cambios = 0
	f.palabrasValidas = false
	f.ultimaPagUnidad, f.ultimaPagTotal = 0, 0
	f.laminasMu.Lock()
	f.laminas = nil
	f.laminasMu.Unlock()
	f.pagina = paginaDe(f.doc.PaginaDe(), f.pagina)
	f.remaquetar()
	return entendido
}

// Fusionar pone el documento que deja la coedición sin perder el sitio: el cursor y la
// selección se quedan en su bloque y su posición, acotados a lo que haya, y la cuenta de
// cambios no se mueve. El historial sí se vacía: deshacer por encima de lo que acaba de
// escribir otro se lo llevaría por delante.
func (f *Folio) Fusionar(contenido string) bool {
	cur, anc, con, cambios := f.cur, f.anc, f.conCursor, f.cambios
	ok := f.Cargar(contenido)
	f.cambios = cambios
	acotar := func(p punto) punto {
		p.b = max(0, min(p.b, len(f.bloques)-1))
		p.p = max(0, min(p.p, f.largo(p.b)))
		return p
	}
	f.cur, f.anc, f.conCursor = acotar(cur), acotar(anc), con
	f.Refresh()
	return ok
}

// Serializar devuelve el HTML. Con un documento que no se entiende —o que tras editar ya
// no se leería igual— devuelve lo que llegó, sin tocarlo.
func (f *Folio) Serializar() string {
	if f.doc == nil || !f.doc.Guardable() {
		return f.crudo
	}
	return f.doc.HTML()
}

// Cambios cuenta las ediciones desde que se cargó: quien guarda compara con lo guardado.
func (f *Folio) Cambios() int { return f.cambios }

// Documento es el modelo, para los guardianes.
func (f *Folio) Documento() *rico.Documento { return f.doc }

// Estadisticas son la página actual, el total y las palabras, como las cuenta la web:
// las páginas son el alto del folio continuo entre el de un A4, y la actual sale del
// desplazamiento. Las palabras se cachean hasta la siguiente carga o edición para que
// desplazarse no serialice el documento en cada fotograma.
func (f *Folio) Estadisticas() (unidad, total, palabras int) {
	unidad, total = f.paginas()
	f.ultimaPagUnidad, f.ultimaPagTotal = unidad, total
	if !f.palabrasValidas {
		f.palabras = f.contarPalabras()
		f.palabrasValidas = true
	}
	return unidad, total, f.palabras
}

// contarPalabras evita Guardable (que reparsea y compara el DOM entero) al solo leer
// las palabras para la barra de estado o el diálogo de recuento.
func (f *Folio) contarPalabras() int {
	if f.doc != nil && f.doc.Editable() {
		return Palabras(f.doc.HTML())
	}
	return Palabras(f.crudo)
}

// paginas son la página que se está viendo y el total.
func (f *Folio) paginas() (unidad, total int) {
	papel := f.altoPapel()
	_, altoPag := f.pagina.medidas()
	total = max(int((papel+altoPag-1)/altoPag), 1)
	z := f.escala()
	unidad = int((f.scroll.Offset.Y-AireFolio)/(altoPag*z)) + 1
	return min(max(unidad, 1), total), total
}

// Palabras cuenta las palabras EXACTAMENTE como la web (`countWords` de
// `state/useDocument.ts`): fuera los `<script>`, cada etiqueta por un ESPACIO, y a partir
// por blancos. Cambiar la etiqueta por un espacio no es lo mismo que quitarla: en
// «…<strong>dos fines de semana</strong>, sin…» la coma queda suelta y cuenta como una
// palabra más. Se replica y no se mejora: la cifra sale en la barra de estado de los dos
// sitios, y dos números distintos para el mismo documento es peor que uno discutible.
//
// El navegador lee el texto con las entidades ya resueltas: «d&nbsp;e» son dos palabras
// para el `\s` de `countWords`, y sin desescapar aquí eran una. Por eso también se parte
// con [editor.RecuentoDelTexto] (el `\s` de JavaScript) y no con `strings.Fields`: la
// selección de todo el documento no puede decir más palabras que el documento.
func Palabras(fuente string) int {
	fuente = reScript.ReplaceAllString(fuente, " ")
	return editor.RecuentoDelTexto(html.UnescapeString(reEtiqueta.ReplaceAllString(fuente, " "))).Palabras
}

var (
	reEtiqueta = expresion.Perezosa(`<[^>]+>`)
	reScript   = expresion.Perezosa(`(?is)<script.*?</script>`)
)

// Medidas del folio en «Vista móvil» (reflujo), de `editor.css`
// (`.sytue-page[data-mobile-reflow]`): `padding: 20px 18px 88px; border-radius: 10px`.
const (
	MargenReflujoArriba float32 = 20
	MargenReflujo       float32 = 18
	MargenReflujoAbajo  float32 = 88
	RadioReflujo        float32 = 10
	AireReflujo         float32 = 10
)

// anchoVentana devuelve el ancho de la ventana si el folio está montado, o su propio
// ancho cuando se prueba suelto.
func (f *Folio) anchoVentana() float32 {
	if app := fyne.CurrentApp(); app != nil {
		if c := app.Driver().CanvasForObject(f); c != nil && c.Size().Width > 0 {
			return c.Size().Width
		}
	}
	return f.Size().Width
}

// enReflujo dice si el folio se maqueta fluido al ancho de la vista móvil (<768 px,
// paridad con `useIsNarrow()` en `PageCanvas.tsx`).
func (f *Folio) enReflujo() bool {
	w := f.anchoVentana()
	return f.modoMovil && f.caja == nil && f.anchoReflujo > 0 && w > 0 && w < ui.CorteMD
}

// enLectura dice si el modo lectura móvil bloquea la edición (<768 px, o sin ventana en pruebas).
func (f *Folio) enLectura() bool {
	w := f.anchoVentana()
	return f.modoLectura && (w == 0 || w < ui.CorteMD)
}

// ModoMovil indica si el modo reflujo móvil está activo.
func (f *Folio) ModoMovil() bool { return f.modoMovil }

// PonerModoMovil activa o desactiva el reflujo al ancho de la vista sin alterar `f.pagina`.
func (f *Folio) PonerModoMovil(activo bool) {
	if f.modoMovil == activo {
		return
	}
	f.modoMovil = activo
	if activo && f.anchoReflujo == 0 && f.Size().Width > 0 && f.anchoVentana() < ui.CorteMD {
		f.anchoReflujo = max(f.Size().Width-2*AireReflujo, 180)
	} else if !activo {
		f.anchoReflujo = 0
	}
	if f.ctx != nil {
		f.ctx.ModoMovil = activo
	}
	f.remaquetar()
	f.pag.Refresh()
	f.scroll.Refresh()
	f.Refresh()
}

// PonerModoLectura activa o desactiva el modo lectura móvil (solo lectura visual).
func (f *Folio) PonerModoLectura(activo bool) {
	if f.modoLectura == activo {
		return
	}
	f.modoLectura = activo
	if f.ctx != nil {
		f.ctx.ModoLectura = activo
	}
	f.refrescarCaret()
	f.Refresh()
}

func (f *Folio) escala() float32 {
	if f.caja != nil {
		return f.caja.Escala
	}
	if f.enReflujo() {
		return 1
	}
	if f.ctx == nil || f.ctx.Zoom <= 0 {
		return 1
	}
	return float32(f.ctx.Zoom) / 100
}

func (f *Folio) conRegla() bool { return f.ctx != nil && f.ctx.Regla && !f.enReflujo() }

// editable dice si se puede escribir: el documento se entiende y el permiso lo deja.
func (f *Folio) editable() bool {
	return f.doc != nil && f.doc.Editable() && (f.ctx == nil || !f.ctx.SoloLectura) && f.previa == nil && !f.rellenando && !f.enLectura()
}

// altoPapel es el folio continuo: el contenido con sus dos márgenes, y un A4 como mínimo.
func (f *Folio) altoPapel() float32 {
	if f.caja != nil {
		return f.caja.Alto
	}
	if f.enReflujo() {
		return max(f.alto+MargenReflujoArriba+MargenReflujoAbajo, 240)
	}
	_, alto := f.pagina.medidas()
	m := f.pagina.margenes()
	return max(alto, f.alto+m[0]+m[2])
}

// anchoTexto es lo que queda del folio entre sus dos márgenes.
func (f *Folio) anchoTexto() float32 {
	if f.caja != nil {
		return max(f.caja.Ancho-2*f.caja.Relleno, 1)
	}
	if f.enReflujo() {
		return max(f.anchoReflujo-2*MargenReflujo, 140)
	}
	ancho, _ := f.pagina.medidas()
	m := f.pagina.margenes()
	return ancho - m[1] - m[3]
}

// Pagina es la disposición de ahora.
func (f *Folio) Pagina() Pagina { return f.pagina }

// GuardarPagina pone la página y la guarda en el documento, en su capa, con su paso de
// deshacer: es lo que hace la cinta. La numeración no se guarda: es de la vista.
func (f *Folio) GuardarPagina(p Pagina) {
	antes := paginaDoc(f.pagina)
	f.PonerPagina(p)
	ahora := paginaDoc(p)
	if !f.editable() || (antes == nil && ahora == nil) || (antes != nil && ahora != nil && *antes == *ahora) {
		return
	}
	f.antesDeCambiar(false)
	f.doc.PonerPaginaDoc(ahora)
	f.reestructurado()
}

// IdiomaDocumento es el idioma que guarda el documento ("" sin él) y si se puede cambiar:
// el `<select>` de la barra de estado.
func (f *Folio) IdiomaDocumento() (string, bool) { return f.pagina.Idioma, f.editable() }

// PonerIdiomaDocumento lo guarda en la capa de la página, como el resto de la página.
func (f *Folio) PonerIdiomaDocumento(idioma string) {
	if !i18n.IsLocale(idioma) || !f.editable() || idioma == f.pagina.Idioma {
		return
	}
	p := f.pagina
	p.Idioma = idioma
	f.GuardarPagina(p)
}

var _ editor.LienzoConIdioma = (*Folio)(nil)

// PonerPagina cambia la disposición y remaqueta: el texto se reparte al ancho nuevo.
func (f *Folio) PonerPagina(p Pagina) {
	f.pagina = p
	f.remaquetar()
	f.pag.Refresh()
	f.scroll.Refresh()
	if f.ctx != nil && f.ctx.RefrescarEstado != nil {
		f.ctx.RefrescarEstado()
	}
}

// remaquetar vuelve a leer los bloques y a repartirlos en líneas, y repinta.
//
// Recorre el documento ENTERO en cada tecla, pero los párrafos que no han cambiado no se
// rehacen: sus líneas se toman de lo ya maquetado (maquetados.go). Con mil párrafos son
// 4,4 ms por tecla, MEDIDO el 2026-12-27 (BenchmarkDocusTecla); al principio eran 45.
func (f *Folio) remaquetar() {
	f.bloques = f.doc.Bloques()
	campo := f.rotularCampos()
	f.cajas, f.alto = maquetar(f.bloques, f.anchoTexto())
	if campo != "" && f.textoCampo() != campo {
		// El documento ha cambiado de páginas al maquetarlo: el número se rehace una vez.
		f.rotularCampos()
		f.cajas, f.alto = maquetar(f.bloques, f.anchoTexto())
	}
	f.colocarRegiones()
	f.pag.Refresh()
}

// actualizarCampoPagina actualiza el rótulo de `[data-page-field]` al cruzar de página
// sin volver a recorrer el DOM con `f.doc.Bloques()`.
func (f *Folio) actualizarCampoPagina() {
	f.rotularCampos()
	f.cajas, f.alto = maquetar(f.bloques, f.anchoTexto())
	f.colocarRegiones()
	f.pag.Refresh()
}

// traducir es la traducción de una clave, o la clave sin contexto (las pruebas).
func (f *Folio) traducir(clave string) string {
	if f.ctx == nil {
		return clave
	}
	return f.ctx.Traducir(clave)
}

// textoCampo es `pageFieldText`: «Página X de Y» con la página que se está viendo, que
// es lo que la web escribe en cada `[data-page-field]` al desplazarse.
func (f *Folio) textoCampo() string {
	unidad, total := f.paginas()
	if f.ctx == nil {
		return "status.page"
	}
	return f.ctx.Traducir("status.page", i18n.Vars{"page": unidad, "pages": total})
}

// rotularCampos pone el texto de cada número de página en su tramo, y devuelve el que ha
// puesto ("" si el documento no lleva ninguno).
func (f *Folio) rotularCampos() string {
	texto := ""
	for i := range f.bloques {
		for j := range f.bloques[i].Tramos {
			t := &f.bloques[i].Tramos[j]
			if reg := f.registroPrevia(); reg != nil && t.Campo != "" {
				t.Rotulo = reg[t.Campo]
			}
			if t.CampoPagina {
				if texto == "" {
					texto = f.textoCampo()
				}
				t.Rotulo = texto
				if t.FormatoPagina.Valor() != "" { // con su formato, solo el número: «iii»
					unidad, _ := f.paginas()
					t.Rotulo = t.FormatoPagina.Escrito(unidad)
				}
			}
		}
	}
	f.campoPuesto = texto
	return texto
}

// colocarRegiones lleva el pie a su sitio: pegado al fondo del papel, que es donde lo pone
// su `bottom`, se alargue lo que se alargue el documento.
func (f *Folio) colocarRegiones() {
	for i := range f.cajas {
		if c := &f.cajas[i]; c.b.Region == rico.Pie {
			m := f.pagina.margenes()
			c.y = f.altoPapel() - m[0] - m[2] + asomaRegion - c.alto
		}
	}
}

// MinSize deja que el cromo decida: el folio se desplaza por dentro.
func (f *Folio) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(0, 0)
}

// CreateRenderer pone el fondo del lienzo y, encima, el desplazamiento con la página.
func (f *Folio) CreateRenderer() fyne.WidgetRenderer {
	return &folioRenderer{f: f, fondo: canvas.NewRectangle(f.lienzo())}
}

// lienzo es el fondo de detrás del folio: el greige, el de oscuro o el sepia de Vista.
func (f *Folio) lienzo() color.NRGBA {
	switch {
	case f.caja != nil:
		return color.NRGBA{} // la caja va sobre su diapositiva: sin fondo propio
	case f.ctx != nil && f.ctx.Sepia:
		return LienzoSepia
	case tema.De(fyne.CurrentApp().Settings().ThemeVariant()) == tema.Oscuro:
		return LienzoOscuro
	}
	return LienzoClaro
}

// HuecoAjuste es el `FIT_GAP` de «Ajustar al ancho»: lo que se deja libre a los lados.
const HuecoAjuste = 48

// AjustarAlAncho es «Ajustar al ancho»: el zoom que hace caber el folio en el ancho
// del lienzo, en pasos de 5 (`Math.round(avail / pageW * 20) * 5`).
func (f *Folio) AjustarAlAncho() {
	disponible := f.scroll.Size().Width - HuecoAjuste
	ancho, _ := f.pagina.medidas()
	if f.ctx == nil || disponible <= 0 {
		return
	}
	f.ctx.PonerZoom(int(disponible/ancho*20+0.5) * 5)
}

// ajusteInicial encuadra el folio al abrir: el papel entero a lo ancho, como la web. Con
// el dedo y el teléfono TUMBADO no baja de 75%: con tan poco alto lo que se hace es leer,
// el cuerpo normal de 16 conserva 12 dp y el papel A4 se alcanza con el scroll en dos
// ejes. De pie abría también al 75 % y el papel no cabía a lo ancho (auditoría del
// 2026-11-24): se ve entero y se acerca con los dedos o con el zoom.
//
// La web lo hace UNA vez, cuando el lienzo ya mide lo que va a medir. Aquí el primer
// Layout llega con la ventana aún en su tamaño mínimo (SetContent va antes que Resize),
// así que no vale la primera medida: el ajuste sigue al ancho MIENTRAS nadie haya
// tocado el zoom a mano —que es cuando `ctx.Zoom` deja de ser el último que puso él—, y
// vuelve a 100 si luego el folio cabe.
func (f *Folio) ajusteInicial(ancho float32) {
	if ancho <= 0 || f.caja != nil || f.ctx == nil || f.ctx.Zoom != f.zoomPuesto {
		return
	}
	disponible := ancho - AireFolio
	pag, _ := f.pagina.medidas()
	z := 100
	if disponible < pag {
		z = max(int(disponible/pag*100), editor.ZoomMin)
	}
	if ui.EsTactil() && f.apaisado() {
		z = max(z, 75)
	}
	if z == f.ctx.Zoom {
		return
	}
	f.zoomPuesto = z
	// Fuera del Layout: cambiar el zoom recompone el marco, que es quien está colocando.
	fyne.Do(func() {
		if f.ctx.Zoom != z && f.zoomPuesto == z {
			seguirCursor := f.cursorEnVista()
			f.ajustandoZoom = true
			f.ctx.PonerZoom(z)
			f.ajustandoZoom = false
			if seguirCursor {
				f.asegurarVisible()
			}
		}
	})
}

// apaisado es la ventana más ancha que alta: el teléfono tumbado.
func (f *Folio) apaisado() bool {
	c := fyne.CurrentApp().Driver().CanvasForObject(f)
	if c == nil {
		return false
	}
	t := c.Size()
	return t.Width > t.Height
}

// ZoomExplicito retira el encuadre automático cuando la persona elige un porcentaje,
// aunque sea el mismo que éste había elegido. No cambia la página ni el documento.
func (f *Folio) ZoomExplicito() {
	if !f.ajustandoZoom {
		f.zoomPuesto = -1
	}
}

// cursorEnVista distingue editar de leer otra zona con el foco conservado. Un
// cambio de viewport sólo sigue el cursor que ya se estaba viendo.
func (f *Folio) cursorEnVista() bool {
	if !f.enfocado || !f.conCursor {
		return false
	}
	x, y, alto, ok := f.caretEnPagina()
	off, vista := f.scroll.Offset, f.scroll.Size()
	return ok && vista.Width > 0 && vista.Height > 0 &&
		x >= off.X && x <= off.X+vista.Width && y >= off.Y && y+alto <= off.Y+vista.Height
}

type folioRenderer struct {
	f     *Folio
	fondo *canvas.Rectangle
}

func (r *folioRenderer) MinSize() fyne.Size { return r.f.MinSize() }
func (r *folioRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.f.envoltorio}
}
func (r *folioRenderer) Destroy() {}

func (r *folioRenderer) Layout(t fyne.Size) {
	seguirCursor := r.f.cursorEnVista()
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	r.f.envoltorio.Move(fyne.NewPos(0, 0))
	r.f.envoltorio.Resize(t)
	estrecho := r.f.anchoVentana() < ui.CorteMD
	// El desplazador ya ha medido la página con el ancho de antes (`envoltorio.Resize`):
	// si el reflujo cambia, se le pide que vuelva a medir, o el papel de 354 quedaba
	// centrado en el A4 de 794 y cortado por la derecha al estrechar la ventana.
	if r.f.modoMovil && t.Width > 0 && estrecho {
		nuevo := max(t.Width-2*AireReflujo, 180)
		if nuevo != r.f.anchoReflujo {
			r.f.anchoReflujo = nuevo
			r.f.remaquetar()
			r.f.scroll.Refresh()
		}
	} else {
		if r.f.anchoReflujo != 0 {
			r.f.anchoReflujo = 0
			r.f.remaquetar()
			r.f.scroll.Refresh()
		}
		r.f.ajusteInicial(t.Width)
	}
	if seguirCursor {
		r.f.asegurarVisible()
	}
}

func (r *folioRenderer) Refresh() {
	r.fondo.FillColor = r.f.lienzo()
	r.fondo.Refresh()
	r.f.pag.Refresh()
	r.f.scroll.Refresh()
}

// ---- la página ----

// pagina es lo que se desplaza: el aire de arriba, la regla, el papel con el texto, y el
// aire de abajo. Es la que recibe el teclado y el ratón (escribir.go).
type pagina struct {
	widget.BaseWidget
	f                      *Folio
	arrastrando, cancelado bool
	enCasilla              bool // el ratón está sobre la casilla de una lista
}

// origen es la esquina de la caja de CONTENIDO del papel dentro de la página, en px de
// pantalla: el folio centrado, más la regla, más el margen.
func (p *pagina) origen() (x, y float32) {
	f := p.f
	z := f.escala()
	if f.caja != nil {
		return f.caja.Relleno * z, f.caja.arriba(f.alto) * z
	}
	if f.enReflujo() {
		izq := max((p.Size().Width-f.anchoReflujo)/2, 0)
		return izq + MargenReflujo, AireReflujo + MargenReflujoArriba
	}
	ancho, _ := f.pagina.medidas()
	izq := max((p.Size().Width-ancho*z)/2, 0)
	arr := AireFolio
	if f.conRegla() {
		arr += AltoRegla * z
	}
	m := f.pagina.margenes()
	return izq + m[3]*z, arr + m[0]*z
}

func (p *pagina) MinSize() fyne.Size {
	p.ExtendBaseWidget(p)
	f := p.f
	z := f.escala()
	if f.caja != nil {
		return fyne.NewSize(f.caja.Ancho*z, f.caja.Alto*z)
	}
	if f.enReflujo() {
		return fyne.NewSize(f.anchoReflujo, 2*AireReflujo+f.altoPapel())
	}
	alto := 2*AireFolio + f.altoPapel()*z
	if f.conRegla() {
		alto += AltoRegla * z
	}
	ancho, _ := f.pagina.medidas()
	return fyne.NewSize(ancho*z, alto)
}

func (p *pagina) CreateRenderer() fyne.WidgetRenderer {
	regla := NuevaRegla()
	regla.Cambiar, regla.Traducir = p.f.sangrarConRegla, p.f.traducir
	// La sombra va en tramos: el papel mide lo que el documento entero (ui/sombratramos.go).
	r := &paginaRenderer{
		p:      p,
		sombra: ui.NuevaSombraCon(editor.CapasSombraPagina, 0).EnTramos(),
		borde:  canvas.NewRectangle(color.NRGBA{}),
		papel:  canvas.NewRectangle(PapelBlanco),
		regla:  regla,
		caret:  canvas.NewRectangle(color.NRGBA{}),
	}
	p.f.pr = r
	r.actualizarObjetos()
	r.Refresh()
	return r
}

type paginaRenderer struct {
	p          *pagina
	sombra     *ui.Sombra
	borde      *canvas.Rectangle
	papel      *canvas.Rectangle
	regla      *Regla
	caret      *canvas.Rectangle
	dyn        []fyne.CanvasObject
	objetos    []fyne.CanvasObject
	ultimaPos  fyne.Position
	ventArriba float32
	ventAbajo  float32
	ventActiva bool
}

func (r *paginaRenderer) MinSize() fyne.Size { return r.p.MinSize() }

func (r *paginaRenderer) Objects() []fyne.CanvasObject { return r.objetos }

// actualizarObjetos recompone el slice que Fyne recorre en cada fotograma sin reservar
// uno nuevo en cada llamada a Objects().
func (r *paginaRenderer) actualizarObjetos() {
	r.objetos = r.objetos[:0]
	if r.p.f.caja != nil {
		r.objetos = append(r.objetos, r.dyn...)
		r.objetos = append(r.objetos, r.caret)
		return
	}
	r.objetos = append(r.objetos, r.sombra.Objeto(), r.borde, r.papel)
	if r.p.f.conRegla() {
		r.objetos = append(r.objetos, r.regla)
	}
	r.objetos = append(r.objetos, r.dyn...)
	r.objetos = append(r.objetos, r.caret)
}

func (r *paginaRenderer) ventanaVisible(papel fyne.Position, z float32) (yMinPapel, yMaxPapel float32) {
	f := r.p.f
	if f.caja != nil || f.scroll == nil || f.scroll.Size().Height <= 0 || z <= 0 {
		r.ventActiva = false
		return -1e9, 1e9
	}
	viewH := f.scroll.Size().Height
	offY := f.scroll.Offset.Y
	overscan := max(viewH, 600)
	arriba := max(offY-overscan, 0)
	abajo := offY + viewH + overscan
	r.ventArriba, r.ventAbajo, r.ventActiva = arriba, abajo, true
	return (arriba - papel.Y) / z, (abajo - papel.Y) / z
}

func (r *paginaRenderer) necesitaVentana(offY float32) bool {
	if !r.ventActiva || r.p.f.scroll == nil {
		return false
	}
	viewH := r.p.f.scroll.Size().Height
	if viewH <= 0 {
		return false
	}
	margen := max(viewH*0.35, 200)
	if r.ventArriba > 0 && offY < r.ventArriba+margen {
		return true
	}
	return offY+viewH > r.ventAbajo-margen && r.ventAbajo < r.p.Size().Height
}

func (r *paginaRenderer) repintarVentana() {
	f := r.p.f
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	yMin, yMax := r.ventanaVisible(r.ultimaPos, f.escala())
	r.dyn = pintarVentana(f, r.ultimaPos, v, yMin, yMax)
	r.actualizarObjetos()
	r.colocarCaret(v)
	canvas.Refresh(r.p)
}

func (r *paginaRenderer) Destroy() {}

func (r *paginaRenderer) Layout(t fyne.Size) {
	f := r.p.f
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if f.caja != nil {
		r.ultimaPos = fyne.NewPos(0, 0)
		r.ventActiva = false
		r.dyn = pintar(f, r.ultimaPos, v)
		r.actualizarObjetos()
		r.colocarCaret(v)
		return
	}
	z := f.escala()
	anchoPag, _ := f.pagina.medidas()
	arr := AireFolio
	if f.enReflujo() {
		anchoPag = f.anchoReflujo
		arr = AireReflujo
	}
	izq := max((t.Width-anchoPag*z)/2, 0)
	if f.conRegla() {
		// La regla va pegada encima del folio y se desplaza con él, como en la web
		// (allí `sticky` no convive con el transform del zoom).
		r.regla.Move(fyne.NewPos(izq, arr))
		r.regla.Resize(fyne.NewSize(anchoPag*z, AltoRegla*z))
		// ponytail: la regla tiene un margen para los dos lados; el izquierdo.
		if m := f.pagina.margenes()[3]; r.regla.Margen != m || r.regla.Ancho != anchoPag {
			r.regla.Margen, r.regla.Ancho = m, anchoPag
			r.regla.Refresh()
		}
		arr += AltoRegla * z
		// Los marcadores siguen al párrafo del cursor (`selectedBlock()`).
		var ind [3]float32
		if f.deTexto(f.cur.b) {
			b := f.bloques[f.cur.b].Base
			ind = [3]float32{b.MargenIzq, b.Sangria1, b.MargenDer}
		}
		if ind != [3]float32{r.regla.Izq, r.regla.Primera, r.regla.Der} {
			r.regla.Izq, r.regla.Primera, r.regla.Der = ind[0], ind[1], ind[2]
			r.regla.Refresh()
		}
	}
	pos := fyne.NewPos(izq, arr)
	r.ultimaPos = pos
	tam := fyne.NewSize(anchoPag*z, f.altoPapel()*z)
	if f.enReflujo() {
		r.sombra.Objeto().Hide()
		r.borde.CornerRadius = RadioReflujo
		r.borde.Move(pos)
		r.borde.Resize(tam)
		r.borde.Show()
		r.papel.CornerRadius = RadioReflujo - tema.Borde
		r.papel.Move(fyne.NewPos(pos.X+tema.Borde, pos.Y+tema.Borde))
		r.papel.Resize(fyne.NewSize(max(tam.Width-2*tema.Borde, 0), max(tam.Height-2*tema.Borde, 0)))
	} else {
		r.borde.Hide()
		r.sombra.Objeto().Show()
		r.sombra.Ajustar(pos, tam, v)
		r.papel.CornerRadius = 0
		r.papel.Move(pos)
		r.papel.Resize(tam)
	}
	yMin, yMax := r.ventanaVisible(pos, z)
	r.dyn = pintarVentana(f, pos, v, yMin, yMax)
	r.actualizarObjetos()
	r.colocarCaret(v)
}

// refrescarCaret enciende o apaga solo la raya del cursor sin reconstruir la página.
func (f *Folio) refrescarCaret() {
	if f.pr == nil {
		return
	}
	f.pr.colocarCaret(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
}

// colocarCaret pone el cursor: una raya de 1 px (a zoom 100) en el `caret-color` de la
// página, que es el primario de la suite, del alto de la letra donde está.
func (r *paginaRenderer) colocarCaret(v tema.Variante) {
	f := r.p.f
	if !f.enfocado || !f.caretVisible || f.haySeleccion() || !f.editable() {
		r.caret.Hide()
		return
	}
	x, y, alto, ok := f.caretEnPagina()
	if !ok {
		r.caret.Hide()
		return
	}
	r.caret.FillColor = tema.Color("primary", v)
	r.caret.Move(fyne.NewPos(x, y))
	r.caret.Resize(fyne.NewSize(max(f.escala(), 1), alto))
	r.caret.Show()
	r.caret.Refresh()
}

func (r *paginaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.borde.FillColor = tema.Color("border", v)
	r.borde.Refresh()
	r.papel.FillColor = PapelBlanco
	if c := r.p.f.pagina.Papel; c.A > 0 {
		r.papel.FillColor = c
	}
	r.Layout(r.p.Size())
	canvas.Refresh(r.p)
}

// ---- pintar ----

// pintar construye los objetos de la página: selección, resaltes, texto, subrayados,
// marcas de lista, barras de cita, reglas, bordes de tabla y cortes de página.
//
// ponytail: rehace todos los objetos en cada repintado. Fyne recorta lo que no se ve al
// pintar, así que lo que cuesta es crearlos; si un documento de cien páginas se nota al
// escribir, se reutilizan por línea.
func pintar(f *Folio, papel fyne.Position, v tema.Variante) []fyne.CanvasObject {
	return pintarVentana(f, papel, v, -1e9, 1e9)
}

func pintarVentana(f *Folio, papel fyne.Position, v tema.Variante, yMinPapel, yMaxPapel float32) []fyne.CanvasObject {
	z := f.escala()
	var objs []fyne.CanvasObject
	m := f.pagina.margenes()
	ox, oy := papel.X+m[3]*z, papel.Y+m[0]*z
	yMin, yMax := yMinPapel-m[0], yMaxPapel-m[0]
	anchoPag, altoPag := f.pagina.medidas()
	n := int((f.altoPapel() + altoPag - 1) / altoPag)
	if f.caja != nil {
		ox, oy = f.pag.origen()
		n = 0 // una caja no tiene páginas: ni cortes ni número
	} else if f.enReflujo() {
		ox, oy = papel.X+MargenReflujo, papel.Y+MargenReflujoArriba
		yMin, yMax = yMinPapel-MargenReflujoArriba, yMaxPapel-MargenReflujoArriba
		anchoPag = f.anchoReflujo
		n = 0 // el reflujo móvil es flujo continuo sin cortes de página A4
	}

	usadas := map[string]*canvas.Image{}
	// La marca de agua y el borde, detrás de todo lo demás, sobre el papel.
	objs = f.pintarDecoracionVentana(objs, papel, z, usadas, yMinPapel, yMaxPapel)
	// Los cortes: una raya de 2 px al final de cada alto de página, si hay más de una.
	for i := 1; i < n; i++ {
		yc := float32(i)*altoPag - 2
		if yc+2 < yMinPapel || yc > yMaxPapel {
			continue
		}
		r := canvas.NewRectangle(CortePagina)
		r.Move(fyne.NewPos(papel.X, papel.Y+yc*z))
		r.Resize(fyne.NewSize(anchoPag*z, 2*z))
		objs = append(objs, r)
	}
	// La numeración de Disposición: un solo pie con el total, centrado a 18 px del
	// borde de abajo, en `font-size: 11px`, `letter-spacing: 0.05em` y al 50 %.
	// ponytail: como en la web, el folio es continuo y hay UN pie, no uno por página.
	if f.pagina.Numerar && f.caja == nil {
		yNum := f.altoPapel() - 18 - 11*cajaFuente
		if yNum+11*cajaFuente >= yMinPapel && yNum <= yMaxPapel {
			tinta := TintaContenido
			tinta.A = 128
			num := canvas.NewText(strconv.Itoa(max(n, 1)), tinta)
			num.TextSize, num.FontSource = 11*z, tema.DocRegular
			w := num.MinSize().Width
			num.Move(fyne.NewPos(papel.X+(anchoPag*z-w)/2, papel.Y+yNum*z))
			objs = append(objs, num)
		}
	}

	objs = pintarMarcos(objs, f.cajas, ox, oy, z, yMin, yMax) // debajo de la selección y de los resaltes
	objs = f.pintarResaltesVentana(objs, ox, oy, z, v, yMin, yMax)
	// La de los demás también va debajo; sus carets y etiquetas, encima de todo.
	objs = f.pintarSeleccionesPares(objs, ox, oy, z, v)
	objs = f.pintarContenidoVentana(objs, papel, ox, oy, z, usadas, yMinPapel, yMaxPapel, yMin, yMax)
	objs = f.atenuar(objs, ox, oy, z, yMin, yMax)
	objs = f.pintarTiradoresTexto(f.pintarSeleccion(objs, ox, oy, z, v), v)
	return f.pintarCaretsPares(objs, ox, oy, z, v)
}

func (f *Folio) pintarResaltesVentana(objs []fyne.CanvasObject, ox, oy, z float32, v tema.Variante, yMin, yMax float32) []fyne.CanvasObject {
	agregar := func(col color.Color, rcs []rect) {
		for _, rc := range rcs {
			if rc.y+rc.h < yMin || rc.y > yMax {
				continue
			}
			r := canvas.NewRectangle(col)
			r.Move(fyne.NewPos(ox+rc.x*z, oy+rc.y*z))
			r.Resize(fyne.NewSize(rc.w*z, rc.h*z))
			objs = append(objs, r)
		}
	}
	// Las coincidencias de «Buscar», con los dos amarillos de la web.
	if !f.ocultos {
		for i, m := range f.resaltes {
			col := editor.ResalteBuscar
			if i == f.activa {
				col = editor.ResalteActivo
			}
			agregar(col, f.rectangulosEntre(punto{m.b, m.desde}, punto{m.b, m.hasta}))
		}
	}
	for _, lista := range []struct {
		ms  []coincidencia
		col color.NRGBA
	}{{f.ancla, color.NRGBA{R: 0xbf, G: 0xdb, B: 0xfe, A: 0xff}}, {f.revisado, ColorRevisado}} {
		for _, m := range lista.ms {
			agregar(lista.col, f.rectangulosEntre(punto{m.b, m.desde}, punto{m.b, m.hasta}))
		}
	}
	// La selección va DEBAJO del texto, como la del navegador.
	if f.haySeleccion() {
		sel := tema.Color("primary", v)
		sel.A = 64 // `color-mix(in srgb, var(--sytue-primary) 25%, transparent)`
		agregar(sel, f.rectangulosSeleccion())
	}
	return objs
}

// pintarContenido añade las cajas del folio con su contenido en el origen a escala 1.
// Las imágenes detrás del texto van sobre el papel y bajo todo lo demás; las de delante,
// encima de todo; las dos, en X e Y desde la esquina del papel. Lo usa [Lectura].
func (f *Folio) pintarContenido(objs []fyne.CanvasObject) []fyne.CanvasObject {
	usadas := map[string]*canvas.Image{}
	objs = pintarMarcos(objs, f.cajas, 0, 0, 1, -1e9, 1e9)
	return f.pintarContenidoVentana(objs, fyne.Position{}, 0, 0, 1, usadas, -1e9, 1e9, -1e9, 1e9)
}

func (f *Folio) pintarContenidoVentana(objs []fyne.CanvasObject, papel fyne.Position, ox, oy, z float32, usadas map[string]*canvas.Image, yMinPapel, yMaxPapel, yMin, yMax float32) []fyne.CanvasObject {
	objs = f.pintarAbsolutasVentana(objs, papel, z, false, usadas, yMinPapel, yMaxPapel)
	objs = f.pintarCajasVentana(objs, f.cajas, ox, oy, z, usadas, yMin, yMax)
	objs = f.pintarAbsolutasVentana(objs, papel, z, true, usadas, yMinPapel, yMaxPapel)
	return objs
}

// pintarCajas añade los bloques ya maquetados, con sus tablas y recuadros, con el
// contenido en (ox, oy).
func (f *Folio) pintarCajas(cajas []caja, ox, oy, z float32, usadas map[string]*canvas.Image) []fyne.CanvasObject {
	return f.pintarCajasVentana(pintarMarcos(nil, cajas, ox, oy, z, -1e9, 1e9), cajas, ox, oy, z, usadas, -1e9, 1e9)
}

func (f *Folio) pintarCajasVentana(objs []fyne.CanvasObject, cajas []caja, ox, oy, z float32, usadas map[string]*canvas.Image, yMin, yMax float32) []fyne.CanvasObject {
	var tabla *tablaMaq
	var recuadro *recuadroMaq
	for _, c := range cajas {
		if c.tabla != nil && c.tabla != tabla {
			tabla = c.tabla
			if tabla.y+tabla.alto >= yMin && tabla.y <= yMax {
				objs = pintarTablaVentana(objs, tabla, ox, oy, z, yMin, yMax)
			}
		}
		if c.recuadro != nil && c.recuadro != recuadro {
			recuadro = c.recuadro
			if recuadro.y+recuadro.alto >= yMin && recuadro.y <= yMax {
				objs = pintarRecuadro(objs, recuadro, ox, oy, z)
			}
		}
		if c.y+c.alto < yMin || c.y > yMax {
			continue
		}
		if c.tabla != nil { // encima del fondo de su celda
			objs = pintarMarco(objs, c, ox, oy, z)
		}
		objs = f.pintarCajaVentana(objs, c, ox, oy, z, usadas, yMin, yMax)
	}
	return objs
}

// izqCaja es el borde izquierdo de la caja del bloque: la marca de una lista va por fuera.
func (c caja) izqCaja() float32 { return c.izq - c.marco.Hueco(3) }

// pintarMarcos añade el fondo y los bordes de los bloques que no están en una tabla.
func pintarMarcos(objs []fyne.CanvasObject, cajas []caja, ox, oy, z, yMin, yMax float32) []fyne.CanvasObject {
	for _, c := range cajas {
		if c.tabla == nil && c.y+c.alto >= yMin && c.y <= yMax {
			objs = pintarMarco(objs, c, ox, oy, z)
		}
	}
	return objs
}

func pintarMarco(objs []fyne.CanvasObject, c caja, ox, oy, z float32) []fyne.CanvasObject {
	if c.marco == (rico.Caja{}) || c.b.Region != "" {
		return objs
	}
	x, w := c.izqCaja(), c.ancho+c.marco.Hueco(3)+c.marco.Hueco(1)
	rect := func(col color.Color, x, y, w, h, minimo float32) {
		r := canvas.NewRectangle(col)
		r.Move(fyne.NewPos(ox+x*z, oy+y*z))
		r.Resize(fyne.NewSize(max(w*z, minimo), max(h*z, minimo)))
		objs = append(objs, r)
	}
	if c.marco.Fondo.A > 0 {
		rect(c.marco.Fondo, x, c.y, w, c.alto, 0)
	}
	for lado, b := range c.marco.Bordes {
		g := b.Grosor
		switch {
		case g == 0:
		case lado == 0:
			rect(b.Color, x, c.y, w, g, 1)
		case lado == 1:
			rect(b.Color, x+w-g, c.y, g, c.alto, 1)
		case lado == 2:
			rect(b.Color, x, c.y+c.alto-g, w, g, 1)
		default:
			rect(b.Color, x, c.y, g, c.alto, 1)
		}
	}
	return objs
}

// pintarAbsolutasVentana pinta las imágenes detrás (`delante` false) o delante del texto
// que intersecan la ventana visible del papel.
func (f *Folio) pintarAbsolutasVentana(objs []fyne.CanvasObject, papel fyne.Position, z float32, delante bool, usadas map[string]*canvas.Image, yMinPapel, yMaxPapel float32) []fyne.CanvasObject {
	for _, c := range f.cajas {
		for _, l := range c.lineas {
			for _, p := range l.piezas {
				if p.img == nil || !p.img.Absoluta() || (p.img.Ajuste == "front") != delante {
					continue
				}
				// `left`/`top` son los de la caja de margen, y el recorte se come con márgenes
				// negativos: lo que se ve empieza justo ahí.
				w, h := visibleImagen(p.img, 0)
				if p.img.Y+h < yMinPapel || p.img.Y > yMaxPapel {
					continue
				}
				objs = append(objs, f.lamina(usadas, p.img, papel.X+p.img.X*z, papel.Y+p.img.Y*z, w*z, h*z))
			}
		}
	}
	return objs
}

// lamina es lo que se ve de la imagen —recortada, si lo está— pintado en (x, y) de pantalla
// con ese tamaño. Se reutiliza de un repintado a otro —por su src y su recorte— para que
// Fyne no vuelva a subir la textura en cada tecla. Una que no se puede leer (de fuera, o
// rota) es una caja con el borde de la página.
func (f *Folio) lamina(usadas map[string]*canvas.Image, im *rico.Imagen, x, y, w, h float32) fyne.CanvasObject {
	var o fyne.CanvasObject
	if img := imagenRecortada(im); img != nil {
		o = f.reutilizar(usadas, im.Src+"\x00"+fmt.Sprint(im.Recorte), func() image.Image { return img })
	} else {
		r := canvas.NewRectangle(color.NRGBA{})
		r.StrokeColor, r.StrokeWidth = rico.TintaLinea, 1
		o = r
	}
	o.Move(fyne.NewPos(x, y))
	o.Resize(fyne.NewSize(w, h))
	return o
}

// pintarCajaVentana añade los objetos de un bloque que intersecan [yMin, yMax].
func (f *Folio) pintarCajaVentana(objs []fyne.CanvasObject, c caja, ox, oy, z float32, usadas map[string]*canvas.Image, yMin, yMax float32) []fyne.CanvasObject {
	rect := func(col color.Color, x, y, w, h float32) {
		r := canvas.NewRectangle(col)
		r.Move(fyne.NewPos(ox+x*z, oy+y*z))
		r.Resize(fyne.NewSize(w*z, h*z))
		objs = append(objs, r)
	}
	switch c.b.Tipo {
	case rico.Regla:
		tinta := color.Color(rico.TintaLinea)
		if c.b.Base.DeHoja() {
			tinta = c.b.Base.Color // el reset de Tailwind: `border-top: 1px`, en `currentColor`
		}
		rect(tinta, c.x+c.b.Base.MargenIzq, c.y, c.ancho+c.izq-c.x-c.b.Base.MargenIzq, 1)
		return objs
	case rico.SaltoPagina:
		// `border-top: 2px dashed #cbd5e1`: Chromium pinta trazos de tres veces el grosor
		// con el mismo hueco.
		ancho := c.ancho + c.izq - c.x
		for x := float32(0); x < ancho; x += 12 {
			rect(color.NRGBA{R: 0xcb, G: 0xd5, B: 0xe1, A: 0xff}, c.x+x, c.y, min(6, ancho-x), 2)
		}
		return objs
	case rico.Figura:
		return f.pintarFigura(objs, c, ox, oy, z, usadas)
	case rico.Parrafo, rico.Titulo, rico.Cita:
	}
	if c.b.Region != "" {
		if c.b.Oculta {
			return objs // «Primera página distinta»: `display: none`
		}
		objs = f.pintarRegion(objs, c, ox, oy, z)
	}
	if c.b.Marca == "•" && len(c.lineas) > 0 {
		objs = append(objs, pintarVineta(c, ox, oy, z))
	}
	if rico.EsMarcaDeCasilla(c.b.Marca) && len(c.lineas) > 0 {
		objs = append(objs, pintarCasilla(c, ox, oy, z)...)
	}
	if c.marcaTexto != "" && len(c.lineas) > 0 {
		l := c.lineas[0]
		t := textoContenido(c.marcaTexto, c.marcaEstilo, z)
		base := c.y + c.arribaTexto + l.base
		t.Move(fyne.NewPos(ox+(c.izqCaja()-c.marcaAncho)*z, oy+(base-ascFuente*c.marcaEstilo.Tamano)*z))
		objs = append(objs, t)
	}
	return f.pintarLineasVentana(objs, c, ox, oy, z, usadas, yMin, yMax)
}

// pintarLineasVentana añade el texto y las imágenes de las líneas visibles de un bloque.
func (f *Folio) pintarLineasVentana(objs []fyne.CanvasObject, c caja, ox, oy, z float32, usadas map[string]*canvas.Image, yMin, yMax float32) []fyne.CanvasObject {
	for _, l := range c.lineas {
		top := c.y + c.arribaTexto + l.y
		if len(l.flotas) == 0 && (top+l.alto < yMin || top > yMax) {
			continue
		}
		for _, fm := range l.flotas {
			objs = append(objs, f.lamina(usadas, fm.img, ox+(c.izq+fm.x)*z, oy+(c.y+c.arribaTexto+fm.y)*z, fm.w*z, fm.h*z))
		}
		for _, p := range l.piezas {
			objs = f.pintarPiezaLinea(objs, c, l, p, top, ox, oy, z, usadas)
		}
	}
	return objs
}

func (f *Folio) pintarPiezaLinea(objs []fyne.CanvasObject, c caja, l linea, p pieza, top, ox, oy, z float32, usadas map[string]*canvas.Image) []fyne.CanvasObject {
	x := c.izq + l.x0 + p.x
	if p.img != nil {
		if !p.img.Absoluta() && !p.img.Rodeada() {
			objs = append(objs, f.lamina(usadas, p.img, ox+x*z, oy+(top+p.arriba)*z, p.ancho*z, p.alto*z))
		}
		return objs
	}
	base := top + l.base + desplazamientoVertical(p.est)
	if p.campo != nil {
		enfocada := f.rellenando && f.enfocado && f.campoFoco >= 0 && f.esCampoFoco(c.b.Lugar, p.desde)
		return f.pintarFicha(objs, p, x, base, ox, oy, z, enfocada)
	}
	rect := func(col color.Color, rx, ry, rw, rh float32) {
		r := canvas.NewRectangle(col)
		r.Move(fyne.NewPos(ox+rx*z, oy+ry*z))
		r.Resize(fyne.NewSize(rw*z, rh*z))
		objs = append(objs, r)
	}
	e := p.est
	if e.Fondo.A > 0 {
		// El fondo de un tramo en línea cubre la caja de su LETRA, no la línea.
		rect(e.Fondo, x, base-ascFuente*cuerpoDe(e), p.ancho, cajaFuente*cuerpoDe(e))
	}
	letras := []string{p.texto}
	if e.Espaciado != 0 { // Fyne no sabe espaciar: cada letra en su sitio
		letras = strings.Split(p.texto, "")
	}
	dx := float32(0)
	for _, s := range letras {
		if strings.TrimSpace(s) != "" {
			t := textoContenido(s, e, z)
			t.Move(fyne.NewPos(ox+(x+dx)*z, oy+(base-ascFuente*e.Tamano)*z))
			objs = append(objs, t)
		}
		if len(letras) > 1 {
			dx += medidor.ancho(s, e)
		}
	}
	grosor := max(e.Tamano/16, 1)
	if e.Subrayado {
		rect(e.Color, x, base+max(e.Tamano*0.1, 1), p.ancho, grosor)
	}
	if e.Tachado {
		rect(e.Color, x, base-e.Tamano*0.3, p.ancho, grosor)
	}
	return objs
}

// pintarVineta dibuja la viñeta de un elemento de lista como Chromium: un disco en el
// primer nivel, un círculo en el segundo y un cuadrado del tercero en adelante
// (`disc`, `circle`, `square`), de diámetro `(ascendente·2/3 + 1)/2` —5,57 px a 16 px,
// medido 5,6 en producción—, centrado 0,85 em a la izquierda del texto y 0,36 em por
// encima de su línea base (medido: 14,5 y 5,75 px con la letra de 16).
func pintarVineta(c caja, ox, oy, z float32) fyne.CanvasObject {
	e := c.marcaEstilo
	d := (ascFuente*e.Tamano*2/3 + 1) / 2
	l := c.lineas[0]
	cx := c.izqCaja() - 0.85*e.Tamano
	cy := c.y + c.arribaTexto + l.base - 0.36*e.Tamano
	pos := fyne.NewPos(ox+(cx-d/2)*z, oy+(cy-d/2)*z)
	tam := fyne.NewSize(d*z, d*z)
	var o fyne.CanvasObject
	switch {
	case c.b.Sangria >= 3:
		o = canvas.NewRectangle(e.Color)
	case c.b.Sangria == 2:
		k := canvas.NewCircle(color.NRGBA{})
		k.StrokeColor, k.StrokeWidth = e.Color, max(z, 1)
		o = k
	default:
		o = canvas.NewCircle(e.Color)
	}
	o.Move(pos)
	o.Resize(tam)
	return o
}

// pintarCasilla dibuja la casilla de un elemento de una lista de casillas, como el `::before`
// de editor.css: un cuadrado de 0,95 em con el borde pizarra y, hecha, relleno de latón con
// el tic en el color del papel. Va en el margen, centrada en la primera línea.
func pintarCasilla(c caja, ox, oy, z float32) []fyne.CanvasObject {
	e := c.marcaEstilo
	lado := 0.95 * e.Tamano
	l := c.lineas[0]
	x := c.izqCaja() - 1.6*e.Tamano
	y := c.y + c.arribaTexto + l.base - ascFuente*e.Tamano + 0.3*e.Tamano
	caja := canvas.NewRectangle(color.NRGBA{})
	caja.StrokeColor, caja.StrokeWidth = rico.TintaCasilla, max(1.5*z, 1)
	caja.CornerRadius = 3 * z
	hecha := c.b.Marca == rico.CasillaHecha
	if hecha {
		caja.FillColor, caja.StrokeColor = rico.RellenoCasilla, rico.RellenoCasilla
	}
	caja.Move(fyne.NewPos(ox+x*z, oy+y*z))
	caja.Resize(fyne.NewSize(lado*z, lado*z))
	if !hecha {
		return []fyne.CanvasObject{caja}
	}
	// El tic: dos trazos, del 20 % al 42 % y de ahí al 80 % del lado.
	punto := func(fx, fy float32) fyne.Position {
		return fyne.NewPos(ox+(x+fx*lado)*z, oy+(y+fy*lado)*z)
	}
	corto := canvas.NewLine(rico.Papel)
	corto.StrokeWidth = max(2*z, 1)
	corto.Position1, corto.Position2 = punto(0.22, 0.52), punto(0.42, 0.72)
	largo := canvas.NewLine(rico.Papel)
	largo.StrokeWidth = corto.StrokeWidth
	largo.Position1, largo.Position2 = punto(0.42, 0.72), punto(0.78, 0.28)
	return []fyne.CanvasObject{caja, corto, largo}
}

// pintarTabla dibuja el fondo de cada celda y la rejilla, con los bordes de 1 px de
// `border-collapse`: cada celda pone el de su izquierda y el de arriba, y la tabla cierra
// la derecha y abajo. El texto de las celdas lo pintan sus cajas, encima.
func pintarTablaVentana(objs []fyne.CanvasObject, tm *tablaMaq, ox, oy, z, yMin, yMax float32) []fyne.CanvasObject {
	rect := func(col color.Color, x, y, w, h float32) {
		r := canvas.NewRectangle(col)
		r.Move(fyne.NewPos(ox+x*z, oy+y*z))
		r.Resize(fyne.NewSize(max(w*z, 1), max(h*z, 1)))
		objs = append(objs, r)
	}
	for _, cm := range tm.celdas {
		if cm.y+cm.h < yMin || cm.y > yMax {
			continue
		}
		if cm.c.Fondo.A > 0 {
			rect(cm.c.Fondo, cm.x, cm.y, cm.w, cm.h)
		}
	}
	if tm.propios {
		for _, cm := range tm.celdas {
			propia, _ := cm.c.Propia()
			for lado, b := range propia.Bordes {
				if b.Grosor <= 0 || b.Color.A == 0 {
					continue
				}
				switch lado {
				case 0:
					rect(b.Color, cm.x, cm.y, cm.w, b.Grosor)
				case 1:
					rect(b.Color, cm.x+cm.w, cm.y, b.Grosor, cm.h)
				case 2:
					rect(b.Color, cm.x, cm.y+cm.h, cm.w, b.Grosor)
				case 3:
					rect(b.Color, cm.x, cm.y, b.Grosor, cm.h)
				}
			}
		}
		return objs
	}
	if tm.sinBordes {
		return objs
	}
	for _, cm := range tm.celdas {
		if cm.y+cm.h < yMin || cm.y > yMax {
			continue
		}
		rect(tm.raya, cm.x, cm.y, cm.w, 1)
		rect(tm.raya, cm.x, cm.y, 1, cm.h)
	}
	rect(tm.raya, tm.ancho, tm.y, 1, tm.alto)
	rect(tm.raya, 0, tm.y+tm.alto-1, tm.ancho, 1)
	return objs
}

// pintarRecuadro dibuja el `border: 1px dashed var(--page-rule)` del índice. Chromium
// pinta los trazos de un borde discontinuo de tres veces su grosor, con el mismo hueco.
func pintarRecuadro(objs []fyne.CanvasObject, r *recuadroMaq, ox, oy, z float32) []fyne.CanvasObject {
	const trazo = 3
	rect := func(x, y, w, h float32) {
		o := canvas.NewRectangle(rico.TintaLinea)
		o.Move(fyne.NewPos(ox+x*z, oy+y*z))
		o.Resize(fyne.NewSize(max(w*z, 1), max(h*z, 1)))
		objs = append(objs, o)
	}
	for x := float32(0); x < r.ancho; x += 2 * trazo {
		rect(x, r.y, min(trazo, r.ancho-x), 1)
		rect(x, r.y+r.alto-1, min(trazo, r.ancho-x), 1)
	}
	for y := float32(0); y < r.alto; y += 2 * trazo {
		rect(0, r.y+y, 1, min(trazo, r.alto-y))
		rect(r.ancho-1, r.y+y, 1, min(trazo, r.alto-y))
	}
	return objs
}

// textoContenido es un `canvas.Text` con la letra del CONTENIDO: Figtree en su cara,
// al tamaño del tramo por el zoom, en su color.
func textoContenido(s string, e rico.Estilo, z float32) *canvas.Text {
	t := canvas.NewText(s, e.Color)
	t.TextSize = e.Tamano * z
	t.FontSource = caraDe(e)
	t.Resize(t.MinSize())
	return t
}

var _ editor.LienzoConRecuento = (*Folio)(nil)

// Recuento son las cifras del «Recuento de palabras»: las palabras del documento son las
// de la barra ([Palabras]), y lo demás sale del texto que se ve, sin las imágenes.
func (f *Folio) Recuento() (documento editor.Recuento, seleccion *editor.Recuento) {
	if f.doc != nil {
		documento = editor.RecuentoDelTexto(strings.ReplaceAll(f.doc.Texto(), string(rico.ObjetoRuna), ""))
	}
	if !f.palabrasValidas {
		f.palabras = f.contarPalabras()
		f.palabrasValidas = true
	}
	documento.Palabras = f.palabras
	if f.haySeleccion() {
		s := editor.RecuentoDelTexto(f.textoSeleccionado())
		seleccion = &s
	}
	return documento, seleccion
}

// TextoPlano es el documento en texto sin formato (`textoPlanoDeDescarga`): el mismo
// texto que cuenta el recuento, una línea por párrafo.
func (f *Folio) TextoPlano() string {
	if f.doc == nil {
		return ""
	}
	return editor.TextoPlanoDeDescarga(strings.ReplaceAll(f.doc.Texto(), string(rico.ObjetoRuna), ""))
}

// PalabrasSeleccionadas son las de la selección, para el «12 de 340» de la barra.
func (f *Folio) PalabrasSeleccionadas() (int, bool) {
	if !f.haySeleccion() {
		return 0, false
	}
	return editor.RecuentoDelTexto(f.textoSeleccionado()).Palabras, true
}
