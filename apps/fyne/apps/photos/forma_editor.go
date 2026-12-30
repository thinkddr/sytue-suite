// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que cambia la foto de forma
//
// Los nudos de una malla con sus asas, las esquinas de una perspectiva y a dónde mira una vista, y los
// botones de lo que no se hace arrastrando (`AsasDeForma.tsx`, `MandosDeForma.tsx`). Las cuentas son de
// `photos/deformar`, y las de un mismo gesto salen todas de cómo estaba la capa al empezar.

const (
	// casillasDeForma son las de la cuadrícula de un cuadro.
	casillasDeForma = 8
	// aciertoDeForma es lo que ocupa un dedo o la punta del ratón al acertar, en puntos.
	aciertoDeForma = 10
)

// tocandoForma es cómo se toca una de esas capas.
type tocandoForma struct {
	// cuales son los nudos elegidos, y de, en qué capa.
	cuales []int
	de     int
	// fuente es que se mueve la rejilla y la foto se queda como se ve; ver, que se ve la rejilla, e
	// iman, que las esquinas se pegan al borde del marco.
	fuente, ver, iman bool
	// tiradores son los de la capa elegida, en el orden de sobreLaFoto.Tiradores.
	tiradores []tirador
}

// tirador es un punto por el que se coge la capa.
type tirador struct {
	tiradorPuesto
	// nudo es cuál, si es uno de una malla, y asaDe, de cuál sale, si es un asa; si no, −1.
	nudo, asaDe int
	// llevar es cómo queda la capa con él a `d` de donde está, y con él los nudos que se digan.
	llevar func(p model.Paso, d punto, con conQue) model.Paso
	// Los de una forma (figuras_lienzo.go): libre es que va por donde va el puntero, sin pegarse a nada;
	// flecha, lo que hace una tecla si no es llevarlo, y deOficio, dos toques: vuelve a donde empieza.
	libre    bool
	flecha   func(p model.Paso, signo float64, con conQue) model.Paso
	deOficio func(p model.Paso) model.Paso
}

// conQue es lo que se tiene pulsado y elegido al llevar un tirador.
type conQue struct {
	cuales []int
	// recto es Mayús; suelto, Alt, y juntos, Ctrl.
	recto, suelto, juntos bool
}

// gestoDeForma es uno que se está arrastrando.
type gestoDeForma struct {
	// de es la capa al empezar.
	de api.PasoReceta
	// asa es la cogida; tirador, cuál es, si es uno, y cuales, los nudos que van con él.
	asa     int
	tirador tirador
	cuales  []int
	// marca es que se eligen los nudos de un marco, que llega hasta `hasta`; seVa, que ya es arrastrar.
	marca, seVa bool
	hasta       punto
}

// ---- Las órdenes ----

// hecha es la capa con esa orden. Lo que no se puede hacer la deja como estaba.
func (t *taller) hecha(p model.Paso, o deformar.Orden) model.Paso {
	tam := t.a.ed.lienzo.tamPx
	o.Cerca = deformar.Punto{aciertoDeForma / float64(max(tam.Width, aciertoDeForma)), aciertoDeForma / float64(max(tam.Height, aciertoDeForma))}
	if sale, err := deformar.Aplicar(p, o); err == nil {
		return sale
	}
	t.a.ed.aviso = t.a.v.Traduce("editor.engineFailed")
	return p
}

// ordenar le hace eso a la elegida.
func (t *taller) ordenar(o deformar.Orden) {
	t.conCapa("", func(p *api.PasoReceta) { *p = t.hecha(*p, o) })
}

// nudosElegidos son los de la capa elegida que siguen ahí.
func (t *taller) nudosElegidos() []int {
	f, capa := &t.forma, t.a.ed.elegida()
	if capa == nil || capa.Tipo != model.PasoMalla || f.de != t.a.ed.capaElegida {
		return nil
	}
	cuantos := len(deformar.MallaDe(*capa).Nudos)
	return slices.DeleteFunc(slices.Clone(f.cuales), func(n int) bool { return n >= cuantos })
}

