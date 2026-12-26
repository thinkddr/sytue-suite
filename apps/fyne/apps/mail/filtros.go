// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # Filtros rápidos (`FILTROS_RAPIDOS` de utils.ts)
//
// No leídos, destacados y con adjuntos, bajo la búsqueda: conmutadores, uno a la vez,
// y pulsar el activo vuelve a «todas». Filtran lo YA cargado —la lista sigue pidiendo
// páginas—, sin otra consulta al servicio.

// FiltroRapido es el filtro de la lista. El cero es «todas».
type FiltroRapido int

// Los filtros, en el orden de la franja.
const (
	FiltroTodas FiltroRapido = iota
	FiltroNoLeidas
	FiltroDestacadas
	FiltroConAdjuntos
	// FiltroImportantes solo se ofrece con alguien en la lista de importantes.
	FiltroImportantes
)

// rotuloFiltro es `ROTULO_FILTRO` de MessageList.tsx.
var rotuloFiltro = map[FiltroRapido]string{
	FiltroTodas:       "filter.showAll",
	FiltroNoLeidas:    "filter.unread",
	FiltroDestacadas:  "filter.starred",
	FiltroConAdjuntos: "filter.attachments",
	FiltroImportantes: "vip.filter",
}

// cruzaCategorias dice si un filtro mira toda la bandeja y no solo la categoría puesta en el
// teléfono: allí van como una categoría más.
func (f FiltroRapido) cruzaCategorias() bool { return f != FiltroTodas && f != FiltroNoLeidas }

// FiltrarConversaciones es `filtrarConversaciones`: lo que deja ver un filtro. La
// conversación ABIERTA se queda aunque deje de cumplirlo —abrir una sin leer la marca
// leída, y que desaparezca bajo el cursor es perder el sitio—; sale al abrir otra.
func FiltrarConversaciones(cs []Conversacion, f FiltroRapido, abierta string) []Conversacion {
	if f == FiltroTodas {
		return cs
	}
	out := make([]Conversacion, 0, len(cs))
	for _, c := range cs {
		cumple := (f == FiltroNoLeidas && c.SinLeer) || (f == FiltroDestacadas && c.Destacada) ||
			(f == FiltroConAdjuntos && c.ConAdjunto) || (f == FiltroImportantes && c.Importante)
		if cumple || (abierta != "" && c.HiloID == abierta) {
			out = append(out, c)
		}
	}
	return out
}

// ConteosFiltro son los recuentos vivos de cada filtro rápido sobre la lista cargada
// (`filterCounts` de MessageList.tsx).
type ConteosFiltro struct {
	NoLeidas    int
	Destacadas  int
	ConAdjuntos int
	Importantes int
}

// ContarFiltros calcula cuántas conversaciones cumplen cada filtro sobre la lista sin filtrar.
func ContarFiltros(cs []Conversacion) ConteosFiltro {
	var c ConteosFiltro
	for _, h := range cs {
		if h.SinLeer {
			c.NoLeidas++
		}
		if h.Destacada {
			c.Destacadas++
		}
		if h.ConAdjunto {
			c.ConAdjuntos++
		}
		if h.Importante {
			c.Importantes++
		}
	}
	return c
}

func (c ConteosFiltro) de(f FiltroRapido) int {
	switch f {
	case FiltroNoLeidas:
		return c.NoLeidas
	case FiltroDestacadas:
		return c.Destacadas
	case FiltroConAdjuntos:
		return c.ConAdjuntos
	case FiltroImportantes:
		return c.Importantes
	default:
		return 0
	}
}

// Las medidas de la franja (`MessageList.tsx`):
// `border-border-subtle flex flex-nowrap items-center gap-1 overflow-x-auto border-b px-4 py-1.5`
// con píldoras `rounded-control h-7 px-2.5 gap-1.5 text-xs` (`pointer-coarse:min-h-11 px-3`),
// sin borde y con relleno `bg-selected` cuando están activas.
const (
	rellenoFiltros     float32 = 1.5 * 0.25 * tema.Rem // py-1.5 (6)
	huecoFiltros       float32 = 1 * 0.25 * tema.Rem   // gap-1 (4)
	altoBotonFiltro    float32 = 7 * 0.25 * tema.Rem   // h-7 (28)
	margenFiltroEscrit float32 = 2.5 * 0.25 * tema.Rem // px-2.5 (10)
	margenFiltroTactil float32 = 3 * 0.25 * tema.Rem   // pointer-coarse:px-3 (12)
	huecoCuentaFiltro  float32 = 1.5 * 0.25 * tema.Rem // gap-1.5 (6)
)

var escalonCuentaFiltro = tema.Escalon{Tam: tema.Texto2XS.Tam, Linea: tema.Texto2XS.Tam}

// AltoFiltros es lo que ocupa la franja con su filete en escritorio (41 px).
var AltoFiltros = 2*rellenoFiltros + altoBotonFiltro + tema.Borde

