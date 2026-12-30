// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"maps"
	"math"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Lo mismo que `editor-forma.test.tsx`, con el núcleo de verdad.
//
// VISTAS EN ROJO (2026-12-29), una a una: sin juntar los nudos elegidos ni soltar los de otra malla,
// sin asas, sin Mayús ni Alt, sin pegarse al borde, contando dos toques donde no los hay, y con cada
// botón de menos.

// conForma es el editor con esa capa y ella elegida, sobre la foto de 400 × 300.
func conForma(t *testing.T, pasos ...api.PasoReceta) *seleccionando {
	t.Helper()
	x := aPintar(t, 'v', pasos...)
	x.e.pestana = pestanaDeCapas
	x.e.taller.elegir(len(pasos) - 1)
	return x
}

func (x *seleccionando) capa() api.PasoReceta {
	x.t.Helper()
	p := x.e.elegida()
	if p == nil {
		x.t.Fatal("no hay ninguna capa elegida")
	}
	return *p
}

// nudo es dónde se ve ese, contando desde uno.
func (x *seleccionando) nudo(n int) punto {
	return punto(deformar.MallaDe(x.capa()).Nudos[n-1].Vista.En)
}

func (x *seleccionando) quiereEn(que string, hay, donde punto) {
	x.t.Helper()
	if math.Hypot(hay[0]-donde[0], hay[1]-donde[1]) > 0.004 {
		x.t.Errorf("%s está en %v, y no en %v", que, hay, donde)
	}
}

func (x *seleccionando) elegidos(quiere ...int) {
	x.t.Helper()
	var hay []int
	for i, s := range x.e.lienzo.sobre.Tiradores {
		if s.Elegido {
			hay = append(hay, i+1)
		}
	}
	if !slices.Equal(hay, quiere) {
		x.t.Errorf("están elegidos %v, y no %v", hay, quiere)
	}
}

// tirador es el widget que lleva el foco de ese.
func (x *seleccionando) tirador(clave string, n int) *puntoConFoco {
	x.t.Helper()
	nombre := x.a.v.Traduce(clave, i18n.Vars{"n": n})
	for _, p := range x.e.lienzo.puntos {
		if p.Visible() && p.AccessibilityLabel() == nombre {
			return p
		}
	}
	x.t.Fatalf("no se puede enfocar %q", nombre)
	return nil
}

func (x *seleccionando) conFlecha(p *puntoConFoco, tecla fyne.KeyName) {
	x.w.Canvas().Focus(p)
	p.TypedKey(&fyne.KeyEvent{Name: tecla})
}

// deDos elige la primera o la segunda opción de ese mando.
func (x *seleccionando) deDos(rotulo string, i int) {
	x.t.Helper()
	enElEditor(x.t, x.e, func(s *ui.Segmentado) bool { return s.Rotulo == x.a.v.Traduce(rotulo) }).AlElegir(i)
}

func mallaNueva(columnas, filas int) api.PasoReceta {
	p := capaNueva(model.PasoMalla)
	for i := 2; i < columnas; i++ {
		p, _ = deformar.Aplicar(p, deformar.Orden{Que: "partir"})
	}
	for i := 2; i < filas; i++ {
		p, _ = deformar.Aplicar(p, deformar.Orden{Que: "partir", Filas: true})
	}
	return p
}

