// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// paraPresentar: la segunda está oculta, la primera lleva notas y un enlace en su mitad
// izquierda, y la tercera dos animaciones.
const paraPresentar = `{"slides":[` +
	`{"id":"a","boxes":[{"id":"l","x":0,"y":0,"w":50,"h":100,"html":"<p>web</p>","link":"https://example.org/a"},` +
	`{"id":"m","x":50,"y":0,"w":50,"h":50,"html":"<p>malo</p>","link":"javascript:alert(1)"}],"notes":"notas secretas"},` +
	`{"id":"b","boxes":[],"hidden":true},` +
	`{"id":"c","boxes":[{"id":"x","x":10,"y":10,"w":20,"h":20,"kind":"shape","shape":"rect","html":"","anims":[{"type":"fade","order":1},{"type":"fade-out","order":2}]}]},` +
	`{"id":"d","boxes":[]}]}`

func presentando(t *testing.T, contenido string) (*Presentacion, fyne.Window) {
	t.Helper()
	m, err := Leer([]byte(contenido))
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPresentacion(m, 0, traductor(t))
	w := test.NewTempWindow(t, p)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(960, 540))
	return p, w
}

// sinTic quita el reloj de un segundo de la prueba.
func sinTic(t *testing.T) {
	t.Helper()
	antes := cadaSegundo
	cadaSegundo = func(func()) func() { return func() {} }
	t.Cleanup(func() { cadaSegundo = antes })
}

func diferencia(antes image.Image, w fyne.Window) int {
	n, _ := pixelesDistintos(antes, w.Canvas().Capture())
	return n
}

// aceptar pulsa el botón de confirmar (el último) del diálogo que está delante.
func aceptar(t *testing.T, w fyne.Window) {
	t.Helper()
	d := w.Canvas().Overlays().Top()
	if d == nil {
		t.Fatal("no hay ningún diálogo")
	}
	b := buscar[*ui.Boton](d)
	test.Tap(b[len(b)-1])
}

func TestLaCuadriculaAlPresentar(t *testing.T) {
	p, w := presentando(t, paraPresentar)
	salidas := 0
	p.AlSalir = func() { salidas++ }
	pulsa(p, fyne.KeyG, 'g')
	c := p.cuadricula
	if c == nil {
		t.Fatal("G no abre la cuadrícula")
	}
	// Las ocultas no salen; las notas, tampoco: son del ponente.
	indices := make([]int, 0, len(c.casillas))
	for _, k := range c.casillas {
		indices = append(indices, k.indice)
	}
	if !slices.Equal(indices, []int{0, 2, 3}) {
		t.Errorf("salen %v", indices)
	}
	for _, o := range test.LaidOutObjects(w.Content()) {
		if a, ok := o.(fyne.Accessible); ok && strings.Contains(a.AccessibilityLabel(), "secretas") {
			t.Error("la cuadrícula enseña las notas")
		}
	}
	guarda(t, "cuadricula.png", w.Canvas().Capture())

	// Las flechas son suyas y no pasan de diapositiva; Intro abre la elegida.
	p.Tecla(fyne.KeyRight)
	p.Tecla(fyne.KeyPageDown)
	if p.Diapo != 0 || c.elegida != 1 {
		t.Errorf("con la cuadrícula abierta va en la %d y elegida la %d", p.Diapo+1, c.elegida)
	}
	p.Tecla(fyne.KeyReturn)
	if p.Diapo != 2 || p.cuadricula != nil {
		t.Errorf("Intro lleva a la %d; abierta: %v", p.Diapo+1, p.cuadricula != nil)
	}
	// Número + Intro sigue siendo del número.
	pulsa(p, fyne.KeyG, 'g')
	pulsa(p, fyne.Key4, '4')
	p.Tecla(fyne.KeyReturn)
	if p.Diapo != 3 || p.cuadricula != nil {
		t.Errorf("«4 + Intro» lleva a la %d", p.Diapo+1)
	}
	// Escape cierra la cuadrícula; solo el siguiente termina.
	pulsa(p, fyne.KeyG, 'g')
	p.Tecla(fyne.KeyEscape)
	if p.cuadricula != nil || salidas != 0 {
		t.Error("Escape con la cuadrícula tiene que cerrarla y nada más")
	}
	p.Tecla(fyne.KeyEscape)
	if salidas != 1 {
		t.Error("el segundo Escape termina")
	}
	// Un clic en el hueco la cierra sin avanzar.
	p.Ir(0, 0)
	p.alternarCuadricula()
	test.Tap(p.cuadricula)
	if p.cuadricula != nil || p.Diapo != 0 {
		t.Error("el clic en el hueco la cierra y no avanza")
	}
	// Abrirla en una pantalla estrecha: dos columnas, y dentro del ancho.
	w.Resize(fyne.NewSize(390, 740))
	p.alternarCuadricula()
	a, b := p.cuadricula.casillas[0], p.cuadricula.casillas[1]
	if a.Position().Y != b.Position().Y || b.Position().X+b.Size().Width > 390 {
		t.Errorf("a 390 px: %v y %v de %v", a.Position(), b.Position(), b.Size())
	}
}

