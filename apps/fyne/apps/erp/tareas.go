// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"image/color"
	"math"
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

// # Tareas (`Tareas.tsx`)
//
// Lo que toca hacer, por fecha: las vencidas, las de hoy y las que vienen. Medido en el
// arnés (1280×800, 2026-09-23):
//
//	cabecera   título `text-lg`, frase `text-sm` con `max-w-prose` (463,08), y a la
//	           derecha «Mías · De todos» (114×24,75, botones `px-3 py-1`); `pb-4` y filete
//	grupos     `space-y-6`; título en versalitas, `space-y-2`, lista `rounded-lg border`
//	fila       50,75: `px-4 py-3`, resumen `text-sm font-medium` y debajo `text-xs`;
//	           a la derecha la fecha, «Subir», «Hecha» y «Descartar» con `gap-1.5`

// Medidas de Tareas.
const (
	// TareasGapGrupos es el `space-y-6` de la pantalla.
	TareasGapGrupos float32 = 6 * 0.25 * tema.Rem
	// FilaTareaPX y FilaTareaPY son el `px-4 py-3` de una fila.
	FilaTareaPX float32 = 4 * 0.25 * tema.Rem
	FilaTareaPY float32 = 3 * 0.25 * tema.Rem
	// HuecoAccionesTarea es el `gap-1.5` de la derecha.
	HuecoAccionesTarea float32 = 1.5 * 0.25 * tema.Rem
	// MiasPX y MiasPY son el `px-3 py-1` de «Mías» y «De todos».
	MiasPX float32 = 3 * 0.25 * tema.Rem
	MiasPY float32 = 1 * 0.25 * tema.Rem
	// VacioTareasIlustracion es el `size={96}` de la ilustración del calendario.
	VacioTareasIlustracion float32 = 96
)

// anchoProsa es `max-w-prose` (65ch) a `text-sm`: 507, medido en Chromium con IBM Plex
// Sans (65 × 0,6 × 13; ver ProsaObligaciones, que es la misma medida).
//
// ponytail: un píxel de holgura al repartir (HolguraReparto), por el error del conformador
// acumulado en una frase larga (≈0,007 px por letra): sin ella, una frase que en la web
// cabe justa en su línea aquí saltaba a dos y la cabecera crecía un renglón.
func anchoProsa() float32 { return ProsaObligaciones }

// HolguraReparto es ese píxel.
const HolguraReparto float32 = 1

// Tareas es el estado de la pantalla.
type Tareas struct {
	tr  *i18n.Translator
	loc i18n.Locale
	// Mias es el filtro de arriba: las de quien mira (por defecto) o las de todos.
	Mias bool
	// Lista son las pendientes; nil, cargando.
	Lista []api.ERPActividad
	// Ocupada es la tarea cuyo botón está esperando al servicio.
	Ocupada string
	// Ventana decide el reparto.
	Ventana float32
	// Hoy es la fecha de hoy (AAAA-MM-DD); se deja abierta para el guardián.
	Hoy string

	AlMias   func(bool)
	AlAbrir  func(modelo, id string)
	AlCerrar func(a api.ERPActividad, como string)
	AlSubir  func(a api.ERPActividad)
	// AlCrear abre «Planificar tarea»: una tarea suelta, que no cuelga de ningún registro.
	AlCrear func()
}

// NuevaTareas crea la pantalla con el filtro de «Mías».
func NuevaTareas(tr *i18n.Translator) *Tareas {
	return &Tareas{tr: tr, loc: tr.Locale(), Mias: true}
}

func (t *Tareas) t(clave string) string { return t.tr.T(clave, nil) }

// grupo es una de las tres secciones.
type grupo struct {
	titulo string
	filas  []api.ERPActividad
}

