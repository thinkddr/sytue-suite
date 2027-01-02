// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"errors"
	"image"
	"io"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/llamada/camara"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Grabar la pantalla y la cámara sin emitir (Grabadora.tsx): se elige qué, se graba, se ve,
// se recortan los extremos y se da a «Subir». Nada se abre ni se graba sin pulsar, mientras
// graba se ve siempre, y nada se sube desde aquí: lo grabado va a «Antes de subir».
//
// La cámara, el micrófono y la pantalla se sueltan al parar, al descartar, al cerrar el
// diálogo y si algo falla.

// Media hora o un giga, lo que llegue antes.
const (
	topeGrabar            = 30 * time.Minute
	topeGrabarBytes int64 = 1 << 30
	// sinImagenMax es lo que se espera al primer fotograma antes de darlo por fallido.
	sinImagenMax = 10 * time.Second
	// cortoMinimo es lo que tiene que quedar entre los dos extremos.
	cortoMinimo = time.Second
)

// Los lados de lo que se graba: 720p, tumbado o de pie según lo que se vea.
const (
	ladoLargoGrabado = 1280
	ladoCortoGrabado = 720
)

type pasoGrabar uint8

const (
	pasoAntesala pasoGrabar = iota
	pasoGrabando
	pasoProcesando
	pasoRevisar
)

// grabadora es el diálogo con lo que tiene abierto. Todo en el hilo de la interfaz, salvo
// la rutina que graba.
type grabadora struct {
	a      *App
	dlg    *ui.Dialogo
	previa *Previa
	paso   pasoGrabar
	// gen cambia al soltar: una cámara que se estaba abriendo ya no es de nadie.
	gen                   int
	cam, pant             camara.Fuente
	micro, denegado, fuga bool
	fallo                 bool

	// parar detiene la rutina que mira o que graba.
	parar chan struct{}
	// ruta es la grabación guardada (grabaciones.go), o "". hecho se cierra cuando la rutina
	// que graba ya la ha rematado.
	ruta  string
	hecho chan struct{}

	lo           grabado
	desde, hasta time.Duration
	extremos     [2]*extremo
}

// grabado es lo que sale de una grabación, listo para verlo y recortarlo.
type grabado struct {
	tope   bool
	tamano int64
	cinta  *video.Cinta
	r      *video.Reproductor
	visor  *Visor
	cerrar func()
}

func (a *App) puedeGrabar() bool { return a.Camara != nil || a.Pantalla != nil }

// abrirGrabadora abre el diálogo, que no enciende nada.
func (a *App) abrirGrabadora() {
	if a.w == nil || a.grabadora != nil || !a.puedeGrabar() {
		return
	}
	a.montarGrabadora(pasoAntesala)
}

func (a *App) montarGrabadora(paso pasoGrabar) *grabadora {
	a.soltarAntesala() // la vista previa de Emitir tendría la cámara cogida
	a.pintarSiEmitir()
	g := &grabadora{a: a, previa: NuevaPrevia(a.v), paso: paso}
	a.grabadora = g
	g.dlg = ui.NuevoDialogo(a.v.Traduce("record.title"), nil).Con(ui.DialogoLG, nil)
	g.dlg.NoDescartable, g.dlg.RotuloCerrar, g.dlg.AlCerrar = true, a.v.Traduce("ui.close"), g.salir
	g.pintar()
	g.dlg.Mostrar(a.w.Canvas())
	gen := a.gen // cerrar la ventana no pasa por `salir`
	a.pedirAparatos(func() bool { return a.grabadora == g && a.gen == gen }, func() {
		// Grabando o revisando no se ve la lista: se repintará al volver a la antesala.
		if g.paso == pasoAntesala {
			g.pintar()
		}
	})
	return g
}

// ---- Lo que se ve ----

