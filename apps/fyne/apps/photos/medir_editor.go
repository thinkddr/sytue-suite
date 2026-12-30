// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
)

// Medir en la foto (`useMedir.ts`): lo que hay de un punto a otro, lo que ocupa una capa y, con Alt, lo
// que la elegida se separa de la que hay debajo del puntero. No deja nada en la receta, salvo cuánto mide
// de verdad.

const (
	medirLinea = 0
	medirArea  = 1
	// cercaDeMedir es a cuántos puntos de la pantalla se nota un toque, y lo que hay que moverse para que
	// deje de serlo.
	cercaDeMedir = 6
	// Hasta qué se dice lo que hay desde la elegida, si no es otra capa.
	hastaNada   = -2
	hastaPagina = -1
)

type midiendo struct {
	modo int
	// linea va en partes del marco; aMedias es que se ha dado el primer toque, y falta el otro.
	linea   *[2]punto
	aMedias bool
	cuales  []int
	hasta   int
	// Lo que se dice que mide de verdad la línea —en qué, o −1 si aún no se ha elegido—, y los textos en los que se dice lo que mide.
	cuanto float64
	unidad int
	dichos []*canvas.Text
}

func nuevaMedida() midiendo {
	return midiendo{hasta: hastaNada, cuanto: 1, unidad: -1}
}

func (m *midiendo) olvidar() { m.linea, m.aMedias, m.cuales, m.hasta = nil, false, nil, hastaNada }

// soltarMedida quita lo que se ha medido, y dice si había algo.
func (t *taller) soltarMedida() bool {
	m := &t.ayuda.medir
	hay := t.puesta == herramientaMedir && (m.linea != nil || len(m.cuales) > 0)
	if hay {
		m.olvidar()
	}
	return hay
}

func (t *taller) ponerModoDeMedir(modo int) {
	t.ajustar(func() {
		t.ayuda.medir.olvidar()
		t.ayuda.medir.modo = modo
	})
}

// empezarAMedir es pulsar con ella. Dice si hay algo que arrastrar.
func (t *taller) empezarAMedir(g *gesto) bool {
	m := &t.ayuda.medir
	if m.modo == medirArea {
		switch i := t.debajo(g.desde, nil); {
		case i < 0:
			m.cuales = nil
		case mayusPulsada():
			m.cuales = alternada(m.cuales, i)
		default:
			m.cuales = []int{i}
		}
		t.a.pintarEditor()
		return false
	}
	if m.aMedias && m.linea != nil {
		t.llevarMedida(g.desde)
		m.aMedias = false
		t.despegar()
		t.a.pintarEditor()
		return false
	}
	de := t.punto(g.desde, comoVa{})
	m.linea = &[2]punto{de, de}
	g.mide, t.gesto = &gestoDeMedir{}, g
	return true
}

// gestoDeMedir es el de trazar la línea; movido, que ya no es un toque.
type gestoDeMedir struct{ movido bool }

// llevarMedida es la otra punta, hasta ahí; con Mayús, recta.
func (t *taller) llevarMedida(p punto) {
	x := t.ayuda.medir.linea
	if mayusPulsada() {
		m := t.enQue()
		x[1] = m.enPartes(ayudas.Recta(m.enPx(x[0]), m.enPx(p), ayudas.Rumbos(m.q, m.enHoja())))
	} else {
		x[1] = t.punto(p, comoVa{})
	}
}

func (t *taller) seguirMidiendo(g *gesto, p punto) {
	tam := t.a.ed.lienzo.tamPx
	lejos := math.Hypot((p[0]-g.desde[0])*float64(tam.Width), (p[1]-g.desde[1])*float64(tam.Height))
	if g.mide.movido = g.mide.movido || lejos >= cercaDeMedir; g.mide.movido {
		t.llevarMedida(p)
		t.pintarMedida()
	}
}

// pasarMidiendo es mover el puntero sin pulsar: la línea a medias lo sigue y, con Alt, se dice lo que la
// capa elegida se separa de la que hay debajo.
func (t *taller) pasarMidiendo(p punto) {
	m, e := &t.ayuda.medir, t.a.ed
	if t.puesta == herramientaMedir {
		if m.aMedias && m.linea != nil {
			t.llevarMedida(p)
			t.pintarMedida()
		}
		return
	}
	hasta := hastaNada
	if n := e.capaElegida; t.puesta == herramientaMover && altPulsada() && n >= 0 {
		if _, hay := t.objetoVisto(n); hay {
			hasta = t.debajo(p, t.familia(n)) // la página, si no hay ninguna
		}
	}
	if hasta != m.hasta {
		m.hasta = hasta
		t.a.pintarEncima()
	}
}

func (t *taller) salir() {
	t.senyalarEnLasReglas(nil)
	t.sinSeparacion()
	if t.editor() != nil {
		t.pasarPorLosNudos(nil)
	}
}

// sinAlt es soltar esa tecla: se cierra el lazo de nudos que se hacía a golpes.
func (t *taller) sinAlt() {
	t.sinSeparacion()
	if t.editor() != nil && t.gesto == nil && t.cerrarLazoDeNudos() {
		t.a.pintarEditor()
	}
}

// sinSeparacion deja de decir lo que se separa.
func (t *taller) sinSeparacion() {
	if m := &t.ayuda.medir; m.hasta != hastaNada {
		m.hasta = hastaNada
		t.a.pintarEncima()
	}
}

