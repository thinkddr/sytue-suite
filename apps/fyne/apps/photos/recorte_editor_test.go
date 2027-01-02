// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/encuadrar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// Los mismos que `encuadre.test.tsx`. VISTOS EN ROJO (2026-12-29) quitando lo que vigilan.

// aEnmarcar es el editor con una foto que mide de verdad 8000×4000.
func aEnmarcar(t *testing.T) *conPinceles {
	t.Helper()
	x := &conPinceles{aSeleccionar(t), ""}
	x.e.real = image.Pt(8000, 4000)
	return x
}

func (x *conPinceles) campo(rotulo string) *ui.Entrada {
	x.t.Helper()
	return enEse(x, rotulo, func(c *ui.Entrada) bool { return c.Rotulo == x.a.v.Traduce(rotulo) })
}

// escribir lo teclea en ese campo y se queda en él.
func (x *conPinceles) escribir(rotulo, texto string) {
	x.t.Helper()
	x.campo(rotulo).PonerTexto(texto)
	x.calma()
}

// quiereMedidas mira lo que dicen los dos campos del tamaño.
func (x *conPinceles) quiereMedidas(ancho, alto string) {
	x.t.Helper()
	if a, b := x.campo("editor.width").Texto(), x.campo("editor.height").Texto(); a != ancho || b != alto {
		x.t.Fatalf("dice %s × %s, y no %s × %s", a, b, ancho, alto)
	}
}

func (x *conPinceles) inerte(clave string) bool {
	x.t.Helper()
	b, es := mandoCon(x.todo(), x.a.v.Traduce(clave)).(*ui.Boton)
	if !es {
		x.t.Fatalf("no hay botón %q", clave)
	}
	return b.Inerte
}

// quiereLaFoto mira lo que mide con lo que se le ha hecho, y que la receta se pueda guardar.
func (x *conPinceles) quiereLaFoto(ancho, alto int) {
	x.t.Helper()
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		x.t.Fatal(err)
	}
	if m := x.e.mide(); m != image.Pt(ancho, alto) {
		x.t.Fatalf("mide %v, y no %d×%d: %+v", m, ancho, alto, x.e.receta.Pasos)
	}
}

func (x *conPinceles) quiereMarco(que string, m Marco) {
	x.t.Helper()
	hay := x.e.lienzo.Marco
	if hay == nil || max(math.Abs(hay.X-m.X), math.Abs(hay.Y-m.Y), math.Abs(hay.W-m.W), math.Abs(hay.H-m.H)) > 0.003 {
		x.t.Fatalf("%s: el marco es %+v, y no %+v", que, hay, m)
	}
}

func (x *conPinceles) deTamanyo() map[string]float64 {
	x.t.Helper()
	i := slices.IndexFunc(x.e.receta.Pasos, func(p api.PasoReceta) bool { return p.Tipo == model.PasoTamanyo })
	if i < 0 {
		x.t.Fatalf("no cambia de tamaño: %+v", x.e.receta.Pasos)
	}
	return x.e.receta.Pasos[i].Params
}

// TestGirarYVoltearSeDeshacenDeUnoEnUno: dos cuartos de vuelta son un solo paso y dos cambios.
func TestGirarYVoltearSeDeshacenDeUnoEnUno(t *testing.T) {
	x := aEnmarcar(t)
	grados := func() float64 { return x.solo(api.PasoGiro).Params["grados"] }
	x.pulsar("editor.rotateLeft")
	if grados() != 270 {
		t.Fatalf("a la izquierda gira %v", grados())
	}
	x.a.runaEditor('r')
	x.a.runaEditor('r')
	if grados() != 90 {
		t.Fatalf("y luego dos a la derecha, %v", grados())
	}
	x.quiereLaFoto(4000, 8000)
	x.pulsar("editor.rotate")
	x.a.deshacerEditor()
	if grados() != 90 {
		t.Fatalf("se deshacen los dos giros de una vez: %v", grados())
	}
	x.a.runaEditor('R')
	x.pulsar("editor.flipH")
	x.pulsar("editor.flipV")
	x.pulsar("editor.flipH")
	if p := x.e.receta.Pasos; len(p) != 3 || p[1].Eje != "v" {
		t.Fatalf("voltear deja %+v", p)
	}
}

