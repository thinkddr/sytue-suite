// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// arrastrarFoto lleva el puntero por esos puntos de la foto, en fracciones de ella, sin soltar.
func arrastrarFoto(l *LienzoEditor, puntos ...punto) {
	for i, p := range puntos[1:] {
		a, b := l.desdeMarco(puntos[i]), l.desdeMarco(p)
		l.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: b}, Dragged: fyne.NewDelta(b.X-a.X, b.Y-a.Y)})
	}
}

func tocarFoto(l *LienzoEditor, p punto) {
	l.Tapped(&fyne.PointEvent{Position: l.desdeMarco(p)})
}

// enElEditor es el primero de ese tipo que se ve en el editor y cumple.
func enElEditor[W fyne.CanvasObject](t *testing.T, e *estadoEditor, vale func(W) bool) (w W) {
	t.Helper()
	hay := false
	recorrer(e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if x, es := o.(W); es && !hay && vale(x) {
			w, hay = x, true
		}
	})
	if !hay {
		t.Fatalf("no hay %T", w)
	}
	return w
}

func casi(a, b float64) bool { return math.Abs(a-b) < 0.011 }

// TestCadaHerramientaDejaSuCapa: lo que se hace en la foto con cada una estrena su capa y la
// deja elegida, y se deshace de una vez. Todo pasa por el lienzo, como con el ratón.
func TestCadaHerramientaDejaSuCapa(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	for _, c := range []struct {
		tecla rune
		hace  func()
		tipo  string
		bien  func(p api.PasoReceta) bool
	}{
		{'n', func() { arrastrarFoto(l, punto{0.2, 0.5}, punto{0.3, 0.5}, punto{0.4, 0.6}); l.DragEnd() }, api.PasoExposicion, func(p api.PasoReceta) bool {
			k := p.Mascara
			return k != nil && k.Tipo == model.MascaraPincel && len(k.Trazos) == 1 && k.Trazos[0].Radio == 0.03 &&
				casi(k.Trazos[0].Puntos[0], 0.2) && casi(k.Trazos[0].Puntos[len(k.Trazos[0].Puntos)-1], 0.6)
		}},
		{'s', func() {
			tocarFoto(l, punto{0.6, 0.5})
			arrastrarFoto(l, punto{0.2, 0.5}, punto{0.25, 0.5})
			l.DragEnd()
		}, model.PasoClonar, func(p api.PasoReceta) bool {
			return casi(p.Params["dx"], 0.4) && casi(p.Params["dy"], 0) && len(p.Mascara.Trazos) == 1
		}},
		{'j', func() { tocarFoto(l, punto{0.3, 0.5}) }, model.PasoCorregir, func(p api.PasoReceta) bool {
			return p.Params["dx"] != 0 || p.Params["dy"] != 0
		}},
		{'y', func() { arrastrarFoto(l, punto{0.3, 0.5}, punto{0.4, 0.5}); l.DragEnd() }, model.PasoLicuar, func(p api.PasoReceta) bool {
			return p.Params["fuerza"] == 0.8 && casi(p.Mascara.Trazos[0].Puntos[2], 0.4)
		}},
		{'o', func() { tocarFoto(l, punto{0.3, 0.6}) }, model.PasoOjosRojos, func(p api.PasoReceta) bool {
			return casi(p.Params["x"], 0.3) && casi(p.Params["y"], 0.6)
		}},
		{'t', func() { tocarFoto(l, punto{0.3, 0.6}) }, model.PasoTexto, func(p api.PasoReceta) bool {
			return p.Texto == a.v.Traduce("editor.text") && casi(p.Params["x"], 0.3)
		}},
		{'u', func() { arrastrarFoto(l, punto{0.2, 0.2}, punto{0.3, 0.3}, punto{0.5, 0.6}); l.DragEnd() }, model.PasoTrazado, func(p api.PasoReceta) bool {
			c := cajaDeForma(p.Params, e.mide())
			return casi(c[0], 0.2) && casi(c[1], 0.2) && casi(c[2], 0.3) && casi(c[3], 0.4)
		}},
	} {
		a.runaEditor(c.tecla)
		c.hace()
		if n := len(e.receta.Pasos); n != 1 || e.receta.Pasos[0].Tipo != c.tipo || !c.bien(e.receta.Pasos[0]) || e.capaElegida != 0 {
			t.Errorf("«%c» deja %+v con la %d elegida", c.tecla, e.receta.Pasos, e.capaElegida)
		}
		if e.pestana != pestanaDeCapas {
			t.Errorf("«%c» no enseña las capas", c.tecla)
		}
		if err := model.Receta(e.receta).Valida(); err != nil {
			t.Errorf("«%c» deja una receta que el servicio no admite: %v", c.tecla, err)
		}
		a.deshacerEditor()
		if len(e.receta.Pasos) != 0 {
			t.Fatalf("«%c»: un «Deshacer» deja %+v", c.tecla, e.receta.Pasos)
		}
		a.runaEditor('v')
	}
	// El punto gris no estrena una capa: mueve la temperatura y el tinte.
	calida := image.NewNRGBA(image.Rect(0, 0, 80, 40))
	for i := range calida.Pix {
		calida.Pix[i] = [4]uint8{200, 170, 150, 255}[i%4]
	}
	ponerFoto(a, calida)
	a.runaEditor('i')
	tocarFoto(l, punto{0.9, 0.5})
	if valorDe(e.receta, api.PasoTemperatura) >= 0 || len(capasDe(e.receta)) != 0 {
		t.Errorf("tocar un gris deja %+v", e.receta.Pasos)
	}
}

