// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// pintaBarra pinta una barra roja de 20 % × 10 % centrada en el escenario, con el giro
// que se le pida, y devuelve la caja de píxeles donde sale el rojo.
func pintaBarra(t *testing.T, rot string) (w, h, cx, cy int) {
	t.Helper()
	m, err := Leer([]byte(`{"slides":[{"id":"s","boxes":[{"id":"b","x":40,"y":45,"w":20,"h":10,` +
		`"kind":"shape","shape":"rect","fill":"#FF0000","stroke":"transparent","html":""` + rot + `}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	l := NuevoLienzo(m, 0)
	l.Resize(fyne.NewSize(400, 400))
	img := pinta(t, 400, 400, l)
	guarda(t, "diapos-barra"+map[bool]string{true: "-girada", false: ""}[rot != ""]+".png", img)
	x0, x1, y0, y1 := caja(img, color.NRGBA{R: 255, A: 255})
	if x1 < 0 {
		t.Fatalf("no se pintó la barra (rot %q)", rot)
	}
	return x1 - x0 + 1, y1 - y0 + 1, (x0 + x1) / 2, (y0 + y1) / 2
}

// Una caja con `rot` se pinta girada sobre su centro, como la `rotate` de la web: la
// barra apaisada girada 90° sale de pie, con el mismo centro y las medidas cambiadas.
func TestLaCajaGiradaSePintaGiradaSobreSuCentro(t *testing.T) {
	w0, h0, cx0, cy0 := pintaBarra(t, "")
	if w0 <= h0 {
		t.Fatalf("la barra sin girar mide %dx%d: tenía que ser apaisada", w0, h0)
	}
	w, h, cx, cy := pintaBarra(t, `,"rot":90`)
	if h <= w {
		t.Errorf("girada 90° mide %dx%d: tenía que salir de pie", w, h)
	}
	if d := w - h0; d < -3 || d > 3 {
		t.Errorf("girada, el ancho %d tenía que ser el alto de antes (%d)", w, h0)
	}
	if d := h - w0; d < -3 || d > 3 {
		t.Errorf("girada, el alto %d tenía que ser el ancho de antes (%d)", h, w0)
	}
	if dx, dy := cx-cx0, cy-cy0; dx < -2 || dx > 2 || dy < -2 || dy > 2 {
		t.Errorf("el centro se movió de (%d,%d) a (%d,%d)", cx0, cy0, cx, cy)
	}
}

// El giro se conserva al releer y volver a guardar: sin el campo, un documento con una
// caja girada en la web se abriría de solo lectura (Fiel).
func TestElGiroSeConservaAlGuardar(t *testing.T) {
	crudo := []byte(`{"slides":[{"id":"s","boxes":[{"id":"b","x":1,"y":2,"w":3,"h":4,"html":"","rot":30}]}]}`)
	m, err := Leer(crudo)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Fiel(crudo) {
		t.Errorf("no es fiel: %v", m.NoFiel(crudo))
	}
	if g := GiroDe(m.Diapos[0].Cajas[0]); g != 30 {
		t.Errorf("GiroDe = %v, quiero 30", g)
	}
	for _, c := range []struct{ in, want float64 }{{-90, 270}, {720, 0}, {359.9999, 0}} {
		if g := GiroDe(Caja{Giro: c.in}); g != c.want {
			t.Errorf("GiroDe(%v) = %v, quiero %v", c.in, g, c.want)
		}
	}
}

// Captura para mirar con los ojos: un título girado 30° y una imagen de forma girada.
func TestCapturaDeCajasGiradas(t *testing.T) {
	m, err := Leer([]byte(`{"slides":[{"id":"s","boxes":[` +
		`{"id":"t","x":10,"y":30,"w":45,"h":20,"html":"<h1>Girada 30°</h1>","rot":30},` +
		`{"id":"f","x":60,"y":30,"w":25,"h":30,"kind":"shape","shape":"ellipse","fill":"#2563EB","html":"<p>Forma</p>","rot":315}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	l := NuevoLienzo(m, 0)
	l.Resize(fyne.NewSize(600, 400))
	img := pinta(t, 600, 400, l)
	guarda(t, "diapos-cajas-giradas.png", img)
	if cuentaTinta(img, color.NRGBA{R: 255, G: 255, B: 255, A: 255}) == 0 {
		t.Fatal("no se pintó nada")
	}
}

// TestLaSombraSeDifuminaPorDebajo: el `drop-shadow` de la web asoma por debajo de la caja, se
// apaga al alejarse y no tapa lo de alrededor.
//
// VISTO EN ROJO (2026-12-22): el desenfoque de `ui` es de imágenes opacas y la sombra salía
// como un marco negro macizo.
func TestLaSombraSeDifuminaPorDebajo(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	draw.Draw(img, image.Rect(20, 20, 60, 60), image.NewUniform(color.NRGBA{R: 255, A: 255}), image.Point{}, draw.Src)
	s := dibujo.ConSombra(img, 1)
	alfa := func(x, y int) uint8 { return s.NRGBAAt(x, y).A }
	if c := s.NRGBAAt(40, 40); c != (color.NRGBA{R: 255, A: 255}) {
		t.Errorf("la caja se pinta encima, y es %v", c)
	}
	if a, b, c := alfa(40, 62), alfa(40, 68), alfa(40, 78); a <= b || b == 0 || a > dibujo.SombraAlfa || c != 0 {
		t.Errorf("hacia abajo la sombra va %d, %d, %d", a, b, c)
	}
	if alfa(40, 62) <= alfa(40, 17) || alfa(2, 2) != 0 {
		t.Errorf("abajo %d, arriba %d, en la esquina %d", alfa(40, 62), alfa(40, 17), alfa(2, 2))
	}
}

// Redimensionar una caja girada da lo mismo que en la web.
func TestRedimensionarGiradaComoLaWeb(t *testing.T) {
	var v struct {
		Arrastres []struct {
			Caja     Caja
			Arrastre [2]float64
			Queda    Caja
		}
		Teclas []struct {
			Caja  Caja
			Crece [2]float64
			Queda Caja
		}
	}
	crudo, err := os.ReadFile("../../frontend/packages/office/test/vectores/diapos-girar.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	igual := func(c, quiero Caja) {
		t.Helper()
		for i, d := range []float64{c.X - quiero.X, c.Y - quiero.Y, c.W - quiero.W, c.H - quiero.H} {
			if math.Abs(d) > 0.0101 {
				t.Errorf("medida %d: %+v, quiero %+v", i, rectDe(c), rectDe(quiero))
				return
			}
		}
	}
	if len(v.Arrastres) == 0 || len(v.Teclas) == 0 {
		t.Fatal("sin vectores")
	}
	for _, x := range v.Arrastres {
		c := x.Caja
		redimensionarGirada(&c, x.Caja, x.Arrastre[0], x.Arrastre[1], 540)
		igual(c, x.Queda)
	}
	for _, x := range v.Teclas {
		m := &Modelo{Diapos: []Diapo{{ID: "s", Cajas: []Caja{x.Caja}}}}
		m.Diapos[0].Cajas[0].ID = "c"
		m.Redimensionar(0, "c", x.Caja.W+x.Crece[0], x.Caja.H+x.Crece[1])
		igual(m.Diapos[0].Cajas[0], x.Queda)
	}
}

// El asa de giro: arrastrarla gira la caja con el puntero, Mayús la deja en múltiplos de 15°, todo
// el gesto es un paso de deshacer y cancelarlo la deja como estaba. Girada, sus tiradores van con
// ella y las esquinas de su recuadro que no cubre no son suyas.
func TestElAsaDeGiroGiraLaCaja(t *testing.T) {
	e, _, _ := montar(t, conFormas)
	test.Tap(marcoDe(t, e, "f"))
	k := e.escenario.Escala
	giro := func() float64 { return GiroDe(*e.m.caja(0, "f")) }
	// Del asa (encima de la caja) al lado derecho, a la misma distancia del centro: 90°.
	alto := 0.2*e.m.AltoEscenario()*k/2 + arribaAsaGiro*k
	a := asaDe(t, e, gestoGirar)
	for range 4 {
		a.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: alto / 4, DY: alto / 4}})
	}
	a.DragEnd()
	if g := giro(); math.Abs(g-90) > 0.01 {
		t.Fatalf("girada %v y tocaba 90", g)
	}
	// Los tiradores van con ella: el de girar, a la derecha.
	c := e.m.caja(0, "f")
	centro := fyne.NewPos(float32(c.X+c.W/2)/100*AnchoEscenario*k, float32(c.Y+c.H/2)/100*e.m.AltoEscenario()*k)
	a = asaDe(t, e, gestoGirar)
	if p := a.Position().AddXY(a.Size().Width/2, a.Size().Height/2); math.Abs(float64(p.X-centro.X-alto)) > 0.5 || math.Abs(float64(p.Y-centro.Y)) > 0.5 {
		t.Errorf("el asa de giro está en %v, y el centro de la caja en %v", p, centro)
	}
	e.Deshacer(false)
	if g := giro(); g != 0 {
		t.Errorf("deshacer un gesto deja el giro en %v", g)
	}
	// Con Mayús, de 15 en 15.
	a = asaDe(t, e, gestoGirar)
	a.MouseDown(&desktop.MouseEvent{Modifier: fyne.KeyModifierShift})
	x, y := dibujo.Girar(0, -float64(alto), 40)
	a.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: float32(x), DY: float32(y) + alto}})
	if g := giro(); g != 45 {
		t.Errorf("con Mayús, a 40° queda en %v y tocaba 45", g)
	}
	a.CancelarArrastre()
	if g := giro(); g != 0 {
		t.Errorf("cancelar deja el giro en %v", g)
	}
	a.DragEnd()

	// Una caja ancha a 45°: la esquina de su recuadro no es suya.
	e.m.caja(0, "f").Giro = 45
	e.recomponer()
	m := marcoDe(t, e, "f")
	m.Tapped(&fyne.PointEvent{Position: fyne.NewPos(1, 1)})
	if e.sel != "" {
		t.Errorf("pulsar fuera de la caja girada elige %q", e.sel)
	}
	m = marcoDe(t, e, "f")
	m.Tapped(&fyne.PointEvent{Position: fyne.NewPos(m.Size().Width/2, m.Size().Height/2)})
	if e.sel != "f" {
		t.Errorf("pulsar en la caja girada elige %q", e.sel)
	}
}

