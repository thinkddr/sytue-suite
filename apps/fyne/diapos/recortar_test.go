// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// medioFalso es uno de veinte segundos que va por donde le digan.
type medioFalso struct {
	sonidoFalso
	va time.Duration
}

func (m *medioFalso) Buscar(t time.Duration)  { m.va, m.fin = t, false }
func (m *medioFalso) Posicion() time.Duration { return m.va }
func (m *medioFalso) Duracion() time.Duration { return 20 * time.Second }

func (m *medioFalso) hasta(segundos float64) { m.va = enTiempo(segundos); m.avisar() }

func abreFalso(m *medioFalso) AbreMedio {
	return func(ruta string, alCambiar func(), alFotograma func(image.Image)) (Sonido, error) {
		if _, err := os.Stat(ruta); err != nil {
			return nil, err
		}
		m.ruta, m.avisar = ruta, alCambiar
		img := image.NewNRGBA(image.Rect(0, 0, 16, 9))
		for i := range img.Pix {
			img.Pix[i] = 200
		}
		img.SetNRGBA(8, 4, color.NRGBA{R: 255, A: 255})
		alFotograma(img)
		return m, nil
	}
}

const videoDePrueba = "data:video/webm;base64,AAAA"

// TestElTramoEsElDeLaWeb: los mismos vectores que `tramoDe`, y una punta no se come a la otra.
func TestElTramoEsElDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../frontend/packages/office/test/vectores/diapos-medios.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Tramos []struct{ Ini, Fin, Dura, De, A float64 }
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Tramos) == 0 {
		t.Fatal(err)
	}
	for _, x := range v.Tramos {
		if de, a := tramoDe(x.Ini, x.Fin, x.Dura); de != x.De || a != x.A {
			t.Errorf("%+v: %v–%v", x, de, a)
		}
	}
	for _, x := range [][4]float64{{0, 3, 1e9, 3}, {3, 50, 20, 16.9}, {4, 0, 20, 0}} {
		if n := conPunta(x[0], x[1], x[2]); n != x[3] {
			t.Errorf("conPunta(%v) = %v", x, n)
		}
	}
	if s := relojDeMedio(i18n.Locale("es"), 63.24); s != "1:03,2" {
		t.Errorf("el reloj dice %q", s)
	}
	if s := relojDeMedio(i18n.Locale("en"), 599.96); s != "10:00.0" {
		t.Errorf("el reloj dice %q", s)
	}
}

// TestRecortarOyendoElMedio: «Empezar aquí» y «Terminar aquí» cortan por donde va; suena entero,
// y al cerrar se para.
func TestRecortarOyendoElMedio(t *testing.T) {
	e, _, w := montar(t, `{"slides":[{"id":"a","boxes":[{"id":"v","x":10,"y":10,"w":40,"h":20,"kind":"media","html":"","mediaType":"video","src":"`+videoDePrueba+`"}]}]}`)
	m := &medioFalso{}
	e.Lanzar, e.AbrirMedio = func(f func()) { f() }, abreFalso(m)
	e.SeleccionarSolo("v")
	e.abajo = abajoObjeto
	e.recomponer()
	for _, b := range buscar[*editor.BotonPanel](w.Canvas().Content()) {
		if b.AccessibilityLabel() == "Recortar el vídeo o el audio" {
			test.Tap(b)
		}
	}
	d := e.recorte
	if d == nil || !d.dlg.Abierto() || m.suena || d.medio.boton.Rotulo != "Reproducir Vídeo" {
		t.Fatal("el botón del panel abre el diálogo, con el vídeo en pausa")
	}
	test.Tap(d.medio.boton)
	m.hasta(2.5)
	guarda(t, "recortar-oyendo.png", w.Canvas().Capture())
	if !m.suena || d.medio.boton.Rotulo != "Pausar" || d.medio.tiempo.Texto != "0:02,5 / 0:20,0" {
		t.Errorf("suena=%v, el botón dice %q y el tiempo %q", m.suena, d.medio.boton.Rotulo, d.medio.tiempo.Texto)
	}
	test.Tap(d.aqui)
	d.medio.barra.Poner(16)
	if m.va != 16*time.Second {
		t.Errorf("la barra lo lleva a %v", m.va)
	}
	test.Tap(d.hasta)
	c := e.m.Diapos[0].Cajas[0]
	if ini, fin := RecorteDeMedio(c); ini != 2.5 || fin != 4 || c.Src != videoDePrueba || d.tramo.Texto != "De 0:02,5 a 0:16,0" {
		t.Errorf("queda de %v a %v, y dice %q", ini, fin, d.tramo.Texto)
	}
	m.hasta(18) // para buscar por dónde cortar se oye también lo quitado
	if !m.suena || m.va != 18*time.Second {
		t.Error("al recortar no se oye entero")
	}
	d.dlg.Cerrar()
	if !m.cierra {
		t.Error("al cerrar el diálogo sigue sonando")
	}
	e.Deshacer(false)
	e.Deshacer(false)
	if c := e.m.Diapos[0].Cajas[0]; c.QuitaInicio != nil || c.QuitaFin != nil {
		t.Error("deshacer no quita el recorte")
	}

	// Uno que no se sabe leer lo dice, y los segundos siguen en el panel.
	e.AbrirMedio = func(string, func(), func(image.Image)) (Sonido, error) { return nil, model.ErrNotFound }
	e.AbrirRecorte()
	if ps := buscar[*ui.Parrafo](e.recorte.dlg.Cuerpo); len(ps) != 1 || !strings.Contains(ps[0].AccessibilityLabel(), "Aquí no se puede reproducir") {
		t.Errorf("sin poder leerlo no lo dice: %v", ps)
	}
	guarda(t, "recortar-no-suena.png", w.Canvas().Capture())
}