// TestSobreUnaFotoRecortada: el pincel apunta en la foto de partida, no en lo que se ve.
func TestSobreUnaFotoRecortada(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	a.cambiarReceta(conPaso(a.ed.receta, api.PasoReceta{Tipo: api.PasoRecorte, Params: map[string]float64{"x": 0.5, "y": 0, "ancho": 0.5, "alto": 1}}))
	a.runaEditor('n')
	arrastrarFoto(e.lienzo, punto{0.5, 0.25}, punto{0.7, 0.75})
	e.lienzo.DragEnd()
	k := e.elegida()
	if k == nil || len(k.Mascara.Trazos[0].Puntos) != 4 {
		t.Fatalf("un trazo recto deja %+v", e.receta.Pasos)
	}
	for i, va := range []float64{0.75, 0.25, 0.85, 0.75} {
		if q := k.Mascara.Trazos[0].Puntos; !casi(q[i], va) {
			t.Errorf("en la mitad derecha pinta en %v", q)
		}
	}
}

// TestSePintaEnLaMismaCapa: el segundo trazo va con el primero, «Borrar» le resta, y el pincel
// nuevo estrena otra.
func TestSePintaEnLaMismaCapa(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	a.runaEditor('n')
	tocarFoto(e.lienzo, punto{0.2, 0.5})
	tocarFoto(e.lienzo, punto{0.4, 0.5})
	e.taller.ajustar(func() { e.taller.borrar = true })
	tocarFoto(e.lienzo, punto{0.4, 0.5})
	if len(e.receta.Pasos) != 1 || len(e.receta.Pasos[0].Mascara.Trazos) != 3 || !e.receta.Pasos[0].Mascara.Trazos[2].Borrar {
		t.Fatalf("tres trazos dejan %+v", e.receta.Pasos)
	}
	pulsarEditor(t, a, "editor.brushNew")
	tocarFoto(e.lienzo, punto{0.7, 0.5})
	if len(e.receta.Pasos) != 2 || e.receta.Pasos[1].Mascara.Trazos[0].Borrar {
		t.Errorf("el pincel nuevo deja %+v", e.receta.Pasos)
	}
}

