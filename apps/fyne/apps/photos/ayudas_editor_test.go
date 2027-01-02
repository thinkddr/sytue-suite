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

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Lo mismo que `editor-ayudas.test.tsx`, y en el mismo orden. Las cuentas tienen sus casos en
// `apps/nucleo/photos/ayudas`; aquí, que cada gesto las use y deje lo que tiene que dejar. VISTAS EN ROJO
// (2026-12-29) quitando, de uno en uno, lo que hace cada gesto.

// conLasAyudas es el editor con la foto de 400 × 300, con esas ayudas y esas capas. El lienzo la enseña a
// su tamaño: lo que se arrastra en él son píxeles suyos.
func conLasAyudas(t *testing.T, y model.Ayudas, pasos ...api.PasoReceta) *conPinceles {
	t.Helper()
	x := &conPinceles{aPintar(t, 'v'), ""}
	r := api.Receta{Version: 1, Pasos: pasos}
	if y.Hay() {
		r.Ayudas = &y
	}
	if len(pasos) > 0 || y.Hay() {
		x.a.cambiarReceta(r)
	}
	return x
}

// guias son las que se pueden coger, con lo que dicen.
func (x *conPinceles) guias() (dichas []string) {
	for _, p := range x.e.lienzo.guias.puntos {
		if p.Visible() {
			dichas = append(dichas, p.AccessibilityLabel())
		}
	}
	return dichas
}

func (x *conPinceles) quiereGuias(que string, quiere ...string) {
	x.t.Helper()
	if hay := x.guias(); !slices.Equal(hay, quiere) {
		x.t.Fatalf("%s hay %q, y no %q", que, hay, quiere)
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		x.t.Fatal(err)
	}
}

// deLaRegla arrastra desde una de ellas, o desde la esquina, hasta ese sitio de la foto.
func (x *conPinceles) deLaRegla(cual int, a, b float64) {
	x.t.Helper()
	r := enElEditor(x.t, x.e, func(r *reglaDelLienzo) bool { return r.eje == cual })
	en := x.e.lienzo.desdeMarco(enPuntos(a, b)).Add(r.desde())
	r.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: en}})
	r.DragEnd()
}

func (x *conPinceles) delMenu(clave string) {
	x.t.Helper()
	x.pulsar("editor.aids")
	pulsarEnElMenu(x.t, x.a, x.w, clave)
}

// deEse es el mando que lleva ese nombre, tal cual.
func (x *conPinceles) escribirEn(rotulo, texto string) {
	x.t.Helper()
	enEse(x, rotulo, func(c *ui.Entrada) bool { return c.Rotulo == rotulo }).PonerTexto(texto)
}

// params son los de sus ayudas.
func (x *conPinceles) quiereParams(que string, quiere map[string]float64) {
	x.t.Helper()
	hay := x.e.taller.lasAyudas().Params
	if len(hay) != len(quiere) {
		x.t.Fatalf("%s quedan %v, y no %v", que, hay, quiere)
	}
	for k, v := range quiere {
		if n, esta := hay[k]; !esta || math.Abs(n-v) > 1e-6 {
			x.t.Fatalf("%s quedan %v, y no %v", que, hay, quiere)
		}
	}
}

// senyales son las que se enseñan de esa clase.
func (x *conPinceles) senyales(clases ...string) (n int) {
	for _, s := range x.e.taller.ayuda.pegado.senyales {
		if slices.Contains(clases, s.Clase) {
			n++
		}
	}
	return n
}

// conPrefs es lo que esta persona ya tenía puesto.
func (x *conPinceles) conPrefs(como func(p *vistaDeAyudas)) { x.e.taller.conPrefs(como) }

// dibujada pone una forma desde ahí hasta ahí, y dice dónde queda su esquina, en píxeles de la foto.
func (x *conPinceles) dibujada(a, b, hastaA, hastaB float64) punto {
	x.t.Helper()
	x.a.runaEditor('u')
	antes := len(x.e.receta.Pasos)
	x.trazar(a, b, (a+hastaA)/2, (b+hastaB)/2, hastaA, hastaB)
	if len(x.e.receta.Pasos) != antes+1 {
		x.t.Fatal("no se dibuja ninguna")
	}
	m := x.e.mide()
	c := cajaDeForma(x.e.receta.Pasos[antes].Params, m)
	return punto{math.Round((c[0]+c[2])*float64(m.X)*100) / 100, math.Round((c[1]+c[3])*float64(m.Y)*100) / 100}
}

// cajaDeForma es la de una sin girar en un marco que mide eso: su esquina, su ancho y su alto, en partes de uno.
func cajaDeForma(p map[string]float64, m image.Point) [4]float64 {
	w, h := float64(m.X), float64(m.Y)
	ancho := p["ancho"] * max(w, h)
	c := [4]float64{0, 0, ancho / w, ancho * p["estirar"] / h}
	c[0], c[1] = p["x"]-c[2]/2, p["y"]-c[3]/2
	return c
}

func enGuias(verticales, horizontales []float64) model.Ayudas {
	return model.Ayudas{Verticales: verticales, Horizontales: horizontales}
}

// formaEn es una de las de antes, que no se convierten.
func formaEn(x, y, ancho, alto float64) api.PasoReceta {
	return api.PasoReceta{Tipo: model.PasoForma, Params: map[string]float64{
		"figura": 0, "x": x, "y": y, "ancho": ancho, "alto": alto, "grosor": 0.005, "r": 1, "g": 1, "b": 1, "opacidad": 1,
	}}
}

