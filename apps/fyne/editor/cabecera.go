// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
)

// Cabecera es la cabecera del editor (§6.1): volver, la marca del producto con su
// deshacer y rehacer, título editable, chip de guardado, y a la derecha compartir y descargar.
//
// La flecha de volver es la ÚNICA diferencia deliberada con la web: allí sale al Hub,
// porque la lista de Docus es una página más de un subdominio y la portada conjunta
// vive en el Hub. En nativo cada producto es su propia aplicación con su portada, y
// salir del documento es volver a ella (`ui.backToList`); ir al Hub es cambiar de app,
// y eso lo hace el sistema, no una ventana (`docs/CONVENTIONS.md` §13.6).
//
// EditorDemo remoto: 48 de alto, px-3=12 y gap-2=8; título h-7=28,
// text-sm13/peso600/radio4; botones de cabecera h-8=32, px-3 y radio4.
//
// No lleva la TopBar de la suite: es una de las dos excepciones escritas a la paridad
// (`docs/CONVENTIONS.md` §13.6) — en nativo el sistema ya pone la barra de la ventana.
type Cabecera struct {
	widget.BaseWidget

	ctx *Contexto

	volver       *BotonCinta
	marca        *iconos.Dibujo
	filete       *canvas.Rectangle // tras la marca
	filete2      *canvas.Rectangle // tras los accesos rápidos
	titulo       *ui.Entrada
	deshacer     *BotonCinta
	rehacer      *BotonCinta
	comentarios  *BotonCinta
	inspector    *BotonCinta
	vistaMovil   *BotonCinta
	formatoMovil *BotonCinta
	presentar    *BotonCinta
	mas          *BotonCinta
	compartir    *ui.Boton
	descargar    *ui.Boton
	menu         *ui.Menu
	// chip es el «Guardado hace 2 min»: abre el historial o, en error, reintenta.
	chip *ChipGuardado
	// presentes son los avatares de quien más tiene el documento abierto.
	presentes *filaPresentes
	// llamar es «Llamar desde el documento», o «Unirse a la llamada».
	llamar *ui.Boton

	// AlFormato, AlMas y HojaAbierta enlazan la cabecera móvil de 52 px con las hojas
	// del dock móvil (`DockMovil`); las cablea NuevoMarco.
	AlFormato   func()
	AlMas       func()
	HojaAbierta func() string

	// guardadoEn es cuándo pasó el chip a «Guardado», para «hace N s»; ultimo, el
	// estado anterior, y reloj si el tic de 5 s está en marcha.
	guardadoEn time.Time
	ultimo     Guardado
	reloj      bool
}

var _ fyne.Widget = (*Cabecera)(nil)

