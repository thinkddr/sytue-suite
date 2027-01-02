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
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// editorEnVentana abre el editor con ventana: hay foco, diálogos y un lienzo que mide.
func editorEnVentana(t *testing.T) (*App, *servicioVivo, fyne.Window, *estadoEditor) {
	t.Helper()
	a, s := appViva(t, 3)
	w := test.NewTempWindow(t, nil)
	w.SetPadded(false)
	a.w = w
	w.SetContent(a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	return a, s, w, abrirEditorVivo(t, a)
}

// degradada es una foto gris que va de un tono a otro.
func degradada(desde, hasta int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, 256, 32))
	for x := range 256 {
		v := uint8(desde + (hasta-desde)*x/255) //nolint:gosec // entre 0 y 255
		for y := range 32 {
			m.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	return m
}

func ponerFoto(a *App, m *image.NRGBA) {
	a.ed.parteDe(m, m.Rect.Size())
	a.ed.fuente = nil
	a.pintarEditor()
}

func mandoDelEditor(t *testing.T, a *App, clave string) fyne.Tappable {
	t.Helper()
	m := mandoCon(a.ed.capa, a.v.Traduce(clave))
	if m == nil {
		t.Fatalf("no hay mando %q", clave)
	}
	return m
}

func pulsarEditor(t *testing.T, a *App, clave string) {
	t.Helper()
	mandoDelEditor(t, a, clave).Tapped(&fyne.PointEvent{})
}

// TestUnFiltroSeDeshaceDeUnaVez: lo que se puso de un toque se quita con un «Deshacer» y
// vuelve con un «Rehacer»; lo que se movió después va antes y por separado.
func TestUnFiltroSeDeshaceDeUnaVez(t *testing.T) {
	h := historialDe(api.RecetaVacia())
	h = h.editar(conPaso(h.receta, api.PasoReceta{Tipo: api.PasoGiro, Params: map[string]float64{"grados": 90}}), "")
	h = h.editar(conFiltro(h.receta, Filtros[0]), "")
	con := h.receta
	h = h.deshacer()
	if len(h.receta.Pasos) != 1 || h.receta.Pasos[0].Tipo != api.PasoGiro {
		t.Fatalf("un «Deshacer» deja %v y toca solo el giro", h.receta.Pasos)
	}
	if h = h.rehacer(); !h.receta.Igual(con) || h.rehacible() {
		t.Fatalf("un «Rehacer» deja %v y toca el filtro entero", h.receta.Pasos)
	}
	h = h.editar(conPaso(h.receta, api.PasoReceta{Tipo: api.PasoEspejo, Eje: "h"}), "")
	if h = h.deshacer(); !h.receta.Igual(con) {
		t.Fatalf("el espejo se deshace solo: %v", h.receta.Pasos)
	}
	if h = h.deshacer(); len(h.receta.Pasos) != 1 {
		t.Fatalf("y después, el filtro entero: %v", h.receta.Pasos)
	}
	antes := h
	if h = h.editar(h.receta.Clonar(), ""); !h.rehacible() || h.hechos() != antes.hechos() {
		t.Error("un cambio que no cambia nada se ha llevado lo que se podía rehacer")
	}
}

// TestElAjusteAutomaticoEsUnSoloCambio: mide la foto SIN color, pone exposición y contraste
// sin tocar lo demás y se deshace de una vez; en una foto equilibrada lo dice.
func TestElAjusteAutomaticoEsUnSoloCambio(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, degradada(10, 90))
	a.moverAjuste(api.PasoSaturacion, 0.3)
	antes := e.receta
	pulsarEditor(t, a, "editor.auto")
	if valorDe(e.receta, api.PasoExposicion) <= 0 || valorDe(e.receta, api.PasoContraste) <= 0 || valorDe(e.receta, api.PasoSaturacion) != 0.3 {
		t.Fatalf("una foto oscura se queda en %v", e.receta.Pasos)
	}
	primero := e.receta
	pulsarEditor(t, a, "editor.auto")
	if valorDe(e.receta, api.PasoExposicion) != valorDe(primero, api.PasoExposicion) {
		t.Error("repetirlo suma: ha medido la foto ya ajustada")
	}
	a.deshacerEditor()
	if !e.receta.Igual(antes) {
		t.Fatalf("un «Deshacer» deja %v", e.receta.Pasos)
	}

	ponerFoto(a, degradada(0, 234)) // la mitad, en el tono medio, y casi toda la escala
	antes = e.receta
	pulsarEditor(t, a, "editor.auto")
	if !e.receta.Igual(antes) || !seLee(e.capa, a.v.Traduce("editor.autoNothing")) {
		t.Errorf("equilibrada, la receta queda en %v y se lee «ya está»: %v", e.receta.Pasos, seLee(e.capa, a.v.Traduce("editor.autoNothing")))
	}
	a.moverAjuste(api.PasoContraste, 0.1)
	if seLee(e.capa, a.v.Traduce("editor.autoNothing")) {
		t.Error("tras moverla, sigue diciendo que ya está equilibrada")
	}
}

