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
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Lo mismo que `editor-vista.test.tsx`, y en el mismo orden. La foto es de 400 × 300 y se ve al 100 % en
// una mesa donde sobra sitio. Las cuentas tienen sus casos en mirada_test.go.
// VISTAS EN ROJO (2026-12-30) todas, rompiendo a mano lo que mira cada una.

func aMirar(t *testing.T, tecla rune, pasos ...api.PasoReceta) *conPinceles {
	t.Helper()
	return &conPinceles{aPintar(t, tecla, pasos...), ""}
}

// quiereMirar mira cuántas veces se amplía, a cuántos puntos del centro de la mesa cae el de la foto y lo
// que está girada.
func (x *conPinceles) quiereMirar(que string, z, a, b, giro float64) {
	x.t.Helper()
	l := x.e.lienzo
	va := l.mirada()
	c := va.centro(l.hueco)
	if d := math.Abs(va.Z-z) + math.Abs(va.Giro-giro); d > 0.001 || math.Abs(c[0]-a) > 0.1 || math.Abs(c[1]-b) > 0.1 {
		x.t.Fatalf("%s se mira a %v desde %v, girada %v; y no a %v desde %v, girada %v", que, va.Z, c, va.Giro, z, punto{a, b}, giro)
	}
}

// enLaMesa es un punto de ella, contado desde su centro.
func (x *conPinceles) enLaMesa(a, b float32) fyne.Position {
	t := x.e.lienzo.Size()
	return fyne.NewPos(t.Width/2+a, t.Height/2+b)
}

func (x *conPinceles) rueda(muescas, a, b float32) {
	x.e.lienzo.Scrolled(&fyne.ScrollEvent{PointEvent: fyne.PointEvent{Position: x.enLaMesa(a, b)}, Scrolled: fyne.NewDelta(0, muescas)})
}

// correr arrastra por la mesa de un punto a otro, y suelta.
func (x *conPinceles) correr(deA, deB, hastaA, hastaB float32) {
	l := x.e.lienzo
	de, a := x.enLaMesa(deA, deB), x.enLaMesa(hastaA, hastaB)
	medio := fyne.NewPos((de.X+a.X)/2, (de.Y+a.Y)/2)
	for _, p := range [][2]fyne.Position{{de, medio}, {medio, a}} {
		l.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: p[1]}, Dragged: fyne.NewDelta(p[1].X-p[0].X, p[1].Y-p[0].Y)})
	}
	l.DragEnd()
}

func (x *conPinceles) tocarMesa(a, b float32) {
	x.e.lienzo.Tapped(&fyne.PointEvent{Position: x.enLaMesa(a, b)})
}

func (x *conPinceles) runas(k string) {
	for _, r := range k {
		x.a.runaEditor(r)
	}
}

// cuanto es lo que dice el botón de la barra, y delZoom, abrir su menú y elegir eso.
func (x *conPinceles) cuanto() string {
	x.t.Helper()
	return x.e.taller.vivos["zoom:mesa"].(*ui.Boton).Texto
}

func (x *conPinceles) delZoom(que string) {
	x.t.Helper()
	x.menu(x.a.v.Traduce("editor.zoom")+": "+x.cuanto(), que)
}

func TestLaRuedaAmpliaDondeSeSenyala(t *testing.T) {
	x := aMirar(t, 'v')
	x.quiereMirar("al abrir", 1, 0, 0, 0)
	if x.cuanto() != "100 %" {
		t.Errorf("dice %q", x.cuanto())
	}
	x.rueda(100*float32(math.Log(4)), 100, 0)
	x.quiereMirar("con la rueda", 4, -300, 0, 0)
	if x.cuanto() != "400 %" {
		t.Errorf("dice %q", x.cuanto())
	}
	// Lo que había ahí sigue ahí.
	if p := x.e.lienzo.desdeMarco(punto{0.75, 0.5}); lejos(p, x.enLaMesa(100, 0)) > 0.1 {
		t.Errorf("lo que se señalaba está en %v", p)
	}
	x.alt = true
	x.rueda(-150, 0, 0)
	x.alt = false
	if g := x.e.lienzo.mirada().Giro; g != 30 {
		t.Errorf("con Alt gira %v", g)
	}
	x.conCtrl(fyne.Key0, 0)
	x.quiereMirar("entera", 1, 0, 0, 30)
	x.delZoom("editor.straightenView")
	x.quiereMirar("enderezada", 1, 0, 0, 0)
	if !x.e.lienzo.encajada() {
		t.Error("no se pinta como si no se hubiera tocado nada")
	}
}

