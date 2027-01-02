// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Los dos diálogos de tamaño
//
// El de la imagen, que cambia cuántos píxeles tiene, y el del lienzo, que le pone sitio alrededor o se
// lo quita (`Tamanyos.tsx`).

// deTamanyo es el principio del nombre de sus campos, que se olvidan al cerrarlo.
const deTamanyo = "tamanyo:"

const maxPPP = 9600

// rotulosDeRemuestreo son los de [model.Remuestreos], en su orden.
var rotulosDeRemuestreo = []string{
	"editor.resNearest", "editor.resBilinear", "editor.resBicubic", "editor.resLanczos", "editor.resLanczosRound", "editor.resXbr", "editor.resEpx",
}

// rotulosDeAncla van de arriba abajo y de izquierda a derecha.
var rotulosDeAncla = [9]string{
	"editor.anchorNW", "editor.anchorN", "editor.anchorNE",
	"editor.anchorW", "editor.fxCenter", "editor.anchorE",
	"editor.anchorSW", "editor.anchorS", "editor.anchorSE",
}

// dialogoDeTamanyo es el que está abierto.
type dialogoDeTamanyo struct {
	t         *taller
	d         *ui.Dialogo
	cuerpo    *fyne.Container
	aplicar   *ui.Boton
	delLienzo bool

	// mide es lo que mide la foto y a, lo que medirá.
	mide, a image.Point
	unidad  string
	// suyos son los puntos por pulgada que dice la foto, o cero.
	ppp, suyos float64

	fija, remuestrear bool
	modo              int
	ancla             [2]int
	relleno           *encuadrar.Color
}

// abrirTamanyo abre el de la imagen o, si no, el del lienzo.
func (t *taller) abrirTamanyo(delLienzo bool) {
	e := t.editor()
	if e == nil || e.fuente == nil || t.tamanyos != nil {
		return
	}
	a, v := t.a, t.a.v
	x := &dialogoDeTamanyo{
		t: t, delLienzo: delLienzo, mide: e.mide(), a: e.mide(), unidad: encuadrar.Unidades[0],
		ppp: e.ppp(), suyos: model.Receta(e.receta).PPP(), fija: true, remuestrear: true, modo: model.RemuestreoLanczos, ancla: [2]int{1, 1},
	}
	titulo := "editor.imageSize"
	if delLienzo {
		titulo = "editor.canvasSize"
	}
	x.cuerpo = container.NewStack()
	x.aplicar = ui.NuevoBoton(v.Traduce("editor.apply"), x.alAplicar).Con(ui.Primario, ui.TallaMD)
	x.d = ui.NuevoDialogo(v.Traduce(titulo), x.cuerpo).Con(ui.DialogoSM, container.New(ui.PieAcciones{},
		ui.NuevoBoton(v.Traduce("editor.cropCancel"), x.cerrar).Con(ui.Secundario, ui.TallaMD), x.aplicar))
	x.d.RotuloCerrar, x.d.AlCerrar = v.Traduce("ui.close"), x.cerrar
	t.tamanyos = x
	x.pintar()
	if a.w != nil {
		x.d.Mostrar(a.w.Canvas())
	}
}

func (x *dialogoDeTamanyo) cerrar() {
	if x == nil {
		return
	}
	x.t.tamanyos = nil
	maps.DeleteFunc(x.t.vivos, func(id string, _ fyne.CanvasObject) bool { return strings.HasPrefix(id, deTamanyo) })
	x.d.Cerrar()
}

// alAplicar lo hace, si hay algo que hacer.
func (x *dialogoDeTamanyo) alAplicar() {
	if !x.vale() {
		return
	}
	a := x.t.a
	x.cerrar()
	a.conMarco(func(r model.Receta, foto image.Point) model.Receta {
		if x.delLienzo {
			return encuadrar.Ventana(r, foto, encuadrar.Anclada(x.mide, x.a, x.ancla), x.relleno)
		}
		return encuadrar.Tamanyo(r, foto, x.a, x.modo, x.conPPP())
	})
}

// conPPP son los que hay que decir, o cero: si se han tocado, o si la medida es de papel.
func (x *dialogoDeTamanyo) conPPP() float64 {
	antes := x.suyos
	if antes == 0 {
		antes = encuadrar.PPPDeOficio
	}
	if x.ppp != antes || encuadrar.DeImprimir(x.unidad) {
		return x.ppp
	}
	return 0
}

func (x *dialogoDeTamanyo) vale() bool {
	otroPPP := !x.delLienzo && x.conPPP() != 0 && x.conPPP() != x.suyos
	return (x.a != x.mide || otroPPP) && encuadrar.Cabe(x.a)
}

// deDibujo dice si se agranda como un dibujo a píxeles, que crece por veces enteras.
func (x *dialogoDeTamanyo) deDibujo() bool { return x.remuestrear && x.modo >= model.RemuestreoXBR }

func (x *dialogoDeTamanyo) veces(k int) image.Point { return x.mide.Mul(k) }