func TestDeUnaReglaSaleUnaGuia(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{})
	x.quiereGuias("sin ninguna")
	x.delMenu("editor.rulers")
	if !leerAyudas(x.a.leerPersonal(claveAyudas)).Ver[verReglas] {
		t.Error("que se ven las reglas no se guarda")
	}
	x.deLaRegla(laDeArriba, 200, 90)
	x.deLaRegla(laDelLado, 100, 100)
	x.quiereGuias("al sacar dos", "Guía vertical: 100 px", "Guía horizontal: 90 px")
	x.deLaRegla(laDelLado, -30, 100) // fuera de la foto no se pone
	x.quiereGuias("sacándola fuera", "Guía vertical: 100 px", "Guía horizontal: 90 px")
	x.a.deshacerEditor()
	x.quiereGuias("al deshacer la última", "Guía horizontal: 90 px")
	x.a.rehacerEditor()
	x.trazar(100, 50, 130, 50, 160, 50)
	x.quiereGuias("al llevarla", "Guía vertical: 160 px", "Guía horizontal: 90 px")
	conCtrl = func() bool { return true }
	x.trazar(160, 50, 200, 50, 260, 50)
	conCtrl = func() bool { return false }
	x.quiereGuias("con Ctrl se deja otra", "Guía vertical: 160 px", "Guía vertical: 260 px", "Guía horizontal: 90 px")
	x.llevar(260, 50, 200, 148, 163, 148)
	if n := len(x.e.taller.ayuda.pegado.senyales); n != 0 {
		t.Errorf("que el puntero esté a media altura se señala en una vertical: %d", n)
	}
	x.e.lienzo.DragEnd()
	x.quiereGuias("al lado de otra", "Guía vertical: 160 px", "Guía vertical: 163 px", "Guía horizontal: 90 px")
	x.trazar(163, 50, 400, 50, 420, 50)
	x.quiereGuias("al sacarla de la foto", "Guía vertical: 160 px", "Guía horizontal: 90 px")
	x.alt = true
	tocarFoto(x.e.lienzo, enPuntos(160, 50))
	x.alt = false
	x.quiereGuias("al pulsarla con Alt", "Guía horizontal: 90 px")
	x.a.deshacerEditor() // cada gesto se deshace de una vez
	x.quiereGuias("al deshacer", "Guía vertical: 160 px", "Guía horizontal: 90 px")
	// Con Mayús cae en una marca de la regla.
	x.llevar(160, 50, 150, 50)
	x.mayus = true
	x.trazar(150, 50, 133, 50)
	x.mayus = false
	x.quiereGuias("con Mayús", "Guía vertical: 130 px", "Guía horizontal: 90 px")
	vertical := func() *puntoConFoco { return x.e.lienzo.guias.puntos[0] }
	vertical().KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	x.conFlecha(vertical(), fyne.KeyRight)
	vertical().KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	x.conFlecha(vertical(), fyne.KeyLeft)
	x.conFlecha(vertical(), fyne.KeyUp) // por ahí no se mueve
	x.quiereGuias("con las flechas", "Guía vertical: 139 px", "Guía horizontal: 90 px")
	if a := x.e.receta.Ayudas; !slices.Equal(a.Verticales, []float64{0.3475}) || !slices.Equal(a.Horizontales, []float64{0.3}) {
		t.Errorf("se guardan %+v", a)
	}
	x.conFlecha(vertical(), fyne.KeyDelete)
	x.quiereGuias("al suprimirla", "Guía horizontal: 90 px")
	horizontal := vertical
	x.trazar(50, 90, 50, 40, 50, 25)
	horizontal().KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	for range 4 {
		x.conFlecha(horizontal(), fyne.KeyUp)
	}
	horizontal().KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	x.quiereGuias("con las flechas no se sale", "Guía horizontal: 0 px")
	for range 9 {
		x.conFlecha(horizontal(), fyne.KeyDown)
	}
	x.trazar(50, 9, 50, 50, 50, 90)
	// Lo que se deja a medias no cambia nada.
	x.llevar(50, 90, 50, 120)
	x.e.lienzo.CancelarArrastre()
	x.quiereGuias("con Escape", "Guía horizontal: 90 px")
	// Un toque tampoco, y dos abren sus mandos.
	tocarFoto(x.e.lienzo, enPuntos(50, 90))
	x.quiereGuias("al tocarla", "Guía horizontal: 90 px")
	tocarFoto(x.e.lienzo, enPuntos(50, 90))
	if x.e.taller.ayuda.panel != panelDeAyudas {
		t.Error("dos toques no abren sus mandos")
	}
}

func TestNoCabenMasDeCienGuias(t *testing.T) {
	x := conLasAyudas(t, enGuias(append(slices.Repeat([]float64{0.5}, model.MaxGuias-1), 1.2), nil))
	x.delMenu("editor.rulers")
	if n := len(x.guias()); n != model.MaxGuias-1 {
		t.Errorf("se ven %d, y la que queda fuera de la foto no se tenía que ver", n)
	}
	x.deLaRegla(laDelLado, 100, 100)
	if n := len(x.e.receta.Ayudas.Verticales); n != model.MaxGuias {
		t.Errorf("quedan %d", n)
	}
	x.deLaRegla(laDeArriba, 200, 90)
	if g := x.guias(); g[len(g)-1] != "Guía horizontal: 90 px" {
		t.Errorf("la primera del otro lado no se pone: %q", g[len(g)-1])
	}
}

func TestElCeroDeLasReglasSeLleva(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.5}, nil))
	// La cuadrícula automática sale del cero: con ella a la vista, a la suya no se pega.
	x.conPrefs(func(p *vistaDeAyudas) { p.Ver[verCuadricula] = true })
	x.delMenu("editor.rulers")
	x.deLaRegla(laEsquina, 104, 63)
	x.quiereGuias("con el cero en 104", "Guía vertical: 96 px")
	x.quiereParams("al llevarlo", map[string]float64{"origenx": 0.26, "origeny": 0.21})
	x.llevar(200, 50, 170, 50)
	x.mayus = true
	x.trazar(170, 50, 137, 50)
	x.mayus = false
	x.quiereGuias("con Mayús, en una marca contada desde el cero", "Guía vertical: 30 px")
	esquina := enElEditor(t, x.e, func(r *reglaDelLienzo) bool { return r.eje == laEsquina })
	esquina.DoubleTapped(&fyne.PointEvent{})
	x.quiereGuias("con dos toques", "Guía vertical: 134 px")
	x.quiereParams("con dos toques", nil)
}