func (g *grabadora) pintar() {
	v := g.a.v
	v.Ventana = ui.AreaUtil(g.a.w.Canvas()).Width
	ancho := ui.AnchoCuerpoTalla(ui.DialogoLG, ui.AreaUtil(g.a.w.Canvas()))
	var cuerpo fyne.CanvasObject
	var pie *fyne.Container
	switch g.paso {
	case pasoAntesala:
		cuerpo = g.antesala(v)
		empezar := ui.NuevoBoton(v.Traduce("record.start"), g.empezar).Con(ui.Primario, ui.TallaMD)
		empezar.Inerte = g.cam == nil && g.pant == nil
		pie = container.New(ui.PieAcciones{}, ui.NuevoBoton(v.Traduce("ui.cancel"), g.salir).Con(ui.Secundario, ui.TallaMD), empezar)
	case pasoGrabando:
		cuerpo = g.previa.Objeto()
		pie = container.New(ui.PieAcciones{}, ui.NuevoBoton(v.Traduce("record.stop"), g.terminar).Con(ui.Peligro, ui.TallaMD))
	case pasoProcesando:
		rueda := ui.NuevaRueda(0, "primary", v.Variante)
		rueda.Rotulo = v.Traduce("status.processing")
		cuerpo = container.New(&previaLayout16{}, rueda)
	case pasoRevisar:
		cuerpo = g.revision(v)
		pie = container.New(ui.PieAcciones{Izquierda: 1},
			ui.NuevoBoton(v.Traduce("record.again"), g.otraVez).Con(ui.Fantasma, ui.TallaMD),
			ui.NuevoBoton(v.Traduce("upload.prepare.discard"), g.salir).Con(ui.Secundario, ui.TallaMD),
			ui.NuevoBoton(v.Traduce("record.use"), g.usar).Con(ui.Primario, ui.TallaMD))
	}
	g.dlg.CambiarCuerpo(ui.AlAncho(ancho, cuerpo))
	if pie == nil {
		g.dlg.CambiarPie(nil)
	} else {
		g.dlg.CambiarPie(pie)
	}
}

func (g *grabadora) antesala(v Vista) fyne.CanvasObject {
	bloques := []ui.Bloque{{Obj: g.previa.Objeto(), Margen: tema.Espacio(3)}}
	if g.denegado {
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("studio.app.denied"), tema.TextoXS, ui.Normal, "danger-text"), Margen: tema.Espacio(3)})
	}
	icono := iconos.MicrofonoApagado
	if g.micro {
		icono = iconos.Microfono
	}
	var fuentes []fyne.CanvasObject
	if g.a.Camara != nil {
		fuentes = append(fuentes, botonFuente(v, "studio.browser.camera", iconos.Camara, g.cam != nil, func() { g.alternar(false) }))
	}
	if g.a.cambioDeCamara() != nil {
		girar := botonFuente(v, "studio.app.flipCamera", iconos.Rotar, false, func() { g.a.siguienteCamara(); g.reabrirCamara() })
		girar.Inerte = g.cam == nil
		fuentes = append(fuentes, girar)
	}
	if g.a.Audio != nil {
		fuentes = append(fuentes, botonFuente(v, "studio.browser.mic", icono, g.micro, func() { g.ponerMicro(!g.micro) }))
	}
	if g.a.Pantalla != nil {
		fuentes = append(fuentes, botonFuente(v, "studio.browser.screen", iconos.Pantalla, g.pant != nil, func() { g.alternar(true) }))
	}
	bloques = append(bloques, ui.Bloque{Obj: container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: len(fuentes)}, fuentes...), Margen: tema.Espacio(3)})
	if d := g.a.aparatos(g.reabrirCamara, func() { g.ponerMicro(g.micro) }); d != nil {
		bloques = append(bloques, ui.Bloque{Obj: panelAparatos(v, *d), Margen: tema.Espacio(3)})
	}
	bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("record.hint", i18n.Vars{"count": int(topeGrabar.Minutes())}), tema.TextoXS, ui.Normal, "text-muted"), Margen: tema.Espacio(3)})
	if g.fallo {
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("record.error"), tema.TextoSM, ui.Normal, "danger-text")})
	}
	return ui.PilaBloques(bloques...)
}

