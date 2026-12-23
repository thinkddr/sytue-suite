// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
)

// TestCapturasDeLoQueSeAnyadio pinta las pantallas de la selección, el álbum, la
// comparación, el visor y el editor, en claro y en oscuro y a dos anchos, para mirarlas.
// Solo corre con SYTUE_CAPTURAS=<carpeta>.
func TestCapturasDeLoQueSeAnyadio(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		a, s := appViva(t, 24)
		s.escena = true
		w := test.NewWindow(nil)
		w.SetPadded(false)
		a.w = w
		a.v.Variante = tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		a.v.Teca.Pedir, a.v.TecaGrande.Pedir = pedirEscena, pedirEscena
		s.anyos = []api.TimelineYear{{Year: 2026, Count: 90}, {Year: 2025, Count: 200}, {Year: 2024, Count: 31}, {Year: 2019, Count: 8}}
		for i := range s.fotos {
			s.fotos[i].Width, s.fotos[i].Height = 4032, 3024
			if i%5 == 2 {
				s.fotos[i].Width, s.fotos[i].Height = 3024, 4032
			}
			s.fotos[i].TakenAt = s.fotos[i].TakenAt.Add(-time.Duration(i/7) * 24 * time.Hour)
		}
		s.fotos[0].Tags, s.fotos[0].Description = []string{"mar", "verano", "barcas", "una etiqueta bastante larga para la ficha"}, "Una cala con barcas al atardecer."
		s.albumes["m1"] = idsDe(s.fotos[3:14])
		s.albumes["m2"] = nil
		w.SetContent(a.Objeto())
		a.GaleriaCifrada = func(context.Context, bool) (*api.Drive, error) { return nil, ErrDriveCifradoCerrado }
		_, g := galeriaDePrueba(t, a)
		if al, err := g.CrearAlbum(t.Context(), "Documentos"); err == nil {
			a.cif.indice.Albumes = []galeriacifrada.Album{al}
			a.albumCifrado(a.cif.indice.Fotos[0], al.ID, true)
		}
		a.albumes = []api.Album{{ID: "m1", Title: "Verano en Getaria", Count: 11}, {ID: "m2", Title: "Mar"}}

		for _, m := range []struct {
			nombre string
			w, h   float32
		}{{"escritorio", 1280, 900}, {"telefono", 390, 844}} {
			w.Resize(fyne.NewSize(m.w, m.h))
			a.v.Ventana = m.w
			foto := func(nombre string) {
				t.Helper()
				fyne.DoAndWait(func() {})
				for range 3 {
					a.v.Teca.Esperar()
					a.v.TecaGrande.Esperar()
					time.Sleep(120 * time.Millisecond)
					fyne.DoAndWait(func() { w.Canvas().Content().Refresh() })
					w.Canvas().Capture() // las teselas piden su foto al pintarse
				}
				guardarEn(t, dir, strings.Join([]string{nombre, m.nombre, modo}, "-"), w.Canvas().Capture())
			}
			quitar := func() {
				if d, ok := w.Canvas().Overlays().Top().(interface{ Descartar() }); ok {
					d.Descartar()
				}
			}
			menu := func(clave string) {
				t.Helper()
				raiz := w.Canvas().Overlays().Top()
				if raiz == nil {
					raiz = w.Canvas().Content()
				}
				b := mandoCon(raiz, a.v.Traduce(clave))
				if b == nil {
					t.Errorf("no hay mando %q", clave)
					return
				}
				b.Tapped(&fyne.PointEvent{})
			}

			a.Ir(RutaFotos)
			a.saltarA("2025-08")
			foto("galeria")
			menu("gallery.viewOptions")
			foto("menu-vista")
			quitar()
			a.saltarA("")
			ids := idsDe(a.g.fotos)
			marcar(a, ids[0], ids[2], ids[5], idDeLinea(a.cif.indice.Fotos[0].Fichero.ID))
			a.ajustes = &api.Receta{Version: 1, Pasos: []api.PasoReceta{{Tipo: api.PasoContraste, Params: map[string]float64{"valor": 0.2}}}}
			foto("seleccion")
			menu("gallery.more")
			foto("menu-mas")
			quitar()
			a.tirarSeleccion()
			foto("confirmar-cifradas")
			quitar()
			a.salirDeSeleccion()

			a.AbrirAlbum("m1")
			foto("album")
			marcar(a, idsDe(a.uno.fotos)[:2]...)
			foto("album-seleccion")
			a.salirDeSeleccion()
			a.anyadirDesdeElAlbum()
			a.eligiendo.alternar(0)
			a.eligiendo.alternar(1)
			foto("album-anyadir")
			a.cerrarEleccion()
			a.AbrirAlbum("m2")
			foto("album-vacio")

			a.Ir(RutaAlbumes)
			a.cif.album = ""
			a.elegirAlbumCifrado(a.cif.indice.Albumes[0].ID)
			w.Resize(fyne.NewSize(m.w, 1500)) // la sección va debajo de los demás álbumes
			foto("album-cifrado")
			marcar(a, idDeLinea(a.cif.indice.Fotos[0].Fichero.ID))
			foto("album-cifrado-seleccion")
			w.Resize(fyne.NewSize(m.w, m.h))

			a.cif.marcas = marcas{}
			a.elegirAlbumCifrado(a.cif.indice.Albumes[0].ID)
			c := a.comparar(s.fotos[:2], func(api.Photo, []api.Photo) {})
			foto("comparar")
			c.encuadrar(c.encuadre.ampliar(2.5, 0.1, 0))
			foto("comparar-zoom")
			c.d.Cerrar()
			a.Ir(RutaRepetidas)
			a.rep = estadoRepetidas{grupos: [][]api.Photo{s.fotos[:3], s.fotos[4:6]}}
			a.pintar()
			foto("repetidas")

			a.Ir(RutaFotos)
			a.abrirEnGaleria(ids[0])
			a.vis.conFicha = true
			a.pintarVisor()
			foto("visor-ficha")
			menu("viewer.slideshowSettings")
			foto("menu-pase")
			quitar()
			menu("viewer.download")
			foto("menu-descargar")
			quitar()
			a.cerrarVisor()

			a.AbrirEditor(s.fotos[0], "")
			fyne.DoAndWait(func() {})
			a.cambiarReceta(conFiltro(a.ed.receta, Filtros[0]))
			foto("editor-filtro")
			a.moverAjuste(api.PasoEnderezar, 6)
			foto("editor-enderezar")
			a.cerrarEditor()
		}
		w.Close()
	}
}

// mandoCon busca el botón o el botón de icono con ese rótulo en lo que hay montado.
func mandoCon(o fyne.CanvasObject, rotulo string) fyne.Tappable {
	type conRotulo interface {
		fyne.Tappable
		AccessibilityLabel() string
	}
	if x, ok := o.(conRotulo); ok && o.Visible() && x.AccessibilityLabel() == rotulo {
		return x
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	for _, h := range hijos {
		if m := mandoCon(h, rotulo); m != nil {
			return m
		}
	}
	return nil
}
