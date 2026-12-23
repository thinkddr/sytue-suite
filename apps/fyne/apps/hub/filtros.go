// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que comparten la búsqueda, la actividad y los avisos para acotar: los campos, que no
// se pueden rehacer con la pantalla porque se llevarían lo que se está escribiendo, y las
// filas con «Copiar enlace».

// huecoFiltros es el `gap-2` de las barras de filtros.
const huecoFiltros float32 = 2 * 0.25 * tema.Rem

// nuevoCampoDeFiltro es un `<Input type="search">`: Intro busca.
func nuevoCampoDeFiltro(marca string, alEnviar func()) *ui.Entrada {
	e := ui.NuevaEntrada(marca)
	e.Icono, e.Busqueda = iconos.Buscar, true
	e.AlTeclear = func(k *fyne.KeyEvent) bool {
		if alEnviar == nil || (k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter) {
			return false
		}
		alEnviar()
		return true
	}
	return e
}

// nuevoSelectorDePeriodo es «Cuándo»: siempre, las últimas 24 horas, 7 días, etc.
func nuevoSelectorDePeriodo(t *i18n.Translator, alElegir func(Periodo)) *ui.Selector {
	opciones := make([]string, 0, len(Periodos))
	for _, p := range Periodos {
		opciones = append(opciones, t.T(p.clave(), nil))
	}
	s := ui.NuevoSelector(opciones, func(i int) { alElegir(Periodos[i]) })
	s.Rotulo = t.T("search.filterWhen", nil)
	return s
}

// ponerPeriodo enseña el que hay puesto, sin avisar a nadie.
func ponerPeriodo(s *ui.Selector, p Periodo) {
	if i := max(slices.Index(Periodos, p), 0); i != s.Elegida {
		s.Elegida = i
		s.Refresh()
	}
}

// barraDeFiltros pone los controles en línea con `flex-wrap gap-2`. El que `crece` cuenta
// con `base` de ancho y se queda lo que sobra de su línea (`flex-1 basis-…`).
type barraDeFiltros struct {
	controles []fyne.CanvasObject
	crece     fyne.CanvasObject
	base      float32
}

// anchoMinimoCampo es el `basis-48` del campo que crece.
const anchoMinimoCampo float32 = 48 * 0.25 * tema.Rem

func (b barraDeFiltros) alto(ancho float32) float32 { return b.colocar(0, 0, ancho, false) }
func (b barraDeFiltros) poner(x, y, ancho float32)  { b.colocar(x, y, ancho, true) }
func (b barraDeFiltros) objetos() []fyne.CanvasObject {
	return b.controles
}

func (b barraDeFiltros) colocar(x, y, ancho float32, mover bool) float32 {
	desde := y
	for i := 0; i < len(b.controles); {
		// Cuántos caben en esta línea.
		var suma, alto float32
		j := i
		for ; j < len(b.controles); j++ {
			m := b.medida(j, ancho)
			if j > i && suma+huecoFiltros+m.Width > ancho {
				break
			}
			if j > i {
				suma += huecoFiltros
			}
			suma, alto = suma+m.Width, max(alto, m.Height)
		}
		px := x
		for k := i; k < j; k++ {
			m := b.medida(k, ancho)
			if b.controles[k] == b.crece {
				m.Width += ancho - suma
			}
			if mover {
				b.controles[k].Move(fyne.NewPos(px, y+(alto-m.Height)/2))
				b.controles[k].Resize(m)
			}
			px += m.Width + huecoFiltros
		}
		y += alto
		if i = j; i < len(b.controles) {
			y += huecoFiltros
		}
	}
	return y - desde
}

func (b barraDeFiltros) medida(i int, ancho float32) fyne.Size {
	m := b.controles[i].MinSize()
	if b.controles[i] == b.crece {
		m.Width = b.base
	}
	m.Width = min(m.Width, ancho)
	return m
}

// listaConBorde es el `divide-y rounded-lg border`: filas separadas por filetes dentro de
// una caja.
type listaConBorde struct {
	caja    *ui.Caja
	filas   []fyne.CanvasObject
	filetes []*canvas.Rectangle
}

func nuevaListaConBorde(v tema.Variante, filas []fyne.CanvasObject) *listaConBorde {
	return &listaConBorde{
		caja:    ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioLG),
		filas:   filas,
		filetes: Divisores(v, len(filas)),
	}
}

func (l *listaConBorde) alto(float32) float32 {
	alto := 2*tema.Borde + float32(max(len(l.filas)-1, 0))*tema.Borde
	for _, f := range l.filas {
		alto += f.MinSize().Height
	}
	return alto
}

func (l *listaConBorde) poner(x, y, ancho float32) {
	ui.MoverCaja(l.caja, fyne.NewPos(x, y), fyne.NewSize(ancho, l.alto(ancho)))
	x, y, ancho = x+tema.Borde, y+tema.Borde, ancho-2*tema.Borde
	for i, f := range l.filas {
		if i > 0 {
			ColocarDivisor(l.filetes[i-1], x, y, ancho)
			y += tema.Borde
		}
		h := f.MinSize().Height
		f.Move(fyne.NewPos(x, y))
		f.Resize(fyne.NewSize(ancho, h))
		y += h
	}
}

func (l *listaConBorde) objetos() []fyne.CanvasObject {
	out := append(l.caja.Objetos(), l.filas...)
	for _, f := range l.filetes {
		out = append(out, f)
	}
	return out
}

// conCopiar es la fila de un resultado con «Copiar enlace» a su lado, fuera de ella, a
// `margen` del borde. Lo leído del repositorio privado de este equipo va sin botón: su
// dirección no abre nada fuera de él.
func conCopiar(t *i18n.Translator, fila fyne.CanvasObject, h api.HubHit, margen float32, copiar func(string)) fyne.CanvasObject {
	if copiar == nil || h.URL == "" || h.DelDispositivo {
		return fila
	}
	return conBotonAlLado(fila, margen, ui.NuevoBotonIcono(iconos.Enlace,
		t.T("recent.copyLinkOf", i18n.Vars{"title": h.Title}), func() { copiar(h.URL) }))
}

// conBotonAlLado es el `flex items-center` de una fila y su botón.
func conBotonAlLado(fila fyne.CanvasObject, margen float32, b *ui.BotonIcono) fyne.CanvasObject {
	return container.New(conAlLado{margen: margen, arriba: -1}, fila, b)
}

// sinCoincidencias es el `<EmptyState icon="search">` de un filtro que no deja nada, con
// «Quitar los filtros».
func sinCoincidencias(t *i18n.Translator, v tema.Variante, quitar func()) *ui.Vacio {
	a := ui.NuevoVacio(t.T("filter.noMatch", nil), "")
	a.Glifo = iconos.Trazo(iconos.Buscar, ui.LadoGlifoVacio, "text-subtle", v)
	a.Accion = ui.NuevoBoton(t.T("search.clearFilters", nil), quitar).Con(ui.Secundario, ui.TallaSM)
	return a
}