func (g *grabadora) revision(v Vista) fyne.CanvasObject {
	bloques := []ui.Bloque{{Obj: g.lo.visor.Objeto(), Margen: tema.Espacio(4)}}
	if g.lo.tope {
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("record.limitReached"), tema.TextoSM, ui.Normal, "text-muted"), Margen: tema.Espacio(4)})
	}
	if g.lo.cinta.Duracion > cortoMinimo {
		var fila fyne.CanvasObject = container.New(&mitades{}, g.extremos[0].raiz, g.extremos[1].raiz)
		if v.Ventana < ui.CorteSM {
			fila = ui.PilaBloques(ui.Bloque{Obj: g.extremos[0].raiz, Margen: tema.Espacio(3)}, ui.Bloque{Obj: g.extremos[1].raiz})
		}
		bloques = append(bloques, ui.Bloque{Obj: fila, Margen: tema.Espacio(4)})
	}
	if g.fallo {
		bloques = append(bloques, ui.Bloque{Obj: Parrafo(v, v.Traduce("errors.title"), tema.TextoSM, ui.Normal, "danger-text"), Margen: tema.Espacio(3)})
	}
	pista := Tamano(v, g.lo.tamano) + " · " + v.Traduce("record.hint", i18n.Vars{"count": int(topeGrabar.Minutes())})
	return ui.PilaBloques(append(bloques, ui.Bloque{Obj: Parrafo(v, pista, tema.TextoXS, ui.Normal, "text-muted")})...)
}

// extremo es uno de los dos deslizadores del recorte, con su rótulo «Empieza en · 0:05».
// Vive en la grabadora: rehacerlo a cada paso le quitaría el arrastre de las manos.
type extremo struct {
	rotulo string
	texto  *ui.Parrafo
	barra  *ui.Deslizador
	raiz   *fyne.Container
}

func nuevoExtremo(v Vista, rotulo string, total, valor time.Duration, alMover func(time.Duration)) *extremo {
	e := &extremo{rotulo: rotulo, texto: Parrafo(v, "", tema.TextoSM, ui.SemiNegrita, "text")}
	e.barra = ui.NuevoDeslizador(0, float64(total.Milliseconds()), float64(valor.Milliseconds()), func(ms float64) {
		alMover(time.Duration(ms) * time.Millisecond)
	}).Con(rotulo)
	e.barra.Paso = 100
	e.raiz = ui.PilaBloques(ui.Bloque{Obj: e.texto, Margen: tema.Espacio(1.5)}, ui.Bloque{Obj: e.barra})
	return e
}

// poner deja el deslizador en `valor` y dice `cae`, que es donde corta de verdad.
func (e *extremo) poner(valor, cae time.Duration) {
	e.barra.Valor, e.barra.TextoValor = float64(valor.Milliseconds()), Duracion(cae)
	e.barra.Refresh()
	e.texto.Texto = e.rotulo + " · " + Duracion(cae)
	e.texto.Refresh()
}

// previaLayout16 centra la rueda en el mismo 16:9 de la vista previa, para que el diálogo
// no pegue un salto.
type previaLayout16 struct{ previaLayout }

func (previaLayout16) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[0].MinSize()
	objs[0].Resize(m)
	objs[0].Move(fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2))
}

// ---- Las fuentes ----

//nolint:gocritic // ptrToRefParam: se devuelve el campo, para ponerlo y quitarlo.
func (g *grabadora) fuente(pantalla bool) *camara.Fuente {
	if pantalla {
		return &g.pant
	}
	return &g.cam
}

