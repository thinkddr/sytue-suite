// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
)

// seleccionando es el editor con las cuatro bandas de 800 × 400, y las teclas que cambian un gesto.
type seleccionando struct {
	t          *testing.T
	a          *App
	w          fyne.Window
	e          *estadoEditor
	mayus, alt bool
}

func aSeleccionar(t *testing.T) *seleccionando {
	t.Helper()
	a, _, w, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	x := &seleccionando{t: t, a: a, w: w, e: e}
	mayus, alt := mayusPulsada, altPulsada
	t.Cleanup(func() { mayusPulsada, altPulsada = mayus, alt })
	mayusPulsada, altPulsada = func() bool { return x.mayus }, func() bool { return x.alt }
	return x
}

func (x *seleccionando) arrastrar(puntos ...punto) {
	arrastrarFoto(x.e.lienzo, puntos...)
	x.e.lienzo.DragEnd()
}

func (x *seleccionando) atajo(s fyne.Shortcut) {
	x.t.Helper()
	for _, suyo := range x.a.atajosDelEditor() {
		if suyo.teclas.ShortcutName() == s.ShortcutName() {
			suyo.hacer()
			return
		}
	}
	x.t.Fatalf("%q no hace nada en el editor", s.ShortcutName())
}

func (x *seleccionando) conCtrl(tecla fyne.KeyName, mas fyne.KeyModifier) {
	x.atajo(&desktop.CustomShortcut{KeyName: tecla, Modifier: fyne.KeyModifierShortcutDefault | mas})
}

func (x *seleccionando) tecla(k fyne.KeyName) { x.a.teclaEditor(&fyne.KeyEvent{Name: k}) }

// puntos son los de lo seleccionado, si es una sola zona.
func (x *seleccionando) puntos() []float64 {
	x.t.Helper()
	k := x.e.seleccionada()
	if k == nil || k.Tipo != model.MascaraPincel || len(k.Trazos) != 1 || !k.Trazos[0].EsZona() {
		x.t.Fatalf("no es una zona: %+v", k)
	}
	return k.Trazos[0].Puntos
}

func (x *seleccionando) quiere(que string, puntos ...float64) {
	x.t.Helper()
	hay := x.puntos()
	if len(hay) != len(puntos) {
		x.t.Fatalf("%s: %v, y no %v", que, hay, puntos)
	}
	for i := range hay {
		if d := hay[i] - puntos[i]; d < -0.003 || d > 0.003 {
			x.t.Fatalf("%s: %v, y no %v", que, hay, puntos)
		}
	}
}

var enUnCuadro = []float64{0.1, 0.1, 0.5, 0.1, 0.5, 0.5, 0.1, 0.5}

func (x *seleccionando) marcar() {
	x.a.runaEditor('m')
	x.arrastrar(punto{0.1, 0.1}, punto{0.3, 0.3}, punto{0.5, 0.5})
}

// Las de este fichero, VISTAS EN ROJO (2026-12-28) quitando lo que vigilan.

// TestUnMarcoSelecciona: deja lo rodeado sin estrenar nada, y un ajuste nuevo se queda dentro. No
// es de la foto: ni se guarda ni la da por cambiada. Un toque sin arrastrar la suelta.
func TestUnMarcoSelecciona(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	x.quiere("el marco", enUnCuadro...)
	if x.e.pestana != pestanaDeSeleccion || len(x.e.receta.Pasos) != 0 || x.e.sucia() {
		t.Errorf("seleccionar deja la pestaña %d y %+v", x.e.pestana, x.e.receta.Pasos)
	}
	x.e.taller.anyadir(api.PasoExposicion)
	if k := x.e.receta.Pasos[0].Mascara; k == nil || !reflect.DeepEqual(k, x.e.seleccionada()) || x.e.pestana != pestanaDeCapas {
		t.Errorf("la capa sale con %+v", k)
	}
	x.e.taller.anyadir(model.PasoTexto)
	if k := x.e.elegida(); k.Tipo != model.PasoTexto || k.Mascara != nil {
		t.Errorf("un texto se recorta con %+v", k.Mascara)
	}
	x.a.runaEditor('m')
	tocarFoto(x.e.lienzo, punto{0.9, 0.9})
	if x.e.seleccionada() != nil {
		t.Error("un toque fuera no la suelta")
	}
	x.a.deshacerEditor()
	x.quiere("al deshacer", enUnCuadro...)
}

