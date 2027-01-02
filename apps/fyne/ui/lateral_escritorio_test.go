// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

func TestLateralEscritorioAlineaPlegadorDestinosYPie(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	f := NuevaFilaLateral("Entrada", iconoFalso(), nil)
	s := NuevaSeccionLateral("Buzones de todas las cuentas de correo configuradas", f)
	s.AlPlegar, s.Abierta = func() {}, true
	accion := NuevaAccionLateral("Añadir", iconoFalso(), nil)
	s.Acciones = []fyne.CanvasObject{accion}
	s.Resize(fyne.NewSize(anchoUtilWeb, MedidaSeccion(s).Height))
	s.Refresh()
	p := test.WidgetRenderer(s).(*seccionRenderer).plegador
	pr := test.WidgetRenderer(p).(*plegadorRenderer)
	rotulo := pr.rotulo.letras[0]
	x := p.Position().X + rotulo.Position().X
	centro := f.Icono.Position().X + f.Icono.Size().Width/2
	if p.Position().X+pr.galon.Objeto().Position().X+LadoGalon/2 != centro || x != test.WidgetRenderer(f).(*filaRenderer).rotulo.Position().X {
		t.Fatal("el galón y el título no siguen las columnas de los destinos")
	}
	if !strings.HasSuffix(rotulo.Text, "…") || x+rotulo.Size().Width > accion.Position().X || p.AccessibilityLabel() != s.Titulo {
		t.Fatalf("el título debe abreviarse antes de la acción y anunciarse entero: %q, %q", rotulo.Text, p.AccessibilityLabel())
	}
	s.Resize(fyne.NewSize(800, s.Size().Height))
	if rotulo.Text != s.Titulo {
		t.Fatalf("al ensanchar el lateral quedó el recorte %q", rotulo.Text)
	}
	pie := NuevaFilaLateral("Dispositivos", iconoFalso(), nil)
	pie.Compacta = true
	pie.Resize(fyne.NewSize(anchoUtilWeb, pie.MinSize().Height))
	if pie.Icono.Position().X+pie.Icono.Size().Width/2 != centro || test.WidgetRenderer(pie).(*filaRenderer).rotulo.Position().X != x {
		t.Fatal("el pie desplaza el icono o el texto respecto de los destinos")
	}
}

func TestLateralEscritorioConservaNombreYContador(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	f := NuevaFilaLateral(strings.Repeat("Proyectos", 10), iconoFalso(), nil)
	f.Contador = "999"
	f.Resize(fyne.NewSize(anchoUtilWeb, f.MinSize().Height))
	r := test.WidgetRenderer(f).(*filaRenderer)
	if !r.rotulo2.Visible() || !strings.HasSuffix(r.rotulo2.Text, "…") || f.AccessibilityLabel() != f.Rotulo {
		t.Fatalf("el nombre largo debe ocupar dos líneas y anunciarse entero: %q / %q", r.rotulo.Text, r.rotulo2.Text)
	}
	for _, linea := range []fyne.CanvasObject{r.rotulo, r.rotulo2} {
		if linea.Position().X+linea.Size().Width > r.contador.Position().X {
			t.Fatal("el nombre de la carpeta invade el contador")
		}
	}
	f.Resize(fyne.NewSize(150, altoFilaWeb))
	if r.rotulo2.Visible() || r.rotulo.Position().Y < 0 {
		t.Fatal("el rótulo de la fila con sangría se sale de su altura")
	}
}

func TestLateralEscritorioActualizaSeleccionSinReconstruirFila(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	sinAnimacionDelMenu(t)
	tema.ElegirCromo(tema.CromoPapel)
	t.Cleanup(func() { tema.ElegirCromo("") })
	f := NuevaFilaLateral("Entrada", iconoFalso(), nil)
	f.Resize(fyne.NewSize(anchoUtilWeb, altoFilaWeb))
	r := test.WidgetRenderer(f).(*filaRenderer)
	for _, activa := range []bool{true, false, true} {
		f.Activa = activa
		f.Refresh()
		if r.filete == nil || r.filete.Visible() != activa || r.contacto.Objeto().Visible() != activa {
			t.Fatalf("el relieve del papel no sigue la selección %t", activa)
		}
		if r.barra == nil || r.barra.Visible() != (activa && AnchoSenal() > 0) {
			t.Fatalf("el indicador no sigue la selección %t", activa)
		}
	}
}

func TestLateralTactilConservaPosicionDeGalonYPie(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	pie := NuevaFilaLateral("Dispositivos", iconoFalso(), nil)
	pie.Compacta = true
	pie.Resize(fyne.NewSize(anchoUtilWeb, pie.MinSize().Height))
	galon, titulo := columnasPlegador()
	if galon != 4 || titulo != 22 || pie.Icono.Position().X != 6 || pie.Size().Height < 44 {
		t.Fatalf("cambió el cajón táctil: galón %v, título %v, pie %v en %v", galon, titulo, pie.Size(), pie.Icono.Position())
	}
}