func (g *grabadora) alternar(pantalla bool) {
	if f := g.fuente(pantalla); *f != nil {
		(*f).Cerrar()
		*f = nil
		g.mirar()
		g.pintar()
		return
	}
	a, gen := g.a, g.gen
	abrir := a.Camara
	if pantalla {
		abrir = a.Pantalla
	}
	a.lanzar(func() {
		f, err := abrir()
		a.enLaInterfaz(func() {
			if gen != g.gen || *g.fuente(pantalla) != nil {
				if f != nil {
					f.Cerrar() // se cerró mientras se abría, o se pulsó dos veces
				}
				return
			}
			if err != nil {
				g.denegado = !pantalla // cancelar el selector de pantalla no es un error
			} else {
				g.denegado, g.fallo = false, false
				*g.fuente(pantalla) = f
			}
			g.mirar()
			g.pintar()
		})
	})
}

func (g *grabadora) reabrirCamara() {
	if g.cam == nil {
		g.pintar()
		return
	}
	g.cam.Cerrar()
	g.cam = nil
	g.alternar(false)
}

func (g *grabadora) ponerMicro(si bool) {
	g.micro = si
	if si {
		g.a.pedirMicro()
		g.a.medir(func() {
			if g.a.grabadora == g && g.paso == pasoAntesala {
				g.micro, g.denegado = false, true
				g.pintar()
			}
		})
	} else {
		g.a.dejarDeMedir()
	}
	g.pintar()
}

func (g *grabadora) dejarDeMirar() {
	if g.parar != nil {
		close(g.parar)
		g.parar = nil
	}
}

// mirar enseña lo elegido, sin grabarlo: la pantalla, o la cámara en espejo.
func (g *grabadora) mirar() {
	g.dejarDeMirar()
	f, espejo := g.pant, false
	if f == nil {
		f, espejo = g.cam, g.a.camaraDelantera()
	}
	if f == nil {
		g.previa.Imagen(nil, false)
		return
	}
	g.parar = mirarFuente(g.a, g.previa, f, espejo)
}

// soltar apaga la cámara, la pantalla y el micrófono, y para la rutina que hubiera.
func (g *grabadora) soltar() {
	g.gen++
	g.dejarDeMirar()
	g.a.dejarDeMedir()
	for _, f := range []*camara.Fuente{&g.cam, &g.pant} {
		if *f != nil {
			(*f).Cerrar()
			*f = nil
		}
	}
	g.micro = false
	g.previa.Imagen(nil, false)
}

// ---- Grabar ----

func (g *grabadora) empezar() {
	if g.paso != pasoAntesala || (g.cam == nil && g.pant == nil) {
		return
	}
	a := g.a
	// El nombre es ya el del vídeo: el título sale de él.
	cuando := strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(i18n.FormatDateTime(a.v.T.Locale(), time.Now()))
	gs, err := a.guardarGrabaciones()
	var f *cintaGuardada
	if err == nil {
		f, err = gs.crear(a.v.Traduce("record.fileName", i18n.Vars{"date": cuando})+".webm", false)
	}
	if err != nil {
		g.fallo = true
		g.pintar()
		return
	}
	ruta, hecho := f.ruta(), make(chan struct{})
	g.ruta, g.hecho = ruta, hecho
	g.dejarDeMirar()
	a.dejarDeMedir()
	c := &cintaEnMarcha{fichero: f, cam: g.cam, pant: g.pant, parar: make(chan struct{})}
	if g.micro {
		c.voz = a.audioElegido()
	}
	espejo := g.pant == nil && a.camaraDelantera() // se ve como en la antesala; se graba del derecho
	c.alAvanzar = func(img image.Image, van time.Duration) {
		a.enLaInterfaz(func() {
			if a.grabadora == g && g.parar == c.parar {
				g.previa.Imagen(img, espejo)
				g.marcar(van)
			}
		})
	}
	g.parar, g.paso, g.fallo, g.denegado = c.parar, pasoGrabando, false, false
	g.marcar(0)
	g.pintar()
	a.actualizarEncendido()
	audio, vista := a.Audio, a.v
	go func() {
		tope, err := c.grabar()
		// Un disco lleno a media grabación no se lleva lo de antes: se enseña lo que haya.
		_ = f.Close()
		close(hecho)
		lo, errAbrir := gs.abrirGrabado(ruta, audio, vista)
		if errAbrir != nil {
			err = errors.Join(err, errAbrir)
		} else {
			lo.tope, err = tope || err != nil, nil
		}
		a.enLaInterfaz(func() { g.acabada(c, lo, err) })
	}()
}

