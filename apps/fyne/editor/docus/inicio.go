// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/color"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// La pestaña «Inicio» de Docus (`ribbon/tabs/Inicio.tsx`): Historial · Fuente · Párrafo ·
// Estilos. Vive aquí y no en el cromo porque Calcus y Diapos tienen la suya
// (`InicioSheets.tsx`, `InicioSlides.tsx`), como en la web.

// Fuentes son las seis de la web, en su orden; «Times» se declara «Times New Roman».
var Fuentes = []string{"Inter", "Arial", "Georgia", "Times New Roman", "Courier New", "JetBrains Mono"}

// Interlineados son los que admite `exec('lineHeight')`.
var Interlineados = []float64{1, 1.15, 1.5, 2}

// Anchos de los selectores de la cinta (`width={128}`, `width={64}`).
const (
	AnchoSelectorFuente float32 = 128
	AnchoSelectorCorto  float32 = 64
)

// inicio es lo que la pestaña recuerda entre recomposiciones: el último color, resalte e
// interlineado aplicados, que es lo que la barrita y el selector reflejan (la web no los
// saca del formato bajo el cursor: «comportamiento clásico de suite ofimática»).
type inicio struct {
	loc                          i18n.Locale
	color, resalte, interlineado string
	interlDisposicion            string // el de «Disposición» lleva su propia memoria, como en la web
	columnas                     string // lo último aplicado en «Columnas», como el `useState` de la web
}

func nuevoInicio(loc i18n.Locale) *inicio {
	return &inicio{
		loc: loc, color: editor.PaletaContenido[0], resalte: editor.PaletaResaltado[0],
		interlineado: "1.5", interlDisposicion: "1.5",
	}
}

// registroDocus son las pestañas de la cinta de Docus: las genéricas, su «Inicio» y las
// del documento —«Insertar», «Diseño» (la disposición de página) y «Referencias»—, cada
// una en el sitio, con el rótulo y los tipos que fija la taxonomía común con la web.
func registroDocus(loc i18n.Locale) *editor.Registro {
	reg := editor.Genericas()
	in := nuevoInicio(loc)
	reg.Sustituir("inicio", in.cuerpo)
	reg.Anadir("insertar", in.cuerpoInsertar)
	reg.Anadir("diseno", in.cuerpoDisposicion)
	reg.Anadir("referencias", in.cuerpoReferencias)
	return reg
}