// NuevaCabecera monta la cabecera. `alVolver` es el «Volver a tus documentos».
func NuevaCabecera(ctx *Contexto, alVolver func()) *Cabecera {
	c := &Cabecera{ctx: ctx}
	c.ExtendBaseWidget(c)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	c.volver = ui.EsAtras(NuevoBotonCinta(iconos.EdChevronIzq, ctx.Traducir("ui.backToList"), alVolver))
	c.marca = iconos.Marca(ctx.Tipo.Producto(), LadoMarcaCabecera, v)
	c.filete, c.filete2 = canvas.NewRectangle(tema.Color("border", v)), canvas.NewRectangle(tema.Color("border", v))
	c.titulo = ui.NuevaEntrada(ctx.Traducir("header.title.label")).ConPropia(ui.CampoPropio{
		// El editor común reserva 1 px a cada lado para la caja. Plano la apaga:
		// el margen 5 deja el texto en px-1.5=6; 18+2*4+2 da h-7=28.
		MargenX: tema.Espacio(1.5) - tema.Borde, MargenY: 4,
		Texto: tema.TextoSM, Peso: ui.SemiNegrita, Radio: tema.RadioSM, Plano: true, FondoActivo: "bg-subtle",
		Tactil: true, // el `data-suelo-tactil` del editor de la web
	})
	c.titulo.Radio = tema.RadioSM
	c.titulo.Ancho = AnchoTitulo
	// `text-ellipsis`: sin el foco, un título que no cabe acaba en «…» (en el teléfono
	// se cortaba a tijera y parecía entero).
	c.titulo.Elipsis = true
	c.titulo.AlCambiar(func(s string) {
		if s == ctx.Titulo {
			return
		}
		ctx.Titulo = s
		if ctx.AlRenombrar != nil {
			ctx.AlRenombrar(s)
		}
	})
	c.compartir = ui.NuevoBoton(ctx.Traducir("header.share"), nil).Con(ui.Primario, ui.TallaSM)
	c.deshacer = NuevoBotonCinta(iconos.EdDeshacer, ctx.Traducir("action.undo"), func() {
		ctx.Mandar(Deshacer, "")
	})
	c.rehacer = NuevoBotonCinta(iconos.EdRehacer, ctx.Traducir("action.redo"), func() {
		ctx.Mandar(Rehacer, "")
	})
	c.comentarios = NuevoBotonCinta(iconos.EdComentarios, ctx.Traducir("rail.comments"), func() {
		ctx.AbrirPanel(PanelComentarios)
	})
	c.inspector = NuevoBotonCinta(iconos.EdPanelDerecho, ctx.Traducir("view.settingsPanel"), func() {
		ctx.Ajustes = !ctx.Ajustes
		if ctx.Refrescar != nil {
			ctx.Refrescar()
		}
	})
	c.vistaMovil = NuevoBotonCinta(iconos.EdVertical, ctx.Traducir("mobile.viewMode"), func() {
		ctx.AlternarModoMovil()
	})
	c.vistaMovil.LadoMin = LadoBotonMovil
	c.formatoMovil = NuevoBotonCinta(iconos.EdColorTexto, ctx.Traducir("mobile.format"), func() {
		if c.AlFormato != nil {
			c.AlFormato()
		}
	})
	c.formatoMovil.LadoMin = LadoBotonMovil
	c.presentar = NuevoBotonCinta(iconos.EdPresentar, ctx.Traducir("slides.present"), func() {
		if ctx.Presentar != nil {
			ctx.Presentar()
		}
	})
	c.presentar.TintaReposo = "primary-text"
	c.mas = NuevoBotonCinta(iconos.EdAjustes, ctx.Traducir("mobile.more"), func() {
		if c.AlMas != nil {
			c.AlMas()
		}
	})
	c.mas.Glifo = iconos.Trazo(iconos.Puntos, IconoBotonCinta, "text-muted", v)
	c.mas.LadoGlifo = IconoBotonCinta
	c.mas.LadoMin = LadoBotonMovil
	// Fantasma y no Secundario: cuando `secondary` era el MISMO relleno que `primary` con
	// borde (hasta el 2026-11-24; hoy es de contorno), la cabecera enseñaba dos llamadas a la
	// acción iguales, una al lado de la otra. Se queda en fantasma: la que importa es
	// Compartir, y descargar es un comando más (también está en «Archivo»).
	c.descargar = ui.NuevoBoton(ctx.Traducir("header.download"), c.abrirDescargas).Con(ui.Fantasma, ui.TallaSM)
	// `leadingIcon={<EditorIcon name="download" />}`: el `lg` de 18, en la tinta del botón
	// (`text-primary-text` del fantasma).
	c.descargar.Glifo = iconos.TrazoEd(iconos.EdDescargar, IconoBotonCinta, "primary-text", v)
	c.descargar.TamIcono = IconoBotonCinta
	c.descargar.Rotulo = c.descargar.Texto // también cuando se queda en el icono
	c.chip = &ChipGuardado{}
	c.chip.AlPulsar = c.pulsarChip
	c.chip.ExtendBaseWidget(c.chip)
	c.presentes = nuevaFilaPresentes(ctx)
	c.llamar = ui.NuevoBoton("", func() { ctx.Llamar() }).Con(ui.Fantasma, ui.TallaSM)
	c.llamar.Glifo = iconos.TrazoEd(iconos.EdVideo, IconoBotonCinta, "primary-text", v)
	c.llamar.TamIcono = IconoBotonCinta
	c.Sincronizar()
	return c
}

