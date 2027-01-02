// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/mobile"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/seleccion"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// pasoL es un punto de la foto por el que pasa el lápiz, en fracciones de ella, y lo que se aprieta.
type pasoL struct {
	en      punto
	aprieta float32
}

func conLapizEn(l *LienzoEditor, p pasoL, como func(*mobile.PenEvent)) *mobile.PenEvent {
	e := &mobile.PenEvent{PointEvent: fyne.PointEvent{Position: l.desdeMarco(p.en)}, Pressure: p.aprieta}
	if como != nil {
		como(e)
	}
	return e
}

// trazar hace un trazo entero; al levantarlo ya no se mide lo que se aprieta.
func trazar(l *LienzoEditor, como func(*mobile.PenEvent), pasos ...pasoL) {
	l.PenDown(conLapizEn(l, pasos[0], como))
	for _, p := range pasos[1:] {
		l.PenMoved(conLapizEn(l, p, como))
	}
	l.PenUp(conLapizEn(l, pasoL{en: pasos[len(pasos)-1].en}, como))
}

func conGoma(e *mobile.PenEvent)        { e.Tool = mobile.PenEraser }
func conBotonDeLado(e *mobile.PenEvent) { e.Button = true }

// aprieta es lo que se guardó de la presión, de 0 a 1.
func aprieta(t model.Trazo) (de []float64) {
	for i := range t.Canales[model.CanalPresion] {
		de = append(de, t.EnPunto(i))
	}
	return de
}

// pintado es lo que lleva la última capa: una de pintura, en ella, y las demás, en su máscara.
func pintado(t *testing.T, e *estadoEditor) ([]model.Trazo, []model.Punta) {
	t.Helper()
	p := ultimaCapa(t, e)
	if p.Tipo == model.PasoPintura {
		return p.Trazos, p.Puntas
	}
	if p.Mascara == nil {
		t.Fatalf("no hay nada pintado en %+v", p)
	}
	return p.Mascara.Trazos, p.Mascara.Puntas
}

func ultimaCapa(t *testing.T, e *estadoEditor) api.PasoReceta {
	t.Helper()
	if len(e.receta.Pasos) == 0 {
		t.Fatal("no ha dejado nada")
	}
	return e.receta.Pasos[len(e.receta.Pasos)-1]
}

func TestLoQueSeAprietaConElLapizEsElGrosor(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	flojo, fuerte := pasoL{punto{0.2, 0.5}, 0.05}, pasoL{punto{0.6, 0.5}, 0.9}
	for _, h := range []string{herramientaClonar, herramientaCorregir, herramientaDedo, herramientaLicuar} {
		e.taller.usar(h)
		if h == herramientaClonar {
			tocarFoto(l, punto{0.5, 0.2})
		}
		antes := e.receta
		trazar(l, nil, flojo, pasoL{punto{0.4, 0.5}, 0.4}, fuerte)
		p := ultimaCapa(t, e)
		trazos := p.Mascara.Trazos
		if len(trazos) != 1 || len(aprieta(trazos[0])) != len(trazos[0].Puntos)/2 || len(aprieta(trazos[0])) < 2 {
			t.Fatalf("%s: %+v", h, trazos)
		}
		q := trazos[0]
		if de := aprieta(q); de[0] > 0.3 || de[len(de)-1] != 1 {
			t.Errorf("%s: aprieta %v", h, aprieta(q))
		}
		if !casi(q.Puntos[0], 0.2) || !casi(q.Puntos[1], 0.5) || !casi(q.Puntos[len(q.Puntos)-2], 0.6) {
			t.Errorf("%s: va por %v", h, q.Puntos)
		}
		if err := model.Receta(e.receta).Valida(); err != nil {
			t.Errorf("%s: %v", h, err)
		}
		a.deshacerEditor()
		if len(e.receta.Pasos) != len(antes.Pasos) {
			t.Errorf("%s: no se deshace de una vez", h)
		}
	}
}

