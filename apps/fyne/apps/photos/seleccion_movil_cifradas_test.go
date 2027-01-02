// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"bytes"
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// primeraMiniatura busca la primera tesela visible en el árbol montado.
func primeraMiniatura(o fyne.CanvasObject) *Miniatura {
	var hallada *Miniatura
	recorrer(o, fyne.Position{}, func(x fyne.CanvasObject, _ fyne.Position) {
		if hallada == nil {
			if m, es := x.(*Miniatura); es && m.Visible() {
				hallada = m
			}
		}
	})
	return hallada
}

// TestMantenerEnMovilSeleccionaFotoYDejaPapeleraVisible: en un teléfono de 390 px con el
// botón «+» flotante y tirar-para-refrescar activos, mantener pulsada una foto (del
// servidor o cifrada) entra en selección con esa foto marcada sin abrir el visor, esconde
// el «+» flotante, deja el botón de papelera de la barra a la vista sin desplazar de lado
// y permite mandar fotos normales y cifradas a la papelera de una vez.
func TestMantenerEnMovilSeleccionaFotoYDejaPapeleraVisible(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	s := &servicioFalso{fotos: fotosDelServicio(4), porPagina: 100}
	a, w := appDePrueba(t, s)
	a.GaleriaCifrada = func(context.Context, bool) (*api.Drive, error) { return nil, ErrDriveCifradoCerrado }
	almacen, _ := galeriaDePrueba(t, a)
	w.Resize(fyne.NewSize(390, 740))
	a.Arrancar()
	a.g.fin = true
	a.pintar()
	_ = w.Canvas().Capture()

	if !a.capaAnyadir.Visible() {
		t.Fatal("el «+» flotante debería verse antes de entrar en selección")
	}
	mini := primeraMiniatura(a.scroll.Content)
	if mini == nil {
		t.Fatal("no se encontró ninguna miniatura en la galería")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(mini)
	centro := fyne.NewPos(pos.X+mini.Size().Width/2, pos.Y+mini.Size().Height/2)

	if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(4, -3)) {
		t.Fatal("mantener pulsada la foto en el teléfono no disparó la selección múltiple")
	}
	if a.vis != nil {
		t.Fatal("mantener pulsada abrió el visor en vez de seleccionar")
	}
	if len(a.marcas().seleccion) != 1 {
		t.Fatalf("marcadas=%d; quiero 1", len(a.marcas().seleccion))
	}
	if a.capaAnyadir.Visible() {
		t.Fatal("el «+» flotante sigue visible tapando fotos en modo selección")
	}

	// En 390 px el botón de papelera de la barra debe quedar entero dentro de la pantalla.
	_ = w.Canvas().Capture()
	pap := mandoCon(a.scroll.Content, a.v.Traduce("viewer.delete"))
	if pap == nil {
		t.Fatal("la barra de selección móvil no tiene botón de papelera")
	}
	coPap := pap.(fyne.CanvasObject)
	posPap := fyne.CurrentApp().Driver().AbsolutePositionForObject(coPap)
	if posPap.X < 0 || posPap.X+coPap.Size().Width > 390.5 {
		t.Fatalf("el botón de papelera queda fuera del teléfono (390 px): x=%v ancho=%v", posPap.X, coPap.Size().Width)
	}

	// Añade la foto cifrada y una del servidor a la selección y manda el lote mixto a la papelera.
	cifID := idDeLinea(a.cif.indice.Fotos[0].Fichero.ID)
	srvID := a.g.fotos[0].ID
	marcar(a, cifID, srvID)
	pap.Tapped(&fyne.PointEvent{})
	pulsarConfirmar(t, w)
	fyne.DoAndWait(func() {})

	if len(a.cif.indice.Fotos) != 0 || len(almacen.papelera) == 0 {
		t.Fatalf("la foto cifrada no pasó a la papelera: indice=%d papelera=%d", len(a.cif.indice.Fotos), len(almacen.papelera))
	}
	if posicion(a.g.fotos, srvID) >= 0 {
		t.Fatalf("la foto del servidor %s sigue en la galería tras tirarla en lote", srvID)
	}
	if a.marcas().seleccion != nil {
		t.Fatal("tras vaciar lo marcado la app no salió del modo selección")
	}
	if !a.capaAnyadir.Visible() {
		t.Fatal("al salir de la selección el «+» flotante no volvió a mostrarse")
	}
}

