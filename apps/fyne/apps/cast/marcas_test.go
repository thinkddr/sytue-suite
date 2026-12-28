// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestCapitulosComoEnLaWeb: los casos de `capitulosDe` en lib/marcas.test.ts.
func TestCapitulosComoEnLaWeb(t *testing.T) {
	s := time.Second
	d := "Charla de octubre.\n\n0:00 Presentación\n- 1:30 – Demo\n(12:05) Preguntas\nGracias."
	want := []Capitulo{{0, "Presentación"}, {90 * s, "Demo"}, {725 * s, "Preguntas"}}
	if got := CapitulosDe(d); !reflect.DeepEqual(got, want) {
		t.Errorf("capítulos = %+v, want %+v", got, want)
	}
	for _, malo := range []string{
		"0:10 Uno\n1:00 Dos",
		"0:00 Solo",
		"0:00 Uno\n2:00 Dos\n1:00 Tres",
		"Quedamos a las 0:00 y a las 1:00",
	} {
		if got := CapitulosDe(malo); got != nil {
			t.Errorf("%q no es un índice y dio %+v", malo, got)
		}
	}
}

// TestMarcasComoEnLaWeb: los casos de `trozosDe` en lib/marcas.test.ts.
func TestMarcasComoEnLaWeb(t *testing.T) {
	s := time.Second
	for texto, want := range map[string][]MarcaDeTiempo{
		"Mira el 1:23 y luego 1:02:03.": {{8, 12, 83 * s}, {21, 28, 3723 * s}},
		"a las 1:75":                    nil,
		"1:60:00":                       nil,
		"v2:30:15:00":                   nil,
		"":                              nil,
	} {
		if got := MarcasDe(texto); !slices.Equal(got, want) {
			t.Errorf("MarcasDe(%q) = %v, want %v", texto, got, want)
		}
	}
}

// TestInicioDeEnlaceComoEnLaWeb: los casos de `inicioDeUrl`.
func TestInicioDeEnlaceComoEnLaWeb(t *testing.T) {
	for valor, want := range map[string]int{
		"83": 83, "83s": 83, "1m23s": 83, "1h2m3s": 3723, "1:23": 83,
		"": 0, "0": 0, "abc": 0, "-5": 0, "1:75": 0,
	} {
		got, ok := InicioDeEnlace(valor)
		if got != time.Duration(want)*time.Second || ok != (want > 0) {
			t.Errorf("InicioDeEnlace(%q) = %v, %v; want %d s", valor, got, ok, want)
		}
	}
}

// TestLasMarcasDelTextoLlevanAlli: «a partir del 1:30» se pulsa dentro de la descripción y
// de un comentario, dice adónde lleva y pide ese minuto (ConMarcas.tsx). En directo es texto.
func TestLasMarcasDelTextoLlevanAlli(t *testing.T) {
	test.NewTempApp(t)
	v := vistaDePrueba(t, tema.Claro)
	var saltos []time.Duration
	vid := servicioCompleto().mios[0]
	vid.Description = "Lo bueno empieza en el 1:30 y dura poco."
	d := Ver{
		Video:      vid,
		AlCapitulo: func(ms int64) { saltos = append(saltos, time.Duration(ms)*time.Millisecond) },
		Comentarios: Comentarios{
			Campo: ui.NuevaEntrada(""),
			Lista: []api.CastComment{{ID: "k1", Author: api.CastAuthor{Name: "Marta Ruiz"}, Body: "Lo del 0:12 no se oye", CreatedAt: ahoraFijo}},
			AlIr:  func(en time.Duration) { saltos = append(saltos, en) },
		},
	}
	marcas := func(d Ver) map[string]*ui.Enlace {
		o := PantallaVer(v, d)
		o.Resize(fyne.NewSize(900, 2000))
		out := map[string]*ui.Enlace{}
		recorrer(o, func(o fyne.CanvasObject) {
			if e, ok := o.(*ui.Enlace); ok && len(MarcasDe(e.Texto)) == 1 {
				out[e.Texto] = e
			}
		})
		return out
	}
	m := marcas(d)
	if len(m) != 2 || m["1:30"] == nil || m["0:12"] == nil {
		t.Fatalf("se pulsan %v; quiero 1:30 y 0:12", m)
	}
	if got, want := m["1:30"].AccessibilityLabel(), v.Traduce("watch.jumpTo", i18n.Vars{"time": "1:30"}); got != want {
		t.Errorf("se llama %q; quiero %q", got, want)
	}
	test.Tap(m["1:30"])
	test.Tap(m["0:12"])
	if !slices.Equal(saltos, []time.Duration{90 * time.Second, 12 * time.Second}) {
		t.Errorf("piden %v", saltos)
	}
	d.Video.Status, d.Comentarios.AlIr = api.CastStatusLive, nil
	if n := len(marcas(d)); n != 0 {
		t.Errorf("en directo no hay adónde ir, y se pulsan %d", n)
	}
}