// TestMayusSumaYAltResta: pulsadas antes dicen cómo se junta; ya arrastrando, la forma.
func TestMayusSumaYAltResta(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	x.mayus = true
	x.arrastrar(punto{0.6, 0.1}, punto{0.7, 0.2})
	x.mayus, x.alt = false, true
	x.arrastrar(punto{0.2, 0.2}, punto{0.3, 0.3})
	x.alt = false
	z := x.e.seleccionada().Trazos
	if len(z) != 3 || z[1].Borrar || !z[2].Borrar || !casi(z[1].Puntos[0], 0.6) || !casi(z[1].Puntos[4], 0.7) || !casi(z[1].Puntos[5], 0.2) {
		t.Fatalf("sumar y restar dejan %+v", z)
	}
	x.mayus, x.alt = true, true
	x.arrastrar(punto{0, 0}, punto{0.3, 1})
	x.mayus, x.alt = false, false
	if k := x.e.seleccionada(); k.Tipo != model.MascaraCompuesta || k.Partes[1].Op != model.OpCortar {
		t.Errorf("con las dos queda %+v", k)
	}
	x.conCtrl(fyne.KeyD, 0)
	// Cuadrado y desde el centro: el lado largo manda. La foto es el doble de ancha.
	arrastrarFoto(x.e.lienzo, punto{0.5, 0.5}, punto{0.55, 0.52})
	x.mayus, x.alt = true, true
	x.arrastrar(punto{0.55, 0.52}, punto{0.6, 0.55})
	x.mayus, x.alt = false, false
	x.quiere("desde el centro", 0.4, 0.3, 0.6, 0.3, 0.6, 0.7, 0.4, 0.7)
	x.conCtrl(fyne.KeyD, 0)
	x.e.taller.sel.op.forma = marcoFila
	x.arrastrar(punto{0.5, 0.5}, punto{0.52, 0.5})
	if q := x.puntos(); q[0] != 0 || q[2] != 1 || q[5]-q[1] < 0.0024 || q[5]-q[1] > 0.0076 {
		t.Errorf("la fila queda en %v", q)
	}
}

// TestArrastrarDentroLaMueve: y se deshace de una vez, y Escape la deja donde estaba.
func TestArrastrarDentroLaMueve(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	movida := []float64{0.2, 0.3, 0.6, 0.3, 0.6, 0.7, 0.2, 0.7}
	x.arrastrar(punto{0.2, 0.2}, punto{0.25, 0.3}, punto{0.3, 0.4})
	x.quiere("al arrastrarla", movida...)
	x.a.deshacerEditor()
	x.quiere("al deshacer", enUnCuadro...)
	arrastrarFoto(x.e.lienzo, punto{0.2, 0.2}, punto{0.25, 0.3}, punto{0.3, 0.4})
	x.e.lienzo.CancelarArrastre()
	x.quiere("al dejarlo a medias", enUnCuadro...)
}