func (in *inicio) cuerpo(c *editor.Contexto) fyne.CanvasObject {
	f := editor.Formato{}
	if c.Lienzo != nil {
		f = c.Lienzo.Formato()
	}
	boton := c.Boton
	deshacer := boton(iconos.EdDeshacer, "action.undo", false, editor.Deshacer)
	deshacer.Inerte = deshacer.Inerte || !f.PuedeDeshacer
	rehacer := boton(iconos.EdRehacer, "action.redo", false, editor.Rehacer)
	rehacer.Inerte = rehacer.Inerte || !f.PuedeRehacer

	fuente := f.Fuente
	if !contiene(Fuentes, fuente) {
		fuente = "Inter" // indeterminado: el de por defecto, como la web
	}
	opcionesFuente := make([]editor.Opcion, len(Fuentes))
	for i, n := range Fuentes {
		opcionesFuente[i] = editor.Opcion{Valor: n, Rotulo: n}
	}
	selFuente := editor.NuevoSelectorCinta(c.Traducir("font.family"), AnchoSelectorFuente, opcionesFuente, fuente,
		func(v string) { c.Mandar(editor.Fuente, v) })
	selTalla := editor.NuevoCampoTalla(c.Traducir("font.size"), editor.PuntosDeFormato(f.Tamano), c.Loc,
		func(pt float64) { c.Mandar(editor.Tamano, editor.Talla(pt)) }).Inerte(c.SoloLectura)
	colorTexto := editor.NuevaMuestraCinta(c, iconos.EdColorTexto, c.Traducir("format.textColor"), in.color, nil,
		func(v string) { in.color = v; c.Mandar(editor.ColorTexto, v) })
	resalte := editor.NuevaMuestraCinta(c, iconos.EdResaltado, c.Traducir("format.highlight"), in.resalte,
		editor.PaletaResaltado, func(v string) { in.resalte = v; c.Mandar(editor.Resaltado, v) })

	interl := make([]editor.Opcion, len(Interlineados))
	for i, v := range Interlineados {
		interl[i] = editor.Opcion{Valor: strconv.FormatFloat(v, 'f', -1, 64), Rotulo: i18n.FormatNumber(in.loc, v)}
	}
	selInterl := editor.NuevoSelectorCinta(c.Traducir("paragraph.lineHeight"), AnchoSelectorCorto, interl, in.interlineado,
		func(v string) { in.interlineado = v; c.Mandar(editor.Interlineado, v) })
	if c.SoloLectura {
		for _, s := range []*editor.SelectorCinta{selFuente, selInterl} {
			s.Inerte = true
		}
		colorTexto.Inerte, resalte.Inerte = true, true
	}

	titulo := f.Titulo
	if titulo == "" {
		titulo = "p" // EMPTY_FORMAT: sin cursor, «Normal» sale pulsado
	}
	grupos := []fyne.CanvasObject{
		editor.NuevoGrupo(c.Traducir("group.clipboard"), deshacer, rehacer),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("group.font"),
			selFuente, selTalla,
			boton(iconos.EdNegrita, "format.bold", f.Negrita, editor.Negrita),
			boton(iconos.EdCursiva, "format.italic", f.Cursiva, editor.Cursiva),
			boton(iconos.EdSubrayado, "format.underline", f.Subrayado, editor.Subrayado),
			boton(iconos.EdTachado, "format.strike", f.Tachado, editor.Tachado),
			// Sin reflejo de estado activo, como en la web: FormatState no los sigue.
			boton(iconos.EdSuperindice, "format.superscript", false, editor.Superindice),
			boton(iconos.EdSubindice, "format.subscript", false, editor.Subindice),
			// Un peldaño más o menos de letra (Ctrl+Mayús+. y ,), como la «A▲» y la «A▼».
			boton(iconos.EdLetraMayor, "format.fontGrow", false, editor.AumentarLetra),
			boton(iconos.EdLetraMenor, "format.fontShrink", false, editor.ReducirLetra),
			colorTexto, resalte,
			boton(iconos.EdSinFormato, "format.clear", false, editor.SinFormato),
			botonBrocha(c, f.Brocha), botonMayusculas(c), BotonEfectos(c, folioPuesto(c)),
		),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("group.paragraph"),
			boton(iconos.EdAlinearIzq, "align.left", f.Alineacion == editor.Izquierda, editor.AlinearIzq),
			boton(iconos.EdAlinearCentro, "align.center", f.Alineacion == editor.Centro, editor.AlinearCen),
			boton(iconos.EdAlinearDer, "align.right", f.Alineacion == editor.Derecha, editor.AlinearDer),
			boton(iconos.EdJustificar, "align.justify", f.Alineacion == editor.Justificado, editor.Justificar),
			boton(iconos.EdListaPuntos, "list.bullet", f.Puntos, editor.ListaPuntos),
			boton(iconos.EdListaNumeros, "list.number", f.Numeros, editor.ListaNumero),
			botonCuerpo(c, iconos.EdChevronAbajo, "list.style", cuerpoLista),
			boton(iconos.EdCasilla, "list.check", f.Casillas, editor.ListaCasillas).ConTrazo(editor.TrazoListaCasillas),
			boton(iconos.EdMenosSangria, "indent.decrease", false, editor.MenosSangria),
			boton(iconos.EdMasSangria, "indent.increase", false, editor.MasSangria),
			botonOrdenar(c),
			selInterl,
		),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("group.styles"), galeriaEstilos(c, titulo, f), botonEstilos(c)),
	}
	// «Asistente» abre el panel del carril, y solo si hay Sytue AI detrás
	// (`ctx.aiEnabled`): sin ella, el botón sería un simulacro.
	if c.IA {
		rotulo := "ai.open"
		if c.Panel == editor.PanelIA {
			rotulo = "ai.hide"
		}
		ia := editor.NuevoBotonCinta(iconos.EdIA, c.Traducir(rotulo), func() { c.AbrirPanel(editor.PanelIA) })
		ia.Activo = c.Panel == editor.PanelIA
		grupos = append(grupos, editor.SeparadorGrupos(), editor.NuevoGrupo(c.Traducir("group.assistant"), ia))
	}
	return editor.Grupos(grupos...)
}

