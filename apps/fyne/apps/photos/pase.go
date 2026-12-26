// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math/rand/v2"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La presentación. Su orden lo calcula igual la web (`lib/pase.ts`), con los mismos casos
// (`testdata/galeria.json`).

// ordenDelPase es en qué orden van `total` fotos empezando por la que se mira, `desde`.
// Seguido, hasta la última y luego las de antes; aleatorio, barajadas sin repetir ninguna.
// `azar` da un número en [0, 1).
func ordenDelPase(total, desde int, aleatorio bool, azar func() float64) []int {
	orden := make([]int, total)
	for i := range orden {
		orden[i] = (desde + i) % total
	}
	if !aleatorio {
		return orden
	}
	// Fisher-Yates; la primera no se mueve: es la que ya se está viendo.
	for i := total - 1; i > 1; i-- {
		j := 1 + int(azar()*float64(i))
		orden[i], orden[j] = orden[j], orden[i]
	}
	return orden
}

// siguienteDelPase es la foto que sigue a `actual`; false, el pase se acaba. Sin bucle y
// seguido, acaba en la última de la lista aunque se empezara por la mitad; en bucle,
// vuelve a empezar.
func siguienteDelPase(orden []int, actual int, p AjustesPase) (int, bool) {
	i := slices.Index(orden, actual)
	if i < 0 || i == len(orden)-1 && !p.Bucle {
		return 0, false
	}
	otra := orden[(i+1)%len(orden)]
	if otra == actual || !p.Aleatorio && !p.Bucle && otra < actual {
		return 0, false
	}
	return otra, true
}

// ---- El pase, andando ----

// estadoPase es la presentación en marcha.
type estadoPase struct {
	pase bool
	// orden es el barajado, que se decide al empezar y al cambiar de modo.
	orden []int
	// turno es el reloj de la foto `turnoDe`, puesto a `turnoSeg` segundos.
	turno    *time.Timer
	turnoDe  string
	turnoSeg int
	// esperas son los turnos de más que se ha dado a una cifrada que aún se descifra.
	esperas int
	// soloFoto es el pase a pantalla completa, sin barra; antesCompleta, cómo estaba la
	// ventana, para dejarla igual.
	soloFoto, antesCompleta bool
}

const maxEsperas = 5

// puedePasar dice si hay otra foto a la que ir con esos ajustes.
func (e *estadoVisor) puedePasar(p AjustesPase) bool {
	return e.haySiguiente() || len(e.lista()) > 1 && (p.Bucle || p.Aleatorio)
}

// alternarPase enciende o apaga el pase, con los segundos y el orden elegidos.
func (a *App) alternarPase() {
	e := a.vis
	if e.pase {
		a.pararPase()
		a.pintarVisor()
		return
	}
	p := a.comoSeVe().Pase
	if !e.puedePasar(p) {
		return
	}
	e.pase = true
	e.orden = ordenDelPase(len(e.lista()), e.i, p.Aleatorio, rand.Float64)
	a.pantallaDelPase(p.Completa)
	a.pintarVisor() // que pone el reloj
}

// pantallaDelPase pone o quita la pantalla completa. Ahí sobran la barra y la ficha.
func (a *App) pantallaDelPase(completa bool) {
	e := a.vis
	if a.w == nil || completa == e.soloFoto || completa && ui.EsMovil() {
		return
	}
	if completa {
		e.antesCompleta = a.w.FullScreen()
	}
	e.soloFoto = completa
	a.w.SetFullScreen(completa || e.antesCompleta)
}

// pararPase apaga el pase y deja la ventana como estaba.
func (a *App) pararPase() {
	e := a.vis
	if e == nil || !e.pase {
		return
	}
	e.pase = false
	if e.turno != nil {
		e.turno.Stop()
	}
	e.turnoDe = ""
	a.pantallaDelPase(false)
}

// ponerTurno pone el reloj de la foto que se mira. Llegar a otra —por el pase o con las
// flechas— empieza su cuenta de cero; repintar la misma, no.
func (a *App) ponerTurno() {
	e := a.vis
	f, ok := e.foto()
	if !e.pase || !ok {
		return
	}
	segundos := a.comoSeVe().Pase.Segundos
	if e.turnoDe == f.ID && e.turnoSeg == segundos {
		return
	}
	if e.turno != nil {
		e.turno.Stop()
	}
	e.turnoDe, e.turnoSeg = f.ID, segundos
	gen := a.gen
	e.turno = time.AfterFunc(time.Duration(segundos)*time.Second, func() {
		a.hilo(gen, func() {
			if a.vis != e || e.turnoDe != f.ID {
				return
			}
			e.turnoDe = ""
			// Una cifrada cuenta desde que se ve: descifrarla puede tardar más que su turno.
			if g := a.v.TecaGrande; EsCifrada(f.ID) && e.esperas < maxEsperas && g != nil && g.Pintada(f.ID) == nil {
				e.esperas++
				a.ponerTurno()
				return
			}
			e.esperas = 0
			a.avanzarPase()
		})
	})
}

