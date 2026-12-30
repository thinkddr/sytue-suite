// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// Lo mismo que `editor-figuras.test.tsx`, con sus mismas cuentas y en el mismo orden, y lo que solo pasa aquí.

// figuraDe es una de las del catálogo, ya puesta en el medio y de medio marco.
func figuraDe(cual string, mas map[string]float64) api.PasoReceta {
	estilo := model.Paso{Params: map[string]float64{"tinta": 1}}
	if cual == formaLinea {
		estilo.Params = map[string]float64{"lineatinta": 1, "grosor": 0.005}
	}
	p := trazado.Nueva(formaLlamada(cual).paso(), estilo, nil)
	p.Params["x"], p.Params["y"], p.Params["ancho"] = 0.5, 0.5, 0.5
	maps.Copy(p.Params, mas)
	return p
}

func conFigura(t *testing.T, cual string, mas map[string]float64) *conPinceles {
	t.Helper()
	return &conPinceles{conForma(t, figuraDe(cual, mas)), ""}
}

// quiereFigura mira unos cuantos de los parámetros de esa capa.
func (x *conPinceles) quiereFigura(que string, n int, params map[string]float64) {
	x.t.Helper()
	if n >= len(x.e.receta.Pasos) {
		x.t.Fatalf("%s: hay %d capas", que, len(x.e.receta.Pasos))
	}
	hay := x.e.receta.Pasos[n].Params
	for p, v := range params {
		if math.Abs(hay[p]-v) > 2e-5 {
			x.t.Errorf("%s: %s es %v, y no %v", que, p, hay[p], v)
		}
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		x.t.Errorf("%s: %v", que, err)
	}
}

func (x *conPinceles) quiereElegida(que string, n int) {
	x.t.Helper()
	if x.e.capaElegida != n {
		x.t.Errorf("%s está elegida la %d, y no la %d", que, x.e.capaElegida, n)
	}
}

// seguir lleva el puntero de un sitio a otro sin soltarlo; barra y erre son lo que se tiene pulsado.
func (x *conPinceles) seguir(k fyne.KeyName, por ...float64) {
	p := &x.e.lienzo.andando
	p.barra, p.erre = k == fyne.KeySpace, k == fyne.KeyR
	x.llevar(por...)
	p.barra, p.erre = false, false
}

func (x *conPinceles) conControl(hace func()) {
	antes := conCtrl
	conCtrl = func() bool { return true }
	hace()
	conCtrl = antes
}

func (x *conPinceles) conMayus(hace func()) {
	x.mayus = true
	hace()
	x.mayus = false
}

// enPantalla es lo que hay de un punto a otro del marco, en puntos de la pantalla.
func (x *conPinceles) enPantalla(a, b punto) float64 {
	m, k := x.e.mide(), x.e.taller.escala()
	return math.Hypot((a[0]-b[0])*float64(m.X), (a[1]-b[1])*float64(m.Y)) * k
}

// escritoEn es un número como lo dice un campo.
func escritoEn(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// hayCampo dice si en lo que se ve hay uno en el que escribir que se llame así.
func (x *conPinceles) hayCampo(rotulo string) (hay bool) {
	recorrer(x.todo(), fyne.NewPos(0, 0), func(o fyne.CanvasObject, _ fyne.Position) {
		if c, es := o.(*ui.Entrada); es && c.Rotulo == rotulo {
			hay = true
		}
	})
	return hay
}

func TestUnaFormaSeDibujaYLaSiguienteSaleIgual(t *testing.T) {
	x := aMirar(t, 'u')
	x.pulsar("editor.star")
	x.trazar(100, 75, 150, 150, 200, 225)
	x.quiereElegida("al soltar", 0)
	x.mover("editor.starPoints", 7)
	// Un toque la suelta: los mandos son los de la próxima.
	tocarFoto(x.e.lienzo, enPuntos(10, 10))
	x.quiereElegida("al tocar fuera", -1)
	if v := x.deslizador("editor.starPoints").Valor; v != 7 {
		t.Errorf("la siguiente lleva %v puntas", v)
	}
	x.trazar(240, 75, 270, 100, 300, 135)
	tocarFoto(x.e.lienzo, enPuntos(10, 10))
	x.pulsar("editor.ellipse")
	x.trazar(240, 175, 270, 200, 300, 235)
	x.quiereFigura("la primera", 0, map[string]float64{"x": 0.375, "y": 0.5, "ancho": 0.25, "estirar": 1.5, "lados": 7})
	x.quiereFigura("la segunda", 1, map[string]float64{"x": 0.675, "lados": 7})
	if p := x.e.receta.Pasos[2]; p.Figura != model.FiguraElipse || p.Params["lados"] != 0 {
		t.Errorf("la elipse es %+v", p)
	}
	// Encima de la elegida también se dibuja, y no se la lleva.
	x.e.taller.elegir(0)
	l := x.e.lienzo
	l.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: l.desdeMarco(enPuntos(130, 100))}})
	if l.Cursor() != desktop.CrosshairCursor {
		t.Error("encima de la elegida, el cursor dice que se la lleva")
	}
	x.trazar(130, 100, 140, 110, 150, 120)
	x.quiereElegida("encima de otra", 1)
	x.quiereFigura("la de debajo", 0, map[string]float64{"x": 0.375, "y": 0.5})
	// Elegir otra cambia los mandos por los de la que se va a dibujar.
	x.pulsar("editor.ellipse")
	x.quiereElegida("al elegir cuál se dibuja", -1)
	if x.hayMando("editor.starPoints") {
		t.Error("una elipse no tiene puntas")
	}
}