func TestElZoomConElTecladoYElMenu(t *testing.T) {
	x := aMirar(t, 'v')
	x.runas("+=")
	x.quiereMirar("con +", 2.25, 0, 0, 0)
	x.runas("-")
	x.quiereMirar("con -", 1.5, 0, 0, 0)
	x.runas("..,")
	x.quiereMirar("girada", 1.5, 0, 0, 15)
	x.conCtrl(fyne.Key0, fyne.KeyModifierAlt)
	x.quiereMirar("al 100 %", 1, 0, 0, 15)
	x.delZoom("800 %")
	if x.cuanto() != "800 %" {
		t.Errorf("dice %q", x.cuanto())
	}
	x.delZoom("viewer.zoomOut")
	x.quiereMirar("entera", 1, 0, 0, 15)
	// La foto se imprime a 300 píxeles por pulgada, y la pantalla tiene 96.
	x.delZoom("editor.printSize")
	x.quiereMirar("como impresa", 0.32, 0, 0, 15)
	x.pulsar("compare.zoomIn")
	x.quiereMirar("más cerca", 0.48, 0, 0, 15)
	x.pulsar("compare.zoomOut")
	x.quiereMirar("más lejos", 0.32, 0, 0, 15)
	x.delZoom("editor.rotateViewLeft")
	x.quiereMirar("girada a la izquierda", 0.32, 0, 0, 0)
	x.delZoom("editor.rotateViewRight")
	x.quiereMirar("girada a la derecha", 0.32, 0, 0, 15)
}

func TestLaFotoSeRecorreArrastrando(t *testing.T) {
	x := aMirar(t, 'v')
	x.correr(0, 0, 50, -20)
	x.quiereMirar("entera no se lleva", 1, 0, 0, 0)
	x.delZoom("400 %")
	x.correr(0, 0, 50, -20)
	x.quiereMirar("arrastrando", 4, 50, -20, 0)
	// Con otra herramienta arrastrar es suyo; con el botón del medio, no.
	x.runas("m")
	x.e.lienzo.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonTertiary})
	x.correr(0, 0, -10, 20)
	x.e.lienzo.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonTertiary})
	x.quiereMirar("con el del medio", 4, 40, 0, 0)
	x.e.lienzo.andando.barra = true
	x.correr(0, 0, -40, 0)
	x.e.lienzo.andando.barra = false
	x.quiereMirar("con la barra", 4, 0, 0, 0)
	if x.e.seleccionada() != nil {
		t.Fatal("llevarla selecciona")
	}
	x.correr(-40, -40, 40, 40)
	x.quiereMirar("al marcar", 4, 0, 0, 0)
	if x.e.seleccionada() == nil || x.e.sucia() {
		t.Errorf("no marca, o la foto está cambiada: %v", x.e.sucia())
	}
	x.e.lienzo.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	x.correr(0, 0, 10, 0)
	x.quiereMirar("con el principal", 4, 0, 0, 0)
}

func TestLaLupa(t *testing.T) {
	x := aMirar(t, 'z')
	if !x.lee("editor.zoomHint") {
		t.Error("no dice cómo se usa")
	}
	x.tocarMesa(100, 0)
	x.quiereMirar("un toque", 2, 0, 0, 0) // todavía cabe
	x.rueda(100*float32(math.Log(2)), 0, 0)
	x.tocarMesa(100, 0)
	x.quiereMirar("otro, donde ya no", 8, -100, 0, 0)
	x.alt = true
	x.correr(0, 0, 2, 0)
	x.alt = false
	x.quiereMirar("sin apenas moverse", 4, -50, 0, 0)
	ampliar(x.e.lienzo, 2, punto{})
	x.rueda(-100*float32(math.Log(2)), 0, 0)
	x.alt = true
	x.tocarMesa(50, 0)
	x.alt = false
	if z := x.e.lienzo.mirada().Z; math.Abs(z-2) > 0.001 {
		t.Errorf("con Alt se queda a %v", z)
	}
	x.conCtrl(fyne.Key0, 0)
	x.correr(0, 0, 150*float32(math.Log(4)), 0)
	x.quiereMirar("de lado", 4, 0, 0, 0)
	x.conCtrl(fyne.Key0, 0)
	// De 100 × 75 en la mesa.
	x.mayus = true
	x.correr(-100, -100, 0, -25)
	x.mayus = false
	h := x.e.lienzo.hueco
	z := min(h.sitio[0]/100, h.sitio[1]/75)
	x.quiereMirar("marcando", z, 50*z, 62.5*z, 0)
	if !test.WidgetRenderer(x.e.lienzo).(*lienzoEditorRenderer).marca.Hidden {
		t.Error("la marca se queda puesta")
	}
	if x.e.sucia() || x.e.seleccionada() != nil {
		t.Error("mirarla la cambia")
	}
}