// TestLasReglasCuentanDesdeSuCero: cada número está donde está ese píxel de la foto, y de una a otra
// marca hay lo mismo.
func TestLasReglasCuentanDesdeSuCero(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{Params: map[string]float64{"origenx": 0.25}}, formaEn(0.5, 0.5, 0.25, 0.2))
	x.delMenu("editor.rulers")
	x.e.taller.elegir(0)
	r := x.e.taller.reglas[laDeArriba]
	l, escala := x.e.lienzo, x.e.taller.escala()
	en := func(px float64) float32 { return l.desdeMarco(enPuntos(px, 0)).Add(r.desde()).X }
	vistas := 0
	for _, m := range r.esta.marcas {
		px, dicho := 0.0, true
		switch m.numero {
		case "0":
			px = 100
		case "100":
			px = 200
		case "-100", "−100":
			px = 0
		default:
			dicho = false
		}
		if dicho {
			vistas++
			if math.Abs(float64(m.en-en(px))) > 0.01 {
				t.Errorf("el %s está en %v, y no en %v", m.numero, m.en, en(px))
			}
			if m.raya != anchoDeRegla {
				t.Errorf("la raya del %s mide %v", m.numero, m.raya)
			}
		}
	}
	if vistas != 3 {
		t.Errorf("se ven %d de los tres números: %+v", vistas, r.esta.marcas)
	}
	if s := r.esta.suya; !r.esta.hay || math.Abs(float64(s[0]-en(200))) > 0.01 || math.Abs(float64(s[1]-s[0])-100*escala) > 0.01 {
		t.Errorf("la capa elegida ocupa %v", r.esta)
	}
	// Lo que ocupa la sigue mientras se arrastra.
	x.a.runaEditor(';')
	x.llevar(250, 180, 270, 180, 290, 180)
	if s := r.esta.suya; math.Abs(float64(s[0]-en(240))) > 0.01 {
		t.Errorf("al arrastrarla ocupa desde %v, y no desde %v", s[0], en(240))
	}
	l.DragEnd()
	// El puntero se señala, y al salir de la foto, no.
	l.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: l.desdeMarco(enPuntos(300, 100))}})
	if math.Abs(float64(r.puntero-en(300))) > 0.01 || r.r.marca.Hidden {
		t.Errorf("el puntero se señala en %v", r.puntero)
	}
	l.MouseOut()
	if !r.r.marca.Hidden {
		t.Error("al salir se sigue señalando")
	}
}

func TestLasGuiasDesdeSuPanel(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.25, 0.5}, []float64{0.5}))
	x.delMenu("editor.aidsOptions")
	x.escribirEn("Guía vertical 2", "300")
	x.pulsar(x.a.v.Traduce("editor.guideAdd") + ": " + x.a.v.Traduce("editor.guideVertical"))
	todas := []string{"Guía vertical: 100 px", "Guía vertical: 300 px", "Guía vertical: 200 px", "Guía horizontal: 150 px"}
	x.quiereGuias("al escribir una y poner otra", todas...)
	x.opcion("editor.guidesLock")
	x.quiereGuias("bloqueadas")
	x.opcion("editor.guidesLock")
	x.conCtrl(fyne.KeySemicolon, 0)
	x.quiereGuias("escondidas")
	if x.e.taller.ayuda.Ver[verGuias] {
		t.Error("con Ctrl+; se siguen viendo")
	}
	x.conCtrl(fyne.KeySemicolon, 0)
	x.pulsar("editor.guidesClear")
	x.quiereGuias("al quitarlas todas")
	x.a.deshacerEditor()
	x.quiereGuias("al deshacer", todas...)
	// Con otra herramienta no se cogen, que taparían lo que se pinta debajo; y su panel se cierra.
	x.a.runaEditor('b')
	x.quiereGuias("pintando")
	if x.e.taller.ayuda.panel != "" {
		t.Error("el panel sigue abierto")
	}
}

func TestColumnasMargenesYCuadriculaEnSuUnidad(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{})
	x.delMenu("editor.aidsOptions")
	x.escribir("editor.marginLeft", "40")
	x.elegir("editor.unit", "%")
	if s := x.campo("editor.marginLeft").Texto(); x.e.taller.ayuda.Unidad != "%" || s != "10" {
		t.Errorf("en tantos por ciento dice %q", s)
	}
	x.escribir("editor.marginTop", "20")
	x.deslizar("editor.gridColumns", 3)
	x.opcion("editor.columnsFill")
	x.opcion("editor.gridIsometric")
	x.deslizar("editor.angle", 20)
	x.quiereParams("al ponerlo todo", map[string]float64{
		"izquierda": 0.1, "arriba": 0.15, // en partes del lado largo, aunque se escriba en las del suyo
		"columnas": 3, "relleno": 1, "rejilla": 4, "cada1": 0.05, "angulo1": 20, "angulo2": 150, "angulo3": -90,
	})
	if x.e.lienzo.sobre.Ayudas.fijas.cuadricula {
		t.Error("la cuadrícula se ve sin pedirla")
	}
	x.conCtrl(fyne.KeyApostrophe, 0)
	if y := x.e.lienzo.sobre.Ayudas.fijas; !y.cuadricula || len(y.mide.familias(1)) != 3 {
		t.Errorf("la cuadrícula queda %+v", y)
	}
	x.elegir("editor.mode", "editor.gridAuto")
	if _, hay := x.e.taller.lasAyudas().Params["rejilla"]; hay {
		t.Error("la automática se lleva apuntada")
	}
}