func (g *grabadora) marcar(van time.Duration) {
	g.previa.Marca("● " + g.a.v.Traduce("record.recording") + " " + Duracion(van.Truncate(time.Second)) + " / " + Duracion(topeGrabar))
}

// terminar para de grabar: los aparatos se sueltan aquí, sin esperar a rematar el fichero.
func (g *grabadora) terminar() {
	if g.paso != pasoGrabando {
		return
	}
	g.paso = pasoProcesando
	g.soltar()
	g.previa.EnDirecto(false)
	g.pintar()
	g.a.actualizarEncendido()
}

// acabada recibe la grabación: por el botón, por el tope o por un fallo.
func (g *grabadora) acabada(c *cintaEnMarcha, lo grabado, err error) {
	if g.fuga {
		if err == nil {
			lo.cerrar()
		}
		return
	}
	if g.parar == c.parar { // se paró sola
		g.terminar()
	}
	if err != nil {
		if errors.Is(err, video.ErrSinFotogramas) {
			g.tirar()
		}
		g.ruta = "" // si algo hay, se queda guardado y se vuelve a ofrecer
		g.paso, g.fallo = pasoAntesala, true
		g.pintar()
		return
	}
	g.lo, g.desde, g.hasta = lo, 0, lo.cinta.Duracion
	v := g.a.v
	g.extremos = [2]*extremo{
		nuevoExtremo(v, v.Traduce("record.trimStart"), g.hasta, 0, func(t time.Duration) { g.mover(0, t) }),
		nuevoExtremo(v, v.Traduce("record.trimEnd"), g.hasta, g.hasta, func(t time.Duration) { g.mover(1, t) }),
	}
	g.extremos[0].poner(0, lo.cinta.PrincipioDe(0))
	g.extremos[1].poner(g.hasta, g.hasta)
	r, x := lo.r, lo.visor
	r.AlFotograma = func(img image.Image, _ time.Duration) {
		g.a.enLaInterfaz(func() { x.Imagen(img); x.Avanzar() })
	}
	r.AlCambiar = func() {
		g.a.enLaInterfaz(func() {
			if g.lo.r == r {
				x.Rehacer()
			}
		})
	}
	x.Mando = r
	x.AlSilencio = func() { r.Silenciar(!r.Silenciado()); x.Rehacer() }
	x.Rehacer()
	r.Arrancar()
	g.paso = pasoRevisar
	g.pintar()
}

// mover lleva un extremo a `t`, dejando al menos un segundo entre los dos: un corte vacío
// no se puede subir. El visor salta ahí.
func (g *grabadora) mover(cual int, t time.Duration) {
	if cual == 0 {
		t = max(0, min(t, g.hasta-cortoMinimo))
		g.desde = t
		// El sitio de verdad del corte, no el pedido.
		g.extremos[0].poner(t, g.lo.cinta.PrincipioDe(t))
	} else {
		t = min(max(t, g.desde+cortoMinimo), g.lo.cinta.Duracion)
		g.hasta = t
		g.extremos[1].poner(t, t)
	}
	g.lo.r.Buscar(t)
}