// avanzarPase lleva a la foto que toca, o para el pase si era la última.
func (a *App) avanzarPase() {
	e := a.vis
	if e == nil || !e.pase {
		return
	}
	p := a.comoSeVe().Pase
	// Seguido, la siguiente es la de la flecha, que además pide la página que falte.
	if !p.Aleatorio && e.haySiguiente() {
		a.siguiente()
	} else {
		orden := e.orden
		if !p.Aleatorio || len(orden) == 0 {
			orden = ordenDelPase(len(e.lista()), e.i, false, nil)
		}
		otra, ok := siguienteDelPase(orden, e.i, p)
		if !ok {
			a.pararPase()
			a.pintarVisor()
			return
		}
		a.irAFoto(otra)
	}
	// Si la página siguiente aún no ha llegado se sigue en la misma: otro turno.
	if a.vis == e {
		a.ponerTurno()
	}
}

// cambiarPase cambia un ajuste del pase, también con él en marcha.
func (a *App) cambiarPase(cambio func(*AjustesPase)) {
	antes := a.comoSeVe().Pase
	a.guardarComoSeVe(func(c *ComoSeVe) { cambio(&c.Pase) })
	e := a.vis
	if e == nil {
		return
	}
	if p := a.comoSeVe().Pase; e.pase {
		if p.Aleatorio != antes.Aleatorio {
			e.orden = ordenDelPase(len(e.lista()), e.i, p.Aleatorio, rand.Float64)
		}
		a.pantallaDelPase(p.Completa)
	}
	a.pintarVisor()
}

// paseDelAlbum abre el visor en la primera foto del álbum, ya pasando.
func (a *App) paseDelAlbum() {
	if len(a.visiblesDelAlbum()) < 2 {
		return
	}
	a.abrirVisor(desdeAlbum, 0)
	a.alternarPase()
}

// salirDelVisor es Escape, «atrás» y cerrar: con el pase a pantalla completa, primero
// se para el pase.
func (a *App) salirDelVisor() {
	if e := a.vis; e != nil && e.soloFoto {
		a.pararPase()
		a.pintarVisor()
		return
	}
	a.cerrarVisorYVolver()
}

// cerrarVisorYVolver cierra el visor y deja a la vista, y con el foco, la última foto que se
// ha mirado: se abre la 10, se pasa hasta la 80 y la página está en la 80.
func (a *App) cerrarVisorYVolver() {
	if a.vis == nil {
		return
	}
	f, hay := a.vis.foto()
	enLaPagina := a.vis.origen != desdeSuelta // la suelta no sale de la página
	a.cerrarVisor()
	if hay && enLaPagina {
		a.enfocarFoto(f.ID)
	}
}

// mandoAjustesPase es cómo va el pase: segundos por foto, orden, bucle y pantalla
// completa.
func mandoAjustesPase(v Vista, d Visor) *ui.BotonIcono {
	var mando *ui.BotonIcono
	mando = mandoVisor(v, iconos.Ajustes, "viewer.slideshowSettings", func() {
		elems := make([]fyne.CanvasObject, 0, len(segundosPase)+4)
		poner := func(rotulo string, puesta bool, cambio func(*AjustesPase)) {
			e := ui.NuevoElementoMenu(rotulo, iconos.Ninguno, func() { d.AlAjustesPase(cambio) })
			e.Marcada, e.TintaTic = puesta, "primary"
			elems = append(elems, e)
		}
		p := d.AjustesPase
		for _, n := range segundosPase {
			poner(v.T.T("viewer.slideshowSeconds", i18n.Vars{"count": n}), p.Segundos == n, func(p *AjustesPase) { p.Segundos = n })
		}
		elems = append(elems, ui.NuevoSeparadorMenu())
		poner(v.Traduce("viewer.slideshowShuffle"), p.Aleatorio, func(p *AjustesPase) { p.Aleatorio = !p.Aleatorio })
		poner(v.Traduce("viewer.slideshowLoop"), p.Bucle, func(p *AjustesPase) { p.Bucle = !p.Bucle })
		if !ui.EsMovil() {
			poner(v.Traduce("viewer.slideshowFullscreen"), p.Completa, func(p *AjustesPase) { p.Completa = !p.Completa })
		}
		mostrarMenu(v.Traduce("viewer.slideshowSettings"), mando, elems)
	})
	return mando
}