// botonBrocha es «Copiar formato» (`brocha.go`): pulsado mientras está armada, con el
// rótulo que dice qué hacer, como el `BrochaButton` de la web.
func botonBrocha(c *editor.Contexto, armada bool) *editor.BotonCinta {
	b := c.Boton(iconos.EdBrocha, "format.painter", armada, editor.CopiarFormato)
	if armada {
		b.Rotulo = c.Traducir("format.painterOn")
	}
	return b
}

// rotulosMayusculas son las opciones de «Cambiar mayúsculas y minúsculas», cada una
// escrita como queda («MAYÚSCULAS», «minúsculas»…): el rótulo ES la muestra.
var rotulosMayusculas = map[rico.ModoMayusculas]string{
	rico.TipoOracion: "format.case.sentence", rico.Minusculas: "format.case.lower",
	rico.Mayusculas: "format.case.upper", rico.CadaPalabra: "format.case.title",
}

// botonMayusculas es el botón «Aa» (`CambiarMayusculasMenu` de la web): las cuatro
// transformaciones, que reescriben el texto, y debajo las marcas que solo lo pintan de otra
// manera —versalitas, mayúsculas y espaciado—.
func botonMayusculas(c *editor.Contexto) *editor.BotonCinta {
	return botonCuerpo(c, iconos.EdMayusculas, "format.changeCase", cuerpoMayusculas)
}

func cuerpoMayusculas(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, len(rico.ModosMayusculas))
	for i, m := range rico.ModosMayusculas {
		filas[i] = filaDeAccion(c.Traducir(rotulosMayusculas[m]), func() { cerrar(); c.Mandar(editor.Mayusculas, string(m)) })
	}
	o, _ := formulario(container.New(ui.Columna{}, filas...), rayaDeCuerpo(), cuerpoAspecto(c, f, cerrar))
	return o
}

func contiene(s []string, x string) bool {
	return slices.Contains(s, x)
}

// ---- la galería de estilos ----

// estiloGaleria es una ficha: el valor de `heading`, la clave del nombre y la letra de la
// previsualización «AaBb».
type estiloGaleria struct {
	valor, clave string
	esc          tema.Escalon
	peso         ui.Peso
	cursiva      bool
	token        string
}

// estilosGaleria son los de `STYLE_ITEMS_DOC`, con `leading-none` (la caja de línea es la
// letra).
var estilosGaleria = []estiloGaleria{
	{"p", "style.normal", sinInterlineado(tema.TextoXS), ui.Normal, false, "text"},
	{"title", "slides.layout.title", sinInterlineado(tema.TextoLG), ui.Negrita, false, "text"},
	{"subtitle", "style.subtitle", sinInterlineado(tema.TextoSM), ui.Normal, false, "text-muted"},
	{"h1", "style.h1", sinInterlineado(tema.TextoBase), ui.Negrita, false, "text"},
	{"h2", "style.h2", sinInterlineado(tema.TextoSM), ui.SemiNegrita, false, "text"},
	{"h3", "style.h3", sinInterlineado(tema.TextoXS), ui.SemiNegrita, false, "text"},
	{"h4", "style.h4", sinInterlineado(tema.TextoXS), ui.SemiNegrita, false, "text"},
	{"h5", "style.h5", sinInterlineado(tema.TextoXS), ui.Medio, false, "text"},
	{"h6", "style.h6", sinInterlineado(tema.TextoXS), ui.Medio, false, "text-muted"},
	{"blockquote", "style.quote", sinInterlineado(tema.TextoXS), ui.Normal, true, "text-muted"},
}

