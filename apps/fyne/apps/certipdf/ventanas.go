// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"iter"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
La VISTA DIVIDIDA (`ventanas.ts` y `VistaDividida.tsx` de la web): el mismo documento en varias
ventanas, cada una con su página y su zoom. El documento, sus dibujos y lo que se le hace siguen
siendo uno; cada ventana solo lleva sus hojas y por dónde se mira.

Una es la activa, y a ella va lo que mandan la cinta, los paneles y el teclado. [Pantalla] la lleva
empotrada: `p.hojas` o `p.Zoom` son los suyos, y [Pantalla.con] pone otra mientras hace algo.
*/

// ventana es por dónde se mira el documento.
type ventana struct {
	hojas     []*Hoja
	rejilla   *fyne.Container
	desplazar *container.Scroll
	// animDesplazar es el salto de página animado en curso, si lo hay.
	animDesplazar *fyne.Animation
	// Zoom es el factor de dibujo; 1 es el tamaño natural de la página.
	Zoom float64
	// Ajuste es cómo se calcula el zoom; con [AjusteLibre] manda Zoom.
	Ajuste Ajuste
	// DosPaginas pone dos hojas por fila.
	DosPaginas bool
	// PaginaActual es la que se está mirando (1-based).
	PaginaActual int
	// ajustada es la página a la que se ajusta el zoom; cero, la primera.
	ajustada int
	// bandas son las dos reglas (guias.go).
	bandas [2]*reglaDelVisor
}

// division es cómo se parte la vista.
type division uint8

const (
	sinDividir division = iota
	ladoALado
	arribaYAbajo
)

var clavesDeDivision = []string{
	sinDividir: "pdf.view.split.none", ladoALado: "pdf.view.split.sides", arribaYAbajo: "pdf.view.split.rows",
}

// parteMinima es lo menos que ocupa una ventana.
const parteMinima = 0.15

// vistaDividida es lo que la pantalla lleva de ella. Va empotrada en [Pantalla].
type vistaDividida struct {
	*ventana
	activa   *ventana
	ventanas []*ventana

	division division
	// parte es lo que ocupa la primera, y separador, la barra que la cambia.
	parte     float32
	separador *ui.Separador
	repartida *fyne.Container
}

func nuevaVistaDividida() vistaDividida {
	v := &ventana{Zoom: 1, PaginaActual: 1}
	return vistaDividida{ventana: v, activa: v, ventanas: []*ventana{v}, parte: 0.5}
}

// con hace `f` como si la activa fuera esa. En el hilo de la interfaz.
func (d *vistaDividida) con(v *ventana, f func()) {
	antes := d.ventana
	d.ventana = v
	defer func() { d.ventana = antes }()
	f()
}

// enCada lo hace con cada una.
func (d *vistaDividida) enCada(f func()) {
	for _, v := range d.ventanas {
		d.con(v, f)
	}
}

// enSuVentana lo hace con la de esa hoja.
func (d *vistaDividida) enSuVentana(h *Hoja, f func()) {
	for _, v := range d.ventanas {
		if slices.Contains(v.hojas, h) {
			d.con(v, f)
			return
		}
	}
	f()
}

// enLaActiva es si se está con ella, y no con otra de las que se ven.
func (d *vistaDividida) enLaActiva() bool { return d.ventana == d.activa }

// todasLasHojas son las de todas las ventanas: lo que cambia cómo se ve el documento cambia en
// todas.
func (d *vistaDividida) todasLasHojas() iter.Seq[*Hoja] {
	return func(yield func(*Hoja) bool) {
		for _, v := range d.ventanas {
			for _, h := range v.hojas {
				if !yield(h) {
					return
				}
			}
		}
	}
}

// dividir parte la vista, o la deja en una.
func (p *Pantalla) dividir(como division) {
	if p.Contenido == nil || como == p.division {
		return
	}
	p.pararSalto()
	if como == sinDividir {
		p.juntar()
		p.Recomponer()
		return
	}
	p.trabajarEnLaPagina()
	if len(p.ventanas) == 1 {
		p.abrirVentana()
	}
	p.division = como
	p.Recomponer()
	p.enCada(p.alDesplazar)
}