// TestElFocoSigueEnSuMando: cada cambio rehace el editor, y con el teclado se sigue en el mismo
// mando: si no, después de cada Intro hay que volver a recorrerlo entero.
func TestElFocoSigueEnSuMando(t *testing.T) {
	a, _, w, _ := editorEnVentana(t)
	ponerFoto(a, degradada(10, 90))
	for _, clave := range []string{"editor.auto", "editor.flipH", "editor.histogram"} {
		antes := mandoDelEditor(t, a, clave)
		w.Canvas().Focus(antes.(fyne.Focusable))
		antes.Tapped(&fyne.PointEvent{})
		if ahora := mandoDelEditor(t, a, clave); any(w.Canvas().Focused()) != any(ahora) {
			t.Errorf("tras %q el foco está en %T", clave, w.Canvas().Focused())
		}
	}
}

// TestElHistogramaCuentaLoQueSeVe: cerrado de entrada, dice qué tanto por ciento se ha
// quedado sin detalle CON los ajustes, y sin ellos al comparar con el original.
func TestElHistogramaCuentaLoQueSeVe(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, degradada(0, 255))
	frase := func(sombras, luces int) string {
		return a.v.Traduce("editor.histogramClipped", i18n.Vars{"low": sombras, "high": luces})
	}
	luces := func() int { return histograma(e.taller.luz.hecho.cuenta).Luces }
	if e.taller.luz.hecho.cuenta != nil || seLee(e.capa, frase(2, 2)) {
		t.Fatal("el histograma empieza cerrado")
	}
	pulsarEditor(t, a, "editor.histogram")
	if !seLee(e.capa, frase(2, 2)) {
		t.Fatalf("de negro a blanco, no cuenta un 2 %% a cada lado")
	}
	cuenta := e.taller.luz.hecho.cuenta
	a.pintarEditor()
	if e.taller.luz.hecho.cuenta != cuenta {
		t.Error("lo ha vuelto a contar sin que cambie lo que se ve")
	}
	a.moverAjuste(api.PasoExposicion, 1)
	if luces() < 40 || !seLee(e.capa, frase(histograma(e.taller.luz.hecho.cuenta).Sombras, luces())) {
		t.Errorf("con un paso más de luz, %d %% quemado", luces())
	}
	a.alternarComparar()
	if luces() != 2 {
		t.Errorf("al comparar se ve el original, y cuenta %d %%", luces())
	}
}

