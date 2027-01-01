// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// Lo mismo que `editor-nudos.test.tsx` y en su orden, pero con las cuentas de verdad: aquí el núcleo está dentro.
// VISTAS EN ROJO (2026-12-30) quitando lo que vigilan.

// curvaCon es una capa con esos nudos, en píxeles de la foto de 400 × 300: siete números cada uno.
func curvaCon(cerrada bool, nudos ...float64) api.PasoReceta {
	x, y, hastaX, hastaY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for i := 0; i < len(nudos); i += 7 {
		x, y, hastaX, hastaY = min(x, nudos[i+1]), min(y, nudos[i+2]), max(hastaX, nudos[i+1]), max(hastaY, nudos[i+2])
	}
	w, h := max(1, hastaX-x), max(1, hastaY-y)
	suyos := slices.Clone(nudos)
	for i := range suyos {
		switch i % 7 {
		case 1:
			suyos[i] = (suyos[i] - x) / w
		case 2:
			suyos[i] = (suyos[i] - y) / h
		case 3, 5:
			suyos[i] /= w
		case 4, 6:
			suyos[i] /= h
		}
	}
	return api.PasoReceta{
		Tipo: model.PasoTrazado, Curvas: []model.Curva{{Cerrada: cerrada, Nudos: suyos}},
		Params: map[string]float64{
			"opacidad": 1, "lineatinta": 1, "grosor": 0.01,
			"x": (x + w/2) / 400, "y": (y + h/2) / 300, "ancho": w / 400, "estirar": h / w,
		},
	}
}

func enPicos(cerrada bool, xy ...float64) api.PasoReceta {
	var nudos []float64
	for i := 0; i < len(xy); i += 2 {
		nudos = append(nudos, 0, xy[i], xy[i+1], 0, 0, 0, 0)
	}
	return curvaCon(cerrada, nudos...)
}

func unCuadrado(cerrada bool) api.PasoReceta {
	return enPicos(cerrada, 100, 100, 200, 100, 200, 200, 100, 200)
}

// conCurvas abre el editor con esas capas, elige la de arriba y pone la herramienta.
func conCurvas(t *testing.T, tecla rune, pasos ...api.PasoReceta) *conPinceles {
	t.Helper()
	x := &conPinceles{conForma(t, pasos...), ""}
	x.a.runaEditor(tecla)
	return x
}

// nudosEn son los de una capa, en píxeles de la foto; las curvas, separadas, y las cerradas, entre paréntesis.
func nudosEn(p *api.PasoReceta) string {
	v := trazado.VistaDe([]model.Paso{*p}, 400, 300)
	curvas := make([]string, 0, len(v))
	for _, c := range v {
		suyos := make([]string, 0, len(c.Nudos))
		for _, n := range c.Nudos {
			suyos = append(suyos, fmt.Sprintf("%.0f,%.0f", n.P[0], n.P[1]))
		}
		s := strings.Join(suyos, " ")
		if c.Cerrada {
			s = "(" + s + ")"
		}
		curvas = append(curvas, s)
	}
	return strings.Join(curvas, " | ")
}

// asasEn son las dos de un nudo, desde él.
func asasEn(p *api.PasoReceta, n int) string {
	v := trazado.VistaDe([]model.Paso{*p}, 400, 300)
	y := nudoDe(v, n)
	dicha := func(a trazado.Punto) string { // el cero, sin signo
		return fmt.Sprintf("%.0f,%.0f", math.Round(a[0]-y.P[0])+0, math.Round(a[1]-y.P[1])+0)
	}
	return dicha(y.Antes) + " " + dicha(y.Despues)
}

// quiereCurvas mira por dónde va cada capa de curvas, de abajo arriba.
func (x *conPinceles) quiereCurvas(que string, quiere ...string) {
	x.t.Helper()
	hay := make([]string, 0, len(quiere))
	for i := range x.e.receta.Pasos {
		hay = append(hay, nudosEn(&x.e.receta.Pasos[i]))
	}
	if !slices.Equal(hay, quiere) {
		x.t.Errorf("%s: %q, y no %q", que, hay, quiere)
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		x.t.Errorf("%s: %v", que, err)
	}
}

func (x *conPinceles) quiereElegidos(que string, cuantos, de int) {
	x.t.Helper()
	if s := x.diciendo("editor.nodesChosen", i18n.Vars{"selected": cuantos, "count": de}); !seLee(x.e.capa, s) {
		x.t.Errorf("%s no dice %q", que, s)
	}
}

func (x *conPinceles) toques(xy ...float64) {
	for i := 0; i < len(xy); i += 2 {
		tocarFoto(x.e.lienzo, enPuntos(xy[i], xy[i+1]))
	}
}

func (x *conPinceles) conAlt(hace func()) {
	x.alt = true
	hace()
	x.alt = false
}

func (x *conPinceles) deshacer() { x.a.deshacerEditor() }

// ---- La pluma ----

func TestCadaToquePoneUnNudoYSeDeshace(t *testing.T) {
	x := aMirar(t, 'p')
	x.toques(40, 40)
	if len(x.e.receta.Pasos) != 0 {
		t.Fatal("con uno solo ya hay curva")
	}
	x.toques(140, 60, 200, 200)
	x.quiereCurvas("con tres", "40,40 140,60 200,200")
	x.deshacer()
	x.quiereCurvas("al deshacer uno", "40,40 140,60")
	x.tecla(fyne.KeyReturn)
	x.toques(300, 40, 350, 90)
	x.quiereCurvas("acabada, el siguiente es de otra", "40,40 140,60", "300,40 350,90")
	x.quiereFigura("la primera", 0, map[string]float64{"tinta": 0, "lineatinta": 1})
	x.e.pestana = pestanaDeCapas
	x.a.pintarEditor()
	if !x.hayMando("editor.curve") {
		t.Error("en la lista no se llama curva")
	}
	x.tecla(fyne.KeyEscape)
	if x.e.capaElegida < 0 && x.e.taller.puesta != herramientaPluma {
		t.Error("Escape con una a medias hace algo más que acabarla")
	}
}

