// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
)

// Lo mismo que `editor-pintar.test.tsx`, y en el mismo orden. Cada una, VISTA EN ROJO (2026-12-29)
// quitando lo que vigila.

// aPintar es el editor con una foto gris de 400 × 300, con esa receta y esa herramienta.
func aPintar(t *testing.T, tecla rune, pasos ...api.PasoReceta) *seleccionando {
	t.Helper()
	x := aSeleccionar(t)
	ctrl := conCtrl
	t.Cleanup(func() { conCtrl = ctrl })
	conCtrl = func() bool { return false }
	ponerFoto(x.a, lisa(400, 300, color.NRGBA{R: 100, G: 100, B: 100, A: 255}))
	if len(pasos) > 0 {
		x.a.cambiarReceta(api.Receta{Version: 1, Pasos: pasos})
	}
	x.a.runaEditor(tecla)
	return x
}

// enPuntos es un sitio de la foto en los 400 × 300 de la web.
func enPuntos(x, y float64) punto { return punto{x / 400, y / 300} }

// trazar arrastra por esos sitios, que van de dos en dos.
func (x *seleccionando) trazar(por ...float64) {
	x.t.Helper()
	x.llevar(por...)
	x.e.lienzo.DragEnd()
}

// llevar es lo mismo, sin soltar.
func (x *seleccionando) llevar(por ...float64) {
	puntos := make([]punto, 0, len(por)/2)
	for i := 0; i < len(por); i += 2 {
		puntos = append(puntos, enPuntos(por[i], por[i+1]))
	}
	arrastrarFoto(x.e.lienzo, puntos...)
}

// pasa dice por dónde va un trazo, en los mismos.
func (x *seleccionando) pasa(que string, z model.Trazo, por ...float64) {
	x.t.Helper()
	hay := z.Camino()
	if len(hay) != len(por) {
		x.t.Fatalf("%s va por %v, y no por %v", que, hay, por)
	}
	for i, v := range hay {
		lado := []float64{400, 300}[i%2]
		if math.Abs(v*lado-por[i]) > 1.5 {
			x.t.Fatalf("%s va por %v, y no por %v", que, hay, por)
		}
	}
}

// elegirEntre pone esa opción en la lista que la tenga: hay más de un «Modo».
func (x *seleccionando) elegirEntre(opcion string) {
	x.t.Helper()
	dicho := x.a.v.Traduce(opcion)
	s := enElEditor(x.t, x.e, func(s *ui.Selector) bool { return slices.Contains(s.Opciones, dicho) })
	s.AlElegir(slices.Index(s.Opciones, dicho))
}

func (x *seleccionando) quiereAviso(clave string) {
	x.t.Helper()
	if x.e.aviso != x.a.v.Traduce(clave) {
		x.t.Errorf("dice %q, y no %q", x.e.aviso, x.a.v.Traduce(clave))
	}
}

// seVe es el color que hay ahí.
func (x *seleccionando) seVe(en, alto int) color.NRGBA {
	m := test.WidgetRenderer(x.e.lienzo).(*lienzoEditorRenderer).generar(400, 300)
	return color.NRGBAModel.Convert(m.At(en, alto)).(color.NRGBA)
}

func deAjuste() api.PasoReceta {
	return api.PasoReceta{Tipo: api.PasoExposicion, Params: map[string]float64{"valor": 0.5, "opacidad": 1}}
}

func pintadita() api.PasoReceta {
	return api.PasoReceta{Tipo: model.PasoPintura, Trazos: []model.Trazo{{Radio: 0.01, Dureza: 1, Params: map[string]float64{"r": 1}, Puntos: []float64{0.1, 0.1}}}}
}

func TestSePintaEnUnaCapa(t *testing.T) {
	x := aPintar(t, 'b')
	if !x.lee("editor.paintHint") {
		t.Error("no dice cómo se pinta")
	}
	x.llevar(40, 30, 80, 30)
	x.pasa("sin soltar", x.solo(model.PasoPintura).Trazos[0], 40, 30, 80, 30)
	x.e.lienzo.DragEnd()
	x.trazar(40, 60, 80, 90)
	p := x.solo(model.PasoPintura)
	x.pasa("el primero", p.Trazos[0], 40, 30, 80, 30)
	x.pasa("el segundo", p.Trazos[1], 40, 60, 80, 90)
	if z := p.Trazos[0]; z.Radio != 0.03 || z.Dureza != 0.4 || !reflect.DeepEqual(z.Params, map[string]float64{"r": 0.85, "g": 0.2, "b": 0.2}) {
		t.Errorf("el trazo es %+v", z)
	}
	// Un trazo entero es un solo paso atrás.
	x.a.deshacerEditor()
	if p := x.solo(model.PasoPintura); len(p.Trazos) != 1 {
		t.Errorf("al deshacer quedan %d trazos", len(p.Trazos))
	}
	if c := x.seVe(60, 30); c.R < 210 || c.G > 60 {
		t.Errorf("donde se ha pintado se ve %v", c)
	}
}