// usar entrega lo que queda a «Antes de subir», que es quien lo sube.
func (g *grabadora) usar() {
	if g.paso != pasoRevisar {
		return
	}
	a, lo := g.a, g.lo
	entregar := func(ruta string) {
		g.ruta = "" // ya es de «Antes de subir»
		g.cerrar()
		if a.ruta != RutaSubir {
			a.Ir(RutaSubir)
		}
		a.anadir([]string{ruta})
	}
	// Una que se quedó a medias no dice lo que dura: se reescribe entera, como un recorte.
	if g.desde == 0 && g.hasta >= lo.cinta.Duracion && lo.r.Duracion() > 0 {
		entregar(g.ruta)
		return
	}
	g.paso, g.fallo = pasoProcesando, false
	if !lo.r.Pausado() {
		lo.r.Pausar()
	}
	g.pintar()
	desde, hasta, entera := g.desde, g.hasta, g.ruta
	a.lanzar(func() {
		ruta, err := a.Grabaciones.recortar(filepath.Base(entera), lo.cinta, desde, hasta)
		a.enLaInterfaz(func() {
			if err == nil && !g.fuga {
				err = a.Grabaciones.completa(ruta)
			}
			switch {
			case g.fuga:
				if err == nil {
					a.soltarCopia(ruta)
				}
			case err != nil:
				g.paso, g.fallo = pasoRevisar, true
				g.pintar()
			default:
				g.lo.cerrar()
				g.lo = grabado{}
				a.soltarCopia(entera)
				entregar(ruta)
			}
		})
	})
}

// seguro pregunta antes de perder lo grabado; en la antesala no hay nada que perder.
func (g *grabadora) seguro(al func()) {
	v := g.a.v
	if g.paso == pasoAntesala {
		al()
		return
	}
	g.a.preguntar(v.Traduce("record.discardTitle"), v.Traduce("record.discardBody"), v.Traduce("upload.prepare.discard"), true, al)
}

func (g *grabadora) salir() { g.seguro(g.cerrar) }

func (g *grabadora) otraVez() {
	g.seguro(func() {
		if g.paso != pasoRevisar {
			return
		}
		g.tirar()
		g.paso, g.fallo = pasoAntesala, false
		g.pintar()
	})
}

// tirar suelta y borra lo grabado.
func (g *grabadora) tirar() {
	if g.lo.cerrar != nil {
		g.lo.cerrar()
		g.lo = grabado{}
	}
	if g.ruta != "" {
		g.a.soltarCopia(g.ruta)
		g.ruta = ""
	}
}

// dejar es cerrar con la app: lo grabado se queda guardado (grabaciones.go).
func (g *grabadora) dejar() {
	g.soltar()
	if g.hecho != nil {
		select {
		case <-g.hecho:
		case <-time.After(remateMax):
		}
	}
	g.ruta = ""
	g.cerrar()
}

// cerrar lo suelta todo, borra lo grabado y quita el diálogo.
func (g *grabadora) cerrar() {
	if g.fuga {
		return
	}
	g.fuga = true
	g.soltar()
	g.tirar()
	g.a.grabadora = nil
	g.dlg.Cerrar()
	g.a.actualizarEncendido()
}

// ---- La rutina que graba ----

// cintaEnMarcha graba lo elegido en un fichero. Corre entera en su rutina.
type cintaEnMarcha struct {
	fichero   io.WriteSeeker
	cam, pant camara.Fuente
	voz       llamada.Dispositivo // nil, sin sonido
	parar     chan struct{}
	alAvanzar func(img image.Image, van time.Duration)

	grab              *video.Grabacion // nil hasta el primer fotograma, que da el tamaño
	lienzo            image.Point
	inicio            time.Time
	imgFondo, imgCara *image.YCbCr
}

// trozoDeVoz es lo que da el micrófono, con cuándo empezó.
type trozoDeVoz struct {
	pcm []int16
	en  time.Time
}