// TestElLazoAGolpes: Retroceso quita el último, Intro cierra, Escape lo deja, y un golpe sobre el
// primero también cierra.
func TestElLazoAGolpes(t *testing.T) {
	x := aSeleccionar(t)
	l := x.e.lienzo
	x.a.runaEditor('l')
	x.e.taller.sel.op.lazo = lazoPoligonal
	for _, p := range []punto{{0.1, 0.1}, {0.5, 0.1}, {0.75, 0.7}, {0.6, 0.9}} {
		tocarFoto(l, p)
	}
	l.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: l.desdeMarco(punto{0.2, 0.8})}})
	if q := l.sobre.Lineas; len(q) != 1 || len(q[0]) != 5 || !casi(q[0][4][1], 0.8) {
		t.Errorf("a medias se ve %v", q)
	}
	x.tecla(fyne.KeyBackspace)
	x.tecla(fyne.KeyReturn)
	x.quiere("con tres golpes", 0.1, 0.1, 0.5, 0.1, 0.75, 0.7)
	x.conCtrl(fyne.KeyD, 0)
	tocarFoto(l, punto{0.1, 0.1})
	x.tecla(fyne.KeyEscape)
	if x.e.taller.puesta != herramientaLazo || x.e.taller.sel.abierto != nil {
		t.Error("Escape suelta el lazo antes que la herramienta")
	}
	x.tecla(fyne.KeyReturn)
	if x.e.seleccionada() != nil {
		t.Errorf("sin lazo, Intro selecciona %+v", x.e.seleccionada())
	}
	for _, p := range []punto{{0.1, 0.1}, {0.5, 0.1}, {0.5, 0.5}, {0.105, 0.105}} {
		tocarFoto(l, p)
	}
	x.quiere("sobre el primero", 0.1, 0.1, 0.5, 0.1, 0.5, 0.5)
}

// TestElLazoMagneticoVaPorElBorde: entre dos golpes cerca del cambio de banda, por él.
func TestElLazoMagneticoVaPorElBorde(t *testing.T) {
	x := aSeleccionar(t)
	l := x.e.lienzo
	x.a.runaEditor('l')
	x.e.taller.sel.op.lazo = lazoMagnetico
	tocarFoto(l, punto{0.23, 0.1})
	l.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: l.desdeMarco(punto{0.23, 0.9})}})
	porEl := func(que string, linea []punto) {
		t.Helper()
		// Dónde pasa por la mitad de la foto.
		for i, p := range linea[1:] {
			de := linea[i]
			if (de[1] < 0.5) == (p[1] < 0.5) {
				continue
			}
			if en := de[0] + (p[0]-de[0])*(0.5-de[1])/(p[1]-de[1]); en > 0.245 && en < 0.255 {
				return
			}
		}
		t.Errorf("%s no sigue el borde: %v", que, linea)
	}
	porEl("hasta el puntero", l.sobre.Lineas[0])
	tocarFoto(l, punto{0.23, 0.9})
	tocarFoto(l, punto{0.6, 0.9})
	porEl("ya dado", x.e.taller.sel.abierto.camino)
	x.tecla(fyne.KeyBackspace)
	if a := x.e.taller.sel.abierto; len(a.golpes) != 2 || !casi(a.ultimo[1], 0.9) || !casi(a.ultimo[0], 0.23) {
		t.Errorf("quitar un golpe deja %+v", a.golpes)
	}
	tocarFoto(l, punto{0.6, 0.5})
	x.tecla(fyne.KeyReturn)
	if q := x.puntos(); len(q) < 6 || x.e.taller.sel.abierto != nil {
		t.Errorf("el lazo cerrado queda en %v", q)
	}
}