// TestLasAsasMuevenLaCapa: la forma se lleva del marco y de su esquina, y la máscara, de sus
// puntas. Un asa que se cruza a medio arrastre no se coge, y Escape a mitad lo deja como estaba.
func TestLasAsasMuevenLaCapa(t *testing.T) {
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	a.runaEditor('u')
	arrastrarFoto(l, punto{0.2, 0.2}, punto{0.4, 0.6})
	l.DragEnd()
	a.runaEditor('v')
	e.taller.elegir(0)

	arrastrarFoto(l, punto{0.3, 0.4}, punto{0.4, 0.5}, punto{0.5, 0.5})
	l.DragEnd()
	if c := cajaDeForma(e.elegida().Params, e.mide()); !casi(c[0], 0.4) || !casi(c[1], 0.3) || !casi(c[2], 0.2) {
		t.Errorf("llevada del centro queda en %v", c)
	}
	arrastrarFoto(l, punto{0.6, 0.7}, punto{0.7, 0.9})
	l.DragEnd()
	if c := cajaDeForma(e.elegida().Params, e.mide()); !casi(c[0], 0.4) || !casi(c[2], 0.3) || !casi(c[3], 0.6) {
		t.Errorf("tirando de la esquina queda en %v", c)
	}

	antes, pasos := e.receta, e.hechos()
	arrastrarFoto(l, punto{0.5, 0.5}, punto{0.1, 0.1})
	l.CancelarArrastre()
	l.DragEnd()
	if !e.receta.Igual(antes) || e.hechos() != pasos {
		t.Errorf("cancelado a mitad queda %v, con %d cambios de %d", e.elegida().Params, e.hechos(), pasos)
	}
	arrastrarFoto(l, punto{0.05, 0.05}, punto{0.5, 0.5}, punto{0.6, 0.6})
	l.DragEnd()
	if !e.receta.Igual(antes) {
		t.Error("cruzar la forma a medio arrastre se la lleva")
	}

	// Con el teclado: el marco recibe el foco, y Supr la borra.
	w.Canvas().Focus(l.mando)
	if !strings.Contains(l.mando.AccessibilityLabel(), a.v.Traduce("editor.rectangle")) {
		t.Errorf("el marco se llama %q", l.mando.AccessibilityLabel())
	}
	l.mando.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	l.mando.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	l.mando.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if c := cajaDeForma(e.elegida().Params, e.mide()); !casi(c[0], 0.41) || !casi(c[1], 0.25) {
		t.Errorf("con las flechas queda en %v", c)
	}
	if w.Canvas().Focused() != l.mando {
		t.Error("moverla con las flechas pierde el foco")
	}

	e.taller.ponerMascara(model.MascaraLineal)
	arrastrarFoto(l, punto{0.5, 0.7}, punto{0.8, 0.9})
	l.DragEnd()
	if q := e.elegida().Mascara.Params; !casi(q["x1"], 0.8) || !casi(q["y1"], 0.9) || !casi(q["x0"], 0.5) {
		t.Errorf("la punta del degradado queda en %v", q)
	}
	w.Canvas().Focus(l.mando)
	l.mando.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if len(e.receta.Pasos) != 0 {
		t.Errorf("Supr deja %+v", e.receta.Pasos)
	}
}

// TestLicuarVaAprisa: mientras se arrastra, la foto sale de una copia pequeña y ocupa lo mismo;
// al soltar, de la buena.
func TestLicuarVaAprisa(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(1600, 800)))
	l := e.lienzo
	caja, tam := l.caja, l.tamPx
	a.runaEditor('y')
	arrastrarFoto(l, punto{0.23, 0.5}, punto{0.25, 0.5})
	antes := e.fuente
	arrastrarFoto(l, punto{0.25, 0.5}, punto{0.28, 0.5})
	if slices.Equal(antes.Pix, e.fuente.Pix) {
		t.Error("al seguir, la foto en pequeño es la de antes")
	}
	if n := e.fuente.Rect.Dx(); n != ladoAprisa {
		t.Errorf("licuando, la foto mide %d", n)
	}
	if l.caja != caja || l.tamPx != tam {
		t.Errorf("la foto se mueve al licuar: de %v %v a %v %v", caja, tam, l.caja, l.tamPx)
	}
	l.DragEnd()
	if n := e.fuente.Rect.Dx(); n != 1600 {
		t.Errorf("al soltar, la foto mide %d", n)
	}
	// Otro arrastre con los mismos mandos sigue en la misma capa. Y si se guarda antes de
	// soltarlo, la foto no se queda en pequeño.
	arrastrarFoto(l, punto{0.6, 0.5}, punto{0.7, 0.5})
	e.guardando = true
	l.DragEnd()
	e.guardando = false
	if n := e.fuente.Rect.Dx(); n != 1600 {
		t.Errorf("soltado mientras se guarda, la foto mide %d", n)
	}
	if len(e.receta.Pasos) != 1 || len(e.receta.Pasos[0].Mascara.Trazos) != 2 {
		t.Errorf("dos arrastres dejan %+v", e.receta.Pasos)
	}
}