// TestLaCortinaEnsenyaLasDosMitades: a la izquierda la foto sin color y a la derecha la
// editada; se arrastra por su asa y se mueve con el teclado.
func TestLaCortinaEnsenyaLasDosMitades(t *testing.T) {
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, degradada(100, 100))
	a.alternarCortina()
	if e.cortina {
		t.Fatal("sin ajustes de color no hay nada que comparar")
	}
	a.moverAjuste(api.PasoExposicion, 1)
	a.alternarComparar()
	pulsarEditor(t, a, "editor.split")
	if !e.cortina || e.comparar {
		t.Fatal("encender una comparación apaga la otra")
	}
	l := e.lienzo
	r := test.WidgetRenderer(l).(*lienzoEditorRenderer)
	mitades := func(x int) uint8 { return r.generar(200, 25).(*image.NRGBA).NRGBAAt(x, 10).R }
	if mitades(50) != 100 || mitades(150) != 200 {
		t.Fatalf("a la izquierda hay %d y a la derecha %d", mitades(50), mitades(150))
	}

	linea := l.caja.AddXY(l.tamPx.Width/2, 10)
	lejos := linea.SubtractXY(l.tamPx.Width/4, 0)
	arrastrar := func(desde fyne.Position, dx float32) {
		l.Dragged(&fyne.DragEvent{Position: desde.AddXY(dx, 0), Dragged: fyne.NewDelta(dx, 0)})
		l.DragEnd()
	}
	arrastrar(lejos, l.tamPx.Width/2)
	if d, _ := l.Cortina(); d != 0.5 {
		t.Fatalf("un arrastre lejos del asa la mueve a %v", d)
	}
	arrastrar(linea, l.tamPx.Width/4)
	if d, _ := l.Cortina(); math.Abs(d-0.75) > 0.01 || mitades(140) != 100 {
		t.Fatalf("arrastrada un cuarto está en %v", d)
	}
	if w.Canvas().Focused() != l.mando {
		t.Fatal("tras arrastrarla, las flechas siguen con ella")
	}
	if n := l.mando.AccessibilityLabel(); !strings.Contains(n, a.v.Traduce("editor.splitHandle")) || !strings.Contains(n, "75") {
		t.Errorf("el lector de pantalla dice %q", n)
	}
	for _, c := range []struct {
		tecla fyne.KeyName
		va    float64
	}{{fyne.KeyLeft, 0.70}, {fyne.KeyUp, 0.75}, {fyne.KeyHome, 0}, {fyne.KeyLeft, 0}, {fyne.KeyEnd, 1}} {
		l.mando.TypedKey(&fyne.KeyEvent{Name: c.tecla})
		if d, _ := l.Cortina(); math.Abs(d-c.va) > 0.01 {
			t.Errorf("%s la deja en %v y toca %v", c.tecla, d, c.va)
		}
	}
	a.alternarRecorte()
	if _, puesta := l.Cortina(); puesta || e.cortina {
		t.Error("recortando, la cortina se apaga")
	}
	a.cancelarRecorte()
	a.alternarCortina()
	a.moverAjuste(api.PasoExposicion, 0)
	if e.cortina {
		t.Error("sin color ya no hay nada que comparar")
	}
}

// TestElMarcoSeMueveYSeAgarra: empieza entero, dentro se mueve, por las asas cambia de
// tamaño y fuera se dibuja otro; un toque suelto no se lo lleva.
func TestElMarcoSeMueveYSeAgarra(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	a.alternarRecorte()
	l := e.lienzo
	if l.Marco == nil || !l.Marco.entero() || e.hayMarco || !mandoDelEditor(t, a, "editor.cropApply").(*ui.Boton).Inerte {
		t.Fatalf("se empieza por el marco entero, sin nada que aplicar: %+v", l.Marco)
	}
	ancho, alto := l.tamPx.Width, l.tamPx.Height
	arrastrar := func(x, y, x1, y1 float32) Marco {
		desde, hasta := l.caja.AddXY(x*ancho, y*alto), l.caja.AddXY(x1*ancho, y1*alto)
		l.Dragged(&fyne.DragEvent{Position: hasta, Dragged: fyne.NewDelta(hasta.X-desde.X, hasta.Y-desde.Y)})
		l.DragEnd()
		return *l.Marco
	}
	es := func(que string, m Marco, x, y, w, h float64) {
		t.Helper()
		if max(math.Abs(m.X-x), math.Abs(m.Y-y), math.Abs(m.W-w), math.Abs(m.H-h)) > 0.01 {
			t.Fatalf("%s: %+v y toca {%v %v %v %v}", que, m, x, y, w, h)
		}
	}
	es("con el marco entero se dibuja otro", arrastrar(0.2, 0.2, 0.6, 0.6), 0.2, 0.2, 0.4, 0.4)
	if !e.hayMarco {
		t.Error("con un marco dibujado, «Aplicar» se enciende")
	}
	es("dentro se mueve", arrastrar(0.4, 0.4, 0.5, 0.45), 0.3, 0.25, 0.4, 0.4)
	es("el lado derecho", arrastrar(0.7, 0.45, 0.8, 0.45), 0.3, 0.25, 0.5, 0.4)
	es("la esquina de arriba a la izquierda", arrastrar(0.3, 0.25, 0.2, 0.15), 0.2, 0.15, 0.6, 0.5)
	es("un toque fuera no se lo lleva", arrastrar(0.95, 0.95, 0.95, 0.95), 0.2, 0.15, 0.6, 0.5)
	es("fuera se dibuja otro", arrastrar(0.9, 0.95, 0.1, 0.7), 0.1, 0.7, 0.8, 0.25)

	a.runaEditor('c')
	a.runaEditor('c')
	if !l.Marco.entero() {
		t.Error("volver a entrar empieza otra vez por el marco entero")
	}
}