func (t *taller) elegirNudos(cuales []int) { t.forma.cuales, t.forma.de = cuales, t.a.ed.capaElegida }

// cogerNudo deja elegido ese y los que ya lo estuvieran con él; con `mas`, lo suma o lo quita.
func (t *taller) cogerNudo(n int, mas bool) []int {
	cuales := t.nudosElegidos()
	switch {
	case n < 0:
		return cuales
	case mas:
		cuales = alternada(cuales, n)
	case !slices.Contains(cuales, n):
		cuales = []int{n}
	}
	t.elegirNudos(cuales)
	return cuales
}

// quitarNudos quita las líneas que pasan por ellos.
func (t *taller) quitarNudos(cuales []int) {
	t.elegirNudos(nil)
	t.ordenar(deformar.Orden{Que: "quitar", Cuales: cuales})
}

// ---- Lo que se dibuja encima ----

// encimaDeLaForma pone sus líneas y por dónde se coge.
func (t *taller) encimaDeLaForma(s *sobreLaFoto, capa api.PasoReceta) {
	f := &t.forma
	t.ponerTiradores(s, t.tiradoresDe(capa))
	s.Bordes = enPuntosDelMarco(deformar.Borde(capa))
	casillas := 1
	if f.ver {
		casillas = casillasDeForma
	}
	if capa.Tipo != model.PasoMalla || f.ver {
		s.Lineas = append(s.Lineas, enPuntosDelMarco(deformar.Lineas(capa, casillas))...)
	}
	for _, x := range f.tiradores {
		if x.asaDe >= 0 { // unida a su nudo
			s.Punteadas = append(s.Punteadas, []punto{f.tiradores[x.asaDe].En, x.En})
		}
	}
	if g := t.gesto; g != nil && g.forma != nil && g.forma.marca && g.forma.seVa {
		a, b := g.desde, g.forma.hasta
		s.Punteadas = append(s.Punteadas, []punto{a, {b[0], a[1]}, b, {a[0], b[1]}, a})
	}
}

func (t *taller) ponerTiradores(s *sobreLaFoto, hay []tirador) {
	t.forma.tiradores = hay
	s.Tiradores = make([]tiradorPuesto, len(hay))
	for i, x := range hay {
		s.Tiradores[i] = x.tiradorPuesto
	}
}

func enPuntosDelMarco(lineas [][]deformar.Punto) [][]punto {
	sale := make([][]punto, len(lineas))
	for i, l := range lineas {
		sale[i] = make([]punto, len(l))
		for k, p := range l {
			sale[i][k] = punto(p)
		}
	}
	return sale
}

// tiradoresDe son los de esa capa: los nudos, y las asas de los elegidos; las esquinas, o a dónde mira.
func (t *taller) tiradoresDe(capa api.PasoReceta) (hay []tirador) {
	switch capa.Tipo {
	case model.PasoMalla:
		return t.tiradoresDeMalla(deformar.MallaDe(capa))
	case model.PasoPlanos:
		return t.esquinas(deformar.PlanosDe(capa).Vista, true)
	case model.PasoProyeccion:
		if capa.Params["modo"] != model.ProyeccionEsfera {
			var vista []deformar.Punto
			for _, l := range deformar.Borde(capa) {
				vista = append(vista, l...)
			}
			return t.esquinas(vista, false)
		}
		en := deformar.Mira(capa.Params)
		return []tirador{{
			tiradorPuesto: tiradorPuesto{En: punto(en), Nombre: t.a.v.Traduce("editor.viewCenter")}, nudo: -1, asaDe: -1,
			llevar: func(p model.Paso, d punto, _ conQue) model.Paso {
				return deformar.Mirando(p, deformar.Punto{en[0] + d[0], en[1] + d[1]})
			},
		}}
	}
	return nil
}