// abrirVentana añade una que empieza donde está la activa.
func (p *Pantalla) abrirVentana() {
	de := p.activa
	v := &ventana{Zoom: de.Zoom, Ajuste: de.Ajuste, DosPaginas: de.DosPaginas, PaginaActual: de.PaginaActual, ajustada: de.PaginaActual}
	p.ventanas = append(p.ventanas, v)
	p.con(v, func() {
		p.montarHojas()
		p.ponerDibujos()
	})
	v.desplazar.Resize(de.desplazar.Size())
	v.desplazar.ScrollToOffset(de.desplazar.Offset)
}

// juntar se queda con la activa.
func (p *Pantalla) juntar() {
	p.division, p.repartida = sinDividir, nil
	if len(p.ventanas) == 1 {
		return
	}
	p.ventanas = []*ventana{p.activa}
	if p.panel == nil || p.panel.rell == nil {
		return
	}
	// Los campos de las hojas que ya no se ven.
	r := p.panel.rell
	r.enPagina = map[string][]func(){}
	for _, h := range p.hojas {
		for _, z := range h.campos {
			r.enPagina[z.x.Nombre] = append(r.enPagina[z.x.Nombre], z.alDia)
		}
	}
}

// activar pasa a esa ventana. Lo elegido en la otra se suelta, y lo que se escribía se guarda.
func (p *Pantalla) activar(v *ventana) {
	if v == p.activa {
		return
	}
	if e := p.escribe; e != nil {
		e.salir(func(bien bool) {
			if bien {
				p.activar(v)
			}
		})
		return
	}
	p.pararBajada()
	p.pararSalto()
	p.dejarDibujo()
	p.soltarLoDeOtras(Censura) // con ella no se elige nada
	for _, h := range p.hojas {
		h.PonerHerramienta(Mano, color.NRGBA{}, 0)
		h.PonerSeleccion(nil)
		h.puestas, h.objetos, h.bloques = nil, nil, nil
	}
	p.copiable = ""
	p.ventana, p.activa = v, v
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
		c.Unfocus()
	}
	if p.articulos.marcando {
		p.refrescarMarcas()
	}
	p.refrescarPagina()
	p.Recomponer()
	p.ponerPuestos()
}

// lasVentanas son las que se ven, con la barra que las separa.
func (p *Pantalla) lasVentanas() fyne.CanvasObject {
	if p.division == sinDividir {
		return p.verVentana()
	}
	if p.separador == nil {
		p.separador = ui.NuevoSeparador("", p.dondeSeParte, p.partirEn)
		p.separador.AlSoltar = p.Recomponer
		p.separador.Restablecer = func() { p.parte = 0.5; p.Recomponer() }
	}
	p.separador.Nombre, p.separador.Tumbado = p.t("pdf.view.split.bar"), p.division == arribaYAbajo
	objs := make([]fyne.CanvasObject, 0, len(p.ventanas)+1)
	for i, v := range p.ventanas {
		p.con(v, func() { objs = append(objs, p.conSuBorde(i, p.verVentana())) })
	}
	p.repartida = container.New(&repartoDeVentanas{p: p}, append(objs, p.separador)...)
	return p.repartida
}

// verVentana es el documento en una, con sus reglas y, si es la activa, la lupa.
func (p *Pantalla) verVentana() fyne.CanvasObject {
	return p.conReglasAlrededor(ui.NuevoLiso("bg-subtle"), p.conLupa(container.NewThemeOverride(p.desplazar, temaVisor{})))
}