// AnchoGaleria es su `max-w-[23rem]`: cinco fichas a la vista, y las demás al desplazarla.
const AnchoGaleria = 23 * tema.Rem

// galeriaEstilos es la tira de fichas, con la del cursor a la vista. El título y el subtítulo
// van por `paragraphStyle`: `heading` lo comparte Diapos, que no los tiene. Detrás de los de siempre,
// los propios del documento, los de carácter con el del cursor también pulsado.
func galeriaEstilos(c *editor.Contexto, titulo string, f editor.Formato) fyne.CanvasObject {
	hueco := tema.Espacio(0.5)
	todos, propios := slices.Clone(estilosGaleria), rico.LeerEstilos(f.Estilos)
	for _, s := range propios {
		if model.EsDeSiempre(s.ID) {
			continue // cambia la muestra de su ficha, que ya está
		}
		l := letraDeEstiloPropio(propios, s.ID)
		todos = append(todos, estiloGaleria{s.ID, s.Nombre, sinInterlineado(tema.TextoSM), l.peso, l.cursiva, "text"})
	}
	fichas := make([]fyne.CanvasObject, len(todos))
	tira := container.NewHScroll(nil)
	ver := func(i int) {
		x := float32(i) * (AnchoFichaEstilo + hueco)
		if d := tira.Offset.X; x < d || x+AnchoFichaEstilo > d+AnchoGaleria {
			tira.Offset.X = max(x+AnchoFichaEstilo-AnchoGaleria, 0)
			tira.Refresh()
		}
	}
	for i, e := range todos {
		if propios.De(e.valor) != nil && i < len(estilosGaleria) {
			l := letraDeEstiloPropio(propios, e.valor)
			e.peso, e.cursiva = l.peso, l.cursiva
		}
		orden, nombre := editor.Titulo, e.clave
		if i < len(estilosGaleria) {
			nombre = c.Traducir(e.clave)
		}
		if i >= len(estilosGaleria) || e.valor == "title" || e.valor == "subtitle" {
			orden = editor.EstiloParrafo
		}
		ficha := nuevaFichaEstilo(e, nombre, c.Traducir("style.apply", i18n.Vars{"name": nombre}),
			titulo == e.valor || f.EstiloTexto == e.valor, func() { c.Mandar(orden, e.valor) })
		ficha.Inerte, ficha.alEnfocar = c.SoloLectura, func() { ver(i) }
		if l := letraDeEstiloPropio(propios, e.valor); propios.De(e.valor) != nil && l.conTinta {
			ficha.tinta = &l.tinta
		}
		fichas[i] = ficha
	}
	tira.Content = container.New(ui.Fila{Hueco: hueco}, fichas...)
	tira.SetMinSize(fyne.NewSize(AnchoGaleria, AltoFichaEstilo))
	tira.Resize(tira.MinSize())
	if i := slices.IndexFunc(todos, func(e estiloGaleria) bool { return e.valor == titulo }); i >= 0 {
		ver(i)
	}
	return tira
}

// botonEstilos abre el cuadro de los estilos propios.
func botonEstilos(c *editor.Contexto) *editor.BotonCinta {
	folio, _ := c.Lienzo.(*Folio)
	var b *editor.BotonCinta
	b = editor.NuevoBotonCinta(iconos.EdEstilos, c.Traducir("style.custom"), func() { abrirEstilos(c, folio, b) })
	b.Inerte = c.SoloLectura || folio == nil
	return b
}

func sinInterlineado(e tema.Escalon) tema.Escalon { return tema.Escalon{Tam: e.Tam, Linea: e.Tam} }