// Pintando, el pincel recibe lo que se aprieta: con el de siempre es el tamaño, y con los que ya
// hacen algo con ello, lo suyo.
func TestLosPincelesRecibenLoQueSeAprieta(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	flojo, medio, fuerte := pasoL{punto{0.2, 0.5}, 0.05}, pasoL{punto{0.4, 0.5}, 0.4}, pasoL{punto{0.6, 0.5}, 0.9}
	for _, h := range []string{herramientaPintar, herramientaBorrar, herramientaPincel} {
		e.taller.usar(h)
		antes := len(e.receta.Pasos)
		trazar(l, nil, flojo, medio, fuerte)
		trazos, puntas := pintado(t, e)
		if len(trazos) != 1 {
			t.Fatalf("%s deja %+v", h, trazos)
		}
		q := trazos[0]
		if de := q.Canales[model.CanalPresion]; len(de) < 3 || de[0] != 13 || de[len(de)-1] != 230 && de[len(de)-1] != 229 {
			t.Errorf("%s: aprieta %v", h, de)
		}
		if por := q.Camino(); !casi(por[0], 0.2) || !casi(por[1], 0.5) || !casi(por[len(por)-2], 0.6) {
			t.Errorf("%s: va por %v", h, por)
		}
		if q.Punta == 0 || !slices.ContainsFunc(puntas[q.Punta-1].Varia, func(v model.Variacion) bool {
			return v.Que == "tamanyo" && v.Con == model.CanalPresion && v.Cuanto == 1
		}) {
			t.Errorf("%s: el tamaño no la sigue: %+v", h, puntas)
		}
		if err := model.Receta(e.receta).Valida(); err != nil {
			t.Errorf("%s: %v", h, err)
		}
		a.deshacerEditor()
		if len(e.receta.Pasos) != antes {
			t.Errorf("%s: no se deshace de una vez", h)
		}
	}

	e.taller.usar(herramientaPintar)
	for _, c := range catalogo().Pintar.Clases {
		for _, p := range c.Pinceles {
			suya := slices.Contains(pintando.CanalesDe(&p.Punta), model.CanalPresion)
			e.taller.coger(p.ID, p.pincel("").Pincel)
			if suya == (e.taller.pintura.op[herramientaPintar]["presion"] != 0) {
				t.Errorf("%s: con lápiz empieza con la presión en %v", p.ID, e.taller.pintura.op[herramientaPintar]["presion"])
			}
		}
	}
	// Con el dedo no hay presión que apuntar.
	e.taller.coger(catalogo().Pintar.Clases[0].Pinceles[0].ID, catalogo().Pintar.Clases[0].Pinceles[0].pincel("").Pincel)
	arrastrarFoto(l, punto{0.2, 0.2}, punto{0.6, 0.2})
	l.DragEnd()
	if z, _ := pintado(t, e); z[0].Canales != nil {
		t.Errorf("el dedo aprieta %v", z[0].Canales)
	}
}

// Con un lápiz a la vista, el tamaño del Azulejo empieza siguiendo la presión. En el editor del pincel
// eso es suyo, y se le quita: ni cambiarle otra cosa ni restablecerlo se lo vuelven a poner.
// VISTO EN ROJO (2026-12-29) con `coger` en vez de `ponerPincel`, en cada uno de los dos sitios.
func TestAlPincelSeLeQuitaLaPresion(t *testing.T) {
	x := aHacersePinceles(t, mios())
	x.e.taller.conLapiz(pulso{presion: 0.5})
	x.elegir("editor.brushGroup", "Tinta")
	x.pulsar("Azulejo")
	sigue := func() bool {
		p := x.e.taller.pincelDeAhora().Punta
		return slices.Contains(pintando.CanalesDe(&p), model.CanalPresion)
	}
	if !sigue() {
		t.Fatal("con un lápiz, el tamaño no sigue la presión")
	}
	x.pulsar("editor.brushEdit")
	x.pestana(1)
	x.elegir("editor.size", "editor.stabNone")
	if sigue() {
		t.Error("se le quita, y vuelve")
	}
	x.elegir("editor.size", "editor.byPressure")
	if !sigue() {
		t.Error("no se le pone")
	}
	x.pulsar("editor.brushRestore")
	if sigue() {
		t.Error("restablecido, no es el que está guardado")
	}
}