func TestEscapeDeshaceElTrazoAMedias(t *testing.T) {
	x := aPintar(t, 'b', deAjuste())
	x.llevar(40, 30, 80, 30)
	if len(x.e.receta.Pasos) != 2 {
		t.Fatal("no se ve a la vez que se mueve")
	}
	x.tecla(fyne.KeyEscape)
	x.trazar(80, 30, 90, 30)
	x.solo(api.PasoExposicion)
	if x.e.taller.puesta != herramientaPintar {
		t.Error("Escape suelta la herramienta antes que el trazo")
	}
}

func TestConMayusVaRecto(t *testing.T) {
	x := aPintar(t, 'b')
	x.trazar(40, 30, 80, 30)
	x.mayus = true
	x.tocar(enPuntos(200, 150))
	x.mayus = false
	aMedias := func(por ...float64) {
		x.llevar(por[:4]...)
		x.mayus = true
		x.trazar(por[2:]...)
		x.mayus = false
	}
	aMedias(100, 200, 100, 200, 180, 210)
	aMedias(100, 200, 100, 200, 104, 290)
	z := x.solo(model.PasoPintura).Trazos
	x.pasa("desde el último", z[1], 80, 30, 200, 150)
	x.pasa("de lado", z[2], 100, 200, 180, 200)
	x.pasa("de arriba abajo", z[3], 100, 200, 100, 290)
}

func TestBorrarEsDeLaCapaODeLaFoto(t *testing.T) {
	x := aPintar(t, 'e', pintadita(), deAjuste())
	x.trazar(40, 30, 80, 30)
	x.a.runaEditor('v')
	x.e.taller.elegir(0)
	x.a.runaEditor('e')
	x.trazar(40, 60, 80, 60)
	pasos := x.e.receta.Pasos
	if len(pasos) != 3 || pasos[2].Tipo != model.PasoRelleno || pasos[2].Mezcla != "borrar" {
		t.Fatalf("quedan %+v", pasos)
	}
	if z := pasos[0].Trazos; len(z) != 2 || z[0].Borrar || !z[1].Borrar {
		t.Errorf("en la de pintura quedan %+v", z)
	}
	x.pasa("lo borrado de la foto", pasos[2].Mascara.Trazos[0], 40, 30, 80, 30)
	x.a.runaEditor('v') // que también tiene un modo «Goma»
	if !x.lee("editor.eraser") || !x.lee("editor.paintLayer") {
		t.Error("en la lista no se dice cuál es la goma y cuál la pintura")
	}
}

func TestEnUnaBloqueadaNoSePinta(t *testing.T) {
	uno := deAjuste()
	uno.Bloqueo = true
	x := aPintar(t, 'v', uno)
	x.e.taller.elegir(0)
	x.a.runaEditor('e')
	x.trazar(40, 30, 80, 30)
	x.quiereAviso("editor.layerIsLocked")
	x.solo(api.PasoExposicion)

	// Y en su máscara tampoco.
	uno.Mascara = &model.Mascara{Tipo: model.MascaraPincel, Trazos: []model.Trazo{{Radio: 0.01, Dureza: 1, Puntos: []float64{0.1, 0.1}}}}
	x = aPintar(t, 'v', uno)
	x.e.taller.elegir(0)
	x.a.runaEditor('n')
	x.trazar(40, 30, 80, 30)
	x.quiereAviso("editor.layerIsLocked")
	if n := len(x.solo(api.PasoExposicion).Mascara.Trazos); n != 1 {
		t.Errorf("en la máscara quedan %d trazos", n)
	}
}