func TestArrastrandoSalenSusAsas(t *testing.T) {
	x := aMirar(t, 'p')
	x.trazar(40, 100, 60, 100, 70, 100)
	x.trazar(140, 100, 140, 120, 140, 130)
	p := &x.e.receta.Pasos[0]
	if a, b := asasEn(p, 0), asasEn(p, 1); a != "-30,0 30,0" || b != "0,-30 0,30" {
		t.Errorf("las asas son %s y %s", a, b)
	}
	// Con Alt, la de llegada se queda.
	x.llevar(240, 100, 250, 100, 260, 100)
	x.conAlt(func() { x.llevar(260, 100, 260, 140) })
	x.e.lienzo.DragEnd()
	p = &x.e.receta.Pasos[0]
	if a := asasEn(p, 2); a != "-20,0 20,40" {
		t.Errorf("con Alt son %s", a)
	}
	// Con Mayús va por los octavos, y la barra lleva el nudo.
	x.conMayus(func() { x.trazar(300, 100, 310, 101, 340, 103) })
	if a := asasEn(&x.e.receta.Pasos[0], 3); a != "-40,0 40,0" {
		t.Errorf("con Mayús son %s", a)
	}
	x.deshacer()
	x.llevar(300, 200, 300, 220)
	x.seguir(fyne.KeySpace, 300, 220, 310, 240)
	x.e.lienzo.DragEnd()
	x.quiereCurvas("con la barra", "40,100 140,100 240,100 310,220")
	// Un toque en el último le quita el asa por la que salía.
	x.toques(310, 220)
	if a := asasEn(&x.e.receta.Pasos[0], 3); a != "0,-20 0,0" {
		t.Errorf("al tocar el último son %s", a)
	}
	// Quitados todos menos el primero, se sigue por él y con su asa.
	for range 3 {
		x.tecla(fyne.KeyBackspace)
	}
	x.toques(140, 200)
	if a := asasEn(&x.e.receta.Pasos[0], 0); a != "-30,0 30,0" {
		t.Errorf("al volver a empezar por el primero son %s", a)
	}
}

func TestSeCierraEnElPrimeroYSeSiguePorCualquierCabo(t *testing.T) {
	x := aMirar(t, 'p')
	x.toques(40, 40, 140, 40, 140, 140, 41, 42)
	x.quiereCurvas("en el primero", "(40,40 140,40 140,140)")
	x.toques(300, 40, 300, 140)
	x.tecla(fyne.KeyReturn)
	x.toques(300, 40, 380, 40)
	x.tecla(fyne.KeyReturn)
	x.quiereCurvas("por el principio", "(40,40 140,40 140,140)", "380,40 300,40 300,140")
	x.quiereElegida("al seguirla", 1)
}