// Entre un aviso y el siguiente la punta ha dado una curva, y el trazo va por ella.
func TestElTrazoSigueLoQueElLapizHaRecorrido(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	curva := func(ev *mobile.PenEvent) {
		ev.Earlier = []mobile.PenSample{{Position: l.desdeMarco(punto{0.3, 0.2}), Pressure: 0.3}, {Position: l.desdeMarco(punto{0.5, 0.2}), Pressure: 0.3}}
	}
	for _, h := range []string{herramientaPintar, herramientaDedo} {
		e.taller.usar(h)
		l.PenDown(conLapizEn(l, pasoL{punto{0.2, 0.5}, 0}, nil)) // al apoyarlo aún no se sabe
		l.PenMoved(conLapizEn(l, pasoL{punto{0.6, 0.5}, 0.3}, curva))
		if s := l.sobre; h == herramientaDedo && (len(s.Trazo) != 4 || len(s.Anchos) != 4 || s.Anchos[0] != s.Anchos[3] || s.Anchos[0] >= 1) {
			t.Errorf("mientras se retoca se ve %v con %v", s.Trazo, s.Anchos)
		}
		l.PenUp(conLapizEn(l, pasoL{en: punto{0.6, 0.5}}, nil))
		trazos, _ := pintado(t, e)
		q := trazos[0]
		if por := q.Camino(); len(por) != 8 || !casi(por[3], 0.2) || !casi(por[5], 0.2) {
			t.Errorf("%s va por %v", h, por)
		}
		quiero := byte(math.Round(0.3 * 255))
		if h == herramientaDedo {
			quiero = byte(math.Round(trazo.Ancho(0.3) * 255))
		}
		if de := q.Canales[model.CanalPresion]; !slices.Equal(de, []byte{quiero, quiero, quiero, quiero}) {
			t.Errorf("%s aprieta %v, y no %d", h, de, quiero)
		}
	}
}

// Sin moverlo es un toque, tan gordo como lo más que se apretó.
func TestUnToqueDeLapiz(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	e.taller.usar(herramientaPincel)
	trazar(l, nil, pasoL{punto{0.5, 0.5}, 0.02}, pasoL{punto{0.5, 0.5}, 0.2}, pasoL{punto{0.5, 0.5}, 0.1})
	trazos, _ := pintado(t, e)
	q := trazos[0]
	if len(q.Camino()) != 2 || !slices.Equal(q.Canales[model.CanalPresion], []byte{51}) {
		t.Errorf("deja %v con %v", q.Camino(), q.Canales)
	}
}

func TestSinMedirLaPresionEsElRadioEntero(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	e.taller.usar(herramientaDedo)
	trazar(l, nil, pasoL{en: punto{0.2, 0.5}}, pasoL{en: punto{0.6, 0.5}})
	if z, _ := pintado(t, e); aprieta(z[0]) != nil {
		t.Errorf("un lápiz que no la mide deja %v", aprieta(z[0]))
	}
	if a.lapiz.mide || e.taller.pintura.op[herramientaPintar]["presion"] != 0 {
		t.Error("enseña un mando que no haría nada")
	}
	trazar(l, nil, pasoL{punto{0.2, 0.3}, 0.1}, pasoL{punto{0.6, 0.3}, 0.1})
	b := enElEditor(t, e, func(b *BotonEditor) bool {
		return b.AccessibilityLabel() == textosDeLapiz.En(a.v.T.Locale(), textoPresion)
	})
	b.Tapped(nil)
	trazar(l, nil, pasoL{punto{0.2, 0.7}, 0.1}, pasoL{punto{0.6, 0.7}, 0.1})
	trazos, _ := pintado(t, e)
	if len(trazos) != 3 || aprieta(trazos[1]) == nil || aprieta(trazos[2]) != nil {
		t.Errorf("quitar la presión no la quita: %+v", trazos)
	}

	// Pintando manda el interruptor del pincel, y al volver a abrir el editor el lápiz se recuerda.
	e.taller.usar(herramientaPintar)
	e.taller.conOpciones(map[string]float64{"presion": 0})
	trazar(l, nil, pasoL{punto{0.2, 0.7}, 0.1}, pasoL{punto{0.6, 0.7}, 0.1})
	if z, _ := pintado(t, e); z[0].Canales != nil {
		t.Errorf("quitada, sigue: %+v", z[0])
	}
	if nuevoTaller(a).pintura.op[herramientaPintar]["presion"] == 0 {
		t.Error("al abrir otra foto se olvida del lápiz")
	}
}