func TestConSusTeclasSaleProporcionadaCentradaCorridaOGirada(t *testing.T) {
	x := aMirar(t, 'u')
	otra := func() { tocarFoto(x.e.lienzo, enPuntos(10, 10)) }
	x.conMayus(func() { x.trazar(100, 100, 130, 115, 160, 130) })
	otra()
	x.conControl(func() { x.trazar(200, 150, 220, 165, 240, 180) })
	otra()
	// Espacio la lleva sin cambiarle el tamaño, y al soltarlo se sigue estirando.
	x.llevar(100, 200, 140, 240)
	x.seguir(fyne.KeySpace, 140, 240, 180, 240)
	x.llevar(180, 240, 200, 240)
	x.e.lienzo.DragEnd()
	otra()
	// R la gira alrededor de donde empezó, y con Mayús, de quince en quince.
	x.llevar(200, 100, 260, 160)
	x.conMayus(func() { x.seguir(fyne.KeyR, 260, 160, 205, 190) })
	x.e.lienzo.DragEnd()
	x.quiereFigura("proporcionada", 0, map[string]float64{"ancho": 0.15, "x": 0.325, "estirar": 1})
	x.quiereFigura("desde el centro", 1, map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.2, "estirar": 0.75})
	x.quiereFigura("corrida", 2, map[string]float64{"x": 0.425, "ancho": 0.15, "angulo": 0})
	x.quiereFigura("girada", 3, map[string]float64{"angulo": 45, "ancho": 0.15})
	// Las letras son del gesto: la erre no pasa a ser la herramienta de rellenar, ni la uve la de mover.
	otra()
	x.llevar(100, 100, 160, 160)
	x.a.runaEditor('v')
	if x.e.taller.puesta != herramientaForma {
		t.Error("una letra a medio dibujar cambia de herramienta")
	}
	x.e.lienzo.DragEnd()
}

// lienzoConTeclas es la ventana de un escritorio, que oye las teclas cuando nadie tiene el foco.
type lienzoConTeclas struct {
	fyne.Canvas
	baja, sube func(*fyne.KeyEvent)
}

func (c *lienzoConTeclas) OnKeyDown() func(*fyne.KeyEvent)     { return c.baja }
func (c *lienzoConTeclas) SetOnKeyDown(f func(*fyne.KeyEvent)) { c.baja = f }
func (c *lienzoConTeclas) OnKeyUp() func(*fyne.KeyEvent)       { return c.sube }
func (c *lienzoConTeclas) SetOnKeyUp(f func(*fyne.KeyEvent))   { c.sube = f }

