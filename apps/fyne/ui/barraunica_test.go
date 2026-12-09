// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// LA BARRA ÚNICA DEL TELÉFONO, como la web (TopBar.tsx con `movil` y BarraMovil.tsx):
// por debajo de 768 la barra móvil del armazón sube a la barra de la suite —una sola
// barra, no dos apiladas— y la suite se pliega tras la entrada de la derecha, el avatar
// de la cuenta. Al tocarla se despliega con un ✕ delante; desde 768 nada cambia.
//
// VISTO EN ROJO: con `unica` siempre a false en el montaje (la barra móvil vuelve a ir
// debajo, a 60 de alto, y falla «una sola barra»), y con el `AlPulsar` de la cuenta sin
// el desvío a `desplegar` (el primer toque abría el menú de cuenta y falla «despliega»).
func TestLaBarraUnicaDelTelefono(t *testing.T) {
	defer TactilDePrueba(true)()
	a := NuevoArmazon(contenidoDePrueba())
	a.Menu, a.Titulo = NuevoLateral("Menú", nil), "Bandeja"
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Mail)
	t.Cleanup(parar)
	w := test.NewWindow(b.Montar(a))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 700))

	// La barra de la suite muestra directamente buscador, avisos y cuenta (sin ✕ ni cara
	// plegada), y la barra móvil del armazón va justo debajo con el ☰ y el título.
	nav := a.barra
	if nav == nil || nav.enSuite || nav.Position() != fyne.NewPos(0, 0) {
		t.Fatalf("la barra móvil del armazón no va separada: enSuite=%v pos=%v", nav != nil && nav.enSuite, nav.Position())
	}
	if a.Position().Y != AltoBarraSuite() {
		t.Errorf("el armazón empieza en y=%v y la barra de la suite mide %v", a.Position().Y, AltoBarraSuite())
	}
	if b.cerrarSuite.Visible() || b.marca.Visible() || !b.buscador.campo.Visible() ||
		!b.avisos.boton.Visible() || !b.cuenta.boton.Visible() {
		t.Fatalf("en móvil la barra de la suite debe mostrar buscador, campana y cuenta sin ✕: ✕=%v marca=%v buscador=%v campana=%v cuenta=%v",
			b.cerrarSuite.Visible(), b.marca.Visible(), b.buscador.campo.Visible(), b.avisos.boton.Visible(), b.cuenta.boton.Visible())
	}
	if b.cuenta.boton.entrada {
		t.Error("el avatar en móvil ya no debe ser entrada a una cara plegada")
	}
	if b.buscador.campo.Position().X != canalonBarraUnica {
		t.Errorf("en app suelta el buscador empieza en %v y debería ir en el canalón %v", b.buscador.campo.Position().X, canalonBarraUnica)
	}

	// Desde 768, la barra de siempre y la móvil escondida.
	w.Resize(fyne.NewSize(1280, 800))
	if nav.Visible() || !b.marca.Visible() || b.cerrarSuite.Visible() || b.tituloApp.Visible() {
		t.Errorf("en ancho nada cambia: móvil=%v marca=%v ✕=%v título=%v",
			nav.Visible(), b.marca.Visible(), b.cerrarSuite.Visible(), b.tituloApp.Visible())
	}
}

// Sin armazón con barra (el Hub, los editores), la barra de la suite también muestra
// directamente buscador, campana y cuenta, sin ✕ ni título plegado.
func TestLaBarraUnicaSinBarraDeAppLlevaElProducto(t *testing.T) {
	defer TactilDePrueba(true)()
	b, parar := BarraSuiteDePrueba(traductorEs(t), iconos.Mail)
	t.Cleanup(parar)
	w := test.NewWindow(b.Montar(contenidoDePrueba()))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 700))
	if b.tituloApp.Visible() || b.cerrarSuite.Visible() || !b.buscador.campo.Visible() || !b.cuenta.boton.Visible() {
		t.Errorf("en móvil sin barra de app debe verse directamente el buscador y la cuenta sin ✕: título=%v ✕=%v buscador=%v cuenta=%v",
			b.tituloApp.Visible(), b.cerrarSuite.Visible(), b.buscador.campo.Visible(), b.cuenta.boton.Visible())
	}
}

// En Fyne NO hay selector de aplicaciones (dueño, 2026-11-07: «el app switcher NO debe
// existir en las apps Fyne, solo en web»): la marca de la barra es la cara del
// producto y no se pulsa ni despliega nada, en ninguna de las caras ni a ningún ancho.
func TestFyneNoTieneSelectorDeApps(t *testing.T) {
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Mail)
	t.Cleanup(parar)
	var o fyne.CanvasObject = b.marca
	if _, es := o.(fyne.Tappable); es {
		t.Error("la marca de la barra se puede pulsar: sería un selector de apps")
	}
	for _, obj := range test.WidgetRenderer(b).Objects() {
		if _, es := obj.(fyne.Tappable); es && obj != fyne.CanvasObject(b.cuenta.boton) &&
			obj != fyne.CanvasObject(b.avisos.boton) && obj != fyne.CanvasObject(b.cerrarSuite) &&
			obj != fyne.CanvasObject(b.buscador.limpiar) && obj != fyne.CanvasObject(b.buscador.campo) {
			t.Errorf("la barra monta un pulsable que no es buscador, campana, cuenta ni ✕: %T", obj)
		}
	}
}