// TestLaVarita: coge la banda que se toca; arrastrando, con más tolerancia, y sin «junto», ese
// color esté donde esté.
func TestLaVarita(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('w')
	tocarFoto(x.e.lienzo, punto{0.1, 0.5})
	if q := x.puntos(); !casi(slices.Max(q[:2]), max(q[0], q[1])) || !coge(x, 0.1, 0.5) || coge(x, 0.3, 0.5) {
		t.Errorf("la varita coge %v", q)
	}
	x.e.taller.sel.op.unida, x.e.taller.sel.op.modelo = false, 2
	tocarFoto(x.e.lienzo, punto{0.4, 0.5})
	quiero := map[string]float64{"r": 0, "g": 1, "b": 0, "modelo": 2, "tolerancia": 0.12, "suavidad": 0}
	if k := x.e.seleccionada(); k.Tipo != model.MascaraMuestra || !reflect.DeepEqual(k.Params, quiero) {
		t.Errorf("sin «junto» deja %+v", k)
	}
	x.arrastrar(punto{0.4, 0.5}, punto{0.45, 0.5}, punto{0.5, 0.5})
	if n := x.e.seleccionada().Params["tolerancia"]; n <= 0.13 || n > toleranciaMaxima {
		t.Errorf("arrastrar deja la tolerancia en %v", n)
	}
	x.a.deshacerEditor()
	if n := x.e.seleccionada().Params["tolerancia"]; n != 0.12 {
		t.Errorf("deshacer el arrastre deja %v", n)
	}
}

// coge dice si ese punto de la foto está seleccionado, por lo que se enseña.
func coge(x *seleccionando, a, b float64) bool {
	x.t.Helper()
	m := x.e.lienzo.sobre.Seleccion
	if m == nil {
		x.t.Fatal("no se enseña nada seleccionado")
	}
	return m.AlphaAt(int(a*float64(m.Rect.Dx())), int(b*float64(m.Rect.Dy()))).A > 127
}

// TestElPincelDeSeleccionar: coge lo de debajo sin pasarse del borde; afinar necesita algo que
// afinar, y cada pasada suma.
func TestElPincelDeSeleccionar(t *testing.T) {
	x := aSeleccionar(t)
	x.a.runaEditor('a')
	x.e.taller.radio = 0.05
	x.arrastrar(punto{0.23, 0.3}, punto{0.23, 0.5}, punto{0.23, 0.7})
	if !coge(x, 0.21, 0.5) || !coge(x, 0.24, 0.5) || coge(x, 0.255, 0.5) || coge(x, 0.1, 0.5) {
		t.Errorf("la pasada coge %v", x.puntos())
	}
	x.e.taller.sel.op.bordes = false
	x.arrastrar(punto{0.7, 0.3}, punto{0.7, 0.5}, punto{0.7, 0.7})
	if k := x.e.seleccionada(); len(k.Trazos) != 2 || k.Trazos[1].Radio != 0.05 || !coge(x, 0.21, 0.5) {
		t.Errorf("dos pasadas dejan %+v", k)
	}
	x.e.taller.sel.op.brocha = model.OpAfinar
	x.arrastrar(punto{0.21, 0.3}, punto{0.21, 0.5})
	if k := x.e.seleccionada(); k.Tipo != model.MascaraCompuesta || k.Partes[1].Op != model.OpAfinar {
		t.Errorf("afinar deja %+v", k)
	}
	x.conCtrl(fyne.KeyD, 0)
	x.arrastrar(punto{0.21, 0.3}, punto{0.21, 0.5})
	if x.e.seleccionada() != nil {
		t.Errorf("sin nada que afinar deja %+v", x.e.seleccionada())
	}
}

// conDisco es una foto lisa con un disco en medio.
func conDisco() *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, 300, 200))
	for y := range 200 {
		for x := range 300 {
			c := color.NRGBA{R: 90, G: 120, B: 150, A: 255}
			if (x-150)*(x-150)+(y-100)*(y-100) < 40*40 {
				c = color.NRGBA{R: 220, G: 60, B: 30, A: 255}
			}
			m.SetNRGBA(x, y, c)
		}
	}
	return m
}

