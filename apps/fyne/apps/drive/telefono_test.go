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
)

// Lo que la auditoría estética del 2026-11-24 vio en Drive en el teléfono.

// exploradorEnElTelefono monta el explorador con seis carpetas y tres ficheros, con
// la barra de la suite y el dedo, a 390 × 844.
func exploradorEnElTelefono(t *testing.T) (*Explorador, fyne.Window) {
	t.Helper()
	t.Cleanup(ui.TactilDePrueba(true))
	e := NuevoExplorador(traductor(t))
	e.Fase, e.Ventana = Exito, 390
	for i, n := range []string{"Actas", "Contratos firmados", "Diseño", "Fotografías del viaje", "Facturas", "Legal"} {
		e.Elementos = append(e.Elementos, Elemento{ID: fmt.Sprintf("c%d", i), Nombre: n, Carpeta: true, Tamano: -1})
	}
	for i := range 3 {
		e.Elementos = append(e.Elementos, Elemento{ID: fmt.Sprintf("f%d", i), Nombre: fmt.Sprintf("acta-%d.md", i), Tamano: 10})
	}
	arm := ui.NuevoArmazon(e.Objeto(tema.Claro))
	barra, parar := ui.BarraSuiteDePrueba(e.tr, iconos.Drive)
	t.Cleanup(parar)
	w := test.NewTempWindow(t, barra.Montar(arm))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 844))
	return e, w
}

// TestLaBarraDeSeleccionCabeEnElTelefono: en el teléfono la barra de lote mantiene glifo
// y rótulo en todas sus acciones (como `BulkActionBar` en FileBrowser.tsx y
// PrivateFileBrowser.tsx); `ui.BarraDeLote` las desplaza dentro del ancho de 390 px.
func TestLaBarraDeSeleccionCabeEnElTelefono(t *testing.T) {
	e, _ := exploradorEnElTelefono(t)
	e.Seleccion["f0"], e.Seleccion["c1"] = true, true
	b, ok := e.barraSeleccion(tema.Claro, 2).(*ui.BarraDeLote)
	if !ok {
		t.Fatal("la barra de selección no es una ui.BarraDeLote")
	}
	ventana := test.NewTempWindow(t, b)
	ventana.SetPadded(false)
	ventana.Resize(fyne.NewSize(390, ui.MedidaBarraDeLoteEn(b, 390).Height))
	for _, a := range b.Acciones {
		if a.SoloIcono || a.Texto == "" || a.Glifo == nil {
			t.Errorf("«%s» en el teléfono pierde icono o rótulo: soloIcono=%v glifo=%v", a.Texto, a.SoloIcono, a.Glifo != nil)
		}
	}
	if b.Size().Width > 390+0.5 {
		t.Errorf("la barra de lote mide %v y rebasa los 390", b.Size().Width)
	}

	// Con ratón la barra mantiene igualmente glifo y rótulo.
	restaurar := ui.TactilDePrueba(false)
	defer restaurar()
	b, _ = e.barraSeleccion(tema.Claro, 2).(*ui.BarraDeLote)
	for _, a := range b.Acciones {
		if a.SoloIcono || a.Texto == "" {
			t.Errorf("con ratón «%s» pierde su rótulo", a.Texto)
		}
	}
}

// TestLaListaDejaSitioAlSubirFlotante: en el teléfono la lista lleva su fila de reserva y
// acaba en el final del cuerpo, que es lo que separa su última fila del «Subir» flotante.
func TestLaListaDejaSitioAlSubirFlotante(t *testing.T) {
	e, _ := exploradorEnElTelefono(t)
	if !e.reservaFilas.Activa() {
		t.Error("a 390 × 844 la lista no reserva el hueco del «Subir» flotante")
	}
	fin, cuerpo := e.filasObj.Position().Y+e.filasObj.Size().Height, e.franjas.cuerpo.Size().Height
	if fin < cuerpo-PieLista-1 {
		t.Errorf("la lista acaba en %v y el cuerpo en %v: sobra hueco además de la reserva", fin, cuerpo)
	}
}
