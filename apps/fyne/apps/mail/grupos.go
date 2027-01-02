// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Separadores cronológicos pegajosos (`sytue-mail-date-group` de MessageList.tsx)
//
// La lista agrupa conversaciones por tramo de fecha (Hoy, Ayer, Esta semana, Este mes,
// Anteriores) cuando hay más de una y no estamos en «Pospuestos». Cada separador es
// `px-4 pt-3 pb-1 text-[11px] font-semibold tracking-[0.06em] uppercase` sobre
// `bg-surface` sin filete, y el del tramo actual se queda pegado arriba al desplazar.

// GrupoDeFecha es `GrupoDeFecha` de utils.ts: el tramo cronológico de una conversación.
type GrupoDeFecha uint8

const (
	GrupoHoy GrupoDeFecha = iota
	GrupoAyer
	GrupoEstaSemana
	GrupoEsteMes
	GrupoAnteriores
	// GrupoFijadas no es una fecha: son las fijadas, que van delante de todos.
	GrupoFijadas
)

// rotuloGrupoFecha es `ROTULO_GRUPO_FECHA` de MessageList.tsx.
var rotuloGrupoFecha = map[GrupoDeFecha]string{
	GrupoHoy:        "list.group.today",
	GrupoAyer:       "list.group.yesterday",
	GrupoEstaSemana: "list.group.thisWeek",
	GrupoEsteMes:    "list.group.thisMonth",
	GrupoAnteriores: "list.group.older",
	GrupoFijadas:    "list.group.pinned",
}

// GrupoDeFechaDe es `grupoDeFecha` de utils.ts: clasifica una fecha en su tramo relativo
// a `ahora` en la zona horaria de `ahora`.
func GrupoDeFechaDe(fecha, ahora time.Time) GrupoDeFecha {
	if fecha.IsZero() {
		return GrupoAnteriores
	}
	loc := ahora.Location()
	if loc == nil {
		loc = time.Local
	}
	f := fecha.In(loc)
	inicioHoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, loc)
	inicioFecha := time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, loc)
	dias := int(math.Round(inicioHoy.Sub(inicioFecha).Hours() / 24))
	if dias <= 0 {
		return GrupoHoy
	}
	if dias == 1 {
		return GrupoAyer
	}
	if dias < 7 {
		return GrupoEstaSemana
	}
	if f.Year() == ahora.Year() && f.Month() == ahora.Month() {
		return GrupoEsteMes
	}
	return GrupoAnteriores
}

// Las medidas del separador cronológico: `px-4 pt-3 pb-1 text-[11px] font-semibold
// tracking-[0.06em] uppercase` sin borde.
const (
	margenGrupoX    float32 = 4 * 0.25 * tema.Rem // px-4
	rellenoGrupoArr float32 = 3 * 0.25 * tema.Rem // pt-3
	rellenoGrupoAbj float32 = 1 * 0.25 * tema.Rem // pb-1
	trackingGrupo   float32 = 0.06                // tracking-[0.06em]
)

// AltoGrupoFecha es el alto de una cabecera de grupo cronológico (38 px): `text-[11px]`
// cambia la letra y no el interlineado, así que su línea es la de la página, 22.
var AltoGrupoFecha = rellenoGrupoArr + tema.TextoBase.Linea + rellenoGrupoAbj

// MedidaCabeceraGrupo es la medida declarada de una cabecera de grupo cronológico.
func MedidaCabeceraGrupo() fyne.Size {
	return fyne.NewSize(2*margenGrupoX, AltoGrupoFecha)
}

// cabeceraGrupoFecha pinta el rótulo cronológico pegajoso sobre `surface`, sin borde.
type cabeceraGrupoFecha struct {
	widget.BaseWidget
	Texto string
	r     *cabeceraGrupoRenderer
}

var (
	_ fyne.Widget       = (*cabeceraGrupoFecha)(nil)
	_ ui.ConHijosGestos = (*cabeceraGrupoFecha)(nil)
)

func (c *cabeceraGrupoFecha) HijosGestos() []fyne.CanvasObject {
	if c.r == nil {
		return nil
	}
	return []fyne.CanvasObject{c.r.fondo}
}