func TestLaGomaYElBotonQuitan(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l, desde, hasta := e.lienzo, pasoL{punto{0.2, 0.5}, 0.5}, pasoL{punto{0.6, 0.5}, 0.5}
	e.taller.usar(herramientaPincel)
	trazar(l, conGoma, desde, hasta)
	if len(e.receta.Pasos) != 0 {
		t.Fatal("quitar donde no hay nada ha estrenado una capa")
	}
	trazar(l, nil, desde, hasta)
	trazar(l, conGoma, desde, hasta)
	trazar(l, conBotonDeLado, desde, hasta)
	trazar(l, nil, desde, hasta)
	trazos, _ := pintado(t, e)
	if len(trazos) != 4 || trazos[0].Borrar || !trazos[1].Borrar || !trazos[2].Borrar || trazos[3].Borrar {
		t.Errorf("quitan mal: %+v", trazos)
	}

	// Pintando, la goma borra de la misma capa, use lo que use «Borrar», y se sigue pintando.
	e.taller.usar(herramientaBorrar)
	e.taller.conOpciones(map[string]float64{"modo": pintando.DeUnToque})
	e.taller.usar(herramientaPintar)
	trazar(l, nil, desde, hasta)
	pasos := len(e.receta.Pasos)
	trazar(l, conGoma, desde, hasta)
	if p := ultimaCapa(t, e); len(e.receta.Pasos) != pasos || p.Tipo != model.PasoPintura || len(p.Trazos) != 2 || !p.Trazos[1].Borrar {
		t.Errorf("la goma deja %+v", p)
	}
	if e.taller.puesta != herramientaPintar {
		t.Error("la goma del lápiz cambia de herramienta")
	}
	trazar(l, nil, desde, hasta)
	if z, _ := pintado(t, e); len(z) != 3 || z[2].Borrar {
		t.Errorf("después de la goma no se pinta: %+v", z)
	}

	// Licuando deshace lo licuado; y las que no saben quitar lo dicen y no hacen nada.
	e.taller.usar(herramientaLicuar)
	trazar(l, nil, desde, hasta)
	trazar(l, conGoma, desde, hasta)
	if p := ultimaCapa(t, e); p.Params["modo"] != model.LicuarDeshacer {
		t.Errorf("la goma licúa: %v", p.Params)
	}
	for _, h := range []string{herramientaCorregir, herramientaDedo, herramientaBote} {
		e.taller.usar(h)
		pasos := len(e.receta.Pasos)
		trazar(l, conGoma, desde, hasta)
		if len(e.receta.Pasos) != pasos || e.aviso != textosDeLapiz.En(a.v.T.Locale(), textoSinGoma) {
			t.Errorf("%s: la goma deja %d pasos y dice %q", h, len(e.receta.Pasos)-pasos, e.aviso)
		}
	}

	// El botón dice de dónde se clona, como Alt.
	e.taller.usar(herramientaClonar)
	trazar(l, conBotonDeLado, pasoL{punto{0.7, 0.3}, 0.5})
	trazar(l, conBotonDeLado, pasoL{punto{0.8, 0.3}, 0.5})
	if o := e.taller.origen; o == nil || !casi(o[0], 0.8) {
		t.Errorf("clona de %v", o)
	}
}

// Dos golpes en el lápiz pasan de pintar a borrar y vuelven, sin soltar la capa.
func TestDosGolpesPasanDePintarABorrar(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	e.taller.usar(herramientaPintar)
	trazar(l, nil, pasoL{punto{0.2, 0.5}, 0.5}, pasoL{punto{0.6, 0.5}, 0.5})
	l.PenDoubleTapped()
	if e.taller.puesta != herramientaBorrar {
		t.Fatalf("está puesta %q", e.taller.puesta)
	}
	trazar(l, nil, pasoL{punto{0.2, 0.5}, 0.5}, pasoL{punto{0.6, 0.5}, 0.5})
	if z, _ := pintado(t, e); len(e.receta.Pasos) != 1 || len(z) != 2 || !z[1].Borrar {
		t.Errorf("borra en otra capa: %+v", e.receta.Pasos)
	}
	l.PenDoubleTapped()
	if e.taller.puesta != herramientaPintar {
		t.Errorf("otros dos dejan %q", e.taller.puesta)
	}
}

func TestConElLapizSeSeleccionaYSeQuita(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	e.taller.usar(herramientaLazo)
	vuelta := []pasoL{{punto{0.2, 0.2}, 0.1}, {punto{0.8, 0.2}, 0.9}, {punto{0.8, 0.8}, 0.1}, {punto{0.2, 0.8}, 0.9}}
	trazar(l, nil, vuelta...)
	k := e.seleccionada()
	if k == nil || len(k.Trazos) != 1 || !k.Trazos[0].EsZona() || aprieta(k.Trazos[0]) != nil {
		t.Fatalf("el lazo coge %+v", k)
	}
	trazar(l, conGoma, pasoL{punto{0.1, 0.1}, 0.5}, pasoL{punto{0.5, 0.1}, 0.5}, pasoL{punto{0.5, 0.5}, 0.5})
	if k = e.seleccionada(); k == nil || len(k.Trazos) != 2 || !k.Trazos[1].Borrar {
		t.Errorf("la goma no resta: %+v", k)
	}
	l.PenDoubleTapped()
	if e.taller.sel.op.modo != seleccion.Restar {
		t.Error("dos golpes no pasan a restar")
	}
	l.PenDoubleTapped()
	if e.taller.sel.op.modo != seleccion.Sumar {
		t.Error("otros dos no vuelven a sumar")
	}
}

