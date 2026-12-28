// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// # Pantalla completa
//
// Es el reproductor entero, vídeo y mandos, por encima de todo lo demás: en el teléfono al
// tumbarlo o con su botón, y en el escritorio con el botón o la F, que además pone la
// ventana a pantalla completa. Hasta el 2026-12-28 en el escritorio solo crecía la ventana
// y el vídeo se quedaba en su sitio de la página, con el carril y los comentarios al lado.
//
// Las teclas del reproductor siguen valiendo, Escape sale, y en el escritorio los mandos
// se esconden a los `esperaMandos` de no mover el puntero mientras el vídeo suena, como en
// la web.

// capaAmpliada es el reproductor a toda la pantalla: una capa del lienzo, para quedar
// también por encima de la barra de la suite. «Atrás» y Escape la cierran (Descartar).
//
// Es un widget y no un contenedor envuelto: el recorrido de Fyne solo entra en
// `*fyne.Container` y en `fyne.Widget`, y un tipo propio con un contenedor dentro no se
// pintaba (visto en el emulador: la página sin vídeo y nada encima).
type capaAmpliada struct {
	widget.BaseWidget
	a     *App
	fondo *canvas.Rectangle
	// barra es el fondo de la barra de mandos: sus glifos y el deslizador van en los
	// tokens de la página, y sobre el negro no se veían (visto en el emulador).
	barra *canvas.Rectangle
	visor fyne.CanvasObject
	// ventana es que la puso a pantalla completa esta capa, y al salir la devuelve.
	ventana bool
	// ocultos son los mandos escondidos; vela cuenta las esperas para esconderlos, y dentro
	// es que el puntero está en el vídeo (sobre la barra no se esconden).
	ocultos, dentro bool
	vela            int
}

func nuevaCapaAmpliada(a *App) *capaAmpliada {
	c := &capaAmpliada{
		a: a, fondo: canvas.NewRectangle(color.NRGBA{A: 255}),
		barra: canvas.NewRectangle(tema.Color("bg", varianteActual())),
	}
	c.ExtendBaseWidget(c)
	return c
}

// Descartar es lo que hace «atrás»: volver a la página.
func (c *capaAmpliada) Descartar() { c.a.salirDeAmpliado(true) }

func (c *capaAmpliada) CreateRenderer() fyne.WidgetRenderer { return &capaAmpliadaRenderer{c: c} }

type capaAmpliadaRenderer struct{ c *capaAmpliada }

func (r *capaAmpliadaRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *capaAmpliadaRenderer) Destroy()           {}
func (r *capaAmpliadaRenderer) Refresh() {
	r.c.barra.FillColor = tema.Color("bg", varianteActual())
	r.c.barra.Refresh()
	r.Layout(r.c.Size())
}

func (r *capaAmpliadaRenderer) Objects() []fyne.CanvasObject {
	if r.c.visor == nil {
		return []fyne.CanvasObject{r.c.fondo}
	}
	// Los avisos de la app van aquí mientras dura: en la página quedarían debajo.
	return []fyne.CanvasObject{r.c.fondo, r.c.barra, r.c.visor, r.c.a.avisos}
}

// Layout pone el negro en toda la capa y el vídeo dentro de la zona segura: con el
// teléfono tumbado, la barra de gestos de Android tapaba los mandos.
func (r *capaAmpliadaRenderer) Layout(t fyne.Size) {
	r.c.fondo.Move(fyne.NewPos(0, 0))
	r.c.fondo.Resize(t)
	if r.c.visor == nil {
		return
	}
	r.c.a.avisos.Move(fyne.NewPos(0, 0))
	r.c.a.avisos.Resize(t)
	altoBarra := altoBarraVisor
	if r.c.a.visor != nil {
		altoBarra = r.c.a.visor.altoBarra()
	}
	if r.c.ocultos || r.c.a.enEsquina() {
		// En la esquina del sistema no se toca nada de la app (los mandos son los del
		// sistema): solo el vídeo, y la barra de mandos fuera, por debajo del borde.
		r.c.barra.Hide()
		r.c.visor.Move(fyne.NewPos(0, 0))
		r.c.visor.Resize(fyne.NewSize(t.Width, t.Height+altoBarra))
		return
	}
	r.c.barra.Show()
	pos, tam := fyne.NewPos(0, 0), t
	if c := fyne.CurrentApp().Driver().CanvasForObject(r.c); c != nil {
		if p, z := c.InteractiveArea(); z.Width > 0 && z.Height > 0 {
			pos, tam = p, fyne.NewSize(min(z.Width, t.Width-p.X), min(z.Height, t.Height-p.Y))
		}
	}
	r.c.visor.Move(pos)
	r.c.visor.Resize(tam)
	r.c.barra.Move(fyne.NewPos(0, pos.Y+tam.Height-altoBarra))
	r.c.barra.Resize(fyne.NewSize(t.Width, t.Height-(pos.Y+tam.Height-altoBarra)))
}