// Grupos reparte las tareas en vencidas, hoy y próximas, y deja fuera las vacías.
func (t *Tareas) Grupos() []grupo {
	hoy := t.Hoy
	if hoy == "" {
		hoy = HoyISO(time.Now())
	}
	gs := []grupo{{titulo: t.t("tasks.overdue")}, {titulo: t.t("tasks.today")}, {titulo: t.t("tasks.upcoming")}}
	for _, a := range t.Lista {
		switch {
		case a.Vence < hoy:
			gs[0].filas = append(gs[0].filas, a)
		case a.Vence == hoy:
			gs[1].filas = append(gs[1].filas, a)
		default:
			gs[2].filas = append(gs[2].filas, a)
		}
	}
	var out []grupo
	for _, g := range gs {
		if len(g.filas) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// Objeto arma la pantalla.
func (t *Tareas) Objeto(v tema.Variante) fyne.CanvasObject {
	ancho := anchoUtilDe(t.Ventana, AnchoContenidoLista)
	p := &pila{}
	cab, altoCab := t.cabecera(v, ancho)
	p.add(cab, altoCab, 0)
	switch {
	case t.Lista == nil:
		alto := float32(2*12*0.25*tema.Rem + 24)
		p.add(centrado(ui.NuevaRueda(24, "text-muted", v), alto), alto, TareasGapGrupos)
	case len(t.Grupos()) == 0:
		x := ui.NuevoVacio(t.t("tasks.allDone"), t.t("tasks.allDoneHint"))
		x.Ilustracion = iconos.Pintar(iconos.VacioCalendario, v).A(VacioTareasIlustracion).Objeto()
		alto := x.MedidaVacio(ancho)
		p.add(centrado(x, alto), alto, TareasGapGrupos)
	default:
		hoy := t.Hoy
		if hoy == "" {
			hoy = HoyISO(time.Now())
		}
		for _, g := range t.Grupos() {
			titulo := ui.NuevoVersal(g.titulo, tema.TextoXS, ui.SemiNegrita, tema.Color("text-subtle", v))
			p.add(titulo.Objeto(), tema.TextoXS.Linea, TareasGapGrupos)
			o, alto := t.lista(v, g.filas, hoy)
			p.add(o, alto, SeccionGap)
		}
	}
	o, alto := p.objeto()
	return enPagina(o, alto, AnchoContenidoLista)
}

// cabecera es el título, la frase y el conmutador de «Mías · De todos».
func (t *Tareas) cabecera(v tema.Variante, ancho float32) (fyne.CanvasObject, float32) {
	grupo := NuevoConmutadorMias(t.t("tasks.title"), t.t("tasks.mine"), t.t("tasks.all"), t.Mias, func(mias bool) {
		if t.AlMias != nil {
			t.AlMias(mias)
		}
	})
	if t.AlCrear == nil {
		return cabeceraConGrupo(v, t.Ventana, ancho, t.t("tasks.title"), t.t("tasks.subtitle"), grupo)
	}
	crear := ui.NuevoBoton(t.t("tasks.plan"), t.AlCrear).Con(ui.Primario, ui.TallaSM).ConIcono(iconos.Mas, 14)
	crear.MargenIcono = tema.Espacio(1)
	return cabeceraConGrupo(v, t.Ventana, ancho, t.t("tasks.title"), t.t("tasks.subtitle"), grupo, crear)
}

// cabeceraConGrupo es la cabecera de Tareas y de Aprobaciones: título `text-lg`, frase
// `text-sm` con `max-w-prose` y, a la derecha, el grupo de filtro; `pb-4` y filete. En el
// móvil el grupo baja (`flex-col sm:flex-row`).
func cabeceraConGrupo(v tema.Variante, ventana, ancho float32, texto, subtitulo string, grupo *GrupoFiltro, botones ...fyne.CanvasObject) (fyne.CanvasObject, float32) {
	titulo := ui.Texto(texto, tema.TextoLG, ui.SemiNegrita, tema.Color("text", v))
	frase := ui.NuevoParrafo(subtitulo, tema.TextoSM, ui.Normal, "text-muted", v)
	acciones := append([]fyne.CanvasObject{grupo}, botones...)
	der := container.New(ui.Flujo{Hueco: HuecoCabecera, Ancho: ancho}, acciones...)
	// Lo que ocupan en una fila; si no caben (el teléfono, un idioma largo), se parten.
	g := fyne.NewSize(HuecoCabecera*float32(len(acciones)-1), 0)
	for _, o := range acciones {
		g.Width += o.MinSize().Width
	}
	g.Width = min(g.Width, ancho)
	g.Height = ui.AltoA(der, g.Width)
	sm := ventana == 0 || ventana >= ui.CorteSM
	anchoTexto := ancho
	if sm {
		anchoTexto = max(ancho-g.Width-HuecoCabeceraFila, 0)
	}
	anchoFrase := min(anchoTexto, anchoProsa())
	altoFrase := ui.AltoParrafo(frase, anchoFrase+HolguraReparto)
	izq := tema.TextoLG.Linea + TituloMT + altoFrase
	alto := max(izq, g.Height)
	if !sm {
		alto = izq + HuecoCabeceraFila + g.Height
	}
	l := &cabeceraTareas{
		titulo: titulo, frase: frase, grupo: der, tamGrupo: g, anchoFrase: anchoFrase, altoFrase: altoFrase, sm: sm,
		filete: canvas.NewRectangle(tema.Color("border", v)), altoIzq: izq,
	}
	alto += CabeceraPB + tema.Borde
	l.alto = alto
	return container.New(l, titulo, frase, der, l.filete), alto
}

// TituloMT es el `mt-1` de la frase y CabeceraPB el `pb-4` de la cabecera.
const (
	TituloMT   float32 = 1 * 0.25 * tema.Rem
	CabeceraPB float32 = 4 * 0.25 * tema.Rem
)

type cabeceraTareas struct {
	titulo                *canvas.Text
	frase                 *ui.Parrafo
	grupo                 fyne.CanvasObject
	tamGrupo              fyne.Size
	anchoFrase, altoFrase float32
	altoIzq, alto         float32
	sm                    bool
	filete                *canvas.Rectangle
}

func (c *cabeceraTareas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, c.alto) }
func (c *cabeceraTareas) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	ui.ColocarTexto(c.titulo, tema.TextoLG, 0, 0)
	c.frase.Move(fyne.NewPos(0, tema.TextoLG.Linea+TituloMT))
	c.frase.Resize(fyne.NewSize(c.anchoFrase+HolguraReparto, c.altoFrase))
	g := c.tamGrupo
	c.grupo.Resize(g)
	if c.sm {
		c.grupo.Move(fyne.NewPos(t.Width-g.Width, 0))
	} else {
		c.grupo.Move(fyne.NewPos(0, c.altoIzq+HuecoCabeceraFila))
	}
	c.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	c.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
}