func (t *taller) tiradoresDeMalla(m deformar.Malla) []tirador {
	f, elegidos := &t.forma, t.nudosElegidos()
	hay := make([]tirador, len(m.Nudos), len(m.Nudos)+4*len(elegidos))
	for n, x := range m.Nudos {
		hay[n] = tirador{
			tiradorPuesto: tiradorPuesto{
				En: punto(x.Vista.En), Nombre: t.a.v.Traduce("editor.pointN", i18n.Vars{"n": n + 1}),
				Elegido: slices.Contains(elegidos, n), Cuadrado: x.Agudo, Oculto: !f.ver,
			},
			nudo: n, asaDe: -1,
			llevar: func(p model.Paso, d punto, con conQue) model.Paso {
				return t.hecha(p, deformar.Orden{Que: "mover", Cuales: con.cuales, DX: d[0], DY: d[1], Fuente: f.fuente})
			},
		}
	}
	if !f.ver {
		return hay // sus puntos salen al pasar por encima; las asas, no
	}
	for _, n := range elegidos {
		for _, asa := range m.AsasQueSalen(n) {
			en := m.Nudos[n].Punta(asa)
			hay = append(hay, tirador{
				tiradorPuesto: tiradorPuesto{En: punto(en), Nombre: t.a.v.Traduce("editor.meshHandle", i18n.Vars{"n": n + 1}), Pequenyo: true},
				nudo:          -1, asaDe: n,
				llevar: func(p model.Paso, d punto, con conQue) model.Paso {
					return t.hecha(p, deformar.Orden{
						Que: "asa", Cuales: []int{n}, Asa: asa, X: en[0] + d[0], Y: en[1] + d[1], Fuente: f.fuente, Suelto: con.suelto,
					})
				},
			})
		}
	}
	return hay
}

func (t *taller) esquinas(vista []deformar.Punto, dePlanos bool) []tirador {
	hay := make([]tirador, len(vista))
	for i, en := range vista {
		hay[i] = tirador{
			tiradorPuesto: tiradorPuesto{En: punto(en), Nombre: t.a.v.Traduce("editor.cornerN", i18n.Vars{"n": i + 1})}, nudo: -1, asaDe: -1,
			llevar: func(p model.Paso, d punto, con conQue) model.Paso {
				return t.hecha(p, deformar.Orden{
					Que: "esquina", Cuales: []int{i}, X: en[0] + d[0], Y: en[1] + d[1],
					Recto: con.recto, Iman: t.forma.iman, Fuente: dePlanos && t.forma.fuente,
				})
			},
		}
	}
	return hay
}

// ---- Arrastrar ----

// deForma dice si esa asa es de una capa de las de aquí, o de la vista que se edita de frente.
func deForma(asa int) bool {
	return asa == asaDeDentro || asa == asaDeMirar || asa >= primerTirador && asa < primeraGuia
}

// cogerForma es pulsar en uno de los tiradores, dentro de la capa, o en la vista para mirar a otro lado.
func (t *taller) cogerForma(g *gesto, asa int) bool {
	if asa == asaDeMirar {
		return t.empezarAMirar(g)
	}
	capa := t.a.ed.elegida()
	if capa == nil || capa.Bloqueo {
		return false
	}
	f := &gestoDeForma{de: capa.Clonar(), asa: asa, seVa: asa != asaDeDentro}
	switch i := asa - primerTirador; {
	case asa == asaDeDentro:
		f.marca = capa.Tipo == model.PasoMalla && mayusPulsada()
	case i >= 0 && i < len(t.forma.tiradores):
		f.tirador = t.forma.tiradores[i]
		f.cuales = t.cogerNudo(f.tirador.nudo, mayusPulsada())
	default:
		return false
	}
	g.forma, t.gesto = f, g
	t.a.pintarEncima()
	return true
}