// TestEnUnTelefonoElMedioRespetaElRecorte: empieza y para donde toca, no deja irse a lo quitado, y
// mientras suena la presentación está tapada.
func TestEnUnTelefonoElMedioRespetaElRecorte(t *testing.T) {
	p, w := presentando(t, `{"slides":[{"id":"a","boxes":[]}]}`)
	c := Caja{ID: "v", Tipo: "media", TipoMedio: "video", Alt: "La fábrica", Src: videoDePrueba, QuitaInicio: puntero(3.0), QuitaFin: puntero(5.0)}
	m := &medioFalso{}
	p.verMedio(c, i18n.Locale("es"), abreFalso(m), func(f func()) { f() })
	if !m.suena || m.va != 3*time.Second || !p.tapada() {
		t.Fatalf("suena=%v desde %v", m.suena, m.va)
	}
	m.hasta(1)
	if m.va != 3*time.Second {
		t.Errorf("se deja ir a lo quitado: %v", m.va)
	}
	m.hasta(9)
	guarda(t, "medio-en-telefono.png", w.Canvas().Capture())
	m.hasta(15.02)
	if m.suena {
		t.Error("no para donde toca")
	}
	r := buscar[*reproductorMedio](p.medio.Cuerpo)[0]
	if r.tiempo.Texto != "0:12,0 / 0:12,0" {
		t.Errorf("el tiempo es el de lo que queda: %q", r.tiempo.Texto)
	}
	test.Tap(r.boton)
	if !m.suena || m.va != 3*time.Second {
		t.Error("al final, reproducir es volver a empezar")
	}
	r.bucle = true
	m.hasta(15)
	if !m.suena || m.va != 3*time.Second {
		t.Error("en bucle no vuelve al principio del trozo")
	}
	p.medio.Cerrar()
	if !m.cierra || p.tapada() {
		t.Error("al cerrarlo se para y se vuelve a la diapositiva")
	}
}

// TestUnMedioEnlazadoVaDeDondeADondeToca: en un teléfono lo abre el navegador.
func TestUnMedioEnlazadoVaDeDondeADondeToca(t *testing.T) {
	const a = "https://example.eu/a.mp4"
	for _, x := range []struct {
		src, quiero string
		ini, fin    *float64
		dura        time.Duration
	}{
		{a + "?x=1", a + "?x=1#t=2.5", puntero(2.5), nil, 0},
		{a, a, nil, nil, 0},
		{a + "#t=9", a + "#t=9", puntero(2.5), nil, 0},
		{a, a + "#t=2.5,17", puntero(2.5), puntero(3.0), 20 * time.Second},
		{a, a + "#t=0,17", nil, puntero(3.0), 20 * time.Second},
		{a, a + "#t=2.5", puntero(2.5), puntero(3.0), 0},              // no se sabe cuánto dura
		{a, a, puntero(2.5), puntero(3.0), 5 * time.Second},           // no queda nada: entero
		{a, a + "#t=2.5", puntero(2.5), nil, 20 * time.Second},        // hasta el final
		{a + "#t=9", a + "#t=9", nil, puntero(3.0), 20 * time.Second}, // el enlace ya lo dice
	} {
		u, err := url.Parse(x.src)
		if err != nil {
			t.Fatal(err)
		}
		if got := conTramo(Caja{QuitaInicio: x.ini, QuitaFin: x.fin}, u, x.dura).String(); got != x.quiero {
			t.Errorf("%s: %s", x.quiero, got)
		}
	}
}

// TestElReproductorDeLaSuiteAbreUnMedio: el de verdad, con un WAV corto por el descodificador del
// sistema o, si no lo hay, sin él.
func TestElReproductorDeLaSuiteAbreUnMedio(t *testing.T) {
	src := "data:audio/wav;base64," + base64.StdEncoding.EncodeToString(unWAV(t, 400).Data)
	s, err := abrirCaja(Caja{Tipo: "media", Src: src}, abrirMedio, func() {}, func(image.Image) {})
	if err != nil {
		t.Skip("aquí no hay descodificador del sistema:", err)
	}
	defer s.Cerrar()
	time.Sleep(100 * time.Millisecond)
	if d := s.Duracion(); d < 390*time.Millisecond || d > 410*time.Millisecond || s.Terminado() || s.Posicion() != 0 {
		t.Errorf("dura %v, terminado=%v, en %v", d, s.Terminado(), s.Posicion())
	}
	if _, err := abrirCaja(Caja{Tipo: "media", Src: "https://example.eu/a.mp3"}, abrirMedio, nil, nil); err == nil {
		t.Error("uno enlazado no se baja")
	}
}
