// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// pieLista es el pie de una lista a la que le quedan páginas: el `sentinelRef` de
// MessageList.tsx (`flex items-center justify-center px-4 py-4`). Mientras llega la
// siguiente, la rueda de 16 y «Cargando más…» en `text-sm text-subtle`; si no, el
// fantasma `sm` «Cargar más», que la pide a mano.
//
// La bandeja ya pedía la página siguiente al acercarse al final, pero en silencio: la
// lista se acababa sin decir que había más, y mientras la página venía de camino no
// había nada que dijera que estaba llegando. Con una red lenta parecía que la carpeta
// terminaba ahí.
//
// Va en la última celda de la lista, del alto de una fila: darle el suyo propio
// peleaba por el mismo índice con la fila de reserva del «+» (`ui.ReservaEnLista`), que
// se mueve con el largo de la lista.
type pieLista struct {
	widget.BaseWidget
	cargando bool
	// fallo es que la página que se pidió no vino: lo dice y ofrece repetir.
	fallo                bool
	noVino               *ui.Rotulo
	cargarMas, repetirla string
	rueda                *ui.Rueda
	texto                *ui.Rotulo
	boton                *ui.Boton
}

var _ fyne.Widget = (*pieLista)(nil)

// nuevoPieLista monta el pie con sus textos: el corto que se ve, el que oye el lector
// de pantalla en la rueda y el del botón.
func nuevoPieLista(corto, largo, cargarMas string, alPulsar func()) *pieLista {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := &pieLista{
		rueda: ui.NuevaRueda(16, "text-subtle", v),
		texto: ui.NuevoRotulo(corto, tema.TextoSM, ui.Normal, "text-subtle"),
		boton: ui.NuevoBoton(cargarMas, alPulsar).Con(ui.Fantasma, ui.TallaSM),

		noVino:    ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text-muted"),
		cargarMas: cargarMas,
	}
	p.rueda.Rotulo = largo
	ui.DejarSubirTeclas(p.boton)
	p.ExtendBaseWidget(p)
	return p
}

// ConFallo pone lo que se dice cuando la página no viene y el rótulo de pedirla otra vez.
func (p *pieLista) ConFallo(texto, repetir string) *pieLista {
	p.noVino.Texto, p.repetirla = texto, repetir
	return p
}

// Poner dice si la página está en camino (la rueda), se puede pedir (el botón) o se pidió y
// no vino (el botón, con el porqué encima).
func (p *pieLista) Poner(cargando, fallo bool) {
	fallo = fallo && !cargando
	if p.cargando != cargando || p.fallo != fallo {
		p.cargando, p.fallo = cargando, fallo
		p.boton.Texto = p.cargarMas
		if fallo {
			p.boton.Texto = p.repetirla
		}
		p.Refresh()
	}
}

// AltoPieLista es el `py-4` y el botón `sm`, que es lo más alto de los dos estados.
func AltoPieLista() float32 {
	return 2*tema.Espacio(4) + ui.MedidaBoton("", ui.TallaSM, 1).Height
}

func (p *pieLista) CreateRenderer() fyne.WidgetRenderer {
	r := &pieListaRenderer{p: p}
	r.Refresh()
	return r
}

type pieListaRenderer struct{ p *pieLista }

func (r *pieListaRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.p.rueda, r.p.texto, r.p.noVino, r.p.boton}
}

func (r *pieListaRenderer) Destroy() { r.p.rueda.Parar() }

func (r *pieListaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.p.boton.MinSize().Width+2*tema.Espacio(4), AltoPieLista())
}

// Layout centra lo que toca en la celda: el botón, o la rueda y el texto con su `gap-2`.
func (r *pieListaRenderer) Layout(tam fyne.Size) {
	p := r.p
	mb := p.boton.MinSize()
	p.boton.Resize(mb)
	p.boton.Move(fyne.NewPos((tam.Width-mb.Width)/2, (tam.Height-mb.Height)/2))
	if p.fallo {
		// En la fila compacta caben justas: las dos se reparten lo que haya.
		m := ui.MedidaRotulo(p.noVino)
		y := max((tam.Height-m.Height-mb.Height)/2, 0)
		p.noVino.Move(fyne.NewPos(max((tam.Width-m.Width)/2, tema.Espacio(2)), y))
		p.noVino.Resize(fyne.NewSize(min(m.Width, max(tam.Width-tema.Espacio(4), 0)), m.Height))
		p.boton.Move(fyne.NewPos((tam.Width-mb.Width)/2, y+m.Height))
	}
	lr, mt := ui.MedidaRueda(16), ui.MedidaRotulo(p.texto)
	hueco := tema.Espacio(2)
	x := (tam.Width - lr.Width - hueco - mt.Width) / 2
	p.rueda.Resize(lr)
	p.rueda.Move(fyne.NewPos(x, (tam.Height-lr.Height)/2))
	p.texto.Resize(mt)
	p.texto.Move(fyne.NewPos(x+lr.Width+hueco, (tam.Height-mt.Height)/2))
}

func (r *pieListaRenderer) Refresh() {
	p := r.p
	verlo(p.rueda, p.cargando)
	verlo(p.texto, p.cargando)
	verlo(p.noVino, p.fallo)
	verlo(p.boton, !p.cargando)
	r.Layout(p.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}