func TestAlLlegarAlCaboDeOtraSeQuedaEnUna(t *testing.T) {
	dos := enPicos(false, 40, 40, 100, 40)
	hecho, err := trazado.Ordenar([]model.Paso{dos}, 400, 300, trazado.Orden{
		Que: "otra", Curva: &model.Curva{Nudos: []float64{0, 40, 140, 0, 0, 0, 0, 0, 100, 140, 0, 0, 0, 0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	x := conCurvas(t, 'p', hecho.Pasos[0])
	x.toques(100, 40, 40, 140)
	x.quiereCurvas("al llegar", "40,40 100,40 40,140 100,140")
	x.toques(200, 200, 300, 200, 300, 250)
	x.tecla(fyne.KeyBackspace)
	x.quiereCurvas("sin el último", "40,40 100,40 40,140 100,140", "200,200 300,200")
	x.tecla(fyne.KeyBackspace)
	if len(x.e.receta.Pasos) != 1 {
		t.Fatalf("de dos queda uno, que no es una curva: %d capas", len(x.e.receta.Pasos))
	}
	x.toques(220, 250)
	x.quiereCurvas("desde el que quedaba", "40,40 100,40 40,140 100,140", "200,200 220,250")
	x.tecla(fyne.KeyBackspace)
	x.tecla(fyne.KeyBackspace)
	if x.e.taller.pluma.dibujo != nil {
		t.Error("sin ninguno sigue a medias")
	}
}

func TestSusOtrosModos(t *testing.T) {
	x := aMirar(t, 'p')
	modo := func(i int) { x.deDos("editor.mode", i) }
	modo(1) // automática
	x.toques(40, 40, 140, 60, 200, 40)
	if v := trazado.VistaDe(x.e.receta.Pasos, 400, 300); v[0].Nudos[1].Clase != model.NudoListo || asasEn(&x.e.receta.Pasos[0], 1) == "0,0 0,0" {
		t.Errorf("la automática deja %+v", v[0].Nudos)
	}
	modo(2) // de rectas
	x.toques(40, 140)
	x.conMayus(func() { x.toques(140, 150) })
	if s := nudosEn(&x.e.receta.Pasos[1]); s != "40,140 140,140" {
		t.Errorf("con Mayús va por los octavos: %s", s)
	}
	// Arrastrando se lleva el nudo, y no sus asas.
	x.trazar(200, 200, 210, 210, 240, 260)
	if s := nudosEn(&x.e.receta.Pasos[1]); s != "40,140 140,140 240,260" {
		t.Errorf("arrastrando deja %s", s)
	}
	modo(3) // línea: de un tirón, y ahí se acaba
	x.trazar(40, 200, 100, 220, 240, 290)
	x.toques(300, 200)
	if len(x.e.receta.Pasos) != 3 || nudosEn(&x.e.receta.Pasos[2]) != "40,200 240,290" {
		t.Errorf("la línea deja %d capas: %s", len(x.e.receta.Pasos), nudosEn(&x.e.receta.Pasos[2]))
	}
}

func TestEnLaMismaCapaConRellenoYEscapeLoDejaSinPoner(t *testing.T) {
	x := aMirar(t, 'p')
	x.pulsar("editor.withFill")
	x.pulsar("editor.withLine")
	if q := &x.e.taller.pluma; !q.relleno || q.linea {
		t.Fatalf("con relleno %v y con línea %v", q.relleno, q.linea)
	}
	x.pulsar("editor.withFill")
	if q := &x.e.taller.pluma; q.relleno || !q.linea {
		t.Fatal("sin ninguna de las dos no se vería nada")
	}
	x.e.taller.conCurvaNueva(func(p *api.PasoReceta) { p.Params["lineatinta"] = 0 })
	if q := &x.e.taller.pluma; q.relleno || !q.linea {
		t.Fatal("la línea se puede quitar desde sus mandos sin que haya relleno")
	}
	x.pulsar("editor.withFill")
	x.pulsar("editor.withLine")
	x.toques(40, 40, 140, 60)
	x.llevar(200, 200, 220, 200, 240, 200)
	x.tecla(fyne.KeyEscape)
	x.e.lienzo.DragEnd()
	x.quiereCurvas("con Escape a mitad", "40,40 140,60")
	x.toques(200, 200)
	x.quiereCurvas("después de Escape se sigue", "40,40 140,60 200,200")
	x.deshacer()
	x.tecla(fyne.KeyReturn)
	x.pulsar("editor.penSameLayer")
	x.toques(300, 200, 340, 200)
	x.quiereCurvas("en la misma", "40,40 140,60 | 300,200 340,200")
	x.quiereFigura("lleva", 0, map[string]float64{"tinta": 1, "lineatinta": 0})
}

func TestLasQueYaEstanSiguenElegidas(t *testing.T) {
	x := aMirar(t, 'p')
	x.toques(40, 40, 140, 60)
	x.tecla(fyne.KeyReturn)
	x.pulsar("editor.penKeepSelected")
	x.toques(300, 40, 350, 90, 380, 200)
	if !slices.Equal(x.e.elegidas(), []int{1, 0}) {
		t.Errorf("quedan elegidas %v", x.e.elegidas())
	}
	x.quiereCurvas("la otra no se toca", "40,40 140,60", "300,40 350,90 380,200")
}

func TestLaGomaVaPorDondeIriaElSiguiente(t *testing.T) {
	x := aMirar(t, 'p')
	goma := func() [][]punto {
		if n := x.e.lienzo.sobre.Nudos; n != nil {
			return n.goma
		}
		return nil
	}
	x.pasar(100, 100)
	if goma() != nil {
		t.Error("sin empezar ya hay goma")
	}
	x.trazar(40, 40, 60, 40, 80, 40)
	x.pasar(140, 140)
	g := goma()
	if len(g) != 1 {
		t.Fatal("con el primero puesto no se ve por dónde iría")
	}
	cabo := g[0][len(g[0])-1]
	if math.Abs(g[0][0][0]-0.1) > 1e-6 || math.Abs(cabo[0]*400-140) > 0.5 || g[0][1][1]-g[0][0][1] > 0.002 {
		t.Errorf("va de %v a %v, y sale hacia %v", g[0][0], cabo, g[0][1])
	}
	x.toques(140, 140)
	x.pasar(200, 40)
	if len(goma()) != 1 {
		t.Error("con dos no se ve")
	}
	x.e.lienzo.MouseOut()
	if goma() != nil {
		t.Error("al irse el puntero se queda")
	}
	x.pulsar("editor.penPreview")
	x.pasar(200, 60)
	if goma() != nil {
		t.Error("quitada, se sigue viendo")
	}
}

func TestConControlSeTocanLosNudosSinDejarDeDibujar(t *testing.T) {
	x := aMirar(t, 'p')
	x.toques(40, 40, 140, 60, 200, 200)
	x.conControl(func() { x.trazar(140, 60, 150, 80, 160, 100) })
	x.quiereCurvas("con Ctrl", "40,40 160,100 200,200")
	x.toques(300, 200)
	x.quiereCurvas("y se sigue", "40,40 160,100 200,200 300,200")
}

func TestLosCorchetesEngordanLaLinea(t *testing.T) {
	x := aMirar(t, 'p')
	x.toques(40, 40, 140, 60)
	antes := x.e.receta.Pasos[0].Params["grosor"]
	x.runas("]]")
	if va := x.e.receta.Pasos[0].Params["grosor"]; va <= antes {
		t.Errorf("de %v a %v", antes, va)
	}
	x.tecla(fyne.KeyReturn)
	x.e.elegir()
	x.runas("[[[[")
	x.toques(300, 40, 350, 90)
	if va := x.e.receta.Pasos[1].Params["grosor"]; va >= antes {
		t.Errorf("la siguiente va con %v, y la de antes iba con %v", va, antes)
	}
}

func TestLaCurvaSeHaceMascaraOSeleccion(t *testing.T) {
	x := conCurvas(t, 'p', unFondo(), enPicos(true, 40, 40, 140, 40, 140, 140))
	if x.inerte("editor.shapeToMask") {
		t.Fatal("con una capa debajo no deja")
	}
	x.pulsar("editor.shapeToMask")
	p := x.solo(model.PasoRelleno)
	if p.Mascara == nil || p.Mascara.Tipo != model.MascaraSilueta || nudosEn(&p.Mascara.Pasos[0]) != "(40,40 140,40 140,140)" {
		t.Fatalf("la máscara es %+v", p.Mascara)
	}
	x.quiereElegida("al tapar", 0)
	x.deshacer()
	x.e.taller.elegir(1)
	x.pulsar("editor.shapeToSelection")
	x.solo(model.PasoRelleno)
	if k := x.e.seleccionada(); !reflect.DeepEqual(k, p.Mascara) {
		t.Errorf("queda seleccionado %+v", k)
	}
	x.deshacer()
	if len(x.e.receta.Pasos) != 2 || x.e.seleccionada() != nil {
		t.Error("no se deshace de una vez")
	}
	// Sin nada debajo no hay a quién ponérsela.
	y := conCurvas(t, 'p', enPicos(true, 40, 40, 140, 40, 140, 140))
	if !y.inerte("editor.shapeToMask") {
		t.Error("sin nada debajo deja")
	}
}

// ---- Los nodos ----

func TestLosNudosSeEligen(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(true))
	x.quiereElegidos("al empezar", 0, 4)
	x.toques(100, 100)
	x.quiereElegidos("tocando uno", 1, 4)
	x.conMayus(func() { x.toques(200, 100) })
	x.quiereElegidos("con Mayús", 2, 4)
	x.trazar(150, 150, 200, 200, 260, 260)
	x.quiereElegidos("rodeándolo", 1, 4)
	x.conMayus(func() { x.trazar(50, 50, 100, 200, 150, 260) })
	x.quiereElegidos("rodeando con Mayús", 3, 4)
	x.toques(20, 20)
	x.quiereElegidos("tocando fuera", 0, 4)
	x.tecla(fyne.KeyPageDown)
	x.tecla(fyne.KeyPageDown)
	x.pulsar("editor.nodeSmooth")
	x.quiereElegidos("de uno en uno", 1, 4)
	if a := asasEn(&x.e.receta.Pasos[0], 1); a == "0,0 0,0" {
		t.Error("el segundo no se ha hecho suave")
	}
	x.conMayus(func() { x.toques(150, 200) }) // un tramo son sus dos nudos
	x.quiereElegidos("un tramo con Mayús", 3, 4)
	x.tecla(fyne.KeyEscape)
	x.quiereElegidos("con Escape", 0, 4)
	x.pulsar("editor.nodesAll")
	x.quiereElegidos("todos", 4, 4)
	x.toques(100, 100)
	x.quiereElegidos("tocando uno de los elegidos", 1, 4)
	x.conMayus(func() { x.toques(100, 100) })
	x.quiereElegidos("y quitándolo con Mayús", 0, 4)
	x.tecla(fyne.KeyEscape)
	if x.e.taller.puesta != herramientaMover {
		t.Error("sin nada elegido, Escape no la deja")
	}
}

func TestConAltSeRodeanAManoOAGolpes(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(true))
	x.conAlt(func() { x.llevar(80, 80, 240, 80, 80, 200) })
	x.e.lienzo.DragEnd()
	x.quiereElegidos("a mano", 2, 4)
	x.conAlt(func() { x.toques(80, 80, 240, 80, 240, 240, 180, 240) })
	x.quiereElegidos("sin soltar Alt", 2, 4)
	x.tecla(fyne.KeyEscape) // deja el lazo, y no lo elegido
	x.quiereElegidos("dejando el lazo", 2, 4)
	x.conAlt(func() { x.toques(80, 180, 240, 180, 240, 240, 80, 240) })
	x.e.lienzo.mando.KeyUp(&fyne.KeyEvent{Name: desktop.KeyAltLeft})
	x.tecla(fyne.KeyDelete)
	x.quiereCurvas("los de abajo se quitan", "(100,100 200,100)")
	x.deshacer()
	x.conAlt(func() { x.toques(80, 80, 240, 80, 240, 130, 80, 130, 81, 81) })
	x.quiereElegidos("cerrándolo en el primero", 2, 4)
	x.conAlt(func() { x.toques(80, 80, 240, 80, 240, 130) })
	x.e.lienzo.MouseOut() // salirse no lo cierra
	x.conAlt(func() { x.toques(80, 130) })
	c := &lienzoConTeclas{Canvas: x.w.Canvas()}
	x.e.taller.escucharTeclas(c)
	c.sube(&fyne.KeyEvent{Name: desktop.KeyAltRight})
	x.quiereElegidos("soltando Alt sin el foco", 2, 4)
}

func TestSeArrastranTodosLosElegidos(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(true))
	x.trazar(50, 50, 100, 200, 150, 260)
	x.llevar(100, 100, 101, 100)
	if x.e.sucia() && nudosEn(&x.e.receta.Pasos[0]) != "(100,100 200,100 200,200 100,200)" {
		t.Error("un temblor ya lo mueve")
	}
	x.llevar(101, 100, 90, 105, 60, 115)
	x.e.lienzo.DragEnd()
	x.quiereElegidos("al arrastrar", 2, 4)
	x.quiereCurvas("los dos a la vez", "(60,115 200,100 200,200 60,215)")
	x.deshacer()
	x.quiereCurvas("de una vez", "(100,100 200,100 200,200 100,200)")
	// Con Ctrl, sus asas se quedan donde estaban.
	y := conCurvas(t, 'A', curvaCon(false, 1, 100, 100, -40, 0, 40, 0, 0, 300, 100, 0, 0, 0, 0))
	y.conControl(func() { y.trazar(100, 100, 100, 120, 100, 160) })
	if a := asasEn(&y.e.receta.Pasos[0], 0); a != "-40,-60 40,-60" {
		t.Errorf("con Ctrl van con él: %s", a)
	}
}

func TestEscapeAMitadLosDejaDondeEstaban(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(true))
	x.llevar(100, 100, 60, 60, 40, 40)
	x.tecla(fyne.KeyEscape)
	x.e.lienzo.DragEnd()
	x.quiereCurvas("con Escape", "(100,100 200,100 200,200 100,200)")
	x.quiereElegidos("con Escape", 0, 4)
	x.toques(100, 100)
	x.conMayus(func() { x.tecla(fyne.KeyRight) })
	x.tecla(fyne.KeyDown)
	x.quiereCurvas("con las flechas", "(110,101 200,100 200,200 100,200)")
	x.deshacer()
	x.quiereCurvas("las seguidas son un cambio", "(100,100 200,100 200,200 100,200)")
}

