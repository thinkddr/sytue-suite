// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"image"
	"maps"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # Editar de frente
//
// Una capa de proyección se edita como si lo que se ve por ella fuera una foto suelta (`useMesa.ts`):
// mientras dura, el editor entero —herramientas, ajustes, capas y su propio deshacer— trabaja en esa
// vista, y al acabar sus pasos se quedan dentro de la capa, en un solo cambio.

// vistaDeFrente es la que se está editando.
type vistaDeFrente struct {
	// fuera es lo de la foto que la lleva, para volver a ello, y n, qué capa es.
	fuera *loEditado
	n     int
	// paso es cómo se mira ahora.
	paso api.PasoReceta
	// debajo es la foto ya pintada con lo que hay por debajo de la capa, y receta, la de eso.
	debajo *image.NRGBA
	receta model.Receta
}

// deFrente es lo que se ve por ella, y lo que mide entera.
func (v *vistaDeFrente) deFrente(paso api.PasoReceta, lado int) (img *image.NRGBA, mide image.Point, vale bool) {
	return render.DeFrente(v.debajo, v.receta, paso, v.fuera.real, lado)
}

// editarDeFrente abre la capa elegida, si es una vista. Espera a lo que se esté calculando de la foto,
// que tiene que quedarse en ella.
func (a *App) editarDeFrente() {
	t := a.ed.taller
	if len(t.sel.cola) > 0 {
		t.aparte(func() func() { return a.abrirDeFrente })
		return
	}
	a.abrirDeFrente()
}

func (a *App) abrirDeFrente() {
	e := a.ed
	if e == nil || !e.editable() || e.deFrente != nil || e.taller.gesto != nil || e.fuente == nil {
		return
	}
	capa := e.elegida()
	switch {
	case capa == nil || capa.Tipo != model.PasoProyeccion || e.iaCargando || e.retoque.haciendo:
		return
	case capa.Bloqueo:
		e.taller.avisar("editor.layerIsLocked")
		return
	}
	v := &vistaDeFrente{fuera: e.loEditado, n: e.capaElegida, paso: capa.Clonar(), receta: arbol.Hasta(model.Receta(e.receta), e.capaElegida, false).Clonar()}
	fuente, origen := e.fuente, e.origenDe(api.Receta(v.receta))
	avance := render.Avance{Otras: render.OtrasDeEditar(e.otras.buscar)}
	e.abriendo, e.aviso = true, ""
	a.pintarEditor()
	a.enSesion(func(vida context.Context) {
		v.debajo = render.NRGBA(avance.Capas(fuente, v.receta, origen))
		dentro := nuevoEditado(api.Receta{Version: model.VersionReceta, Pasos: v.paso.Pasos})
		vista, mide, vale := v.deFrente(v.paso, ladoFuente)
		if vale {
			dentro.retoque = conRetoque(vida, vista, dentro.receta)
		}
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.deVueltaA(e, func() {
			if e.abriendo = false; !vale {
				e.taller.avisar("editor.engineFailed")
				return
			}
			e.deFrente = v
			a.ponerEnLaMesa(dentro)
			e.parteDe(vista, mide)
			a.pintarEditor()
		})
	})
}

// ponerEnLaMesa pasa a editar otra cosa. Lo que se había mirado de la de antes ya no vale.
func (a *App) ponerEnLaMesa(que *loEditado) {
	e, t := a.ed, a.ed.taller
	a.soltarRecorte()
	e.soltarDetalle()
	e.loEditado = que
	e.aislando, e.comparar, e.cortina, e.equilibrada, e.enderezando = false, false, false, false, false
	e.aviso = ""
	t.poner(herramientaMover)
	t.mesa, t.malla, t.suya = nil, mallaPuesta{}, ""
	e.lienzo.OlvidarOtras()
	e.lienzo.forma = 0 // y se empieza a mirar de nuevo
	t.sel.llegadas++   // la que se edita, que es una de ellas, ya es otra
	if que.original != nil {
		e.parteDe(que.original, que.real)
	}
}

// dejarDeFrente vuelve a la foto, con la capa elegida.
func (a *App) dejarDeFrente() {
	fuera := a.ed.deFrente.fuera
	a.ed.deFrente = nil
	a.ponerEnLaMesa(fuera)
}

// vistaSucia dice si se le ha hecho algo.
func (e *estadoEditor) vistaSucia() bool {
	v := e.deFrente
	suya := capasDe(v.fuera.receta)[v.n].Paso
	return !e.receta.Igual(e.abierta) || !maps.Equal(v.paso.Params, suya.Params)
}