// TestElEnlaceConMinutoEmpiezaAlli: el «?t=» manda sobre lo recordado, ofrece volver al
// principio y, si se pasa del final, no cuenta.
func TestElEnlaceConMinutoEmpiezaAlli(t *testing.T) {
	a, _, vaciar, _, _ := verConMemoria(t)
	for _, c := range []struct {
		t    string
		want time.Duration
	}{{"1", time.Second}, {"90", 0}} {
		viejo := a.reproductor
		u, _ := url.Parse("https://cast.sytue.eu/cast/watch/v01?t=" + c.t)
		if !a.AbrirEnlace(u) {
			t.Fatal("no entiende el enlace")
		}
		vaciar("el vídeo", func() bool { return a.reproductor != nil && a.reproductor != viejo })
		if got := a.reproductor.Posicion(); got != c.want || (a.visor.AlDesdeInicio != nil) != (c.want > 0) {
			t.Errorf("con t=%s empieza en %v, y ofrece el principio: %v", c.t, got, a.visor.AlDesdeInicio != nil)
		}
	}
	a.AbrirVideo("v01")
	if a.ver.inicio != 0 {
		t.Error("el minuto de un enlace se queda para el vídeo siguiente")
	}
}

func TestEnlaceEnUnMomento(t *testing.T) {
	for _, c := range []struct {
		enlace string
		en     time.Duration
		want   string
	}{
		{"https://x.eu/cast/watch/v1", 83900 * time.Millisecond, "https://x.eu/cast/watch/v1?t=83"},
		{"https://x.eu/cast/watch/v1?t=5", 0, "https://x.eu/cast/watch/v1"},
		{"/cast/watch/v1?a=1&t=5", 90 * time.Second, "/cast/watch/v1?a=1&t=90"},
	} {
		if got := EnlaceEn(c.enlace, c.en); got != c.want {
			t.Errorf("EnlaceEn(%q, %v) = %q, want %q", c.enlace, c.en, got, c.want)
		}
	}
}

// TestTeclasQueLlevanAUnSitio: los casos de `destinoDeTecla` de la web.
func TestTeclasQueLlevanAUnSitio(t *testing.T) {
	s := time.Second
	for _, c := range []struct {
		k        fyne.KeyName
		pos, dur time.Duration
		want     time.Duration
		ok       bool
	}{
		{fyne.KeyJ, 30 * s, 100 * s, 20 * s, true},
		{fyne.KeyL, 95 * s, 100 * s, 100 * s, true},
		{fyne.KeyJ, 4 * s, 100 * s, 0, true},
		{fyne.KeyHome, 50 * s, 100 * s, 0, true},
		{fyne.KeyEnd, 50 * s, 100 * s, 100 * s, true},
		{fyne.Key0, 50 * s, 100 * s, 0, true},
		{fyne.Key7, 0, 200 * s, 140 * s, true},
		{fyne.KeyX, 0, 100 * s, 0, false},
		{fyne.Key5, 0, 0, 0, false},
	} {
		got, ok := DestinoDeTecla(c.k, c.pos, c.dur)
		if got != c.want || ok != c.ok {
			t.Errorf("DestinoDeTecla(%s, %v, %v) = %v, %v; want %v, %v", c.k, c.pos, c.dur, got, ok, c.want, c.ok)
		}
	}
}