// Con la vista del moderador abierta, la cuadrícula sale en SU ventana y el público sigue
// viendo la diapositiva.
func TestLaCuadriculaDelModeradorNoLaVeElPublico(t *testing.T) {
	sinTic(t)
	p, w := presentando(t, paraPresentar)
	p.AlCambiarModerador = func(bool) {}
	p.alternarModerador()
	mod := NuevoModerador(p, "es")
	wm := test.NewTempWindow(t, mod)
	wm.Resize(fyne.NewSize(AnchoModerador, AltoModerador))
	limpia := w.Canvas().Capture()
	p.alternarCuadricula()
	mod.Refresh()
	tiene := func(w fyne.Window) bool {
		return slices.ContainsFunc(test.LaidOutObjects(w.Content()), func(o fyne.CanvasObject) bool {
			_, ok := o.(*cuadricula)
			return ok
		})
	}
	if tiene(w) || !tiene(wm) {
		t.Errorf("la cuadrícula está en la del público %v y en la del moderador %v", tiene(w), tiene(wm))
	}
	if d := diferencia(limpia, w); d > 4000 { // solo su botón, encendido
		t.Errorf("la pantalla del público ha cambiado en %d píxeles", d)
	}
	// Al cerrar la vista no se queda en la pantalla del público.
	p.alternarModerador()
	if p.cuadricula != nil {
		t.Error("al cerrar la vista del moderador, la cuadrícula pasa al público")
	}
}

func TestElLapizAlPresentar(t *testing.T) {
	p, w := presentando(t, paraPresentar)
	salidas := 0
	p.AlSalir = func() { salidas++ }
	pulsa(p, fyne.KeyL, 'l')
	pulsa(p, fyne.KeyD, 'd')
	if !p.Lapiz || p.Laser {
		t.Fatal("D coge el lápiz y apaga el láser")
	}
	limpia := w.Canvas().Capture()
	capa := buscar[*capaLapiz](p)
	if len(capa) != 1 {
		t.Fatalf("hay %d capas de lápiz", len(capa))
	}
	arrastrar := func() {
		for i := range 10 {
			capa[0].Dragged(&fyne.DragEvent{
				PointEvent: fyne.PointEvent{Position: fyne.NewPos(300+float32(i)*20, 300)}, Dragged: fyne.Delta{DX: 20},
			})
		}
		capa[0].DragEnd()
	}
	arrastrar()
	test.Tap(capa[0])
	if n := len(p.trazos["a"]); n != 2 || len(p.trazos["a"][0]) != 11 {
		t.Fatalf("hay %d trazos: %v", n, p.trazos["a"])
	}
	if p.Diapo != 0 || p.Paso != 0 {
		t.Error("dibujar pasa de diapositiva")
	}
	if diferencia(limpia, w) < 200 {
		t.Error("el trazo no se ve")
	}
	guarda(t, "lapiz.png", w.Canvas().Capture())

	// Cada diapositiva tiene los suyos, y un trazo a medias no sigue en la siguiente.
	capa[0].Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(5, 5)}})
	p.Avanzar(1)
	capa[0].Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(9, 9)}})
	capa[0].DragEnd()
	if len(p.trazos["a"]) != 3 || len(p.trazos["c"]) != 1 {
		t.Errorf("trazos: %d en la primera y %d en la tercera", len(p.trazos["a"]), len(p.trazos["c"]))
	}
	p.Avanzar(-1)
	pulsa(p, fyne.KeyE, 'e')
	if len(p.trazos["a"]) != 0 || len(p.trazos["c"]) != 1 {
		t.Error("E borra solo los de la que se ve")
	}
	p.Tecla(fyne.KeyEscape)
	if p.Lapiz || salidas != 0 {
		t.Error("el primer Escape suelta el lápiz")
	}
	p.Tecla(fyne.KeyEscape)
	if salidas != 1 {
		t.Error("el segundo termina")
	}
	if strings.Contains(comoJSON(p.M), "trazo") || comoJSON(p.M) != mustLeer(t, paraPresentar) {
		t.Error("los trazos se guardan con la presentación")
	}
}

