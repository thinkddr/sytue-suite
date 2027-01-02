// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

var (
	principal = Rect{X: 0, Y: 25, Ancho: 1440, Alto: 875, Escala: 1}
	aLaDcha   = Rect{X: 1440, Y: 0, Ancho: 2560, Alto: 1400, Escala: 1}
)

// entera dice si la ventana, con su título, cae toda dentro del monitor.
func entera(m Marco, r Rect) bool {
	tit := r.pixeles(altoTitulo)
	return m.X >= r.X && m.Y-tit >= r.Y && m.X+r.pixeles(m.Ancho) <= r.X+r.Ancho && m.Y+r.pixeles(m.Alto) <= r.Y+r.Alto
}

// VISTO EN ROJO (24-12-2026) devolviendo lo guardado sin mirar los monitores («la ventana
// se abre fuera de la vista») y sin recortar al que es más pequeño.
func TestLaVentanaNuncaSeAbreFueraDeLaVista(t *testing.T) {
	enElSegundo := Marco{X: 2000, Y: 200, Situada: true, Ancho: 1200, Alto: 800}
	for nombre, c := range map[string]struct {
		guardada  Marco
		monitores []Rect
		en        Rect
	}{
		"el segundo monitor ya no está":        {enElSegundo, []Rect{principal}, principal},
		"el monitor es ahora más pequeño":      {Marco{X: 1440, Y: 40, Situada: true, Ancho: 2560, Alto: 1360}, []Rect{principal}, principal},
		"el título quedó encima del borde":     {Marco{X: 100, Y: 10, Situada: true, Ancho: 800, Alto: 500}, []Rect{principal}, principal},
		"solo asoma una esquina":               {Marco{X: 1400, Y: 100, Situada: true, Ancho: 800, Alto: 500}, []Rect{principal}, principal},
		"un monitor a la izquierda, y no está": {Marco{X: -1900, Y: 100, Situada: true, Ancho: 1000, Alto: 700}, []Rect{principal, aLaDcha}, principal},
	} {
		m, ok := colocar(c.guardada, c.monitores)
		if !ok || !m.Situada {
			t.Errorf("%s: se ha perdido lo guardado (%+v, %v)", nombre, m, ok)
			continue
		}
		if !entera(m, c.en) {
			t.Errorf("%s: la ventana se abre fuera de la vista o sin su título: %+v en %+v", nombre, m, c.en)
		}
	}
}

// VISTO EN ROJO metiendo siempre la ventana entera en un monitor: la que la persona dejó
// a medias entre dos, o colgando por un lado, cambiaba de sitio sola.
func TestLaVentanaQueSePuedeCogerSeQuedaDondeEstaba(t *testing.T) {
	for nombre, g := range map[string]Marco{
		"entera":                  {X: 100, Y: 80, Situada: true, Ancho: 1000, Alto: 700},
		"entre los dos":           {X: 1200, Y: 100, Situada: true, Ancho: 900, Alto: 700},
		"colgando por la derecha": {X: 3600, Y: 100, Situada: true, Ancho: 900, Alto: 700},
		"colgando por abajo":      {X: 100, Y: 600, Situada: true, Ancho: 900, Alto: 700},
		"maximizada":              {X: 100, Y: 80, Situada: true, Ancho: 1000, Alto: 700, Maximizada: true},
	} {
		if m, ok := colocar(g, []Rect{principal, aLaDcha}); !ok || m != g {
			t.Errorf("%s: estaba en %+v y se abre en %+v (%v)", nombre, g, m, ok)
		}
	}
}

// VISTO EN ROJO (26-12-2026) sin `conVuelta`. En un Mac con la pantalla de 1024×768, la
// ventana de 1280×800 salía recortada a toda la pantalla y macOS la daba por maximizada: el
// doble clic en la barra de título la encogía 20 puntos en vez de maximizarla.
func TestLaQueLlenaLaPantallaTieneTamanoAlQueVolver(t *testing.T) {
	pequena := Rect{X: 0, Y: 30, Ancho: 1024, Alto: 677, Escala: 1}
	fabrica := fyne.NewSize(1280, 800)
	guardada := func(m Marco, r Rect) Marco {
		m, ok := colocar(m, []Rect{r})
		if !ok {
			t.Fatalf("no vale lo guardado: %+v", m)
		}
		return conVuelta(m, []Rect{r})
	}
	for nombre, c := range map[string]struct {
		m  Marco
		en Rect
	}{
		"la primera vez, y no cabe":           {deFabrica(fabrica, []Rect{pequena}), pequena},
		"guardada ya con los 20 puntos menos": {guardada(Marco{X: 0, Y: 63, Situada: true, Ancho: 1004, Alto: 625}, pequena), pequena},
		"guardada en un monitor más grande":   {guardada(Marco{X: 100, Y: 100, Situada: true, Ancho: 2200, Alto: 1200}, principal), principal},
		"maximizada, y debajo igual de grande": {
			guardada(Marco{X: 0, Y: 65, Situada: true, Ancho: 1440, Alto: 835, Maximizada: true}, principal), principal,
		},
	} {
		if !c.m.Maximizada {
			t.Errorf("%s: llena la pantalla y no se abre maximizada: %+v", nombre, c.m)
		}
		if ancho, alto := c.en.unidades(); c.m.Ancho > ancho*0.9 || c.m.Alto > alto*0.9 {
			t.Errorf("%s: al restaurarla se queda casi igual: %+v en %+v", nombre, c.m, c.en)
		}
		if c.m.Situada && !entera(c.m, c.en) {
			t.Errorf("%s: al restaurarla se sale de la pantalla: %+v en %+v", nombre, c.m, c.en)
		}
	}

	// La que deja sitio se abre como siempre, y la que la persona hizo solo ancha también.
	if m := deFabrica(fabrica, []Rect{aLaDcha}); m != (Marco{Ancho: 1280, Alto: 800}) {
		t.Errorf("cabe de sobra y se abre en %+v", m)
	}
	ancha := Marco{X: 0, Y: 100, Situada: true, Ancho: 1440, Alto: 500}
	if m := guardada(ancha, principal); m != ancha {
		t.Errorf("la dejó en %+v y se abre en %+v", ancha, m)
	}
	if m := deFabrica(fabrica, nil); m != (Marco{Ancho: 1280, Alto: 800}) {
		t.Errorf("sin saber qué monitores hay se abre en %+v", m)
	}
}