// filtrosDeLaFranja son los conmutadores, en su orden.
var filtrosDeLaFranja = []FiltroRapido{FiltroNoLeidas, FiltroDestacadas, FiltroConAdjuntos, FiltroImportantes}

func margenBotonFiltro() float32 {
	if esTactil() {
		return margenFiltroTactil
	}
	return margenFiltroEscrit
}

func pesoTextoFiltro(activo bool) ui.Peso {
	if activo {
		return ui.SemiNegrita
	}
	return ui.Medio
}

func pesoCuentaFiltro(activo bool) ui.Peso {
	if activo {
		return ui.SemiNegrita
	}
	return ui.Normal
}

// MedidaBotonFiltro es la medida declarada de una píldora de filtro rápido (única fuente
// de verdad para MinSize y Layout).
func MedidaBotonFiltro(texto string, cuenta int, activo bool) fyne.Size {
	px := margenBotonFiltro()
	ancho := 2*px + ui.Medir(texto, tema.TextoXS, pesoTextoFiltro(activo)).Width
	if cuenta > 0 {
		ancho += huecoCuentaFiltro + ui.Medir(numero(cuenta), escalonCuentaFiltro, pesoCuentaFiltro(activo)).Width
	}
	return fyne.NewSize(ancho, ui.SueloTactil(altoBotonFiltro))
}

// botonFiltro es un botón de filtro rápido de `MessageList.tsx`: píldora sin borde,
// `bg-selected text-primary-text font-semibold` activa y recuento tabular integrado.
type botonFiltro struct {
	ui.Pulsable
	Texto     string
	Cuenta    int
	Activo    bool
	AlEnfocar func()
}

var _ fyne.Widget = (*botonFiltro)(nil)

func nuevoBotonFiltro(texto string, alPulsar func()) *botonFiltro {
	b := &botonFiltro{Texto: texto}
	b.Nombre, b.AlPulsar = texto, alPulsar
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonFiltro) MinSize() fyne.Size {
	return MedidaBotonFiltro(b.Texto, b.Cuenta, b.Activo)
}

func (b *botonFiltro) FocusGained() {
	b.Pulsable.FocusGained()
	if b.AlEnfocar != nil {
		b.AlEnfocar()
	}
}

// radioBotonFiltro es `rounded-control` en las dos formas: en Marco fue una píldora hasta
// el 2026-12-20 (docs/design.md §4.3).
func radioBotonFiltro() float32 {
	return tema.Forma("radius-control")
}

func (b *botonFiltro) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := radioBotonFiltro()
	fondo := canvas.NewRectangle(color.NRGBA{})
	fondo.CornerRadius = radio
	r := &botonFiltroRenderer{
		b:      b,
		fondo:  fondo,
		aro:    ui.NuevoAroCon("focus-ring", radio, ui.SinHueco, v),
		rotulo: ui.Texto(b.Texto, tema.TextoXS, ui.Medio, tema.Color("text-muted", v)),
		cuenta: ui.Texto("", escalonCuentaFiltro, ui.Normal, tema.Color("text-subtle", v)),
	}
	r.objetos = append(r.aro.Antes(r.fondo), r.rotulo, r.cuenta)
	r.Refresh()
	return r
}

type botonFiltroRenderer struct {
	b       *botonFiltro
	fondo   *canvas.Rectangle
	aro     *ui.Aro
	rotulo  *canvas.Text
	cuenta  *canvas.Text
	objetos []fyne.CanvasObject
}

func (r *botonFiltroRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonFiltroRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonFiltroRenderer) Destroy()                     {}

func (r *botonFiltroRenderer) Layout(t fyne.Size) {
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	r.aro.Colocar(t)
	px := margenBotonFiltro()
	pTexto := pesoTextoFiltro(r.b.Activo)
	ui.ColocarTexto(r.rotulo, tema.TextoXS, px, (t.Height-tema.TextoXS.Linea)/2)
	if r.b.Cuenta > 0 {
		wTexto := ui.Medir(r.b.Texto, tema.TextoXS, pTexto).Width
		ui.ColocarTexto(r.cuenta, escalonCuentaFiltro, px+wTexto+huecoCuentaFiltro, (t.Height-escalonCuentaFiltro.Linea)/2)
	}
}