// lista es un grupo: `ul.rounded-lg.border.divide-y` con una fila por tarea.
func (t *Tareas) lista(v tema.Variante, filas []api.ERPActividad, hoy string) (fyne.CanvasObject, float32) {
	bloques := make([]bloque, 0, len(filas))
	for _, a := range filas {
		o, alto := t.fila(v, a, hoy)
		bloques = append(bloques, bloque{o, alto, 0})
	}
	return enListaConFiletes(v, bloques)
}

// fila es una tarea: resumen y, debajo, tipo · registro · responsable; a la derecha la
// fecha y las acciones. En el móvil las acciones bajan (`flex-col sm:flex-row`).
func (t *Tareas) fila(v tema.Variante, a api.ERPActividad, hoy string) (fyne.CanvasObject, float32) {
	act := a
	fecha := diaMes(t.loc, a.Vence)
	der := []pieza{piezaDe(ui.NuevaInsignia(fecha, tonoVence(a.Vence, hoy)), ui.MedidaInsignia(fecha))}
	ocupada := t.Ocupada == a.ID
	if a.Tipo == "subir_documento" && a.Registro != "" {
		s := botonXS(t.tr.T("docs.upload", nil), ui.Primario, iconos.Subir, func() {
			if t.AlSubir != nil {
				t.AlSubir(act)
			}
		})
		s.Cargando = ocupada
		// ponytail: sin selector de ficheros del sistema (el móvil, un Linux sin zenity
		// ni kdialog) el botón está y no abre nada.
		s.Inerte = t.AlSubir == nil
		der = append(der, piezaDe(s, s.MinSize()))
	}
	h := botonXS(t.t("tasks.done"), ui.Secundario, iconos.Tic, func() {
		if t.AlCerrar != nil {
			t.AlCerrar(act, "hecha")
		}
	})
	h.Cargando = ocupada
	d := ui.NuevoBoton(t.t("tasks.cancel"), func() {
		if t.AlCerrar != nil {
			t.AlCerrar(act, "cancelar")
		}
	}).Con(ui.Fantasma, ui.TallaXS)
	d.Inerte = ocupada
	der = append(der, piezaDe(h, h.MinSize()), piezaDe(d, d.MinSize()))

	// La segunda línea: el tipo, el registro (subrayado, abre su ficha) y, en «De todos»,
	// quién la tiene.
	sub := []pieza{textoPieza(RotuloTipo(a.Tipo, t.tr), tema.TextoXS, ui.Normal, "text-subtle", v)}
	if a.Registro != "" && a.Modelo != "" && a.Modelo != "obligacion" {
		sub = append(sub, textoPieza(" · ", tema.TextoXS, ui.Normal, "text-subtle", v))
		nombre := a.RegistroEtiqueta
		if nombre == "" {
			nombre = t.t("tasks.open")
		}
		en := ui.NuevoEnlace(nombre, tema.TextoXS, ui.Normal, "text-subtle", func() {
			if t.AlAbrir != nil {
				t.AlAbrir(act.Modelo, act.Registro)
			}
		})
		sub = append(sub, piezaDe(en, fyne.NewSize(ui.Medir(nombre, tema.TextoXS, ui.Normal).Width, tema.TextoXS.Linea)))
	}
	if !t.Mias && a.ResponsableNombre != "" {
		sub = append(sub, textoPieza(" · "+a.ResponsableNombre, tema.TextoXS, ui.Normal, "text-subtle", v))
	}
	sm := t.Ventana == 0 || t.Ventana >= ui.CorteSM
	ancho := anchoUtilDe(t.Ventana, AnchoContenidoLista) - 2*tema.Borde
	return filaConAcciones(ancho, sm, der, func(cabe float32) (arriba, abajo []pieza) {
		return []pieza{textoOParrafo(a.Resumen, tema.TextoSM, ui.Medio, "text", v, cabe)}, sub
	})
}