func TestGiradaSeDibujaDondeSeSenyala(t *testing.T) {
	x := aMirar(t, 'v')
	x.runas("......u")
	x.quiereMirar("seis veces", 1, 0, 0, 90)
	x.correr(75, -100, -75, 100)
	if p := cajaDeForma(x.solo(model.PasoTrazado).Params, x.e.mide()); !casi(p[0], 0.25) || !casi(p[1], 0.25) || !casi(p[2], 0.5) || !casi(p[3], 0.5) {
		t.Errorf("la forma queda en %v", p)
	}
	x.runas("v")
	x.a.alternarRecorte()
	x.quiereMirar("al recortar", 1, 0, 0, 0)
	ampliar(x.e.lienzo, 2.4, punto{40, 0}) // de lado, girada, cabría
	if c := x.e.lienzo.mirada().centro(x.e.lienzo.hueco); math.Abs(c[0]+56) > 0.1 || x.e.lienzo.mirada().Giro != 0 {
		t.Errorf("recortando, ampliada queda en %v", c)
	}
	x.conCtrl(fyne.Key0, 0)
	x.tecla(fyne.KeyEscape)
	x.quiereMirar("sin recortar", 1, 0, 0, 90)
	// Y se pinta girada: lo de la izquierda de la foto está arriba.
	ponerFoto(x.a, mitades(400, 300))
	m := test.WidgetRenderer(x.e.lienzo).(*lienzoEditorRenderer).generar(int(x.e.lienzo.Size().Width), int(x.e.lienzo.Size().Height))
	c := m.Bounds().Max.Div(2)
	arriba, abajo := color.NRGBAModel.Convert(m.At(c.X, c.Y-150)).(color.NRGBA), color.NRGBAModel.Convert(m.At(c.X, c.Y+150)).(color.NRGBA)
	if arriba.R < 200 || abajo.R > 50 {
		t.Errorf("arriba se ve %v y abajo %v", arriba, abajo)
	}
}

// mitades es blanca por la izquierda y negra por la derecha.
func mitades(w, h int) *image.NRGBA {
	m := lisa(w, h, color.NRGBA{A: 255})
	for y := range h {
		for x := range w / 2 {
			m.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	return m
}

func TestAcercarseALaCapaElegida(t *testing.T) {
	x := aMirar(t, 'v', formaEn(0.25, 0.25, 0.25, 0.25))
	x.e.taller.elegir(0)
	x.delZoom("editor.zoomToLayer")
	h := x.e.lienzo.hueco
	z := 0.9 * min(h.sitio[0]/100, h.sitio[1]/75)
	x.quiereMirar("a la capa", z, 50*z, 37.5*z, 0)
	x.conCtrl(fyne.Key0, 0)
	x.runas("m")
	x.trazar(200, 150, 250, 180, 300, 225)
	x.delZoom("editor.zoomToSelection")
	x.quiereMirar("a lo seleccionado", z, -50*z, -37.5*z, 0)
}

func TestElNavegador(t *testing.T) {
	x := aMirar(t, 'v')
	x.delZoom("editor.navigator")
	if !leerAyudas(x.a.leerPersonal(claveAyudas)).Navegador {
		t.Error("no se queda puesto")
	}
	plano := x.e.taller.mirando.plano
	plano.Resize(fyne.NewSize(200, 150))
	x.delZoom("800 %")
	// Fuera de lo que se ve, va allí.
	plano.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(50, 75)}})
	plano.MouseUp(nil)
	x.quiereMirar("tocando el plano", 8, 800, 0, 0)
	lleva := func(a, b, dx, dy float32) {
		plano.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(a+dx, b+dy)}, Dragged: fyne.NewDelta(dx, dy)})
	}
	lleva(52, 75, 5, 0)
	lleva(57, 75, 5, 0)
	plano.DragEnd()
	x.quiereMirar("llevando lo que se ve", 8, 640, 0, 0)
	plano.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	x.quiereMirar("con la flecha", 8, 640, -60, 0)
	if x.w.Canvas().Focused() != fyne.Focusable(plano) {
		t.Error("no se queda con el teclado")
	}
	x.escribir("editor.viewRotation", "45")
	if g := x.e.lienzo.mirada().Giro; g != 45 {
		t.Errorf("escribiendo el giro, %v", g)
	}
	va := x.e.lienzo.mirada()
	x.pulsar("editor.saveView")
	x.responder("  Cumbre ")
	x.conCtrl(fyne.Key0, 0)
	x.pulsar("editor.saveView")
	x.responder("Entera")
	x.pulsar("Cumbre")
	cerca := x.e.lienzo.mirada()
	if math.Abs(cerca.Z-va.Z)+math.Abs(cerca.X-va.X)+math.Abs(cerca.Y-va.Y) > 0.01 || cerca.Giro != 45 {
		t.Errorf("se guarda %v y se vuelve a %v", va, cerca)
	}
	x.pulsar("editor.nextView")
	x.quiereMirar("en la siguiente", 1, 0, 0, 45)
	x.pulsar("editor.nextView")
	if x.e.lienzo.mirada() != cerca {
		t.Errorf("tras la última está %v", x.e.lienzo.mirada())
	}
	x.pulsar("editor.previousView")
	x.quiereMirar("antes de la primera", 1, 0, 0, 45)
	x.pulsar(x.a.v.Traduce("editor.renameNamed", i18n.Vars{"name": "Entera"}))
	x.responder("Todo")
	x.pulsar(x.a.v.Traduce("editor.removeNamed", i18n.Vars{"name": "Cumbre"}))
	hay := x.e.receta.Ayudas.Vistas
	if len(hay) != 1 || hay[0].Nombre != "Todo" || hay[0].Params["x"] != 0.5 || hay[0].Params["giro"] != 45 {
		t.Errorf("quedan %+v", hay)
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		t.Fatal(err)
	}
	if x.e.taller.mirando.plano != plano {
		t.Error("el plano se rehace en cada repintado: se perdería lo que se arrastra")
	}
	x.pulsar("viewer.close")
	if leerAyudas(x.a.leerPersonal(claveAyudas)).Navegador || x.e.taller.mirando.plano != nil || len(x.e.lienzo.copias) != 0 {
		t.Error("cerrado sigue ahí")
	}
}

