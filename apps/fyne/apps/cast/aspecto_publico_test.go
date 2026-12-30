// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// El nombre del canal y la descripción pública pueden ocupar varias líneas: los
// controles deben conservar su sitio también a 360 px.
func TestLasCabecerasPublicasCabenEnEstrecho(t *testing.T) {
	for _, ancho := range []float32{360, 820} {
		v := vistaDePrueba(t, tema.Claro)
		v.Ventana = ancho
		buscar := ui.NuevaEntrada(v.Traduce("explore.search")).Con(ui.CampoSM)
		pantallas := []fyne.CanvasObject{
			PantallaExplorar(v, Explorar{Buscador: buscar, Videos: misVideos()[:1]}),
			PantallaCanal(v, Canal{Org: "acme", Nombre: strings.Repeat("Una organización con nombre largo ", 3), AlDenunciar: func() {}}),
		}
		for i, p := range pantallas {
			w := test.NewWindow(enMarco(v, 255, p))
			w.SetPadded(false)
			w.Resize(fyne.NewSize(ancho, 800))
			guardar(t, fmt.Sprintf("cast-publico-%.0f-%d", ancho, i), w.Canvas().Capture())
			// El armazón pinta una sombra fuera de la hoja. Se inspecciona la página
			// ya colocada para medir su contenido, sin contar esa decoración.
			if fuera := desbordado(p, ancho); fuera != "" {
				t.Errorf("la cabecera se sale a %v px: %s", ancho, fuera)
			}
			w.Close()
		}
	}
}