func TestUnaFormaSeDibujaPegadaALasGuias(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.25, 0.75}, []float64{0.2, 0.8}))
	x.a.runaEditor('u')
	x.llevar(97, 64, 200, 200, 304, 236)
	if n := x.senyales("x", "y"); n != 2 {
		t.Errorf("pegada a dos guías enseña %d señales", n)
	}
	x.e.lienzo.DragEnd()
	if n := len(x.e.taller.ayuda.pegado.senyales); n != 0 {
		t.Errorf("al soltar quedan %d señales", n)
	}
	quiere := func(que string, n int, lados ...float64) {
		t.Helper()
		if len(x.e.receta.Pasos) <= n {
			t.Fatalf("%s no hay capa", que)
		}
		c := cajaDeForma(x.e.receta.Pasos[n].Params, x.e.mide())
		for i, lado := range lados {
			if math.Abs(c[i]-lado) > 1e-4 {
				t.Errorf("%s queda en %v, y no en %v", que, c, lados)
				return
			}
		}
	}
	quiere("pegada", 0, 0.25, 0.2, 0.5, 0.6)
	x.e.elegir() // con ella elegida, ahí está su asa
	x.alt = true
	x.trazar(97, 63, 200, 200, 304, 237)
	x.alt = false
	quiere("con Alt", 1, 0.2425, 0.21, 0.5175)
	x.a.deshacerEditor()
	// A sí misma no se pega, que va creciendo.
	x.trazar(130, 100, 230, 180, 233, 183)
	quiere("al crecer", 1, 0.325, 0.3333, 0.2575, 0.2767)
	x.e.elegir()
	x.a.runaEditor(';')
	if x.e.taller.ayuda.Iman.Si {
		t.Error("; no suelta el imán")
	}
	x.trazar(97, 63, 200, 200, 304, 237)
	quiere("sin imán", 2, 0.2425, 0.21)
}

func TestAlPulsarAltSeDejaDeEnsenyarAQueSePegaba(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.25, 0.75}, nil))
	x.a.runaEditor('u')
	x.llevar(97, 63, 200, 200, 304, 236)
	if x.senyales("x") != 1 {
		t.Error("no se enseña a qué se pega")
	}
	x.alt = true
	x.e.lienzo.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: x.e.lienzo.desdeMarco(enPuntos(304, 237))}})
	if n := len(x.e.taller.ayuda.pegado.senyales); n != 0 {
		t.Errorf("con Alt quedan %d señales", n)
	}
	x.e.lienzo.DragEnd()
}

func TestLoQueNoSeVeNoAtrae(t *testing.T) {
	// Cada una pone algo a 225 píxeles de arriba, y la forma acaba a 222.
	for que, y := range map[string]model.Ayudas{
		verGuias:      enGuias(nil, []float64{0.75}),
		verColumnas:   {Params: map[string]float64{"filas": 4}},
		verMargenes:   {Params: map[string]float64{"abajo": 0.1875}},
		verCuadricula: {Params: map[string]float64{"rejilla": model.RejillaCuadrada, "cada1": 0.1875, "partes1": 1}},
	} {
		x := conLasAyudas(t, y)
		for _, ver := range []bool{true, false} {
			x.conPrefs(func(p *vistaDeAyudas) { p.Ver[que] = ver })
			quiero := punto{250, 222}
			if ver {
				quiero[1] = 225
			}
			if hay := x.dibujada(200, 150, 250, 222); hay != quiero {
				t.Errorf("%s, a la vista %v: acaba en %v, y no en %v", que, ver, hay, quiero)
			}
			x.a.deshacerEditor()
		}
	}
}

func TestElImanSeNotaALosMismosPuntosDeLaPantalla(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.75}, nil))
	ponerFoto(x.a, lisa(4000, 3000, color.NRGBA{A: 255}))
	escala := x.e.taller.escala()
	if escala > 0.5 {
		t.Fatalf("la foto se ve a %v", escala)
	}
	// A diez puntos de la pantalla aún no llega; a seis, sí.
	for lejos, pegada := range map[float64]bool{10: false, 6: true} {
		en := 300 - lejos/escala/10
		if hay := x.dibujada(200, 150, en, 200.5); (hay[0] == 3000) != pegada {
			t.Errorf("a %v puntos acaba en %v", lejos, hay[0])
		}
		x.a.deshacerEditor()
	}
}

func TestTodoEnPixelesEnteros(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{}, formaEn(0.101, 0.1, 0.2, 0.2))
	x.e.pestana = pestanaDeCapas
	x.conPrefs(func(p *vistaDeAyudas) { p.Iman.Pixeles = true })
	if hay := x.dibujada(200, 150, 250.4, 200.6); hay != (punto{250, 201}) {
		t.Errorf("la esquina de una nueva cae en %v", hay)
	}
	x.a.deshacerEditor()
	x.a.runaEditor('v')
	// Una que está entre dos píxeles cae en uno, o anda de uno en uno.
	for enteros, quiero := range map[bool]float64{false: 0.125, true: 0.126} {
		x.conPrefs(func(p *vistaDeAyudas) { p.Iman.Enteros = enteros })
		x.e.taller.elegir(0)
		x.trazar(80, 60, 85, 60, 90, 60)
		if en := x.capa().Params["x"]; math.Abs(en-quiero) > 1e-6 {
			t.Errorf("con enteros %v queda en %v, y no en %v", enteros, en, quiero)
		}
		x.a.deshacerEditor()
	}
}