// TestEscapeSueltaAntesDeSalir: primero la herramienta, después la capa y al final el editor.
func TestEscapeSueltaAntesDeSalir(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	a.runaEditor('n')
	tocarFoto(e.lienzo, punto{0.2, 0.5})
	escape := func() { a.teclaEditor(&fyne.KeyEvent{Name: fyne.KeyEscape}) }
	escape()
	if e.taller.puesta != herramientaMover || e.capaElegida != 0 {
		t.Fatalf("el primero deja %q y la capa %d", e.taller.puesta, e.capaElegida)
	}
	escape()
	if e.capaElegida != -1 || a.ed != e {
		t.Fatalf("el segundo deja la capa %d", e.capaElegida)
	}
	a.deshacerEditor()
	escape()
	if a.ed != nil {
		t.Error("el tercero no sale")
	}
}

// TestLosMandosDeLaCapaLaCambian: los de la forma, el texto y la máscara, desde el panel. El
// panel se rehace con cada cambio y quien se arrastra o en lo que se escribe es el mismo.
func TestLosMandosDeLaCapaLaCambian(t *testing.T) {
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	a.runaEditor('t')
	tocarFoto(e.lienzo, punto{0.5, 0.5})
	campo := enElEditor(t, e, func(*AreaFicha) bool { return true })
	if w.Canvas().Focused() != campo.Editor {
		t.Fatal("el texto nuevo no se puede escribir sin buscar su campo")
	}
	for _, r := range "Mar 7" { // la «r» no gira la foto: se escribe
		w.Canvas().Focused().TypedRune(r)
	}
	if p := e.elegida(); p == nil || p.Texto != "Mar 7" || len(e.receta.Pasos) != 1 {
		t.Fatalf("se escribe %+v", e.receta.Pasos)
	}
	a.deshacerEditor()
	if campo.Texto() != a.v.Traduce("editor.text") {
		t.Errorf("deshecho, el campo dice %q", campo.Texto())
	}

	deslizador := func(clave string) *ui.Deslizador {
		t.Helper()
		return enElEditor(t, e, func(s *ui.Deslizador) bool { return s.Rotulo == a.v.Traduce(clave) })
	}
	tamanyo := deslizador("editor.size")
	pasos := e.hechos()
	for _, x := range []float64{0.1, 0.2, 0.3} {
		tamanyo.AlCambiar(x)
		if deslizador("editor.size") != tamanyo {
			t.Fatal("moverlo lo cambia por otro: se suelta a mitad del arrastre")
		}
	}
	if e.elegida().Params["tamanyo"] != 0.3 || e.hechos() != pasos+1 {
		t.Errorf("queda %v en %d cambios", e.elegida().Params["tamanyo"], e.hechos()-pasos)
	}

	// El contorno y la sombra de antes de que hubiera efectos, solo donde ya están. La sombra
	// viene con su sitio la primera vez.
	if seLee(e.capa, a.v.Traduce("editor.shadow")) {
		t.Error("un texto nuevo enseña la sombra de los de antes")
	}
	e.taller.conCapa("", func(p *api.PasoReceta) { *p = conParams(*p, map[string]float64{"borde": 0.004}) })
	pulsarEditor(t, a, "editor.shadow")
	deslizador("editor.opacity").AlCambiar(0.5) // la primera, que la general va después
	if q := e.elegida().Params; q["sombra"] != 0.5 || q["sombraangulo"] != 45 || q["sombradistancia"] == 0 {
		t.Errorf("la sombra queda en %v", q)
	}

	e.taller.ponerMascara(model.MascaraRadial)
	deslizador("editor.softness").AlCambiar(0.9)
	pulsarEditor(t, a, "editor.maskInvert")
	if k := e.elegida().Mascara; k.Params["difuminado"] != 0.9 || !k.Invertida {
		t.Errorf("la máscara queda en %+v", k)
	}
	pulsarEditor(t, a, "editor.maskShow")
	if e.lienzo.sobre.Mascara == nil {
		t.Error("la máscara no se enseña")
	}
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
}