// terminarDeFrente deja en la capa lo que se le ha hecho. Lo de dentro y lo de fuera, entre los dos,
// también tienen que caber.
func (a *App) terminarDeFrente() {
	e := a.ed
	if e == nil || e.deFrente == nil || !e.editable() {
		return
	}
	v, pasos := e.deFrente, e.receta.Clonar().Pasos
	if !e.vistaSucia() {
		a.dejarDeFrente()
		a.pintarEditor()
		return
	}
	nueva := arbol.Cambiar(model.Receta(v.fuera.receta), []int{v.n}, func(p *api.PasoReceta) {
		if p.Params, p.Pasos = v.paso.Params, pasos; len(pasos) == 0 {
			p.Pasos = nil
		}
	})
	if nueva.Valida() != nil {
		e.taller.avisar("editor.tooManyPoints")
		return
	}
	a.dejarDeFrente()
	a.cambiarReceta(api.Receta(nueva))
}

// cancelarDeFrente lo deja como estaba, preguntando si se le había hecho algo.
func (a *App) cancelarDeFrente() {
	e, v := a.ed, a.ed.deFrente
	if v == nil {
		return
	}
	dejar := func() {
		if a.ed == e && e.deFrente == v {
			a.dejarDeFrente()
			a.pintarEditor()
		}
	}
	if !e.vistaSucia() {
		dejar()
		return
	}
	a.confirmar(a.v.Traduce("editor.leave"), a.v.Traduce("editor.leaveConfirm"), a.v.Traduce("editor.leave"), dejar)
}

// ---- Mirar a otro lado ----

// seMira dice si arrastrar la foto es mirar a otro lado. Con algo ya hecho no se puede, que se quedaría
// en el sitio de antes.
func (e *estadoEditor) seMira() bool {
	return e.deFrente != nil && e.deFrente.paso.Params["modo"] == model.ProyeccionEsfera && len(e.receta.Pasos) == 0
}

func (t *taller) empezarAMirar(g *gesto) bool {
	if !t.a.ed.seMira() {
		return false
	}
	de := t.a.ed.deFrente.paso.Clonar()
	g.mira, t.gesto = &de, g
	return true
}

// mirar gira la vista desde como estaba en `de`. Arrastrando se ve en pequeño, que cabe en un fotograma.
func (a *App) mirar(de api.PasoReceta, d punto, arrastrando bool) {
	paso, err := deformar.Aplicar(de, deformar.Orden{Que: "mirar", DX: d[0], DY: d[1]})
	if err != nil {
		a.ed.taller.avisar("editor.engineFailed")
		return
	}
	a.mirarA(paso, arrastrando)
}

func (a *App) mirarA(paso api.PasoReceta, arrastrando bool) {
	e, lado := a.ed, ladoFuente
	if arrastrando {
		lado = ladoAprisa
	}
	vista, mide, vale := e.deFrente.deFrente(paso, lado)
	if !vale {
		return
	}
	e.deFrente.paso, e.aprisa = paso, arrastrando
	e.parteDe(vista, mide)
	e.lienzo.OlvidarOtras()
	e.taller.mesa = nil
	if arrastrando {
		a.pintarLienzo()
	} else {
		a.pintarEditor()
	}
}

// mirarBien la deja como se mira, entera.
func (a *App) mirarBien() { a.mirarA(a.ed.deFrente.paso, false) }

// ---- La barra ----

// barraDeFrente dice que lo que se ve es una vista, y con qué se acaba. Va encima de la foto.
func barraDeFrente(v Vista, d Editor) fyne.CanvasObject {
	boton := func(clave string, variante ui.Variante, al func()) *ui.Boton {
		b := ui.NuevoBoton(v.Traduce(clave), al).Con(variante, ui.TallaSM)
		b.Inerte = d.apagado()
		return b
	}
	dentro := container.New(textoYBotones{},
		textoTruncable(v, v.Traduce("editor.editingFlat"), tema.TextoSM, ui.Normal, "text"),
		boton("common.cancel", ui.Fantasma, d.AlCancelarDeFrente),
		boton("editor.flatDone", ui.Primario, d.AlTerminarDeFrente))
	caja := recuadroCon(tema.Color("surface", v.Variante), tema.Color("border-subtle", v.Variante), tema.RadioMD,
		ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(1), Arr: tema.Espacio(1), Abj: tema.Espacio(1)}, dentro)
	return conSombra(tema.SombraXS, tema.RadioMD, caja)
}

// textoYBotones es un texto con sus botones detrás, a media altura (`flex items-center gap-2`): si no
// cabe, encoge el texto.
type textoYBotones struct{}

func (textoYBotones) MinSize(objs []fyne.CanvasObject) (t fyne.Size) {
	for i, o := range objs {
		m := o.MinSize()
		if i > 0 {
			t.Width += tema.Espacio(2)
		}
		t.Width, t.Height = t.Width+m.Width, max(t.Height, m.Height)
	}
	return t
}

func (textoYBotones) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	x := t.Width
	for i := len(objs) - 1; i >= 0; i-- {
		m := objs[i].MinSize()
		if i == 0 {
			m.Width = max(x, 0)
			x = 0
		} else {
			x -= m.Width
		}
		objs[i].Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		objs[i].Resize(m)
		x -= tema.Espacio(2)
	}
}