func TestDeFrenteNoEstanLasGuiasDeLaFoto(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.5}, nil), capaNueva(model.PasoProyeccion))
	x.e.pestana = pestanaDeCapas
	x.e.taller.elegir(0)
	x.conPrefs(func(p *vistaDeAyudas) { p.Ver[verReglas], p.Ver[verCuadricula] = true, true })
	hay := func() []bool {
		y := x.e.lienzo.sobre.Ayudas
		reglas := false
		recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
			_, es := o.(*reglaDelLienzo)
			reglas = reglas || es
		})
		return []bool{len(y.guias) > 0, y.fijas.cuadricula, reglas}
	}
	if h := hay(); !slices.Equal(h, []bool{true, true, true}) {
		t.Fatalf("en la foto se ven %v", h)
	}
	x.deFrente()
	if h := hay(); slices.Contains(h, true) {
		t.Errorf("de frente se ven %v", h)
	}
	x.conCtrl(fyne.KeySemicolon, 0)
	if !x.e.taller.ayuda.Ver[verGuias] {
		t.Error("de frente se esconden sin verlas")
	}
	x.e.taller.abrirPanel(panelDeAyudas)
	if x.e.taller.ayuda.panel != "" {
		t.Error("de frente se abren sus mandos")
	}
	x.delMenu("editor.snapOptions")
	if x.e.taller.ayuda.panel != panelDelIman {
		t.Error("de frente no se abren los del imán")
	}
}

func TestALasUltimasQueSeHanTocado(t *testing.T) {
	// La de más arriba se mueve; las otras dos empiezan en 240 y en 260.
	x := conLasAyudas(t, model.Ayudas{}, formaEn(0.65, 0.5, 0.25, 0.1), formaEn(0.6, 0.7, 0.25, 0.1), formaEn(0.1, 0.1, 0.2, 0.2))
	x.e.pestana = pestanaDeCapas
	x.conPrefs(func(p *vistaDeAyudas) {
		p.Iman.Candidatas, p.Iman.Cuantas, p.Iman.Ensenyar, p.Iman.Pagina = ayudas.CandidatasRecientes, 1, true, false
	})
	mover := func(hasta float64) float64 {
		t.Helper()
		x.e.taller.elegir(2)
		x.a.pintarEditor()
		x.llevar(80, 60, 80+(hasta-120)/2, 62, 80+hasta-120, 62)
		antes := len(x.e.lienzo.sobre.Medidas.candidatas)
		x.e.lienzo.DragEnd()
		if despues := x.e.lienzo.sobre.Medidas; antes != 1 || despues != nil && len(despues.candidatas) != 0 {
			t.Errorf("se enseñan %d, y al soltar %+v", antes, despues)
		}
		en := x.capa().Params["x"] + 0.2
		x.a.deshacerEditor()
		return math.Round(en*4000) / 10
	}
	for _, c := range []struct {
		tocada        int
		hasta, quiero float64
	}{{1, 237, 240}, {1, 257, 257}, {0, 257, 260}, {0, 237, 237}} {
		x.e.taller.elegir(c.tocada)
		x.a.pintarEditor()
		if en := mover(c.hasta); en != c.quiero {
			t.Errorf("tras tocar la %d, a %v acaba en %v, y no en %v", c.tocada, c.hasta, en, c.quiero)
		}
	}
}

func TestAlEstirarUnaCapaSePegaALoQueMideOtra(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{}, formaEn(0.5, 0.5, 0.25, 0.2), formaEn(0.1, 0.1, 0.2, 0.2))
	x.e.pestana = pestanaDeCapas
	x.conPrefs(func(p *vistaDeAyudas) { p.Iman.Huecos, p.Iman.Cajas, p.Iman.Pagina = true, false, false })
	x.e.taller.elegir(1)
	x.trazar(120, 90, 130, 90, 137, 90)
	if ancho := x.capa().Params["ancho"]; math.Abs(ancho-0.25) > 1e-6 {
		t.Errorf("queda en %v de ancho", ancho)
	}
}

func TestUnaCapaSePegaAOtra(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{}, formaEn(0.55, 0.5, 0.25, 0.2), formaEn(0.1, 0.1, 0.2, 0.2))
	x.e.pestana = pestanaDeCapas
	x.e.taller.elegir(1)
	// La de arriba acaba en 120, y va a parar cerca de los 220 en los que empieza la otra.
	x.trazar(80, 60, 120, 61, 177, 62)
	if en := x.capa().Params["x"]; math.Abs(en-0.35) > 1e-6 {
		t.Errorf("queda en %v, y no pegada", en)
	}
	x.a.deshacerEditor()
	x.e.taller.elegir(1)
	elegirDelMenu(t, x.a, x.w, nombreDeCapa(x.a.v, x.e.receta.Pasos[0]), "editor.layerNoSnap")
	suelta := slices.IndexFunc(x.e.receta.Pasos, func(p api.PasoReceta) bool { return p.SinIman })
	if suelta < 0 {
		t.Fatal("no se deja fuera")
	}
	otra := 1 - suelta
	x.e.taller.elegir(otra)
	antes := x.capa().Params["x"]
	// Las dos se llaman igual: se mueve la que sigue siendo del imán, hacia el borde de la otra.
	hacia := map[int]float64{1: 97, 0: -97}[otra]
	centro := map[int][2]float64{1: {80, 60}, 0: {270, 180}}[otra]
	x.trazar(centro[0], centro[1], centro[0]+hacia/2, centro[1], centro[0]+hacia, centro[1]+2)
	if en := x.capa().Params["x"]; math.Abs(en-antes-hacia/400) > 1e-3 {
		t.Errorf("a la que se deja fuera se pega: va de %v a %v", antes, en)
	}
	if !filaCon(t, x.e, nombreDeCapa(x.a.v, x.e.receta.Pasos[0])).Visible() {
		t.Error("no está en la lista")
	}
}

func TestUnNudoDeLaMallaSePega(t *testing.T) {
	x := conForma(t, mallaNueva(2, 2))
	x.a.cambiarReceta(api.Receta{Version: 1, Pasos: x.e.receta.Pasos, Ayudas: &model.Ayudas{Verticales: []float64{0.25}}})
	x.trazar(0, 0, 60, 20, 103, 40)
	x.quiereEn("el nudo", x.nudo(1), punto{0.25, 0.1333})
}