// pulsarChip es el clic en el chip de guardado (EditorHeader.tsx): en error reintenta el
// guardado ya, sin esperar al reintento programado; si no, abre el historial de
// versiones, que es a donde va quien mira cuándo se guardó. Sin red no hace nada.
func (c *Cabecera) pulsarChip() {
	switch {
	case c.ctx.SinRed:
	case c.ctx.Guardado == FalloAlGuardar:
		if c.ctx.GuardarYa != nil {
			c.ctx.GuardarYa()
		}
	default:
		c.ctx.abrirHistorialEn(c.chip, c.chip.mostrarMenu)
	}
}

// ponerChip lleva al chip su texto, su punto, su nombre y si se puede pulsar.
func (c *Cabecera) ponerChip(ahora time.Time) {
	texto, token := c.textoChip(ahora)
	c.chip.Texto, c.chip.Token = texto, token
	c.chip.Rotulo = texto
	if c.ctx.Guardado == FalloAlGuardar {
		c.chip.Rotulo = texto + " · " + c.ctx.Traducir("header.save.retry")
		c.chip.Inerte = c.ctx.SinRed || c.ctx.GuardarYa == nil
	} else {
		c.chip.Rotulo = texto + " · " + c.ctx.Traducir("versions.history")
		c.chip.Inerte = c.ctx.SinRed || c.ctx.Versiones == nil
	}
}

// EnfocarTitulo lleva el foco al título: «Renombrar» del menú «Archivo»
// (`document.getElementById('editor-title-input')?.focus()`).
func (c *Cabecera) EnfocarTitulo() {
	if cv := fyne.CurrentApp().Driver().CanvasForObject(c); cv != nil {
		cv.Focus(c.titulo)
	}
}

// LadoMarcaCabecera es el `<ProductIcon size={24}>`, y AltoFileteCabecera el `h-5 w-px`
// que la separa de los accesos rápidos, y a estos del título. Son `max-md:hidden`.
var (
	LadoMarcaCabecera  float32 = 24
	AltoFileteCabecera         = tema.Espacio(5)
)