// TestElNavegadorAlDia: sin repintar el editor, dice desde dónde se mira.
func TestElNavegadorAlDia(t *testing.T) {
	x := aMirar(t, 'v')
	x.delZoom("editor.navigator")
	recorrido := x.deslizador("editor.zoom")
	x.rueda(100*float32(math.Log(2)), 0, 0)
	if x.campo("editor.zoomPercent").Texto() != "200" || recorrido.TextoValor != "200 %" {
		t.Errorf("dice %q y %q", x.campo("editor.zoomPercent").Texto(), recorrido.TextoValor)
	}
	menor, mayor := x.e.lienzo.hueco.topes()
	if quiere := math.Log(2/menor) / math.Log(mayor/menor); math.Abs(recorrido.Valor-quiere) > 0.001 {
		t.Errorf("el recorrido va por %v y no por %v", recorrido.Valor, quiere)
	}
	recorrido.AlCambiar(0)
	x.quiereMirar("al principio del recorrido", menor, 0, 0, 0)
	recorrido.AlCambiar(1)
	x.quiereMirar("al final", mayor, 0, 0, 0)
	x.escribir("editor.zoomPercent", "50")
	x.quiereMirar("escribiéndolo", 0.5, 0, 0, 0)
	// Lo que hay detrás de la tarjeta no es de la foto.
	de := enElEditor(t, x.e, func(*deTarjeta) bool { return true })
	de.Tapped(nil)
	de.Dragged(&fyne.DragEvent{})
	de.Scrolled(&fyne.ScrollEvent{})
	x.quiereMirar("detrás", 0.5, 0, 0, 0)
}

func TestLasVistasGuardadasNoSonDeUnaDeFrente(t *testing.T) {
	// La plana tiene la misma forma que la foto.
	for nombre, capa := range map[string]api.PasoReceta{"redonda": redonda(), "plana": capaNueva(model.PasoProyeccion)} {
		x := &conPinceles{conForma(t, capa), ""}
		x.conPrefs(func(p *vistaDeAyudas) { p.Navegador = true })
		x.e.taller.elegir(0)
		x.runas("+")
		if !x.hayMando("editor.saveView") {
			t.Fatal("no se pueden guardar")
		}
		x.deFrente()
		if x.hayMando("editor.saveView") {
			t.Errorf("%s: se guardan en la foto las de una de sus vistas", nombre)
		}
		if z := x.e.lienzo.mirada().Z; z != 1 {
			t.Errorf("%s: se empieza a mirar a %v", nombre, z)
		}
	}
}

func TestLaSegundaVista(t *testing.T) {
	x := aMirar(t, 'v')
	x.delZoom("editor.secondView")
	s := x.e.taller.mirando.segunda
	if s == nil || len(x.e.lienzo.copias) != 1 {
		t.Fatal("no se abre")
	}
	antes := x.e.taller.vivos["zoom:segunda"].(*ui.Boton).Texto
	mandoCon(s.caja, x.a.v.Traduce("compare.zoomIn")).Tapped(&fyne.PointEvent{})
	x.quiereMirar("la mesa", 1, 0, 0, 0)
	if z := s.vista.suya.Z; z != deUnaVez {
		t.Errorf("la suya se queda a %v", z)
	}
	if ahora := x.e.taller.vivos["zoom:segunda"].(*ui.Boton).Texto; ahora == antes || antes == "0 %" {
		t.Errorf("decía %q y dice %q", antes, ahora)
	}
	en := fyne.NewPos(s.vista.todo.Width/2, s.vista.todo.Height/2)
	s.vista.Scrolled(&fyne.ScrollEvent{PointEvent: fyne.PointEvent{Position: en}, Scrolled: fyne.NewDelta(0, 100*float32(math.Log(4)))})
	s.vista.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: en.AddXY(10, 5)}, Dragged: fyne.NewDelta(10, 5)})
	s.vista.DragEnd()
	if c := s.vista.suya.centro(s.vista.hueco); math.Abs(s.vista.suya.Z-6) > 0.001 || math.Abs(c[0]-10) > 0.1 || math.Abs(c[1]-5) > 0.1 {
		t.Errorf("con la rueda y arrastrando queda a %v en %v", s.vista.suya.Z, c)
	}
	// La tarjeta se lleva por su cabecera, sin salirse, y se estira por la esquina.
	var partes []*deTarjeta
	recorrer(s.caja, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if d, es := o.(*deTarjeta); es {
			partes = append(partes, d)
		}
	})
	if len(partes) != 2 {
		t.Fatalf("hay %d sitios de los que tirar", len(partes))
	}
	mide, estaba := s.caja.Size(), s.caja.Position()
	partes[0].Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(30, 20)})
	if s.caja.Position() != estaba.AddXY(30, 20) || s.caja.Size() != mide {
		t.Errorf("llevada queda en %v y mide %v", s.caja.Position(), s.caja.Size())
	}
	partes[0].Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-3000, -3000)})
	if s.caja.Position() != (fyne.Position{}) {
		t.Errorf("se sale a %v", s.caja.Position())
	}
	partes[1].Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(40, 30)})
	if s.caja.Size() != mide.AddWidthHeight(40, 30) {
		t.Errorf("estirada mide %v", s.caja.Size())
	}
	partes[1].Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(-3000, -3000)})
	if g := s.caja.Size(); g.Width < 100 || g.Height < 100 {
		t.Errorf("se queda en nada: %v", g)
	}
	x.a.pintarEditor()
	if x.e.taller.mirando.segunda != s || s.vista.suya.Z < 5 {
		t.Error("al repintar el editor se empieza de nuevo")
	}
	mandoCon(s.caja, x.a.v.Traduce("viewer.close")).Tapped(&fyne.PointEvent{})
	if x.e.taller.mirando.segunda != nil || len(x.e.lienzo.copias) != 0 {
		t.Error("cerrada sigue ahí")
	}
}