func TestElPincelDeDeshacer(t *testing.T) {
	x := aPintar(t, 'e', deAjuste())
	x.e.abierta = x.e.receta.Clonar()
	x.elegirEntre("editor.eraseUndo")
	x.trazar(40, 30, 80, 30)
	x.elegirDeLaLista("editor.undoTo", "editor.undoOpened")
	x.trazar(40, 60, 80, 60)
	// Guardar es lo que hay ahora, y no lo que hubiera al elegirlo.
	x.elegirDeLaLista("editor.undoTo", "editor.undoSaved")
	if x.e.fijada == nil {
		t.Fatal("al elegirla sin ninguna no se guarda la de ahora")
	}
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{pintadita()}})
	pulsarEditor(t, x.a, "editor.undoSaveNow")
	x.trazar(40, 90, 80, 90)
	if p := x.e.receta.Pasos; len(p) != 2 || p[1].Tipo != model.PasoAntes || len(p[1].Edicion) != 1 || p[1].Edicion[0].Tipo != model.PasoPintura {
		t.Errorf("volver a la guardada deja %+v", p)
	}
	x.trazar(40, 120, 80, 120) // y sigue siendo aquella, no la de ahora
	if p := x.e.receta.Pasos; len(p) != 2 || len(p[1].Mascara.Trazos) != 2 {
		t.Errorf("con otro trazo queda %+v", p)
	}
	x.a.deshacerEditor()
	x.a.deshacerEditor() // el trazo
	x.a.deshacerEditor() // y la receta que se puso
	p := x.e.receta.Pasos
	if len(p) != 3 || p[1].Tipo != model.PasoAntes || p[1].Edicion != nil || len(p[2].Edicion) != 1 || p[2].Edicion[0].Tipo != api.PasoExposicion {
		t.Errorf("volver a la original y a la que se abrió deja %+v", p)
	}
	if c := x.seVe(60, 30); c != (color.NRGBA{R: 100, G: 100, B: 100, A: 255}) {
		t.Errorf("donde se vuelve a la original se ve %v", c)
	}
}

func TestLoQueNoCabeNoSeDeja(t *testing.T) {
	dentro := []api.PasoReceta{deAjuste()}
	for range 3 {
		dentro = []api.PasoReceta{{Tipo: model.PasoAntes, Edicion: dentro, Params: map[string]float64{"opacidad": 0.5}}}
	}
	x := aPintar(t, 'e', dentro...)
	x.e.abierta = x.e.receta.Clonar()
	x.elegirEntre("editor.eraseUndo")
	x.elegirDeLaLista("editor.undoTo", "editor.undoOpened")
	x.trazar(40, 30, 80, 30)
	x.quiereAviso("editor.tooManyPoints")
	x.solo(model.PasoAntes)
}

// conCuadro es gris, con un cuadro rojo de (100, 100) a (300, 200).
func conCuadro(a *App) {
	m := lisa(400, 300, color.NRGBA{R: 100, G: 100, B: 100, A: 255})
	for y := 100; y < 200; y++ {
		for x := 100; x < 300; x++ {
			m.SetNRGBA(x, y, color.NRGBA{R: 204, G: 51, B: 51, A: 255})
		}
	}
	ponerFoto(a, m)
}

// acabarDeMirar espera a que se haya hecho lo que se hace aparte.
func (x *seleccionando) acabarDeMirar() {
	x.t.Helper()
	esperar(x.t, "sigue mirando la foto", func() bool { return !x.e.taller.pintura.haciendo })
}

func TestElBoteRellenaLoQueSeParece(t *testing.T) {
	x := aPintar(t, 'g')
	conCuadro(x.a)
	if !x.lee("editor.bucketHint") {
		t.Error("no dice cómo se rellena")
	}
	if x.lee("editor.brushSize") {
		t.Error("el bote tiene tamaño de pincel")
	}
	extremos := func(z model.Trazo) (de, a float64) {
		de, a = math.Inf(1), math.Inf(-1)
		for i := 0; i < len(z.Puntos); i += 2 {
			de, a = min(de, z.Puntos[i]), max(a, z.Puntos[i])
		}
		return de, a
	}
	x.tocar(punto{0.5, 0.5})
	x.acabarDeMirar()
	z := x.solo(model.PasoPintura).Trazos[0]
	if de, a := extremos(z); !z.EsZona() || z.Params["r"] != 0.85 || !casi(de, 0.25) || !casi(a, 0.75) {
		t.Fatalf("de %v a %v: %+v", de, a, z)
	}
	x.trazar(200, 150, 390, 150)
	x.acabarDeMirar()
	todos := x.solo(model.PasoPintura).Trazos
	if len(todos) != 2 {
		t.Fatalf("arrastrar deja %d rellenos", len(todos)-1)
	}
	if de, a := extremos(todos[1]); de > 0.01 || a < 0.99 {
		t.Errorf("con toda la tolerancia va de %v a %v", de, a)
	}
	// Si mientras tanto se hace otra cosa, ya no cuenta.
	q := &x.e.taller.pintura
	q.haciendo = true
	x.tocar(punto{0.5, 0.5})
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{deAjuste()}})
	q.haciendo = false
	x.e.taller.loUltimo(q.falta)
	x.acabarDeMirar()
	x.solo(api.PasoExposicion)
}