func TestUnNudoSeLlevaConLosElegidos(t *testing.T) {
	x := conForma(t, mallaNueva(2, 2))
	x.a.runaEditor(';') // con el imán, cerca del borde se queda en el borde
	x.llevar(0, 0, 20, 30, 40, 30)
	x.quiereEn("el nudo cogido", x.nudo(1), punto{0.1, 0.1})
	x.elegidos(1)
	x.e.lienzo.DragEnd()
	if x.w.Canvas().Focused() != x.tirador("editor.pointN", 1) {
		t.Error("el que se suelta no se queda con el foco")
	}
	x.a.deshacerEditor()
	x.quiereEn("deshecho de una vez, el nudo", x.nudo(1), punto{0, 0})
	x.trazar(0, 0, 40, 30, 1, 0) // volver casi hasta el principio también es llevarlo
	if en := x.nudo(1); !casi(en[0], 0.0025) || !casi(en[1], 0) {
		t.Errorf("de vuelta, el nudo está en %v", en)
	}
	x.a.deshacerEditor()

	// Con Mayús se elige otro más, o se suelta el que ya lo está; y van juntos.
	x.mayus = true
	tocarFoto(x.e.lienzo, punto{1, 0})
	x.mayus = false
	x.elegidos(1, 2)
	x.conFlecha(x.tirador("editor.pointN", 2), fyne.KeyDown)
	x.conFlecha(x.tirador("editor.pointN", 2), fyne.KeyDown)
	x.quiereEn("el primero", x.nudo(1), punto{0, 0.02})
	x.quiereEn("el segundo", x.nudo(2), punto{1, 0.02})
	x.quiereEn("el tercero", x.nudo(3), punto{0, 1})
	x.a.deshacerEditor() // las seguidas, juntas
	x.quiereEn("deshecho, el segundo", x.nudo(2), punto{1, 0})
	// Uno que no lo está va solo.
	x.conFlecha(x.tirador("editor.pointN", 4), fyne.KeyLeft)
	x.elegidos(4)
	x.quiereEn("el primero", x.nudo(1), punto{0, 0})
	x.quiereEn("el cuarto", x.nudo(4), punto{0.99, 1})
	x.conFlecha(x.tirador("editor.pointN", 3), fyne.KeySpace)
	x.elegidos(3, 4)
	x.conFlecha(x.tirador("editor.pointN", 4), fyne.KeyReturn)
	x.elegidos(3)
}

// Lo elegido en una malla no lo está en otra.
func TestLoElegidoEsDeSuMalla(t *testing.T) {
	x := conForma(t, mallaNueva(2, 2), mallaNueva(2, 2))
	tocarFoto(x.e.lienzo, punto{1, 0})
	x.elegidos(2)
	x.e.taller.elegir(0)
	x.elegidos()
}

// Anular un gesto devuelve la malla a como estaba.
func TestAnularLoQueSeLlevaDeUnaMalla(t *testing.T) {
	x := conForma(t, mallaNueva(2, 2))
	x.llevar(0, 0, 40, 30)
	x.quiereEn("a medias, el nudo", x.nudo(1), punto{0.1, 0.1})
	x.e.lienzo.CancelarArrastre()
	x.quiereEn("anulado, el nudo", x.nudo(1), punto{0, 0})
	if x.e.taller.gesto != nil {
		t.Error("el gesto sigue")
	}
	x.e.lienzo.DragEnd()
}

func TestPorDentroSeTiraDeLaFoto(t *testing.T) {
	x := conForma(t, mallaNueva(2, 2))
	antes := x.capa()
	// Un temblor no es arrastrar.
	x.trazar(200, 150, 201, 151)
	if !x.e.receta.Igual(api.Receta{Version: 1, Pasos: []api.PasoReceta{antes}}) {
		t.Errorf("un temblor deja %+v", x.capa())
	}
	x.trazar(200, 150, 240, 120)
	quiere, _ := deformar.Aplicar(antes, deformar.Orden{Que: "tirar", X: 0.5, Y: 0.5, DX: 0.1, DY: -0.1, Cerca: deformar.Punto{0.025, 0.033}})
	for n := range 4 {
		x.quiereEn("tirando, un nudo", x.nudo(n+1), punto(deformar.MallaDe(quiere).Nudos[n].Vista.En))
	}
	if x.nudo(1) == (punto{0, 0}) {
		t.Error("tirar por dentro no mueve nada")
	}
	x.a.deshacerEditor()

	// Con Mayús, un marco elige los de dentro, y se ve mientras.
	x.mayus = true
	x.llevar(-30, -30, 200, 100)
	x.e.lienzo.DragEnd()
	x.elegidos() // desde fuera de la malla no se empieza ninguno
	x.trazar(100, 200, 100, 290, 398, 302)
	x.elegidos()
	if len(x.e.lienzo.sobre.Punteadas) != 0 {
		t.Error("suelto, el marco sigue a la vista")
	}
	x.llevar(390, 200, 402, 310)
	if len(x.e.lienzo.sobre.Punteadas) != 1 {
		t.Errorf("se ven %d líneas del marco", len(x.e.lienzo.sobre.Punteadas))
	}
	x.e.lienzo.DragEnd()
	x.elegidos(4)
	x.mayus = false
	tocarFoto(x.e.lienzo, enPuntos(200, 150))
	x.elegidos()
	if len(x.capa().Puntos) != 4*21 {
		t.Errorf("elegir la deja en %v", x.capa().Puntos)
	}
}