// TestCadaAsaSePegaYElMarcoTambien: el tamaño, un marco de selección y el del recorte.
func TestCadaAsaSePegaYElMarcoTambien(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.75}, []float64{0.75}), formaEn(0.1, 0.1, 0.4, 0.4))
	x.e.pestana = pestanaDeCapas
	x.e.taller.elegir(0)
	i := slices.IndexFunc(x.e.lienzo.sobre.Asas, func(a asaPuesta) bool { return casi(a.En[0], 0.5) && casi(a.En[1], 0.5) })
	if i < 0 {
		t.Fatalf("no hay asa en la esquina: %+v", x.e.lienzo.sobre.Asas)
	}
	x.trazar(200, 150, 260, 200, 297, 222)
	ancho := func() float64 { return x.capa().Params["ancho"] }
	if math.Abs(ancho()-0.65) > 1e-4 {
		t.Errorf("el asa no se pega: deja %v de ancho", ancho())
	}
	x.a.deshacerEditor()
	// A su propio borde no se pega.
	x.trazar(200, 150, 233, 160, 236, 160)
	if math.Abs(ancho()-0.49) > 1e-4 {
		t.Errorf("se pega a sí misma: deja %v de ancho", ancho())
	}
	x.a.deshacerEditor()

	x.a.runaEditor('m')
	x.trazar(40, 30, 200, 100, 303, 222)
	x.quiere("el marco", 0.1, 0.1, 0.75, 0.1, 0.75, 0.75, 0.1, 0.75)
	// Alt desde el principio es quitar de lo que hay, y se pega; a medio camino, desde el centro, y no.
	x.alt = true
	x.trazar(397, 297, 350, 270, 303, 222)
	x.alt = false
	z := x.e.seleccionada().Trazos
	if len(z) != 2 || !z[1].Borrar {
		t.Fatalf("queda %+v", z)
	}
	if por := z[1].Camino(); math.Abs(slices.Min([]float64{por[0], por[2], por[4]})-0.75) > 1e-4 || math.Abs(slices.Max([]float64{por[0], por[2], por[4]})-1) > 1e-4 {
		t.Errorf("se quita %v", por)
	}
	x.conCtrl(fyne.KeyD, 0)
	x.llevar(200, 150, 250, 180, 303, 222)
	x.alt = true
	x.trazar(303, 222, 303, 222)
	x.alt = false
	x.quiere("desde el centro", 0.2425, 0.26, 0.7575, 0.26, 0.7575, 0.74, 0.2425, 0.74)
	x.conCtrl(fyne.KeyD, 0)
	// La selección no se pega a sí misma: la de la derecha cae a tres píxeles de donde acababa.
	x.e.taller.ayuda.Iman.Seleccion = true
	x.trazar(40, 30, 100, 100, 240, 150)
	pulsarEditor(t, x.a, "editor.selMove")
	pulsarEditor(t, x.a, "editor.selHandles")
	x.trazar(400, 150, 243, 150)
	if q := x.e.seleccionada().Sitio; math.Abs(q["ancho"]-0.6075) > 1e-4 {
		t.Errorf("la selección queda en %v", q)
	}
	// Y por su centro va entera: es su lado el que llega a la guía.
	asas := x.e.lienzo.sobre.Asas
	centro, derecha := asas[8].En, asas[3].En[0]*400
	x.trazar(centro[0]*400, centro[1]*300, centro[0]*400+20, centro[1]*300, centro[0]*400+297-derecha, centro[1]*300)
	if en := x.e.lienzo.sobre.Asas[3].En[0]; math.Abs(en-0.75) > 1e-4 {
		t.Errorf("su lado queda en %v", en)
	}
	centro = x.e.lienzo.sobre.Asas[8].En
	x.trazar(centro[0]*400, centro[1]*300, centro[0]*400-30, centro[1]*300, centro[0]*400-33, centro[1]*300)
	if en := x.e.lienzo.sobre.Asas[8].En[0]; math.Abs(en-centro[0]+33.0/400) > 1e-4 {
		t.Errorf("por su centro se pega a sí misma: va de %v a %v", centro[0], en)
	}
	x.conCtrl(fyne.KeyD, 0)

	x.a.runaEditor('c')
	m := x.e.lienzo.Marco
	if m == nil {
		t.Fatal("no se recorta")
	}
	x.trazar(400, 300, 350, 260, 303, 227)
	x.quiereMarco("al recortar", Marco{X: 0, Y: 0, W: 0.75, H: 0.75})
	// Un lado solo cuenta en su eje: que esté a la altura de algo no lo mueve.
	x.trazar(300, 112, 250, 130, 240, 148)
	x.quiereMarco("por un lado", Marco{X: 0, Y: 0, W: 0.6, H: 0.75})
	x.trazar(120, 225, 120, 200, 120, 153)
	x.quiereMarco("por abajo", Marco{X: 0, Y: 0, W: 0.6, H: 0.5})
	// Llevado entero, por cualquiera de sus lados.
	x.trazar(100, 70, 130, 80, 157, 70)
	x.quiereMarco("al llevarlo", Marco{X: 0.15, Y: 0, W: 0.6, H: 0.5})
	// Mientras se recorta, las guías no se cogen ni se dice lo que se separa una capa de otra.
	x.quiereGuias("recortando")
	x.e.taller.elegir(0)
	x.alt = true
	x.pasar(20, 250)
	x.alt = false
	if m := x.e.lienzo.sobre.Medidas; m != nil && len(m.separa) != 0 {
		t.Errorf("recortando se dice lo que se separan: %+v", m.separa)
	}
	// Uno nuevo también, desde donde se empieza y hasta donde se acaba.
	x.trazar(303, 290, 330, 260, 390, 228)
	x.quiereMarco("al dibujar uno", Marco{X: 0.75, Y: 0.75, W: 0.225, H: 0.2167})
	x.trazar(4, 100, 50, 130, 100, 160)
	x.quiereMarco("al dibujar otro", Marco{X: 0, Y: 0.3333, W: 0.25, H: 0.2})
	// Con la forma fijada, por su diagonal.
	x.tecla(fyne.KeyEscape)
	x.a.runaEditor('c')
	x.e.taller.elegirProporcion(4.0 / 3)
	x.quiereMarco("con forma fija", Marco{X: 0, Y: 0, W: 1, H: 1})
	x.trazar(400, 300, 350, 260, 303, 240)
	x.quiereMarco("con forma fija, por una esquina", Marco{X: 0, Y: 0, W: 0.75, H: 0.75})
	x.trazar(300, 225, 250, 180, 197, 160)
	x.quiereMarco("con forma fija, a media foto", Marco{X: 0, Y: 0, W: 0.5, H: 0.5})
	x.e.taller.conAyudas("", func(a *model.Ayudas) { a.Verticales, a.Horizontales = nil, []float64{0.35} })
	x.trazar(200, 150, 150, 120, 136, 110)
	x.quiereMarco("con forma fija, pegada solo a una", Marco{X: 0, Y: 0, W: 0.35, H: 0.35})
	if len(x.e.taller.ayuda.pegado.senyales) != 0 {
		t.Error("al soltar el marco quedan señales")
	}
}