// textoOParrafo es un texto suelto si cabe en `cabe` y, si no, el párrafo que lo parte en
// las líneas que hagan falta, como el `<p>` de la web.
func textoOParrafo(s string, e tema.Escalon, p ui.Peso, token string, v tema.Variante, cabe float32) pieza {
	if ui.Medir(s, e, p).Width <= cabe {
		return textoPieza(s, e, p, token, v)
	}
	par := ui.NuevoParrafo(s, e, p, token, v)
	return pieza{par, cabe, ui.AltoParrafo(par, cabe), false}
}

// filaConAcciones es la fila `px-4 py-3` de Tareas y de Aprobaciones: dos renglones y, a
// su derecha, las acciones; en el teléfono bajan (`flex-col gap-2 sm:flex-row`) y ocupan
// las líneas que hagan falta (`flex-wrap gap-1.5`). `renglones` recibe el ancho que les queda.
func filaConAcciones(ancho float32, sm bool, der []pieza, renglones func(cabe float32) (arriba, abajo []pieza)) (fyne.CanvasObject, float32) {
	cabe := max(ancho-2*FilaTareaPX, 0)
	l := &filaAcciones{sm: sm, der: der, hueco: HuecoCabecera, fondo: canvas.NewRectangle(color.NRGBA{})}
	anchos, altos := medidasDe(der)
	paraAcciones := cabe
	if sm {
		paraAcciones = math.MaxFloat32
	}
	l.posDer, l.tamDer = Envolver(anchos, altos, HuecoAccionesTarea, HuecoAccionesTarea, paraAcciones)
	if sm {
		cabe = max(cabe-l.tamDer.Width-HuecoCabeceraFila, 0)
	}
	l.arriba, l.abajo = renglones(cabe)
	var a1, a2 fyne.Size
	l.posArriba, a1 = envolverRenglon(l.arriba, cabe)
	l.posAbajo, a2 = envolverRenglon(l.abajo, cabe)
	l.altoArriba, l.altoIzq = a1.Height, a1.Height+a2.Height
	alto := max(l.altoIzq, l.tamDer.Height)
	if !sm {
		if ui.EsTactil() && hayEnlace(l.abajo) {
			// Del centro del enlace al de los botones, 44: sus dianas no se pisan.
			l.hueco = (ui.SueloTactilBarra - tema.TextoXS.Linea) / 2
		}
		alto = l.altoIzq + l.hueco + l.tamDer.Height
	}
	objs := append([]fyne.CanvasObject{l.fondo}, objetosDe(l.arriba, l.abajo, der)...)
	return container.New(l, objs...), alto + 2*FilaTareaPY
}