func TestDeMuyCercaSeVenLosPixeles(t *testing.T) {
	x := aMirar(t, 'v')
	rayas := func() bool {
		x.e.lienzo.mu.Lock()
		defer x.e.lienzo.mu.Unlock()
		return x.e.lienzo.desdeAqui(1).rayas
	}
	if rayas() {
		t.Error("de lejos ya se ven")
	}
	x.delZoom("800 %")
	if !rayas() {
		t.Error("al 800 % no se ven")
	}
	x.delMenu("editor.pixelGrid")
	if rayas() || leerAyudas(x.a.leerPersonal(claveAyudas)).Ver[verPixeles] {
		t.Error("no se quitan")
	}
}

// TestGiradaNoHayReglas: están derechas, y la foto no.
func TestGiradaNoHayReglas(t *testing.T) {
	x := aMirar(t, 'v')
	x.conPrefs(func(p *vistaDeAyudas) { p.Ver[verReglas] = true })
	hay := func() (n int) {
		recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if _, es := o.(*reglaDelLienzo); es {
				n++
			}
		})
		return n
	}
	if hay() != 3 {
		t.Fatal("no se ven las reglas")
	}
	x.runas(".")
	if hay() != 0 {
		t.Error("girada, siguen ahí")
	}
	x.runas(",")
	if hay() != 3 {
		t.Error("derecha, no vuelven")
	}
}

// ---- Con los dedos ----

func (x *conPinceles) dedo(id int, a, b float32) *mobile.TouchEvent {
	return &mobile.TouchEvent{ID: id, PointEvent: fyne.PointEvent{Position: x.enLaMesa(a, b)}}
}

func TestDosDedosAmplianYLlevan(t *testing.T) {
	x := aMirar(t, 'b')
	l := x.e.lienzo
	verA(l, 200)
	l.TouchDown(x.dedo(1, -50, 0))
	x.llevar(150, 150, 160, 150)
	l.TouchDown(x.dedo(2, 50, 0))
	if len(x.e.receta.Pasos) != 0 {
		t.Error("lo que había empezado un dedo se queda")
	}
	l.TouchMoved(x.dedo(1, -100, 0))
	l.TouchMoved(x.dedo(2, 100, 0))
	x.quiereMirar("abriéndolos", 4, 0, 0, 0)
	l.TouchMoved(x.dedo(1, -80, 10))
	l.TouchMoved(x.dedo(2, 120, 10))
	x.quiereMirar("llevándolos", 4, 20, 10, 0)
	l.TouchUp(x.dedo(2, 120, 10))
	l.TouchMoved(x.dedo(1, 0, 0))
	x.quiereMirar("con uno solo", 4, 20, 10, 0)
	// Con otros dos distintos no pega un salto.
	l.TouchDown(x.dedo(2, 50, 0))
	l.TouchDown(x.dedo(4, 300, 200))
	l.TouchUp(x.dedo(1, 0, 0))
	l.TouchMoved(x.dedo(2, 55, 0))
	x.quiereMirar("al levantar uno de tres", 4, 20, 10, 0)
	l.TouchUp(x.dedo(4, 300, 200))
	x.llevar(150, 150, 170, 150)
	l.DragEnd()
	if len(x.e.receta.Pasos) != 0 {
		t.Error("el que queda pinta")
	}
	l.TouchDown(x.dedo(3, 0, 0))
	x.trazar(150, 150, 160, 150)
	if len(x.e.receta.Pasos) != 1 {
		t.Error("después ya no se pinta")
	}
}

// ---- Con más píxeles ----

func TestQueCopiaHaceFalta(t *testing.T) {
	foto := image.Pt(6000, 4000)
	for _, c := range []struct {
		pide   float64
		copia  int
		mide   image.Point
		entera bool
		sale   int
	}{
		{2300, 2048, foto, true, 2048},
		{2400, 2048, foto, true, 3200},
		{4000, 2048, foto, true, 6000},
		{4000, 2048, foto, false, 3200},
		{9000, 2048, image.Pt(9000, 3000), true, 3200},
		{9000, 2048, image.Pt(8000, 6000), true, 3200},
		{9000, 1200, image.Pt(1200, 800), true, 1200},
		{9000, 2048, image.Pt(2600, 2000), false, 2600},
	} {
		if sale := ladoPara(c.pide, c.copia, c.mide, c.entera); sale != c.sale {
			t.Errorf("para %v de una de %v con %d hace falta %d, y no %d", c.pide, c.mide, c.copia, c.sale, sale)
		}
	}
}

