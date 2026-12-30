// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"maps"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	caja "git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Dibujar formas
//
// Dibujarlas y ponerles un degradado arrastrando (`useFiguras.ts`). Las cuentas son del núcleo
// (nucleo/photos/trazado); aquí está el gesto, y con qué se empieza la siguiente: con las tintas y la línea de
// la última que se ha tocado.

// cercaDeDibujar es, en puntos de la pantalla, por menos de lo que no se ha arrastrado: es un toque.
const cercaDeDibujar = 4

// dibujando es lo de las herramientas de formas y de degradado.
type dibujando struct {
	// forma es la que se va a dibujar, y conservar, que al soltarla se queda elegida.
	forma     string
	conservar bool
	// deLinea es que el degradado es el de la línea, y no el del relleno.
	deLinea bool
	// estilo es el de la última, y suyos, los parámetros de cada una.
	estilo model.Paso
	suyos  map[string]trazado.Params
	qr     escribiendoQR
	junta  geometria // mandos_nudos.go
	// midiendo es el diálogo con lo que mide, si está abierto.
	midiendo *dialogoDeMedidas
}

func paraDibujar() dibujando {
	return dibujando{forma: model.FiguraRectangulo, conservar: true, estilo: model.Paso{Params: catalogo().Formas.Estilo}, suyos: map[string]trazado.Params{}}
}

// gestoDeFigura es el de dibujar una, o el de poner un degradado.
type gestoDeFigura struct {
	// desde es dónde empieza y puntero, por dónde va, en píxeles del marco; va es de la esquina fija a la
	// otra, en los ejes de la forma, que puede estar girada.
	desde, puntero, va trazado.Punto
	grados             float64
	// igual es que guarda la proporción; movido, que ya no es un toque, y de, la forma a la que se le pone el
	// degradado, como estaba.
	igual, movido bool
	de            *api.PasoReceta
}

// queDibuja dice si la herramienta es una de las que dibujan formas o les ponen degradados.
func queDibuja(id string) bool { return id == herramientaForma || id == herramientaDegradado }

// recordarFigura apunta con qué se empieza la siguiente.
func (t *taller) recordarFigura(p *api.PasoReceta, cual string) {
	f := &t.figuras
	f.estilo = trazado.EstiloDe(p)
	if cual != "" {
		f.suyos[cual] = trazado.SuyosDe(p)
	}
}

// suFigura es la forma elegida, si se puede tocar.
func (t *taller) suFigura() *api.PasoReceta {
	if t.a == nil || t.a.ed == nil {
		return nil
	}
	if p := t.a.ed.elegida(); p != nil && p.Tipo == model.PasoTrazado && !p.Bloqueo {
		return p
	}
	return nil
}

// enLinea es el principio de los parámetros que cambia el degradado: de una línea no hay más que su línea.
func (t *taller) enLinea() string {
	if p := t.suFigura(); p != nil && trazado.EsRecta(p) || t.figuras.deLinea {
		return "l"
	}
	return ""
}

// patron es la forma que se va a dibujar, todavía sin sitio.
func (t *taller) patron() api.PasoReceta {
	f := &t.figuras
	return trazado.Nueva(formaLlamada(f.forma).paso(), f.estilo, f.suyos[f.forma])
}

// conPatron la cambia. Si pasa a ser otra figura, es esa la que se dibuja.
func (t *taller) conPatron(como func(*api.PasoReceta)) {
	t.ajustar(func() {
		p := t.patron()
		antes, cual := p.Figura, t.figuras.forma
		como(&p)
		if otra := cualForma(&p); p.Figura != antes && otra != "" {
			cual = otra
		}
		t.recordarFigura(&p, cual)
		t.figuras.forma = cual
	})
}

// ponerForma es elegir cuál se dibuja. Los mandos son ahora los suyos, y no los de la que hubiera elegida.
func (t *taller) ponerForma(id string) {
	t.ajustar(func() {
		t.figuras.forma = id
		t.a.ed.elegir()
	})
}

// ---- El gesto ----

// dibuja dice si se está dibujando ahora, o tocando una curva: las teclas son del gesto.
func (t *taller) dibuja() bool {
	return t.gesto != nil && (t.gesto.figura != nil || t.gesto.nudos != nil || t.gesto.pluma != nil)
}

// dejarDeDibujar lo cancela: dice si se estaba haciendo.
func (t *taller) dejarDeDibujar() bool {
	if !t.dibuja() {
		return false
	}
	t.a.ed.lienzo.CancelarArrastre()
	return true
}

func (t *taller) empezarADibujar(g *gesto, p punto) {
	m := t.enQue()
	g.figura = &gestoDeFigura{desde: trazado.Punto(m.enPx(t.punto(p, comoVa{}))), puntero: trazado.Punto(m.enPx(p))}
	if suya := t.suFigura(); suya != nil && t.puesta == herramientaDegradado {
		g.figura.de, g.n = new(suya.Clonar()), t.a.ed.capaElegida
	}
	t.gesto = g
	t.a.pintarEncima()
}

// pegadoAlDibujar es por dónde va el puntero, en píxeles, con lo que lo atraiga; con tallas, también lo que
// miden las demás.
func (t *taller) pegadoAlDibujar(g *gesto, p punto, tallas bool) trazado.Punto {
	m := t.enQue()
	var como comoVa
	if tallas {
		_, como = deMarcoAMarco(m.enPartes(ayudas.Punto(g.figura.desde)))(p)
	}
	if g.n >= 0 {
		como.movidas = []int{g.n}
	}
	return trazado.Punto(m.enPx(t.punto(p, como)))
}