// Los tiradores amarillos: arrastrar uno retoca la forma, girada y del revés también, en un paso de
// deshacer, y cancelar la deja como estaba.
func TestLosTiradoresAmarillosRetocanLaForma(t *testing.T) {
	e, _, _ := montar(t, strings.Replace(conFormas, `"shape":"rect"`, `"shape":"roundRect","rot":90,"flipH":true`, 1))
	e.SeleccionarSolo("f")
	forma := func() string { return e.m.caja(0, "f").Forma }
	k := e.escenario.Escala
	// Su lado menor son 108 px, menos dos de aire a cada lado; hacia arriba es hacia dentro.
	paso := fyne.Delta{DX: 30, DY: -0.1 * 104 * k}
	a := asaDe(t, e, gestoAjuste)
	if r := a.AccessibilityLabel(); r != "Ajustar la forma (1)" {
		t.Errorf("se llama %q", r)
	}
	for range 2 {
		a.Dragged(&fyne.DragEvent{Dragged: paso})
	}
	a.DragEnd()
	if v := escena.AjustesDe(forma()); len(v) != 1 || v[0] < 36660 || v[0] > 36674 {
		t.Fatalf("queda %q", forma())
	}
	hecha := forma()
	a = asaDe(t, e, gestoAjuste)
	a.Dragged(&fyne.DragEvent{Dragged: paso})
	if forma() == hecha {
		t.Error("arrastrarla no se ve mientras")
	}
	a.CancelarArrastre()
	a.DragEnd()
	if forma() != hecha {
		t.Errorf("cancelar la deja en %q", forma())
	}
	e.Deshacer(false)
	if forma() != "roundRect" {
		t.Errorf("deshacer un gesto la deja en %q", forma())
	}
	e.SeleccionarSolo("g")
	for _, o := range test.WidgetRenderer(e.capa).Objects() {
		if _, ok := o.(*asaAmarilla); ok {
			t.Error("una elipse no se retoca")
		}
	}
}