// TestElObjetoYElSujeto: el de dentro de una caja y el de la foto; donde no hay nada, se dice.
func TestElObjetoYElSujeto(t *testing.T) {
	x := aSeleccionar(t)
	ponerFoto(x.a, conDisco())
	x.a.runaEditor('k')
	x.arrastrar(punto{0.7, 0.85}, punto{0.5, 0.5}, punto{0.3, 0.15}) // de abajo a la derecha
	if !coge(x, 0.5, 0.5) || coge(x, 0.33, 0.2) || coge(x, 0.1, 0.5) {
		t.Errorf("el objeto queda en %v", x.puntos())
	}
	x.conCtrl(fyne.KeyD, 0)
	pulsarEditor(t, x.a, "editor.selSubject")
	if !coge(x, 0.5, 0.5) || coge(x, 0.1, 0.1) || x.e.aviso != "" {
		t.Errorf("el sujeto queda en %v, con %q", x.puntos(), x.e.aviso)
	}
	ponerFoto(x.a, lisa(300, 200, color.NRGBA{R: 90, G: 90, B: 90, A: 255}))
	x.conCtrl(fyne.KeyD, 0)
	x.arrastrar(punto{0.4, 0.4}, punto{0.4, 0.401})
	if x.e.seleccionada() == nil && x.e.aviso != x.a.v.Traduce("editor.wandNothing") {
		t.Errorf("sin nada que coger dice %q", x.e.aviso)
	}
}

// TestPintarNoSeSaleDeLoSeleccionado: y con otra cosa seleccionada empieza otra capa.
func TestPintarNoSeSaleDeLoSeleccionado(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	x.a.runaEditor('n')
	x.arrastrar(punto{0.2, 0.2}, punto{0.3, 0.2})
	x.arrastrar(punto{0.2, 0.3}, punto{0.3, 0.3})
	if n := len(x.e.receta.Pasos); n != 1 {
		t.Fatalf("dos trazos dejan %d capas", n)
	}
	k := x.e.receta.Pasos[0].Mascara
	if k.Tipo != model.MascaraCompuesta || len(k.Partes) != 2 || len(k.Partes[0].Trazos) != 2 || k.Partes[1].Op != model.OpCortar {
		t.Fatalf("pintar dentro deja %+v", k)
	}
	x.conCtrl(fyne.KeyD, 0)
	x.arrastrar(punto{0.7, 0.7}, punto{0.8, 0.7})
	if n := len(x.e.receta.Pasos); n != 2 || x.e.receta.Pasos[1].Mascara.Tipo != model.MascaraPincel {
		t.Errorf("con otra selección quedan %+v", x.e.receta.Pasos)
	}
}

// TestRetocarLoSeleccionado: los mandos se deshacen de una vez cada uno, los atajos van y vuelven,
// y restablecer la foto no la suelta.
func TestRetocarLoSeleccionado(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	d := enElEditor(t, x.e, func(d *ui.Deslizador) bool { return d.Rotulo == x.a.v.Traduce("editor.grow") })
	d.AlCambiar(0.1)
	d.AlCambiar(0.2)
	if n := x.e.seleccionada().Params["crecer"]; n != 0.2 {
		t.Fatalf("crecer se queda en %v", n)
	}
	x.a.deshacerEditor()
	if k := x.e.seleccionada(); len(k.Params) != 0 {
		t.Errorf("deshacer deja %v", k.Params)
	}
	x.a.rehacerEditor()
	if n := x.e.seleccionada().Params["crecer"]; n != 0.2 {
		t.Errorf("rehacer deja %v", n)
	}
	x.conCtrl(fyne.KeyI, fyne.KeyModifierShift)
	if !x.e.seleccionada().Invertida || coge(x, 0.3, 0.3) || !coge(x, 0.9, 0.9) {
		t.Error("invertirla no la invierte")
	}
	x.conCtrl(fyne.KeyD, 0)
	x.conCtrl(fyne.KeyD, fyne.KeyModifierShift)
	if k := x.e.seleccionada(); k == nil || !k.Invertida {
		t.Errorf("otra vez deja %+v", k)
	}
	x.atajo(&fyne.ShortcutSelectAll{})
	if !seleccion.EsToda(x.e.seleccionada()) || !coge(x, 0.99, 0.01) {
		t.Errorf("todo deja %+v", x.e.seleccionada())
	}
	x.a.girarMarco(90)
	x.a.ponerHistorial(x.e.restablecer())
	if len(x.e.receta.Pasos) != 0 || x.e.seleccionada() == nil {
		t.Errorf("restablecer deja %+v y %+v", x.e.receta.Pasos, x.e.seleccionada())
	}
	x.a.deshacerEditor()
	if len(x.e.receta.Pasos) != 1 || x.e.seleccionada() == nil {
		t.Errorf("volver de restablecer deja %+v", x.e.receta.Pasos)
	}
}