// TestElMarcoConElTeclado: al entrar en el recorte el foco está en el marco; las flechas lo
// mueven, Mayúsculas lo cambia de tamaño, Intro lo aplica y Escape lo cancela sin salir del
// editor.
func TestElMarcoConElTeclado(t *testing.T) {
	a, _, w, e := editorEnVentana(t)
	a.runaEditor('c')
	m := e.lienzo.mando
	if w.Canvas().Focused() != m || m.AccessibilityLabel() != a.v.Traduce("editor.cropFrame") {
		t.Fatalf("al recortar, el foco va al marco y no a %T", w.Canvas().Focused())
	}
	teclas := func(n int, k fyne.KeyName) {
		for range n {
			m.TypedKey(&fyne.KeyEvent{Name: k})
		}
	}
	teclas(1, fyne.KeyReturn)
	if !e.recortando || len(e.receta.Pasos) != 0 {
		t.Fatal("Intro con el marco entero no hace nada")
	}
	m.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	teclas(20, fyne.KeyLeft)
	teclas(10, fyne.KeyUp)
	m.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	teclas(5, fyne.KeyRight)
	teclas(30, fyne.KeyDown) // se para en el borde
	teclas(1, fyne.KeyReturn)
	if p := e.receta.Pasos; e.recortando || len(p) != 1 || math.Abs(p[0].Params["x"]-0.05) > 1e-6 || math.Abs(p[0].Params["y"]-0.1) > 1e-6 ||
		math.Abs(p[0].Params["ancho"]-0.8) > 1e-6 || math.Abs(p[0].Params["alto"]-0.9) > 1e-6 {
		t.Fatalf("aplica %v", p)
	}
	a.alternarRecorte()
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if e.recortando || a.ed != e || w.Canvas().Focused() != nil {
		t.Error("Escape cancela el recorte, deja el editor y devuelve los atajos a la ventana")
	}
}

// TestLaProporcionSobreviveAlGiro: con 1:1 el marco es cuadrado en píxeles, solo tiene
// esquinas, y girar la foto a medio recortar no lo deforma. Probar otra parte del marco que
// dejó la persona, y no del que encajó la anterior.
func TestLaProporcionSobreviveAlGiro(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	a.alternarRecorte()
	l := e.lienzo
	proporcion := func() float64 {
		w, h := l.Proporcionada()
		return l.Marco.W * float64(w) / (l.Marco.H * float64(h))
	}
	d := func(p float64) { e.taller.elegirProporcion(p) }
	d(1)
	if math.Abs(proporcion()-1) > 1e-6 || math.Abs(l.Marco.X-0.25) > 1e-6 || l.Marco.H != 1 {
		t.Fatalf("1:1 sobre 800×400: %+v", *l.Marco)
	}
	if len(l.asas()) != 4 {
		t.Error("con proporción fija, un lado suelto la rompería")
	}
	a.runaEditor('r')
	if math.Abs(proporcion()-1) > 1e-6 {
		t.Fatalf("al girar, el 1:1 pasa a %v: %+v", proporcion(), *l.Marco)
	}
	a.runaEditor('r')
	d(9.0 / 16)
	d(16.0 / 9)
	d(0)
	if !l.Marco.entero() {
		t.Errorf("tras probar proporciones, libre devuelve %+v y toca el que había", *l.Marco)
	}
}

// escribirEnElDialogo contesta al `preguntar` de arriba.
func escribirEnElDialogo(t *testing.T, w fyne.Window, texto string) {
	t.Helper()
	var campo *ui.Entrada
	recorrer(w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if x, ok := o.(*ui.Entrada); ok {
			campo = x
		}
	})
	if campo == nil {
		t.Fatal("no se ha abierto el diálogo")
	}
	campo.PonerTexto(texto)
	pulsarConfirmar(t, w)
}

