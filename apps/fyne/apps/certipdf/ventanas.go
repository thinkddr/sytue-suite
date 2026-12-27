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

En cuatro van como en una hoja de cálculo: las de una fila se desplazan juntas a lo alto, las de una
columna a lo ancho, y el zoom es uno.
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
	// tinta es lo que tienen dibujado las páginas a las que se ajusta, si es al contenido.
	tinta map[int]CajaSVG
	// bandas son las dos reglas (guias.go).
	bandas [2]*reglaDelVisor
	// ampliar es lo que recoge el recuadro que se dibuja para ampliar (ampliarrecuadro.go).
	ampliar *tapaDeAmpliar
	// ultimoDesplazado permite omitir el cálculo vertical cuando solo se desplaza en horizontal.
	ultimoDesplazado fyne.Position
	hayDesplazado    bool
}

// division es cómo se parte la vista.
type division uint8

const (
	sinDividir division = iota
	ladoALado
	arribaYAbajo
	enCuatro
)

var clavesDeDivision = []string{
	sinDividir: "pdf.view.split.none", ladoALado: "pdf.view.split.sides", arribaYAbajo: "pdf.view.split.rows",
	enCuatro: "pdf.view.split.four",
}

// parteMinima es lo menos que ocupa una ventana.
const parteMinima = 0.15

// vistaDividida es lo que la pantalla lleva de ella. Va empotrada en [Pantalla].
type vistaDividida struct {
	*ventana
	activa   *ventana
	ventanas []*ventana

	division division
	// A lo ancho y a lo alto: lo que ocupa la primera, y la barra que lo cambia.
	partes      [2]float32
	separadores [2]*ui.Separador
	repartida   *fyne.Container
	// llevando evita cascadas recursivas de [Pantalla.llevar] al sincronizar cuatro ventanas.
	llevando bool
}

func nuevaVistaDividida() vistaDividida {
	v := &ventana{Zoom: 1, PaginaActual: 1}
	return vistaDividida{ventana: v, activa: v, ventanas: []*ventana{v}, partes: [2]float32{0.5, 0.5}}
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
	son := 2
	switch {
	case como == enCuatro:
		p.juntar()
		p.Ajuste = AjusteLibre // ajustado a una no lo está a las demás, que miden otra cosa
		son = 4
	case p.division == enCuatro:
		enfrente := p.ventanas[slices.Index(p.ventanas, p.activa)^3] // la que no va con ella en nada
		p.ventanas = slices.DeleteFunc(p.ventanas, func(v *ventana) bool { return v != p.activa && v != enfrente })
		p.soltarCamposCerrados()
	}
	for len(p.ventanas) < son {
		p.abrirVentana()
	}
	p.division = como
	p.Recomponer()
	p.enCada(func() {
		if como == enCuatro {
			p.desplazar.ScrollToOffset(fyne.NewPos(p.enMedio(), p.desplazar.Offset.Y))
		}
		p.alDesplazar()
	})
}

// aTodas deja las cuatro con el zoom de la activa, cada una por donde iba.
func (p *Pantalla) aTodas() {
	if p.division != enCuatro || !p.enLaActiva() {
		return
	}
	p.Ajuste = AjusteLibre
	for _, v := range p.ventanas {
		if v == p.activa {
			continue
		}
		v.Ajuste, v.DosPaginas = AjusteLibre, p.DosPaginas
		p.con(v, func() { p.ponerZoom(p.activa.Zoom) })
	}
	p.llevar()
}

// llevar pone la de su fila a su altura y la de su columna en su sitio a lo ancho, sin disparar
// otra ronda de [Pantalla.alDesplazar] ni repetir el barrido de páginas o lotes de dibujo.
func (p *Pantalla) llevar() {
	if p.llevando {
		return
	}
	i := slices.Index(p.ventanas, p.ventana)
	if p.division != enCuatro || len(p.ventanas) != 4 || i < 0 {
		return
	}
	p.llevando = true
	defer func() { p.llevando = false }()
	en := p.desplazar.Offset
	origenPagina := p.PaginaActual
	fila, columna := p.ventanas[i^1], p.ventanas[i^2]
	if fila.desplazar.Offset.Y != en.Y {
		a := fyne.NewPos(fila.desplazar.Offset.X, en.Y)
		fila.desplazar.ScrollToOffset(a)
		fila.ultimoDesplazado, fila.hayDesplazado = a, true
		antes := fila.PaginaActual
		fila.PaginaActual = origenPagina
		p.con(fila, func() {
			p.refrescarReglas()
			p.colocarGuias()
			if p.enLaActiva() {
				p.refrescarLupa()
				p.marcosALaVista()
			}
			if fila.PaginaActual != antes {
				p.refrescarPagina()
				p.soltarLoLejano(fila.PaginaActual)
			}
			if p.enLaActiva() {
				if marcaTexto(p.barra.Herramienta) {
					p.pedirTramos(fila.PaginaActual)
				}
				p.pedirLoPuesto()
			}
		})
	}
	if columna.desplazar.Offset.X != en.X {
		a := fyne.NewPos(en.X, columna.desplazar.Offset.Y)
		columna.desplazar.ScrollToOffset(a)
		columna.ultimoDesplazado, columna.hayDesplazado = a, true
		p.con(columna, func() {
			p.refrescarReglas()
			p.colocarGuias()
			if p.enLaActiva() {
				p.refrescarLupa()
				p.marcosALaVista()
			}
		})
	}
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
	p.soltarCamposCerrados()
}