// TestALaMascaraDeLaCapa: en su lugar o junto con la que tenga.
func TestALaMascaraDeLaCapa(t *testing.T) {
	x := aSeleccionar(t)
	lineal := model.Mascara{Tipo: model.MascaraLineal, Params: map[string]float64{"x0": 0, "y0": 0, "x1": 1, "y1": 1}}
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: []api.PasoReceta{{Tipo: api.PasoExposicion, Params: map[string]float64{"valor": 1, "opacidad": 1}, Mascara: &lineal}}})
	x.e.elegir(0)
	x.marcar()
	poner := func(modo string) *model.Mascara {
		t.Helper()
		pulsarEditor(t, x.a, "editor.selToMask")
		pulsarEnElMenu(t, x.a, x.w, modo)
		return x.e.receta.Pasos[0].Mascara
	}
	if k := poner("editor.blendSubtract"); k.Tipo != model.MascaraCompuesta || !reflect.DeepEqual(k.Partes[0], lineal) || k.Partes[1].Op != model.OpRestar {
		t.Errorf("restarla deja %+v", k)
	}
	if k := poner("editor.selNew"); !reflect.DeepEqual(k, x.e.seleccionada()) {
		t.Errorf("en su lugar deja %+v", k)
	}
	// Y de la capa se puede volver a coger.
	x.conCtrl(fyne.KeyD, 0)
	pulsarEditor(t, x.a, "editor.select")
	pulsarEnElMenu(t, x.a, x.w, "editor.mask")
	x.quiere("la de la capa", enUnCuadro...)
}

// TestCorregirLoSeleccionado: tapa justo eso.
func TestCorregirLoSeleccionado(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	x.e.taller.corregirSeleccion()
	if p := x.e.receta.Pasos; len(p) != 1 || p[0].Tipo != model.PasoCorregir || !reflect.DeepEqual(p[0].Mascara, x.e.seleccionada()) {
		t.Fatalf("corregir deja %+v", p)
	}
	// Invertida ya no es una línea: se rodea por su contorno.
	x.a.deshacerEditor()
	x.a.runaEditor('m')
	x.arrastrar(punto{0, 0.2}, punto{0.5, 0.5}, punto{1, 1})
	x.e.taller.invertirSeleccion()
	x.e.taller.corregirSeleccion()
	p := x.e.receta.Pasos
	if len(p) != 1 || p[0].Mascara.Tipo != model.MascaraPincel {
		t.Fatalf("corregir lo de fuera deja %+v", p)
	}
	for i, y := range p[0].Mascara.Trazos[0].Puntos {
		if i%2 == 1 && y > 0.21 {
			t.Fatalf("corregir lo de fuera se mete en lo de dentro: %v", p[0].Mascara.Trazos)
		}
	}
}