func TestUnTramoSeTocaSeTiraOSeEndereza(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(true))
	x.toques(150, 100)
	x.quiereCurvas("un toque pone un nudo", "(100,100 150,100 200,100 200,200 100,200)")
	x.deshacer()
	x.trazar(150, 100, 150, 80, 150, 60)
	if a, b := asasEn(&x.e.receta.Pasos[0], 0), asasEn(&x.e.receta.Pasos[0], 1); a == "0,0 0,0" || b == "0,0 0,0" {
		t.Errorf("tirando de él no se dobla: %s y %s", a, b)
	}
	x.conAlt(func() { x.toques(150, 60) })
	if a, b := asasEn(&x.e.receta.Pasos[0], 0), asasEn(&x.e.receta.Pasos[0], 1); a != "0,0 0,0" || b != "0,0 0,0" {
		t.Errorf("con Alt no se endereza: %s y %s", a, b)
	}
	x.conAlt(func() { x.conMayus(func() { x.toques(200, 150) }) })
	x.quiereCurvas("con las dos se quita", "200,200 100,200 100,100 200,100")
}

func TestLasAsasDelElegidoSeLlevan(t *testing.T) {
	x := conCurvas(t, 'A', curvaCon(true, 1, 100, 100, -30, 0, 30, 0, 0, 220, 100, 0, 0, 0, 0, 0, 150, 200, 0, 0, 0, 0))
	x.toques(100, 100)
	x.trazar(130, 100, 130, 90, 130, 70)
	if a := asasEn(&x.e.receta.Pasos[0], 0); a != "-21,21 30,-30" {
		t.Errorf("la otra no la acompaña: %s", a)
	}
	x.conAlt(func() { x.trazar(130, 70, 135, 100, 140, 130) })
	if a := asasEn(&x.e.receta.Pasos[0], 0); a != "-21,21 40,30" {
		t.Errorf("con Alt no va sola: %s", a)
	}
}

