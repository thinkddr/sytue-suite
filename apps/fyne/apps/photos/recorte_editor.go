// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # El marco de la foto que se edita
//
// Recortarla, girarla, darle la vuelta o enseñar lo recortado (`useMarco.ts` y `useRecorte`): el
// núcleo, en `encuadrar`, pone el paso y lleva lo de encima a donde se veía. El marco a medio poner
// lo tiene el lienzo (lienzo_gestos.go); aquí está lo que se elige sobre él.

// comoLaFoto es, de proporción fija, la de la foto entera.
const comoLaFoto = -1

// recorteVivo es lo que se elige recortando, y se conserva de un recorte a otro. La guía y si el marco
// puede salirse de la foto los lleva el lienzo.
type recorteVivo struct {
	// elegida es la proporción fija —0, ninguna— y propia, la última que se ha escrito.
	elegida float64
	propia  [2]float64
	// medida es a cuántos píxeles se deja lo recortado; cero, los que tenga. unidad, en qué se escribe.
	medida image.Point
	unidad string
}

func nuevoRecorte() recorteVivo {
	return recorteVivo{propia: [2]float64{5, 4}, unidad: encuadrar.Unidades[0]}
}

// redondeo es el de JavaScript: la mitad, siempre hacia arriba.
func redondeo(v float64) int { return int(math.Floor(v + 0.5)) }

// enPixeles es un marco en los de una foto que mide eso.
func enPixeles(m Marco, mide image.Point) image.Rectangle {
	w, h := float64(mide.X), float64(mide.Y)
	de := image.Pt(redondeo(m.X*w), redondeo(m.Y*h))
	return image.Rectangle{Min: de, Max: de.Add(image.Pt(max(1, redondeo(m.W*w)), max(1, redondeo(m.H*h))))}
}

// mide es lo que mide la foto de verdad con lo que se le ha hecho, y ppp, a cuántos puntos por pulgada
// se imprime.
func (e *estadoEditor) mide() image.Point { return encuadrar.Medidas(model.Receta(e.receta), e.real) }

func (e *estadoEditor) ppp() float64 {
	if suyos := model.Receta(e.receta).PPP(); suyos > 0 {
		return suyos
	}
	return encuadrar.PPPDeOficio
}

// proporcion es la que tiene que tener el marco, en píxeles; 0, la que sea.
func (e *estadoEditor) proporcion() float64 {
	x := e.recorte
	switch {
	case x.medida != image.Point{}:
		return float64(x.medida.X) / float64(x.medida.Y)
	case x.elegida != comoLaFoto:
		return x.elegida
	case e.fuente == nil:
		return 0
	}
	return float64(e.fuente.Rect.Dx()) / float64(e.fuente.Rect.Dy())
}

// queda es lo que medirá la foto al aplicarlo.
func (e *estadoEditor) queda() image.Point {
	if e.recorte.medida != (image.Point{}) || e.lienzo.Marco == nil {
		return e.recorte.medida
	}
	return enPixeles(*e.lienzo.Marco, e.mide()).Size()
}

// aplicable dice si aplicarlo cambia algo, y cabe.
func (e *estadoEditor) aplicable() bool {
	m, medida := e.lienzo.Marco, e.recorte.medida
	otraMedida := medida != (image.Point{}) && medida != e.mide()
	return e.recortando && m != nil && (otraMedida || !m.entero()) && !m.nada() && encuadrar.Cabe(e.queda())
}

// ---- Cambiar el marco ----

// enmarcar pone una receta con otro marco.
func (a *App) enmarcar(r model.Receta) {
	e := a.ed
	if e == nil || !e.editable() {
		return
	}
	if r.Valida() != nil { // demasiados pasos, o un lienzo que ya no cabe
		e.taller.avisar("editor.engineFailed")
		return
	}
	a.ponerHistorial(e.enmarcar(api.Receta(r)))
}

// conMarco le hace algo al de la foto que se edita. El de una vista de ella es el de su capa.
func (a *App) conMarco(como func(r model.Receta, foto image.Point) model.Receta) {
	if e := a.ed; e != nil && e.editable() && e.deFrente == nil {
		a.enmarcar(como(model.Receta(e.receta), e.real))
	}
}

// girarMarco da un cuarto de vuelta: 90 grados, a la derecha, y −90, a la izquierda.
func (a *App) girarMarco(grados int) {
	a.conMarco(func(r model.Receta, foto image.Point) model.Receta { return encuadrar.Girar(r, foto, grados) })
}

func (a *App) espejarMarco(eje string) {
	a.conMarco(func(r model.Receta, foto image.Point) model.Receta { return encuadrar.Espejar(r, foto, eje) })
}

