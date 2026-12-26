// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package lienzo

import (
	"bytes"
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/widgets"
)

func snapshotDeTareas(producto string) widgets.Snapshot {
	return widgets.Snapshot{
		Product: producto, Counters: []widgets.Counter{{Kind: "pending", Value: 3}},
		Items: []widgets.Item{
			{Title: "Arquitectura", Subtitle: "Producto", Badge: "★", Route: "/?n=0"},
			{Title: "Enviar factura a Acme antes de que acabe el trimestre", Subtitle: "Diario", Badge: "○", Color: "#dc2626", Unread: true, Route: "/?n=1", Ref: "t1", Action: widgets.AccionCompletar},
			{Title: "Llamar al gestor", Badge: "○", Unread: true, Route: "/?n=2", Ref: "t2", Action: widgets.AccionCompletar},
			{Title: "Revisar lanzamiento", Subtitle: "Diario", Badge: "✓", Route: "/?n=3"},
		},
	}
}

func contextoDePrueba() Contexto {
	return Contexto{Nombre: "Notepads", T: func(c string) string {
		return map[string]string{"widgets.complete": "Completar", "widgets.newNote": "Nueva nota"}[c]
	}}
}

// TestLaListaSePintaConSusZonas: cada fila se abre por su ruta, las tareas abiertas tienen
// su casilla y la acción rápida va solo donde cabe. Con LIENZO_SALIDA deja las imágenes ahí.
func TestLaListaSePintaConSusZonas(t *testing.T) {
	if PintorDe("notes", contextoDePrueba()) != nil {
		t.Fatal("el diseño está apagado hasta verlo en un aparato, y se ofrece")
	}
	Encendido = true
	t.Cleanup(func() { Encendido = false })
	a := test.NewTempApp(t)
	a.Settings().SetTheme(tema.Sytue{})
	sup := []widgets.Superficie{
		{Familia: "small", Ancho: 158, Alto: 158, Escala: 2},
		{Familia: "medium", Ancho: 338, Alto: 158, Escala: 2},
		{Familia: "large", Ancho: 338, Alto: 354, Escala: 2},
	}
	for producto, quiero := range map[string]map[string]map[string]int{
		"notes": {
			"small":  {widgets.ZonaFila: 3, widgets.ZonaAccion: 2, widgets.ZonaAbrir: 1},
			"medium": {widgets.ZonaFila: 3, widgets.ZonaAccion: 2, widgets.ZonaAbrir: 1},
			"large":  {widgets.ZonaFila: 4, widgets.ZonaAccion: 2, widgets.ZonaAbrir: 1, widgets.ZonaRuta: 1},
		},
		"erp": {
			"small":  {widgets.ZonaFila: 3, widgets.ZonaAccion: 2, widgets.ZonaAbrir: 1},
			"medium": {widgets.ZonaFila: 3, widgets.ZonaAccion: 2, widgets.ZonaAbrir: 1},
			"large":  {widgets.ZonaFila: 4, widgets.ZonaAccion: 2, widgets.ZonaAbrir: 1},
		},
	} {
		pinturas, err := PintorDe(producto, contextoDePrueba())(context.Background(), snapshotDeTareas(producto), sup)
		if err != nil {
			t.Fatal(err)
		}
		if len(pinturas) != 6 || bytes.Equal(pinturas[0].PNG, pinturas[1].PNG) {
			t.Fatalf("%d pinturas; quiero 3 superficies × 2 temas distintos", len(pinturas))
		}
		for _, p := range pinturas {
			cfg, err := png.DecodeConfig(bytes.NewReader(p.PNG))
			if err != nil || cfg.Width != int(p.Ancho*p.Escala) || cfg.Height != int(p.Alto*p.Escala) {
				t.Fatalf("%s: imagen %dx%d (%v)", p.Familia, cfg.Width, cfg.Height, err)
			}
			hay := map[string]int{}
			for _, z := range p.Zonas {
				hay[z.Tipo]++
				if z.X < 0 || z.Y < 0 || z.X+z.Ancho > p.Ancho+0.5 || z.Y+z.Alto > p.Alto+0.5 || z.Etiqueta == "" {
					t.Errorf("%s %s: zona %+v", producto, p.Familia, z)
				}
				if z.Tipo == widgets.ZonaAccion && (z.Ref == "" || z.Ancho < 40 || z.Alto < 30) {
					t.Errorf("%s %s: casilla demasiado pequeña: %+v", producto, p.Familia, z)
				}
				// La casilla mide 18 y empieza en el margen de 14: el lector pinta «✓» en el centro.
				if z.Tipo == widgets.ZonaAccion && z.X+z.Ancho/2 != 23 {
					t.Errorf("%s %s: la marca no caería sobre la casilla: %+v", producto, p.Familia, z)
				}
			}
			for tipo, n := range quiero[p.Familia] {
				if hay[tipo] != n {
					t.Errorf("%s %s: %d zonas %s; quiero %d (%v)", producto, p.Familia, hay[tipo], tipo, n, hay)
				}
			}
			if dir := os.Getenv("LIENZO_SALIDA"); dir != "" {
				nombre := producto + "-" + p.Familia + map[bool]string{true: "-oscuro.png", false: "-claro.png"}[p.Oscuro]
				if err := os.WriteFile(filepath.Join(dir, nombre), p.PNG, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if PintorDe("mail", contextoDePrueba()) != nil {
		t.Fatal("Mail no tiene diseño y dice que sí")
	}
}

// TestSinElHiloDeFyneNoSeEsperaMasDelPlazo: lanzada por iOS sin escena, la interfaz puede no
// correr; la ronda sigue y el lector pinta en nativo.
func TestSinElHiloDeFyneNoSeEsperaMasDelPlazo(t *testing.T) {
	test.NewTempApp(t)
	ctx, parar := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer parar()
	lento := func(Datos) fyne.CanvasObject { <-ctx.Done(); return nil }
	sup := []widgets.Superficie{{Familia: "small", Ancho: 40, Alto: 40, Escala: 1}, {Familia: "medium", Ancho: 40, Alto: 40, Escala: 1}}
	if _, err := pintorDe(lento, Contexto{})(ctx, widgets.Snapshot{}, sup); err == nil {
		t.Fatal("se da por pintado pasado el plazo")
	}
}