func (r *botonFiltroRenderer) Refresh() {
	b := r.b
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := radioBotonFiltro()
	r.fondo.CornerRadius = radio
	r.aro.CambiarRadio(radio)
	switch {
	case b.Activo:
		sel := tema.Color("selected", v)
		pri := tema.Color("primary-text", v)
		r.fondo.FillColor = sel
		r.rotulo.Color = pri
		r.cuenta.Color = tokens.Aplanar(pri, 0.85, sel)
	case b.Encima():
		r.fondo.FillColor = tema.Color("bg-subtle", v)
		r.rotulo.Color = tema.Color("text", v)
		r.cuenta.Color = tema.Color("text-subtle", v)
	default:
		r.fondo.FillColor = color.NRGBA{}
		r.rotulo.Color = tema.Color("text-muted", v)
		r.cuenta.Color = tema.Color("text-subtle", v)
	}
	r.rotulo.Text = b.Texto
	r.rotulo.FontSource = pesoTextoFiltro(b.Activo).Cara()
	if b.Cuenta > 0 {
		r.cuenta.Text = numero(b.Cuenta)
		r.cuenta.FontSource = pesoCuentaFiltro(b.Activo).Cara()
		r.cuenta.Show()
	} else {
		r.cuenta.Text = ""
		r.cuenta.Hide()
	}
	r.aro.Pintar(v)
	r.aro.Ver(b.Enfocado())
	for _, o := range r.objetos {
		o.Refresh()
	}
	if t := b.Size(); t.Width > 0 {
		r.Layout(t)
	}
}

// botonesFiltro monta los conmutadores de la franja. Pulsar el activo vuelve a
// «todas»; cuál está activo se lee al pulsar, no al montar.
func (b *Bandeja) botonesFiltro() []*botonFiltro {
	out := make([]*botonFiltro, 0, len(filtrosDeLaFranja))
	for _, f := range filtrosDeLaFranja {
		out = append(out, nuevoBotonFiltro(b.T.T(rotuloFiltro[f], nil), func() {
			if b.AlFiltrar == nil {
				return
			}
			if b.Filtro == f {
				b.AlFiltrar(FiltroTodas)
				return
			}
			b.AlFiltrar(f)
		}))
	}
	return out
}

// pintarFiltros marca el filtro activo con `selected` (sin borde) y actualiza sus recuentos.
func (r *bandejaRenderer) pintarFiltros() {
	var conteos ConteosFiltro
	switch {
	case r.b.ConteosFiltro != nil:
		conteos = *r.b.ConteosFiltro
	case r.b.Filtro == FiltroTodas && r.b.Estado == Listo:
		conteos = ContarFiltros(r.b.Conversaciones)
	}
	for i, f := range filtrosDeLaFranja {
		r.filtros[i].Activo = r.b.Filtro == f
		r.filtros[i].Cuenta = conteos.de(f)
		if f == FiltroImportantes {
			verlo(r.filtros[i], r.b.ConImportantes)
		}
	}
}

// ponerFiltros coloca la franja desplazable desde la altura dada y devuelve dónde acaba.
func (r *bandejaRenderer) ponerFiltros(y, ancho float32) float32 {
	alto := altoFranjaFiltros()
	altoTira := alto - 2*rellenoFiltros - tema.Borde
	if r.tiraFiltros != nil {
		r.tiraFiltros.Lado = altoTira
		r.tiraFiltros.Move(fyne.NewPos(MargenBusqueda, y+rellenoFiltros))
		r.tiraFiltros.Resize(fyne.NewSize(max(ancho-2*MargenBusqueda, 0), altoTira))
	} else {
		x := MargenBusqueda
		for _, f := range r.filtros {
			m := f.MinSize()
			f.Move(fyne.NewPos(x, y+rellenoFiltros))
			f.Resize(m)
			x += m.Width + huecoFiltros
		}
	}
	r.lineaFiltros.Move(fyne.NewPos(0, y+alto-tema.Borde))
	r.lineaFiltros.Resize(fyne.NewSize(ancho, tema.Borde))
	return y + alto
}

func altoFranjaFiltros() float32 {
	return 2*rellenoFiltros + ui.SueloTactil(altoBotonFiltro) + tema.Borde
}

// TopePaginasFiltro son las páginas que un filtro sin coincidencias pide por su cuenta
// antes de parar y ofrecer «Cargar más»: sin tope, «Destacados» en un buzón de decenas
// de miles de correos sin estrella se traería la carpeta entera, página a página.
const TopePaginasFiltro = 5

// ElegirFiltro pone un filtro rápido y vuelve a pintar la lista. Suelta la selección:
// marcar lo que ya no se ve y archivarlo después sería mover a ciegas.
//
// Solo REPINTA la lista si había una: en error, sin red, sin permiso o cargando, el
// estado de la lista es lo que hay que seguir diciendo, y pintar daría por vacía una
// carpeta que no se pudo leer (la web pone la rama de error antes que el vacío).
func (b *Buzon) ElegirFiltro(f FiltroRapido) {
	b.P.Bandeja.Filtro = f
	b.P.Bandeja.Marcadas, b.ancla = map[string]bool{}, -1
	b.cursorAtajo = 0
	b.paginasFiltro = 0
	if e := b.P.Bandeja.Estado; e != Listo && e != Vacio {
		b.P.Bandeja.Refresh()
		return
	}
	b.pintarLista()
}

// seguirFiltrando es «Cargar más» del vacío de un filtro que ya agotó su tope: otra
// tanda de páginas automáticas.
func (b *Buzon) seguirFiltrando() {
	b.paginasFiltro = 0
	b.pintarLista() // vuelve a pedir, contando desde cero
}