func TestLosBotonesDeUnaMalla(t *testing.T) {
	x := conForma(t, mallaNueva(3, 3))
	quitar := func() *ui.Boton { return mandoDelEditor(t, x.a, "editor.meshDelete").(*ui.Boton) }
	enEsquina := func() bool { return mandoDelEditor(t, x.a, "editor.meshSharp").(*BotonEditor).Elegido }
	if enEsquina() {
		t.Error("sin ninguno elegido dice que hacen esquina")
	}
	columnas := func() (int, int) { m := deformar.MallaDe(x.capa()); return m.Columnas, m.Filas }
	// Los de las esquinas no se quitan.
	tocarFoto(x.e.lienzo, punto{1, 1})
	x.elegidos(9)
	if !quitar().Inerte {
		t.Error("deja quitar una esquina")
	}
	tocarFoto(x.e.lienzo, punto{0.5, 0.5})
	x.elegidos(5)
	if quitar().Inerte {
		t.Error("no deja quitar el de en medio")
	}
	// El suyo y las asas que salen de él, que lo son menos.
	if s := x.e.lienzo.sobre.Tiradores; len(s) != 9+4 || !s[9].Pequenyo || s[8].Pequenyo || len(x.e.lienzo.sobre.Punteadas) != 4 {
		t.Errorf("con uno elegido hay %d por donde coger y %d líneas", len(s), len(x.e.lienzo.sobre.Punteadas))
	}
	pulsarEditor(t, x.a, "editor.meshSharp")
	if m := deformar.MallaDe(x.capa()); !m.Nudos[4].Agudo || m.Nudos[0].Agudo || !x.e.lienzo.sobre.Tiradores[4].Cuadrado {
		t.Error("no hace esquina")
	}
	if !enEsquina() {
		t.Error("no dice que la hace")
	}
	pulsarEditor(t, x.a, "editor.meshSharp")
	if deformar.MallaDe(x.capa()).Nudos[4].Agudo {
		t.Error("pulsado otra vez sigue haciéndola")
	}

	// Un asa, por el lado contrario con la otra o, con Alt, ella sola.
	asa := func(n int) punto { return punto(deformar.MallaDe(x.capa()).Nudos[4].Punta(n)) }
	de, otra := asa(1), asa(0)
	x.arrastrar(de, punto{de[0], de[1] + 0.1})
	x.quiereEn("el asa", asa(1), punto{de[0], de[1] + 0.1})
	if asa(0) == otra {
		t.Error("la de enfrente no la sigue")
	}
	x.a.deshacerEditor()
	x.alt = true
	x.arrastrar(de, punto{de[0], de[1] + 0.1})
	x.alt = false
	x.quiereEn("con Alt, la de enfrente", asa(0), otra)
	x.a.deshacerEditor()

	// Con la rejilla suelta, la foto se queda como se ve.
	x.deDos("editor.dragMoves", 1)
	if !seLee(x.e.capa, x.a.v.Traduce("editor.dragGridHint")) {
		t.Error("no dice qué se mueve")
	}
	foto := deformar.MallaDe(x.capa()).Nudos[4].Foto.En
	x.mayus = true
	x.conFlecha(x.tirador("editor.pointN", 5), fyne.KeyLeft)
	x.mayus = false
	if m := deformar.MallaDe(x.capa()).Nudos[4]; m.Foto.En == foto {
		t.Errorf("moviendo la rejilla el nudo sale del mismo sitio de la foto: %v", m.Foto.En)
	}
	pulsarEditor(t, x.a, "editor.formSync")
	x.deDos("editor.dragMoves", 0)
	pulsarEditor(t, x.a, "editor.formReset")
	x.quiereEn("reiniciada, el quinto", x.nudo(5), punto{0.5, 0.5})

	quitar().AlPulsar()
	if c, f := columnas(); c != 2 || f != 2 {
		t.Errorf("quitado queda de %d × %d", c, f)
	}
	x.elegidos()
	pulsarEditor(t, x.a, "editor.meshColumn")
	pulsarEditor(t, x.a, "editor.meshRow")
	pulsarEditor(t, x.a, "editor.meshRow")
	if c, f := columnas(); c != 3 || f != 4 {
		t.Errorf("partida queda de %d × %d", c, f)
	}
	x.conFlecha(x.tirador("editor.pointN", 2), fyne.KeyDelete)
	if c, f := columnas(); c != 2 || f != 4 {
		t.Errorf("con Suprimir queda de %d × %d", c, f)
	}
	x.elegidos()
	validaLaReceta(t, x.e)
}

