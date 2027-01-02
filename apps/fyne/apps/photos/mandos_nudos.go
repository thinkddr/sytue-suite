// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Los mandos de la pluma, de los nodos y de juntar formas
//
// Cómo se dibuja, qué se les hace a los nodos elegidos, a qué se pegan y lo que se hace con varias formas a la vez
// (`MandosDeNudos.tsx` y `Geometria.tsx`). Lo que ofrecen lo dice el catálogo, que es el de la web.

// nudosDelCatalogo es lo que hay para elegir. HacenFalta es cuántos nodos hay que tener elegidos.
type nudosDelCatalogo struct {
	Modos  []conRotulo
	Clases []struct {
		Clase  int
		Rotulo string
	}
	Acciones []struct {
		Rotulo     string
		HacenFalta int
		Orden      trazado.Orden
	}
	Sitios []struct {
		Rotulo string
		Lados  []string
	}
	Imanes []conRotulo
	Juntas []struct {
		Rotulo, Que string
		Op          int
	}
}

// geometria son los mandos de juntar formas. componer es que se quedan dentro de una compuesta, y se pueden seguir
// cambiando; lineas, que al dividir no se pierden las que cortan, y deCual, la capa a la que se le quitan las demás,
// contando desde uno: con cero, la de más abajo.
type geometria struct {
	componer, lineas bool
	deCual           int
}

// boton es uno de los de estos mandos.
func (t *taller) boton(v Vista, d Editor, rotulo string, inerte bool, al func()) fyne.CanvasObject {
	b := ui.NuevoBoton(v.Traduce(rotulo), al).Con(ui.Secundario, ui.TallaSM)
	b.Inerte = inerte || d.apagado()
	return b
}

// ---- La pluma ----

func (t *taller) mandosDePluma(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	x, modos := &t.pluma, catalogo().Nudos.Modos
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	nombres := make([]string, len(modos))
	for i, m := range modos {
		nombres[i] = v.Traduce(m.Rotulo)
	}
	modo := ui.NuevoSegmentado(v.Traduce("editor.mode"), nombres, func(i int) {
		t.ajustar(func() {
			t.terminarCurva()
			x.modo = modos[i].ID
		})
	})
	modo.Rejilla, modo.Elegida = 2, slices.IndexFunc(modos, func(m conRotulo) bool { return m.ID == x.modo })
	poner(modo)
	if s, _ := t.enMarcha(); s != nil { // lo mismo que Intro, que en un móvil no está
		poner(enFlujo(0, t.boton(v, d, "editor.flatDone", false, func() { t.ajustar(func() { t.terminarCurva() }) })))
	}
	// Con una de las dos se pinta siempre: quitar una pone la otra.
	conTinta := func(rotulo string, esta, otra *bool) fyne.CanvasObject {
		b := opcionDelEditor(v.Traduce(rotulo), *esta, d.apagado(), func() {
			t.ajustar(func() {
				*esta = !*esta
				*otra = *otra || !*esta
			})
		})
		b.Debajo = "bg-subtle"
		return b
	}
	poner(enFlujo(
		tema.Espacio(1), t.opcion(v, d, "editor.penPreview", &x.goma), t.opcion(v, d, "editor.penSameLayer", &x.aLaElegida),
		t.opcion(v, d, "editor.penKeepSelected", &x.conservar), conTinta("editor.withLine", &x.linea, &x.relleno),
		conTinta("editor.withFill", &x.relleno, &x.linea),
	))
	if t.suFigura() != nil {
		poner(enFlujo(
			tema.Espacio(1), t.boton(v, d, "editor.shapeToMask", !t.tapable(), t.formaAMascara),
			t.boton(v, d, "editor.shapeToSelection", false, t.formaASeleccion),
		))
	}
	if _, capas := t.curvasTocadas(); len(capas) > 0 {
		poner(t.deLosElegidos(v, d, false)...)
	}
	if t.a.ed.elegida() == nil { // los de la que se va a dibujar
		poner(t.mandosDeFigura(v, d, t.curvaNueva(), false, false, func(_ string, como func(*api.PasoReceta)) { t.conCurvaNueva(como) })...)
	}
	return mandos
}

// ---- Los nodos ----

