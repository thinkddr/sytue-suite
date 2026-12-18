// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestCapturasDeLasMigasHondas deja con SYTUE_CAPTURAS el explorador seis carpetas por
// debajo de «Mi unidad» (DRIVE-11, que la auditoría del 2026-11-24 no pudo mirar: sus
// capturas eran del primer nivel): en el teléfono de 390 la ruta se pliega en «Mi unidad
// › … › padre › actual», y el «…» abierto enseña lo que esconde; en el escritorio de 1280
// cabe entera. Claro y oscuro. Solo se asegura de retratar lo que toca (plegada a 390 y
// entera a 1280); lo comprueban los tests de `ui/migas_test.go`. Mirándola el 2026-12-05
// salió que la raíz encogía con los demás (`TestLaRaizDeLaRutaNoSeEncoge`) y que el actual
// cedía con el padre (`TestElPadreCedeAntesQueElActual`); ahora se lee «Mi unidad › … ›
// Proyect… › Planos».
func TestCapturasDeLasMigasHondas(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	t.Cleanup(func() { tema.Elegir("") })
	tr := traductor(t)
	ahora := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	nombres := []string{"Clientes", "Construcciones Ebro", "Obras 2026", "Nave de Cuarte", "Proyecto de ejecución", "Planos"}
	ruta := make([]Elemento, 0, len(nombres))
	for _, n := range nombres {
		ruta = append(ruta, Elemento{ID: n, Nombre: n, Carpeta: true, Tamano: -1, Modificado: ahora})
	}
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		for _, tam := range []fyne.Size{fyne.NewSize(390, 844), fyne.NewSize(1280, 800)} {
			e := NuevoExplorador(tr)
			e.Fase, e.Ventana, e.Ruta = Exito, tam.Width, ruta
			e.Elementos = elementosDePrueba(ahora)[7:]
			arm := ui.NuevoArmazon(e.Objeto(v))
			if tam.Width >= 768 {
				lat := NuevoLateral(tr, MiUnidad, nil)
				arm.Menu = lat.Objeto(v)
			}
			w := test.NewTempWindow(t, arm)
			w.SetPadded(false)
			w.Resize(tam)
			nombre := fmt.Sprintf("migas-%d-%s", int(tam.Width), modo)
			guardarPNG(t, dir, nombre, w)

			var migas *ui.Migas
			recorrer(w.Canvas().Content(), func(o fyne.CanvasObject) {
				if m, ok := o.(*ui.Migas); ok {
					migas = m
				}
			})
			if migas == nil {
				t.Fatal("el explorador no lleva migas")
			}
			if plegar := tam.Width < 768; migas.Plegada() != plegar {
				t.Fatalf("a %v, plegada = %v", tam.Width, migas.Plegada())
			}
			if !migas.Plegada() {
				continue
			}
			recorrer(migas, func(o fyne.CanvasObject) {
				if m, ok := o.(*ui.Miga); ok && m.Rotulo == "…" && m.Visible() {
					test.Tap(m)
				}
			})
			guardarPNG(t, dir, nombre+"-ocultas", w)
		}
	}
}

func guardarPNG(t *testing.T, dir, nombre string, w fyne.Window) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, nombre+".png")) //nolint:gosec // la ruta la pone quien lanza el test
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := png.Encode(f, w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}