// Sincronizar trae a la cabecera el título, el permiso y la descarga en curso del
// contexto: el documento llega DESPUÉS de montar el editor, y el campo tiene que
// enterarse. El título solo se reescribe si es OTRO: mientras se teclea, el campo ya lo
// ha copiado al contexto, y reescribirlo movería el cursor al final a cada letra.
func (c *Cabecera) Sincronizar() {
	if c.titulo.Texto() != c.ctx.Titulo {
		c.titulo.PonerTexto(c.ctx.Titulo)
	}
	// Sin permiso para renombrar se lee entero y no se escribe (`readOnly`): apagado
	// (`Inerte`) quedaba a 2,2:1 y parecía un documento sin título.
	c.titulo.SoloLectura(c.ctx.AlRenombrar == nil)
	// `loading={exporting !== null}` y `disabled={connection === 'offline'}`.
	c.descargar.Cargando = c.ctx.Exportando != ""
	// Se apagan sin red, como en la web. «Compartir» también sin gancho —un fichero
	// abierto del disco no tiene a quién compartirse—: encendido y sin hacer nada era
	// lo que pasaba en Diapos (visto en Windows), igual que la cinta (botonCompartir).
	c.descargar.Inerte = c.ctx.SinRed
	c.compartir.Inerte = c.ctx.SinRed || c.ctx.Compartir == nil
	f := c.ctx.formato()
	c.deshacer.Inerte = c.ctx.SoloLectura || !f.PuedeDeshacer
	c.rehacer.Inerte = c.ctx.SoloLectura || !f.PuedeRehacer
	c.comentarios.Activo = c.ctx.Panel == PanelComentarios
	c.inspector.Activo = c.ctx.Ajustes
	c.deshacer.Refresh()
	c.rehacer.Refresh()
	c.comentarios.Refresh()
	c.inspector.Refresh()
	hoja := ""
	if c.HojaAbierta != nil {
		hoja = c.HojaAbierta()
	}
	if c.ctx.ModoMovil {
		c.vistaMovil.Icono = iconos.EdLibro
		c.vistaMovil.Rotulo = c.ctx.Traducir("mobile.pageLayout")
	} else {
		c.vistaMovil.Icono = iconos.EdVertical
		c.vistaMovil.Rotulo = c.ctx.Traducir("mobile.viewMode")
	}
	c.vistaMovil.Activo = c.ctx.ModoMovil
	c.vistaMovil.Refresh()
	c.formatoMovil.Rotulo = c.ctx.Traducir("mobile.format")
	c.formatoMovil.Inerte = c.ctx.SoloLectura
	c.formatoMovil.Activo = hoja == "formato"
	c.formatoMovil.Refresh()
	c.presentar.Rotulo = c.ctx.Traducir("slides.present")
	c.presentar.Inerte = c.ctx.Presentar == nil
	c.presentar.Refresh()
	c.mas.Rotulo = c.ctx.Traducir("mobile.more")
	c.mas.Activo = hoja == "mas"
	c.mas.Refresh()
	c.compartir.AlPulsar = nil
	if f := c.ctx.Compartir; f != nil {
		c.compartir.AlPulsar = func() { f(c.compartir) }
	}
	if c.ctx.sinCompartir() {
		c.compartir.Hide()
	} else if !c.compartir.Visible() {
		c.compartir.Show()
	}
	c.descargar.Refresh()
	c.compartir.Refresh()
	c.presentes.alDia()
	c.marcarGuardado()
}

// extensiones son las de ODF y OOXML de cada tipo (`EXPORT_EXT`), que el menú de la
// cabecera escribe entre paréntesis.
func extensiones(t Tipo) (odf, ooxml string) {
	switch t {
	case Hoja:
		return ".ods", ".xlsx"
	case Presentacion:
		return ".odp", ".pptx"
	case Documento:
	}
	return ".odt", ".docx"
}

// MenuDescargas es el Dropdown de «Descargar»: los formatos en el orden de
// `EXPORT_FORMATS`, con el nombre del estándar y la extensión que le toca. El que se
// está generando dice «Generando…» y todos se apagan hasta que acabe.
func (c *Cabecera) MenuDescargas() *ui.Menu {
	odf, ooxml := extensiones(c.ctx.Tipo)
	rotulos := map[string]string{
		"pdf": "PDF", "html": "HTML", "markdown": "Markdown",
		"odf": "ODF (" + odf + ")", "ooxml": "OOXML (" + ooxml + ")",
	}
	formatos := office.Exports()
	elems := make([]fyne.CanvasObject, 0, len(formatos))
	for _, command := range formatos {
		f := command.ID
		texto := rotulos[f]
		if c.ctx.Exportando == f {
			texto = c.ctx.Traducir("header.download.generating")
		}
		e := ui.NuevoElementoMenu(texto, iconos.Ninguno, func() {
			if c.ctx.Exportar != nil {
				c.ctx.Exportar(f)
			}
		})
		e.Inerte = !command.Available(c.ctx.SinRed, c.ctx.Exportando != "") || c.ctx.Exportar == nil
		elems = append(elems, e)
	}
	m := ui.NuevoMenu(elems...)
	m.Rotulo = c.ctx.Traducir("header.download")
	return m
}

func (c *Cabecera) abrirDescargas() {
	if c.menu != nil && c.menu.Abierto() {
		c.menu.Cerrar()
		return
	}
	c.menu = c.MenuDescargas()
	c.menu.Mostrar(c.descargar)
}