func (t *taller) llevarForma(g *gesto, p punto) {
	e, f := t.a.ed, g.forma
	d := punto{p[0] - g.desde[0], p[1] - g.desde[1]}
	if tam := e.lienzo.tamPx; !f.seVa && math.Hypot(d[0]*float64(tam.Width), d[1]*float64(tam.Height)) < sinQuerer {
		return
	}
	f.seVa = true
	if f.marca {
		f.hasta = p
		t.a.pintarEncima()
		return
	}
	var sale model.Paso
	if f.asa == asaDeDentro {
		sale = t.hecha(f.de, deformar.Orden{Que: "tirar", X: g.desde[0], Y: g.desde[1], DX: d[0], DY: d[1], Fuente: t.forma.fuente})
	} else {
		if !f.tirador.libre {
			// Lo que se pega es el punto, y no el puntero que lo lleva.
			estaba := f.tirador.En
			a := t.punto(punto{estaba[0] + d[0], estaba[1] + d[1]}, comoVa{movidas: t.laElegida()})
			d = punto{a[0] - estaba[0], a[1] - estaba[1]}
		}
		sale = f.tirador.llevar(f.de, d, conQue{f.cuales, mayusPulsada(), altPulsada(), conCtrl()})
	}
	t.poniendo(g, arbol.Cambiar(model.Receta(e.receta), []int{e.capaElegida}, func(q *api.PasoReceta) {
		if q.Tipo == f.de.Tipo {
			q.Params, q.Puntos, q.Paradas, q.ParadasLinea = sale.Params, sale.Puntos, sale.Paradas, sale.ParadasLinea
		}
	}))
}

// soltarForma acaba de elegir los del marco. Pulsar lejos de los nudos los suelta.
func (t *taller) soltarForma(g *gesto) {
	f := g.forma
	switch {
	case f.asa != asaDeDentro:
	case !f.seVa:
		t.elegirNudos(nil)
	case f.marca:
		var dentro []int
		for _, x := range t.forma.tiradores {
			if x.nudo >= 0 && (x.En[0]-g.desde[0])*(x.En[0]-f.hasta[0]) <= 0 && (x.En[1]-g.desde[1])*(x.En[1]-f.hasta[1]) <= 0 {
				dentro = append(dentro, x.nudo)
			}
		}
		t.elegirNudos(dentro)
	}
	t.a.pintarEditor()
	if i := f.asa - primerTirador; i >= 0 {
		t.a.ed.lienzo.enfocarTirador(i)
	}
}

// dosToques ponen un punto más: en una malla, dentro de ella, y en unas anclas, donde sea. En un asa de la
// figura de una forma, la devuelven a donde empieza, y fuera de ellas van de mover la forma a tocar sus nodos.
func (t *taller) dosToques(p punto, asa int) {
	if asa >= primeraMuestra {
		return
	}
	if asa >= primeraGuia {
		t.abrirPanel(panelDeAyudas)
		return
	}
	e := t.editor()
	if e == nil || e.elegida() == nil {
		return
	}
	if i := asa - primerTirador; i >= 0 && i < len(t.forma.tiradores) && t.forma.tiradores[i].deOficio != nil {
		t.conCapa("", func(p *api.PasoReceta) { *p = t.forma.tiradores[i].deOficio(*p) })
		return
	}
	if t.aLosNodos(p) || t.puesta != herramientaMover {
		return
	}
	switch tipo := e.elegida().Tipo; {
	case tipo == model.PasoMalla && asa == asaDeDentro:
	case tipo == model.PasoAnclas && asa == sinAsa && p[0] >= 0 && p[1] >= 0 && p[0] <= 1 && p[1] <= 1:
	default:
		return
	}
	t.ordenar(deformar.Orden{Que: "anyadir", X: p[0], Y: p[1]})
}

// teclaEnTirador mueve el que tiene el foco, y con él los elegidos; lo elige o lo quita.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay ocho con sentido.
func (t *taller) teclaEnTirador(i int, tecla fyne.KeyName, paso float64) {
	if t.editor() == nil || i >= len(t.forma.tiradores) {
		return
	}
	x, d := t.forma.tiradores[i], punto{}
	switch tecla {
	case fyne.KeyLeft:
		d[0] = -paso
	case fyne.KeyRight:
		d[0] = paso
	case fyne.KeyUp:
		d[1] = -paso
	case fyne.KeyDown:
		d[1] = paso
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		if x.nudo >= 0 {
			t.ajustar(func() { t.cogerNudo(x.nudo, true) })
		}
		return
	case fyne.KeyDelete, fyne.KeyBackspace:
		if x.nudo >= 0 {
			t.quitarNudos(t.cogerNudo(x.nudo, false))
		}
		return
	default:
		return
	}
	con := conQue{cuales: t.cogerNudo(x.nudo, false)}
	t.conCapa("flechas"+x.Nombre, func(p *api.PasoReceta) {
		if x.flecha != nil { // hacia arriba y a la derecha, más
			*p = x.flecha(*p, float64(signo(d[0]-d[1])), conQue{recto: paso > pasoCapa, juntos: conCtrl()})
			return
		}
		*p = x.llevar(*p, d, con)
	})
}