// soltarCamposCerrados olvida los de las hojas que ya no se ven.
func (p *Pantalla) soltarCamposCerrados() {
	if p.panel == nil || p.panel.rell == nil {
		return
	}
	r := p.panel.rell
	r.enPagina = map[string][]func(){}
	for h := range p.todasLasHojas() {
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
		h.puestas, h.objetos, h.bloques, h.cadenas = nil, nil, nil, nil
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
		return p.conAmpliar(p.verVentana())
	}
	objs := make([]fyne.CanvasObject, 0, len(p.ventanas)+len(p.separadores))
	for i, v := range p.ventanas {
		p.con(v, func() { objs = append(objs, p.conAmpliar(p.conSuBorde(i, p.verVentana()))) })
	}
	for eje, hay := range [2]bool{p.division != arribaYAbajo, p.division != ladoALado} {
		s := p.separadores[eje]
		if s == nil {
			s = ui.NuevoSeparador("", func() float32 { return p.partes[eje] * p.largoAPartir(eje) }, func(en float32) { p.partirEn(eje, en) })
			s.Tumbado = eje == 1
			s.AlSoltar = p.Recomponer
			s.Restablecer = func() { p.partes[eje] = 0.5; p.Recomponer() }
			p.separadores[eje] = s
		}
		s.Nombre = p.t("pdf.view.split.bar")
		if hay {
			objs = append(objs, s)
		}
	}
	p.repartida = container.New(&repartoDeVentanas{p: p}, objs...)
	return p.repartida
}

// verVentana es el documento en una, con sus reglas y, si es la activa, la lupa.
func (p *Pantalla) verVentana() fyne.CanvasObject {
	return p.conReglasAlrededor(ui.NuevoFondoAlPie("bg-subtle"), p.conLupa(container.NewThemeOverride(p.desplazar, temaVisor{})))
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

// largoAPartir es lo que se reparten las ventanas a lo ancho o a lo alto, sin la barra.
func (p *Pantalla) largoAPartir(eje int) float32 {
	t := p.repartida.Size()
	return [2]float32{t.Width, t.Height}[eje] - ui.AnchoSeparadorPanel
}

// partirEn lleva ahí la barra. Se recoloca sin rehacer nada: llega en cada píxel.
func (p *Pantalla) partirEn(eje int, en float32) {
	largo := max(p.largoAPartir(eje), 1)
	p.partes[eje] = min(max(en/largo, parteMinima), 1-parteMinima)
	p.separadores[eje].Paso = largo / 20
	p.repartida.Layout.Layout(p.repartida.Objects, p.repartida.Size())
}

// repartoDeVentanas coloca las ventanas, por filas, y detrás las barras que haya.
type repartoDeVentanas struct{ p *Pantalla }

func (r *repartoDeVentanas) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (r *repartoDeVentanas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	p, barra := r.p, ui.AnchoSeparadorPanel
	// Dónde empieza y lo que mide cada trozo, a lo ancho y a lo alto.
	var en, mide [2][2]float32
	for eje, total := range [2]float32{t.Width, t.Height} {
		primera := (total - barra) * p.partes[eje]
		en[eje] = [2]float32{0, primera + barra}
		mide[eje] = [2]float32{max(primera, 0), max(total-barra-primera, 0)}
	}
	for i := range p.ventanas {
		x, y := i%2, i/2
		donde, tam := fyne.NewPos(en[0][x], en[1][y]), fyne.NewSize(mide[0][x], mide[1][y])
		if p.division == ladoALado {
			donde.Y, tam.Height = 0, t.Height
		}
		if p.division == arribaYAbajo {
			donde, tam = fyne.NewPos(0, en[1][i]), fyne.NewSize(t.Width, mide[1][i])
		}
		objs[i].Move(donde)
		objs[i].Resize(tam)
	}
	// Con el dedo se coge desde más lejos de lo que se ve.
	ancha := ui.SueloTactil(barra)
	for _, o := range objs[len(p.ventanas):] {
		if o == p.separadores[0] {
			o.Move(fyne.NewPos(en[0][1]-(ancha+barra)/2, 0))
			o.Resize(fyne.NewSize(ancha, t.Height))
			continue
		}
		o.Move(fyne.NewPos(0, en[1][1]-(ancha+barra)/2))
		o.Resize(fyne.NewSize(t.Width, ancha))
	}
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