func TestLaErreYLaBarraSeOyenConElFocoEnLaFotoYSinFoco(t *testing.T) {
	x := aMirar(t, 'u')
	x.trazar(100, 100, 130, 130, 160, 160) // deja el foco en su marco
	m, p := x.e.lienzo.mando, &x.e.lienzo.andando
	if x.w.Canvas().Focused() != m {
		t.Fatal("al soltarla no se queda con el foco")
	}
	m.KeyDown(&fyne.KeyEvent{Name: fyne.KeyR})
	if !p.erre {
		t.Error("la erre no se oye con el foco en la foto")
	}
	m.KeyUp(&fyne.KeyEvent{Name: fyne.KeyR})
	if p.erre {
		t.Error("la erre no se suelta")
	}
	m.KeyDown(&fyne.KeyEvent{Name: fyne.KeyR})
	m.FocusLost()
	if p.erre {
		t.Error("perder el foco no suelta la erre")
	}
	c := &lienzoConTeclas{Canvas: x.w.Canvas()}
	x.e.taller.escucharTeclas(c)
	for k, si := range map[fyne.KeyName]*bool{fyne.KeyR: &p.erre, fyne.KeySpace: &p.barra} {
		c.baja(&fyne.KeyEvent{Name: k})
		if !*si {
			t.Errorf("sin foco, %s no se oye", k)
		}
		c.sube(&fyne.KeyEvent{Name: k})
		if *si {
			t.Errorf("sin foco, %s no se suelta", k)
		}
	}
}

func TestEscapeDejaLoQueHabiaYSinConservarlaNoQuedaElegida(t *testing.T) {
	x := aMirar(t, 'u')
	x.llevar(100, 100, 160, 160)
	if len(x.e.receta.Pasos) != 1 {
		t.Fatal("no se dibuja")
	}
	x.tecla(fyne.KeyEscape)
	x.llevar(160, 160, 200, 200)
	x.e.lienzo.DragEnd()
	if n := len(x.e.receta.Pasos); n != 0 || x.e.hechos() != 0 {
		t.Errorf("tras Escape hay %d capas y %d cambios", n, x.e.hechos())
	}
	if x.a.ed == nil {
		t.Fatal("Escape se va del editor")
	}
	x.pulsar("editor.shapeKeepSelected")
	x.trazar(100, 100, 130, 130, 160, 160)
	x.quiereElegida("sin conservarla", -1)
	if len(x.e.receta.Pasos) != 1 {
		t.Error("no se queda la forma")
	}
	// Uno que no llega a arrastrar no pone nada ni suelta la que había.
	x.e.taller.elegir(0)
	x.llevar(300, 200, 301, 201)
	if len(x.e.receta.Pasos) != 1 {
		t.Error("un temblor del pulso ya pone una forma")
	}
	x.tecla(fyne.KeyEscape)
	x.e.lienzo.DragEnd()
	x.quiereElegida("sin haber arrastrado", 0)
}

func TestElTamanyoExactoSeEscribe(t *testing.T) {
	x := aMirar(t, 'u')
	x.conControl(func() { tocarFoto(x.e.lienzo, enPuntos(100, 75)) })
	dice := func(rotulo, quiero string) {
		t.Helper()
		if c := enEse(x, rotulo, func(c *ui.Entrada) bool { return c.Rotulo == rotulo }); c.Texto() != quiero {
			t.Errorf("%s dice %q, y no %q", rotulo, c.Texto(), quiero)
		}
	}
	hay := x.e.mide()
	ancho, alto := float64(hay.X), float64(hay.Y)
	dice("Posición horizontal (px)", escritoEn(ancho/4))
	dice("Ancho (px)", escritoEn(alto/4))
	x.escribirEn("Ancho (px)", escritoEn(ancho/2))
	x.escribirEn("Alto (px)", escritoEn(alto/2))
	x.pulsar("editor.apply")
	x.quiereFigura("con sus medidas", 0, map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.5, "estirar": alto / ancho})
	x.quiereElegida("recién puesta", 0)
	if x.e.taller.figuras.midiendo != nil {
		t.Error("el diálogo sigue abierto")
	}
	// De un código solo se dice el lado, y de una nueva, desde el medio.
	tocarFoto(x.e.lienzo, enPuntos(10, 10))
	x.pulsar("editor.shapeExact")
	dice("Ancho (px)", escritoEn(alto/4))
	dice("Posición horizontal (px)", escritoEn(ancho/2-alto/8))
	x.pulsar("editor.cropCancel")
	x.pulsar("editor.qrCode")
	x.pulsar("editor.shapeExact")
	if x.e.taller.figuras.midiendo == nil || x.hayCampo("Alto (px)") {
		t.Error("de un código se pregunta el alto")
	}
	x.escribirEn("Ancho (px)", escritoEn(ancho/4))
	x.pulsar("editor.apply")
	x.quiereFigura("el código", 1, map[string]float64{"ancho": 0.25, "estirar": 1})
	// Con otra ancla, el punto que se dice es ese, y es el que se queda quieto.
	x.pulsar("editor.shapeExact")
	x.pulsar("editor.fxCenter")
	dice("Posición horizontal (px)", escritoEn(x.e.receta.Pasos[1].Params["x"]*ancho))
	x.escribirEn("Posición horizontal (px)", escritoEn(ancho/2))
	x.escribirEn("Posición vertical (px)", escritoEn(alto/2))
	x.pulsar("editor.apply")
	x.quiereFigura("en el medio", 1, map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.25})
	// Cancelar no toca nada.
	antes := x.e.receta
	x.pulsar("editor.shapeExact")
	x.escribirEn("Ancho (px)", "3")
	x.pulsar("editor.cropCancel")
	if !x.e.receta.Igual(antes) || x.e.taller.figuras.midiendo != nil {
		t.Error("cancelado, cambia o se queda abierto")
	}
}