// ---- El panel ----

// mandosDeForma es lo que no se hace arrastrando.
func (t *taller) mandosDeForma(v Vista, d Editor, capa api.PasoReceta) fyne.CanvasObject {
	var mandos []fyne.CanvasObject
	switch capa.Tipo {
	case model.PasoMalla:
		mandos = t.botonesDeMalla(v, d, capa)
	case model.PasoPlanos:
		mandos = t.botonesDePlanos(v, d, capa)
	default:
		mandos = t.botonesDeVista(v, d, capa)
	}
	bloques := make([]ui.Bloque, len(mandos))
	for i, o := range mandos {
		if bloques[i].Obj = o; i < len(mandos)-1 {
			bloques[i].Margen = tema.Espacio(3)
		}
	}
	return ui.PilaBloques(bloques...)
}

// pistaDeForma es cómo se usa.
func pistaDeForma(v Vista, clave string) fyne.CanvasObject {
	return ui.PilaBloques(bloqueLargo(ui.NuevoParrafo(v.Traduce(clave), tema.TextoXS, ui.Normal, "text-muted", v.Variante), 0))
}

func (t *taller) botonDeForma(v Vista, d Editor, clave string, vale bool, al func()) fyne.CanvasObject {
	b := ui.NuevoBoton(v.Traduce(clave), al).Con(ui.Fantasma, ui.TallaSM)
	b.Inerte = d.apagado() || !vale
	return b
}

func (t *taller) orden(o deformar.Orden) func() { return func() { t.ordenar(o) } }

// deDos es una de dos, a partes iguales.
func (t *taller) deDos(v Vista, rotulo, una, otra string, segunda bool, al func(segunda bool)) *ui.Segmentado {
	s := ui.NuevoSegmentado(v.Traduce(rotulo), []string{v.Traduce(una), v.Traduce(otra)}, func(i int) { al(i == 1) })
	if s.Rejilla = 2; segunda {
		s.Elegida = 1
	}
	return s
}

// queSeMueve elige si al arrastrar se mueve la foto, o solo por dónde se coge.
func (t *taller) queSeMueve(v Vista) []fyne.CanvasObject {
	mandos := []fyne.CanvasObject{t.deDos(v, "editor.dragMoves", "editor.dragPhoto", "editor.dragGrid", t.forma.fuente, func(rejilla bool) {
		t.ajustar(func() { t.forma.fuente = rejilla })
	})}
	if t.forma.fuente {
		mandos = append(mandos, pistaDeForma(v, "editor.dragGridHint"))
	}
	return mandos
}

func (t *taller) alternar(v Vista, d Editor, clave string, cual *bool) fyne.CanvasObject {
	return opcionDelEditor(v.Traduce(clave), *cual, d.apagado(), func() { t.ajustar(func() { *cual = !*cual }) })
}

func (t *taller) verEIman(v Vista, d Editor) fyne.CanvasObject {
	return enFlujo(tema.Espacio(1), t.alternar(v, d, "editor.gridShow", &t.forma.ver), t.alternar(v, d, "editor.frameSnap", &t.forma.iman))
}

// deSiempre es dejar la foto como está ahora, o volver a empezar.
func (t *taller) deSiempre(v Vista, d Editor) fyne.CanvasObject {
	return enFlujo(tema.Espacio(1),
		t.botonDeForma(v, d, "editor.formSync", true, t.orden(deformar.Orden{Que: "igualar"})),
		t.botonDeForma(v, d, "editor.formReset", true, t.orden(deformar.Orden{Que: "reiniciar"})))
}