// ponerCopia edita con esa la foto que de verdad mide eso.
func ponerCopia(a *App, m *image.NRGBA, mide image.Point) {
	a.ed.parteDe(m, mide)
	a.ed.fuente = nil
	a.pintarEditor()
}

// TestDeCercaLlegaLaCopiaConMasDetalle: solo al ampliar, una vez, y sin cambiar con la que se edita.
func TestDeCercaLlegaLaCopiaConMasDetalle(t *testing.T) {
	a, s, _, e := editorEnVentana(t)
	id := e.foto.ID
	s.mu.Lock()
	s.imagenes[id] = lisa(3200, 2400, roja)
	s.mu.Unlock()
	grandes := func() (n int) {
		for _, p := range s.vistas() {
			if strings.HasPrefix(p, "GET assets variants/grande "+id) {
				n++
			}
		}
		return n
	}
	e.foto.SizeBytes = 1 << 40 // el fichero no cabe
	ponerCopia(a, lisa(400, 300, gris), image.Pt(3200, 2400))
	cerca := func() color.NRGBA {
		l := e.lienzo
		m := test.WidgetRenderer(l).(*lienzoEditorRenderer).generar(int(l.Size().Width), int(l.Size().Height))
		c := m.Bounds().Max.Div(2)
		return color.NRGBAModel.Convert(m.At(c.X, c.Y)).(color.NRGBA)
	}
	if c := cerca(); grandes() != 0 || c != gris {
		t.Fatalf("entera ya se ha pedido %d veces, y se ve %v", grandes(), c)
	}
	verA(e.lienzo, 100)
	llegar()
	llegar()
	if c := cerca(); grandes() != 1 || c != roja {
		t.Fatalf("de cerca se ha pedido %d veces, y se ve %v", grandes(), c)
	}
	if e.original.Rect.Dx() != 400 {
		t.Error("se cambia con la que se edita")
	}
	e.lienzo.mirar(func(v mirada, h huecoDeFoto) mirada { return v.corrida(h, 30, 0) })
	llegar()
	if grandes() != 1 {
		t.Error("se vuelve a pedir por moverse")
	}
	// Lo que se le hace se ve también en ella.
	a.moverAjuste(api.PasoExposicion, -1)
	a.pintarEditor()
	llegar()
	llegar()
	if c := cerca(); c.R >= roja.R {
		t.Errorf("con el ajuste se ve %v", c)
	}
	verEntera(e.lienzo)
	if e.detalle != nil || e.lienzo.cerca.pintada != nil {
		t.Error("entera sigue en memoria")
	}
	if c := cerca(); c.G != c.R {
		t.Errorf("entera se ve %v, y no la que se edita", c)
	}
}

// TestLaSegundaVistaTambienTraeLaQueLeFalta: puede verse más de cerca que la mesa.
func TestLaSegundaVistaTambienTraeLaQueLeFalta(t *testing.T) {
	a, s, _, e := editorEnVentana(t)
	s.mu.Lock()
	s.imagenes[e.foto.ID] = lisa(3200, 2400, roja)
	s.mu.Unlock()
	e.foto.SizeBytes = 1 << 40
	ponerCopia(a, lisa(400, 300, gris), image.Pt(3200, 2400))
	e.taller.alternarSegunda()
	vista := e.taller.mirando.segunda.vista
	verA(vista, 100)
	llegar()
	llegar()
	if !e.lienzo.encajada() || e.lienzo.cerca.lado != 3200 {
		t.Fatalf("se queda con la de %d", e.lienzo.cerca.lado)
	}
	w, h := vista.Size().Components()
	if c := color.NRGBAModel.Convert(vista.generar(int(w), int(h)).At(int(w/2), int(h/2))).(color.NRGBA); c != roja {
		t.Errorf("se ve %v", c)
	}
}

// TestDeQueFotoSePintaDeCerca: la grande si la hay, y la de editar solo si da más que la entera.
func TestDeQueFotoSePintaDeCerca(t *testing.T) {
	copia, grande := lisa(800, 600, gris), lisa(1600, 1200, gris)
	for _, c := range []struct {
		que      string
		grande   *image.NRGBA
		hoja     image.Point
		tardo    time.Duration
		vale     bool
		encajado float64
		quiere   *image.NRGBA
	}{
		{que: "sin nada mejor", hoja: grande.Rect.Size(), encajado: 800},
		{que: "la foto entera se ve en pequeño", hoja: grande.Rect.Size(), encajado: 700, quiere: copia},
		{que: "la entera se ve estirada", hoja: grande.Rect.Size(), encajado: 900},
		{que: "la entera se ve estirada, y no hay más", hoja: copia.Rect.Size(), encajado: 900, quiere: copia},
		{que: "ha llegado la grande", grande: grande, hoja: grande.Rect.Size(), encajado: 700, quiere: grande},
		{que: "la grande tarda: antes, la otra", grande: grande, hoja: grande.Rect.Size(), tardo: time.Second, encajado: 700, quiere: copia},
		{que: "la grande tarda, y la otra ya está", grande: grande, hoja: grande.Rect.Size(), tardo: time.Second, vale: true, encajado: 700, quiere: grande},
		{que: "la grande tarda, y la otra no da más", grande: grande, hoja: grande.Rect.Size(), tardo: time.Second, encajado: 800, quiere: grande},
	} {
		d := detalleDeCerca{grande: c.grande, tardo: c.tardo}
		if hay := d.deCual(copia, deCerca{de: copia, hoja: c.hoja}, c.vale, c.encajado); hay != c.quiere {
			t.Errorf("%s: sale otra", c.que)
		}
	}
}