func TestAltCogeElColor(t *testing.T) {
	x := aPintar(t, 'b')
	conCuadro(x.a)
	x.alt = true
	x.tocar(punto{0.5, 0.5})
	x.alt = false
	x.acabarDeMirar()
	if c := x.e.taller.color; !casi(c[0], 0.8) || !casi(c[1], 0.2) || len(x.e.receta.Pasos) != 0 {
		t.Fatalf("coge %v y deja %+v", c, x.e.receta.Pasos)
	}
	x.a.runaEditor('x')
	if x.e.taller.color != [3]float64{1, 1, 1} || !casi(x.e.taller.pintura.otro[0], 0.8) {
		t.Errorf("al cambiarlos quedan %v y %v", x.e.taller.color, x.e.taller.pintura.otro)
	}
	pulsarEditor(t, x.a, "editor.colorSwap")
	if !casi(x.e.taller.color[0], 0.8) {
		t.Errorf("su botón los deja en %v y %v", x.e.taller.color, x.e.taller.pintura.otro)
	}
	// Lo que se transparenta no cuenta, y donde no hay nada no hay color.
	m := image.NewNRGBA(image.Rect(0, 0, 9, 3))
	m.SetNRGBA(4, 1, color.NRGBA{R: 255, G: 51, A: 40})
	if c, hay := colorVisto(m, punto{0.5, 0.5}); !hay || c != [3]float64{1, 0.2, 0} {
		t.Errorf("medio transparente se lee %v", c)
	}
	if _, hay := colorVisto(m, punto{0, 0}); hay {
		t.Error("de donde no hay nada sale un color")
	}
}

func TestPintandoPixelesAltBorra(t *testing.T) {
	x := aPintar(t, 'v', pintadita())
	x.e.taller.elegir(0)
	x.a.runaEditor('b')
	x.elegirEntre("editor.paintPixels")
	x.alt = true
	x.trazar(40, 30, 80, 30)
	p := x.solo(model.PasoPintura)
	if len(p.Trazos) != 2 || !p.Trazos[1].Borrar || len(p.Puntas) != 1 ||
		!reflect.DeepEqual(p.Puntas[0].Params, map[string]float64{"pixel": 1, "cuadrada": 1}) {
		t.Errorf("deja %+v con %+v", p.Trazos, p.Puntas)
	}
}

func TestLasCifrasYLasFlechasAlPintar(t *testing.T) {
	x := aPintar(t, 'b')
	x.tecla(fyne.Key4)
	x.mayus = true
	x.tecla(fyne.Key5)
	x.mayus = false
	x.tecla(fyne.KeyLeft)
	x.mayus = true
	x.tecla(fyne.KeyRight)
	x.mayus = false
	if op := x.e.taller.pintura.op[herramientaPintar]; op["opacidad"] != 0.4 || op["flujo"] != 0.5 || op["giro"] != -14 {
		t.Errorf("queda %+v", op)
	}
	if v := x.valorDe("editor.opacity"); v != 0.4 {
		t.Errorf("el mando dice %v", v)
	}
	// El bote no tiene flujo, y sus cifras no son de otra.
	x.a.runaEditor('g')
	x.mayus = true
	if x.e.taller.cifra(3) {
		t.Error("el bote tiene flujo")
	}
	x.mayus = false

	var c cifras
	ya := time.Now()
	for i, g := range []struct {
		que string
		n   int
		ms  int
		va  float64
	}{
		{"a", 4, 1000, 0.4},
		{"a", 5, 1400, 0.45},
		{"a", 7, 1600, 0.7},
		{"a", 0, 5000, 1},
		{"b", 5, 5100, 0.5},
		{"b", 0, 9000, 1},
		{"b", 5, 9100, 0.05},
		{"b", 0, 20000, 1},
		{"b", 0, 20100, 0.01},
	} {
		if v := c.valor(g.que, g.n, ya.Add(time.Duration(g.ms)*time.Millisecond)); v != g.va {
			t.Errorf("%d: vale %v, y no %v", i, v, g.va)
		}
	}
}

