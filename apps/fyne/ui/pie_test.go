// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// En el teléfono, lo que llega abajo pinta también la barra de inicio, y ningún mando
// baja con ello: el cajón con su velo y el fondo de una pantalla.
func TestElFondoLlegaAlBordeDeLaPantalla(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	t.Cleanup(PieDePrueba(34))
	fondo := NuevoFondoAlPie("surface")
	a := NuevoArmazon(fondo)
	menu := NuevoLateral("Menú", nil)
	a.Menu = menu
	b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail)
	t.Cleanup(b.Parar)
	w := test.NewTempWindow(t, b.Montar(a))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(393, 852))

	bajo := func(que string, o fyne.CanvasObject, arriba, quiero float32) {
		t.Helper()
		if y := arriba + o.Position().Y + o.Size().Height; y != quiero {
			t.Errorf("%s acaba en %v y la pantalla en %v", que, y, quiero)
		}
	}
	r := test.WidgetRenderer(a).(*armazonRenderer)
	rect := test.WidgetRenderer(fondo).(*lisoRenderer).rect
	bajo("el fondo de la pantalla", rect, fondo.Position().Y, 852+34)
	bajo("la pantalla", fondo, 0, 852)

	a.AbrirCajon()
	a.Refresh()
	bajo("el velo del cajón", r.velo, 0, 852+34)
	bajo("el fondo del cajón", r.base, 0, 852+34)
	bajo("el menú", menu, 0, 852)
	bajo("el borde del cajón", r.bordeCajon, 0, 852+34)
	a.moverCajonEnVivo() // y mientras se desliza, que es otra colocación
	bajo("el borde del cajón al deslizarlo", r.bordeCajon, 0, 852+34)
	bajo("el fondo del cajón al deslizarlo", r.base, 0, 852+34)

	// En ancho —una tableta— el contenido también llega abajo, y su fondo con él.
	a.CerrarCajon()
	w.Resize(fyne.NewSize(1024, 768))
	if quiero := fondo.Size().AddWidthHeight(0, 34); rect.Size() != quiero {
		t.Errorf("en ancho el fondo mide %v y tiene que cubrir también el pie, %v", rect.Size(), quiero)
	}
}

// El menú de cada app pinta lo suyo y acaba donde sus mandos: hasta el borde baja la base
// del cajón, del mismo color.
func TestLaBaseDelCajonLlegaAlBorde(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	t.Cleanup(PieDePrueba(34))
	a := NuevoArmazon(contenidoDePrueba())
	a.Menu = NuevoLateral("Menú", nil)
	w := test.NewTempWindow(t, a)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(393, 852))
	a.AbrirCajon()
	a.Refresh()
	r := test.WidgetRenderer(a).(*armazonRenderer)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if !r.base.Visible() || r.base.FillColor != tema.Color("sidebar-bg", v) || r.base.Position().Y+r.base.Size().Height != 852+34 {
		t.Errorf("la base del cajón: visible=%v color=%v %v+%v", r.base.Visible(), r.base.FillColor, r.base.Position(), r.base.Size())
	}
}

// Una hoja también sigue hasta el borde, y sin la raya de su borde de abajo donde
// empieza el pie. Sin pie, el borde se queda.
func TestLaHojaLlegaAlBordeSinRaya(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	w := test.NewTempWindow(t, contenidoDePrueba())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(393, 852))
	for _, pie := range []float32{34, 0} {
		restaurar := PieDePrueba(pie)
		m := NuevoMenu(NuevoElementoMenu("Mail", iconos.Ninguno, nil))
		m.Mostrar(w.Content())
		f, panel := m.capa.faldon, m.capa.panel
		abajo := panel.Position().Y + panel.Size().Height
		tapa := float32(0)
		if pie > 0 {
			tapa = tema.Borde
		}
		if abajo != 852 || f.Position().Y != abajo-tapa || f.Size().Height != pie+tapa {
			t.Errorf("pie %v: la hoja acaba en %v y su pie va en %v con %v de alto", pie, abajo, f.Position().Y, f.Size().Height)
		}
		if v := m.capa.fondo; v.Position() != (fyne.Position{}) || v.Size() != fyne.NewSize(393, 852+pie) {
			t.Errorf("pie %v: el velo va de %v con %v y no cubre la pantalla", pie, v.Position(), v.Size())
		}
		m.Cerrar()
		restaurar()
	}
}