func (t *taller) mandosDeNudos(v Vista, d Editor) (mandos []fyne.CanvasObject) {
	poner := func(o ...fyne.CanvasObject) { mandos = append(mandos, o...) }
	if _, capas := t.curvasTocadas(); len(capas) == 0 {
		if t.suFigura() != nil { // de una figura se mueven sus asas rojas; sus nodos, cuando ya es de curvas
			return []fyne.CanvasObject{enFlujo(0, t.boton(v, d, "editor.toCurves", false, func() { t.juntarFormas(trazado.Junta{Que: "curvas"}) }))}
		}
		return []fyne.CanvasObject{ui.NuevoParrafo(v.Traduce("editor.nodesNone"), tema.TextoSM, ui.Normal, "text-muted", v.Variante)}
	}
	x := &t.nudos
	vista, cuales := t.nudosALaVista()
	poner(
		ui.NuevoParrafo(v.Traduce("editor.nodesChosen", i18n.Vars{"selected": len(cuales), "count": vista.Cuantos()}), tema.TextoSM, ui.Normal, "text", v.Variante),
		enFlujo(
			tema.Espacio(1), fantasma(d, v.Traduce("editor.nodePrevious"), func() { t.alDeAlLado(-1) }),
			fantasma(d, v.Traduce("editor.nodeNext"), func() { t.alDeAlLado(1) }),
			fantasma(d, v.Traduce("editor.nodesAll"), func() { t.ajustar(func() { t.elegirDeLaCurva(todosLosNudos(vista)...) }) }),
			t.opcion(v, d, "editor.nodesMultiple", &x.varios),
		),
	)
	poner(t.deLosElegidos(v, d, true)...)
	poner(t.grupo(v, "editor.align", false, func() []fyne.CanvasObject { return t.deAlinear(v, d, len(cuales)) }))
	conCaja := func(rotulo string, cual *bool) fyne.CanvasObject {
		b := opcionDelEditor(v.Traduce(rotulo), *cual, d.apagado(), func() { t.ajustar(func() { *cual, x.caja = !*cual, nil }) })
		b.Debajo = "bg-subtle"
		return b
	}
	cajas := []fyne.CanvasObject{conCaja("editor.nodesBox", &x.enCaja)}
	if x.enCaja {
		cajas = append(cajas, conCaja("editor.nodesBoxCurves", &x.deCurvas))
	}
	poner(enFlujo(tema.Espacio(1), cajas...))
	return mandos
}

// deLosElegidos es lo que se les hace a los nodos elegidos y a sus curvas, y a qué se pegan. Vale para las dos
// herramientas.
func (t *taller) deLosElegidos(v Vista, d Editor, abierto bool) []fyne.CanvasObject {
	x, de := &t.nudos, catalogo().Nudos
	vista, cuales := t.nudosALaVista()
	clases := make([]fyne.CanvasObject, len(de.Clases))
	for i, c := range de.Clases {
		todos := len(cuales) > 0 && !slices.ContainsFunc(cuales, func(n int) bool { return nudoDe(vista, n).Clase != c.Clase })
		b := opcionDelEditor(v.Traduce(c.Rotulo), todos, d.apagado(), func() {
			if len(cuales) > 0 {
				t.ordenarNudos(trazado.Orden{Que: "clase", Clase: c.Clase})
			}
		})
		b.Debajo = "bg-subtle"
		clases[i] = b
	}
	cerradas := !slices.ContainsFunc(vista, func(c trazado.CurvaALaVista) bool { return !c.Cerrada })
	return []fyne.CanvasObject{
		enFlujo(tema.Espacio(1), clases...),
		t.grupo(v, "editor.curve", abierto, func() []fyne.CanvasObject {
			acciones := make([]fyne.CanvasObject, len(de.Acciones))
			for i, a := range de.Acciones {
				inerte := len(cuales) < a.HacenFalta || a.Orden.Que == "cerrar" && cerradas
				acciones[i] = t.boton(v, d, a.Rotulo, inerte, func() { t.ordenarNudos(a.Orden) })
			}
			return []fyne.CanvasObject{enFlujo(tema.Espacio(1), acciones...), enFlujo(0, t.opcion(v, d, "editor.curveDirection", &x.sentido))}
		}),
		t.grupo(v, "editor.snapping", false, func() []fyne.CanvasObject {
			imanes := make([]fyne.CanvasObject, 0, len(de.Imanes))
			for _, i := range de.Imanes {
				if cual := x.imanLlamado(i.ID); cual != nil {
					imanes = append(imanes, t.opcion(v, d, i.Rotulo, cual))
				}
			}
			return []fyne.CanvasObject{enFlujo(tema.Espacio(1), imanes...)}
		}),
	}
}