// cenyir deja el lienzo justo en lo que no es transparente.
func (t *taller) cenyir() {
	e := t.editor()
	if e == nil || e.fuente == nil {
		return
	}
	r, fuente, origen, mide := model.Receta(e.receta).Clonar(), e.fuente, e.origen(), e.mide()
	otras := render.OtrasDeEditar(e.otras.buscar)
	t.pidiendo(func() func() {
		a := render.Avance{Otras: otras}
		ve := encuadrar.Visible(render.NRGBA(a.Capas(fuente, r, origen)), mide)
		return func() {
			switch {
			case ve.Empty() || ve == image.Rectangle{Max: mide}:
				t.avisar("editor.trimNothing")
			case e.mide() == mide: // si mientras tanto tiene otro marco, lo visto ya no vale
				t.a.conMarco(func(r model.Receta, foto image.Point) model.Receta { return encuadrar.Ventana(r, foto, ve, nil) })
			}
		}
	})
}

// ---- El recorte ----

// alternarRecorte es la tecla «c» y el mando del recorte: entra, con el marco entero y el
// foco en él para moverlo con las flechas, o sale y lo olvida.
func (a *App) alternarRecorte() {
	e := a.ed
	if e == nil || !e.editable() || e.deFrente != nil {
		return
	}
	if e.recortando {
		a.cancelarRecorte()
		return
	}
	e.taller.poner(herramientaMover)
	e.recortando, e.cortina = true, false
	e.lienzo.EmpezarRecorte(e.proporcion())
	a.pintarEditor()
	e.lienzo.enfocarMando()
}

// aplicarRecorte deja la foto en lo que hay dentro del marco, a la medida que se haya pedido.
func (a *App) aplicarRecorte() {
	e := a.ed
	if e == nil || !e.editable() || !e.aplicable() {
		return
	}
	r, m, x := model.Receta(e.receta), *e.lienzo.Marco, e.recorte
	if !m.entero() {
		r = encuadrar.Ventana(r, e.real, enPixeles(m, e.mide()), nil)
	}
	if x.medida != (image.Point{}) {
		ppp := 0.0
		if encuadrar.DeImprimir(x.unidad) { // en centímetros hay que decir además a cuántos se imprime
			ppp = e.ppp()
		}
		r = encuadrar.Tamanyo(r, e.real, x.medida, model.RemuestreoLanczos, ppp)
	}
	a.soltarRecorte()
	a.enmarcar(r)
}

func (a *App) cancelarRecorte() {
	if e := a.ed; e != nil {
		a.soltarRecorte()
		a.pintarEditor()
	}
}

// soltarRecorte olvida el marco, si se estaba recortando, sin repintar.
func (a *App) soltarRecorte() {
	e := a.ed
	if !e.recortando {
		return
	}
	e.lienzo.Marco, e.recortando = nil, false
	if a.w != nil && a.w.Canvas().Focused() == e.lienzo.mando {
		a.w.Canvas().Unfocus() // el marco ya no está: los atajos vuelven a la ventana
	}
}

// recortando es el editor, si se está recortando y se puede.
func (t *taller) recortando() *estadoEditor {
	if e := t.editor(); e != nil && e.recortando && e.lienzo.Marco != nil {
		return e
	}
	return nil
}

// conForma cambia lo que manda en la forma del marco, y lo encaja.
func (t *taller) conForma(como func(x *recorteVivo)) {
	if e := t.recortando(); e != nil {
		como(&e.recorte)
		e.lienzo.AjustarProporcion(e.proporcion())
		t.a.pintarEditor()
	}
}

func (t *taller) elegirProporcion(p float64) {
	t.conForma(func(x *recorteVivo) { x.elegida, x.medida = p, image.Point{} })
}

// ponerMedida es a cuántos píxeles se deja lo recortado; cero, a los que tenga.
func (t *taller) ponerMedida(m image.Point) { t.conForma(func(x *recorteVivo) { x.medida = m }) }

// dejarMarco pone ese, como si lo hubiera dejado ahí la persona.
func (t *taller) dejarMarco(e *estadoEditor, m Marco) {
	m = e.lienzo.dejar(m)
	e.lienzo.Marco = &m
	t.a.pintarEditor()
}

// ponerLado escribe el ancho o el alto de lo recortado, en píxeles.
func (t *taller) ponerLado(alto bool, px float64) {
	e := t.recortando()
	if e == nil {
		return
	}
	v := max(1, redondeo(px))
	if m := e.recorte.medida; m != (image.Point{}) {
		if alto {
			m.Y = v
		} else {
			m.X = v
		}
		t.ponerMedida(m)
		return
	}
	t.dejarMarco(e, e.conLado(*e.lienzo.Marco, alto, float64(v), e.proporcion()))
}