// Fuera del teléfono no hay pie, y un fondo mide lo que su pieza.
func TestSinTelefonoNoHayPie(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	t.Cleanup(PieDePrueba(34))
	r := canvas.NewRectangle(tema.Color("surface", tema.Claro))
	test.NewTempWindow(t, r).Resize(fyne.NewSize(300, 200))
	FondoHastaElPie(r, r, fyne.NewSize(300, 200))
	if PieSeguro(r) != 0 || r.Size() != fyne.NewSize(300, 200) {
		t.Errorf("en escritorio el pie es %v y el fondo %v", PieSeguro(r), r.Size())
	}
}

// El ancho físico basta para una tarjeta, el útil no. El driver llama a Resize
// antes de Move, y en un giro de 180° puede cambiar sólo el origen.
func TestHojaConCamaraLateralYCambioDeOrigen(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	w := test.NewTempWindow(t, contenidoDePrueba())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(812, 375))
	c := &lienzoConAreaSegura{Canvas: w.Canvas(), pos: fyne.NewPos(54, 6), tam: fyne.NewSize(752, 348)}
	d := NuevoDialogo("Guardar", cuerpoDe(400))
	d.Mostrar(c)
	t.Cleanup(d.Cerrar)
	cp := d.capa
	for _, pos := range []fyne.Position{c.pos, fyne.NewPos(6, 6), fyne.NewPos(6, 12)} {
		c.pos = pos
		cp.Resize(c.tam)
		cp.Move(pos)
		if cp.sombra.Objeto().Visible() || !cp.faldon.Visible() || d.Size().Width != c.tam.Width {
			t.Fatalf("con origen %v se esperaba una hoja de %v sin sombra", pos, c.tam)
		}
		if !cp.fondo.Position().Add(pos).IsZero() || cp.fondo.Size() != c.Size() {
			t.Errorf("el velo no llega al borde tras girar: %v/%v", cp.fondo.Position(), cp.fondo.Size())
		}
		if fin := pos.Y + cp.faldon.Position().Y + cp.faldon.Size().Height; fin != c.Size().Height {
			t.Errorf("la pintura de la hoja termina en %v, pantalla %v", fin, c.Size())
		}
	}
	// iOS ya ha quitado el teclado completo. En Android puede estar descontada
	// sólo la banda de navegación. La última acción debe acabar en el mismo sitio.
	for _, alto := range []float32{213, 348} {
		c.tam.Height = alto
		cp.Resize(c.tam)
		d.ponerTeclado(c, 150)
		if fin := c.pos.Y + d.Position().Y + d.Size().Height; fin != 225 {
			t.Errorf("con %v útiles la hoja termina en %v, el teclado empieza en 225", alto, fin)
		}
	}
}

func TestPanelesAlCruzarElAnchoDeHoja(t *testing.T) {
	for _, nombre := range []string{"diálogo", "menú", "paleta"} {
		t.Run(nombre, func(t *testing.T) {
			w := test.NewTempWindow(t, contenidoDePrueba())
			w.SetPadded(false)
			w.Resize(fyne.NewSize(390, 720))
			switch nombre {
			case "diálogo":
				d := NuevoDialogo("Guardar", cuerpoDe(80))
				d.Mostrar(w.Canvas())
				t.Cleanup(d.Cerrar)
			case "menú":
				m := NuevoMenu(NuevoElementoMenu("Mail", iconos.Ninguno, nil))
				m.Mostrar(w.Content())
				t.Cleanup(m.Cerrar)
			case "paleta":
				p := NuevaPaletaDeLaSuite(traductorPrueba(t))
				p.EnLienzo(w.Canvas())
				p.Abrir()
				t.Cleanup(p.Cerrar)
			}
			cp := w.Canvas().Overlays().Top().(*capa)
			foco := w.Canvas().Focused()
			for _, ancho := range []float32{390, 1024, 767, 768} {
				w.Resize(fyne.NewSize(ancho, 720))
				hoja := ancho < Estrecho
				if cp.faldon.Visible() != hoja || cp.sombra.Objeto().Visible() == hoja {
					t.Fatalf("ancho %v: faldón y sombra no corresponden al modo", ancho)
				}
				if nombre == "menú" && (cp.TapThrough() == hoja || cp.ScrollThrough() == hoja || cp.fondo.Opaco != hoja) {
					t.Errorf("ancho %v: el velo del menú no cambió con su panel", ancho)
				}
				if foco != w.Canvas().Focused() || w.Canvas().Overlays().Top() != cp {
					t.Errorf("ancho %v: se sustituyó la capa o se perdió el foco", ancho)
				}
			}
		})
	}
}