// TestElTamanyoDeLaImagen: con su proporción, se deshace de una vez, y nada que cambiar es nada que
// aplicar.
func TestElTamanyoDeLaImagen(t *testing.T) {
	x := aEnmarcar(t)
	x.pulsar("editor.imageSize")
	x.quiereMedidas("8000", "4000")
	if !x.inerte("editor.apply") {
		t.Fatal("aplica sin haber cambiado nada")
	}
	x.escribir("editor.width", "1000")
	x.quiereMedidas("1000", "500")
	x.pulsar("editor.keepRatio")
	x.escribir("editor.height", "600")
	x.quiereMedidas("1000", "600")
	x.pulsar("editor.keepRatio")
	x.elegir("editor.unit", "%")
	x.quiereMedidas("12.5", "15")
	x.escribir("editor.height", "25")
	x.quiereMedidas("25", "25")
	x.elegir("editor.resampleMethod", "editor.resBicubic")
	x.pulsar("editor.apply")
	x.quiereLaFoto(2000, 1000)
	if p := x.deTamanyo(); p["modo"] != 2 || p["ppp"] != 0 || x.e.taller.tamanyos != nil {
		t.Fatalf("deja %v", p)
	}
	x.a.deshacerEditor()
	x.quiereLaFoto(8000, 4000)
	for id := range x.e.taller.vivos {
		if strings.HasPrefix(id, deTamanyo) {
			t.Errorf("al cerrarlo se queda %q", id)
		}
	}
}

// TestSinTocarLosPixelesCambiaElPapel: la medida es de lo que se imprime, y los puntos por pulgada, lo
// que cambia.
func TestSinTocarLosPixelesCambiaElPapel(t *testing.T) {
	x := aEnmarcar(t)
	x.pulsar("editor.imageSize")
	x.escribir("editor.width", "10")
	x.pulsar("editor.resample")
	if s := x.selector("editor.unit"); !slices.Equal(s.Opciones, []string{"mm", "cm", "in"}) || !x.lee2("editor.resampleHint") {
		t.Fatalf("sin tocarlos se mide en %q", s.Opciones)
	}
	x.quiereMedidas("67.73", "33.87") // los de la foto, y no los diez escritos antes
	x.elegir("editor.unit", "in")
	x.escribir("editor.height", "10")
	if s := x.campo("editor.resolution").Texto(); s != "400" {
		t.Fatalf("cuatro mil píxeles en diez pulgadas son %s por pulgada", s)
	}
	x.quiereMedidas("20", "10")
	x.pulsar("editor.apply")
	x.quiereLaFoto(8000, 4000)
	if p := x.deTamanyo(); p["ppp"] != 400 {
		t.Fatalf("deja %v", p)
	}
	// Ya los dice la foto: repetirlos no es cambiar nada.
	x.pulsar("editor.imageSize")
	if x.campo("editor.resolution").Texto() != "400" || !x.inerte("editor.apply") {
		t.Fatal("no empieza por los que tiene")
	}
	// Con los píxeles cambiando, otra resolución de la misma hoja son otros píxeles.
	x.elegir("editor.unit", "cm")
	x.escribir("editor.resolution", "100")
	x.pulsar("editor.apply")
	x.quiereLaFoto(2000, 1000)
	if p := x.deTamanyo(); p["ppp"] != 100 {
		t.Fatalf("deja %v", p)
	}
}

// lee2 busca un texto en lo que hay a la vista, diálogo incluido.
func (x *conPinceles) lee2(clave string) bool { return seLee(x.todo(), x.a.v.Traduce(clave)) }