// TestDeCercaLasOtrasFotosEstanAlDia: si llega una, se vuelve a pintar con ella.
func TestDeCercaLasOtrasFotosEstanAlDia(t *testing.T) {
	a, s, _, e := sobreGris(t)
	ponerCopia(a, lisa(1600, 800, gris), image.Pt(1600, 800))
	elegirla(t, a, model.PasoImagen, s.fotos[1].ID)
	pulsarNombrado(t, e, a.v.Traduce("editor.fitFill"))
	verA(e.lienzo, 100)
	llegar()
	enMedio := func() color.NRGBA { return e.lienzo.cerca.pintada.NRGBAAt(800, 400) }
	if e.lienzo.cerca.lado != 1600 || enMedio() != roja {
		t.Fatalf("de cerca hay %v", enMedio())
	}
	a.llegaOtra(s.fotos[1].ID, otraFoto{img: lisa(100, 100, azul), conocida: true})
	a.pintarEditor()
	llegar()
	if e.lienzo.cerca.pintada == nil || enMedio() != azul {
		t.Error("de cerca se ve la de antes")
	}
}

// TestEnElTelefonoNoSePideMas: ni se nota ni cabe.
func TestEnElTelefonoNoSePideMas(t *testing.T) {
	a, s, _, e := editorEnVentana(t)
	t.Cleanup(ui.TactilDePrueba(true))
	ponerCopia(a, lisa(400, 300, gris), image.Pt(3200, 2400))
	verA(e.lienzo, 100)
	llegar()
	if slices.ContainsFunc(s.vistas(), func(p string) bool { return strings.Contains(p, "variants/grande") }) {
		t.Error("se pide")
	}
	if e.lienzo.mirada().Z <= 1 {
		t.Error("no se amplía")
	}
}

// ---- Lo que se pinta ----

// enLaPantalla es lo que se ve en ese punto de la mesa.
func (x *conPinceles) enLaPantalla(p fyne.Position) color.NRGBA {
	l := x.e.lienzo
	m := test.WidgetRenderer(l).(*lienzoEditorRenderer).generar(int(l.Size().Width), int(l.Size().Height))
	return color.NRGBAModel.Convert(m.At(int(p.X), int(p.Y))).(color.NRGBA)
}

// TestAmpliadaSePintaCadaPixelEnSuSitio: también girada, y las formas de encima.
func TestAmpliadaSePintaCadaPixelEnSuSitio(t *testing.T) {
	x := aMirar(t, 'v')
	m := lisa(400, 300, gris)
	m.SetNRGBA(130, 90, roja)
	ponerFoto(x.a, m)
	x.conPrefs(func(p *vistaDeAyudas) { p.Ver[verPixeles] = false })
	for _, giro := range []float64{0, 30, -120} {
		x.e.lienzo.mirar(func(_ mirada, h huecoDeFoto) mirada {
			return h.mirandoA(punto{131.0 / 400, 92.0 / 300}, 12, giro)
		})
		for _, c := range []struct {
			x, y float64
			es   color.NRGBA
		}{{130.5, 90.5, roja}, {130.15, 90.15, roja}, {130.85, 90.85, roja}, {129.85, 90.5, gris}, {131.15, 90.5, gris}, {130.5, 91.15, gris}, {130.5, 89.85, gris}} {
			p := x.e.lienzo.desdeMarco(enPuntos(c.x, c.y))
			if hay := x.enLaPantalla(p); hay != c.es {
				t.Errorf("a %v°, el píxel de %v, %v se ve %v", giro, c.x, c.y, hay)
			}
		}
	}
	// La raya de los píxeles va entre ellos.
	x.conPrefs(func(p *vistaDeAyudas) { p.Ver[verPixeles] = true })
	verGirada(x.e.lienzo, 0)
	if x.enLaPantalla(x.e.lienzo.desdeMarco(enPuntos(134.02, 90.5))) == gris || x.enLaPantalla(x.e.lienzo.desdeMarco(enPuntos(134.5, 90.5))) != gris {
		t.Error("la raya no cae entre dos píxeles")
	}
}

// TestDeCercaTambienHayCortina: a la izquierda, sin lo que se le ha hecho.
func TestDeCercaTambienHayCortina(t *testing.T) {
	x := aMirar(t, 'v', deAjuste())
	x.a.alternarCortina()
	verA(x.e.lienzo, 200)
	izquierda, derecha := x.enLaPantalla(x.enLaMesa(-60, 0)), x.enLaPantalla(x.enLaMesa(60, 0))
	if izquierda != gris || derecha.R <= gris.R {
		t.Errorf("a la izquierda se ve %v y a la derecha %v", izquierda, derecha)
	}
}