// TestSoloCifradasSinClientePermiteFavoritasYPapelera: con fotos únicamente en la galería
// cifrada (incluso con `a.cli == nil`), las acciones masivas de favoritas y papelera con
// Deshacer deben funcionar sin exigir cliente del servidor.
func TestSoloCifradasSinClientePermiteFavoritasYPapelera(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	w.SetPadded(false)
	t.Cleanup(w.Close)
	a := Nueva(nil, vistaDePrueba(t, NuevaFototeca()), w)
	a.lanzar = func(f func()) { f() }
	a.GaleriaCifrada = func(context.Context, bool) (*api.Drive, error) { return nil, ErrDriveCifradoCerrado }
	almacen, g := galeriaDePrueba(t, a)
	// Añade una segunda foto cifrada en la carpeta «Fotos» existente del almacén.
	var carpeta api.Folder
	for _, c := range almacen.carpetas {
		if c.Name == "Fotos" {
			carpeta = c
			break
		}
	}
	if carpeta.ID == "" {
		t.Fatal("no se encontró la carpeta Fotos")
	}
	jpg := jpegDePrueba(t, 24, 18)
	f2, err := almacen.Upload(t.Context(), carpeta.ID, "segunda.jpg", "image/jpeg", bytes.NewReader(jpg), int64(len(jpg)))
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Indexar(t.Context(), f2, jpg); err != nil {
		t.Fatal(err)
	}
	indice, err := g.Leer(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a.cif.indice = indice
	a.g.fin = true
	a.ruta = RutaFotos

	w.SetContent(a.Objeto())
	w.Resize(fyne.NewSize(900, 700))
	a.pintar()

	id1 := idDeLinea(a.cif.indice.Fotos[0].Fichero.ID)
	id2 := idDeLinea(a.cif.indice.Fotos[1].Fichero.ID)
	marcar(a, id1, id2)

	// 1. Favoritas en lote sin a.cli y Deshacer.
	a.favoritasDeLaSeleccion()
	fyne.DoAndWait(func() {})
	for _, f := range a.cif.indice.Fotos {
		if !f.Entrada.Favorita {
			t.Fatalf("la foto cifrada %s no se marcó como favorita", f.Fichero.ID)
		}
	}
	deshacerUltimo(t, a)
	for _, f := range a.cif.indice.Fotos {
		if f.Entrada.Favorita {
			t.Fatalf("Deshacer no quitó favorita a la foto cifrada %s", f.Fichero.ID)
		}
	}

	// 2. Papelera en lote de solo cifradas y Deshacer.
	marcar(a, id1, id2)
	a.tirarSeleccion()
	pulsarConfirmar(t, w)
	fyne.DoAndWait(func() {})
	if len(a.cif.indice.Fotos) != 0 {
		t.Fatalf("quedan %d fotos cifradas tras tirarlas todas", len(a.cif.indice.Fotos))
	}
	deshacerUltimo(t, a)
	if len(a.cif.indice.Fotos) != 2 {
		t.Fatalf("Deshacer devolvió %d fotos cifradas; quiero 2", len(a.cif.indice.Fotos))
	}
}

// TestAlbumCifradoConBarraPegajosaYAtajos: dentro de un álbum cifrado abierto, Ctrl/⌘+A
// marca todas las fotos, la barra de selección se pega al desplazar y Supr las saca del
// álbum; en la papelera, Ctrl/⌘+A marca todo pero Supr sigue apagado.
func TestAlbumCifradoConBarraPegajosaYAtajos(t *testing.T) {
	s := &servicioFalso{fotos: fotosDelServicio(2), papelera: fotosDePrueba(3), porPagina: 100}
	a, w := appDePrueba(t, s)
	a.GaleriaCifrada = func(context.Context, bool) (*api.Drive, error) { return nil, ErrDriveCifradoCerrado }
	_, g := galeriaDePrueba(t, a)
	album, err := g.CrearAlbum(t.Context(), "Privado")
	if err != nil {
		t.Fatal(err)
	}
	foto := a.cif.indice.Fotos[0]
	a.cif.indice.Albumes = append(a.cif.indice.Albumes, album)
	a.albumCifrado(foto, album.ID, true)

	w.Resize(fyne.NewSize(900, 420))
	a.Ir(RutaAlbumes)
	a.elegirAlbumCifrado(album.ID)
	_ = w.Canvas().Capture()

	// Ctrl/⌘+A dentro del álbum cifrado abierto.
	a.marcarTodo()
	if got := len(a.marcas().seleccion); got != 1 {
		t.Fatalf("Ctrl+A en álbum cifrado marcó %d; quiero 1", got)
	}
	if a.peg.barra == nil {
		t.Fatal("la barra de selección del álbum cifrado no se registró para pegarse")
	}
	posBarra, ok := posicionEn(a.scroll.Content, a.peg.barra)
	if !ok {
		t.Fatal("posicionEn no encontró la barra dentro del árbol de Álbumes")
	}
	a.scroll.Offset.Y = posBarra.Y + 40
	a.pegar()
	if len(a.peg.capa.Objects) != 1 || a.peg.capa.Objects[0].Size().Width <= 0 {
		t.Fatalf("la barra del álbum cifrado no se pegó al desplazar: %d objetos", len(a.peg.capa.Objects))
	}

	// Supr dentro del álbum cifrado quita las fotos del álbum (sin borrar la foto).
	a.teclaSuelta(&fyne.KeyEvent{Name: fyne.KeyDelete})
	fyne.DoAndWait(func() {})
	if got := len(a.cif.indice.DelAlbum(album.ID)); got != 0 {
		t.Fatalf("Supr no sacó la foto del álbum cifrado: quedan %d", got)
	}

	// En la papelera, Ctrl/⌘+A marca todas, y Supr sigue apagado.
	a.Ir(RutaPapelera)
	a.marcarTodo()
	if got := len(a.marcas().seleccion); got != 3 {
		t.Fatalf("Ctrl+A en la papelera marcó %d; quiero 3", got)
	}
	a.teclaSuelta(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if w.Canvas().Overlays().Top() != nil {
		t.Fatal("Supr en la papelera abrió diálogo de borrado")
	}
}