func mustLeer(t *testing.T, crudo string) string {
	t.Helper()
	m, err := Leer([]byte(crudo))
	if err != nil {
		t.Fatal(err)
	}
	return comoJSON(m)
}

// El enlace web: solo el seguro, solo con una pulsación, y sin que la presentación avance.
func TestElEnlaceWebSeAbreSoloAlPulsarlo(t *testing.T) {
	p, w := presentando(t, paraPresentar)
	if len(p.enlaces) != 0 {
		t.Fatal("sin quien abra enlaces, la caja no se pulsa")
	}
	var abiertos []string
	p.AbrirEnlace = func(href string) { abiertos = append(abiertos, href) }
	p.Refresh()
	if len(p.enlaces) != 1 || p.enlaces[0].caja.ID != "l" {
		t.Fatalf("hay %d cajas pulsables: la de javascript: no puede serlo", len(p.enlaces))
	}
	test.Tap(p.enlaces[0])
	if !slices.Equal(abiertos, []string{"https://example.org/a"}) || p.Diapo != 0 {
		t.Errorf("abre %v y queda en la %d", abiertos, p.Diapo+1)
	}
	if !strings.Contains(p.enlaces[0].AccessibilityLabel(), "example.org") {
		t.Errorf("se anuncia como %q", p.enlaces[0].AccessibilityLabel())
	}
	// Con el teclado: Intro lo abre y las demás teclas siguen siendo del visor.
	w.Canvas().Focus(p.enlaces[0])
	p.enlaces[0].TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(abiertos) != 2 || p.Diapo != 0 {
		t.Error("Intro con el foco en el enlace lo abre, y no avanza")
	}

	// El avance automático recorre la presentación entera y no abre ninguno.
	var pendiente func()
	p.Programar = func(_ time.Duration, f func()) func() { pendiente = f; return func() { pendiente = nil } }
	p.Avance = 5
	p.ArmarAvance()
	for range 12 {
		if pendiente == nil {
			t.Fatal("el avance se ha parado")
		}
		pendiente()
	}
	if len(abiertos) != 2 {
		t.Errorf("el avance automático ha abierto %v", abiertos[2:])
	}
	// Ni ir y volver con las flechas.
	p.Ir(0, 0)
	p.Avanzar(1)
	p.Avanzar(-1)
	if len(abiertos) != 2 {
		t.Error("pasar por la diapositiva ha abierto el enlace")
	}
}

// Los tiempos ensayados: cada diapositiva lo suyo, repartido entre sus pasos; sin tiempo, a
// mano; y en la última se queda. Con el lápiz, la cuadrícula o un ensayo no avanza.
func TestElAvanceConLosTiemposEnsayados(t *testing.T) {
	p, _ := presentando(t, strings.Replace(strings.Replace(paraPresentar,
		`"notes":"notas secretas"`, `"notes":"x","advance":4`, 1), `{"id":"c",`, `{"id":"c","advance":3,`, 1))
	var pendiente func()
	var espera time.Duration
	p.Programar = func(d time.Duration, f func()) func() {
		pendiente, espera = f, d
		return func() { pendiente = nil }
	}
	p.Avance = TiemposEnsayados
	p.ArmarAvance()
	if espera != 4*time.Second {
		t.Fatalf("la primera espera %v", espera)
	}
	p.alternarLapiz()
	pendiente()
	if p.Diapo != 0 {
		t.Error("con el lápiz en la mano no avanza")
	}
	p.alternarLapiz()
	p.alternarCuadricula()
	pendiente()
	if p.Diapo != 0 || p.cuadricula == nil {
		t.Error("con la cuadrícula abierta no avanza")
	}
	p.alternarCuadricula()
	pendiente()
	if p.Diapo != 2 || espera != time.Second { // 3 s entre sus dos animaciones y el final
		t.Fatalf("va en la %d y espera %v", p.Diapo+1, espera)
	}
	for range 3 {
		f := pendiente
		pendiente = nil
		f()
	}
	if p.Diapo != 3 || pendiente != nil {
		t.Errorf("acaba en la %d, y con reloj: %v", p.Diapo+1, pendiente != nil)
	}
}