// La mano llega antes que el lápiz, y pinta: al apoyarlo se deshace, y lo que haga mientras tanto no
// cuenta.
func TestLaManoQueSujetaElLapizNoPinta(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	for _, h := range []string{herramientaPintar, herramientaPincel, herramientaLicuar} {
		e.taller.usar(h)
		pasos := len(e.receta.Pasos)
		arrastrarFoto(l, punto{0.7, 0.8}, punto{0.8, 0.9})
		l.PenDown(conLapizEn(l, pasoL{punto{0.2, 0.5}, 0.5}, nil))
		l.DragEnd() // el que manda el toolkit al dedo que ha dejado de contar
		if len(e.receta.Pasos) != pasos {
			t.Fatalf("%s: lo de la mano se ha quedado", h)
		}
		l.PenMoved(conLapizEn(l, pasoL{punto{0.4, 0.5}, 0.5}, nil))
		arrastrarFoto(l, punto{0.7, 0.8}, punto{0.8, 0.9})
		l.DragEnd()
		l.Tapped(&fyne.PointEvent{Position: l.desdeMarco(punto{0.9, 0.9})})
		l.PenMoved(conLapizEn(l, pasoL{punto{0.6, 0.5}, 0.5}, nil))
		l.PenUp(conLapizEn(l, pasoL{en: punto{0.6, 0.5}}, nil))
		if len(e.receta.Pasos) != pasos+1 {
			t.Fatalf("%s: quedan %d pasos", h, len(e.receta.Pasos)-pasos)
		}
		q, _ := pintado(t, e)
		if len(q) != 1 || !casi(q[0].Camino()[0], 0.2) {
			t.Fatalf("%s: queda %+v", h, q)
		}
		for i, v := range q[0].Camino() {
			if i%2 == 1 && !casi(v, 0.5) {
				t.Errorf("%s: el trazo pasa por donde estaba la mano: %v", h, q[0].Camino())
			}
		}
	}
	// Levantado, el dedo vuelve a pintar.
	e.taller.usar(herramientaPincel)
	arrastrarFoto(l, punto{0.2, 0.2}, punto{0.4, 0.2})
	l.DragEnd()
	if z, _ := pintado(t, e); !casi(z[0].Camino()[1], 0.2) || z[0].Canales != nil {
		t.Errorf("el dedo deja %+v", z[0])
	}
}

func TestCancelarElLapizNoDejaNada(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	for _, h := range []string{herramientaPintar, herramientaPincel, herramientaLicuar} {
		e.taller.usar(h)
		l.PenDown(conLapizEn(l, pasoL{punto{0.2, 0.5}, 0.5}, nil))
		l.PenMoved(conLapizEn(l, pasoL{punto{0.4, 0.5}, 0.5}, nil))
		l.PenCancelled(conLapizEn(l, pasoL{en: punto{0.4, 0.5}}, nil))
		if len(e.receta.Pasos) != 0 || l.lapiz != nil || l.activo {
			t.Errorf("%s: cancelado deja %v", h, e.receta.Pasos)
		}
	}
}

// Recortando y comparando, el lápiz lleva el marco y la cortina.
func TestConElLapizSeRecorta(t *testing.T) {
	a, _, _, e := editorEnVentana(t)
	ponerFoto(a, render.NRGBA(bandas(800, 400)))
	l := e.lienzo
	l.EmpezarRecorte(0)
	trazar(l, nil, pasoL{punto{0.25, 0.25}, 0.5}, pasoL{punto{0.5, 0.5}, 0.5}, pasoL{punto{0.75, 0.75}, 0.5})
	if m := l.Marco; m == nil || !casi(m.X, 0.25) || !casi(m.Y, 0.25) || !casi(m.W, 0.5) || !casi(m.H, 0.5) {
		t.Errorf("recorta %+v", m)
	}
}

func TestLosTextosDelLapizEnTodosLosIdiomas(t *testing.T) {
	if faltan := textosDeLapiz.Faltan(); len(faltan) > 0 {
		t.Error(strings.Join(faltan, "\n"))
	}
}