// AccessibilityRole la anuncia como contenedor con nombre.
func (c *Cabecera) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// AccessibilityLabel es el `role="banner"` del editor.
func (c *Cabecera) AccessibilityLabel() string { return c.ctx.Traducir("header.label") }

// Alto es la altura de la cabecera a este ancho: 52 px por debajo de `md` (`h-[52px]` en
// EditorHeader.tsx) y 48 px en escritorio.
func (c *Cabecera) Alto(ancho float32) float32 {
	if ancho > 0 && ancho < ui.CorteMD {
		return AltoCabeceraMovil
	}
	return AltoCabecera
}

// MinSize es la altura declarada; el ancho lo pone el marco.
func (c *Cabecera) MinSize() fyne.Size {
	c.ExtendBaseWidget(c)
	return fyne.NewSize(0, AltoCabecera)
}

// textoGuardado es el chip de `aria-live="polite"`: clave de catálogo y token del
// punto de color, en el orden de `SaveState`.
func textoGuardado(g Guardado) (clave, token string) {
	switch g {
	case Guardando:
		return "header.save.saving", "warning"
	case Sucio:
		return "header.save.dirty", "warning"
	case FalloAlGuardar:
		return "header.save.error", "danger"
	case Limpio:
	}
	return "header.save.saved", "success"
}

// PasoRelojGuardado es la granularidad del «Guardado hace N s» de la web: 5 s.
const PasoRelojGuardado = 5 * time.Second

// textoChip es lo que dice el chip ahora, con la frase ENTERA del catálogo (en alemán el
// complemento va delante): «Guardado», «Guardado hace 15 s», «Guardado hace 2 min», o
// «Guardado en este dispositivo» sin red (`savedLabel` de EditorHeader.tsx).
func (c *Cabecera) textoChip(ahora time.Time) (texto, token string) {
	clave, token := textoGuardado(c.ctx.Guardado)
	switch {
	case c.ctx.SinRed:
		return c.ctx.Traducir("header.save.offline"), "warning"
	case c.ctx.Guardado != Limpio || c.guardadoEn.IsZero():
		return c.ctx.Traducir(clave), token
	}
	s := int(ahora.Sub(c.guardadoEn).Round(time.Second) / time.Second)
	switch {
	case s < 5:
		return c.ctx.Traducir(clave), token
	case s < 60:
		return c.ctx.Traducir("header.save.agoSeconds", i18n.Vars{"seconds": s}), token
	}
	return c.ctx.Traducir("header.save.agoMinutes", i18n.Vars{"minutes": (s + 30) / 60}), token
}

// marcarGuardado apunta cuándo pasó a «Guardado» y arranca el reloj que reescribe el
// chip cada 5 s mientras siga así. El reloj se para solo: en cuanto hay cambios o la
// cabecera ya no está en ninguna ventana.
//
// ponytail: cuenta desde el primer GUARDADO, no desde que se abre el documento (la web
// cuenta desde que monta el editor): antes de guardar no hay nada que el chip tenga que
// reescribir, así que no se arma ningún reloj. En las pruebas el reloj no pisa a nadie:
// desde el fork v2.8.1-sytue.4 su `fyne.Do` lo ejecuta la rutina de la prueba en curso.
func (c *Cabecera) marcarGuardado() {
	anterior := c.ultimo
	c.ultimo = c.ctx.Guardado
	if c.ctx.Guardado != Limpio || anterior == Limpio {
		return
	}
	c.guardadoEn = time.Now()
	if c.reloj {
		return
	}
	c.reloj = true
	var tic func()
	tic = func() {
		fyne.Do(func() {
			if fyne.CurrentApp().Driver().CanvasForObject(c) == nil || c.ctx.Guardado != Limpio {
				c.reloj = false
				return
			}
			c.Refresh()
			time.AfterFunc(PasoRelojGuardado, tic)
		})
	}
	time.AfterFunc(PasoRelojGuardado, tic)
}