// grabar no vuelve hasta que se cierra `parar`, se llega al tope o algo falla. El micrófono
// lo abre y lo suelta ella.
func (c *cintaEnMarcha) grabar() (tope bool, err error) {
	voz := make(chan trozoDeVoz, 64)
	if c.voz != nil {
		cerrar, err := c.escuchar(voz)
		if err != nil {
			return false, err
		}
		defer cerrar()
	}
	defer func() {
		if c.grab != nil {
			err = errors.Join(err, c.grab.Cerrar())
		}
	}()
	c.inicio = time.Now()
	latido := time.NewTicker(time.Second / video.FotogramasGrabados)
	defer latido.Stop()
	for !tope && err == nil {
		select {
		case <-c.parar:
			return false, nil
		case x := <-voz:
			if en := x.en.Sub(c.inicio); c.grab != nil && en >= 0 {
				err = c.grab.Sonido(x.pcm, en)
			}
		case <-latido.C:
			tope, err = c.fotograma()
		}
	}
	return tope, err
}

func (c *cintaEnMarcha) escuchar(voz chan<- trozoDeVoz) (cerrar func(), err error) {
	return c.voz.Abrir(func(pcm []int16) {
		dura := time.Duration(len(pcm)) * time.Second / llamada.Muestreo
		select {
		case voz <- trozoDeVoz{pcm: slices.Clone(pcm), en: time.Now().Add(-dura)}:
		default: // se atraganta: Grabacion.Sonido recoloca lo de después
		}
	}, callar)
}

// fotograma compone y graba lo que se ve ahora; `tope`, que ya no cabe más.
func (c *cintaEnMarcha) fotograma() (tope bool, err error) {
	fondo, cara := c.pant, c.cam
	if fondo == nil {
		fondo, cara = c.cam, nil
	}
	c.imgFondo = leerNueva(fondo, c.imgFondo)
	if cara != nil {
		c.imgCara = leerNueva(cara, c.imgCara)
	}
	if c.imgFondo == nil {
		if time.Since(c.inicio) > sinImagenMax {
			return false, video.ErrSinFotogramas
		}
		return false, nil
	}
	if c.grab == nil {
		c.lienzo = tamanoGrabado(c.imgFondo.Rect.Dx(), c.imgFondo.Rect.Dy())
		if c.grab, err = video.Grabar(c.fichero, c.lienzo.X, c.lienzo.Y, c.voz != nil); err != nil {
			return false, err
		}
		c.inicio = time.Now()
	}
	van := time.Since(c.inicio)
	img := componer(c.lienzo, c.imgFondo, c.imgCara)
	if err := c.grab.Imagen(img, van); err != nil {
		return false, err
	}
	c.alAvanzar(img, van)
	return van >= topeGrabar || c.grab.Escrito() >= topeGrabarBytes, nil
}

func leerNueva(f camara.Fuente, antes *image.YCbCr) *image.YCbCr {
	if img, nueva := f.Leer(); nueva && img != nil {
		return camara.A420(img)
	}
	return antes
}

// ---- Componer ----

// tamanoGrabado encaja lo que se ve en 720p, tumbado o de pie, sin ampliarlo y par, que es
// lo que pide el códec.
func tamanoGrabado(ancho, alto int) image.Point {
	w, h := ladoLargoGrabado, ladoCortoGrabado
	if alto > ancho {
		w, h = h, w
	}
	f := min(1, float64(w)/float64(ancho), float64(h)/float64(alto))
	return image.Pt(max(int(float64(ancho)*f)&^1, 2), max(int(float64(alto)*f)&^1, 2))
}

// sitioDeCamara es la esquina de la cámara: un quinto del ancho, con un margen de un
// cincuentavo (mezcla.ts).
func sitioDeCamara(ancho, alto, camAncho, camAlto int) image.Rectangle {
	redondo := func(x float64) int { return int(math.Floor(x + 0.5)) }
	margen, w := redondo(float64(ancho)/50), redondo(float64(ancho)/5)
	h := redondo(float64(w) * float64(camAlto) / float64(camAncho))
	x, y := ancho-w-margen, alto-h-margen
	return image.Rect(x, y, x+w, y+h)
}