// TestTodasLasCapasTienenSusMandos: cada una del menú se estrena válida y su panel se pinta,
// con todas las herramientas puestas.
func TestTodasLasCapasTienenSusMandos(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(80, 40)))
	e.pestana = pestanaDeCapas
	for _, g := range catalogo().Capas {
		for _, tipo := range g.Tipos {
			if tipo == model.PasoLUT {
				continue // pide su fichero
			}
			e.taller.anyadir(tipo)
			if x := e.otras.eligiendo; x != nil {
				teselaParaPoner(x, a.g.fotos[1].ID).AlPulsar()
				fyne.DoAndWait(func() {})
			}
			if tipo == model.PasoSeparacion { // queda elegida la capa en la que se retoca el detalle
				if capas := capasDe(e.receta); e.capaElegida != len(capas)-1 || e.elegida().Tipo != model.PasoRetoque || capas[0].Paso.Tipo != tipo {
					t.Fatalf("separar deja elegida %+v", e.elegida())
				}
				e.taller.elegir(0)
			}
			if p := e.elegida(); p == nil || p.Tipo != tipo {
				t.Fatalf("%s: queda elegida %+v", tipo, p)
			}
			if err := model.Receta(e.receta).Valida(); err != nil {
				t.Errorf("%s: %v", tipo, err)
			}
			if !seLee(e.capa, a.v.Traduce("editor.opacity")) {
				t.Errorf("%s: sin mandos", tipo)
			}
			a.deshacerEditor()
		}
	}
	for _, h := range herramientas {
		e.taller.usar(h.id)
		if h.pista != "" && !seLee(e.capa, a.v.Traduce(h.pista)) {
			t.Errorf("%s: no dice cómo se usa", h.id)
		}
	}
}

// TestUnaTablaDeColorDeUnFichero: un `.cube` estrena su capa; lo que no lo es se avisa.
func TestUnaTablaDeColorDeUnFichero(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(80, 40)))
	dir := t.TempDir()
	bueno, malo := filepath.Join(dir, "rojo.cube"), filepath.Join(dir, "malo.cube")
	if err := os.WriteFile(bueno, []byte("LUT_3D_SIZE 2\n"+strings.Repeat("1 0 0\n", 8)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(malo, []byte("esto no es una tabla"), 0o600); err != nil {
		t.Fatal(err)
	}
	ruta := malo
	a.ElegirDelEditor = func() ([]string, error) { return []string{ruta}, nil }
	e.taller.anyadir(model.PasoLUT)
	esperar(t, "no llega el aviso del fichero malo", func() bool { return e.aviso == a.v.Traduce("editor.lutBad") })
	ruta = bueno
	e.taller.anyadir(model.PasoLUT)
	esperar(t, "no llega la capa con la tabla", func() bool { return len(e.receta.Pasos) == 1 })
	if m := render.NRGBA(render.Capas(e.fuente, model.Receta(e.receta), e.fuente.Rect.Size())); m.NRGBAAt(70, 20) != (color.NRGBA{R: 255, A: 255}) || e.aviso != "" {
		t.Errorf("con una tabla toda roja se ve %v, y el aviso dice %q", m.NRGBAAt(70, 20), e.aviso)
	}
}

// TestLaCurvaSeEditaConPunterosYTeclas: un toque añade, arrastrar mueve sin pasar del de al
// lado, y con el foco, las flechas y Supr.
func TestLaCurvaSeEditaConPunterosYTeclas(t *testing.T) {
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(80, 40)))
	pulsarEditor(t, a, "editor.tabLayers")
	pulsarEditor(t, a, "editor.addLayer")
	recorrer(w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if x, es := o.(*ui.ElementoMenu); es && x.Texto == a.v.Traduce("editor.curves") {
			x.Tapped(&fyne.PointEvent{})
		}
	})
	e.taller.conCapa("", func(p *api.PasoReceta) { p.Puntos = []float64{0, 0, 1, 1} })
	c := enElEditor(t, e, func(*CurvaEditable) bool { return true })
	donde := func(x, y float64) fyne.Position {
		pos, lado := c.caja()
		return pos.AddXY(float32(x)*lado, float32(1-y)*lado)
	}
	c.Tapped(&fyne.PointEvent{Position: donde(0.5, 0.7)})
	if p := e.elegida().Puntos; len(p) != 6 || !casi(p[2], 0.5) || !casi(p[3], 0.7) {
		t.Fatalf("un toque deja %v", p)
	}
	de, hacia := donde(0.5, 0.7), donde(1.4, 0.2)
	c.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: hacia}, Dragged: fyne.NewDelta(hacia.X-de.X, hacia.Y-de.Y)})
	c.DragEnd()
	if p := e.elegida().Puntos; p[2] != 0.99 || !casi(p[3], 0.2) {
		t.Errorf("arrastrado más allá del último queda en %v", p)
	}
	m, es := w.Canvas().Focused().(*puntoConFoco)
	if !es || m.i != 1 {
		t.Fatalf("el foco está en %T", w.Canvas().Focused())
	}
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if p := e.elegida().Puntos; !casi(p[3], 0.21) || w.Canvas().Focused() != m {
		t.Errorf("con la flecha queda en %v", p)
	}
	m.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if p := e.elegida().Puntos; len(p) != 4 {
		t.Errorf("Supr deja %v", p)
	}
	if err := model.Receta(e.receta).Valida(); err != nil {
		t.Error(err)
	}
}