func pixeles(v float64) int { return int(max(1, math.Floor(min(v, sinTope)+0.5))) }

// ponerLado es haber escrito el ancho o el alto, en píxeles.
func (x *dialogoDeTamanyo) ponerLado(alto bool, px float64) {
	ancho, alta := float64(x.mide.X), float64(x.mide.Y)
	switch {
	case x.delLienzo || x.remuestrear && !x.fija:
		if alto {
			x.a.Y = pixeles(px)
		} else {
			x.a.X = pixeles(px)
		}
	case !x.remuestrear:
		// Los píxeles son los que son: medir otra cosa al imprimir es apretarlos más o menos.
		era := ancho
		if alto {
			era = alta
		}
		x.ppp = min(maxPPP, max(1, era*x.ppp/px))
	case alto:
		x.a = image.Pt(pixeles(px*ancho/alta), pixeles(px))
	default:
		x.a = image.Pt(pixeles(px), pixeles(px*alta/ancho))
	}
}

// ponerPPP cambia la resolución. En centímetros, lo que se ha pedido es la hoja: cambian los píxeles.
func (x *dialogoDeTamanyo) ponerPPP(v float64) {
	if x.remuestrear && !x.deDibujo() && encuadrar.DeImprimir(x.unidad) {
		x.a = image.Pt(pixeles(float64(x.a.X)*v/x.ppp), pixeles(float64(x.a.Y)*v/x.ppp))
	}
	x.ppp = v
}

// ponerRemuestrear dice si cambian los píxeles o solo a cuántos se imprimen, y ponerModo, cómo.
func (x *dialogoDeTamanyo) ponerRemuestrear(si bool) {
	x.remuestrear, x.a = si, x.mide
	if !si && !encuadrar.DeImprimir(x.unidad) {
		x.unidad = "cm"
	}
}

func (x *dialogoDeTamanyo) ponerModo(n int) {
	antes := x.deDibujo()
	x.modo = n
	if x.deDibujo() { // del que hay no vale nada
		x.a = x.veces(2)
	} else if antes {
		x.a = x.mide
	}
}

// ---- Lo que se ve ----

// al es cambiar algo del diálogo, y repintarlo.
func (x *dialogoDeTamanyo) al(como func()) func() {
	return func() {
		como()
		x.pintar()
	}
}

// pintar lo rehace. Sin diálogo, nada.
func (x *dialogoDeTamanyo) pintar() {
	if x == nil {
		return
	}
	v, d := x.t.a.v, Editor{}
	var objs []fyne.CanvasObject
	if x.delLienzo {
		objs = x.elLienzo(v, d)
	} else {
		objs = x.laImagen(v, d)
	}
	x.cuerpo.Objects = []fyne.CanvasObject{enColumna(append(objs, x.cambio(v))...)}
	x.cuerpo.Refresh()
	x.aplicar.Inerte = !x.vale()
	x.aplicar.Refresh()
	x.d.Recolocar()
}

// ladosYUnidad son lo que mide y en qué se escribe. Intro, en uno de ellos, aplica.
func (x *dialogoDeTamanyo) ladosYUnidad(v Vista, d Editor, inertes bool, unidades []string) (lados, unidad fyne.CanvasObject) {
	m := medidas{mide: x.a, todo: x.mide, unidad: x.unidad, ppp: x.ppp}
	ancho, alto := x.t.lados(v, deTamanyo, m, inertes, func(alto bool, px float64) { x.al(func() { x.ponerLado(alto, px) })() })
	ancho.AlTeclear, alto.AlTeclear = x.conIntro, x.conIntro
	return enDosColumnas(v, ancho, alto), listaDeUnidades(v, d, x.unidad, unidades, func(u string) { x.al(func() { x.unidad = u })() })
}

func (x *dialogoDeTamanyo) conIntro(k *fyne.KeyEvent) bool {
	if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
		return false
	}
	x.alAplicar()
	return true
}

func (x *dialogoDeTamanyo) laImagen(v Vista, d Editor) []fyne.CanvasObject {
	unidades := encuadrar.Unidades
	if !x.remuestrear {
		unidades = unidades[2:] // las de papel
	}
	lados, unidad := x.ladosYUnidad(v, d, x.deDibujo(), unidades)
	objs := []fyne.CanvasObject{lados}
	if x.deDibujo() {
		var veces []fyne.CanvasObject
		for k := 2; k <= 4; k++ {
			veces = append(veces, opcionDelEditor(fmt.Sprintf("× %d", k), x.a == x.veces(k), false, x.al(func() { x.a = x.veces(k) })))
		}
		objs = append(objs, enFlujo(tema.Espacio(1), veces...))
	}
	resolucion := x.t.numero(deTamanyo+"ppp", v.Traduce("editor.resolution"), math.Floor(x.ppp*100+0.5)/100, maxPPP, false,
		func(escrito float64) { x.al(func() { x.ponerPPP(escrito) })() })
	resolucion.AlTeclear = x.conIntro
	var opciones []fyne.CanvasObject
	if x.remuestrear && !x.deDibujo() {
		opciones = append(opciones, opcionDelEditor(v.Traduce("editor.keepRatio"), x.fija, false, x.al(func() { x.fija = !x.fija })))
	}
	opciones = append(opciones, opcionDelEditor(v.Traduce("editor.resample"), x.remuestrear, false, x.al(func() { x.ponerRemuestrear(!x.remuestrear) })))
	objs = append(objs, unidad, conNombreEncima(v, resolucion), enFlujo(tema.Espacio(1), opciones...))
	if !x.remuestrear {
		return append(objs, pistaMenuda(v, "editor.resampleHint"))
	}
	return append(objs, lista(v, d, v.Traduce("editor.resampleMethod"), rotulosDe(v, rotulosDeRemuestreo), x.modo, func(n int) { x.al(func() { x.ponerModo(n) })() }))
}