// envolverRenglon coloca las piezas de un renglón, que salta de línea entre ellas; la que
// no cabe ni sola se recorta.
func envolverRenglon(ps []pieza, cabe float32) ([]fyne.Position, fyne.Size) {
	for i, p := range ps {
		if _, enlace := p.obj.(*ui.Enlace); enlace {
			ps[i].ancho = min(p.ancho, cabe)
		}
	}
	anchos, altos := medidasDe(ps)
	return Envolver(anchos, altos, 0, 0, cabe)
}

func hayEnlace(ps []pieza) bool {
	return slices.ContainsFunc(ps, func(p pieza) bool { _, si := p.obj.(*ui.Enlace); return si })
}

type filaAcciones struct {
	fondo                       *canvas.Rectangle
	arriba, abajo, der          []pieza
	posArriba, posAbajo, posDer []fyne.Position
	tamDer                      fyne.Size
	altoArriba, altoIzq, hueco  float32
	sm                          bool
}

func (f *filaAcciones) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }
func (f *filaAcciones) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	f.fondo.Resize(t)
	x0, y0 := FilaTareaPX, FilaTareaPY
	if f.sm {
		y0 = (t.Height - f.altoIzq) / 2
	}
	colocarPiezas(f.arriba, f.posArriba, x0, y0)
	colocarPiezas(f.abajo, f.posAbajo, x0, y0+f.altoArriba)
	xd, yd := t.Width-FilaTareaPX-f.tamDer.Width, (t.Height-f.tamDer.Height)/2
	if !f.sm {
		xd, yd = x0, y0+f.altoIzq+f.hueco
	}
	colocarPiezas(f.der, f.posDer, xd, yd)
}

// GrupoFiltro es el grupo de botones pegados dentro de un perfil, con UNO elegido en
// `bg-selected` y peso 600: «Mías · De todos» de Tareas y «Pendientes · Aprobadas ·
// Rechazadas» de Aprobaciones. Botones `px-3 py-1 text-sm`.
type GrupoFiltro struct {
	ui.Pulsable
	// Opciones son los rótulos, YA traducidos.
	Opciones []string
	// Elegida es el índice activo.
	Elegida  int
	AlElegir func(i int)
}

// ConmutadorMias es el GrupoFiltro de Tareas.
type ConmutadorMias = GrupoFiltro

// NuevoGrupoFiltro crea el grupo. `nombre` es su `aria-label`.
func NuevoGrupoFiltro(nombre string, opciones []string, elegida int, alElegir func(int)) *GrupoFiltro {
	g := &GrupoFiltro{Opciones: opciones, Elegida: elegida, AlElegir: alElegir}
	g.Nombre = nombre
	g.ExtendBaseWidget(g)
	return g
}