// TestLosFiltrosPropios: se guardan con nombre, se ponen y se quitan como los de serie, el
// mismo nombre sustituye —también con los doce— y quitar uno se deshace en su sitio.
func TestLosFiltrosPropios(t *testing.T) {
	a, _, w, e := editorEnVentana(t)
	if !mandoDelEditor(t, a, "editor.saveFilter").(*ui.Boton).Inerte {
		t.Fatal("sin ajustes de color no hay filtro que guardar")
	}
	a.moverAjuste(api.PasoContraste, 0.3)
	a.girarMarco(90)
	pulsarEditor(t, a, "editor.saveFilter")
	escribirEnElDialogo(t, w, "  Un nombre de filtro larguísimo que no cabe en un botón ")
	propios := a.filtrosPropios()
	if len(propios) != 1 || propios[0].Contraste != 0.3 || len([]rune(propios[0].Nombre)) > letrasFiltro {
		t.Fatalf("se ha guardado %+v", propios)
	}
	if ultimoAviso(a).Titulo != a.v.Traduce("editor.filterSaved") || !seLee(e.capa, propios[0].Nombre) {
		t.Error("guardado, se dice y sale entre los filtros, encima del editor")
	}

	mio := func() fyne.Tappable { return mandoCon(e.capa, propios[0].Nombre) }
	mio().Tapped(&fyne.PointEvent{})
	if tieneCapas(e.receta) || len(e.receta.Pasos) != 1 {
		t.Fatalf("pulsar el que ya está puesto lo quita, y el giro no: %v", e.receta.Pasos)
	}
	mio().Tapped(&fyne.PointEvent{})
	if valorDe(e.receta, api.PasoContraste) != 0.3 {
		t.Fatalf("pulsarlo pone sus valores: %v", e.receta.Pasos)
	}

	for i := range topeFiltros - 1 {
		propios = append(propios, filtroGuardado{Nombre: string(rune('A' + i)), Exposicion: 0.1 * float64(i+1)})
	}
	a.ponerFiltros(propios)
	pulsarEditor(t, a, "editor.saveFilter")
	escribirEnElDialogo(t, w, "Trece")
	if len(a.filtrosPropios()) != topeFiltros || ultimoAviso(a).Titulo != a.v.Traduce("editor.filterLimit", i18n.Vars{"count": topeFiltros}) {
		t.Fatalf("con doce, uno más no entra: %d y %q", len(a.filtrosPropios()), ultimoAviso(a).Titulo)
	}
	pulsarEditor(t, a, "editor.saveFilter")
	escribirEnElDialogo(t, w, "C")
	if ahora := a.filtrosPropios(); len(ahora) != topeFiltros || ahora[3].Nombre != "C" || ahora[3].Contraste != 0.3 {
		t.Fatalf("con el nombre de otro lo sustituye en su sitio: %+v", ahora)
	}

	for _, av := range a.avisos.Avisos() { // solo caben unos cuantos a la vista
		a.avisos.Descartar(av)
	}
	quitar := a.v.Traduce("editor.removeFilter", i18n.Vars{"name": propios[0].Nombre})
	mandoCon(e.capa, quitar).Tapped(&fyne.PointEvent{})
	if ahora := a.filtrosPropios(); len(ahora) != topeFiltros-1 || ahora[0].Nombre != "A" || valorDe(e.receta, api.PasoContraste) != 0.3 {
		t.Fatalf("quitarlo lo saca de la lista y deja la foto como está: %+v", ahora)
	}
	deshacerUltimo(t, a)
	if ahora := a.filtrosPropios(); len(ahora) != topeFiltros || ahora[0] != propios[0] {
		t.Errorf("«Deshacer» lo devuelve a su sitio: %+v", ahora[0])
	}
}

// TestElEditorQueNoCargaLoDice: en el hueco del lienzo, con «Reintentar»; mientras, el panel
// está apagado y no se puede editar nada que se vaya a perder.
func TestElEditorQueNoCargaLoDice(t *testing.T) {
	a, s := appViva(t, 1)
	id := a.g.fotos[0].ID
	s.niega["GET "+id] = true
	a.AbrirEditor(a.g.fotos[0], "")
	fyne.DoAndWait(func() {})
	e := a.ed
	fallo := func() bool {
		return slices.Contains(textosConDesplazamiento(e.capa.dentro), a.v.Traduce("editor.loadFailed"))
	}
	if !e.fallo || !fallo() || e.aviso != "" {
		t.Fatalf("fallo=%v, dicho=%v, aviso=%q", e.fallo, fallo(), e.aviso)
	}
	for _, clave := range []string{"editor.crop", "editor.rotate", "editor.auto", "editor.filter_calido", "editor.histogram"} {
		m, ok := mandoDelEditor(t, a, clave).(interface{ Disabled() bool })
		if !ok || !m.Disabled() {
			t.Errorf("%q sigue encendido sin foto", clave)
		}
	}
	if m := e.mandos[api.PasoExposicion]; !m.Disabled() {
		t.Error("los deslizadores siguen encendidos sin foto")
	}
	a.runaEditor('r')
	a.runaEditor('c')
	if e.sucia() || e.recortando {
		t.Error("los atajos editan una foto que no está")
	}
	delete(s.niega, "GET "+id)
	pulsarEditor(t, a, "action.retry")
	fyne.DoAndWait(func() {})
	if e.fallo || !e.editable() || fallo() || e.mandos[api.PasoExposicion].Disabled() {
		t.Error("«Reintentar» la trae y enciende el panel")
	}
}