func TestEnsayarGuardaLosTiemposEnUnPaso(t *testing.T) {
	sinTic(t)
	ensayar := func(contenido string) (*Editor, fyne.Window, string) {
		e, _, _ := montar(t, contenido)
		antes := e.Serializar()
		ahora := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
		p := NuevaPresentacion(e.m, e.m.primeraVisible(), e.ctx.T)
		p.Ahora = func() time.Time { return ahora }
		w := test.NewTempWindow(t, p)
		w.Resize(fyne.NewSize(960, 540))
		p.AlSalir = p.terminar
		p.Avance = 5
		p.Ensayar(e.guardarEnsayo)
		if p.parar != nil {
			t.Error("en un ensayo nada avanza solo")
		}
		ahora = ahora.Add(7300 * time.Millisecond)
		p.Avanzar(1) // la segunda está oculta
		ahora = ahora.Add(2 * time.Second)
		p.r.contar()
		if !strings.Contains(p.r.cuenta.Text, "0:09") {
			t.Errorf("el contador dice %q", p.r.cuenta.Text)
		}
		guarda(t, "ensayo.png", w.Canvas().Capture())
		p.Tecla(fyne.KeyEscape)
		p.terminar() // al cerrarse la ventana: no pregunta otra vez
		// El lienzo de pruebas es siempre el de la última ventana; de verdad, el del editor.
		if n := len(w.Canvas().Overlays().List()); n != 1 {
			t.Fatalf("pregunta %d veces si se guardan", n)
		}
		return e, w, antes
	}
	tiempos := func(e *Editor) (fuera []float64) {
		for _, d := range e.m.Diapos {
			s, _ := AvanceDe(d)
			fuera = append(fuera, s)
		}
		return fuera
	}
	e, w, antes := ensayar(paraPresentar)
	if e.Serializar() != antes {
		t.Error("ha escrito antes de preguntar")
	}
	aceptar(t, w)
	if got := tiempos(e); !slices.Equal(got, []float64{7.3, 0, 2, 0}) {
		t.Errorf("tiempos %v", got)
	}
	e.Deshacer(false)
	if e.Serializar() != antes || e.PuedeDeshacer() {
		t.Error("guardar los tiempos no es un solo paso")
	}
	// Lo bloqueado se queda como estaba y lo demás se guarda.
	bloqueada := strings.TrimSuffix(paraPresentar, "}") + `,"protect":{"slides":["a"]}}`
	e, w, _ = ensayar(bloqueada)
	aceptar(t, w)
	if got := tiempos(e); !slices.Equal(got, []float64{0, 0, 2, 0}) {
		t.Errorf("con la primera bloqueada: %v", got)
	}
}

// La duración propia de una transición y de una animación es la que se reproduce.
func TestLasDuracionesPropiasSeReproducen(t *testing.T) {
	p, _ := presentando(t, `{"slides":[{"id":"a","boxes":[]},{"id":"b","transition":"fade","transitionMs":1200,"boxes":[`+
		`{"id":"x","x":10,"y":10,"w":20,"h":20,"kind":"shape","shape":"rect","html":"","anims":[{"type":"fade","order":1,"dur":900,"delay":250}]}]}]}`)
	p.Avanzar(1)
	if p.anim == nil || p.anim.Duration != 1200*time.Millisecond {
		t.Fatalf("la transición: %+v", p.anim)
	}
	p.Avanzar(1)
	if len(p.efectos) != 1 || p.efectos[0].Duration != 1150*time.Millisecond {
		t.Fatalf("la animación con su retardo: %+v", p.efectos)
	}
}

