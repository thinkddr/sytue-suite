// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func TestMantenerRegistroSoloCambiaLaSeleccion(t *testing.T) {
	abiertas, marcadas := 0, 0
	fila := NuevaFilaERP("Registro", func() { abiertas++ })
	tarjeta := NuevaTarjetaReg("Registro", func() { abiertas++ })
	fila.AlMarcar = func() { marcadas++ }
	tarjeta.AlMarcar = func() { marcadas++ }
	for _, o := range []fyne.SecondaryTappable{fila, tarjeta} {
		o.TappedSecondary(nil)
	}
	if abiertas != 0 || marcadas != 2 {
		t.Fatalf("mantener abre %d registros y cambia %d selecciones", abiertas, marcadas)
	}
	fila.Tapped(nil)
	tarjeta.Tapped(nil)
	if abiertas != 2 || marcadas != 2 {
		t.Fatal("la pulsación normal no conserva abrir el registro")
	}
}

// TestFilasMovilSeleccionYVencidaYBuscadorAncho comprueba la casilla izquierda de 44×44 al
// seleccionar, la insignia «Vencida · N d» en filas móviles y el buscador a todo el ancho
// disponible por debajo de 640 px.
func TestFilasMovilSeleccionYVencidaYBuscadorAncho(t *testing.T) {
	tr := traductor(t)
	l := NuevaLista(tr)
	l.Modelo = catalogoEjemplo().Modulos[0].Modelos[0]
	l.Ventana = 390
	l.Fase = Exito
	l.AlNueva = func() {}
	l.Pagina = Pagina{Registros: []Registro{
		{ID: "f1", Ref: "FV-1", Estado: "confirmado", Data: map[string]any{"vencimiento": "2026-09-18"}},
		{ID: "f2", Ref: "FV-2", Estado: "pagado", Data: map[string]any{}},
	}}
	// Sin selección: no hay casillas, pero la factura vencida muestra su insignia de peligro.
	sinSel, h := l.filasMovil(tema.Claro, 342)
	sinSel.Resize(fyne.NewSize(342, h))
	var casillas int
	var vioVencida bool
	recorrer(sinSel, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *CasillaNativa:
			casillas++
		case *ui.Insignia:
			if x.Texto == "Vencida · 5 d" && x.Tono == ui.InsigniaPeligro {
				vioVencida = true
			}
		}
	})
	if casillas != 0 || !vioVencida {
		t.Fatalf("sin selección: casillas=%d, vencida=%v", casillas, vioVencida)
	}

	// Con selección: cada fila lleva su casilla a la izquierda con objetivo táctil 44×44+.
	l.Marcadas = map[string]bool{"f1": true}
	conSel, h := l.filasMovil(tema.Claro, 342)
	conSel.Resize(fyne.NewSize(342, h))
	var cs []*CasillaNativa
	recorrer(conSel, func(o fyne.CanvasObject) {
		if c, ok := o.(*CasillaNativa); ok {
			cs = append(cs, c)
		}
	})
	if len(cs) != 2 {
		t.Fatalf("con selección esperaba 2 casillas, hay %d", len(cs))
	}
	for _, c := range cs {
		if c.Size().Width != ui.SueloTactilBarra || c.Size().Height < ui.SueloTactilBarra {
			t.Errorf("la casilla móvil mide %v; mínimo %v×%v", c.Size(), ui.SueloTactilBarra, ui.SueloTactilBarra)
		}
	}

	// Buscador por debajo de 640 px: ocupa el espacio disponible de la fila en vez de 176 px fijos.
	l.Ventana = 500
	_, _ = l.cabecera(tema.Claro, 452)
	if l.buscador.Ancho <= AnchoBuscador {
		t.Errorf("a 500 px (< 640 px) el buscador mide %v; debía estirarse más allá de %v", l.buscador.Ancho, AnchoBuscador)
	}
	l.Ventana = 1280
	_, _ = l.cabecera(tema.Claro, 976)
	if l.buscador.Ancho != AnchoBuscador {
		t.Errorf("a 1280 px el buscador mide %v; quiero %v", l.buscador.Ancho, AnchoBuscador)
	}
}