func nuevaCabeceraGrupoFecha(texto string) *cabeceraGrupoFecha {
	c := &cabeceraGrupoFecha{Texto: texto}
	c.ExtendBaseWidget(c)
	return c
}

func (c *cabeceraGrupoFecha) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &cabeceraGrupoRenderer{
		c:        c,
		fondo:    canvas.NewRectangle(tema.Color("surface", v)),
		variante: v,
	}
	c.r = r
	r.Refresh()
	return r
}

type cabeceraGrupoRenderer struct {
	c        *cabeceraGrupoFecha
	fondo    *canvas.Rectangle
	etiqueta *ui.Versal
	texto    string
	variante tema.Variante
	objetos  []fyne.CanvasObject
}

func (r *cabeceraGrupoRenderer) MinSize() fyne.Size           { return MedidaCabeceraGrupo() }
func (r *cabeceraGrupoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *cabeceraGrupoRenderer) Destroy()                     {}

func (r *cabeceraGrupoRenderer) Layout(t fyne.Size) {
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	if r.etiqueta != nil {
		r.etiqueta.Recortar(max(t.Width-2*margenGrupoX, 0))
		r.etiqueta.Colocar(margenGrupoX, rellenoGrupoArr+(tema.TextoBase.Linea-tema.Texto2XS.Linea)/2)
	}
}

func (r *cabeceraGrupoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("surface", v)
	r.fondo.Refresh()
	if r.etiqueta == nil || r.texto != r.c.Texto || r.variante != v {
		r.texto = r.c.Texto
		r.variante = v
		r.etiqueta = ui.NuevoEspaciado(ui.Versalitas(r.c.Texto), tema.Texto2XS, ui.SemiNegrita, tema.Color("text-subtle", v), trackingGrupo)
		r.objetos = append([]fyne.CanvasObject{r.fondo}, r.etiqueta.Objetos()...)
	}
	r.Layout(r.c.Size())
}

// elementoLista es cada celda del `widget.List` de la bandeja: un separador de fecha,
// una conversación (con su índice en `Bandeja.Conversaciones`) o el pie de «Cargar más».
type elementoLista struct {
	esGrupo bool
	esPie   bool
	grupo   GrupoDeFecha
	indice  int
}

// grupoAncla guarda la posición vertical de cada cabecera de grupo dentro de la lista
// para mantener visible la cabecera pegajosa al desplazar.
type grupoAncla struct {
	y     float32
	grupo GrupoDeFecha
}

type modoCelda uint8

const (
	celdaFila modoCelda = iota
	celdaGrupo
	celdaPie
)

// celdaBandeja recicla fila, cabecera de grupo y pie en una sola plantilla de
// `widget.List`, exponiendo en `Objects()` únicamente la pieza activa.
type celdaBandeja struct {
	widget.BaseWidget
	fila  *FilaConversacion
	grupo *cabeceraGrupoFecha
	pie   *pieLista
	modo  modoCelda
}

var _ fyne.Widget = (*celdaBandeja)(nil)

func nuevaCeldaBandeja(f *FilaConversacion, g *cabeceraGrupoFecha, p *pieLista) *celdaBandeja {
	c := &celdaBandeja{fila: f, grupo: g, pie: p}
	c.ExtendBaseWidget(c)
	return c
}

func (c *celdaBandeja) ponerModo(m modoCelda) {
	if c.modo != m {
		c.modo = m
		c.Refresh()
	}
}

func (c *celdaBandeja) activa() fyne.CanvasObject {
	switch c.modo {
	case celdaGrupo:
		return c.grupo
	case celdaPie:
		return c.pie
	default:
		return c.fila
	}
}

func (c *celdaBandeja) HijosGestos() []fyne.CanvasObject {
	return []fyne.CanvasObject{c.activa()}
}

func (c *celdaBandeja) CreateRenderer() fyne.WidgetRenderer {
	r := &celdaBandejaRenderer{c: c}
	r.Refresh()
	return r
}

