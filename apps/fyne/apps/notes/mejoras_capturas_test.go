// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"os"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// menuDeLaNota abre el «…» de la nota `id` (de la tarjeta o, con `enArbol`, de la fila
// del árbol) colgado del primer «…» que se pinte, que es donde lo abre quien lo pulsa.
func menuDeLaNota(t *testing.T, p *Pantalla, w fyne.Window, id string, enArbol bool) {
	t.Helper()
	n, ok := p.nota(id)
	if !ok {
		t.Fatalf("no está la nota %q", id)
	}
	var mas fyne.CanvasObject
	recorrerInterno(w.Content(), func(x fyne.CanvasObject) {
		if b, ok := x.(*botonMas); ok && mas == nil {
			mas = b
		}
	})
	if mas == nil {
		t.Fatal("no se pinta ningún «…»")
	}
	p.abrirMenu(mas, p.menuNota(n, enArbol))
}

// TestCapturasDeLasMejoras saca las capturas de las páginas que cambian con las mejoras
// de Notepads, para mirarlas al lado de las de la web.
//
// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): las mejoras visuales se miran en captura. No guarda nada
// por sí sola —lo guardan las pruebas de cada mejora—: sin `SYTUE_CAPTURAS` se salta.
func TestCapturasDeLasMejoras(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS no hay capturas que sacar")
	}
	casos := []struct {
		nombre      string
		ancho, alto float32
		preparar    func(p *Pantalla)
	}{
		{"mejora-fijadas-vacia", 1280, 800, func(p *Pantalla) { p.vista, p.fijadas.Fase = VistaFijadas, Vacia }},
		{"mejora-fijadas-cargando", 1280, 800, func(p *Pantalla) { p.vista, p.fijadas.Fase = VistaFijadas, Cargando }},
		{"mejora-fijadas-fallo", 1280, 800, func(p *Pantalla) { p.vista, p.fijadas.Fase = VistaFijadas, Fallo }},
		{"mejora-archivo-vacio", 1280, 800, func(p *Pantalla) { p.vista = VistaArchivo }},
		{"mejora-papelera-vacia", 1280, 800, func(p *Pantalla) { p.vista, p.papelera.Fase = VistaPapelera, Vacia }},
		{"mejora-papelera-cargando", 360, 740, func(p *Pantalla) { p.vista, p.papelera.Fase = VistaPapelera, Cargando }},
		{"mejora-tareas-vacia", 1280, 800, func(p *Pantalla) {
			p.vista, p.tareas = VistaTareas, estadoTareas{fase: Vacia, estado: api.TareaAbierta}
		}},
		{"mejora-tareas-fallo", 360, 740, func(p *Pantalla) {
			p.vista, p.tareas = VistaTareas, estadoTareas{fase: Fallo, estado: api.TareaAbierta}
		}},
		{"mejora-compartidas-vacia", 1280, 800, func(p *Pantalla) { p.vista, p.comp.fase = VistaCompartidas, Vacia }},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p, w := montarCaptura(t, c.ancho, c.alto, "list")
			c.preparar(p)
			p.Repintar()
			capturar(t, w, c.nombre)
		})
	}
	// El «…» por secciones, de la tarjeta (la hoja del árbol) y de la fila del árbol.
	for _, c := range []struct {
		nombre  string
		enArbol bool
	}{{"mejora-menu-nota", false}, {"mejora-menu-arbol", true}} {
		t.Run(c.nombre, func(t *testing.T) {
			p, w := montarCaptura(t, 1280, 800, "tree")
			p.lienzo.Seleccionada = "n1"
			p.Repintar()
			menuDeLaNota(t, p, w, "n1", c.enArbol)
			capturar(t, w, c.nombre)
		})
	}
	// La hoja del árbol con «Ancho de lectura»: leyendo, escribiendo (la barra con
	// «Ancho completo» apagado) y con su «…», que ofrece volver a todo el ancho.
	for _, c := range []struct {
		nombre string
		ancho  float32
		hacer  func(p *Pantalla, w fyne.Window)
	}{
		{"mejora-ancho-lectura", 1600, func(*Pantalla, fyne.Window) {}},
		{"mejora-ancho-lectura-editor", 1600, func(p *Pantalla, _ fyne.Window) {
			n, _ := p.nota("n1")
			p.abrirEditor(n)
		}},
		{"mejora-ancho-lectura-menu", 1280, func(p *Pantalla, w fyne.Window) { menuDeLaNota(t, p, w, "n1", false) }},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p, w := montarCaptura(t, c.ancho, 900, "tree")
			for i := range p.notas {
				if p.notas[i].ID == "n1" {
					p.notas[i].Datos = []byte(`{"reading_width":true}`)
				}
			}
			p.lienzo.Seleccionada = "n1"
			p.Repintar()
			c.hacer(p, w)
			p.Repintar()
			capturar(t, w, c.nombre)
		})
	}
	// La hoja de «?», con los de Notepads (y la tecla de un estado) y los de la suite, y el
	// «…» del cuaderno que la ofrece.
	for _, c := range []struct {
		nombre      string
		ancho, alto float32
		menu        bool
	}{
		{"mejora-atajos", 1280, 900, false},
		{"mejora-atajos-telefono", 390, 844, false},
		{"mejora-atajos-menu", 1280, 800, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			p, w := montarCaptura(t, c.ancho, c.alto, "list")
			p.etiquetas[0].States[0].ID = "s1" // «1 — Prioridad: Alta»
			p.Repintar()
			if !c.menu {
				p.tecla('?')
				capturar(t, w, c.nombre)
				return
			}
			// El «…» de la barra del cuaderno, para colgar el menú de él.
			var mas fyne.CanvasObject
			recorrerInterno(w.Content(), func(x fyne.CanvasObject) {
				if b, ok := x.(*ui.BotonIcono); ok && b.Rotulo == p.tr.T("common.more", nil) {
					mas = b
				}
			})
			if mas == nil {
				t.Fatal("la barra no pinta su «…»")
			}
			p.abrirMenu(mas, p.barra.menuMas())
			capturar(t, w, c.nombre)
		})
	}
}