// componer pone el fondo encajado sin deformarlo —la ventana compartida puede cambiar de
// tamaño— y la cámara en su esquina.
func componer(t image.Point, fondo, cara *image.YCbCr) *image.YCbCr {
	w, h := fondo.Rect.Dx(), fondo.Rect.Dy()
	if cara == nil && w == t.X && h == t.Y {
		return fondo
	}
	out := camara.I420(t.X, t.Y)
	rellenar(out.Y, 16)
	rellenar(out.Cb, 128)
	rellenar(out.Cr, 128)
	f := min(float64(t.X)/float64(w), float64(t.Y)/float64(h))
	dw, dh := int(float64(w)*f), int(float64(h)*f)
	x, y := (t.X-dw)/2, (t.Y-dh)/2
	pegar(out, fondo, image.Rect(x, y, x+dw, y+dh))
	if cara != nil {
		pegar(out, cara, sitioDeCamara(t.X, t.Y, cara.Rect.Dx(), cara.Rect.Dy()))
	}
	return out
}

func rellenar(b []byte, v byte) {
	for i := range b {
		b[i] = v
	}
}

// pegar escala `src` dentro de `en`. En coordenadas pares: el color va a la mitad.
func pegar(dst, src *image.YCbCr, en image.Rectangle) {
	en = image.Rect(en.Min.X&^1, en.Min.Y&^1, en.Max.X&^1, en.Max.Y&^1).Intersect(dst.Rect)
	if en.Empty() {
		return
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	escalarPlano(dst.Y[en.Min.Y*dst.YStride+en.Min.X:], dst.YStride, en.Dx(), en.Dy(), src.Y, src.YStride, w, h)
	c := en.Min.Y/2*dst.CStride + en.Min.X/2
	escalarPlano(dst.Cb[c:], dst.CStride, en.Dx()/2, en.Dy()/2, src.Cb, src.CStride, w/2, h/2)
	escalarPlano(dst.Cr[c:], dst.CStride, en.Dx()/2, en.Dy()/2, src.Cr, src.CStride, w/2, h/2)
}

// escalarPlano escala un plano mezclando los cuatro vecinos: con el más cercano, el texto
// de una pantalla compartida sale con dientes.
func escalarPlano(dst []byte, dstPaso, dw, dh int, src []byte, srcPaso, sw, sh int) {
	const uno = 1 << 8
	if dw <= 0 || dh <= 0 || sw <= 0 || sh <= 0 {
		return
	}
	// El centro de cada punto del destino, en 256avos de punto del origen.
	en := func(i, d, s int) (int, int, int) {
		p := min(max((2*i+1)*s*uno/(2*d)-uno/2, 0), (s-1)*uno)
		a := p / uno
		return a, min(a+1, s-1), p % uno
	}
	type col struct{ a, b, f int }
	cols := make([]col, dw)
	for x := range cols {
		cols[x].a, cols[x].b, cols[x].f = en(x, dw, sw)
	}
	for y := range dh {
		ya, yb, fy := en(y, dh, sh)
		arriba, abajo, fila := src[ya*srcPaso:], src[yb*srcPaso:], dst[y*dstPaso:y*dstPaso+dw]
		for x, c := range cols {
			p := int(arriba[c.a])*(uno-c.f) + int(arriba[c.b])*c.f
			q := int(abajo[c.a])*(uno-c.f) + int(abajo[c.b])*c.f
			fila[x] = byte((p*(uno-fy) + q*fy) >> 16) //nolint:gosec // G115: media de bytes
		}
	}
}

// botonDeGrabar abre la grabadora, o nil si aquí no hay con qué grabar.
func (a *App) botonDeGrabar() func() {
	if !a.puedeGrabar() {
		return nil
	}
	return a.abrirGrabadora
}