func TestElAsaRojaSeLlevaConElDedoYConLasFlechas(t *testing.T) {
	x := conFigura(t, "estrella", map[string]float64{"estirar": 0.75})
	asa := func() *puntoConFoco { return x.tirador("editor.innerRadius", 0) }
	vale := func() float64 { return x.capa().Params["radio"] }
	quiero := func(que string, v float64) {
		t.Helper()
		if math.Abs(vale()-v) > 1e-6 {
			t.Errorf("%s vale %v, y no %v", que, vale(), v)
		}
	}
	x.conFlecha(asa(), fyne.KeyRight)
	quiero("a la derecha", 0.46)
	x.conFlecha(asa(), fyne.KeyUp)
	quiero("arriba", 0.47)
	shift := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	p := asa()
	x.w.Canvas().Focus(p)
	p.KeyDown(shift)
	p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	p.KeyUp(shift)
	quiero("con Mayús", 0.37)
	for range 80 {
		x.conFlecha(asa(), fyne.KeyRight)
	}
	quiero("sin pasarse", 1)
	x.e.taller.dosToques(punto{}, primerTirador) // la primera es la del radio
	quiero("con dos toques", 0.45)

	// Cogida, sigue al puntero por donde va, y de cogerla a soltarla es un cambio.
	pasos := x.e.hechos()
	en := x.e.lienzo.sobre.Tiradores[0].En
	x.trazar(en[0]*400, en[1]*300, 200, 150, 200, 150)
	quiero("llevada al centro", 0)
	if x.e.hechos() != pasos+1 {
		t.Errorf("llevarla son %d cambios", x.e.hechos()-pasos)
	}
	x.a.deshacerEditor()
	quiero("deshecho", 0.45)
	// Va por su recta, y no a las guías.
	x.e.taller.conAyudas("", func(a *model.Ayudas) { a.Verticales = []float64{(en[0] + 0.5) / 2} })
	x.trazar(en[0]*400, en[1]*300, 200, 150, (en[0]+0.5)*200+3, (en[1]+0.5)*150)
	if p := x.e.lienzo.sobre.Tiradores[0].En; math.Abs(p[0]-(en[0]+0.5)/2) < 1e-6 {
		t.Error("se pega a una guía")
	}
	x.a.deshacerEditor()

	// Ninguna tapa a otra, ni a las de estirar.
	todas := x.e.lienzo.sobre.Tiradores
	if len(todas) != 3 {
		t.Fatalf("una estrella tiene %d", len(todas))
	}
	for i, a := range todas {
		for _, b := range todas[i+1:] {
			if d := x.enPantalla(a.En, b.En); d < 9 {
				t.Errorf("%s y %s están a %v puntos", a.Nombre, b.Nombre, d)
			}
		}
		for _, b := range x.e.lienzo.sobre.Asas {
			if d := x.enPantalla(a.En, b.En); d < 9 {
				t.Errorf("%s está a %v puntos de un asa de estirar", a.Nombre, d)
			}
		}
	}
}

func TestUnAnguloVaDeGradoEnGradoYConMayusDeQuinceEnQuince(t *testing.T) {
	x := conFigura(t, "tarta", nil)
	i := slices.IndexFunc(x.e.lienzo.sobre.Tiradores, func(p tiradorPuesto) bool { return p.Nombre == x.a.v.Traduce("editor.startAngle") })
	if i < 0 {
		t.Fatalf("no hay asa de dónde empieza: %+v", x.e.lienzo.sobre.Tiradores)
	}
	en := x.e.lienzo.sobre.Tiradores[i].En
	x.trazar(en[0]*400, en[1]*300, 270, 190, 263, 201)
	v := x.capa().Params["inicio"]
	if v != math.Round(v) || math.Mod(v, 15) == 0 {
		t.Errorf("suelto queda en %v", v)
	}
	en = x.e.lienzo.sobre.Tiradores[i].En
	x.conMayus(func() { x.trazar(en[0]*400, en[1]*300, 260, 210, 256, 212) })
	if v := x.capa().Params["inicio"]; math.Mod(v, 15) != 0 {
		t.Errorf("con Mayús queda en %v", v)
	}
}

