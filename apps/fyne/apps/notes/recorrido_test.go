// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido/montaje"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestRecorridoConSesion pulsa todo lo que se ve con los datos del servicio falso y
// cierra con Escape cada modal que se abre (ver `ui/recorrido`).
func TestRecorridoConSesion(t *testing.T) {
	if dir := os.Getenv("SYTUE_CAPTURAS_PLAY"); dir != "" {
		capturarEscenasTiendaNotes(t, dir)
		// El recorrido cambia notas y preferencias; esta muestra parte de otra escena
		// sin volver a recorrerla ni avanzar la numeración de las fichas anteriores.
		p, w := montarCaptura(t, 1280, 800, "list")
		recorrido.AMedida(w)
		restaurar := ui.TactilDePrueba(w.Canvas().Size().Width < ui.CorteSM)
		defer restaurar()
		p.orden, p.enfoque, p.ocultarTerminadas = OrdenManual, "", false
		p.Repintar()
		w.Canvas().Focus(nil)
		fuente, destino := p.lienzo.vivas["n3"], p.lienzo.vivas["n1"]
		if fuente == nil || destino == nil {
			t.Fatal("falta una nota de la escena de arrastre")
		}
		fuente.arrastrando, destino.insercion = true, -1
		fuente.Refresh()
		destino.Refresh()
		escribirPNG(t, filepath.Join(dir, "notes-lista-arrastre.png"), w.Canvas().Capture())
		return
	}
	p, w := montarCaptura(t, 1280, 800, "columns")
	p.Repintar()
	montaje.ComprobarRotacion(t, w, "notes/tablero", iconos.Notes, true)
	recorrido.Comprobar(t, w, 400)
}