// NuevoConmutadorMias crea «Mías · De todos». `nombre` es su `aria-label`.
func NuevoConmutadorMias(nombre, mias, todos string, enMias bool, alElegir func(bool)) *ConmutadorMias {
	elegida := 1
	if enMias {
		elegida = 0
	}
	return NuevoGrupoFiltro(nombre, []string{mias, todos}, elegida, func(i int) {
		if alElegir != nil {
			alElegir(i == 0)
		}
	})
}

func anchoMias(s string, activa bool) float32 {
	return ui.Medir(s, tema.TextoSM, pesoOpcion2(activa)).Width + 2*MiasPX
}

func pesoOpcion2(activa bool) ui.Peso {
	if activa {
		return ui.SemiNegrita
	}
	return ui.Normal
}

// anchoOpcion es lo que mide el botón `i`, con el peso que le toca.
func (c *GrupoFiltro) anchoOpcion(i int) float32 { return anchoMias(c.Opciones[i], i == c.Elegida) }

// MinSize son los botones con el borde. Medido «Mías · De todos»: 114×24,75.
func (c *GrupoFiltro) MinSize() fyne.Size {
	c.ExtendBaseWidget(c)
	ancho := 2 * tema.Borde
	for i := range c.Opciones {
		ancho += c.anchoOpcion(i)
	}
	return fyne.NewSize(ancho, ui.SueloTactil(tema.TextoSM.Linea+2*MiasPY+2*tema.Borde))
}

// Tapped elige el botón que cae bajo el puntero.
func (c *GrupoFiltro) Tapped(e *fyne.PointEvent) {
	x := tema.Borde
	for i := range c.Opciones {
		x += c.anchoOpcion(i)
		if e.Position.X < x || i == len(c.Opciones)-1 {
			if c.AlElegir != nil && i != c.Elegida {
				c.AlElegir(i)
			}
			return
		}
	}
}

// CreateRenderer construye el perfil y los rótulos.
func (c *GrupoFiltro) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// El grupo no tiene fondo en la web: lo de detrás es la hoja, que no siempre es `bg`.
	r := &grupoFiltroRenderer{
		c:    c,
		aro:  ui.NuevoAro(tema.RadioMD, ui.SinHueco, v),
		caja: ui.NuevaCaja(tema.Color(ui.FondoHoja(), v), tema.Color("border", v), tema.RadioMD),
		sel:  canvas.NewRectangle(tema.Color("selected", v)),
	}
	for i, s := range c.Opciones {
		activa := i == c.Elegida
		r.rotulos = append(r.rotulos, ui.Texto(s, tema.TextoSM, pesoOpcion2(activa), tema.Color(tintaOpcion(activa, v), v)))
	}
	r.Refresh()
	return r
}

type grupoFiltroRenderer struct {
	c       *GrupoFiltro
	aro     *ui.Aro
	caja    *ui.Caja
	sel     *canvas.Rectangle
	rotulos []*canvas.Text
}

func (r *grupoFiltroRenderer) MinSize() fyne.Size { return r.c.MinSize() }
func (r *grupoFiltroRenderer) Objects() []fyne.CanvasObject {
	objs := append(append(r.aro.Objetos(), r.caja.Objetos()...), r.sel)
	for _, t := range r.rotulos {
		objs = append(objs, t)
	}
	return objs
}
func (r *grupoFiltroRenderer) Destroy() {}

func (r *grupoFiltroRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	alto := t.Height - 2*tema.Borde
	// El velo sigue la esquina de dentro del perfil por su lado de fuera: cuadrado,
	// tapaba el borde redondeado en las esquinas de su extremo. Por dentro va recto.
	d := max(tema.RadioMD-tema.Borde, 0)
	x, y := tema.Borde, (t.Height-tema.TextoSM.Linea)/2
	ultima := len(r.c.Opciones) - 1
	for i, rot := range r.rotulos {
		a := r.c.anchoOpcion(i)
		if i == r.c.Elegida {
			r.sel.Move(fyne.NewPos(x, tema.Borde))
			r.sel.Resize(fyne.NewSize(a, alto))
			izq, der := float32(0), float32(0)
			if i == 0 {
				izq = d
			}
			if i == ultima {
				der = d
			}
			r.sel.TopLeftCornerRadius, r.sel.BottomLeftCornerRadius = izq, izq
			r.sel.TopRightCornerRadius, r.sel.BottomRightCornerRadius = der, der
		}
		ui.ColocarTexto(rot, tema.TextoSM, x+MiasPX, y)
		x += a
	}
}