func TestLoQueNoSeSabeDeUnaVentana(t *testing.T) {
	if m, ok := colocar(Marco{}, []Rect{principal}); ok {
		t.Errorf("sin nada guardado se coloca en %+v en vez de salir como siempre", m)
	}
	if m, ok := colocar(Marco{Ancho: 3, Alto: 2}, []Rect{principal}); ok {
		t.Errorf("un tamaño imposible se da por bueno: %+v", m)
	}
	// Wayland no dice dónde está la ventana: se recuerda el tamaño y el sitio lo pone él.
	if m, ok := colocar(Marco{Ancho: 900, Alto: 600}, []Rect{principal}); !ok || m.Situada || m.Ancho != 900 {
		t.Errorf("sin posición guardada sale %+v (%v)", m, ok)
	}
	// Sin monitores que preguntar, tampoco se inventa el sitio.
	if m, ok := colocar(Marco{X: 9000, Y: 9000, Situada: true, Ancho: 900, Alto: 600}, nil); !ok || m.Situada {
		t.Errorf("sin saber qué monitores hay se coloca en %+v (%v)", m, ok)
	}
}

func TestDeUnaVentanaMaximizadaSeGuardaElTamanoDeAntes(t *testing.T) {
	antes := Marco{X: 10, Y: 60, Situada: true, Ancho: 900, Alto: 600}
	queda := quedaAsi(antes, Marco{X: 0, Y: 25, Situada: true, Ancho: 1440, Alto: 850, Maximizada: true}, nil)
	if queda.Ancho != 900 || queda.X != 10 || !queda.Maximizada {
		t.Errorf("al restaurarla se quedaría en %+v; quería la de antes, maximizada", queda)
	}
	if queda = quedaAsi(queda, antes, []Rect{principal}); queda.Maximizada {
		t.Error("ya no está maximizada y se guarda que sí")
	}
}

// VISTO EN ROJO (27-12-2026) mirando solo `Maximizada`. Medido en un Mac de 1920×1080 con el
// doble clic en «Rellenar»: la ventana quedaba a 1904×966 sin estar maximizada, se guardaba
// ese tamaño como el suyo y, al volver a abrirla, el doble clic ya no hacía nada.
func TestLaVentanaRellenadaNoSeGuardaComoSuTamano(t *testing.T) {
	pantalla := []Rect{{X: 0, Y: 25, Ancho: 1920, Alto: 982, Escala: 1}}
	antes := Marco{X: 320, Y: 92, Situada: true, Ancho: 1280, Alto: 800}
	quiero := antes
	quiero.Maximizada = true
	if queda := quedaAsi(antes, Marco{X: 8, Y: 61, Situada: true, Ancho: 1904, Alto: 938}, pantalla); queda != quiero {
		t.Errorf("rellenada se guarda %+v; quería %+v", queda, quiero)
	}
	mitad := Marco{X: 8, Y: 61, Situada: true, Ancho: 948, Alto: 938}
	if queda := quedaAsi(antes, mitad, pantalla); queda != mitad {
		t.Errorf("a media pantalla se guarda %+v; quería %+v", queda, mitad)
	}
}

// VISTO EN ROJO quitando de PorDefecto la comprobación de `repuesta`: el tamaño de Mail
// pisaba el que había elegido la persona.
func TestRecordarAbreComoLaDejoLaPersona(t *testing.T) {
	a := test.NewTempApp(t)
	porDefecto := fyne.NewSize(1280, 800)

	nueva := test.NewTempWindow(t, nil)
	Recordar(nueva, "nueva", porDefecto)
	if got := nueva.Canvas().Size(); got != porDefecto {
		t.Errorf("sin nada guardado se abre a %v, y no a %v", got, porDefecto)
	}
	PorDefecto(nueva, fyne.NewSize(1280, 744))
	if got := nueva.Canvas().Size(); got.Height != 744 {
		t.Errorf("la sección pide 744 de alto y la ventana sale a %v", got)
	}

	a.Preferences().SetString("ventana_usada", `{"ancho":700,"alto":500}`)
	usada := test.NewTempWindow(t, nil)
	Recordar(usada, "usada", porDefecto)
	PorDefecto(usada, fyne.NewSize(1280, 744))
	if got := usada.Canvas().Size(); got != fyne.NewSize(700, 500) {
		t.Errorf("la persona la dejó a 700x500 y se abre a %v", got)
	}

	a.Preferences().SetString("ventana_rota", `{"ancho":`)
	rota := test.NewTempWindow(t, nil)
	Recordar(rota, "rota", porDefecto)
	if got := rota.Canvas().Size(); got != porDefecto {
		t.Errorf("con una preferencia rota se abre a %v", got)
	}

	Cerrada(usada)
	if recordadas[usada] != nil {
		t.Error("una ventana cerrada se sigue recordando: no se soltaría nunca")
	}
	Cerrada(nueva)
	Cerrada(rota)
}