// conSuBorde marca la activa, y a las demás les pone encima lo que las activa.
func (p *Pantalla) conSuBorde(i int, documento fyne.CanvasObject) fyne.CanvasObject {
	if p.enLaActiva() {
		borde := canvas.NewRectangle(color.Transparent)
		borde.StrokeColor, borde.StrokeWidth = tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant())), 2
		return container.NewStack(documento, borde)
	}
	v := p.ventana
	return container.NewStack(documento, nuevaTapaDeVentana(
		p.tv("pdf.view.split.pane", i18n.Vars{"n": i + 1, "total": len(p.ventanas)}), func() { p.activar(v) }))
}

// tapaDeVentana cubre una que no es la activa: pulsarla la activa, y desplazarla pasa a lo de
// debajo.
type tapaDeVentana struct{ ui.Pulsable }

func nuevaTapaDeVentana(nombre string, alPulsar func()) *tapaDeVentana {
	t := &tapaDeVentana{}
	t.Nombre, t.AlPulsar = nombre, alPulsar
	t.ExtendBaseWidget(t)
	return t
}

// CreateRenderer solo pinta el anillo, si tiene el foco.
func (t *tapaDeVentana) CreateRenderer() fyne.WidgetRenderer {
	r := &tapaDeVentanaRenderer{t: t, anillo: canvas.NewRectangle(color.Transparent)}
	r.WidgetRenderer = widget.NewSimpleRenderer(r.anillo)
	r.Refresh()
	return r
}

type tapaDeVentanaRenderer struct {
	fyne.WidgetRenderer
	t      *tapaDeVentana
	anillo *canvas.Rectangle
}

func (r *tapaDeVentanaRenderer) Refresh() {
	r.anillo.StrokeWidth = 0
	if r.t.Enfocado() {
		r.anillo.StrokeColor, r.anillo.StrokeWidth = tema.Color("focus-ring", tema.De(fyne.CurrentApp().Settings().ThemeVariant())), 2
	}
	r.anillo.Refresh()
}

// largoAPartir es lo que se reparten las ventanas, sin la barra.
func (p *Pantalla) largoAPartir() float32 {
	t := p.repartida.Size()
	if p.division == arribaYAbajo {
		return t.Height - ui.AnchoSeparadorPanel
	}
	return t.Width - ui.AnchoSeparadorPanel
}

func (p *Pantalla) dondeSeParte() float32 { return p.parte * p.largoAPartir() }

// partirEn lleva ahí la barra. Se recoloca sin rehacer nada: llega en cada píxel.
func (p *Pantalla) partirEn(en float32) {
	largo := max(p.largoAPartir(), 1)
	p.parte = min(max(en/largo, parteMinima), 1-parteMinima)
	p.separador.Paso = largo / 20
	p.repartida.Layout.Layout(p.repartida.Objects, p.repartida.Size())
}

// repartoDeVentanas coloca [una, otra, la barra].
type repartoDeVentanas struct{ p *Pantalla }

func (r *repartoDeVentanas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (r *repartoDeVentanas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	p := r.p
	tumbada := p.division == arribaYAbajo
	poner := func(o fyne.CanvasObject, en, largo float32) {
		if tumbada {
			o.Move(fyne.NewPos(0, en))
			o.Resize(fyne.NewSize(t.Width, max(largo, 0)))
			return
		}
		o.Move(fyne.NewPos(en, 0))
		o.Resize(fyne.NewSize(max(largo, 0), t.Height))
	}
	total, barra := t.Width, ui.AnchoSeparadorPanel
	if tumbada {
		total = t.Height
	}
	primera := (total - barra) * p.parte
	poner(objs[0], 0, primera)
	poner(objs[1], primera+barra, total-barra-primera)
	// Con el dedo se coge desde más lejos de lo que se ve.
	ancha := ui.SueloTactil(barra)
	poner(objs[2], primera-(ancha-barra)/2, ancha)
	for i, v := range p.ventanas {
		p.con(v, func() { p.medirVentana(objs[i].Size()) })
	}
}

// medirVentana ajusta el zoom al hueco que hay.
func (p *Pantalla) medirVentana(t fyne.Size) {
	if p.conReglas() {
		t = t.SubtractWidthHeight(gruesoDeRegla, gruesoDeRegla)
	}
	p.alMedir(t)
}