func (r *grupoFiltroRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.aro.Ver(r.c.Enfocado())
	r.aro.Pintar(v)
}

// nuevaTarea es el diálogo de «Planificar tarea» desde Tareas: el mismo formulario que el de
// una ficha, sin registro del que colgar. Si no se puede crear, lo escrito se queda.
func (p *Pantalla) nuevaTarea() {
	if p.svc == nil || p.lienzo == nil {
		return
	}
	plan := nuevoPlan(p.tr, nil)
	d := p.nuevoDialogoVivo(p.t("tasks.plan"), ui.DialogoSM)
	fallo, guardando := "", false
	guardar := func() {
		resumen := strings.TrimSpace(plan.resumen.Texto())
		if resumen == "" || guardando {
			return
		}
		guardando, fallo = true, ""
		d.pintar()
		tipo, vence, para := plan.tipo(), plan.vence(), plan.responsable()
		p.fondo(func() {
			ctx, cancelar := p.ctx()
			defer cancelar()
			err := p.svc.CrearActividad(ctx, "", "", tipo, resumen, vence, para)
			enHilo(func() {
				guardando = false
				if err != nil {
					fallo = MensajeDeError(err, p.tr)
					d.pintar()
					return
				}
				d.Cerrar()
				p.avisar(ui.AvisoExito, p.t("toast.created"))
				p.cargarTareas()
				p.contarTareas()
			})
		})
	}
	var boton *ui.Boton
	plan.resumen.AlTeclear = alIntro(guardar)
	plan.resumen.AlCambiar(func(s string) {
		if boton != nil {
			boton.Inerte = strings.TrimSpace(s) == ""
			boton.Refresh()
		}
	})
	d.Cuerpo = func(_ tema.Variante, ancho float32) fyne.CanvasObject {
		var hijos []fyne.CanvasObject
		if fallo != "" {
			hijos = append(hijos, avisoEn(fallo, ui.AyudaPeligro, ancho))
		}
		campo := func(clave string, obligatorio bool, o fyne.CanvasObject) {
			hijos = append(hijos, ui.GrupoCampo(p.t(clave), obligatorio, o, "", ""))
		}
		plan.selector.Ancho, plan.fecha.Ancho = ancho, 0
		campo("tasks.type", false, plan.selector)
		campo("tasks.summary", true, plan.resumen)
		campo("tasks.due", false, plan.fecha)
		if plan.quien != nil {
			plan.quien.Ancho = ancho
			campo("tasks.owner", false, plan.quien)
		}
		return columna(tema.Espacio(3), hijos...)
	}
	d.Pie = func() []fyne.CanvasObject {
		boton = ui.NuevoBoton(p.t("action.save"), guardar).Con(ui.Primario, ui.TallaMD)
		boton.Cargando, boton.Inerte = guardando, strings.TrimSpace(plan.resumen.Texto()) == ""
		return []fyne.CanvasObject{ui.NuevoBoton(p.t("action.close"), d.Cerrar).Con(ui.Fantasma, ui.TallaMD), boton}
	}
	d.Foco = plan.resumen
	d.abrir()
	p.fondo(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		equipo, err := p.svc.Equipo(ctx)
		if err != nil || len(equipo) == 0 {
			return // sin directorio la tarea es de quien la crea, como en la ficha
		}
		enHilo(func() {
			con := nuevoPlan(p.tr, equipo)
			plan.quien, plan.equipo = con.quien, con.equipo
			d.pintar()
		})
	})
}