// TestUnDibujoCrecePorVecesEnteras, y lo que no cabe lo dice y no se aplica.
func TestUnDibujoCrecePorVecesEnteras(t *testing.T) {
	x := aEnmarcar(t)
	x.e.real = image.Pt(1000, 500)
	x.pulsar("editor.imageSize")
	x.elegir("editor.resampleMethod", "editor.resXbr")
	x.quiereMedidas("2000", "1000")
	x.pulsar("× 3")
	x.elegir("editor.resampleMethod", "editor.resEpx") // vuelve a empezar por el doble
	x.quiereMedidas("2000", "1000")
	x.pulsar("× 4")
	x.pulsar("editor.apply")
	x.quiereLaFoto(4000, 2000)
	if p := x.deTamanyo(); p["modo"] != model.RemuestreoEPX {
		t.Fatalf("deja %v", p)
	}
	x.pulsar("editor.imageSize")
	x.elegir("editor.resampleMethod", "editor.resXbr")
	x.pulsar("× 4")
	if !x.inerte("editor.apply") || !seLee(x.todo(), noCabe(x.a.v).AccessibilityLabel()) {
		t.Fatal("16000×8000 no cabe, y no lo dice")
	}
	x.elegir("editor.resampleMethod", "editor.resLanczos") // y de dibujo a foto, los que había
	x.quiereMedidas("4000", "2000")
	x.pulsar("editor.cropCancel")
	x.quiereLaFoto(4000, 2000)
}

// TestElTamanyoDelLienzo: crece desde donde se ancla, con lo nuevo de un color, y Intro lo aplica.
func TestElTamanyoDelLienzo(t *testing.T) {
	x := aEnmarcar(t)
	x.e.real = image.Pt(1000, 500)
	x.pulsar("editor.canvasSize")
	if x.lee2("editor.newArea") {
		t.Fatal("sin crecer no hay zona nueva")
	}
	x.escribir("editor.width", "1500")
	if !x.lee2("editor.newArea") {
		t.Fatal("creciendo solo a lo ancho ya la hay")
	}
	x.escribir("editor.height", "1000")
	x.pulsar("editor.anchorNE")
	x.pulsar("editor.newAreaColor")
	x.campo("editor.color").PonerTexto("#ff0000")
	if !x.campo("editor.width").AlTeclear(&fyne.KeyEvent{Name: fyne.KeyReturn}) {
		t.Fatal("Intro no hace nada")
	}
	x.quiereLaFoto(1500, 1000)
	p := x.solo(model.PasoLienzo).Params
	if p["x"] != -0.5 || p["y"] != 0 || p["ancho"] != 1.5 || p["alto"] != 2 || p["r"] != 1 || p["g"] != 0 || p["b"] != 0 {
		t.Fatalf("queda %v", p)
	}
	// Encoger el lienzo no tiene zona nueva que pintar.
	x.pulsar("editor.canvasSize")
	x.escribir("editor.height", "500")
	if x.lee2("editor.newArea") {
		t.Fatal("al encoger no hay zona nueva")
	}
}

// TestLoRecortadoSeVuelveAEnsenar, y lo transparente de alrededor se quita.
func TestLoRecortadoSeVuelveAEnsenar(t *testing.T) {
	x := aEnmarcar(t)
	if !x.inerte("editor.revealAll") {
		t.Fatal("no hay nada recortado que enseñar")
	}
	x.pulsar("editor.trimCanvas")
	x.quiereAviso("editor.trimNothing")
	x.a.enmarcar(encuadrar.Ventana(model.Receta(x.e.receta), x.e.real, image.Rect(-200, 0, 8000, 4400), nil))
	x.quiereLaFoto(8200, 4400)
	x.pulsar("editor.trimCanvas")
	x.quiereLaFoto(8000, 4000)
	x.a.enmarcar(encuadrar.Ventana(model.Receta(x.e.receta), x.e.real, image.Rect(0, 0, 100, 100), nil))
	x.quiereLaFoto(100, 100)
	x.a.enmarcar(encuadrar.Ventana(model.Receta(x.e.receta), x.e.real, image.Rect(0, 0, 50, 50), nil))
	x.a.deshacerEditor() // en la receta son un solo recorte, y dos cambios
	x.quiereLaFoto(100, 100)
	x.pulsar("editor.revealAll")
	x.quiereLaFoto(8000, 4000)
}