// seguirDibujando la pone entre donde se pulsó y ahí. Con Mayús, proporcionada; con Ctrl, desde el centro; con
// la barra se mueve, y con la erre se gira.
func (t *taller) seguirDibujando(g *gesto, p punto) {
	if t.puesta == herramientaDegradado {
		t.tenyir(g, p)
		return
	}
	f, m, teclas := g.figura, t.enQue(), &t.a.ed.lienzo.andando
	px, lineal := trazado.Punto(m.enPx(p)), t.figuras.forma == formaLinea
	switch {
	case teclas.barra:
		f.desde = trazado.Punto{f.desde[0] + px[0] - f.puntero[0], f.desde[1] + px[1] - f.puntero[1]}
	case teclas.erre && !lineal && g.n >= 0:
		f.grados = trazado.GiroDe(f.desde, px, f.va, mayusPulsada())
	default:
		f.va = trazado.HaciaDe(f.desde, t.pegadoAlDibujar(g, p, !lineal && f.grados == 0), f.grados)
		f.igual = mayusPulsada() || t.figuras.forma == model.FiguraQR
	}
	f.puntero = px
	if g.n < 0 && math.Hypot(f.va[0], f.va[1])*t.escala() < cercaDeDibujar {
		t.a.pintarEncima()
		return
	}
	w, h := float64(m.hoja.X), float64(m.hoja.Y)
	params := trazado.Arrastrada(w, h, f.desde, f.va, f.grados, f.igual, conCtrl())
	if lineal {
		params = trazado.Tendida(w, h, f.desde, trazado.Punto{f.desde[0] + f.va[0], f.desde[1] + f.va[1]}, f.igual, conCtrl())
	}
	t.dejarFigura(g, func(q *api.PasoReceta) { *q = conParams(*q, params) }, t.patron)
}

// dejarFigura cambia la capa del gesto o, si aún no la ha estrenado, la estrena.
func (t *taller) dejarFigura(g *gesto, como func(*api.PasoReceta), nueva func() api.PasoReceta) {
	e := t.a.ed
	r := model.Receta(e.receta)
	switch {
	case g.n >= 0:
		r = arbol.Cambiar(r, []int{g.n}, como)
	case r.CuantosPasos() < model.MaxPasos:
		p := nueva()
		como(&p)
		r, g.n = arbol.Anyadir(r, p, e.capaElegida)
	default:
		return
	}
	t.poniendo(g, r)
}

// soltarFigura acaba. Un toque suelta la que hubiera: los mandos vuelven a ser los de la siguiente; con Ctrl,
// se escribe lo que mide una nueva ahí.
func (t *taller) soltarFigura(g *gesto) {
	e, conSitio := t.a.ed, false
	if t.puesta == herramientaForma {
		conSitio = g.n < 0 && conCtrl()
		if g.n < 0 && !conSitio || g.n >= 0 && !t.figuras.conservar {
			e.elegir()
		}
	}
	t.a.pintarEditor()
	if conSitio {
		t.medirNueva(&g.figura.desde)
	} else {
		e.lienzo.enfocarMando()
	}
}

// ---- El degradado ----

// tenyir pone el de la forma elegida entre donde se pulsó y ahí; sin ninguna, el de una nueva que ocupa todo
// el marco, solo donde esté seleccionado. Con Mayús, por los rumbos de la cuadrícula.
func (t *taller) tenyir(g *gesto, p punto) {
	f, m := g.figura, t.enQue()
	px := m.enPx(p)
	hasta := trazado.Punto(ayudas.Recta(ayudas.Punto(f.desde), px, ayudas.Rumbos(m.q, m.enHoja())))
	if !mayusPulsada() {
		hasta = t.pegadoAlDibujar(g, p, false)
	}
	f.movido = f.movido || math.Hypot(px[0]-f.desde[0], px[1]-f.desde[1])*t.escala() >= cercaDeDibujar
	if !f.movido {
		t.a.pintarEncima()
		return
	}
	l := t.enLinea()
	t.dejarFigura(g, func(q *api.PasoReceta) {
		if f.de != nil {
			*q = conDegradado(f.de.Clonar(), m.enHoja(), f.desde, hasta, l)
		} else {
			*q = conDegradado(*q, m.enHoja(), f.desde, hasta, "")
		}
	}, func() api.PasoReceta {
		p := t.fondoEntero(m.enHoja())
		if k := t.a.ed.seleccionada(); k != nil {
			p = seleccion.EnLaCapa(p, k)
		}
		return p
	})
}

// fondoEntero es una forma que ocupa todo el marco, sin línea.
func (t *taller) fondoEntero(hoja ayudas.Hoja) api.PasoReceta {
	estilo := t.figuras.estilo
	estilo.Params = maps.Clone(estilo.Params)
	delete(estilo.Params, "lineatinta")
	return conParams(trazado.Nueva(formaLlamada(model.FiguraRectangulo).paso(), estilo, nil), map[string]float64{
		"x": 0.5, "y": 0.5, "ancho": hoja.W / max(hoja.W, hoja.H), "estirar": hoja.H / hoja.W,
	})
}

// conDegradado es la forma con el suyo de un punto a otro del marco.
func conDegradado(p api.PasoReceta, hoja ayudas.Hoja, desde, hasta trazado.Punto, l string) api.PasoReceta {
	tinta := "tinta"
	if l != "" {
		tinta = "lineatinta"
	}
	if p.Params[tinta] < model.TintaLineal {
		p = trazado.Con(p, trazado.Params{tinta: model.TintaLineal})
	}
	c := caja.De(p.Params, hoja.W, hoja.H, 1, 1)
	enCaja := trazado.EnFigura(c, p.Params)
	for i, en := range [...]trazado.Punto{desde, hasta} {
		p.Params = trazado.ConAsaDeTinta(p.Params, l, c.W, c.H, i, enCaja(en))
	}
	return p
}
