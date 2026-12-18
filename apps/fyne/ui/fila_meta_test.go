// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestElDatoAccesorioSeLeeSobreLaFilaElegida: la hora de un correo, el tamaño de un
// fichero o la carpeta de un resultado (`.sytue-meta`) van en `text-subtle`, que está
// calibrado contra la superficie y el lienzo. Sobre el tinte de una fila ELEGIDA no
// llega: 4,4:1 con petróleo claro sobre el lienzo, bajo el 4,5:1 de WCAG 1.4.3 —lo marcó
// axe en el muestrario de la web—. La hoja lo sube a `text-muted` con
// `.bg-selected .sytue-meta`, y las dos filas de aquí hacen lo mismo.
//
// Se mide el color que la fila PONE a su dato contra el fondo que de verdad lleva debajo
// —el tinte compuesto sobre el lienzo y sobre una tarjeta—, en los dos colores y los
// tres modos.
//
// VISTO EN ROJO (2026-11-29) devolviendo siempre `text-subtle` desde TintaMeta:
// «petroleo/claro, FilaLista sobre bg: el dato accesorio queda a 4.41:1 de la fila elegida…».
func TestElDatoAccesorioSeLeeSobreLaFilaElegida(t *testing.T) {
	hoja := webref.Read(t, "apps/frontend/packages/ui/src/styles.css")
	regla := ".bg-selected .sytue-meta,\n  .bg-selected .sytue-meta-dense {\n    color: var(--sytue-text-muted);\n  }"
	if !strings.Contains(hoja, regla) {
		t.Fatal("styles.css ya no sube el dato accesorio a `text-muted` sobre `bg-selected`: revisad `TintaMeta`")
	}
	if TintaMeta(false) != "text-subtle" || TintaMeta(true) != "text-muted" {
		t.Errorf("TintaMeta da %q en reposo y %q elegida; la hoja pide text-subtle y text-muted",
			TintaMeta(false), TintaMeta(true))
	}

	t.Cleanup(func() { tema.Elegir(""); tema.ElegirColor(""); tema.ElegirApp("") })
	tema.ElegirApp("")
	for _, colorSuite := range []string{"petroleo", "cobalto"} {
		for _, modo := range []string{"claro", "oscuro", "traslucido"} {
			tema.ElegirColor(colorSuite)
			tema.Elegir(modo)
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			lienzo := tema.Color("bg", v)
			for _, sobre := range []string{"bg", "surface"} {
				fondo := lienzo
				if sobre == "surface" {
					fondo = tokens.SobreSRGB(tema.Color("surface", v), lienzo)
				}
				elegida := tokens.SobreSRGB(tema.Color("selected", v), fondo)

				lista := NuevaFilaLista("Asunto", "Extracto")
				lista.Meta, lista.Seleccionada, lista.Fondo = "Ayer", true, sobre
				drive := NuevaFilaDrive("informe", "pdf")
				drive.Meta, drive.Ubicacion, drive.Seleccionada = "24 KB · ayer", "Proyectos", true
				rl := test.WidgetRenderer(lista).(*filaListaRenderer)
				rd := test.WidgetRenderer(drive).(*filaDriveRenderer)
				rl.Refresh()
				rd.Refresh()
				for fila, c := range map[string]*canvas.Text{
					"FilaLista":             rl.meta,
					"FilaDrive (meta)":      rd.meta,
					"FilaDrive (ubicación)": rd.ubicacion,
				} {
					tinta, _ := c.Color.(color.NRGBA)
					if tinta != tema.Color("text-muted", v) {
						t.Errorf("%s/%s, %s elegida: el dato va en %v y `text-muted` es %v",
							colorSuite, modo, fila, tinta, tema.Color("text-muted", v))
					}
					if r := contraste(tinta, elegida); r < 4.5 {
						t.Errorf("%s/%s, %s sobre %s: el dato accesorio queda a %.2f:1 de la fila elegida y WCAG 1.4.3 pide 4,5:1",
							colorSuite, modo, fila, sobre, r)
					}
				}

				// Sin elegir, el rol de siempre: no se oscurece toda la lista.
				lista.Seleccionada = false
				rl.Refresh()
				if got, _ := rl.meta.Color.(color.NRGBA); got != tema.Color("text-subtle", v) {
					t.Errorf("%s/%s: en reposo el dato va en %v y `text-subtle` es %v",
						colorSuite, modo, got, tema.Color("text-subtle", v))
				}
			}
		}
	}
}