// TestElEditorCifradoQueNoCargaLoDice: lo mismo con una cifrada.
func TestElEditorCifradoQueNoCargaLoDice(t *testing.T) {
	a, _, _ := appConCifrada(t)
	foto := a.cif.indice.Fotos[0]
	mala := foto
	mala.Fichero.ID = "no-esta"
	a.abrirEditorCifrado(mala)
	e := a.ed
	if !e.fallo || !slices.Contains(textosConDesplazamiento(e.capa.dentro), a.v.Traduce("editor.loadFailed")) {
		t.Fatalf("fallo=%v", e.fallo)
	}
	e.cifrada = &foto
	a.reintentarEditor()
	if e.fallo || !e.editable() {
		t.Error("«Reintentar» la descifra")
	}
}

// TestElEditorPreguntaAntesDePerderCambios: con cambios sin guardar, «Volver», Escape y el
// gesto de atrás preguntan; sin ellos, salen.
func TestElEditorPreguntaAntesDePerderCambios(t *testing.T) {
	a, _, w, e := editorEnVentana(t)
	a.moverAjuste(api.PasoContraste, 0.3)
	for _, salir := range []func(){a.salirDelEditor, func() { a.teclaEditor(&fyne.KeyEvent{Name: fyne.KeyEscape}) }, func() { a.atras() }} {
		salir()
		if a.ed != e || !seLee(w.Canvas().Overlays().Top(), a.v.Traduce("editor.leaveConfirm")) {
			t.Fatal("ha salido sin preguntar")
		}
		w.Canvas().Overlays().Top().(ui.Descartable).Descartar()
	}
	a.salirDelEditor()
	pulsarConfirmar(t, w)
	if a.ed != nil || a.Ruta() != RutaFotos {
		t.Fatal("«Salir sin guardar» no sale")
	}
	abrirEditorVivo(t, a)
	a.salirDelEditor()
	if a.ed != nil {
		t.Error("sin cambios sale directo")
	}
}