func TestQuedarseEncimaDeOtroCopiaSusAsas(t *testing.T) {
	antes := reposoSobreUnNudo
	t.Cleanup(func() { reposoSobreUnNudo = antes })
	curva := curvaCon(true, 1, 100, 100, -40, 0, 40, 0, 0, 200, 200, 0, 0, 0, 0, 0, 300, 60, 0, 0, 0, 0)
	reposoSobreUnNudo = time.Hour
	x := conCurvas(t, 'A', curva)
	x.trazar(300, 60, 200, 80, 102, 100)
	if a := asasEn(&x.e.receta.Pasos[0], 2); a != "0,0 0,0" {
		t.Errorf("sin quedarse ya las copia: %s", a)
	}
	reposoSobreUnNudo = 0
	x = conCurvas(t, 'A', curva)
	x.trazar(300, 60, 200, 80, 102, 100)
	if a := asasEn(&x.e.receta.Pasos[0], 2); a == "0,0 0,0" {
		t.Error("quedándose no las copia")
	}
}

func TestSusBotonesVanConLosElegidosOLaCurvaEntera(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(false))
	x.pulsar("editor.curveReverse")
	x.quiereCurvas("sin elegir ninguno, la curva", "100,200 200,200 200,100 100,100")
	if !x.inerte("editor.nodeBreak") {
		t.Error("sin elegir ninguno no hay por dónde romperla")
	}
	x.deshacer()
	x.toques(200, 100)
	x.pulsar("editor.nodeBreak")
	x.quiereCurvas("rota por el elegido", "100,100 200,100 | 200,100 200,200 100,200")
	x.deshacer()
	x.pulsar("editor.nodesAll")
	x.pulsar("editor.align")
	x.pulsar("editor.anchorE")
	x.quiereCurvas("a la derecha de lo elegido", "200,100 200,100 200,200 200,200")
	x.deDos("editor.alignTo", 1)
	x.pulsar("editor.anchorN")
	x.quiereCurvas("arriba de la foto", "200,0 200,0 200,0 200,0")
	x.deshacer()
	x.deshacer()
	x.toques(20, 20)
	x.toques(100, 100)
	x.conMayus(func() { x.toques(200, 100) })
	if !x.inerte("editor.distribute") {
		t.Error("con dos no hay nada que repartir")
	}
	x.conMayus(func() { x.toques(200, 200) })
	x.pulsar("editor.distribute")
	x.quiereCurvas("repartidos a lo ancho", "100,100 150,100 200,200 100,200")
	x.deshacer()
	x.toques(200, 100)
	x.conMayus(func() { x.tecla(fyne.KeyDelete) })
	x.quiereCurvas("sin el elegido", "100,100 200,200 100,200")
	if asasEn(&x.e.receta.Pasos[0], 0) == "0,0 0,0" {
		t.Error("con Mayús, la curva no sigue por donde iba")
	}
	x.deshacer()
	x.pulsar("editor.curveClose")
	x.quiereCurvas("cerrada", "(100,100 200,100 200,200 100,200)")
	if !x.inerte("editor.curveClose") {
		t.Error("ya cerrada, la deja cerrar")
	}
}

func TestSePeganANudosYTrazosDeOtras(t *testing.T) {
	otra := enPicos(false, 250, 50, 350, 50, 350, 250)
	x := conCurvas(t, 'A', otra, unCuadrado(true))
	x.trazar(200, 100, 220, 80, 248, 53)
	x.quiereCurvas("a un nudo de otra", "250,50 350,50 350,250", "(100,100 250,50 200,200 100,200)")
	x.deshacer()
	x.pulsar("editor.snapping")
	x.pulsar("editor.snapCurves")
	x.llevar(200, 200, 260, 200, 346, 180)
	if n := x.e.lienzo.sobre.Nudos; n == nil || len(n.guias) == 0 {
		t.Error("mientras se pega no se ve a qué")
	}
	x.e.lienzo.DragEnd()
	x.quiereCurvas("a su trazo", "250,50 350,50 350,250", "(100,100 200,100 350,180 100,200)")
	if n := x.e.lienzo.sobre.Nudos; len(n.guias) != 0 {
		t.Error("al soltar se sigue viendo a qué")
	}
	x.deshacer()
	x.e.taller.ayuda.Iman.Si = false
	x.trazar(200, 200, 260, 200, 346, 180)
	x.quiereCurvas("con el imán quitado", "250,50 350,50 350,250", "(100,100 200,100 346,180 100,200)")
	// Lo que no se ve no atrae.
	oculta := api.PasoReceta{Tipo: model.PasoGrupo, Oculto: true, Params: map[string]float64{"opacidad": 1}, Pasos: []api.PasoReceta{otra}}
	x = conCurvas(t, 'A', oculta, unCuadrado(true))
	x.e.taller.elegir(2) // el grupo, lo que lleva dentro y ella
	x.trazar(200, 100, 220, 80, 248, 53)
	if hay := nudosEn(x.e.elegida()); hay != "(100,100 248,53 200,200 100,200)" {
		t.Errorf("se pega a lo que está escondido: %s", hay)
	}
}