func TestMoviendoLasCifrasSonDeLaCapa(t *testing.T) {
	x := aPintar(t, 'v', deAjuste(), pintadita())
	x.tecla(fyne.Key3)
	x.e.taller.elegir(0)
	x.tecla(fyne.Key3)
	if p := x.e.receta.Pasos; p[0].Params["opacidad"] != 0.3 {
		t.Errorf("queda en %v", p[0].Params["opacidad"])
	}
}

func TestCogerUnPincel(t *testing.T) {
	x := aPintar(t, 'b')
	x.e.taller.pintura.op[herramientaPintar]["giro"] = 30
	x.e.taller.ajustar(func() { x.e.taller.pliegue[deHerramienta+"editor.brushes"] = true })
	x.opcion("editor.tipAirbrush")
	x.trazar(40, 30, 80, 30)
	p := x.solo(model.PasoPintura)
	if z := p.Trazos[0]; z.Radio != 0.05 || z.Dureza != 0 || z.Punta != 1 || len(z.Canales) != 0 {
		t.Errorf("el trazo es %+v", z)
	}
	if !reflect.DeepEqual(p.Puntas[0].Params, map[string]float64{"flujo": 0.12, "separa": 0.06}) {
		t.Errorf("la punta es %+v", p.Puntas[0])
	}
	// Al estrenar una capa, los grupos de la herramienta se quedan como estaban.
	x.a.runaEditor('b')
	if !x.lee("editor.brushGroup") {
		t.Error("se ha plegado la biblioteca")
	}
	// Las muestras se pintan aparte, y son de otro color en el que está puesto.
	esperar(t, "no pinta las muestras", func() bool {
		for _, m := range x.e.taller.pintura.muestras {
			if m == nil {
				return false
			}
		}
		return len(x.e.taller.pintura.muestras) > 0
	})
	x.elegirDeLaLista("editor.brushGroup", "editor.tipPencils")
	if x.lee("editor.tipAirbrush") || x.e.taller.pintura.cogidos[herramientaPintar].id != "aerografo" {
		t.Error("cambiar de clase cambia el pincel, o no la enseña")
	}
}

func TestLaSimetriaVaConElTrazo(t *testing.T) {
	x := aPintar(t, 'b')
	x.e.taller.ajustar(func() { x.e.taller.conOpciones(map[string]float64{"simetria": 3}) })
	s := x.e.lienzo.sobre
	if len(s.Lineas) != 3 || len(s.Asas) != 2 || !casi(s.Asas[0].En[0], 0.5) || !casi(s.Lineas[0][0][1], 0) || !casi(s.Lineas[0][1][1], 1) {
		t.Fatalf("se dibuja %+v", s)
	}
	x.trazar(200, 150, 150, 100, 100, 75)
	if len(x.e.receta.Pasos) != 0 {
		t.Fatal("llevar los ejes pinta")
	}
	giro := x.e.lienzo.sobre.Asas[1].En
	x.trazar(giro[0]*400, giro[1]*300, 150, 100, 160, 75)
	x.trazar(40, 30, 80, 30)
	z := x.solo(model.PasoPintura).Trazos[0]
	if z.Params["simetria"] != 3 || !casi(z.Params["sx"], 0.25) || !casi(z.Params["sy"], 0.25) || z.Params["sangulo"] != -90 {
		t.Errorf("el trazo lleva %v", z.Params)
	}
	// El asa de girar va por donde hay más sitio, y ahí también se gira.
	x.e.taller.ajustar(func() { x.e.taller.conOpciones(map[string]float64{"sy": 0.9, "sangulo": 0}) })
	if giro = x.e.lienzo.sobre.Asas[1].En; giro[1] > 0.8 {
		t.Errorf("abajo del todo, el asa está en %v", giro)
	}
	x.trazar(giro[0]*400, giro[1]*300, 150, 250, 220, 150)
	if g := x.e.taller.pintura.op[herramientaPintar]["sangulo"]; g != 45 {
		t.Errorf("girado a %v", g)
	}
	x.e.taller.ajustar(func() { x.e.taller.conOpciones(map[string]float64{"fija": 1}) })
	if s := x.e.lienzo.sobre; len(s.Asas) != 0 || len(s.Lineas) != 3 {
		t.Errorf("fijos, se dibuja %+v", s)
	}
}