// escucharTeclas lo hace al soltar Alt, sin esperar a que se mueva el puntero, y mientras se tiene pulsada
// la barra, arrastrar lleva la foto. Dibujando una forma, la barra la mueve y la erre la gira.
func (t *taller) escucharTeclas(c fyne.Canvas) {
	conTeclas, hay := c.(desktop.Canvas)
	if !hay {
		return
	}
	pulsada := func(k fyne.KeyName, si bool) {
		if t.a.ed == nil {
			return
		}
		switch k { //nolint:exhaustive // solo importan esas
		case fyne.KeySpace:
			t.a.ed.lienzo.andando.barra = si
		case fyne.KeyR:
			t.a.ed.lienzo.andando.erre = si
		}
	}
	conTeclas.SetOnKeyDown(func(k *fyne.KeyEvent) { pulsada(k.Name, true) })
	conTeclas.SetOnKeyUp(func(k *fyne.KeyEvent) {
		if k.Name == desktop.KeyAltLeft || k.Name == desktop.KeyAltRight {
			t.sinAlt()
		}
		pulsada(k.Name, false)
	})
}

// ---- Qué se mide ----

// objetoVisto es el de la capa de ese puesto, si no está oculta.
func (t *taller) objetoVisto(n int) (ayudas.Objeto, bool) {
	capas := capasDe(t.a.ed.receta)
	if n < 0 || n >= len(capas) || capas[n].Paso.Oculto {
		return ayudas.Objeto{}, false
	}
	return t.objeto(capas[n].Paso)
}

// debajo es la capa de más arriba que haya en ese punto, menos esas, o −1.
func (t *taller) debajo(p punto, menos []int) int {
	px, alcance := t.enQue().enPx(p), cercaDeMedir/t.escala()
	for i := range slices.Backward(capasDe(t.a.ed.receta)) {
		if o, hay := t.objetoVisto(i); hay && !slices.Contains(menos, i) && o.Contiene(px, alcance) {
			return i
		}
	}
	return -1
}

// familia es una capa con todo lo que lleva dentro y en lo que está.
func (t *taller) familia(n int) (suyas []int) {
	todos := caminos(capasDe(t.a.ed.receta))
	for i, ruta := range todos {
		if corta := min(len(ruta), len(todos[n])); slices.Equal(ruta[:corta], todos[n][:corta]) {
			suyas = append(suyas, i)
		}
	}
	return suyas
}

// lasMedidas son las capas que se miden.
func (t *taller) lasMedidas() (suyas []ayudas.Objeto) {
	for _, i := range t.ayuda.medir.cuales {
		if o, hay := t.objetoVisto(i); hay {
			suyas = append(suyas, o)
		}
	}
	return suyas
}

// separacion es lo que hay de la elegida a la otra.
func (t *taller) separacion() []ayudas.Tramo {
	hasta := t.ayuda.medir.hasta
	if hasta == hastaNada {
		return nil
	}
	suya, hay := t.objetoVisto(t.a.ed.capaElegida)
	if !hay {
		return nil
	}
	hoja := t.enQue().enHoja()
	otra := ayudas.Caja{0, 0, hoja.W, hoja.H}
	if hasta != hastaPagina {
		o, esta := t.objetoVisto(hasta)
		if !esta {
			return nil
		}
		otra = o.Caja
	}
	return ayudas.Separacion(suya.Caja, otra)
}

// dicho es algo que se ha medido.
type dicho struct{ rotulo, mide string }

// loMedido es lo que se dice en el panel.
func (t *taller) loMedido() []dicho {
	x, m, v := &t.ayuda.medir, t.enQue(), t.a.v
	l := v.T.Locale()
	if x.modo == medirArea {
		suyas := t.lasMedidas()
		if len(suyas) == 0 {
			return nil
		}
		area, borde := 0.0, 0.0
		for _, o := range suyas {
			borde += ayudas.Perimetro(o.Borde, o.Abierto)
			area += ayudas.Area(o.Borde)
		}
		return []dicho{
			{v.Traduce("editor.measureArea"), m.area(l, area)},
			{v.Traduce("editor.measurePerimeter"), m.largo(l, borde, enDiagonal)},
		}
	}
	if x.linea == nil {
		return nil
	}
	a, b := m.enPx(x.linea[0]), m.enPx(x.linea[1])
	k := ayudas.Entre(a, b)
	return []dicho{
		{v.Traduce("editor.distance"), m.largo(l, k.Largo, enDiagonal)},
		{v.Traduce("editor.angle"), decirGrados(l, k.Grados)},
		{v.Traduce("editor.width"), m.largo(l, math.Abs(b[0]-a[0]), 0)},
		{v.Traduce("editor.height"), m.largo(l, math.Abs(b[1]-a[1]), 1)},
	}
}

// pintarMedida repinta la línea y lo que mide, sin rehacer el panel a cada movimiento.
func (t *taller) pintarMedida() {
	t.a.pintarEncima()
	dichos := t.loMedido()
	if len(dichos) != len(t.ayuda.medir.dichos) {
		t.a.pintarEditor()
		return
	}
	for i, d := range dichos {
		if x := t.ayuda.medir.dichos[i]; x.Text != d.mide {
			x.Text = d.mide
			x.Refresh()
		}
	}
}