func TestDosToquesVanDeMoverASusNudosYVuelta(t *testing.T) {
	x := conCurvas(t, 'v', unCuadrado(true))
	x.e.taller.dosToques(enPuntos(150, 150), -1)
	if x.e.taller.puesta != herramientaNodos {
		t.Fatal("en una forma no pasa a sus nudos")
	}
	x.e.taller.dosToques(enPuntos(100, 100), -1)
	if x.e.taller.puesta != herramientaNodos {
		t.Error("en un nudo la deja")
	}
	x.e.taller.dosToques(enPuntos(20, 20), -1)
	if x.e.taller.puesta != herramientaMover {
		t.Error("fuera de todo no vuelve a mover")
	}
	x.a.runaEditor('p')
	x.a.runaEditor('A')
	if x.e.taller.puesta != herramientaNodos {
		t.Error("Mayús+A no los pone")
	}
	x.quiereElegida("cambiando de herramienta", 0)
	x.a.runaEditor('a')
	if x.e.taller.puesta == herramientaNodos {
		t.Error("la a sola es de otra")
	}
	// Con una tecla son dos toques de los de elegir, o dos esquinas de un lazo.
	x.a.runaEditor('A')
	for _, con := range []func(func()){x.conAlt, x.conMayus} {
		con(func() { x.e.taller.dosToques(enPuntos(20, 20), -1) })
		if x.e.taller.puesta != herramientaNodos {
			t.Fatal("dos esquinas del lazo dejan la herramienta")
		}
	}
}

func TestLaBarraEnsenyaLaQueSePone(t *testing.T) {
	x := aMirar(t, 'v')
	x.w.Resize(fyne.NewSize(1000, 420))
	x.a.pintarEditor()
	seVe := func(clave string) bool {
		b := mandoCon(x.e.capa, x.a.v.Traduce(clave)).(*ui.BotonIcono)
		d := fyne.CurrentApp().Driver()
		y, barra := d.AbsolutePositionForObject(b).Y, x.e.taller.barra
		arriba := d.AbsolutePositionForObject(barra).Y
		return y >= arriba && y+b.Size().Height <= arriba+barra.Size().Height
	}
	if seVe("editor.nodes") {
		t.Fatal("con ese alto caben todas: no se prueba nada")
	}
	x.runas("A")
	if !seVe("editor.nodes") {
		t.Error("al ponerla con su tecla no se ve")
	}
	antes := x.e.taller.barra.Offset.Y
	x.a.pintarEditor()
	if va := x.e.taller.barra.Offset.Y; va != antes || va == 0 {
		t.Errorf("al repintar va de %v a %v", antes, va)
	}
	x.runas("v")
	if !seVe("editor.toolMove") {
		t.Error("de vuelta a la primera no se ve")
	}
}

func TestLoQueSaleConDemasiadosNudosNoSeQueda(t *testing.T) {
	if conRaza {
		t.Skip("con -race los 4.000 nudos vectoriales corren sin instrumentar")
	}
	nudos := make([]float64, 0, 2*model.MaxNudosDeCurva)
	for i := range model.MaxNudosDeCurva {
		nudos = append(nudos, float64(i%400), float64(i%297))
	}
	x := conCurvas(t, 'A', enPicos(false, nudos...))
	antes := x.e.receta
	x.pulsar("editor.nodesAll")
	x.pulsar("editor.nodeSplit")
	if x.e.aviso != x.a.v.Traduce("editor.geoTooMuch") || !x.e.receta.Igual(antes) {
		t.Errorf("dice %q, y quedan %d", x.e.aviso, model.Receta(x.e.receta).NudosDeCurva())
	}
	x.tecla(fyne.KeyDelete)
	if len(x.e.receta.Pasos) != 0 {
		t.Error("sin ninguno no queda capa")
	}
}

func TestConLaCajaSeLlevanTodos(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(true))
	x.pulsar("editor.nodesAll")
	x.pulsar("editor.nodesBox")
	if n := len(x.e.lienzo.sobre.Asas); n < 9 {
		t.Fatalf("la caja lleva %d asas", n)
	}
	x.trazar(200, 200, 220, 220, 300, 250)
	x.quiereCurvas("estirada", "(100,100 300,100 300,250 100,250)")
	x.deshacer()
	asas, l := x.e.lienzo.sobre.Asas, x.e.lienzo
	g := l.enMarco(l.dondeAsa(asas[len(asas)-1])) // la de girar, arriba en el medio
	x.trazar(g[0]*400, g[1]*300, 250, 100, 300, 150)
	x.quiereCurvas("girada un cuarto", "(200,100 200,200 100,200 100,100)")
	x.deshacer()
	x.quiereCurvas("en dos veces", "(100,100 200,100 200,200 100,200)")
	x.pulsar("editor.nodesBox")
	if n := len(x.e.lienzo.sobre.Asas); n != 0 {
		t.Errorf("sin ella quedan %d asas", n)
	}
}