// TestLoQueNoCabeNoSePone: el núcleo no puede, se dice y la foto se queda como estaba.
func TestLoQueNoCabeNoSePone(t *testing.T) {
	x := aEnmarcar(t)
	r := model.Receta(api.RecetaVacia())
	for range 257 {
		r.Pasos = append(r.Pasos, model.Paso{Tipo: model.PasoEspejo, Eje: "h"})
	}
	x.a.enmarcar(r)
	x.quiereAviso("editor.engineFailed")
	x.quiereLaFoto(8000, 4000)
}

// TestLaSeleccionVaConElMarco: la que tiene la forma de una capa se mide en él, y se deshace con él.
func TestLaSeleccionVaConElMarco(t *testing.T) {
	x := aEnmarcar(t)
	forma := model.Paso{Tipo: model.PasoForma, Params: map[string]float64{
		"figura": 0, "x": 0.25, "y": 0.5, "ancho": 0.1, "alto": 0.2, "r": 0, "g": 0, "b": 0,
	}}
	x.e.taller.seleccionar(&model.Mascara{Tipo: model.MascaraSilueta, Pasos: []model.Paso{forma}}, "")
	donde := func() float64 { return x.e.seleccionada().Pasos[0].Params["x"] }
	// Al recortar la mitad izquierda, lo que estaba a un cuarto queda a la mitad.
	x.a.enmarcar(encuadrar.Ventana(model.Receta(x.e.receta), x.e.real, image.Rect(0, 0, 4000, 4000), nil))
	if v := donde(); v != 0.5 {
		t.Fatalf("la selección se queda en %v", v)
	}
	x.a.deshacerEditor()
	if len(x.e.receta.Pasos) != 0 || donde() != 0.25 {
		t.Fatalf("deshacer deja %+v", x.e.receta)
	}
}