// Medidas de StyleChip: `h-11 w-[72px]`, `gap-0.5` entre la muestra y el nombre.
var (
	AnchoFichaEstilo float32 = 72
	AltoFichaEstilo          = tema.Espacio(11)
)

// fichaEstilo es StyleChip: `border-border h-11 w-[72px] rounded-sm border flex-col
// items-center justify-center gap-0.5 hover:bg-bg-subtle aria-pressed:bg-selected
// aria-pressed:border-primary`, con «AaBb» en la letra del estilo y el nombre en
// `sytue-meta` truncado.
type fichaEstilo struct {
	botonPequeno
	e         estiloGaleria
	nombre    string
	activa    bool
	alEnfocar func()
	// tinta es la de un estilo propio que dice su color: va sobre papel, que es blanco también en
	// el tema oscuro.
	tinta *color.NRGBA
}

// FocusGained trae a la vista la ficha a la que llega el tabulador.
func (f *fichaEstilo) FocusGained() {
	f.botonPequeno.FocusGained()
	if f.alEnfocar != nil {
		f.alEnfocar()
	}
}

func nuevaFichaEstilo(e estiloGaleria, nombre, rotulo string, activa bool, alPulsar func()) *fichaEstilo {
	f := &fichaEstilo{e: e, nombre: nombre, activa: activa}
	f.Texto, f.AlPulsar = rotulo, alPulsar
	f.ExtendBaseWidget(f)
	return f
}

func (f *fichaEstilo) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(AnchoFichaEstilo, AltoFichaEstilo)
}

func (f *fichaEstilo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &fichaRenderer{
		f:    f,
		caja: ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioSM),
		aro:  ui.NuevoAro(tema.RadioSM, ui.SinHueco, v),
	}
	r.muestra = ui.Texto("AaBb", f.e.esc, f.e.peso, tema.Color(f.e.token, v))
	if f.e.cursiva {
		r.muestra.FontSource = tema.Cursiva
	}
	if f.tinta != nil {
		r.papel = canvas.NewRectangle(rico.Papel)
		r.papel.CornerRadius = tema.RadioSM
		r.objs = append(r.objs, r.papel)
	}
	r.nombre = ui.Texto(f.nombre, sinInterlineado(tema.TextoXS), ui.Normal, tema.Color("text-subtle", v))
	r.objs = r.aro.Antes(slices.Concat(r.caja.Objetos(), r.objs, []fyne.CanvasObject{r.muestra, r.nombre})...)
	r.Refresh() // nace ya con su estado
	return r
}

type fichaRenderer struct {
	f               *fichaEstilo
	caja            *ui.Caja
	aro             *ui.Aro
	muestra, nombre *canvas.Text
	papel           *canvas.Rectangle
	objs            []fyne.CanvasObject
}

func (r *fichaRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *fichaRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *fichaRenderer) Destroy()                     {}

func (r *fichaRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	r.aro.Colocar(t)
	meta := sinInterlineado(tema.TextoXS)
	hueco := tema.Espacio(0.5)
	alto := r.f.e.esc.Linea + hueco + meta.Linea
	y := (t.Height - alto) / 2
	wm := ui.Medir("AaBb", r.f.e.esc, r.f.e.peso).Width
	ui.ColocarTexto(r.muestra, r.f.e.esc, (t.Width-wm)/2, y)
	if r.papel != nil {
		r.papel.Resize(fyne.NewSize(wm+2*tema.Espacio(1), r.f.e.esc.Linea+2*tema.Borde))
		r.papel.Move(fyne.NewPos((t.Width-wm)/2-tema.Espacio(1), y-tema.Borde))
	}
	// `w-full truncate px-1 text-center`.
	cabe := t.Width - 2*tema.Borde - 2*tema.Espacio(1)
	wn := ui.Truncar(r.nombre, r.f.nombre, meta, ui.Normal, cabe)
	ui.ColocarTexto(r.nombre, meta, (t.Width-wn)/2, y+r.f.e.esc.Linea+hueco)
}