func TestLosQueSonParejaSeMuevenJuntosConCtrl(t *testing.T) {
	x := conFigura(t, "trapecio", map[string]float64{"estirar": 0.75})
	antes := x.capa().Params
	asa := x.tirador("editor.leftPoint", 0)
	x.conControl(func() { x.conFlecha(asa, fyne.KeyRight) })
	hay := x.capa().Params
	if a, b := hay["izquierda"]-antes["izquierda"], hay["derecha"]-antes["derecha"]; math.Abs(a-0.01) > 1e-6 || math.Abs(b+0.01) > 1e-6 {
		t.Errorf("con Ctrl se mueven %v y %v", a, b)
	}
}

func TestLasEsquinasDeUnaFormaVanSueltasYLasDeUnCodigoNo(t *testing.T) {
	x := conFigura(t, "estrella", map[string]float64{"estirar": 0.75})
	x.a.runaEditor(';') // sin imán
	if n := len(x.e.lienzo.sobre.Asas); n != 9 {
		t.Fatalf("tiene %d asas", n)
	}
	x.trazar(300, 225, 320, 225, 340, 225)
	x.quiereFigura("suelta", 0, map[string]float64{"ancho": 0.6, "estirar": 150. / 240, "x": 0.55})
	x.conMayus(func() { x.trazar(340, 225, 320, 225, 300, 225) })
	if k := x.capa().Params["estirar"]; math.Abs(k-150./240) > 1e-4 {
		t.Errorf("con Mayús, la proporción es %v", k)
	}

	qr := conFigura(t, "qr", map[string]float64{"ancho": 0.25})
	qr.a.runaEditor(';')
	if n := len(qr.e.lienzo.sobre.Asas); n != 5 {
		t.Errorf("un código tiene %d asas", n)
	}
	if len(qr.e.lienzo.sobre.Contornos) != 0 {
		t.Error("el contorno de un código tapa lo que hay que leer")
	}
	qr.trazar(250, 200, 280, 205, 300, 210)
	if p := qr.capa().Params; p["ancho"] <= 0.25 || p["estirar"] != 0 && p["estirar"] != 1 {
		t.Errorf("el código queda en %v", p)
	}
}

func TestUnaLineaSeLlevaPorSusCabos(t *testing.T) {
	x := conFigura(t, "linea", nil)
	x.a.runaEditor(';')
	if n := len(x.e.lienzo.sobre.Asas); n != 0 {
		t.Errorf("una línea tiene %d asas de estirar", n)
	}
	x.tirador("editor.end", 0)
	x.trazar(300, 150, 300, 200, 300, 250)
	x.quiereFigura("llevado un cabo", 0, map[string]float64{
		"ancho": math.Hypot(200, 100) / 400, "x": 0.5, "y": 200. / 300,
	})
	if a := x.capa().Params["angulo"]; math.Abs(a-26.565) > 1e-3 {
		t.Errorf("llevado un cabo, va a %v grados", a)
	}
	x.conMayus(func() { x.trazar(300, 250, 290, 200, 280, 160) })
	if a := x.capa().Params["angulo"]; math.Mod(a, 45) != 0 {
		t.Errorf("con Mayús va a %v grados", a)
	}
	// No tiene área que rellenar, y de lo que mide, solo el largo.
	for clave, si := range map[string]bool{"editor.shapeFill": false, "editor.line": true, "editor.arrowheads": true} {
		if x.seDice(clave) != si {
			t.Errorf("de una línea se dice %s: %v", clave, !si)
		}
	}
	x.pulsar("editor.positionAndSize")
	if x.seDice("editor.height") || !x.seDice("editor.width") {
		t.Error("una línea no tiene alto")
	}
	x.mover("editor.width", 0.4)
	x.quiereFigura("del largo que se dice", 0, map[string]float64{"ancho": 0.4})
	// Y se dibuja de un punto a otro.
	x.a.runaEditor('u')
	x.pulsar("editor.line")
	x.trazar(40, 60, 60, 60, 100, 60)
	x.quiereFigura("dibujada", 1, map[string]float64{"x": 70. / 400, "y": 0.2, "ancho": 0.15, "angulo": 0, "lineatinta": 1})
	// Su degradado es el de la línea.
	x.a.runaEditor('h')
	x.trazar(40, 60, 60, 60, 100, 60)
	x.quiereFigura("con degradado", 1, map[string]float64{"tinta": 0, "lineatinta": model.TintaLineal})
}