func TestLoQueSePintaSoloSePegaSiSePide(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.25}, nil))
	x.a.runaEditor('b')
	for _, c := range []struct {
		trazos, si bool
		en         float64
	}{{false, true, 0.2425}, {true, true, 0.25}, {true, false, 0.2425}} {
		x.conPrefs(func(p *vistaDeAyudas) { p.Iman.Trazos, p.Iman.Si = c.trazos, c.si })
		x.trazar(97, 50, 97, 70, 97, 90)
		capa := x.e.receta.Pasos[len(x.e.receta.Pasos)-1]
		por := capa.Trazos[len(capa.Trazos)-1].Camino()
		if a, b := por[0], por[len(por)-2]; math.Abs(a-c.en) > 1e-4 || math.Abs(b-c.en) > 1e-4 {
			t.Errorf("con %+v va de %v a %v", c, a, b)
		}
	}
}

func TestLoCopiadoSePegaPorLoQueSeVeDeEllo(t *testing.T) {
	x := conLasAyudas(t, enGuias([]float64{0.75}, nil))
	x.a.runaEditor('m')
	x.trazar(40, 30, 100, 80, 200, 150)
	x.conCtrl(fyne.KeyJ, 0)
	esperar(t, "su marco", func() bool { return len(x.e.lienzo.sobre.Asas) == 10 })
	// Se coge de su centro, aunque no se acierte en él.
	x.trazar(124, 90, 150, 90, 221, 90)
	if en := x.capa().Params["x"]; math.Abs(en-0.75) > 1e-4 {
		t.Errorf("queda en %v", en)
	}
	x.a.deshacerEditor()
	// La de girar no se pega: a tres píxeles está la guía.
	en := x.e.lienzo.enMarco(x.e.lienzo.dondeAsa(x.e.lienzo.sobre.Asas[9]))
	x.trazar(en[0]*400, en[1]*300, 250, 50, 297, 60)
	if g := x.capa().Params["angulo"]; math.Abs(g-(90-math.Atan2(30, 177)*180/math.Pi)) > 0.1 {
		t.Errorf("queda girada %v grados", g)
	}
	// Y el asa de un lado, sin salirse de su recta.
	x.a.deshacerEditor()
	derecha := x.e.lienzo.sobre.Asas[3].En
	x.trazar(derecha[0]*400, derecha[1]*300, 250, 95, 297, 100)
	if en := x.e.lienzo.sobre.Asas[3].En; math.Abs(en[0]-0.75) > 1e-4 || !casi(en[1], derecha[1]) {
		t.Errorf("el asa de la derecha va de %v a %v", derecha, en)
	}
}

func TestAQueSePegaEsDeCadaPersona(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{})
	x.delMenu("editor.snapOptions")
	guardado := func() vistaDeAyudas { return leerAyudas(x.a.leerPersonal(claveAyudas)) }
	x.opcion("editor.snapSetInterface")
	if i := guardado().Iman; !i.Pixeles || !i.Enteros || i.Margenes {
		t.Errorf("queda %+v", i)
	}
	x.deslizar("editor.snapTolerance", 12)
	x.elegir("editor.snapFrom", "editor.snapFromRecent")
	x.deslizar("editor.snapCount", 3)
	x.pulsar("editor.snapSave")
	x.responder(" Mío ")
	p := guardado()
	if len(p.Propios) != 1 || p.Propios[0].Nombre != "Mío" || p.Propios[0].Iman != p.Iman {
		t.Fatalf("se guarda %+v", p.Propios)
	}
	if p.Iman.Alcance != 12 || p.Iman.Candidatas != ayudas.CandidatasRecientes || p.Iman.Cuantas != 3 {
		t.Errorf("el imán es %+v", p.Iman)
	}
	x.opcion("editor.snapSetObjects")
	if !guardado().Iman.Huecos {
		t.Error("el de objetos no iguala huecos")
	}
	enElEditor(t, x.e, func(b *BotonEditor) bool { return b.Rotulo == "Mío" }).AlPulsar()
	if p := guardado(); p.Iman != p.Propios[0].Iman {
		t.Errorf("el propio deja %+v", p.Iman)
	}
	x.pulsar(x.a.v.Traduce("editor.snapRemove", i18n.Vars{"name": "Mío"}))
	if len(guardado().Propios) != 0 {
		t.Error("no se quita")
	}
	if x.e.sucia() {
		t.Error("el imán es de la persona, y no de la foto")
	}
	x.pulsar("viewer.close")
	if !x.lee("editor.filters") {
		t.Error("al cerrar no vuelven las pestañas")
	}
}

func (x *conPinceles) quiereMedida(que, clave, mide string) {
	x.t.Helper()
	for i, y := range x.e.taller.loMedido() {
		if y.rotulo == x.a.v.Traduce(clave) {
			if y.mide != mide || x.e.taller.ayuda.medir.dichos[i].Text != mide {
				x.t.Errorf("%s dice %q y %q, y no %q", que, y.mide, x.e.taller.ayuda.medir.dichos[i].Text, mide)
			}
			return
		}
	}
	x.t.Errorf("%s no dice %q", que, mide)
}