// CreateRenderer compone el fondo, la línea, el chip y los controles.
func (c *Cabecera) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	c.ponerChip(time.Now())
	r := &cabeceraRenderer{
		c:      c,
		fondo:  canvas.NewRectangle(tema.Color("surface", v)),
		acento: canvas.NewRectangle(tema.Color(c.ctx.Tipo.TokenAcento(), v)),
		linea:  canvas.NewRectangle(tema.Color("border", v)),
	}
	r.Refresh()
	return r
}

// LadoPuntoGuardado es el `h-1.5 w-1.5` del punto del chip.
var LadoPuntoGuardado = tema.Espacio(1.5)

// HuecoChip es el `gap-1.5` entre el punto y su texto.
var HuecoChip = tema.Espacio(1.5)

type cabeceraRenderer struct {
	c      *Cabecera
	fondo  *canvas.Rectangle
	acento *canvas.Rectangle
	linea  *canvas.Rectangle
}

func (r *cabeceraRenderer) MinSize() fyne.Size { return r.c.MinSize() }

func (r *cabeceraRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{
		r.fondo, r.acento, r.linea, r.c.volver, r.c.marca.Objeto(), r.c.filete,
		r.c.deshacer, r.c.rehacer, r.c.presentar, r.c.filete2, r.c.titulo, r.c.chip,
		r.c.vistaMovil, r.c.formatoMovil, r.c.mas,
		r.c.presentes, r.c.llamar, r.c.comentarios, r.c.inspector, r.c.compartir, r.c.descargar,
	}
}

func (r *cabeceraRenderer) Destroy() {}

func (r *cabeceraRenderer) Layout(t fyne.Size) {
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	// Filete superior de 2 dp en el acento del producto (OnlyOffice Desktop Editors).
	r.acento.Move(fyne.NewPos(0, 0))
	r.acento.Resize(fyne.NewSize(t.Width, 2))
	r.linea.Move(fyne.NewPos(0, t.Height-tema.Borde))
	r.linea.Resize(fyne.NewSize(t.Width, tema.Borde))

	// `max-md:hidden`: md es una media query, así que mide la VENTANA —que es el ancho
	// de esta banda— y con el rem inicial de 16 (768), no con el 14 de la suite.
	if t.Width < ui.CorteMD {
		r.layoutMovil(t)
		return
	}
	r.layoutEscritorio(t)
}

