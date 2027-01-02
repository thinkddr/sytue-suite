// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"fmt"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestMenuIntegrado deja originales de los componentes compartidos, sin servidor
// ni datos personales. Se ejecuta en la captura remota; sin opt-in no escribe PNG.
func TestMenuIntegrado(t *testing.T) {
	base := os.Getenv("SYTUE_CAPTURA_CROMO")
	if base == "" {
		t.Skip("sin SYTUE_CAPTURA_CROMO no se guardan las vistas del menú")
	}
	sinAnimacionDelMenu(t)
	tema.ElegirColor("app")
	tema.ElegirApp("drive")
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirColor(""); tema.ElegirApp("") })
	for _, variante := range []string{"claro", "oscuro", "traslucido"} {
		tema.Elegir(variante)
		for _, tam := range []fyne.Size{{Width: 320, Height: 640}, {Width: 640, Height: 320}, {Width: 1024, Height: 768}} {
			t.Run(fmt.Sprintf("%s/%gx%g", variante, tam.Width, tam.Height), func(t *testing.T) {
				t.Cleanup(TactilDePrueba(tam.Width < Estrecho))
				v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
				activa := NuevaFilaLateral("Mi unidad", iconos.Trazo(iconos.DriveCarpeta, GlifoMenu, "sidebar-fg", v).Objeto(), nil)
				activa.Activa = true
				menu := NuevoLateral("Navegación", NuevaSeccionLateral("Ubicaciones", activa,
					NuevaFilaLateral("Compartido", nil, nil)))
				menu.ConCabecera(NuevoBoton("Nuevo", nil))
				menu.Pie = NuevaFilaLateral("Papelera", iconos.Trazo(iconos.Papelera, GlifoMenu, "sidebar-fg", v).Objeto(), nil)
				a := NuevoArmazon(canvas.NewRectangle(tema.Color("bg", v)))
				a.Menu, a.Titulo = menu, "Sytue Drive"
				b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Drive)
				t.Cleanup(b.Parar)
				montado := b.Montar(a)
				montado.Resize(tam)
				if tam.Width < Estrecho {
					a.AbrirCajon()
				}
				nombre := fmt.Sprintf("menu-%s-%gx%g", variante, tam.Width, tam.Height)
				guardarEn(t, base, nombre+"-abierto.png", pintaA(t, 1, tam.Width, tam.Height, montado))
				if tam.Width < Estrecho {
					a.arrastrarCierreCajon(-a.Menu.Size().Width / 2)
					guardarEn(t, base, nombre+"-intermedio.png", pintaA(t, 1, tam.Width, tam.Height, montado))
				} else if variante == "claro" {
					activa.FocusGained()
					guardarEn(t, base, nombre+"-foco.png", pintaA(t, 1, tam.Width, tam.Height, montado))
					activa.FocusLost()
				}
			})
		}
	}
}

func TestElSeparadorDelPieVaDeLadoALado(t *testing.T) {
	conPetroleoClaro(t)
	l := NuevoLateral("Navegación", nil)
	pie := contenidoDePrueba()
	pie.SetMinSize(fyne.NewSize(20, 20))
	l.Pie = pie
	l.Resize(fyne.NewSize(260, 500))
	r := test.WidgetRenderer(l).(*lateralRenderer)
	l.Refresh()
	if r.filetePie.Position().X != 0 || r.filetePie.Size().Width != 260 {
		t.Fatalf("el separador del pie va de %v con %v de ancho; quiero todo el menú", r.filetePie.Position().X, r.filetePie.Size().Width)
	}
}