// TestElTrazoNoSeMarcaDondeSeCruza: lo que se está pintando es translúcido y de una pieza, y un
// contorno cerrado es una línea y no una mancha.
func TestElTrazoNoSeMarcaDondeSeCruza(t *testing.T) {
	cruz := sobreLaFoto{Radio: 0.1, Trazo: []punto{{0.2, 0.5}, {0.8, 0.5}, {0.5, 0.2}, {0.5, 0.8}}}
	m := cruz.dibujar(200, 200, 1, recuadroDeFoto{0, 0, 200, 200, 0})
	tinta := m.RGBAAt(60, 100) // en el primer tramo, lejos de lo demás
	if tinta.A < 90 || tinta.A > 110 {
		t.Fatalf("el trazo pinta con %v", tinta)
	}
	for _, p := range []image.Point{{100, 100}, {160, 100}, {40, 100}, {100, 60}, {100, 160}} {
		if m.RGBAAt(p.X, p.Y) != tinta {
			t.Errorf("en %v pinta %v y en el resto %v", p, m.RGBAAt(p.X, p.Y), tinta)
		}
	}
	marco := sobreLaFoto{Lineas: [][]punto{{{0.2, 0.2}, {0.8, 0.2}, {0.8, 0.8}, {0.2, 0.8}, {0.2, 0.2}}}}.dibujar(200, 200, 1, recuadroDeFoto{0, 0, 200, 200, 0})
	if marco.RGBAAt(100, 100).A != 0 || marco.RGBAAt(100, 40).A == 0 {
		t.Error("el contorno se rellena, o no se ve")
	}
}

// TestLaBarraEstaEnteraYEnSuOrden: todas las herramientas, cada una con su nombre y su tecla.
func TestLaBarraEstaEnteraYEnSuOrden(t *testing.T) {
	teclas := make([]rune, 0, len(herramientas))
	for _, h := range herramientas {
		if slices.Contains(teclas, h.tecla) || h.tecla == 'r' || h.tecla == 'c' {
			t.Errorf("la tecla de %s ya es de otra", h.id)
		}
		teclas = append(teclas, h.tecla)
	}
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	for _, tam := range []fyne.Size{fyne.NewSize(1280, 800), fyne.NewSize(400, 800)} {
		w.Resize(tam)
		a.pintarEditor()
		if l := e.lienzo.tamPx; l.Width < 100 || l.Height < 50 {
			t.Errorf("a %v la foto se queda en %v", tam, l)
		}
		for _, h := range herramientas {
			mandoDelEditor(t, a, h.rotulo)
		}
	}
}