// TestElEditorVuelveAlAlbum: desde un álbum, «Volver al álbum» y la foto editada con el
// foco; desde lo cifrado, al álbum cifrado abierto, también al guardar.
func TestElEditorVuelveAlAlbum(t *testing.T) {
	a, s := appViva(t, 5)
	w := test.NewTempWindow(t, nil)
	a.w = w
	w.SetContent(a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	ids := idsDe(s.fotos)
	abrirAlbum(t, a, s, "m1", ids[1], ids[3])
	a.abrirVisor(desdeAlbum, 1)
	f, _ := a.vis.foto()
	a.AbrirEditor(f, "")
	fyne.DoAndWait(func() {})
	if mandoCon(a.ed.capa, a.v.Traduce("editor.backToAlbum")) == nil {
		t.Error("la salida no dice que vuelve al álbum")
	}
	a.salirDelEditor()
	fyne.DoAndWait(func() {})
	m, ok := w.Canvas().Focused().(*Miniatura)
	if a.ruta != RutaAlbum || a.uno.id != "m1" || !ok || m.Foto.ID != f.ID {
		t.Fatalf("vuelve a %v %q con el foco en %T", a.ruta, a.uno.id, w.Canvas().Focused())
	}

	a.abrirVisor(desdeAlbum, 0)
	a.AbrirEditor(a.uno.fotos[0], "/Fotos")
	if a.ed.album == "" || mandoCon(a.ed.capa, a.v.Traduce("editor.backToDrive")) == nil {
		t.Error("la carpeta de Drive manda si viene")
	}
	a.cerrarEditor()
}

func TestElEditorCifradoVuelveASuAlbum(t *testing.T) {
	a, _, _ := appConCifrada(t)
	w := test.NewTempWindow(t, nil)
	a.w = w
	w.SetContent(a.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	al, err := a.cif.galeria.CrearAlbum(t.Context(), "Documentos")
	if err != nil {
		t.Fatal(err)
	}
	a.cif.indice.Albumes = append(a.cif.indice.Albumes, al)
	a.albumCifrado(a.cif.indice.Fotos[0], al.ID, true)
	a.Ir(RutaAlbumes)
	a.elegirAlbumCifrado(al.ID)
	a.abrirVisor(desdeAlbumCifrado, 0)
	a.abrirEditorCifrado(a.cif.indice.Fotos[0])
	a.girarMarco(90)
	a.guardarEdicion()
	m, ok := w.Canvas().Focused().(*Miniatura)
	if a.ed != nil || a.ruta != RutaAlbumes || a.cif.album != al.ID || !ok || m.Foto.ID != idDeLinea(a.cif.indice.Fotos[0].Fichero.ID) {
		t.Fatalf("guardada, vuelve a %v %q con el foco en %T", a.ruta, a.cif.album, w.Canvas().Focused())
	}
}

// TestLosMandosDelEditorCabenYSeTocan: a 390 y en el idioma más largo, las proporciones y
// los filtros envuelven dentro del panel; con el dedo, ningún mando baja de 44.
func TestLosMandosDelEditorCabenYSeTocan(t *testing.T) {
	restaurar := ui.TactilDePrueba(true)
	t.Cleanup(func() { restaurar() })
	v := vistaDePrueba(t, nil)
	v.Ventana = 390
	d := Editor{Foto: fotosDePrueba(1)[0], Receta: api.RecetaVacia(), Recortando: true, Propios: []filtroGuardado{{Nombre: strings.Repeat("Atardecer ", 3), Contraste: 0.2}}}
	for _, o := range []fyne.CanvasObject{cajaRecorte(v, d), filaFiltros(v, d), pestanasEditor(v, d)} {
		o.Resize(fyne.NewSize(390-2*RellenoPanel, ui.AltoA(o, 390-2*RellenoPanel)))
		mandos := 0
		recorrer(o, fyne.Position{}, func(o fyne.CanvasObject, p fyne.Position) {
			mando, suyo := o.(fyne.Accessible) // lo de dentro de un campo no se nombra: es del campo
			if _, ok := o.(fyne.Tappable); !ok || !suyo || !o.Visible() {
				return
			}
			mandos++
			if p.X < 0 || p.X+o.Size().Width > 390-2*RellenoPanel+0.5 || o.Size().Height < 44 {
				t.Errorf("%q está en %v y mide %v", mando.AccessibilityLabel(), p, o.Size())
			}
		})
		if mandos == 0 {
			t.Error("no hay mandos que medir")
		}
	}
	if m := NuevaMuestraFondo(v, FondoDamero, true, nil).MinSize(); m.Width < 44 || m.Height < 44 {
		t.Errorf("la muestra de fondo se toca en %v", m)
	}
	for _, p := range Proporciones[1:] {
		if etiquetaProporcion(v, p) == v.Traduce("editor.cropFree") {
			t.Errorf("la proporción %v no tiene nombre", p)
		}
	}
}

// TestElResultadoDeSytueAIUsaLosNombresDeLosAjustes: los del panel, en el idioma de quien
// mira, con el número escrito como en ese idioma.
func TestElResultadoDeSytueAIUsaLosNombresDeLosAjustes(t *testing.T) {
	v := vistaDePrueba(t, nil)
	mas, menos := 0.5, -0.25
	r := &api.EdicionIA{}
	r.Ajustes.Exposicion, r.Ajustes.Temperatura = &mas, &menos
	textos := textosDePantalla(tarjetaResultadoIA(v, Editor{IAResultado: r}))
	for _, quiero := range []string{v.Traduce("editor.exposure") + ": +0,5", v.Traduce("editor.temperature") + ": -0,25"} {
		if !slices.Contains(textos, quiero) {
			t.Errorf("no dice %q sino %q", quiero, textos)
		}
	}
}

// TestUnAlbumCompartidoVacioLoDice: que está vacío, y no que nadie ha compartido nada, con
// la vuelta a la lista.
func TestUnAlbumCompartidoVacioLoDice(t *testing.T) {
	v := vistaDePrueba(t, nil)
	v.Estado = Vacia
	volver := false
	o := PantallaCompartido(v, CompartidoAbierto{Titulo: "Boda", Fotos: []api.Photo{}, AlVolver: func() { volver = true }})
	vacio, _ := buscarObjeto(o, func(o fyne.CanvasObject) bool { _, ok := o.(*ui.Vacio); return ok }).(*ui.Vacio)
	if vacio == nil || vacio.Titulo != v.Traduce("album.empty") {
		t.Fatalf("dice %+v", vacio)
	}
	b, ok := vacio.Accion.(*ui.Boton)
	if !ok || b.Texto != v.Traduce("sharedWithMe.title") {
		t.Fatalf("no ofrece volver: %T", vacio.Accion)
	}
	b.Tapped(nil)
	if !volver {
		t.Error("no vuelve")
	}
}

// TestElAlbumPublicoSeRecorre: la foto abierta lleva su cabecera con el contador y cerrar,
// se pasa de una a otra y, al cerrar, el foco está en la última que se miró.
func TestElAlbumPublicoSeRecorre(t *testing.T) {
	s := &servicioFalso{fotos: fotosDelServicio(3), porPagina: 100}
	a, w := appDePrueba(t, s)
	a.AbrirPublico("tok")
	a.Arrancar()
	fotos := a.pub.album.Items
	a.cmp.editable = true // de un álbum compartido conmigo que se abrió antes
	a.verPublica(fotos[0])
	if !contieneTextoApp(a.pub.capa.dentro, a.v.T.T("viewer.counter", i18n.Vars{"index": 1, "total": 3})) {
		t.Error("no dice por cuál va")
	}
	if mandoCon(a.pub.capa, a.v.Traduce("albums.remove")) != nil {
		t.Error("un enlace público no puede quitar fotos")
	}
	for _, c := range []struct {
		tecla fyne.KeyName
		va    int
	}{{fyne.KeyRight, 1}, {fyne.KeyEnd, 2}, {fyne.KeyRight, 2}, {fyne.KeyHome, 0}, {fyne.KeyRight, 1}} {
		a.teclaSuelta(&fyne.KeyEvent{Name: c.tecla})
		if a.pub.abierta.ID != fotos[c.va].ID {
			t.Fatalf("%s lleva a %q", c.tecla, a.pub.abierta.ID)
		}
	}
	cerrar := mandoCon(a.pub.capa, a.v.Traduce("viewer.close"))
	if cerrar == nil {
		t.Fatal("en un teléfono no hay Escape: hace falta el botón de cerrar")
	}
	cerrar.Tapped(&fyne.PointEvent{})
	if m, ok := w.Canvas().Focused().(*Miniatura); a.pub.capa != nil || !ok || m.Foto.ID != fotos[1].ID {
		t.Errorf("al cerrar, el foco está en %T", w.Canvas().Focused())
	}
}

// TestElDeslizadorApagadoNoSeMueve: `disabled` no se arrastra ni entra en el tabulador.
func TestElDeslizadorApagadoNoSeMueve(t *testing.T) {
	test.NewTempApp(t)
	movido := false
	d := ui.NuevoDeslizador(-1, 1, 0, func(float64) { movido = true })
	d.Resize(fyne.NewSize(200, 20))
	d.Disable()
	d.Tapped(&fyne.PointEvent{Position: fyne.NewPos(150, 5)})
	d.Dragged(&fyne.DragEvent{Position: fyne.NewPos(180, 5)})
	d.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if movido || d.Valor != 0 || !d.Disabled() {
		t.Errorf("apagado se ha movido a %v", d.Valor)
	}
	d.Enable()
	d.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if !movido {
		t.Error("encendido vuelve a moverse")
	}
}

// TestLosValoresDelEditorSeEscribenEnSuIdioma: «+0,40» y «-1,5°», no con el punto inglés.
func TestLosValoresDelEditorSeEscribenEnSuIdioma(t *testing.T) {
	v := vistaDePrueba(t, nil)
	r := conGrados(conValor(api.RecetaVacia(), api.PasoExposicion, 0.4), -1.5)
	for tipo, quiero := range map[string]string{api.PasoExposicion: "+0,40", api.PasoEnderezar: i18n.FormatFixed("es", -1.5, 1) + "°"} {
		visto := false
		recorrer(filaAjuste(v, Editor{Receta: r}, tipo), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			if d, ok := o.(*ui.Deslizador); ok {
				visto = true
				if d.TextoValor != quiero {
					t.Errorf("%s se escribe %q y toca %q", tipo, d.TextoValor, quiero)
				}
			}
		})
		if !visto {
			t.Errorf("%s no tiene deslizador", tipo)
		}
	}
}