// NINGUNA FRANJA CLARA entre la barra única y el contenido (dueño, 2026-11-07: «evita al
// 100 % franjas blancas que queden feas»; el precedente es la de 44 px que la web tuvo
// entre la topbar y el cajón). En Marco y en Carril, en claro y en oscuro, con la hoja y
// con el cajón abierto: bajo la barra, en los dos bordes y en el centro, cada píxel claro
// tiene que ser el de la barra o el de lo que sigue debajo (la hoja, el contenido).
//
// VISTO EN ROJO separando 12 px el contenido de la barra móvil del armazón: sale la banda
// del fondo de la página entre la barra de color y el contenido, en Carril claro.
func TestLaBarraUnicaNoDejaFranjasClaras(t *testing.T) {
	defer TactilDePrueba(true)()
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirForma("") })
	for _, forma := range []string{"marco", "carril"} {
		for _, modo := range []string{"claro", "oscuro"} {
			tema.ElegirForma(forma)
			tema.Elegir(modo)
			for _, cajon := range []bool{false, true} {
				a := NuevoArmazon(contenidoDePrueba())
				a.Menu, a.Titulo, a.CajonAbierto = NuevoLateral("Menú", nil), "Bandeja", cajon
				b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Mail)
				w := test.NewWindow(b.Montar(a))
				w.SetPadded(false)
				w.Resize(fyne.NewSize(390, 500))
				img := w.Canvas().Capture()
				k := float32(img.Bounds().Dx()) / 390
				alto := AltoBarraSuite()
				for _, x := range []float32{2, 195, 387} {
					barra := px(img, int(x*k), int((alto-3)*k))
					debajo := px(img, int(x*k), int((alto+40)*k))
					for _, dy := range []float32{1, 5, 10, 15} {
						p := px(img, int(x*k), int((alto+dy)*k))
						if luminancia(p) < 0.72 || cercaDe(p, barra, 14) || cercaDe(p, debajo, 14) {
							continue
						}
						t.Errorf("%s/%s cajón=%v: banda clara en (%v,%v) %v entre la barra %v y lo de debajo %v",
							forma, modo, cajon, x, alto+dy, p, barra, debajo)
						break
					}
				}
				w.Close()
				parar()
			}
		}
	}
}

// traductorEs es el catálogo común en castellano: con él, «Correo» saldría si alguien
// volviera a traducir el nombre de marca.
func traductorEs(t *testing.T) *i18n.Translator {
	t.Helper()
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// La app que llega DESPUÉS de montar la barra (las de registros esperan a saber si van
// por la API o por Matrix, y Calendar se monta entonces dentro de su hueco) también va
// en la barra única: el montaje no vuelve a colocarse solo al cambiar lo de dentro, y la
// barra de la app se quedaba debajo de la de la suite, dos barras apiladas.
//
// VISTO EN ROJO sin el aviso de `prepararBarraMovil` al montaje: la móvil queda en y=60.
func TestLaBarraUnicaConLaAppMontadaDespues(t *testing.T) {
	defer TactilDePrueba(true)()
	hueco := container.NewStack(NuevoVacio("Cargando", ""))
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Calendar)
	t.Cleanup(parar)
	w := test.NewWindow(b.Montar(container.NewStack(hueco)))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 700))
	if b.barraApp {
		t.Fatal("sin armazón no hay barra de app")
	}

	a := NuevoArmazon(contenidoDePrueba())
	a.Menu, a.Titulo = NuevoLateral("Menú", nil), "Septiembre"
	hueco.Objects = []fyne.CanvasObject{a}
	hueco.Refresh()
	fyne.DoAndWait(func() {})

	nav := a.barra
	d := fyne.CurrentApp().Driver()
	if nav == nil || nav.enSuite || b.barraApp || d.AbsolutePositionForObject(nav).Y != AltoBarraSuite() {
		t.Fatalf("la app montada después debe ir bajo la barra de la suite: enSuite=%v barraApp=%v y=%v",
			nav != nil && nav.enSuite, b.barraApp, d.AbsolutePositionForObject(nav).Y)
	}
}

func TestLaBarraUnicaSeDeshaceAlQuitarLaApp(t *testing.T) {
	defer TactilDePrueba(true)()
	a := NuevoArmazon(contenidoDePrueba())
	a.Menu, a.Titulo = NuevoLateral("Menú", nil), "Septiembre"
	hueco := container.NewStack(a)
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Calendar)
	t.Cleanup(parar)
	w := test.NewWindow(b.Montar(container.NewStack(hueco)))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 700))

	aviso := NuevoVacio("Cargando", "")
	hueco.Objects = []fyne.CanvasObject{aviso}
	hueco.Refresh()
	RecolocarBarraSuite(hueco)
	fyne.DoAndWait(func() {})
	d := fyne.CurrentApp().Driver()
	if b.barraApp || b.tituloApp.Visible() || !b.buscador.campo.Visible() || d.AbsolutePositionForObject(hueco).Y != AltoBarraSuite() {
		t.Fatalf("sin app con barra: barraApp=%v título=%v buscador=%v y=%v",
			b.barraApp, b.tituloApp.Visible(), b.buscador.campo.Visible(), d.AbsolutePositionForObject(hueco).Y)
	}
}