// imanLlamado es el del catálogo con ese nombre.
func (x *tocandoNudos) imanLlamado(id string) *bool {
	switch id {
	case "nudos":
		return &x.iman.Nudos
	case "trazo":
		return &x.iman.Trazo
	case "todos":
		return &x.iman.Todos
	case "asas":
		return &x.iman.Asas
	case "obra":
		return &x.iman.Obra
	}
	return nil
}

// deAlinear los pone en fila, con lo que ocupan ellos o con la foto, o a la misma distancia.
func (t *taller) deAlinear(v Vista, d Editor, cuantos int) []fyne.CanvasObject {
	x, hacenFalta := &t.nudos, 2
	if x.aLaFoto {
		hacenFalta = 1
	}
	sitios := catalogo().Nudos.Sitios
	mandos := make([]fyne.CanvasObject, 0, 1+len(sitios))
	mandos = append(mandos, t.deDos(v, "editor.alignTo", "editor.alignToSelection", "editor.photo", x.aLaFoto, func(si bool) {
		t.ajustar(func() { x.aLaFoto = si })
	}))
	for eje, s := range sitios {
		lados := make([]fyne.CanvasObject, 0, len(s.Lados)+1)
		for i, rotulo := range s.Lados {
			lados = append(lados, t.boton(v, d, rotulo, cuantos < hacenFalta, func() {
				t.ordenarNudos(trazado.Orden{Que: "alinear", Eje: eje, Lado: i - 1, Marco: x.aLaFoto})
			}))
		}
		lados = append(lados, t.boton(v, d, "editor.distribute", cuantos < 3, func() { t.ordenarNudos(trazado.Orden{Que: "repartir", Eje: eje}) }))
		mandos = append(mandos, ui.PilaBloques(
			ui.Bloque{Obj: pistaMenuda(v, s.Rotulo), Margen: tema.Espacio(1)},
			ui.Bloque{Obj: enFlujo(tema.Espacio(1), lados...)},
		))
	}
	return mandos
}

// ---- Convertir una forma en otra cosa ----

// tapable dice si debajo de la forma elegida hay una capa a la que ponérsela de máscara.
func (t *taller) tapable() bool {
	_, hay := t.deDebajo()
	return hay
}

func (t *taller) deDebajo() (int, bool) {
	e := t.editor()
	if e == nil || t.suFigura() == nil {
		return -1, false
	}
	n := arbol.Vecina(model.Receta(e.receta), e.capaElegida, -1)
	if n < 0 {
		return -1, false
	}
	p := capasDe(e.receta)[n].Paso
	return n, p.EsCapa() && !p.Bloqueo
}

// formaAMascara deja ver la capa de debajo solo donde estaba la forma elegida, que se va.
func (t *taller) formaAMascara() {
	n, hay := t.deDebajo()
	if !hay {
		return
	}
	e := t.a.ed
	modo := seleccion.Nueva
	if capasDe(e.receta)[n].Paso.Mascara != nil {
		modo = seleccion.Cortar
	}
	silueta := siluetaDe(sinMascara(*t.suFigura()), 0)
	r := arbol.Cambiar(model.Receta(e.receta), []int{n}, func(p *api.PasoReceta) { p.Mascara = seleccion.Junta(p.Mascara, silueta, modo) })
	r = arbol.Quitar(r, []int{e.capaElegida})
	if r.Valida() != nil {
		t.avisar("editor.tooManyPoints")
		return
	}
	e.elegir(n)
	t.a.ponerHistorial(e.editar(api.Receta(r), ""))
}

// formaASeleccion selecciona lo que ocupa la forma elegida, que se va.
func (t *taller) formaASeleccion() {
	e := t.editor()
	if e == nil || t.suFigura() == nil {
		return
	}
	silueta := siluetaDe(sinMascara(*t.suFigura()), 0)
	r := arbol.Quitar(model.Receta(e.receta), []int{e.capaElegida})
	e.elegir()
	clave := t.nuevaOrden("aseleccion").clave
	e.historial = e.editar(api.Receta(r), clave)
	t.seleccionar(&silueta, clave)
	t.a.pintarEditor()
}