func TestSeVeLoQueSeTocaria(t *testing.T) {
	x := conCurvas(t, 'A', unCuadrado(true))
	n := func() *nudosPuestos { return x.e.lienzo.sobre.Nudos }
	if len(n().puntos) != 4 || len(x.e.lienzo.sobre.Contornos) != 1 {
		t.Fatalf("se ven %d nudos y %d contornos", len(n().puntos), len(x.e.lienzo.sobre.Contornos))
	}
	x.pasar(150, 100)
	if len(n().tramo) != 1 {
		t.Error("el tramo de debajo no se ve")
	}
	x.pasar(100, 100)
	if len(n().tramo) != 0 || len(n().puntos) != 5 {
		t.Error("el nudo de debajo no se ve")
	}
	x.pasar(20, 20)
	x.toques(100, 100)
	if !slices.ContainsFunc(n().puntos, func(p puntoPuesto) bool { return p.relleno && p.cuadrado }) {
		t.Error("el elegido no va relleno")
	}
	x.pulsar("editor.curveDirection")
	if len(n().sentido) != 1 {
		t.Error("hacia dónde va no se ve")
	}
	// Los puntos se pintan encima de la foto, y solo donde están.
	m := x.e.lienzo.sobre.dibujar(200, 150, 1, recuadroDeFoto{ancho: 200, alto: 150})
	if c := m.RGBAAt(100, 50); c.A == 0 {
		t.Error("el nudo de arriba a la derecha no se pinta")
	}
	if c := m.RGBAAt(75, 75); c.A != 0 {
		t.Error("dentro de la curva se pinta algo")
	}
}

func TestDeUnaFiguraSeTocanSusNudosAlHacerlaDeCurvas(t *testing.T) {
	x := conCurvas(t, 'A', figuraDe("rectangulo", nil))
	if len(x.e.lienzo.sobre.Asas) == 0 {
		t.Error("de una figura no se ven sus asas")
	}
	x.pulsar("editor.toCurves")
	if p := x.e.receta.Pasos[0]; p.Figura != "" || nudosEn(&p) != "(100,75 300,75 300,225 100,225)" && nudosEn(&p) != "(100,50 300,50 300,250 100,250)" {
		t.Errorf("queda %q con %s", p.Figura, nudosEn(&p))
	}
	x.quiereElegidos("ya de curvas", 0, 4)
	x.e.taller.elegir(-1)
	if !x.seDice("editor.nodesNone") {
		t.Error("sin nada elegido no dice qué hacer")
	}
}

func TestLosDeUnaCurvaBloqueadaNoSeTocan(t *testing.T) {
	c := unCuadrado(true)
	c.Bloqueo = true
	x := conCurvas(t, 'A', c)
	x.e.taller.elegir(0)
	x.trazar(100, 100, 80, 80, 40, 40)
	x.quiereCurvas("bloqueada", "(100,100 200,100 200,200 100,200)")
	if v, _ := x.e.taller.nudosALaVista(); v.Cuantos() != 0 {
		t.Error("se ven sus nudos, como si se pudieran tocar")
	}
}

// ---- Las formas entre sí ----

func unaDe(cual string, x float64, mas map[string]float64) api.PasoReceta {
	p := figuraDe(cual, map[string]float64{"x": x, "ancho": 0.2, "estirar": 1})
	for k, v := range mas {
		p.Params[k] = v
	}
	return p
}

// geometria abre el editor con esas y elige las formas.
func conGeometria(t *testing.T, elegidas []int, pasos ...api.PasoReceta) *conPinceles {
	t.Helper()
	x := &conPinceles{conForma(t, pasos...), ""}
	x.e.elegir(elegidas...)
	x.a.pintarEditor()
	return x
}

func (x *conPinceles) figuras() (hay []string) {
	for _, c := range capasDe(x.e.receta) {
		hay = append(hay, strings.Repeat("-", c.Nivel)+c.Paso.Tipo+":"+c.Paso.Figura)
	}
	return hay
}

func TestLasFormasElegidasSeJuntan(t *testing.T) {
	x := conGeometria(t, []int{2, 0}, unaDe("rectangulo", 0.3, nil), unFondo(), unaDe("elipse", 0.4, nil))
	x.pulsar("editor.geoSubtract")
	if hay := x.figuras(); !slices.Equal(hay, []string{"relleno:", "trazado:"}) {
		t.Fatalf("queda %v", hay)
	}
	x.quiereElegida("al juntarlas", 1)
	if s := nudosEn(&x.e.receta.Pasos[1]); !strings.HasPrefix(s, "(") || !strings.Contains(s, "80,110") {
		t.Errorf("a la de abajo no se le quita la de arriba: %s", s)
	}
	x.deshacer()
	if n := len(x.e.receta.Pasos); n != 3 {
		t.Errorf("al deshacer hay %d", n)
	}
	// La que está bloqueada se queda como está.
	fija := unaDe("elipse", 0.35, nil)
	fija.Bloqueo = true
	y := conGeometria(t, []int{0, 1, 2}, unaDe("rectangulo", 0.3, nil), fija, unaDe("elipse", 0.4, nil))
	y.pulsar("editor.geoAdd")
	if hay := y.figuras(); !slices.Equal(hay, []string{"trazado:elipse", "trazado:"}) {
		t.Errorf("con una bloqueada queda %v", hay)
	}
	// La clave dice a cuál se le quita.
	x.e.elegir(2, 0)
	x.a.pintarEditor()
	x.elegir("editor.geoSubtractFrom", "Elipse")
	x.pulsar("editor.geoSubtract")
	if s := nudosEn(&x.e.receta.Pasos[1]); strings.Contains(s, "80,110") {
		t.Errorf("se le quita a la otra: %s", s)
	}
}