// Escondida no se dibuja, pero se sigue pudiendo mover: sus puntos salen al pasar por encima.
func TestUnaMallaEscondida(t *testing.T) {
	x := conForma(t, mallaNueva(2, 2))
	l := x.e.lienzo
	tocarFoto(l, punto{0, 0})
	if len(l.sobre.Lineas) == 0 {
		t.Fatal("a la vista no se dibuja")
	}
	pulsarEditor(t, x.a, "editor.meshShow")
	if len(l.sobre.Lineas) != 0 || len(l.sobre.Tiradores) != 4 {
		t.Errorf("escondida hay %d líneas y %d por donde coger", len(l.sobre.Lineas), len(l.sobre.Tiradores))
	}
	seVe := func(n int) bool {
		return test.WidgetRenderer(x.tirador("editor.pointN", n)).(*puntoRenderer).disco.FillColor != color.Color(color.NRGBA{})
	}
	x.w.Canvas().Unfocus()
	if seVe(2) || seVe(4) {
		t.Error("escondida se ven sus puntos")
	}
	l.MouseIn(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: l.desdeMarco(punto{1, 1})}})
	if seVe(2) || !seVe(4) {
		t.Error("con el puntero encima de uno no se ve ese")
	}
	l.MouseOut()
	if seVe(4) {
		t.Error("al irse el puntero se queda a la vista")
	}
	x.conFlecha(x.tirador("editor.pointN", 2), fyne.KeyLeft)
	if !seVe(2) {
		t.Error("el que tiene el foco no se ve")
	}
	x.quiereEn("con la flecha, el segundo", x.nudo(2), punto{0.99, 0})
	x.a.runaEditor('b') // con otra herramienta no hay ninguno, ni quien se quede con el foco
	if x.w.Canvas().Focused() != nil || len(l.sobre.Tiradores) != 0 {
		t.Error("con otra herramienta siguen los de la malla")
	}
}

func TestDosToquesPonenUnoMas(t *testing.T) {
	x := conForma(t, mallaNueva(2, 2))
	l := x.e.lienzo
	columnas := func() int { return deformar.MallaDe(x.capa()).Columnas }
	tocarFoto(l, punto{0.25, 0.25})
	if columnas() != 2 {
		t.Fatal("con uno solo ya se parte")
	}
	tocarFoto(l, punto{0.25, 0.25})
	if m := deformar.MallaDe(x.capa()); m.Columnas != 3 || m.Filas != 3 || !casi(m.Nudos[4].Vista.En[0], 0.25) || !casi(m.Nudos[4].Vista.En[1], 0.25) {
		t.Fatalf("con dos queda de %d × %d", m.Columnas, m.Filas)
	}
	if !l.toque.cuando.IsZero() {
		t.Error("el tercero contaría como el segundo de otros dos")
	}
	// Dos en sitios distintos no son dos seguidos.
	tocarFoto(l, punto{0.7, 0.7})
	tocarFoto(l, punto{0.8, 0.7})
	if columnas() != 3 {
		t.Error("dos toques en sitios distintos la parten")
	}
	l.toque.cuando = l.toque.cuando.Add(-2 * time.Second)
	tocarFoto(l, punto{0.8, 0.7})
	if columnas() != 3 {
		t.Error("dos toques muy separados la parten")
	}
	// Con el ratón, uno que se mueve un píxel llega como un arrastre, y también cuenta.
	x.trazar(320, 210, 321, 210)
	if columnas() != 4 {
		t.Errorf("el que se mueve un píxel no cuenta: %d columnas", columnas())
	}
	// Encima de un nudo no se parte, tampoco un poco a su lado: se elige.
	tocarFoto(l, enPuntos(4, 4))
	tocarFoto(l, enPuntos(4, 4))
	if columnas() != 4 {
		t.Error("dos toques en un nudo la parten")
	}
	// Ni encima de un asa del elegido, que está justo en la línea.
	asa := punto(deformar.MallaDe(x.capa()).Nudos[0].Punta(deformar.Derecha))
	tocarFoto(l, asa)
	tocarFoto(l, asa)
	if columnas() != 4 {
		t.Error("dos toques en un asa la parten")
	}
}