// sinMascara es la capa sin la suya: una silueta dentro de otra gasta hondura para nada.
func sinMascara(p api.PasoReceta) api.PasoReceta {
	p.Mascara = nil
	return p
}

// ---- Entre formas ----

// deGeometria es lo que se hace con las formas elegidas; nil si no hay ninguna.
func (t *taller) deGeometria(v Vista, d Editor) fyne.CanvasObject {
	if t.a == nil || t.a.ed == nil {
		return nil
	}
	indices, formas := t.lasFormas()
	if len(formas) == 0 {
		return nil
	}
	x, varias := &t.figuras.junta, len(formas) > 1
	suya := slices.Index(indices, x.deCual-1)
	conFigura := slices.ContainsFunc(formas, func(p model.Paso) bool { return p.Figura != "" })
	conVarias := slices.ContainsFunc(formas, func(p model.Paso) bool { return len(p.Curvas) > 1 })
	una := func(rotulo, que string, inerte bool) fyne.CanvasObject {
		return t.boton(v, d, rotulo, inerte, func() { t.juntarFormas(trazado.Junta{Que: que}) })
	}
	return t.grupoDicho(v, "geometria", v.Traduce("editor.geometry"), varias, func() (mandos []fyne.CanvasObject) {
		enCurvas, separar := una("editor.toCurves", "curvas", !conFigura), una("editor.curvesSeparate", "separar", !conVarias)
		if !varias {
			return []fyne.CanvasObject{enFlujo(tema.Espacio(1), enCurvas, separar)}
		}
		var juntas []fyne.CanvasObject
		for _, j := range catalogo().Nudos.Juntas {
			juntas = append(juntas, t.boton(v, d, j.Rotulo, false, func() {
				junta := trazado.Junta{Que: j.Que, Clave: suya + 1}
				if x.componer || altPulsada() {
					junta.Que, junta.Op = "componer", j.Op
				}
				t.juntarFormas(junta)
			}))
		}
		juntas = append(juntas, t.boton(v, d, "editor.geoDivide", false, func() { t.juntarFormas(trazado.Junta{Que: "dividir", Lineas: x.lineas}) }))
		nombres := make([]string, len(formas))
		for i, p := range formas {
			nombres[i] = nombreDeCapa(v, p)
		}
		return []fyne.CanvasObject{
			enFlujo(tema.Espacio(1), juntas...),
			enFlujo(tema.Espacio(1), t.opcion(v, d, "editor.geoCompound", &x.componer), t.opcion(v, d, "editor.geoDivideLines", &x.lineas)),
			lista(v, d, v.Traduce("editor.geoSubtractFrom"), nombres, max(0, suya), func(i int) { t.ajustar(func() { x.deCual = indices[i] + 1 }) }),
			enFlujo(tema.Espacio(1), enCurvas, separar, una("editor.curvesMerge", "fundir", false)),
		}
	})
}

// enCompuesta dice si la capa elegida es una de las que lleva dentro una forma compuesta.
func (t *taller) enCompuesta(d Editor) bool {
	capas, n := capasDe(d.Receta), d.capaElegida
	if n < 0 || n >= len(capas) || capas[n].Nivel == 0 {
		return false
	}
	for i := n - 1; i >= 0; i-- {
		if capas[i].Nivel < capas[n].Nivel {
			return capas[i].Paso.EsCompuesta()
		}
	}
	return false
}

// deUnaCompuesta son los mandos de una de esas: solo cuenta por dónde va, y qué hace con las de debajo. Se ve con
// las tintas y la mezcla de la compuesta.
func (t *taller) deUnaCompuesta(v Vista, d Editor, capa api.PasoReceta) []fyne.CanvasObject {
	juntas := catalogo().Nudos.Juntas
	nombres := make([]string, len(juntas))
	for i, j := range juntas {
		nombres[i] = v.Traduce(j.Rotulo)
	}
	return append(
		[]fyne.CanvasObject{lista(v, d, v.Traduce("editor.compoundMode"), nombres, int(capa.Params["op"]), func(i int) {
			t.conCapa("op", func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{"op": float64(juntas[i].Op)}) })
		})},
		t.mandosDeFigura(v, d, capa, true, true, t.conCapa)...,
	)
}