// TestElPlanoYLaSegundaVistaEnsenyanLoMismo: y el plano vela lo que no se ve en la mesa.
func TestElPlanoYLaSegundaVistaEnsenyanLoMismo(t *testing.T) {
	x := aMirar(t, 'v')
	ponerFoto(x.a, mitades(400, 300))
	x.delZoom("editor.navigator")
	x.delZoom("editor.secondView")
	plano, segunda := x.e.taller.mirando.plano, x.e.taller.mirando.segunda.vista
	x.e.lienzo.mirar(func(_ mirada, h huecoDeFoto) mirada { return h.mirandoA(punto{0.25, 0.25}, 6, 0) })
	enElPlano := func(a, b float64) uint8 {
		w, h := plano.Size().Components()
		m := plano.generar(int(w), int(h))
		return color.NRGBAModel.Convert(m.At(int(a*float64(w)), int(b*float64(h)))).(color.NRGBA).R
	}
	if dentro, fuera, negro := enElPlano(0.25, 0.25), enElPlano(0.25, 0.9), enElPlano(0.75, 0.5); dentro != 255 || fuera > 200 || fuera < 100 || negro != 0 {
		t.Errorf("en el plano, dentro se ve %v, fuera %v y lo negro %v", dentro, fuera, negro)
	}
	w, h := segunda.Size().Components()
	m := segunda.generar(int(w), int(h))
	if a, b := m.At(int(w/2-10), int(h/2)), m.At(int(w/2+10), int(h/2)); color.NRGBAModel.Convert(a).(color.NRGBA).R != 255 || color.NRGBAModel.Convert(b).(color.NRGBA).R != 0 {
		t.Errorf("en la segunda, a un lado %v y al otro %v", a, b)
	}
}

// TestDeCercaSePintaAparte: mientras se hace se ve la de antes, y la que ya no toca se deja.
func TestDeCercaSePintaAparte(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerCopia(a, lisa(1600, 1200, gris), image.Pt(1600, 1200))
	var cola []func()
	a.lanzar = func(f func()) { cola = append(cola, f) }
	verA(e.lienzo, 100)
	if len(cola) != 1 || !e.detalle.pintando || e.lienzo.cerca.pintada != nil {
		t.Fatalf("hay %d en marcha", len(cola))
	}
	x := &conPinceles{&seleccionando{t: t, a: a, e: e}, ""}
	if c := x.enLaPantalla(x.enLaMesa(0, 0)); c != gris {
		t.Errorf("mientras se ve %v", c)
	}
	a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{deAjuste()}})
	if len(cola) != 1 {
		t.Errorf("se hacen %d a la vez", len(cola))
	}
	for i := 0; i < len(cola); i++ {
		cola[i]()
		llegar()
	}
	if len(cola) != 2 || !e.lienzo.cerca.vale(e.lienzo) || e.lienzo.cerca.lado != 1600 {
		t.Errorf("tras %d queda la de %d", len(cola), e.lienzo.cerca.lado)
	}
	if c := x.enLaPantalla(x.enLaMesa(0, 0)); c.R <= gris.R {
		t.Errorf("al acabar se ve %v", c)
	}
	// Si es de las que tardan, cambiar algo deja la que se estaba haciendo.
	e.detalle.tardo = 2 * enNada
	otra := func(v float64) { a.moverAjuste(api.PasoExposicion, v); a.pintarEditor() }
	otra(-1)
	otra(-2)
	hecha := len(cola)
	cola[hecha-1]()
	llegar()
	if e.lienzo.cerca.vale(e.lienzo) || len(cola) != hecha+1 {
		t.Fatalf("la que se deja vale, o no se empieza otra: %d de %d", len(cola), hecha+1)
	}
	if e.lienzo.cerca.con.Igual(e.receta) || valorDe(e.lienzo.cerca.con, api.PasoExposicion) == -1 {
		t.Error("se enseña la que se ha dejado a medias")
	}
	cola[hecha]()
	llegar()
	if !e.lienzo.cerca.vale(e.lienzo) {
		t.Error("la última no llega")
	}
	// Y mientras se arrastra un mando no se empieza ninguna, hasta soltarlo.
	e.lienzo.cerca.tardo = 2 * enNada
	e.lienzo.PonerDeprisa(true)
	a.cambiarReceta(conValor(e.receta, api.PasoExposicion, -3))
	a.pintarEditor()
	if len(cola) != hecha+1 {
		t.Error("tardando, se rehace a cada movimiento")
	}
	e.lienzo.PonerDeprisa(false)
	if len(cola) != hecha+2 {
		t.Fatal("al soltarlo no se pinta")
	}
	cola[hecha+1]()
	llegar()
	// Cerrar a medias la deja.
	verEntera(e.lienzo)
	verA(e.lienzo, 100)
	vida := e.detalle
	a.cerrarEditor()
	cola[len(cola)-1]()
	llegar()
	if !vida.pintando || e.lienzo.cerca.pintada != nil {
		t.Error("lo que sale con el editor cerrado se enseña")
	}
}