func TestElDegradadoSeTiraEncimaDeLaFormaYSinNingunaEsDeTodoElMarco(t *testing.T) {
	x := conFigura(t, "estrella", map[string]float64{"estirar": 0.75})
	x.a.runaEditor(';')
	x.a.runaEditor('h')
	x.quiereElegida("al coger el degradado", 0)
	tocarFoto(x.e.lienzo, enPuntos(150, 150))
	x.llevar(150, 150, 151, 151)
	x.e.lienzo.DragEnd()
	if x.capa().Params["tinta"] != 1 {
		t.Error("un toque ya le pone un degradado")
	}
	x.trazar(100, 75, 200, 150, 300, 225)
	nombre := x.a.v.Traduce("editor.gradient") + ": " + x.a.v.Traduce("editor.start")
	x.tirador(nombre, 0)
	if len(x.e.lienzo.sobre.Lineas) != 1 {
		t.Error("no se ve por dónde va")
	}
	x.quiereFigura("el del relleno", 0, map[string]float64{"tinta": model.TintaLineal, "x0": 0, "y0": 0, "x1": 1, "y1": 1})
	// Un cabo se lleva solo, y los colores de en medio, por la recta.
	x.trazar(300, 225, 250, 200, 200, 150)
	x.quiereFigura("con el cabo en el medio", 0, map[string]float64{"x0": 0, "y0": 0, "x1": 0.5, "y1": 0.5})
	x.e.taller.conCapa("", func(p *api.PasoReceta) { p.Paradas = []float64{0, 1, 0, 0, 1, 0.5, 0, 1, 0, 1, 1, 0, 0, 1, 1} })
	x.tirador(x.diciendo("editor.gradientStop", map[string]any{"index": 2}), 0)
	if s := x.e.lienzo.sobre.Tiradores[2]; !s.Pequenyo || s.Tinta != (color.NRGBA{G: 255, A: 255}) {
		t.Errorf("la de en medio es %+v", s)
	}
	x.trazar(150, 112.5, 170, 127.5, 180, 135)
	if p := x.capa().Paradas; math.Abs(p[5]-0.8) > 0.02 || p[0] != 0 || p[10] != 1 {
		t.Errorf("los colores quedan en %v", p)
	}
	// La línea lleva el suyo.
	x.deDos("editor.gradient", 1)
	x.trazar(100, 150, 200, 150, 300, 150)
	x.quiereFigura("el de la línea", 0, map[string]float64{"tinta": model.TintaLineal, "lineatinta": model.TintaLineal, "lx0": 0, "ly0": 0.5, "lx1": 1, "ly1": 0.5})
	// Aunque las formas se dibujen con línea, un fondo no la lleva.
	x.e.elegir()
	x.e.taller.figuras.estilo.Params = map[string]float64{"tinta": 1, "lineatinta": 1, "grosor": 0.01}
	x.trazar(0, 0, 200, 150, 400, 300)
	x.quiereFigura("el de todo el marco", 1, map[string]float64{"x": 0.5, "y": 0.5, "ancho": 1, "estirar": 0.75, "tinta": model.TintaLineal, "lineatinta": 0})
	if p := x.e.receta.Pasos[1]; p.Figura != model.FiguraRectangulo {
		t.Errorf("el fondo es %q", p.Figura)
	}
}

func TestUnDegradadoSueltoSoloVaDondeEstaSeleccionado(t *testing.T) {
	x := aMirar(t, 'h')
	x.e.taller.seleccionar(&model.Mascara{Tipo: model.MascaraPincel, Trazos: []model.Trazo{{Puntos: []float64{0.1, 0.1, 0.5, 0.1, 0.5, 0.5}}}}, "")
	x.trazar(100, 75, 200, 150, 300, 225)
	if p := x.capa(); p.Mascara == nil {
		t.Error("sale del todo")
	}
}

