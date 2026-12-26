// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestCompartirUnaFoto: solo donde el sistema tiene ese menú, con la foto en una copia que
// dura lo que la sesión. VISTO EN ROJO sin atarla a la sesión.
func TestCompartirUnaFoto(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	hay, con := ui.PuedeCompartir, compartirCon
	t.Cleanup(func() { ui.PuedeCompartir, compartirCon = hay, con })
	var rutas []string
	compartirCon = func(_ fyne.Window, _ fyne.CanvasObject, r []string, _ string) error { rutas = r; return nil }

	s := &servicioFalso{fotos: fotosDelServicio(1), porPagina: 100}
	a, _ := appDePrueba(t, s)
	a.Arrancar()
	a.abrirVisor(desdeGaleria, 0)
	f, _ := a.vis.foto()
	if a.datosVisor(a.vis, f).AlCompartir != nil {
		t.Error("sin menú del sistema se ofrece «Compartir…»")
	}
	ui.PuedeCompartir = func() bool { return true }
	d := a.datosVisor(a.vis, f)
	if d.AlCompartir == nil {
		t.Fatal("no se ofrece «Compartir…»")
	}
	d.AlCompartir(a.Objeto())
	fyne.DoAndWait(func() {})
	if len(rutas) != 1 || filepath.Base(rutas[0]) != nombreDescarga(f.Name, "jpeg") || a.vis.aviso != "" {
		t.Fatalf("se comparte %v, y el visor dice %q", rutas, a.vis.aviso)
	}
	if i, err := os.Stat(rutas[0]); err != nil || i.Size() == 0 {
		t.Errorf("la copia no lleva la foto (%v)", err)
	}
	a.Cerrar()
	esperar(t, "que se borre la copia", func() bool { _, err := os.Stat(rutas[0]); return os.IsNotExist(err) })
}