func (a *App) alternarAmpliado() {
	if a.movil.ampliado != nil {
		a.salirDeAmpliado(true)
		return
	}
	a.entrarAmpliado()
}

func (a *App) entrarAmpliado() {
	if a.movil.ampliado != nil || a.visor == nil || a.w == nil || a.ruta != RutaVer {
		return
	}
	capa := nuevaCapaAmpliada(a)
	a.movil.ampliado = capa
	a.visor.Ampliado, a.visor.AlMover = true, a.punteroEnVideo
	a.visor.Rehacer()
	if !a.Movil && !a.w.FullScreen() {
		capa.ventana = true
		a.w.SetFullScreen(true)
	}
	a.pintar() // saca el visor de la página: un objeto no puede estar en dos sitios
	capa.visor = a.visor.Objeto()
	a.w.Canvas().Overlays().Add(capa)
	// El lienzo del móvil no le da tamaño a una capa que no lo pide: sin esto quedaba de
	// 0×0, invisible, y la página sin su vídeo (visto en el emulador al tumbarlo).
	capa.Resize(a.w.Canvas().Size())
	// Al repintar la página, `orientacion` ya le ha dado este tamaño, y aún no tenía el visor:
	// sin esto se quedaba con el de la página.
	capa.Refresh()
	a.despertarMandos()
}

// salirDeAmpliado quita la capa. `repintar` vuelve a poner el visor en la página; al
// salir de la página no hace falta, porque se pinta otra.
func (a *App) salirDeAmpliado(repintar bool) {
	capa := a.movil.ampliado
	if capa == nil {
		return
	}
	a.movil.ampliado = nil
	capa.vela++ // lo que esperaba para esconder los mandos ya no pinta nada
	if a.w != nil {
		a.w.Canvas().Overlays().Remove(capa)
		if capa.ventana && a.w.FullScreen() {
			a.w.SetFullScreen(false)
		}
	}
	capa.visor = nil
	if a.visor != nil {
		a.visor.Ampliado, a.visor.AlMover = false, nil
		a.visor.Rehacer()
	}
	if repintar && a.ruta == RutaVer {
		a.pintar()
	}
}

// orientacion mira si el teléfono se ha girado: tumbado en la página de un vídeo, el
// reproductor a pantalla completa; de pie otra vez, vuelve a la página. Se llama al
// colocar la ventana, así que lo de cambiar de capa va después.
func (a *App) orientacion(t fyne.Size) {
	if t.Width <= 0 || t.Height <= 0 {
		return
	}
	if c := a.movil.ampliado; c != nil && c.Size() != t {
		c.Resize(t) // al girar, o al crecer la ventana, la capa sigue a la pantalla
	}
	if !a.Movil {
		return
	}
	tumbado := t.Width > t.Height
	if a.movil.medido && tumbado == a.movil.tumbado {
		return
	}
	primera := !a.movil.medido
	a.movil.medido, a.movil.tumbado = true, tumbado
	if primera || a.ruta != RutaVer || a.visor == nil {
		return
	}
	go a.enLaInterfaz(func() {
		if tumbado {
			a.entrarAmpliado()
		} else {
			a.salirDeAmpliado(true)
		}
	})
}

// tapado dice si hay algo encima del reproductor (un menú, un diálogo), que se queda las
// teclas. La propia pantalla completa no cuenta.
func (a *App) tapado() bool {
	if a.w == nil {
		return false
	}
	arriba := a.w.Canvas().Overlays().Top()
	return arriba != nil && (a.movil.ampliado == nil || arriba != fyne.CanvasObject(a.movil.ampliado))
}

// ---- Los mandos que se esconden ----

// esperaMandos es lo que tardan en esconderse (`OCULTAR_MS` de Player.tsx).
const esperaMandos = 2500 * time.Millisecond

// punteroEnVideo es el puntero moviéndose sobre el vídeo o saliendo de él.
func (a *App) punteroEnVideo(dentro bool) {
	if c := a.movil.ampliado; c != nil {
		c.dentro = dentro
		a.despertarMandos()
	}
}

// despertarMandos los enseña y vuelve a contar para esconderlos. Solo en el escritorio: en
// el teléfono no hay puntero que los devuelva.
func (a *App) despertarMandos() {
	c := a.movil.ampliado
	if c == nil || a.Movil {
		return
	}
	if c.ocultos {
		c.ocultos = false
		c.Refresh()
	}
	c.vela++
	vela, gen := c.vela, a.gen
	a.tras(esperaMandos, func() {
		a.hilo(gen, func() {
			if a.movil.ampliado == c && c.vela == vela {
				a.esconderMandos(c)
			}
		})
	})
}

// esconderMandos los esconde si nadie los necesita: en pausa, con el puntero en la barra o
// con un menú abierto siguen, y se vuelve a mirar más tarde.
func (a *App) esconderMandos(c *capaAmpliada) {
	r := a.deVer()
	if !c.dentro || a.tapado() || (r != nil && r.Pausado()) || (r == nil && a.sala == nil) {
		a.despertarMandos()
		return
	}
	c.ocultos = true
	c.Refresh()
}