func TestPresentarDesdeElPrincipioYDesdeAqui(t *testing.T) {
	e, _, _ := montar(t, strings.Replace(paraPresentar, `"notes":"notas secretas"`, `"hidden":true`, 1))
	if i := e.m.primeraVisible(); i != 2 {
		t.Errorf("empieza por la %d y las dos primeras están ocultas", i+1)
	}
	e, _, _ = montar(t, `{"slides":[{"id":"a","boxes":[],"hidden":true}]}`)
	if i := e.m.primeraVisible(); i != 0 {
		t.Errorf("con todas ocultas empieza por la %d", i+1)
	}
}

// ---- móvil ----

func TestLasFichasDelObjetoEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, ctx, w := montar(t, tresCajas)
	w.Resize(fyne.NewSize(390, 740))
	rotulos := func(o fyne.CanvasObject) (fuera []string) {
		for _, b := range buscar[*editor.BotonFichaMovil](o) {
			if s := b.MinSize(); s.Height < 44 {
				t.Errorf("«%s» mide %g de alto", b.AccessibilityLabel(), s.Height)
			}
			fuera = append(fuera, b.AccessibilityLabel())
		}
		return fuera
	}
	e.SeleccionarSolo("x")
	salen := rotulos(e.PanelContextoMovil(ctx, func() {}))
	for _, clave := range []string{"slides.object.format", "format.painter", "slides.bgImage"} {
		if !slices.Contains(salen, e.t(clave)) {
			t.Errorf("no sale «%s» en %q", e.t(clave), salen)
		}
	}
	i := slices.IndexFunc(e.BotonesDockMovil(ctx), func(o fyne.CanvasObject) bool {
		b, ok := o.(*editor.BotonCinta)
		return ok && b.Rotulo == e.t("slides.object.format")
	})
	if i < 0 {
		t.Fatal("el dock no lleva «Formato del objeto»")
	}
	test.Tap(e.BotonesDockMovil(ctx)[i].(*editor.BotonCinta))
	if e.abajo != abajoObjeto || !e.panel.Visible() {
		t.Error("el botón del dock no abre el panel")
	}
	w.Content().Refresh()
	if a := e.panel.Size(); a.Width > 390 || a.Height > editor.AltoMaxPanel+1 {
		t.Errorf("el panel mide %v", a)
	}
}

// La hoja «Más» del teléfono ofrece presentar desde aquí, desde el principio y ensayar.
func TestLaHojaMasDelTelefonoPresentaYEnsaya(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, ctx, w := montar(t, tresCajas)
	w.Resize(fyne.NewSize(390, 740))
	if ctx.PresentarInicio == nil || ctx.PresentarPases == nil || ctx.Ensayar == nil {
		t.Fatal("el editor no pone cómo presentar desde el principio ni cómo ensayar")
	}
	var hecho []string
	ctx.Presentar = func() { hecho = append(hecho, "aqui") }
	ctx.PresentarInicio = func() { hecho = append(hecho, "inicio") }
	ctx.PresentarPases = func() { hecho = append(hecho, "pases") }
	ctx.Ensayar = func() { hecho = append(hecho, "ensayo") }
	for _, clave := range []string{"slides.present.fromHere", "slides.present.fromStart", "slides.shows", "slides.rehearse"} {
		dock := buscarEn[*editor.DockMovil](w)
		dock.AbrirHojaMas()
		i := slices.IndexFunc(buscar[*editor.BotonFichaMovil](w.Canvas().Overlays().Top()), func(b *editor.BotonFichaMovil) bool {
			return b.AccessibilityLabel() == e.t(clave)
		})
		if i < 0 {
			t.Fatalf("no está «%s»", e.t(clave))
		}
		test.Tap(buscar[*editor.BotonFichaMovil](w.Canvas().Overlays().Top())[i])
	}
	if !slices.Equal(hecho, []string{"aqui", "inicio", "pases", "ensayo"}) {
		t.Errorf("las fichas hacen %v", hecho)
	}
}

func buscarEn[T fyne.CanvasObject](w fyne.Window) T {
	var cero T
	for _, o := range test.LaidOutObjects(w.Content()) {
		if x, ok := o.(T); ok {
			return x
		}
	}
	return cero
}