func TestUnCodigoSeEscribePorCampos(t *testing.T) {
	x := aMirar(t, 'u')
	x.pulsar("editor.qrCode")
	if x.seDice("editor.qrContent") {
		t.Error("el de uno que todavía no está se escribe")
	}
	x.trazar(100, 75, 150, 100, 200, 225)
	x.quiereFigura("cuadrado", 0, map[string]float64{"estirar": 1})
	if !x.seDice("editor.qrContent") {
		t.Fatal("no se dice qué lleva")
	}
	antes := x.capa().Texto
	x.escribir("editor.qrLink", "a b")
	if !x.seDice("editor.qrFieldBad") || x.capa().Texto != antes {
		t.Errorf("lo que no vale se le pone: %q", x.capa().Texto)
	}
	x.escribir("editor.qrLink", "")
	if x.seDice("editor.qrFieldBad") {
		t.Error("por escribir no es estar mal")
	}
	x.escribir("editor.qrLink", "https://ejemplo.test")
	if x.capa().Texto != "https://ejemplo.test" || !x.hayMando("editor.qrVisit") || x.seDice("editor.qrFieldBad") {
		t.Errorf("lleva %q", x.capa().Texto)
	}
	x.elegir("editor.qrContent", "editor.qrWifi")
	x.escribir("editor.qrNetwork", "Mi casa")
	x.elegir("editor.qrSecurity", "WPA")
	x.escribir("editor.qrPassword", "clave;123")
	if s := x.capa().Texto; s != `WIFI:T:WPA;S:Mi casa;P:clave\;123;;` {
		t.Errorf("la wifi queda en %q", s)
	}
	if x.hayMando("editor.qrVisit") {
		t.Error("una wifi no se visita")
	}
	// Al deshacer, los campos son los de lo que vuelve: rellenarlos es un solo cambio.
	x.a.deshacerEditor()
	if s := x.campo("editor.qrLink").Texto(); s != antes || x.capa().Texto != antes {
		t.Errorf("deshecho, el enlace es %q", s)
	}
	x.a.rehacerEditor()
	// Lo escrito se lee de la receta al volver a ella.
	x.e.elegir()
	x.e.taller.elegir(0)
	if s := x.campo("editor.qrNetwork").Texto(); s != "Mi casa" {
		t.Errorf("al volver, la red es %q", s)
	}
	x.elegir("editor.qrContent", "editor.text")
	x.a.pintarEditor()
	area := enEse(x, "el texto", func(a *AreaFicha) bool { return a.Rotulo == x.a.v.Traduce("editor.text") })
	area.AlCambiar(strings.Repeat("a", model.MaxTextoQR+1))
	if !x.seDice("editor.qrTooLong") || len(x.capa().Texto) > 100 {
		t.Error("no se dice que no cabe")
	}
}

func TestConvertirEnOtraLaDejaEnSuSitio(t *testing.T) {
	x := conFigura(t, "estrella", map[string]float64{"estirar": 0.75, "angulo": 30, "r": 0.2})
	x.pulsar("editor.convertTo")
	x.pulsar("editor.heart")
	p := x.capa()
	if p.Figura != model.FiguraCorazon || p.Params["lados"] != 0 {
		t.Errorf("queda %+v", p)
	}
	x.quiereFigura("convertida", 0, map[string]float64{"x": 0.5, "y": 0.5, "ancho": 0.5, "estirar": 0.75, "angulo": 30, "r": 0.2})
	if s := x.a.v.Traduce(rotuloDeCapa(p)); s != "Corazón" {
		t.Errorf("se llama %q", s)
	}
}

func TestUnaFormaBloqueadaNoSeTocaYSePuedeDibujarOtra(t *testing.T) {
	x := conFigura(t, "estrella", nil)
	x.e.taller.conCapa("", func(p *api.PasoReceta) { p.Bloqueo = true })
	x.a.runaEditor('u')
	if s := x.e.taller.encima(); len(s.Tiradores) != 0 || s.Marco != nil {
		t.Error("bloqueada, se coge")
	}
	// Los mandos son los de la siguiente.
	x.e.taller.elegir(0)
	x.pulsar("editor.separateCorners")
	if x.e.taller.patron().Params["sueltas"] != 1 || len(x.e.receta.Pasos) != 1 {
		t.Error("no cambia la que se va a dibujar")
	}
}