func (r *fichaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo, borde := tema.Color("surface", v), tema.Color("border", v)
	switch {
	case r.f.activa:
		// `bg-selected` es translúcido: se aplana sobre la cinta.
		fondo = tokens.SobreSRGB(tema.Color("selected", v), tema.Color("surface", v))
		borde = tema.Color("primary", v)
	case r.f.Encima && !r.f.Inerte:
		fondo = tema.Color("bg-subtle", v)
	}
	r.caja.Pintar(fondo, borde)
	// Las dos tintas también, aquí y no solo al montar: si no, al cambiar de tema en
	// caliente la galería de estilos se quedaba con el texto del tema anterior.
	r.muestra.Color, r.nombre.Color = tema.Color(r.f.e.token, v), tema.Color("text-subtle", v)
	if r.f.tinta != nil {
		r.muestra.Color = *r.f.tinta
	}
	r.muestra.Refresh()
	r.nombre.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado)
	if s := r.f.Size(); s.Width > 0 { // sin tamaño todavía: la caja con borde saldría negativa
		r.Layout(s)
	}
}

// ---- Disposición ----

// Anchos de los selectores de «Disposición» (`width={100}`, `width={88}`).
const (
	AnchoSelectorMargenes float32 = 100
	AnchoSelectorTamano   float32 = 88
)

// cuerpoDisposicion es la pestaña «Disposición» (`Disposicion.tsx`): márgenes,
// orientación, tamaño, color del papel, numeración, sangría e interlineado. Los cinco
// primeros se guardan con el documento, en la capa de la página; la numeración es de la VISTA.
func (in *inicio) cuerpoDisposicion(c *editor.Contexto) fyne.CanvasObject {
	f, _ := c.Lienzo.(*Folio)
	pag := PaginaPorDefecto()
	if f != nil {
		pag = f.Pagina()
	}
	poner := func(cambio func(*Pagina)) {
		if f == nil {
			return
		}
		p := f.Pagina()
		cambio(&p)
		f.GuardarPagina(p)
		if c.Refrescar != nil {
			c.Refrescar()
		}
	}
	margenes := []editor.Opcion{
		{Valor: "48", Rotulo: c.Traducir("layout.margins.narrow")},
		{Valor: "96", Rotulo: c.Traducir("layout.margins.normal")},
		{Valor: "128", Rotulo: c.Traducir("layout.margins.wide")},
	}
	selMargen := editor.NuevoSelectorCinta(c.Traducir("layout.margins.label"), AnchoSelectorMargenes, margenes,
		strconv.Itoa(int(pag.Margen)), func(v string) {
			n, _ := strconv.Atoi(v)
			poner(func(p *Pagina) { p.Margen, p.Margenes = float32(n), [4]float32{} })
		})
	vertical := editor.NuevoBotonCinta(iconos.EdVertical, c.Traducir("layout.orientation.portrait"),
		func() { poner(func(p *Pagina) { orientar(p, false) }) })
	vertical.Activo = !pag.Apaisada
	apaisada := editor.NuevoBotonCinta(iconos.EdApaisada, c.Traducir("layout.orientation.landscape"),
		func() { poner(func(p *Pagina) { orientar(p, true) }) })
	apaisada.Activo = pag.Apaisada
	selTamano := editor.NuevoSelectorCinta(c.Traducir("layout.size.label"), AnchoSelectorTamano, tamanosDePapel(c), pag.Tamano,
		func(v string) { poner(func(p *Pagina) { p.Tamano, p.Ancho, p.Alto = v, 0, 0 }) })
	actual := "transparent"
	if pag.Papel.A > 0 {
		actual = hexDe(pag.Papel)
	}
	papel := editor.NuevaMuestraCinta(c, iconos.EdVertical, c.Traducir("layout.pageColor"), actual, editor.PaletaResaltado,
		func(v string) {
			col, _ := editor.Hex(v) // «transparent» no se lee: vuelve el blanco
			poner(func(p *Pagina) { p.Papel = col })
		})
	numerar := editor.NuevoBotonCinta(iconos.EdNotaPie, c.Traducir("layout.numbering.label"),
		func() { poner(func(p *Pagina) { p.Numerar = !p.Numerar }) })
	numerar.Activo = pag.Numerar

	interl := make([]editor.Opcion, len(Interlineados))
	for i, v := range Interlineados {
		interl[i] = editor.Opcion{Valor: strconv.FormatFloat(v, 'f', -1, 64), Rotulo: i18n.FormatNumber(in.loc, v)}
	}
	selInterl := editor.NuevoSelectorCinta(c.Traducir("paragraph.lineHeight"), AnchoSelectorCorto, interl, in.interlDisposicion,
		func(v string) { in.interlDisposicion = v; c.Mandar(editor.Interlineado, v) })
	selInterl.Inerte = c.SoloLectura
	grupos := []fyne.CanvasObject{
		editor.NuevoGrupo(c.Traducir("layout.margins"), selMargen),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("layout.orientation"), vertical, apaisada),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("layout.size"), selTamano, botonCuerpo(c, iconos.EdTamanoPagina, "layout.custom", cuerpoPapel)),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("layout.sectionBreak"), botonCuerpo(c, iconos.EdSaltoSeccion, "layout.sectionBreak", cuerpoSaltoDeSeccion),
			botonCuerpo(c, iconos.EdNumerosDeLinea, "lineNumbers.title", cuerpoLineas),
			botonCuerpo(c, iconos.EdGuiones, "hyphenation.title", cuerpoGuiones)),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("layout.pageColor"), papel),
		editor.SeparadorGrupos(),
	}
	var columnas fyne.CanvasObject
	if f != nil {
		marca, borde, cols := in.gruposDecoracion(c, f)
		grupos = append(grupos, marca, editor.SeparadorGrupos(), borde, editor.SeparadorGrupos())
		columnas = cols
	}
	grupos = append(grupos, editor.NuevoGrupo(c.Traducir("layout.numbering"), numerar), editor.SeparadorGrupos())
	if columnas != nil {
		grupos = append(grupos, columnas, editor.SeparadorGrupos())
	}
	return editor.Grupos(append(grupos,
		editor.NuevoGrupo(c.Traducir("layout.indent"),
			c.Boton(iconos.EdMenosSangria, "indent.decrease", false, editor.MenosSangria),
			c.Boton(iconos.EdMasSangria, "indent.increase", false, editor.MasSangria),
		),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("paragraph.lineHeight"), selInterl),
	)...)
}