// layoutMovil coloca la cabecera compacta de 52 px por debajo de `md` (EditorHeader.tsx):
// volver · [marca 20 si ≥400] · título flex-1 · [punto de error si falló el guardado] ·
// acciones del producto (Docus: Deshacer/Rehacer/Vista/Más; Calcus: Formato/Más;
// Diapos: Deshacer/Rehacer/Presentar/Más).
func (r *cabeceraRenderer) layoutMovil(t fyne.Size) {
	r.c.filete.Hide()
	r.c.filete2.Hide()
	r.c.comentarios.Hide()
	r.c.inspector.Hide()
	r.c.compartir.Hide()
	r.c.descargar.Hide()
	r.c.deshacer.Hide()
	r.c.rehacer.Hide()
	r.c.vistaMovil.Hide()
	r.c.formatoMovil.Hide()
	r.c.presentar.Hide()
	r.c.mas.Hide()
	r.c.presentes.Hide()
	r.c.llamar.Hide()

	lado := max(ui.SueloTactil(LadoBotonCinta), LadoBotonMovil)
	yBtn := (t.Height - tema.Borde - lado) / 2
	x := MargenCabeceraMovil

	r.c.volver.Show()
	r.c.volver.Move(fyne.NewPos(x, yBtn))
	r.c.volver.Resize(fyne.NewSize(lado, lado))
	x += lado + HuecoCabeceraMovil

	mostrarMarca := t.Width >= 400
	r.c.marca.Ver(mostrarMarca)
	if mostrarMarca {
		r.c.marca.Colocar(x, (t.Height-tema.Borde-LadoMarcaMovil)/2, LadoMarcaMovil)
		x += LadoMarcaMovil + HuecoCabeceraMovil
	}

	var moviles []*BotonCinta
	switch r.c.ctx.Tipo {
	case Hoja:
		moviles = []*BotonCinta{r.c.mas, r.c.formatoMovil}
	case Presentacion:
		moviles = []*BotonCinta{r.c.mas, r.c.presentar, r.c.rehacer, r.c.deshacer}
	case Documento:
		moviles = []*BotonCinta{r.c.mas, r.c.vistaMovil, r.c.rehacer, r.c.deshacer}
	}
	der := t.Width - MargenCabeceraMovil
	gap := tema.Espacio(0.5)
	for i, b := range moviles {
		b.Show()
		if i > 0 {
			der -= gap
		}
		der -= lado
		b.Move(fyne.NewPos(der, yBtn))
		b.Resize(fyne.NewSize(lado, lado))
	}

	r.c.ponerChip(time.Now())
	r.c.chip.SoloPunto = true
	if r.c.ctx.Guardado == FalloAlGuardar && !r.c.ctx.SinRed {
		r.c.chip.Show()
		anchoChip := min(lado, max(der-x-HuecoCabeceraMovil-tema.Espacio(16), tema.Espacio(7)))
		der -= gap + anchoChip
		r.c.chip.Move(fyne.NewPos(der, yBtn))
		r.c.chip.Resize(fyne.NewSize(anchoChip, lado))
	} else {
		r.c.chip.Hide()
	}

	anchoTit := max(der-HuecoCabeceraMovil-x, 0)
	r.c.titulo.Ancho = anchoTit
	altoTit := r.c.titulo.MinSize().Height
	r.c.titulo.Move(fyne.NewPos(x, (t.Height-tema.Borde-altoTit)/2))
	r.c.titulo.Resize(fyne.NewSize(anchoTit, altoTit))
}