// El aro de quien tiene el foco rodea lo que se ve, también girado.
func TestElAroVaAlrededorDeLaFormaGirada(t *testing.T) {
	x := conFigura(t, "rectangulo", map[string]float64{"estirar": 0.5, "angulo": 90})
	recta, suya := x.e.lienzo.cajaDelMarco()
	pos, tam := x.e.lienzo.cabeElMarco()
	if math.Abs(float64(tam.Width-suya.Height)) > 0.01 || math.Abs(float64(tam.Height-suya.Width)) > 0.01 {
		t.Errorf("derecha mide %v y girada %v", suya, tam)
	}
	if a, b := recta.AddXY(suya.Width/2, suya.Height/2), pos.AddXY(tam.Width/2, tam.Height/2); lejos(a, b) > 0.01 {
		t.Errorf("el centro pasa de %v a %v", a, b)
	}
}

// Lo que tal como está no haría nada no se ofrece, y lo de dónde está, solo si ya está.
func TestDeUnaFormaSoloSeOfreceLoQueHaceAlgo(t *testing.T) {
	x := aMirar(t, 'u')
	x.e.taller.figuras.estilo.Params = map[string]float64{"tinta": 1, "lineatinta": 1, "grosor": 0.01}
	x.pulsar("editor.segment")
	for _, clave := range []string{"editor.positionAndSize", "editor.convertTo", "editor.arrowheads"} {
		if x.seDice(clave) {
			t.Errorf("sin ninguna se ofrece %s", clave)
		}
	}
	if !x.hayMando("editor.shapeOpposite") {
		t.Error("un segmento de un lado se puede cambiar por el otro")
	}
	x.mover("editor.lowerLine", 0.2)
	x.mover("editor.upperLine", 0.2)
	if x.hayMando("editor.shapeOpposite") {
		t.Error("con las dos rectas dentro, lo contrario son dos trozos")
	}
	// Un código es cuadrado: se dice lo que mide, y nada más.
	x.pulsar("editor.qrCode")
	x.trazar(100, 75, 150, 100, 200, 175)
	x.pulsar("editor.positionAndSize")
	if x.seDice("editor.height") || !x.seDice("editor.width") {
		t.Error("de un código se dice el alto")
	}
	x.mover("editor.width", 0.2)
	x.quiereFigura("ensanchado", 0, map[string]float64{"ancho": 0.2, "estirar": 1})
	x.pulsar("editor.spiral")
	x.trazar(210, 75, 250, 100, 300, 175)
	if !x.seDice("editor.arrowheads") {
		t.Error("una espiral tiene dos cabos")
	}
}

func TestLosColoresDeLaLineaSonSuyos(t *testing.T) {
	x := conFigura(t, "estrella", map[string]float64{"lineatinta": model.TintaLineal, "grosor": 0.02, "tinta": model.TintaLineal})
	g := enEse(x, "el de la línea", func(g *Degradado) bool { return x.e.taller.vivos[deCapa+"figura:degradadoparadaslinea"] == g })
	g.AlCambiar([]parada{{0, 1, 0, 0, 1}, {1, 0, 0, 1, 1}}, "")
	p := x.capa()
	if !slices.Equal(p.ParadasLinea, []float64{0, 1, 0, 0, 1, 1, 0, 0, 1, 1}) || len(p.Paradas) != 0 {
		t.Errorf("el relleno lleva %v y la línea %v", p.Paradas, p.ParadasLinea)
	}
	x.pulsar("editor.linePressure")
	c := enEse(x, "la presión", func(c *CurvaEditable) bool { return true })
	c.AlCambiar([]float64{0, 0.2, 1, 1}, "")
	if !slices.Equal(x.capa().Puntos, []float64{0, 0.2, 1, 1}) {
		t.Errorf("la presión es %v", x.capa().Puntos)
	}
	c.AlCambiar([]float64{0, 1, 1, 1}, "")
	if x.capa().Puntos != nil {
		t.Errorf("plana se guarda: %v", x.capa().Puntos)
	}
}

func TestCadaFormaTieneSuDibujo(t *testing.T) {
	for i := range catalogo().Formas.Cuales {
		f := &catalogo().Formas.Cuales[i]
		negro := color.NRGBA{A: 255}
		glifo := iconos.DeFigura(glifoDeForma(f), f.ID == formaLinea || f.Figura == model.FiguraEspiral, 40, negro)
		img := glifo.Objeto().(*canvas.Raster).Generator(40, 40) //nolint:forcetypeassert // lo es siempre
		pintados := 0
		for i := range 1600 {
			if _, _, _, a := img.At(i%40, i/40).RGBA(); a > 0x7fff {
				pintados++
			}
		}
		if parte := float64(pintados) / 1600; parte < 0.02 || parte > 0.85 {
			t.Errorf("%s pinta un %.2f del cuadro", f.ID, parte)
		}
	}
}