// tamanosDePapel son los del selector. Los ISO y «Legal» son nombres de formato; «Carta» se
// traduce.
func tamanosDePapel(c *editor.Contexto) []editor.Opcion {
	return []editor.Opcion{
		{Valor: "a4", Rotulo: c.Traducir("layout.size.a4")},
		{Valor: "carta", Rotulo: c.Traducir("layout.size.letter")},
		{Valor: "legal", Rotulo: c.Traducir("layout.size.legal")},
		{Valor: "a3", Rotulo: "A3"},
		{Valor: "a5", Rotulo: "A5"},
		{Valor: "b5", Rotulo: "B5"},
	}
}

// orientar pone la página vertical o apaisada; la de un documento con su propio tamaño se gira.
func orientar(p *Pagina, apaisada bool) {
	if p.Ancho > 0 && (p.Ancho > p.Alto) != apaisada {
		p.Ancho, p.Alto = p.Alto, p.Ancho
	}
	p.Apaisada = apaisada
}

// hexDe escribe un color como `#RRGGBB`, que es como lo guarda la paleta.
func hexDe(c color.NRGBA) string {
	const cifras = "0123456789ABCDEF"
	b := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, v := range []uint8{c.R, c.G, c.B} {
		b[1+2*i], b[2+2*i] = cifras[v>>4], cifras[v&15]
	}
	return string(b)
}
