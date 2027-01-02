// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package correo

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

// En el alta de una cuenta, el servidor de IMAP y de SMTP tiene todo el ancho de su fila
// y el puerto y la seguridad van debajo: los tres en una fila dejaban el servidor en
// unos 60 píxeles en cualquier idioma (capturas en es y de, antes y después).
func TestElServidorTieneTodoElAnchoDeSuFila(t *testing.T) {
	test.NewTempApp(t)
	host, puerto := widget.NewEntry(), widget.NewEntry()
	seguridad := widget.NewSelect(seguridades, nil)
	seguridad.SetSelected(seguridades[1]) // «starttls», el más largo
	fila := filaServidor(host, puerto, seguridad)
	const ancho = 260 // lo que deja el formulario del diálogo a la derecha de «IMAP»
	fila.Resize(fyne.NewSize(ancho, fila.MinSize().Height))
	if w := host.Size().Width; w != ancho {
		t.Errorf("el servidor mide %.0f de ancho y la fila %d", w, ancho)
	}
	if c, ok := fila.(*fyne.Container); !ok || len(c.Objects) != 2 || c.Objects[0].(*fyne.Container).Objects[1] != host ||
		c.Objects[1].Position().Y < host.Size().Height {
		t.Error("el puerto y la seguridad no van debajo del servidor")
	}
	if w := puerto.Size().Width; w < AnchoPuerto-1 {
		t.Errorf("el puerto mide %.0f; quiero %.0f", w, AnchoPuerto)
	}
	if w := seguridad.Size().Width; w < ancho-AnchoPuerto-2*fyne.CurrentApp().Settings().Theme().Size("padding") {
		t.Errorf("la seguridad mide %.0f: no se lleva el resto de su fila", w)
	}
}

func TestBienvenidaSinCuentaSeAdaptaAlGirarElTelefono(t *testing.T) {
	a := test.NewTempApp(t)
	defer ui.TactilDePrueba(true)()
	w := a.NewWindow("Mail")
	w.Resize(fyne.NewSize(1024, 768))
	g := Gestor{W: w, L: &local.App{A: a, Espacio: &espacio.Espacio{Perfil: espacio.Perfil{Idioma: "es"}}}}
	vista := g.Bienvenida()
	w.SetContent(vista)
	for _, medida := range []fyne.Size{fyne.NewSize(320, 640), fyne.NewSize(640, 320), fyne.NewSize(390, 844)} {
		vista.Resize(medida)
		_ = w.Canvas().Capture()
		scroll := vista.(*container.Scroll)
		caja := scroll.Content.(*fyne.Container).Objects[0]
		if caja.Size().Width > medida.Width || caja.Position().X < 0 {
			t.Fatalf("el contenido queda fuera de %v al girar: %v en %v", medida, caja.Size(), caja.Position())
		}
		if minimo := vista.MinSize(); minimo.Width > medida.Width || minimo.Height > medida.Height {
			t.Fatalf("la bienvenida necesita %v con el teléfono en %v", minimo, medida)
		}
	}
}

// Las marcas deben estar disponibles en el primer arranque, sin red.
func TestMarcasDeLosProveedores(t *testing.T) {
	for _, id := range []string{"microsoft", "gmail", "icloud", "yahoo"} {
		img := logoProveedor(id)
		if img == nil || img.Bounds().Dx() != img.Bounds().Dy() || img.Bounds().Dx() < 96 {
			t.Errorf("falta la marca cuadrada de alta resolución de %s", id)
		}
	}
}

func TestProveedoresSiguenElTemaTrasElArranque(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(tema.Sytue{})
	t.Cleanup(func() { tema.Elegir("") })
	tema.Elegir("oscuro")
	w := a.NewWindow("Mail")
	defer w.Close()
	w.SetPadded(false)
	g := Gestor{W: w, L: &local.App{A: a, Espacio: &espacio.Espacio{Perfil: espacio.Perfil{Idioma: "es"}}}}
	panel := g.proveedores(tema.Oscuro)
	w.SetContent(panel)
	w.Resize(fyne.NewSize(360, 500))
	for _, nombre := range []string{"claro", "oscuro"} {
		tema.Elegir(nombre)
		panel.Refresh()
		v := tema.De(a.Settings().ThemeVariant())
		// El margen izquierdo está dentro del panel y fuera de las filas.
		img := w.Canvas().Capture()
		got := color.NRGBAModel.Convert(img.At(3, 80))
		if want := tema.Color("surface", v); got != want {
			t.Errorf("panel en %s: fondo %v, esperado %v", nombre, got, want)
		}
	}
}

func TestBienvenidaEscritorioMuestraTodosLosProveedoresYElPie(t *testing.T) {
	a := test.NewTempApp(t)
	a.Settings().SetTheme(tema.Sytue{})
	defer ui.TactilDePrueba(false)()
	w := a.NewWindow("Mail")
	defer w.Close()
	w.SetPadded(false)
	g := Gestor{W: w, L: &local.App{A: a, Espacio: &espacio.Espacio{Perfil: espacio.Perfil{Idioma: "es"}}}}
	vista := g.Bienvenida().(*container.Scroll)
	w.SetContent(vista)
	// Área útil tras descontar la cabecera en una ventana de 1280 × 744.
	w.Resize(fyne.NewSize(1280, 680))
	_ = w.Canvas().Capture()
	if h := vista.Content.MinSize().Height; h > vista.Size().Height {
		t.Errorf("la bienvenida necesita %.0f y quedan %.0f de alto bajo la cabecera", h, vista.Size().Height)
	}
}