func (x *conPinceles) pasar(a, b float64) {
	l := x.e.lienzo
	l.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: l.desdeMarco(enPuntos(a, b))}})
}

func TestMedirDeUnPuntoAOtro(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{})
	x.a.runaEditor('f')
	x.llevar(40, 100, 100, 110)
	x.mayus = true
	x.trazar(100, 110, 340, 140)
	x.mayus = false
	x.quiereMedida("arrastrando con Mayús", "editor.distance", "300 px")
	// Lo que ha ido lejos ya no es un toque, aunque vuelva.
	x.trazar(100, 100, 200, 100, 104, 103)
	x.pasar(300, 300)
	x.quiereMedida("tras ir y volver", "editor.distance", "5 px")
	// A dos toques, y la línea va detrás del puntero hasta el segundo.
	x.trazar(100, 100, 103, 101) // aunque el pulso tiemble
	x.pasar(130, 140)
	x.quiereMedida("tras el primer toque", "editor.distance", "50 px")
	tocarFoto(x.e.lienzo, enPuntos(200, 100))
	x.pasar(300, 200)
	x.quiereMedida("tras el segundo", "editor.distance", "100 px")
	x.escribir("editor.measureReal", "2.5")
	x.pulsar("editor.measureApply")
	x.quiereParams("al decir cuánto es", map[string]float64{"metros": 10, "medida": 2})
	if u := x.e.taller.ayuda.Unidad; u != "real" {
		t.Errorf("se mide en %q", u)
	}
	x.quiereMedida("de verdad", "editor.distance", "2,5 m")
	x.pulsar("editor.measureClear")
	x.quiereParams("al olvidarla", nil)
	if x.e.receta.Ayudas != nil || x.e.sucia() {
		t.Error("al olvidarla queda algo que guardar")
	}
	x.quiereMedida("otra vez en píxeles", "editor.distance", "100 px")
	x.tecla(fyne.KeyEscape)
	if len(x.e.taller.loMedido()) != 0 || x.e.taller.puesta != herramientaMedir {
		t.Error("Escape no quita solo lo medido")
	}
	x.tecla(fyne.KeyEscape)
	if x.e.taller.puesta != herramientaMover {
		t.Error("el segundo no suelta la herramienta")
	}
}

func TestLoQueOcupaUnaCapaYLoQueSeSepara(t *testing.T) {
	oculta := formaEn(0.5, 0.5, 0.5, 0.5)
	oculta.Oculto = true
	x := conLasAyudas(t, model.Ayudas{}, formaEn(0.5, 0.5, 0.25, 0.2), formaEn(0.1, 0.1, 0.2, 0.2), oculta)
	x.a.runaEditor('f')
	x.trazar(10, 10, 15, 10, 20, 10)
	x.quiereMedida("la línea", "editor.distance", "10 px")
	x.deDos("editor.toolMeasure", medirArea)
	tocarFoto(x.e.lienzo, enPuntos(220, 170))
	x.quiereMedida("la de abajo", "editor.measureArea", "6000 px²")
	x.quiereMedida("la de abajo", "editor.measurePerimeter", "320 px")
	x.mayus = true
	tocarFoto(x.e.lienzo, enPuntos(60, 50))
	x.quiereMedida("las dos", "editor.measureArea", "10.800 px²")
	tocarFoto(x.e.lienzo, enPuntos(60, 50))
	x.mayus = false
	x.quiereMedida("sin la segunda", "editor.measureArea", "6000 px²")
	tocarFoto(x.e.lienzo, enPuntos(390, 10))
	if len(x.e.taller.loMedido()) != 0 {
		t.Error("tocando fuera se sigue midiendo")
	}
	tocarFoto(x.e.lienzo, enPuntos(220, 170))
	x.a.runaEditor('v')
	x.a.runaEditor('f')
	if len(x.e.taller.loMedido()) != 0 {
		t.Error("al volver a la herramienta sigue lo de antes")
	}
	x.deDos("editor.toolMeasure", medirLinea)
	if len(x.e.taller.loMedido()) != 0 {
		t.Error("la línea de antes vuelve")
	}
	x.tecla(fyne.KeyEscape) // no hay nada medido
	if x.e.taller.puesta != herramientaMover {
		t.Error("Escape no suelta la herramienta")
	}
	x.a.runaEditor('v')
	x.e.taller.elegir(1)
	dichos := func() string {
		var dichos []string
		if m := x.e.lienzo.sobre.Medidas; m != nil {
			for _, r := range m.rotulos {
				dichos = append(dichos, r.dice)
			}
		}
		slices.Sort(dichos)
		return strings.Join(dichos, " ")
	}
	x.alt = true
	x.pasar(220, 170)
	if s := dichos(); s != "60 px 80 px" {
		t.Errorf("de una a otra hay %q", s)
	}
	x.pasar(390, 10)
	if s := dichos(); !strings.Contains(s, "280 px") {
		t.Errorf("hasta el borde de la foto hay %q", s)
	}
	x.pasar(60, 50) // encima de ella misma no hay otra
	if s := dichos(); !strings.Contains(s, "280 px") {
		t.Errorf("encima de ella misma hay %q", s)
	}
	x.alt = false
	x.pasar(220, 170)
	if s := dichos(); s != "" {
		t.Errorf("sin Alt hay %q", s)
	}
	x.alt = true
	x.pasar(220, 170)
	x.alt = false
	x.e.taller.sinAlt()
	if s := dichos(); s != "" {
		t.Errorf("sin Alt queda %q", s)
	}
	// Eso es de mover: con otra herramienta, Alt es suyo.
	x.a.runaEditor('b')
	x.alt = true
	x.pasar(390, 10)
	if s := dichos(); s != "" {
		t.Errorf("con el pincel dice %q", s)
	}
}