// TestSeEnderezaTrazandoUnaLinea sobre lo que tiene que quedar recto; un toque no dice hacia dónde.
func TestSeEnderezaTrazandoUnaLinea(t *testing.T) {
	x := aEnmarcar(t)
	x.a.alternarRecorte()
	x.pulsar("editor.straightenLine")
	if x.e.recortando || !x.lee("editor.straightenHint") {
		t.Fatal("trazar la línea va sola, y dice qué hacer")
	}
	x.tocar(punto{0.5, 0.5})
	x.arrastrar(punto{0.5, 0.5}, punto{0.505, 0.5})
	if len(x.e.receta.Pasos) != 0 || !x.e.taller.nivel {
		t.Fatalf("una línea de nada endereza %+v", x.e.receta.Pasos)
	}
	// En la foto baja 1 por cada 10: se gira para el otro lado.
	x.arrastrar(punto{0.1, 0.5}, punto{0.3, 0.52}, punto{0.6, 0.6})
	quiero := math.Floor(-10*math.Atan2(0.1*4000, 0.5*8000)*180/math.Pi+0.5) / 10
	if g := x.solo(api.PasoEnderezar).Params["grados"]; g != quiero || x.e.taller.nivel || x.lee("editor.straightenHint") {
		t.Fatalf("endereza %v, y no %v", g, quiero)
	}
	x.pulsar("editor.straightenLine")
	x.a.teclaEditor(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if x.a.ed == nil || x.e.taller.nivel {
		t.Fatal("Escape deja la línea, y no el editor")
	}
}

// TestElRecorteSeSaleDeLaFoto: lo que asoma es lienzo nuevo, y al dejar de salirse se vuelve a meter.
func TestElRecorteSeSaleDeLaFoto(t *testing.T) {
	x := aEnmarcar(t)
	x.a.runaEditor('c')
	x.pulsar("editor.cropOutside")
	x.e.taller.dejarMarco(x.e, Marco{X: -0.25, Y: 0, W: 0.5, H: 1})
	x.quiereMarco("saliéndose", Marco{X: -0.25, Y: 0, W: 0.5, H: 1})
	x.quiereMedidas("4000", "4000")
	x.pulsar("editor.cropOutside")
	x.quiereMarco("al dejar de salirse", Marco{X: 0, Y: 0, W: 0.25, H: 1})
	x.pulsar("editor.cropOutside")
	x.e.taller.dejarMarco(x.e, Marco{X: -0.25, Y: 0, W: 0.5, H: 1})
	x.pulsar("editor.cropApply")
	x.quiereLaFoto(4000, 4000)
	if p := x.solo(model.PasoLienzo).Params; p["x"] != -0.25 || p["ancho"] != 0.5 {
		t.Fatalf("queda %v", p)
	}
	x.a.deshacerEditor()
	if len(x.e.receta.Pasos) != 0 {
		t.Fatalf("no se deshace de una vez: %+v", x.e.receta.Pasos)
	}
}

// TestRecortarAUnaMedida: escribir un lado mueve el marco; fijando la medida, la forma es la suya y la
// foto sale con esos píxeles.
func TestRecortarAUnaMedida(t *testing.T) {
	x := aEnmarcar(t)
	x.a.runaEditor('c')
	if !x.inerte("editor.cropApply") {
		t.Fatal("el marco entero no recorta nada")
	}
	x.escribir("editor.width", "4000")
	x.quiereMarco("con el ancho escrito", Marco{X: 0.25, Y: 0, W: 0.5, H: 1})
	x.escribir("editor.height", "2000")
	x.quiereMarco("y el alto", Marco{X: 0.25, Y: 0.25, W: 0.5, H: 0.5})
	x.pulsar("editor.cropResample")
	x.elegir("editor.unit", "in")
	x.escribir("editor.width", "5")
	x.escribir("editor.height", "5")
	x.quiereMarco("cuadrado, sin moverse de su sitio", Marco{X: 0.375, Y: 0.25, W: 0.25, H: 0.5})
	x.pulsar("editor.cropApply")
	x.quiereLaFoto(1500, 1500)
	if p := x.deTamanyo(); p["ppp"] != 300 || p["modo"] != model.RemuestreoLanczos {
		t.Fatalf("deja %v", p)
	}
	x.a.deshacerEditor()
	x.quiereLaFoto(8000, 4000)
	x.a.runaEditor('c') // la medida se conserva para la siguiente
	if x.e.recorte.medida != image.Pt(1500, 1500) || x.inerte("editor.cropApply") {
		t.Fatalf("empieza con %+v", x.e.recorte)
	}
	x.elegir("editor.unit", "px")
	x.escribir("editor.width", "16000")
	x.escribir("editor.height", "16000")
	if !x.inerte("editor.cropApply") || !seLee(x.todo(), noCabe(x.a.v).AccessibilityLabel()) {
		t.Fatal("no cabe, y no lo dice")
	}
	// Con su misma forma no se corta nada, y aun así cambia de tamaño.
	x.escribir("editor.width", "4000")
	x.escribir("editor.height", "2000")
	x.pulsar("editor.cropApply")
	x.quiereLaFoto(4000, 2000)
}

// TestLasProporcionesDelRecorte: la de la foto, una propia y dándole la vuelta.
func TestLasProporcionesDelRecorte(t *testing.T) {
	x := aEnmarcar(t)
	x.a.runaEditor('c')
	x.e.taller.dejarMarco(x.e, Marco{X: 0, Y: 0, W: 0.5, H: 1})
	x.pulsar("editor.cropOriginal")
	x.quiereMarco("la de la foto", Marco{X: 0, Y: 0.25, W: 0.5, H: 0.5})
	x.pulsar("editor.cropSwap")
	x.quiereMarco("tumbada", Marco{X: 0.125, Y: 0, W: 0.25, H: 1})
	c := enEse(x, "la propia", func(c *ui.Entrada) bool { return c.Texto() == "4" })
	c.FocusGained()
	c.PonerTexto("2,5")
	if p := x.e.proporcion(); p != 2 || c.Texto() != "2,5" {
		t.Fatalf("5 : 2,5 es %v, y se queda escrito %q", p, c.Texto())
	}
	x.pulsar("editor.cropFree")
	x.e.taller.dejarMarco(x.e, Marco{X: 0.25, Y: 0, W: 0.5, H: 0.5})
	x.pulsar("editor.cropSwap")
	x.quiereMarco("sin proporción, lo ancho por lo alto", Marco{X: 0.375, Y: 0, W: 0.25, H: 1})
}

// TestLasGuiasYElMarcoDeLoSeleccionado: la «o» pasa de una guía a otra, y solo recortando.
func TestLasGuiasYElMarcoDeLoSeleccionado(t *testing.T) {
	x := aEnmarcar(t)
	x.marcar()
	x.a.runaEditor('c')
	for _, guia := range append(slices.Clone(encuadrar.Guias[1:]), encuadrar.Guias[0]) {
		x.a.runaEditor('o')
		if s := x.selector("editor.cropGuides"); x.e.lienzo.Guia != guia || encuadrar.Guias[s.Elegida] != guia {
			t.Fatalf("la siguiente es %q, y no %q", x.e.lienzo.Guia, guia)
		}
	}
	x.elegir("editor.cropGuides", "editor.guideSpiral")
	if x.e.lienzo.Guia != "espiral" {
		t.Fatalf("elegirla deja %q", x.e.lienzo.Guia)
	}
	x.pulsar("1:1") // deja de mandar: lo seleccionado tiene la suya
	x.pulsar("editor.cropToSelection")
	x.quiereMarco("lo seleccionado", Marco{X: 0.1, Y: 0.1, W: 0.4, H: 0.4})
	if x.e.proporcion() != 0 || x.e.lienzo.Proporcion != 0 {
		t.Fatal("al estirarlo vuelve a ser cuadrado")
	}
	x.a.cancelarRecorte()
	x.e.taller.seleccionar(seleccion.Toda(), "")
}

// TestLasGuiasSeVenDentroDelMarco: claras sobre la foto, a los tercios de lo recortado, y ninguna si no
// se quieren.
func TestLasGuiasSeVenDentroDelMarco(t *testing.T) {
	x := aEnmarcar(t)
	r := test.WidgetRenderer(x.e.lienzo).(*lienzoEditorRenderer)
	claras := func() (n int) {
		m := r.dibujarGuias(300, 300)
		for i := range 300 {
			if c := color.NRGBAModel.Convert(m.At(i, 150)).(color.NRGBA); c.R > 80 {
				n++
				if d := min(math.Abs(float64(i)-100), math.Abs(float64(i)-200)); d > 2 {
					t.Errorf("hay una línea en %d", i)
				}
			}
		}
		return n
	}
	x.a.runaEditor('c')
	x.e.taller.dejarMarco(x.e, Marco{X: 0.25, Y: 0.25, W: 0.5, H: 0.5})
	if claras() < 2 {
		t.Error("no se ven los tercios")
	}
	if g, m := r.guias, r.borde; math.Abs(float64(g.Position().X-m.Position().X)) > 2 || math.Abs(float64(g.Size().Height-m.Size().Height)) > 2 {
		t.Errorf("las guías van en %v %v y el marco en %v %v", g.Position(), g.Size(), m.Position(), m.Size())
	}
	x.elegir("editor.cropGuides", "editor.guideNone")
	if claras() != 0 {
		t.Error("siguen ahí")
	}
}