type celdaBandejaRenderer struct {
	c       *celdaBandeja
	objetos [1]fyne.CanvasObject
}

func (r *celdaBandejaRenderer) MinSize() fyne.Size { return r.c.fila.MinSize() }
func (r *celdaBandejaRenderer) Destroy()           {}

func (r *celdaBandejaRenderer) Objects() []fyne.CanvasObject {
	r.objetos[0] = r.c.activa()
	return r.objetos[:]
}

func (r *celdaBandejaRenderer) Layout(t fyne.Size) {
	o := r.c.activa()
	o.Move(fyne.NewPos(0, 0))
	o.Resize(t)
}

func (r *celdaBandejaRenderer) Refresh() {
	r.objetos[0] = r.c.activa()
	r.Layout(r.c.Size())
}

// listaBandeja extiende `widget.List` para avisar cuando se desplaza y actualizar el
// separador cronológico pegajoso, sin usar reflexión ni pisar el comportamiento interno.
type listaBandeja struct {
	widget.List
	alDesplazar func()
	scroller    *container.Scroll
}

func nuevaListaBandeja(
	largo func() int,
	crear func() fyne.CanvasObject,
	actualizar func(widget.ListItemID, fyne.CanvasObject),
	alDesplazar func(),
) *listaBandeja {
	l := &listaBandeja{alDesplazar: alDesplazar}
	l.Length = largo
	l.CreateItem = crear
	l.UpdateItem = actualizar
	l.HideSeparators = true
	l.ExtendBaseWidget(l)
	return l
}

func (l *listaBandeja) CreateRenderer() fyne.WidgetRenderer {
	r := l.List.CreateRenderer()
	for _, o := range r.Objects() {
		if sc, ok := o.(*container.Scroll); ok {
			l.scroller = sc
			antes := sc.OnScrolled
			sc.OnScrolled = func(pos fyne.Position) {
				if antes != nil {
					antes(pos)
				}
				if l.alDesplazar != nil {
					l.alDesplazar()
				}
			}
		}
	}
	return r
}

// desplazarRueda reenvía un desplazamiento de rueda o gesto vertical al `Scroll` interno
// por su ruta rápida (`Scrolled`, sin `refreshBars` ni re-medición en cada fotograma).
func (l *listaBandeja) desplazarRueda(e *fyne.ScrollEvent) {
	if e == nil || e.Scrolled.DY == 0 {
		return
	}
	if l.scroller != nil {
		l.scroller.Scrolled(e)
		return
	}
	l.ScrollToOffset(l.GetScrollOffset() - e.Scrolled.DY)
}

// arrastrarVertical cede un arrastre vertical iniciado sobre una fila al `Scroll` interno:
// en móvil usa `Scroll.Dragged` (mismo camino rápido y barra viva que una lista sin filas
// arrastrables); fuera de móvil, `Scroll.Scrolled`.
func (l *listaBandeja) arrastrarVertical(e *fyne.DragEvent) {
	if e == nil || e.Dragged.DY == 0 {
		return
	}
	if l.scroller != nil {
		if d, ok := any(l.scroller).(fyne.Draggable); ok {
			d.Dragged(e)
			return
		}
		l.scroller.Scrolled(&fyne.ScrollEvent{PointEvent: e.PointEvent, Scrolled: fyne.Delta{DY: e.Dragged.DY}})
		return
	}
	l.ScrollToOffset(l.GetScrollOffset() - e.Dragged.DY)
}

// finArrastreVertical cierra el arrastre cedido para que el móvil esconda la barra tras el
// retardo habitual.
func (l *listaBandeja) finArrastreVertical() {
	if d, ok := any(l.scroller).(fyne.Draggable); ok {
		d.DragEnd()
	}
}

func (l *listaBandeja) ScrollToOffset(offset float32) {
	l.List.ScrollToOffset(offset)
	if l.alDesplazar != nil {
		l.alDesplazar()
	}
}

func (l *listaBandeja) ScrollTo(id widget.ListItemID) {
	l.List.ScrollTo(id)
	if l.alDesplazar != nil {
		l.alDesplazar()
	}
}