func TestLaCuerdaTiraDelPincel(t *testing.T) {
	x := aPintar(t, 'b')
	x.e.taller.ajustar(func() { x.e.taller.pliegue[deHerramienta+"editor.stabilizer"] = true })
	x.elegirEntre("editor.stabRope")
	x.e.taller.ajustar(func() { x.e.taller.conOpciones(map[string]float64{"cuanto": 1}) })
	x.llevar(40, 30, 90, 30, 140, 30)
	if s := x.e.lienzo.sobre.Lineas; len(s) != 1 || !casi(s[0][0][0], 0.35) || !casi(s[0][1][0], 0.25) {
		t.Errorf("de la mano al pincel va %v", s)
	}
	x.e.lienzo.DragEnd()
	if s := x.e.lienzo.sobre.Lineas; len(s) != 0 {
		t.Errorf("al soltar queda %v", s)
	}
	z := x.solo(model.PasoPintura).Trazos[0].Camino()
	if n := len(z); !casi(z[0], 0.1) || !casi(z[n-2], 0.25) {
		t.Errorf("pinta por %v", z)
	}
}

func TestCtrlYAltCambianElPincel(t *testing.T) {
	x := aPintar(t, 'b')
	x.alt, conCtrl = true, func() bool { return true }
	x.llevar(100, 100, 150, 60)
	x.alt = false
	ancho, alto := x.e.lienzo.medida()
	radio, dureza := 0.03*math.Exp(ancho/8/150), min(1, 0.4+alto*40/300/200)
	if q := x.e.taller; math.Abs(q.radio-radio) > 0.002 || math.Abs(q.dureza-dureza) > 0.02 || len(x.e.receta.Pasos) != 0 {
		t.Errorf("queda en %v y %v, y no en %v y %v, con %+v", q.radio, q.dureza, radio, dureza, x.e.receta.Pasos)
	}
	x.e.lienzo.DragEnd()
}

func TestElPincelDeAjusteSigueComoSiempre(t *testing.T) {
	x := aPintar(t, 'n')
	x.trazar(40, 30, 80, 30)
	x.tecla(fyne.Key5)
	x.trazar(40, 60, 80, 60)
	x.e.taller.ajustar(func() { x.e.taller.borrar = true })
	x.trazar(40, 90, 80, 90)
	z := x.solo(api.PasoExposicion).Mascara.Trazos
	if len(z) != 3 || len(z[0].Params) != 0 || z[0].Linea != nil || len(z[0].Puntos) != 4 {
		t.Fatalf("sin tocar nada deja %+v", z)
	}
	for i := 1; i < 3; i++ {
		if !reflect.DeepEqual(z[i].Params, map[string]float64{"opacidad": 0.5}) || z[i].Linea == nil || z[i].Borrar != (i == 2) {
			t.Errorf("a la mitad deja %+v", z[i])
		}
	}
}

// TestLosModosDePintarSonLosDelNucleo: lo que dice el catálogo, que sale de la web, y lo que hace Go.
func TestLosModosDePintarSonLosDelNucleo(t *testing.T) {
	usos := catalogo().Pintar.Usos
	for h, quiere := range map[string]int{herramientaPintar: 4, herramientaBorrar: 4, herramientaBote: 1, herramientaPincel: 1} {
		if len(usos[h]) != quiere {
			t.Errorf("%q tiene %d modos, y no %d", h, len(usos[h]), quiere)
		}
		for _, u := range usos[h] {
			for _, g := range u.Grupos {
				for _, m := range g.Mandos {
					if _, hay := pintando.DeEntrada()[m.P]; m.P != "" && !hay {
						t.Errorf("%q: el núcleo no sabe de %q", h, m.P)
					}
				}
			}
		}
	}
	for _, c := range catalogo().Pintar.Clases {
		for _, p := range c.Pinceles {
			r := model.Receta{Version: 1, Pasos: []model.Paso{{
				Tipo: model.PasoPintura, Puntas: []model.Punta{p.Punta},
				Trazos: []model.Trazo{{Radio: p.Radio, Dureza: p.Dureza, Puntos: []float64{0.5, 0.5}, Punta: 1}},
			}}}
			if err := r.Valida(); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
}