func TestLasEsquinasDeUnosPlanos(t *testing.T) {
	x := conForma(t, capaNueva(model.PasoPlanos))
	vista := func(n int) punto { return punto(deformar.PlanosDe(x.capa()).Vista[n-1]) }
	hay := func(clave string) bool { return mandoCon(x.e.capa, x.a.v.Traduce(clave)) != nil }
	if hay("editor.autoClip") {
		t.Error("de uno solo pregunta si se corta por donde acaba")
	}
	// Recta, con Mayús, y pegada al borde si está cerca.
	x.mayus = true
	x.trazar(400, 0, 300, 4)
	x.mayus = false
	x.quiereEn("la segunda", vista(2), punto{0.75, 0})
	x.a.deshacerEditor()
	pulsarEditor(t, x.a, "editor.frameSnap")
	x.a.runaEditor(';') // y el imán, que también se pega a él
	x.trazar(400, 0, 300, 4)
	x.quiereEn("sin pegarse, la segunda", vista(2), punto{0.75, 0.0133})
	x.conFlecha(x.tirador("editor.cornerN", 2), fyne.KeyDown)
	x.quiereEn("con la flecha, la segunda", vista(2), punto{0.75, 0.0233})
	x.mayus = true
	x.trazar(300, 7, 280, 15)
	x.mayus = false
	x.quiereEn("con Mayús, solo a lo ancho, la segunda", vista(2), punto{0.7, 0.0233})

	x.a.runaEditor('v')
	x.deDos("editor.planes", 1)
	if n := len(x.e.lienzo.sobre.Tiradores); n != 6 || x.capa().Params["caras"] != 2 {
		t.Fatalf("dos planos tienen %d esquinas", n)
	}
	if enElEditor(t, x.e, func(s *ui.Segmentado) bool { return s.Rotulo == x.a.v.Traduce("editor.planes") }).Elegida != 1 {
		t.Error("con dos planos dice que hay uno")
	}
	pulsarEditor(t, x.a, "editor.autoClip")
	if x.capa().Params["corta"] != 1 {
		t.Error("no corta por la primera")
	}
	x.deDos("editor.planes", 0)
	if n := len(x.e.lienzo.sobre.Tiradores); n != 4 || hay("editor.autoClip") {
		t.Errorf("uno tiene %d esquinas", n)
	}
	pulsarEditor(t, x.a, "editor.formReset")
	antes := x.capa()
	for _, c := range []struct {
		clave string
		hace  deformar.Orden
	}{
		{"editor.rotateLeft", deformar.Orden{Que: "girar", Cuartos: -1}},
		{"editor.rotate", deformar.Orden{Que: "girar", Cuartos: 1}},
		{"editor.flipH", deformar.Orden{Que: "espejar", Eje: "h"}},
		{"editor.flipV", deformar.Orden{Que: "espejar", Eje: "v"}},
	} {
		pulsarEditor(t, x.a, c.clave)
		if quiere, err := deformar.Aplicar(antes, c.hace); err != nil || !maps.Equal(x.capa().Params, quiere.Params) || maps.Equal(quiere.Params, antes.Params) {
			t.Errorf("%s deja %v", c.clave, x.capa().Params)
		}
		x.a.deshacerEditor()
	}
	// La cuadrícula, y sin ella solo el borde.
	conElla := len(x.e.lienzo.sobre.Lineas)
	pulsarEditor(t, x.a, "editor.gridShow")
	if n := len(x.e.lienzo.sobre.Lineas); n >= conElla || n == 0 {
		t.Errorf("de %d líneas quedan %d", conElla, len(x.e.lienzo.sobre.Lineas))
	}
	// Dentro se lleva entera; lo que se quita a la foto por un lado sale por el otro.
	x.trazar(200, 150, 240, 150)
	x.quiereEn("llevada, la primera", vista(1), punto{0.1, 0})
	validaLaReceta(t, x.e)
}