func TestDejandolasDentroSeComponen(t *testing.T) {
	x := conGeometria(t, []int{1, 0}, unaDe("rectangulo", 0.3, nil), unaDe("elipse", 0.4, nil))
	x.pulsar("editor.geoCompound")
	x.pulsar("editor.geoIntersect")
	if hay := x.figuras(); !slices.Equal(hay, []string{"trazado:compuesta", "-trazado:rectangulo", "-trazado:elipse"}) {
		t.Fatalf("queda %v", hay)
	}
	x.quiereFigura("ceñida a lo que se cruzan", 0, map[string]float64{"x": 0.35, "ancho": 0.1})
	if !x.hayMando("editor.compound") || !seLee(x.e.capa, x.a.v.Traduce("editor.geometry")) {
		t.Error("la compuesta no se llama así, o no tiene geometría")
	}
	// De las de dentro cuentan su figura y qué hacen, y nada más.
	x.e.taller.elegir(2)
	if x.hayMando("editor.blend") || seLee(x.e.capa, x.a.v.Traduce("editor.opacity")) {
		t.Error("una de dentro ofrece lo que no cuenta")
	}
	x.elegir("editor.compoundMode", "editor.geoSubtract")
	if op := x.e.receta.Pasos[0].Pasos[1].Params["op"]; op != model.JuntaResta {
		t.Errorf("hace %v", op)
	}
	x.quiereFigura("ceñida a lo que queda", 0, map[string]float64{"ancho": 0.2, "x": 0.3})
	// Moverla ciñe la compuesta en el mismo cambio, y mover la compuesta se la lleva.
	x.trazar(160, 150, 200, 150, 320, 150)
	x.quiereFigura("sin tocarse, el rectángulo entero", 0, map[string]float64{"x": 0.3, "ancho": 0.2})
	x.e.taller.elegir(0)
	x.trazar(120, 150, 130, 160, 160, 210)
	if q := x.e.receta.Pasos[0].Pasos[0].Params; math.Abs(q["x"]-0.4) > 0.004 || math.Abs(q["y"]-0.7) > 0.004 {
		t.Errorf("lo de dentro se queda en %v, %v", q["x"], q["y"])
	}
	x.deshacer()
	x.deshacer()
	x.quiereFigura("de dos en dos", 0, map[string]float64{"x": 0.3, "y": 0.5})
	x.e.taller.elegir(0)
	x.menu(x.diciendo("editor.layerOptions", i18n.Vars{"name": "Forma compuesta"}), "editor.ungroup")
	if hay := x.figuras(); !slices.Equal(hay, []string{"trazado:rectangulo", "trazado:elipse"}) {
		t.Errorf("suelta, queda %v", hay)
	}
}

func TestSiNoQuedaNadaSeDice(t *testing.T) {
	x := conGeometria(t, []int{1, 0}, unaDe("rectangulo", 0.2, nil), unaDe("elipse", 0.8, nil))
	x.pulsar("editor.geoIntersect")
	if !strings.Contains(x.e.aviso, x.a.v.Traduce("editor.geoNothing")) || len(x.e.receta.Pasos) != 2 {
		t.Errorf("dice %q y quedan %d", x.e.aviso, len(x.e.receta.Pasos))
	}
	// Con Alt se componen sin tener que decirlo.
	x.conAlt(func() { x.pulsar("editor.geoAdd") })
	if hay := x.figuras(); len(hay) != 3 || hay[0] != "trazado:compuesta" {
		t.Errorf("con Alt queda %v", hay)
	}
}

func TestDividirSepararYFundir(t *testing.T) {
	x := conGeometria(t, []int{1, 0}, unaDe("rectangulo", 0.3, nil), unaDe("elipse", 0.4, nil))
	x.pulsar("editor.geoDivide")
	if n := len(x.e.receta.Pasos); n != 3 || len(x.e.elegidas()) != 3 {
		t.Fatalf("en trozos son %d, con %d elegidos", n, len(x.e.elegidas()))
	}
	x.pulsar("editor.curvesMerge")
	if n := len(x.e.receta.Pasos); n != 1 || len(x.e.receta.Pasos[0].Curvas) != 3 {
		t.Fatalf("fundidas son %d", n)
	}
	x.pulsar("editor.geometry") // con una sola está plegada
	if !x.inerte("editor.toCurves") {
		t.Error("ya es de curvas, y deja hacerla")
	}
	x.pulsar("editor.curvesSeparate")
	if n := len(x.e.receta.Pasos); n != 3 {
		t.Errorf("separadas son %d", n)
	}
}

// ---- Que se pueda usar ----

func TestLaSiluetaDeUnaFormaSePuedeGuardar(t *testing.T) {
	x := conForma(t, unaDe("elipse", 0.3, nil))
	k := siluetaDe(*x.e.elegida(), 1)
	p := unFondo()
	p.Mascara = &k
	if err := (model.Receta{Version: 1, Pasos: []model.Paso{p}}).Valida(); err != nil {
		t.Errorf("la silueta no vale: %v", err)
	}
}

func TestElCatalogoTieneLoDeLosNudos(t *testing.T) {
	c := catalogo().Nudos
	if len(c.Modos) != 4 || len(c.Clases) != 3 || len(c.Acciones) == 0 || len(c.Sitios) != 2 || len(c.Juntas) != 4 {
		t.Fatalf("trae %+v", c)
	}
	x := &tocandoNudos{}
	for _, i := range c.Imanes {
		if x.imanLlamado(i.ID) == nil {
			t.Errorf("el imán %q no es ninguno", i.ID)
		}
	}
	for _, a := range c.Acciones {
		o := a.Orden
		o.Cuales = []int{1, 2}
		if _, err := trazado.Ordenar([]model.Paso{unCuadrado(false)}, 400, 300, o); err != nil {
			t.Errorf("%s: %v", a.Rotulo, err)
		}
	}
	for _, j := range c.Juntas {
		if _, err := trazado.Juntar([]model.Paso{unaDe("rectangulo", 0.3, nil), unaDe("elipse", 0.4, nil)}, 400, 300, trazado.Junta{Que: j.Que}); err != nil {
			t.Errorf("%s: %v", j.Rotulo, err)
		}
	}
}