func (e *estadoEditor) conLado(m Marco, alto bool, px, proporcion float64) Marco {
	mide := e.mide()
	if alto {
		return m.conAlto(px, proporcion, float64(mide.X), float64(mide.Y), e.lienzo.limites())
	}
	return m.conAncho(px, proporcion, float64(mide.X), float64(mide.Y), e.lienzo.limites())
}

// tumbar hace que lo ancho pase a ser lo alto.
func (t *taller) tumbar() {
	e := t.recortando()
	if e == nil {
		return
	}
	if m := e.recorte.medida; m != (image.Point{}) {
		t.ponerMedida(image.Pt(m.Y, m.X))
	} else if p := e.proporcion(); p > 0 {
		t.elegirProporcion(1 / p)
	} else {
		es := e.queda()
		m := e.conLado(*e.lienzo.Marco, false, float64(es.Y), 0)
		t.dejarMarco(e, e.conLado(m, true, float64(es.X), 0))
	}
}

// ponerGuia cambia la que ayuda a componer, y otraGuia pasa a la siguiente.
func (t *taller) ponerGuia(cual string) {
	if e := t.recortando(); e != nil {
		e.lienzo.Guia = cual
		t.a.pintarEditor()
	}
}

func (t *taller) otraGuia() {
	if e := t.recortando(); e != nil {
		i := slices.Index(encuadrar.Guias, e.lienzo.Guia)
		t.ponerGuia(encuadrar.Guias[(i+1)%len(encuadrar.Guias)])
	}
}

// dejarFuera deja que el marco se salga de la foto; al quitarlo, lo que asomaba se vuelve a meter.
func (t *taller) dejarFuera(si bool) {
	e := t.recortando()
	if e == nil {
		return
	}
	if e.lienzo.Fuera = si; !si {
		e.lienzo.dejar(e.lienzo.Marco.deLaFoto())
		e.lienzo.AjustarProporcion(e.proporcion())
	}
	t.a.pintarEditor()
}

// aLoSeleccionado pone el marco justo alrededor de lo que hay seleccionado.
func (t *taller) aLoSeleccionado() {
	e := t.recortando()
	if e == nil || e.seleccionada() == nil {
		return
	}
	foto, r, k := t.laMirada(), model.Receta(e.receta).Clonar(), e.seleccionada()
	origen, otras := e.origen(), render.OtrasDeEditar(e.otras.buscar)
	t.pidiendo(func() func() {
		z, hay := caja.PiezaDe(render.Cobertura(foto, foto, r, k, origen, otras), 1, 1)
		return func() {
			if e := t.recortando(); e != nil && hay {
				e.recorte.elegida, e.recorte.medida = 0, image.Point{}
				e.lienzo.Proporcion = 0
				t.dejarMarco(e, Marco{X: z.CX - z.W/2, Y: z.CY - z.H/2, W: z.W, H: z.H})
			}
		}
	})
}

// ---- Enderezar por una línea ----

// trazoDeNivel es lo menos que mide una línea que diga hacia dónde, en partes del lado largo.
const trazoDeNivel = 0.02

// alternarNivel pasa a trazar algo que tendría que quedar recto. Va solo: con el recorte o con una
// herramienta no cabe.
func (t *taller) alternarNivel() {
	if e := t.editor(); e != nil && e.fuente != nil {
		si := !t.nivel
		t.a.soltarRecorte()
		t.poner(herramientaMover)
		t.nivel = si
		e.comparar, e.cortina = false, false
		t.a.pintarEditor()
	}
}

// soltarNivel lo deja, y dice si se estaba en ello.
func (t *taller) soltarNivel() bool {
	estaba := t.nivel
	t.nivel = false
	return estaba
}

// nivelada endereza la foto por la línea que se ha trazado. Un toque no dice hacia dónde: se sigue
// esperando.
func (t *taller) nivelada(de, a punto) {
	e := t.a.ed
	mide := e.mide()
	dx, dy := (a[0]-de[0])*float64(mide.X), (a[1]-de[1])*float64(mide.Y)
	if math.Hypot(dx, dy) < trazoDeNivel*float64(max(mide.X, mide.Y)) {
		return
	}
	t.nivel = false
	grados := encuadrar.Enderezada(model.Receta(e.receta), dx, dy)
	t.a.cambiarReceta(conGrados(e.receta, float64(redondeo(10*grados))/10))
}