func (t *taller) botonesDeMalla(v Vista, d Editor, capa api.PasoReceta) []fyne.CanvasObject {
	m := deformar.MallaDe(capa)
	var elegidos []int
	if t.a != nil && t.a.ed != nil {
		elegidos = t.nudosElegidos()
	}
	deDentro := func(n int) bool {
		i, j := n%m.Columnas, n/m.Columnas
		return i > 0 && i < m.Columnas-1 || j > 0 && j < m.Filas-1
	}
	agudos := len(elegidos) > 0 && !slices.ContainsFunc(elegidos, func(n int) bool { return !m.Nudos[n].Agudo })
	mandos := append([]fyne.CanvasObject{pistaDeForma(v, "editor.meshHint")}, t.queSeMueve(v)...)
	return append(mandos,
		enFlujo(tema.Espacio(1), t.alternar(v, d, "editor.meshShow", &t.forma.ver),
			t.botonDeForma(v, d, "editor.meshColumn", true, t.orden(deformar.Orden{Que: "partir"})),
			t.botonDeForma(v, d, "editor.meshRow", true, t.orden(deformar.Orden{Que: "partir", Filas: true}))),
		enFlujo(tema.Espacio(1),
			opcionDelEditor(v.Traduce("editor.meshSharp"), agudos, d.apagado(), func() {
				if len(elegidos) > 0 {
					t.ordenar(deformar.Orden{Que: "agudo", Cuales: elegidos, Agudo: !agudos})
				}
			}),
			t.botonDeForma(v, d, "editor.meshDelete", slices.ContainsFunc(elegidos, deDentro), func() { t.quitarNudos(elegidos) })),
		t.deSiempre(v, d))
}

func (t *taller) botonesDePlanos(v Vista, d Editor, capa api.PasoReceta) []fyne.CanvasObject {
	mandos := append(make([]fyne.CanvasObject, 0, 8),
		pistaDeForma(v, "editor.planesHint"),
		t.deDos(v, "editor.planes", "editor.onePlane", "editor.twoPlanes", capa.Params["caras"] == 2, func(dos bool) {
			caras := 1
			if dos {
				caras = 2
			}
			t.ordenar(deformar.Orden{Que: "caras", Caras: caras})
		}))
	boton := func(ic iconos.Icono, clave string, o deformar.Orden) fyne.CanvasObject {
		b := ui.NuevoBotonIcono(ic, v.Traduce(clave), t.orden(o))
		b.Lado, b.TamIcono, b.Inerte = ui.LadoIconoMD, IconoMando, d.apagado()
		return b
	}
	return append(append(mandos, t.queSeMueve(v)...), t.verEIman(v, d),
		enFlujo(tema.Espacio(1),
			boton(iconos.RotarIzquierda, "editor.rotateLeft", deformar.Orden{Que: "girar", Cuartos: -1}),
			boton(iconos.Rotar, "editor.rotate", deformar.Orden{Que: "girar", Cuartos: 1}),
			boton(iconos.VoltearH, "editor.flipH", deformar.Orden{Que: "espejar", Eje: "h"}),
			boton(iconos.VoltearV, "editor.flipV", deformar.Orden{Que: "espejar", Eje: "v"})),
		t.deSiempre(v, d))
}

func (t *taller) botonesDeVista(v Vista, d Editor, capa api.PasoReceta) []fyne.CanvasObject {
	plana, pista := capa.Params["modo"] != model.ProyeccionEsfera, "editor.view360Hint"
	if plana {
		pista = "editor.flatHint"
	}
	editar := ui.NuevoBoton(v.Traduce("editor.editFlat"), func() { t.a.editarDeFrente() }).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Lapiz, 0)
	editar.Inerte = d.apagado() || d.IACargando || t.a != nil && t.a.ed != nil && t.a.ed.retoque.haciendo
	mandos := []fyne.CanvasObject{pistaDeForma(v, pista), container.New(ui.Flujo{}, editar)}
	if plana {
		mandos = append(mandos, t.verEIman(v, d), enFlujo(0, t.botonDeForma(v, d, "editor.formReset", true, t.orden(deformar.Orden{Que: "reiniciar"}))))
	}
	return mandos
}