// TestLasAsasDeLaSeleccion: la llevan, la estiran y la giran, y se deshace cada una de una vez.
func TestLasAsasDeLaSeleccion(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	pulsarEditor(t, x.a, "editor.selMove")
	pulsarEditor(t, x.a, "editor.selHandles")
	l := x.e.lienzo
	if x.e.taller.puesta != herramientaMover || len(l.sobre.Asas) != 10 {
		t.Fatalf("con %q hay %d asas", x.e.taller.puesta, len(l.sobre.Asas))
	}
	// Con la foto llenando el lienzo, todas a mano: la de girar, hacia dentro.
	vistas := 0
	for _, o := range test.WidgetRenderer(l).Objects() {
		if c, ok := o.(*canvas.Circle); ok && c.Visible() && c.Size().Width == ladoAsa {
			vistas++
		}
	}
	if vistas != 10 {
		t.Errorf("se ven %d asas de las 10", vistas)
	}
	x.arrastrar(punto{0.5, 0.5}, punto{0.55, 0.55}, punto{0.6, 0.6})
	x.quiere("al llevarla", 0.2, 0.2, 0.6, 0.2, 0.6, 0.6, 0.2, 0.6) // una línea se mueve entera
	if !coge(x, 0.55, 0.55) || coge(x, 0.15, 0.15) {
		t.Error("no se ve donde se ha llevado")
	}
	x.a.deshacerEditor()
	x.quiere("al deshacer", enUnCuadro...)
	x.arrastrar(punto{1, 1}, punto{0.9, 0.9}, punto{0.5, 0.5}) // la esquina: a la mitad
	if q := x.e.seleccionada().Sitio; !casi(q["ancho"], 0.5) || !casi(q["x"], 0.25) {
		t.Errorf("estirarla la deja en %v", q)
	}
	// Con otra herramienta se quitan.
	x.a.runaEditor('w')
	if len(l.sobre.Asas) != 0 || x.e.taller.sel.moviendo {
		t.Error("las asas siguen con la varita")
	}
}

