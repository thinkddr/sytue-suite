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

	// Con la cabecera móvil limpia (estilos modernized, por defecto en <768), el armazón
	// arranca en y=0 con su BarraMovil circular de 56 dp arriba y la BarraSuite superpone
	// el avatar circular de la cuenta a la derecha (sin buscador ni campana en la franja).
	nav := a.barra
	if nav == nil || !nav.EstiloCircular || !nav.TituloEnLista || nav.Position() != fyne.NewPos(0, 0) {
		t.Fatalf("la barra móvil del armazón debe ir en modo limpio circular arriba: circular=%v titulo=%v pos=%v",
			nav != nil && nav.EstiloCircular, nav != nil && nav.TituloEnLista, nav.Position())
	}
	if a.Position().Y != 0 {
		t.Errorf("en cabecera limpia el armazón empieza en y=0 y sale y=%v", a.Position().Y)
	}
	if b.cerrarSuite.Visible() || b.marca.Visible() || b.buscador.campo.Visible() ||
		b.avisos.boton.Visible() || !b.cuenta.boton.Visible() {
		t.Fatalf("en cabecera limpia móvil solo se ve la cuenta (sin ✕, buscador ni campana): ✕=%v marca=%v buscador=%v campana=%v cuenta=%v",
			b.cerrarSuite.Visible(), b.marca.Visible(), b.buscador.campo.Visible(), b.avisos.boton.Visible(), b.cuenta.boton.Visible())
	}
	if b.cuenta.boton.entrada {
		t.Error("el avatar en móvil ya no debe ser entrada a una cara plegada")
	}

	// Desde 768, la barra de siempre y la móvil escondida.
	w.Resize(fyne.NewSize(1280, 800))
	if nav.Visible() || !b.marca.Visible() || b.cerrarSuite.Visible() || b.tituloApp.Visible() {
		t.Errorf("en ancho nada cambia: móvil=%v marca=%v ✕=%v título=%v",
			nav.Visible(), b.marca.Visible(), b.cerrarSuite.Visible(), b.tituloApp.Visible())
	}
}

// Sin armazón con barra (el Hub, los editores), la cabecera móvil limpia enseña el
// nombre del producto a la izquierda y el avatar circular de la cuenta a la derecha.
func TestLaBarraUnicaSinBarraDeAppLlevaElProducto(t *testing.T) {
	defer TactilDePrueba(true)()
	b, parar := BarraSuiteDePrueba(traductorEs(t), iconos.Mail)
	t.Cleanup(parar)
	w := test.NewWindow(b.Montar(contenidoDePrueba()))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 700))
	if !b.tituloApp.Visible() || b.cerrarSuite.Visible() || b.buscador.campo.Visible() || !b.cuenta.boton.Visible() {
		t.Errorf("en móvil limpio sin barra de app debe verse el título del producto y la cuenta: título=%v ✕=%v buscador=%v cuenta=%v",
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
// por la API o por Matrix, y Calendar se monta entonces dentro de su hueco) también se
// integra con la cabecera limpia móvil: al entrar el armazón, su BarraMovil sube a y=0
// compartiendo la fila con los controles circulares de la suite.
func TestLaBarraUnicaConLaAppMontadaDespues(t *testing.T) {
	defer TactilDePrueba(true)()
	hueco := container.NewStack(NuevoVacio("Cargando", ""))
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Calendar)
	t.Cleanup(parar)
	w := test.NewWindow(b.Montar(container.NewStack(hueco)))
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 700))
	if b.cabeceraConApp {
		t.Fatal("sin armazón la cabecera limpia aún no comparte fila con la app")
	}

	a := NuevoArmazon(contenidoDePrueba())
	a.Menu, a.Titulo = NuevoLateral("Menú", nil), "Septiembre"
	hueco.Objects = []fyne.CanvasObject{a}
	hueco.Refresh()
	fyne.DoAndWait(func() {})

	nav := a.barra
	d := fyne.CurrentApp().Driver()
	if nav == nil || !nav.EstiloCircular || !b.cabeceraConApp || d.AbsolutePositionForObject(nav).Y != 0 {
		t.Fatalf("la app montada después debe integrarse en y=0 con la cabecera limpia: circular=%v conApp=%v y=%v",
			nav != nil && nav.EstiloCircular, b.cabeceraConApp, d.AbsolutePositionForObject(nav).Y)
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
	if b.cabeceraConApp || !b.tituloApp.Visible() || b.buscador.campo.Visible() || d.AbsolutePositionForObject(hueco).Y != AltoBarraMovilCircular {
		t.Fatalf("sin app con barra: conApp=%v título=%v buscador=%v y=%v",
			b.cabeceraConApp, b.tituloApp.Visible(), b.buscador.campo.Visible(), d.AbsolutePositionForObject(hueco).Y)
	}
}