// Con el teclado, un tirador amarillo coge el foco y no lo pierde al moverse: la flecha lo lleva por su
// eje, hacia donde se ve, y Mayús, más lejos. Lo demás es del escenario.
func TestLosTiradoresAmarillosSeMuevenConElTeclado(t *testing.T) {
	e, _, w := montar(t, strings.Replace(conFormas, `"shape":"rect"`, `"shape":"roundRect"`, 1))
	e.SeleccionarSolo("f")
	asaDe(t, e, gestoAjuste)
	a := e.capa.amarillas[0]
	lz := w.Canvas()
	lz.Focus(a)
	if lz.Focused() != a || !a.enfocada {
		t.Fatal("no coge el foco")
	}
	ajuste := func() int {
		t.Helper()
		v := escena.AjustesDe(e.m.caja(0, "f").Forma)
		if len(v) != 1 {
			t.Fatalf("la forma es %q", e.m.caja(0, "f").Forma)
		}
		return v[0]
	}
	tecla := func(k fyne.KeyName) { a.TypedKey(&fyne.KeyEvent{Name: k}) }
	x := e.m.caja(0, "f").X
	tecla(fyne.KeyRight)
	uno := ajuste()
	if uno <= 16667 || e.capa.amarillas[0] != a || lz.Focused() != a || e.m.caja(0, "f").X != x {
		t.Errorf("la flecha deja el ajuste en %d y la forma en %v; ¿sigue el foco? %v", uno, e.m.caja(0, "f").X, lz.Focused() == a)
	}
	a.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	tecla(fyne.KeyDown)
	a.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	if d := ajuste() - uno; d < 4*(uno-16667) || d > 6*(uno-16667) {
		t.Errorf("con Mayús anda %d y sin él, %d", d, uno-16667)
	}
	e.Deshacer(false)
	if f := e.m.caja(0, "f").Forma; f != "roundRect" {
		t.Errorf("las flechas seguidas se deshacen de una vez, y queda %q", f)
	}
	tecla(fyne.KeyEscape)
	if lz.Focused() != e.capa || e.sel != "f" {
		t.Error("Escape tenía que volver al escenario, con la forma elegida")
	}
	lz.Focus(e.capa.amarillas[0])
	e.capa.amarillas[0].TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if e.m.caja(0, "f") != nil {
		t.Error("Supr borra la forma")
	}
}

// Girar con varias elegidas gira cada una sobre su centro, y lo mismo.
func TestGirarVariasCajas(t *testing.T) {
	e, _, _ := montar(t, conFormas)
	e.m.caja(0, "g").Giro = 10
	e.SeleccionarSolo("f")
	e.Alternar("g")
	alto := 0.2*e.m.AltoEscenario()*e.escenario.Escala/2 + arribaAsaGiro*e.escenario.Escala
	a := asaDe(t, e, gestoGirar)
	a.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: alto, DY: alto}})
	a.DragEnd()
	for id, quiero := range map[string]float64{"f": 90, "g": 100, "t": 0} {
		if g := GiroDe(*e.m.caja(0, id)); math.Abs(g-quiero) > 0.01 {
			t.Errorf("%s: %v, quiero %v", id, g, quiero)
		}
	}
}

// Captura para mirar: la caja girada elegida, con su marco y sus tres tiradores.
func TestCapturaDelAsaDeGiro(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	e, _, w := montar(t, conFormas)
	e.m.caja(0, "f").Giro = 30
	e.SeleccionarSolo("f")
	e.recomponer()
	guardaLienzo(t, "diapos-asa-giro.png", w.Canvas())
}