func TestUnAnclaMas(t *testing.T) {
	x := conForma(t, capaNueva(model.PasoAnclas))
	n := len(x.capa().Puntos)
	tocarFoto(x.e.lienzo, punto{0.25, 0.25})
	tocarFoto(x.e.lienzo, punto{0.25, 0.25})
	if p := x.capa().Puntos; len(p) != n+4 || !casi(p[n+2], 0.25) || !casi(p[n+3], 0.25) {
		t.Fatalf("con dos toques queda %v", p)
	}
	// Dónde está en la foto y dónde se ve, cada una con su asa.
	if s := x.e.lienzo.sobre; len(s.Asas) != len(x.capa().Puntos)/2 || len(s.Lineas) == 0 {
		t.Errorf("hay %d asas y %d líneas", len(s.Asas), len(s.Lineas))
	}
	// Encima de una de las suyas no se pone otra.
	tocarFoto(x.e.lienzo, punto{0.25, 0.25})
	tocarFoto(x.e.lienzo, punto{0.25, 0.25})
	if len(x.capa().Puntos) != n+4 {
		t.Error("dos toques en un ancla ponen otra")
	}
	x.trazar(100, 75, 160, 90)
	if p := x.capa().Puntos; !casi(p[n+2], 0.4) || !casi(p[n+3], 0.3) || !casi(p[n], 0.25) {
		t.Errorf("llevada queda %v", p[n:])
	}
	pulsarNombrado(t, x.e, x.a.v.Traduce("editor.removeNamed", i18n.Vars{"name": x.a.v.Traduce("editor.pinN", i18n.Vars{"n": 1})}))
	if len(x.capa().Puntos) != n {
		t.Errorf("quitada una quedan %d", len(x.capa().Puntos)/4)
	}
	// Caben treinta y dos, con todas sus asas.
	for len(x.capa().Puntos) < 32*4 {
		pulsarEditor(t, x.a, "editor.pinAdd")
	}
	if n := len(x.e.lienzo.sobre.Asas); n != 64 || n > asasMaximas {
		t.Errorf("de treinta y dos hay %d asas", n)
	}
	validaLaReceta(t, x.e)
}

func TestADondeMiraUnaVista(t *testing.T) {
	x := conForma(t, capaNueva(model.PasoProyeccion))
	esquinas := x.e.lienzo.sobre.Tiradores
	if len(esquinas) != 4 || mandoCon(x.e.capa, x.a.v.Traduce("editor.frameSnap")) == nil {
		t.Fatalf("un plano tiene %d esquinas", len(esquinas))
	}
	hayDe := func(clave string) (hay bool) {
		recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			d, es := o.(*ui.Deslizador)
			hay = hay || es && d.Rotulo == x.a.v.Traduce(clave)
		})
		return hay
	}
	if hayDe("editor.fieldOfView") {
		t.Error("un plano tiene cuánto abarca")
	}
	x.trazar(0, 0, 40, 30)
	x.quiereEn("la primera", punto(deformar.Borde(x.capa())[0][0]), punto{0.1, 0.1})

	x.elegirEntre("editor.view360")
	if p := x.capa(); p.Params["modo"] != model.ProyeccionEsfera || len(p.Puntos) != 0 || !hayDe("editor.fieldOfView") {
		t.Fatalf("de 360° queda %+v", p)
	}
	if n := len(x.e.lienzo.sobre.Tiradores); n != 1 || mandoCon(x.e.capa, x.a.v.Traduce("editor.frameSnap")) != nil {
		t.Errorf("de 360° hay %d por donde coger", n)
	}
	x.trazar(200, 150, 300, 75)
	if p := x.capa().Params; p["giro"] != 90 || p["cabeceo"] != 45 {
		t.Errorf("llevado el centro mira a %v", p)
	}
	x.elegirEntre("editor.flatPlane")
	validaLaReceta(t, x.e)
}
