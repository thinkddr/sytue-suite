// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func TestElAsaTactilConservaElOrigenAlReciclarFilaYCancelaOtraVista(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	e := NuevoExplorador(traductor(t))
	e.Fase = Exito
	origen := Elemento{ID: "archivo", Nombre: "Contrato.pdf", Ruta: "/Contrato.pdf"}
	destino := Elemento{ID: "carpeta", Nombre: "Clientes", Carpeta: true, Ruta: "/Clientes"}
	e.Elementos = []Elemento{origen, destino}
	var movidos []Elemento
	e.AlMoverA = func(els []Elemento, d Elemento) {
		if d.ID != destino.ID {
			t.Fatal("se ha cambiado el destino")
		}
		movidos = append(movidos, els...)
	}
	revision := uint64(1)
	e.Refresco.Revision = func() uint64 { return revision }
	fila := e.nuevaFilaTactil()
	fila.el = origen
	tarjeta := NuevaTarjetaDrive(destino.Nombre, "", true)
	fila.Resize(fyne.NewSize(200, 60))
	tarjeta.Resize(fyne.NewSize(180, 180))
	tarjeta.Move(fyne.NewPos(220, 0))
	e.tarjetas = []tarjetaPintada{{el: destino, objeto: tarjeta, t: tarjeta}}
	w := test.NewWindow(container.NewWithoutLayout(fila, tarjeta))
	t.Cleanup(w.Close)
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(tarjeta).AddXY(50, 70)
	drag := &fyne.DragEvent{AbsolutePosition: pos, Dragged: fyne.NewDelta(20, 10)}
	fila.asa.Dragged(drag)
	fila.el = Elemento{ID: "fila-reciclada"}
	fila.asa.Dragged(drag)
	fila.asa.DragEnd()
	if len(movidos) != 1 || movidos[0].ID != origen.ID {
		t.Fatalf("se ha movido otra fila durante el desplazamiento: %+v", movidos)
	}
	fila.el = origen
	fila.asa.Dragged(drag)
	revision++
	fila.asa.DragEnd()
	if len(movidos) != 1 || len(e.arrastrando) != 0 || e.destino != "" {
		t.Fatal("un gesto de otra vista mueve datos o deja el destino marcado")
	}
}

// En táctil el asa de mover va entre el icono de tipo y el nombre (como `AsaMoverDrive`
// en `FileRow` de FileBrowser.tsx), el nombre se queda el resto del ancho y pulsar el asa
// abre el diálogo «Mover a…» (no el menú contextual). También las tarjetas de la rejilla
// llevan su asa táctil con el mismo comportamiento.
func TestLaFilaTactilDeDriveDejaElAnchoAlNombre(t *testing.T) {
	t.Cleanup(ui.TactilDePrueba(true))
	e := NuevoExplorador(traductor(t))
	e.Fase, e.Ventana = Exito, 390
	var movido Elemento
	var abrioMenu bool
	e.AlMover = func(el Elemento) { movido = el }
	e.AlMenu = func(Elemento, fyne.CanvasObject) { abrioMenu = true }

	el := Elemento{ID: "a", Nombre: "Contrato de arrendamiento firmado.pdf", Ruta: "/Contrato.pdf"}
	fila := e.nuevaFilaTactil()
	fila.el = el
	fila.fila.Ventana = 390
	e.ponerFila(fila.fila, el)
	w := test.NewWindow(fila)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, ui.AltoFilaDriveCon(1)))
	fila.Refresh()

	r := test.WidgetRenderer(fila).(*filaTactilRenderer)
	xTesela := r.tesela.Objetos()[0].Position().X
	xAsa := fila.asa.Position().X
	xNombre := r.nombre.Position().X
	if !(xTesela < xAsa && xAsa < xNombre) {
		t.Fatalf("el asa debe ir entre el icono (%v) y el nombre (%v): asa en %v", xTesela, xNombre, xAsa)
	}
	if fila.asa.Position().X+fila.asa.Size().Width > 390+0.5 {
		t.Fatalf("el asa se sale por la derecha: x=%v ancho=%v", fila.asa.Position().X, fila.asa.Size().Width)
	}
	if r.nombre.Text == "" || r.zonaMas.Position().X-xNombre < 100 {
		t.Fatalf("el nombre no conserva ancho suficiente: x=%v hasta mas=%v texto=%q", xNombre, r.zonaMas.Position().X, r.nombre.Text)
	}
	test.Tap(fila.asa)
	if movido.ID != el.ID || abrioMenu {
		t.Fatalf("pulsar el asa debe abrir «Mover a…» (%q), no el menú (%v)", movido.ID, abrioMenu)
	}

	// En la cuadrícula, la tarjeta táctil también lleva su asa en el pie.
	movido = Elemento{}
	tarjeta, _ := e.nuevaTarjeta(el)
	if tarjeta.Asa == nil {
		t.Fatal("la tarjeta de la rejilla no lleva asa táctil")
	}
	w.SetContent(tarjeta)
	w.Resize(MedidaTarjetaDrive(180))
	test.Tap(tarjeta.Asa)
	if movido.ID != el.ID {
		t.Fatalf("pulsar el asa de la tarjeta debe abrir «Mover a…»: %q", movido.ID)
	}
}

// Con el dedo, junto a la casilla se marca; más allá se abre.
func TestTocarJuntoALaCasillaMarca(t *testing.T) {
	fila := NuevoExplorador(traductor(t)).nuevaFilaTactil()
	fila.fila.ConCasilla = true
	marcadas, abiertas := 0, 0
	fila.fila.AlMarcar = func() { marcadas++ }
	fila.fila.AlAbrir = func() { abiertas++ }
	fila.Resize(fyne.NewSize(360, 68))
	fin := ui.MargenFila + medidaCasillaTactil().Width
	for _, x := range []float32{2, fin + 8, fin + 30, 200} {
		fila.Tapped(&fyne.PointEvent{Position: fyne.NewPos(x, 5)})
	}
	if marcadas != 2 || abiertas != 2 {
		t.Errorf("marca %d y abre %d; se esperaba 2 y 2", marcadas, abiertas)
	}
}
