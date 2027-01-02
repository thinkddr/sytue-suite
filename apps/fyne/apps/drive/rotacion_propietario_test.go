// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func TestLaRotacionRetiraElLayoutAnteriorSinPerderElDesplazamiento(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	barra, restaurar := ui.BarraSuiteDePrueba(tr, iconos.Drive)
	t.Cleanup(restaurar)
	e := NuevoExplorador(traductor(t))
	e.Fase, e.Ventana = Exito, 568
	for i := range 12 {
		e.Elementos = append(e.Elementos, Elemento{ID: fmt.Sprintf("c%d", i), Nombre: fmt.Sprintf("Carpeta %d", i), Carpeta: true, Tamano: -1})
	}
	for i := range 20 {
		e.Elementos = append(e.Elementos, Elemento{ID: fmt.Sprintf("f%d", i), Nombre: fmt.Sprintf("Archivo %d.txt", i)})
	}
	e.Seleccion["f0"] = true
	anterior := e.Objeto(tema.Claro)
	w := test.NewTempWindow(t, barra.Montar(ui.NuevoArmazon(anterior)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(568, 320))

	e.Ventana = 844
	actual := e.Objeto(tema.Claro)
	w.SetContent(barra.Montar(ui.NuevoArmazon(actual)))
	w.Resize(fyne.NewSize(844, 390))
	fyne.DoAndWait(func() {})
	lista := e.filasObj
	if lista == nil || e.filas == nil {
		t.Fatal("el fixture no montó la lista")
	}
	e.filas.ScrollToBottom()
	if e.filas.GetScrollOffset() <= 0 {
		t.Fatalf("el fixture debe tener un desplazamiento que conservar: lista=%v", e.filas.Size())
	}
	objetoDentroDeDrive(t, lista, actual)
	tamano, posicion := lista.Size(), lista.Position()
	offset := e.filas.GetScrollOffset()
	e.buscador.PonerTexto("Informe trimestral")
	buscadorTam, buscadorPos := e.buscador.Size(), e.buscador.Position()

	// Una referencia anterior puede recibir todavía una recolocación. Su
	// cabecera conserva el modo de 568 px y pide 95, frente a los 55 de la viva.
	// El árbol retirado no debe prestar esa geometría a la lista actual.
	anterior.Resize(fyne.NewSize(844, 390))
	anterior.Refresh()
	if lista.Size() != tamano || lista.Position() != posicion {
		t.Fatalf("el árbol retirado redimensionó la lista viva: %v/%v; era %v/%v", lista.Position(), lista.Size(), posicion, tamano)
	}
	if e.filas.GetScrollOffset() != offset {
		t.Fatal("el árbol retirado alteró la posición de lectura de la lista")
	}
	if e.Marcados() != 1 || !e.Seleccion["f0"] {
		t.Fatal("el repintado perdió la selección de la persona")
	}
	if e.buscador.Texto() != "Informe trimestral" || e.buscador.Size() != buscadorTam || e.buscador.Position() != buscadorPos {
		t.Fatal("el árbol retirado alteró el texto o la geometría del buscador vivo")
	}
	objetoDentroDeDrive(t, lista, actual)
}

func objetoDentroDeDrive(t *testing.T, objeto, viewport fyne.CanvasObject) {
	t.Helper()
	d := fyne.CurrentApp().Driver()
	p, v := d.AbsolutePositionForObject(objeto), d.AbsolutePositionForObject(viewport)
	if p.X < v.X-1 || p.Y < v.Y-1 || p.X+objeto.Size().Width > v.X+viewport.Size().Width+1 || p.Y+objeto.Size().Height > v.Y+viewport.Size().Height+1 {
		t.Fatalf("%T fuera de %T: %v/%v en %v/%v", objeto, viewport, p, objeto.Size(), v, viewport.Size())
	}
}