func montarEscenaTiendaNotes(t *testing.T, vista, seleccionada string) (*Pantalla, fyne.Window) {
	t.Helper()
	w := test.NewWindow(nil)
	w.SetPadded(false)
	t.Cleanup(w.Close)
	recorrido.AMedida(w)
	restaurar := ui.TactilDePrueba(w.Canvas().Size().Width < ui.CorteSM)
	t.Cleanup(restaurar)
	p := NuevaPantalla(trInterno(t), "es", nil, nil, w)
	w.SetContent(p.Objeto())
	recorrido.AMedida(w)
	hoy := time.Date(2026, 9, 24, 11, 0, 0, 0, time.UTC)
	padre := "tn1"
	c1 := DeCuaderno(api.Notebook{ID: "tc1", Title: "Lanzamiento v4", Color: "#0f766e", Layout: vista, NoteCount: 6})
	c2 := DeCuaderno(api.Notebook{ID: "tc2", Title: "Diseño de producto", Color: "#2563eb", NoteCount: 11})
	c3 := DeCuaderno(api.Notebook{ID: "tc3", Title: "Ideas y lecturas", Color: "#d97706", NoteCount: 8})
	c4 := DeCuaderno(api.Notebook{ID: "tc4", Title: "Diario cifrado", Color: "#334155", Encrypted: true, NoteCount: 5})
	notas := []api.Note{
		{
			ID: "tn1", NotebookID: "tc1", Kind: "text", Title: "Hoja de ruta Q4", Pinned: true, UpdatedAt: hoy, Col: 0, X: 24, Y: 24, Width: 320,
			Content: "<p>Hitos principales antes del cierre de trimestre:</p><ul><li>Publicación en las cinco tiendas oficiales</li><li>Copias cifradas sin conexión en móvil y escritorio</li><li>Modo oscuro y accesibilidad verificados</li></ul>",
			States:  []api.NoteState{{TagID: "t1", StateID: "s1", Name: "Prioritaria", TagName: "Prioridad", Color: "#b0413a"}},
		},
		{
			ID: "tn2", NotebookID: "tc1", Kind: "text", Title: "Notas del comité de diseño", GroupID: &padre, UpdatedAt: hoy.Add(-2 * time.Hour), Col: 0, X: 368, Y: 24, Width: 320,
			Content: "<p>Paleta neutra en tres grises fríos sin tinte. Unificar botones primarios e iconos en barra lateral.</p>",
			States:  []api.NoteState{{TagID: "t2", StateID: "s3", Name: "Aprobada", TagName: "Estado", Color: "#16794a"}},
		},
		{ID: "tn3", NotebookID: "tc1", Kind: "todo", Title: "Revisar traducciones en los 19 idiomas", Checked: true, UpdatedAt: hoy.Add(-3 * time.Hour), Col: 1, X: 712, Y: 24, Width: 300},
		{ID: "tn4", NotebookID: "tc1", Kind: "todo", Title: "Subir nuevas capturas de producto y galería", Checked: false, UpdatedAt: hoy.Add(-4 * time.Hour), Col: 1, X: 712, Y: 120, Width: 300},
		{
			ID: "tn5", NotebookID: "tc1", Kind: "text", Title: "Viaje a Lisboa — agenda", UpdatedAt: hoy.Add(-6 * time.Hour), Col: 2, X: 24, Y: 280, Width: 320,
			Content: "<p><b>Martes 29:</b> reunión con el estudio en Chiado a las 11:30 y comida con clientes a las 14:00.</p><p>Llevar presentación offline en Diapos.</p>",
		},
		{
			ID: "tn6", NotebookID: "tc1", Kind: "text", Title: "Ideas para próximas versiones", UpdatedAt: hoy.Add(-24 * time.Hour), Col: 2, X: 368, Y: 240, Width: 320,
			Content: "<ul><li>Plantillas de reunión y actas rápidas</li><li>Búsqueda instantánea en cuadernos cifrados</li><li>Atajos personalizables en teclado</li></ul>",
			States:  []api.NoteState{{TagID: "t2", StateID: "s4", Name: "En estudio", TagName: "Estado", Color: "#2563eb"}},
		},
	}
	if vista == "free" && w.Canvas().Size().Width < ui.CorteSM {
		c1 = DeCuaderno(api.Notebook{ID: "tc2", Title: "Diseño de producto", Color: "#2563eb", Layout: "columns", NoteCount: 4})
		notas = []api.Note{
			{ID: "td1", NotebookID: "tc2", Kind: "todo", Title: "Validar contraste AA en tarjetas y botones", Checked: true, UpdatedAt: hoy, Col: 0},
			{ID: "td2", NotebookID: "tc2", Kind: "todo", Title: "Ajustar espaciado en listas táctiles", Checked: true, UpdatedAt: hoy.Add(-time.Hour), Col: 0},
			{ID: "td3", NotebookID: "tc2", Kind: "todo", Title: "Revisar iconos de barra en modo oscuro", Checked: false, UpdatedAt: hoy.Add(-2 * time.Hour), Col: 0},
			{
				ID: "td4", NotebookID: "tc2", Kind: "text", Title: "Guía de tipografía europea", UpdatedAt: hoy.Add(-4 * time.Hour), Col: 0,
				Content: "<p>Figtree para interfaz y títulos, con soporte completo de diacríticos en los 26 idiomas de la Unión Europea.</p>",
				States:  []api.NoteState{{TagID: "t2", StateID: "s3", Name: "Aprobada", TagName: "Estado", Color: "#16794a"}},
			},
		}
	}
	p.cuadernos, p.activo = []Cuaderno{c1, c2, c3, c4}, c1
	p.lateral.Fase = Exito
	p.notas, p.lienzo.Fase = DeNotas(notas), Exito
	p.lienzo.Seleccionada = seleccionada
	p.etiquetas = []api.Tag{
		{ID: "t1", Name: "Prioridad", States: []api.TagState{
			{ID: "s1", Name: "Prioritaria", Color: "#b0413a", Shortcut: "1"},
			{ID: "s2", Name: "Normal", Color: "#16794a", Shortcut: "2"},
		}},
		{ID: "t2", Name: "Estado", States: []api.TagState{
			{ID: "s3", Name: "Aprobada", Color: "#16794a", Shortcut: "3"},
			{ID: "s4", Name: "En estudio", Color: "#2563eb", Shortcut: "4"},
		}},
	}
	p.Repintar()
	w.Canvas().Focus(nil)
	return p, w
}

func capturarEscenasTiendaNotes(t *testing.T, dir string) {
	t.Helper()
	for _, esc := range []struct {
		nombre, vista, sel string
	}{
		{"901-columnas", "columns", ""},
		{"902-lista", "list", "tn1"},
		{"903-arbol", "tree", "tn1"},
		{"904-libre", "free", ""},
	} {
		_, w := montarEscenaTiendaNotes(t, esc.vista, esc.sel)
		recorrido.GuardarEscena(t, w, dir, esc.nombre)
	}
}
