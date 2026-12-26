// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLasCapturasDeLoQueSeLee saca lo que se añadió para leer y ordenar notas —la franja de la
// hoja, el pie y el visor de las imágenes, la elección múltiple, el tablero, los recordatorios—
// en los dos temas, en escritorio y en teléfono. Sin `SYTUE_CAPTURAS` se salta: lo que hacen lo
// guardan sus pruebas.
func TestLasCapturasDeLoQueSeLee(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS no hay capturas que sacar")
	}
	foto := image.NewNRGBA(image.Rect(0, 0, 1600, 900))
	for y := range 900 {
		for x := range 1600 {
			foto.Set(x, y, color.NRGBA{R: uint8(x * 255 / 1600), G: 120, B: uint8(y * 255 / 900), A: 255})
		}
	}
	var png64 bytes.Buffer
	if err := png.Encode(&png64, foto.SubImage(image.Rect(0, 0, 480, 270))); err != nil {
		t.Fatal(err)
	}
	guia := api.Note{
		ID: "n9", NotebookID: "c1", Kind: "text", Title: "Guía de la mudanza",
		Data: []byte(`{"bloqueada":true,"attachments":[{"id":"f1","name":"plano.png","size":900,"type":"image/png","dataUrl":"data:image/png;base64,` + base64.StdEncoding.EncodeToString(png64.Bytes()) + `"}]}`),
		Content: `<h2>Antes de salir</h2><p>Apuntar los contadores y avisar a la <b>gestoría</b> con dos semanas.</p>` +
			`<div class="task-row"><input type="checkbox" checked>Pedir las cajas</div><div class="task-row"><input type="checkbox">Cerrar el agua</div>` +
			`<p><img src="` + EsquemaAdjunto + `f1" alt="El plano del salón, con las medidas de cada pared" width="480"></p>` +
			`<h3>La puerta del garaje</h3><pre>abrir --puerta=garaje
cerrar --puerta=garaje --espera=30</pre>` +
			`<h2>Gastos</h2><table><tbody><tr><th>Cuarto</th><th>Cajas</th></tr><tr><td>Cocina</td><td>12</td></tr><tr><td>Salón</td><td>7</td></tr></tbody></table>`,
	}
	hoja := func(p *Pantalla) {
		p.activo.Vista = VistaArbol
		p.notas = append([]Nota{DeNota(guia)}, p.notas...)
		p.notas[0].Doc.Imagenes = func(string) image.Image { return foto }
		p.lienzo.Seleccionada = "n9"
	}
	elegir := func(p *Pantalla) {
		p.notas[3].Datos = []byte(`{"bloqueada":true}`)
		p.empezarLote()
		p.lote.marcadas["n1"], p.lote.marcadas["n4"] = true, true
	}
	casos := []struct {
		nombre string
		antes  func(p *Pantalla)
		luego  func(p *Pantalla, w fyne.Window)
	}{
		{"hoja", hoja, nil},
		{"hoja-indice", func(p *Pantalla) { hoja(p); p.lienzo.Indice = "n9" }, nil},
		{"hoja-menu", hoja, func(p *Pantalla, w fyne.Window) { menuDeLaNota(t, p, w, "n9", false) }},
		{"visor", hoja, func(p *Pantalla, _ fyne.Window) { p.ampliarImagen(foto, "El plano del salón") }},
		{"elegir", elegir, nil},
		{"elegir-nada", (*Pantalla).empezarLote, nil},
		{"tablero", func(p *Pantalla) { p.verTablero("t1") }, nil},
		{"recordatorios", func(p *Pantalla) {
			p.vista, p.recordadas = VistaRecordatorios, estadoRecordadas{fase: Exito}
			ahora := time.Now()
			p.recordatorios = map[string]api.NoteReminder{
				"n1": {NoteID: "n1", NotebookID: "c1", DueAt: ahora.Add(-26 * time.Hour)},
				"n3": {NoteID: "n3", NotebookID: "c1", DueAt: ahora.Add(time.Minute)},
				"n4": {NoteID: "n4", NotebookID: "c1", DueAt: ahora.Add(72 * time.Hour), AllDay: true},
			}
		}, nil},
		{"recordatorios-vacio", func(p *Pantalla) { p.vista, p.recordadas = VistaRecordatorios, estadoRecordadas{fase: Exito} }, nil},
		{"nueva-tarea", func(p *Pantalla) {
			p.vista, p.tareas = VistaTareas, estadoTareas{fase: Vacia, estado: api.TareaAbierta}
		}, func(p *Pantalla, _ fyne.Window) { p.dialogoNuevaTarea() }},
		{"ir-a", func(p *Pantalla) {
			p.recuerdos.recientes = []Reciente{{Cuaderno: "c2", Titulo: "Trabajo"}, {Cuaderno: "c1", Nota: "n4", Titulo: "Direcciones"}}
		}, func(p *Pantalla, _ fyne.Window) { p.abrirIrA() }},
		{"imagen-menu", hoja, func(p *Pantalla, _ fyne.Window) {
			n := p.notas[0].Crudo
			n.Data = bytes.Replace(n.Data, []byte(`"bloqueada":true,`), nil, 1)
			p.notas[0] = DeNota(n)
			p.abrirEditor(p.notas[0])
			z := p.edicion.editor.zona
			for y := float32(0); y < z.Size().Height; y += 8 {
				if en := fyne.NewPos(z.pxIzq()+30, y); z.tocarEspecial(en) {
					return
				}
			}
			t.Error("no hay imagen que pulsar")
		}},
	}
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		for _, tam := range []fyne.Size{{Width: 1280, Height: 860}, {Width: 390, Height: 844}} {
			for _, c := range casos {
				nombre := fmt.Sprintf("leer-%s-%d-%s", c.nombre, int(tam.Width), map[tema.Variante]string{tema.Claro: "claro", tema.Oscuro: "oscuro"}[v])
				t.Run(nombre, func(t *testing.T) {
					conTema(t, v)
					p, w := montarCaptura(t, tam.Width, tam.Height, "list")
					// Con servicio: sin él todo es de solo lectura.
					p.svc = api.NewNotes("http://127.0.0.1:9", nil, nil)
					p.Yo = func() string { return "ana" }
					c.antes(p)
					p.Repintar()
					if c.luego != nil {
						c.luego(p, w)
					}
					capturar(t, w, nombre)
				})
			}
		}
	}
}