// TestLosCapitulosDeLaDescripcionLlevanAlli: «Capítulos» bajo la descripción, cada uno
// como fila pulsable con su marca y suelo táctil de 44 px, y pulsarlo pide el salto
// (Capitulos de ConMarcas.tsx). En directo no.
func TestLosCapitulosDeLaDescripcionLlevanAlli(t *testing.T) {
	test.NewTempApp(t)
	v := vistaDePrueba(t, tema.Claro)
	var saltos []int64
	vid := servicioCompleto().mios[0]
	vid.Description = "Orden del día:\n0:00 Presentación\n1:30 Demo"
	d := Ver{Video: vid, AlCapitulo: func(ms int64) { saltos = append(saltos, ms) }, Comentarios: Comentarios{Campo: ui.NuevaEntrada("")}}
	capitulos := func(d Ver) []*ui.FilaPulsable {
		var out []*ui.FilaPulsable
		recorrer(PantallaVer(v, d), func(o fyne.CanvasObject) {
			if f, ok := o.(*ui.FilaPulsable); ok && strings.Contains(f.AccessibilityLabel(), " · ") {
				out = append(out, f)
			}
		})
		return out
	}
	filas := capitulos(d)
	if len(filas) != 2 || filas[1].AccessibilityLabel() != "1:30 · Demo" {
		t.Fatalf("capítulos = %d, el segundo %q", len(filas), func() string {
			if len(filas) > 1 {
				return filas[1].AccessibilityLabel()
			}
			return ""
		}())
	}
	test.Tap(filas[1])
	if len(saltos) != 1 || saltos[0] != 90000 {
		t.Errorf("el capítulo pidió %v", saltos)
	}
	d.Video.Status = api.CastStatusLive
	if n := len(capitulos(d)); n != 0 {
		t.Errorf("un directo no tiene a qué capítulo ir, y salen %d", n)
	}
}

// TestCompartirDesdeUnMomento: con el vídeo empezado, «Empezar en 1:23» pone el «?t=»
// en el enlace que se copia, como la casilla de ShareDialog.tsx.
func TestCompartirDesdeUnMomento(t *testing.T) {
	s := servicioCompleto()
	a, _ := appDePrueba(t, s, true)
	a.AbrirVideo("v01")
	a.abrirCompartir()
	if d := a.datosCompartir(); d.AlEnMomento != nil {
		t.Fatal("sin haber empezado no hay «Empezar en…»")
	}
	a.ver.momento = 83 * time.Second
	var casilla *ui.Eleccion
	recorrer(CuerpoCompartir(a.v, a.datosCompartir()), func(o fyne.CanvasObject) {
		if c, ok := o.(*ui.Eleccion); ok && c.Etiqueta == a.v.Traduce("share.startAt", i18n.Vars{"time": "1:23"}) {
			casilla = c
		}
	})
	if casilla == nil {
		t.Fatal("no hay «Empezar en 1:23»")
	}
	casilla.AlCambiar(true)
	if d := a.datosCompartir(); d.AlCompartir != nil {
		t.Error("sin menú del sistema se ofrece «Compartir…»")
	}
	hay := ui.PuedeCompartir
	ui.PuedeCompartir = func() bool { return true }
	defer func() { ui.PuedeCompartir = hay }()
	compartir := 0
	recorrer(CuerpoCompartir(a.v, a.datosCompartir()), func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.Boton); ok && b.Texto == a.v.Traduce("shell.os.share") {
			compartir++
		}
	})
	if d := a.datosCompartir(); compartir != 1 || d.AlCompartir() != "https://cast.sytue.eu/cast/watch/v01?t=83" {
		t.Errorf("«Compartir…» sale %d veces y lleva %q", compartir, d.AlCompartir())
	}
	a.copiarEnlace()
	if got := fyne.CurrentApp().Clipboard().Content(); got != "https://cast.sytue.eu/cast/watch/v01?t=83" {
		t.Errorf("el enlace es %q", got)
	}
}