// TestLasGuardadas: con su nombre, se cargan, se cambian y van y vuelven por un fichero.
func TestLasGuardadas(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	guardada := x.e.seleccionada()
	x.a.w = nil // sin ventana, el diálogo acepta lo que trae
	x.e.taller.pedirNombre("editor.selSave", "  Cielo ", func(nombre string) {
		x.e.taller.conGuardadas(func(r model.Receta) model.Receta { return seleccion.Guardada(r, nombre, *guardada) })
	})
	x.a.w = x.w
	if s := x.e.receta.Selecciones; len(s) != 1 || s[0].Nombre != "Cielo" || !x.e.sucia() {
		t.Fatalf("guardarla deja %+v", s)
	}
	x.conCtrl(fyne.KeyD, 0)
	nombre := i18n.Vars{"name": "Cielo"}
	cargar := x.a.v.Traduce("editor.selLoad", nombre)
	enElEditor(t, x.e, func(b *BotonEditor) bool { return b.Nombre == cargar }).AlPulsar()
	x.quiere("al cargarla", enUnCuadro...)

	del := func(opcion string) {
		t.Helper()
		mas := x.a.v.Traduce("editor.selMore", nombre)
		enElEditor(t, x.e, func(b *ui.BotonIcono) bool { return b.Rotulo == mas }).Tapped(&fyne.PointEvent{})
		pulsarEnElMenu(t, x.a, x.w, opcion)
	}
	escrito, antes := make(chan []byte, 1), escribirComo
	t.Cleanup(func() { escribirComo = antes })
	escribirComo = func(_, nombre string, datos []byte, _ ...string) (string, error) {
		if nombre != "Cielo.json" {
			t.Errorf("el fichero se llama %q", nombre)
		}
		escrito <- datos
		return nombre, nil
	}
	del("editor.selExport")
	ruta := filepath.Join(t.TempDir(), "Cielo.json")
	if err := os.WriteFile(ruta, <-escrito, 0o600); err != nil {
		t.Fatal(err)
	}
	del("editor.selDelete")
	if len(x.e.receta.Selecciones) != 0 {
		t.Errorf("quitarla deja %+v", x.e.receta.Selecciones)
	}
	x.conCtrl(fyne.KeyD, 0)
	x.a.ElegirDelEditor = func() ([]string, error) { return []string{ruta}, nil }
	x.e.taller.traerSeleccion()
	esperar(t, "la selección del fichero", func() bool { return x.e.seleccionada() != nil })
	x.quiere("la del fichero", enUnCuadro...)
	if err := os.WriteFile(ruta, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	x.e.taller.traerSeleccion()
	esperar(t, "el aviso", func() bool { return x.e.aviso == x.a.v.Traduce("editor.selBad") })
}

// TestComoSeVeLaSeleccion: la línea, o lo de fuera tapado; «q» va de una a otra.
func TestComoSeVeLaSeleccion(t *testing.T) {
	x := aSeleccionar(t)
	x.marcar()
	r := test.WidgetRenderer(x.e.lienzo).(*lienzoEditorRenderer).encima.seleccion
	if r.hormigas.Hidden || !r.tapa.Hidden {
		t.Error("no se ve la línea")
	}
	x.a.runaEditor('q')
	if !r.hormigas.Hidden || r.tapa.Hidden {
		t.Fatal("«q» no tapa lo de fuera")
	}
	tapa := r.tapa.Image.(*image.NRGBA)
	en := func(a, b float64) color.NRGBA {
		return tapa.NRGBAAt(int(a*float64(tapa.Rect.Dx())), int(b*float64(tapa.Rect.Dy())))
	}
	if en(0.3, 0.3).A != 0 || en(0.8, 0.8) != tapas[vistaRoja] {
		t.Errorf("dentro hay %v y fuera %v", en(0.3, 0.3), en(0.8, 0.8))
	}
	x.a.runaEditor('q')
	if r.hormigas.Hidden || r.tapa.Image != nil {
		t.Error("la segunda «q» no vuelve a la línea")
	}
	x.conCtrl(fyne.KeyD, 0)
	if !r.hormigas.Hidden || !r.tapa.Hidden {
		t.Error("sin selección se sigue viendo")
	}
}

// TestLasRayasVanPorElBorde: y miden lo mismo vaya la línea hacia donde vaya.
func TestLasRayasVanPorElBorde(t *testing.T) {
	coge := image.NewAlpha(image.Rect(0, 0, 6, 5))
	for y := 1; y < 4; y++ {
		for x := 1; x < 5; x++ {
			coge.SetAlpha(x, y, color.Alpha{A: 255})
		}
	}
	donde, pasos := porSuBorde(cogidos(coge, 6, 5), 6, 5)
	// Los diez del marco de 4 × 3, sin los dos de dentro y uno detrás de otro.
	if !slices.Equal(donde, []int{7, 8, 9, 10, 16, 22, 21, 20, 19, 13}) || !slices.Equal(pasos, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Errorf("va por %v, con %v", donde, pasos)
	}
	var l lineaQueAnda
	l.poner(coge, 6, 5, recuadroDeFoto{0, 0, 6, 5, 0})
	m := l.pintada(2, 0)
	if m.NRGBAAt(1, 1).R != 255 || m.NRGBAAt(3, 1).R != 0 || m.NRGBAAt(2, 2).A != 0 {
		t.Errorf("las rayas quedan en %v", m.Pix)
	}
	if m = l.pintada(2, 0.5); m.NRGBAAt(1, 1).R != 0 {
		t.Error("las rayas no andan")
	}
	if n := len(m.Pix); n != 6*5*4 {
		t.Errorf("la imagen mide %d", n)
	}
}

// TestLosCanalesDeLaCapa: en uno solo, y siempre en alguno.
func TestLosCanalesDeLaCapa(t *testing.T) {
	x := aSeleccionar(t)
	x.e.taller.anyadir(api.PasoExposicion)
	canales := func() (float64, bool) { n, hay := x.e.elegida().Params["canales"]; return n, hay }
	for _, c := range losTres {
		pulsarEditor(t, x.a, c)
	}
	if n, _ := canales(); n != 4 {
		t.Errorf("sin ninguno queda en %v", n)
	}
	pulsarEditor(t, x.a, losTres[0])
	pulsarEditor(t, x.a, losTres[1])
	if n, hay := canales(); hay {
		t.Errorf("con los tres dice %v", n)
	}
}