func (x *dialogoDeTamanyo) elLienzo(v Vista, d Editor) []fyne.CanvasObject {
	lados, unidad := x.ladosYUnidad(v, d, false, encuadrar.Unidades)
	objs := []fyne.CanvasObject{lados, unidad, rotulado(v, v.Traduce("editor.anchor"), anclas(v, x.ancla, func(esta [2]int) { x.al(func() { x.ancla = esta })() }))}
	if x.a.X <= x.mide.X && x.a.Y <= x.mide.Y {
		return objs
	}
	objs = append(objs, rotulado(v, v.Traduce("editor.newArea"), container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: 2},
		opcionDelEditor(v.Traduce("editor.newAreaClear"), x.relleno == nil, false, x.al(func() { x.relleno = nil })),
		opcionDelEditor(v.Traduce("editor.newAreaColor"), x.relleno != nil, false, x.al(func() {
			if x.relleno == nil {
				x.relleno = &encuadrar.Color{1, 1, 1}
			}
		})))))
	if x.relleno != nil {
		objs = append(objs, x.t.colores(v, d, deTamanyo+"color", v.Traduce("editor.color"), *x.relleno, func(c [3]float64) {
			x.al(func() { x.relleno = new(encuadrar.Color(c)) })()
		}))
	}
	return objs
}

// Lo que mide cada sitio de la rejilla de anclas (`size-7`) y lo que se ve en él: el cuadro de donde
// está la foto (`size-3.5`) o un punto (`size-1.5`).
var (
	ladoDeAncla  = tema.Espacio(7)
	cuadroDeFoto = tema.Espacio(3.5)
	puntoDeAncla = tema.Espacio(1.5)
)

// anclas son nueve sitios, por columna y fila, y cuál está puesto: dónde se queda la foto en el lienzo nuevo, o
// qué punto de una forma es el que se dice.
func anclas(v Vista, puesta [2]int, al func([2]int)) fyne.CanvasObject {
	hueco := tema.Espacio(0.5)
	filas := [3]*fyne.Container{}
	for i, rotulo := range rotulosDeAncla {
		esta := [2]int{i % 3, i / 3}
		b := ui.NuevoBotonIcono(iconos.Ninguno, v.Traduce(rotulo), func() { al(esta) })
		b.Lado, b.Pulsado = ladoDeAncla, puesta == esta
		lado, tinta := puntoDeAncla, "border-strong"
		if b.Pulsado {
			lado, tinta = cuadroDeFoto, "primary"
		}
		b.Glifo = iconos.RellenoDeRuta("M0 0", lado, color.NRGBA{}) // lo que se ve va encima
		marca := canvas.NewRectangle(tema.Color(tinta, v.Variante))
		marca.CornerRadius = min(tema.RadioSM, lado/2)
		marca.SetMinSize(fyne.NewSize(lado, lado))
		if i%3 == 0 {
			filas[i/3] = container.New(ui.FilaAuto{Hueco: hueco})
		}
		filas[i/3].Add(container.NewStack(b, container.NewCenter(marca)))
	}
	return recuadro(v, "", "border", tema.RadioSM, ui.Margen{Izq: hueco, Der: hueco, Arr: hueco, Abj: hueco},
		ui.PilaBloques(ui.Bloque{Obj: filas[0], Margen: hueco}, ui.Bloque{Obj: filas[1], Margen: hueco}, ui.Bloque{Obj: filas[2]}))
}

// cambio es lo que mide y lo que medirá, o que no cabe.
func (x *dialogoDeTamanyo) cambio(v Vista) fyne.CanvasObject {
	if !encuadrar.Cabe(x.a) {
		return noCabe(v)
	}
	enPor := func(p image.Point) string {
		return i18n.FormatNumber(v.T.Locale(), float64(p.X)) + " × " + i18n.FormatNumber(v.T.Locale(), float64(p.Y))
	}
	return ui.NuevoParrafo(v.Traduce("editor.sizeChange", i18n.Vars{"from": enPor(x.mide), "to": enPor(x.a)}), tema.TextoXS, ui.Normal, "text-muted", v.Variante)
}