func (r *cabeceraRenderer) layoutEscritorio(t fyne.Size) {
	r.c.vistaMovil.Hide()
	r.c.formatoMovil.Hide()
	r.c.mas.Hide()
	r.c.chip.SoloPunto = false
	r.c.chip.Show()
	if r.c.ctx.sinCompartir() {
		r.c.compartir.Hide()
	} else {
		r.c.compartir.Show()
	}

	centrar := func(o fyne.CanvasObject, x float32) float32 {
		m := o.MinSize()
		o.Move(fyne.NewPos(x, (t.Height-tema.Borde-m.Height)/2))
		o.Resize(m)
		return x + m.Width + HuecoCabecera
	}

	filete := func(o *canvas.Rectangle, x float32) float32 {
		o.Show()
		o.Move(fyne.NewPos(x, (t.Height-tema.Borde-AltoFileteCabecera)/2))
		o.Resize(fyne.NewSize(tema.Borde, AltoFileteCabecera))
		return x + tema.Borde + HuecoCabecera
	}

	x := MargenCabecera
	r.c.volver.Show()
	x = centrar(r.c.volver, x)
	r.c.marca.Ver(true)
	r.c.marca.Colocar(x, (t.Height-tema.Borde-LadoMarcaCabecera)/2, LadoMarcaCabecera)
	x = filete(r.c.filete, x+LadoMarcaCabecera+HuecoCabecera)

	// Junto a la marca, deshacer, rehacer y, en Diapos, presentar; la hoja los tiene en su cinta.
	rapidos := []*BotonCinta{r.c.deshacer, r.c.rehacer, r.c.presentar}
	switch r.c.ctx.Tipo {
	case Documento:
		rapidos = rapidos[:2]
	case Hoja:
		rapidos = nil
	case Presentacion:
	}
	for _, b := range []*BotonCinta{r.c.deshacer, r.c.rehacer, r.c.presentar} {
		b.Hide()
	}
	r.c.filete2.Hide()
	for _, b := range rapidos {
		b.Show()
		x = centrar(b, x) - HuecoCabecera + tema.Espacio(0.5)
	}
	if len(rapidos) > 0 {
		x = filete(r.c.filete2, x+tema.Espacio(1))
	}

	// `flex-1` y luego lo de la derecha, pegado a ella. Por debajo de `lg`, Descargar se queda en el
	// icono, y Comentarios y el inspector no salen: los dos están a la vista en los carriles.
	ancha := t.Width >= ui.CorteLG
	if r.c.descargar.SoloIcono == ancha {
		r.c.descargar.SoloIcono = !ancha
		r.c.descargar.Refresh()
	}
	r.c.descargar.Show()
	der := t.Width - MargenCabecera
	alaDerecha := func(o fyne.CanvasObject) {
		m := o.MinSize()
		der -= m.Width
		o.Move(fyne.NewPos(der, (t.Height-tema.Borde-m.Height)/2))
		o.Resize(m)
		der -= HuecoCabecera
	}
	alaDerecha(r.c.descargar)
	if r.c.compartir.Visible() {
		alaDerecha(r.c.compartir)
	}
	for _, b := range []*BotonCinta{r.c.inspector, r.c.comentarios} {
		if !ancha {
			b.Hide()
			continue
		}
		b.Show()
		alaDerecha(b)
	}

	// El título se ciñe a lo que pide su texto, con el `max-w-[360px]` como tope, y es lo que encoge
	// cuando no cabe todo. El suelo es el ancho de la marca de agua, que si no se sale de la caja y se
	// mete debajo del chip de guardado — se vio en la captura con el documento sin título.
	r.c.ponerChip(time.Now())
	chip := MedidaChipGuardado(r.c.chip.Texto).Width
	texto := r.c.titulo.Texto()
	if texto == "" {
		texto = r.c.ctx.Traducir("header.title.label")
	}
	ancho := min(ui.Medir(texto, tema.TextoSM, ui.SemiNegrita).Width+2*tema.Espacio(1.5), AnchoTitulo)
	r.c.titulo.Ancho = max(min(ancho, der-x-chip-HuecoCabecera), tema.Espacio(24))
	x = centrar(r.c.titulo, x)
	altoChip := r.c.chip.MinSize().Height
	r.c.chip.Move(fyne.NewPos(x, (t.Height-tema.Borde-altoChip)/2))
	r.c.chip.Resize(fyne.NewSize(chip, altoChip))
	finChip := x + chip + HuecoCabecera

	// «Llamar» y, delante, los avatares, si caben.
	r.c.ponerLlamar(t.Width)
	for _, o := range []fyne.CanvasObject{r.c.llamar, r.c.presentes} {
		m := o.MinSize()
		if o == fyne.CanvasObject(r.c.llamar) && r.c.ctx.Llamada == nil {
			continue
		}
		if m.Width == 0 || der-m.Width < finChip {
			o.Hide()
			continue
		}
		o.Show()
		alaDerecha(o)
	}
}

func (r *cabeceraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.c.ponerChip(time.Now())
	r.fondo.FillColor = tema.Color("surface", v)
	r.acento.FillColor = tema.Color(r.c.ctx.Tipo.TokenAcento(), v)
	r.linea.FillColor = tema.Color("border", v)
	r.c.filete.FillColor, r.c.filete2.FillColor = tema.Color("border", v), tema.Color("border", v)
	r.c.marca.TenirCon(tema.Color("product-tile-ring", v))
	r.c.descargar.Glifo.Tenir("primary-text", v)
	r.c.llamar.Glifo.Tenir("primary-text", v)
	if s := r.c.Size(); s.Width > 0 {
		r.Layout(s) // el chip cambia de texto con el reloj, y en un móvil se recorta
	}
	for _, o := range []fyne.CanvasObject{r.fondo, r.acento, r.linea, r.c.chip, r.c.filete, r.c.filete2} {
		o.Refresh()
	}
}

var _ = color.NRGBA{}
