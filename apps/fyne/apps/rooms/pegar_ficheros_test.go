// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Las pruebas no leen el portapapeles de quien las corre.
func init() { ficherosCopiados = func(context.Context) []string { return nil } }

// Pegar en la caja ficheros copiados en el gestor de ficheros los adjunta como al soltarlos
// —una carpeta se queda fuera— y no escribe sus nombres; un texto entra en la caja.
//
// VISTO EN ROJO (24-12-2026) sin AlPegarFicheros en la caja: entraban los nombres.
func TestPegarFicherosLosAdjuntaALaCaja(t *testing.T) {
	rutas := append(ficherosTemporales(t, 2), t.TempDir())
	deVerdad := ficherosCopiados
	t.Cleanup(func() { ficherosCopiados = deVerdad })
	sa, _ := salaDePrueba(t, servicioConDos())
	sa.Ficheros = &ficherosFalso{}
	sa.Arrancar(context.Background())
	sa.Lanzar = func(func()) {}
	c := sa.P.Canal.Compositor
	test.WidgetRenderer(c) // la caja se monta al pintarse
	pegar := func(texto string) {
		cp := fyne.CurrentApp().Clipboard()
		cp.SetContent(texto)
		c.area.TypedShortcut(&fyne.ShortcutPaste{Clipboard: cp})
	}
	pegar("hola")
	if c.Texto() != "hola" || len(c.Pendientes) != 0 {
		t.Fatalf("pegar un texto deja %q y %d fichas", c.Texto(), len(c.Pendientes))
	}
	ficherosCopiados = func(context.Context) []string { return rutas }
	pegar("/x/doc0.txt")
	// En Linux lo copiado se lee en otra rutina y vuelve por la cola de la interfaz.
	for fin := time.Now().Add(10 * time.Second); len(c.Pendientes) < 2 && time.Now().Before(fin); time.Sleep(time.Millisecond) {
		fyne.DoAndWait(func() {})
	}
	if c.Texto() != "hola" || len(c.Pendientes) != 2 {
		t.Errorf("pegar ficheros escribe %q y deja %d fichas", c.Texto(), len(c.Pendientes))
	}
}
