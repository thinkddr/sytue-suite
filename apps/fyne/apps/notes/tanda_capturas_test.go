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
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// pulsarRotulo pulsa el primer botón con ese texto, en lo de encima o en la ventana.
func pulsarRotulo(t *testing.T, w fyne.Window, rotulo string) {
	t.Helper()
	for _, raiz := range []fyne.CanvasObject{w.Canvas().Overlays().Top(), w.Content()} {
		var b *ui.Boton
		recorrerInterno(raiz, func(o fyne.CanvasObject) {
			if x, ok := o.(*ui.Boton); ok && b == nil && x.Texto == rotulo && x.Visible() {
				b = x
			}
		})
		if b != nil {
			b.AlPulsar()
			return
		}
	}
	t.Errorf("no hay ningún botón «%s»", rotulo)
}

// TestCapturasDeLaTanda saca lo que cambió de aspecto con las funciones y mejoras de la tanda,
// en los dos temas y en los dos anchos. Sin `SYTUE_CAPTURAS` se salta.
func TestCapturasDeLaTanda(t *testing.T) {
	if os.Getenv("SYTUE_CAPTURAS") == "" {
		t.Skip("sin SYTUE_CAPTURAS no hay capturas que sacar")
	}
	foto := image.NewNRGBA(image.Rect(0, 0, 480, 270))
	for y := range 270 {
		for x := range 480 {
			foto.Set(x, y, color.NRGBA{R: uint8(x * 255 / 480), G: 120, B: uint8(y * 255 / 270), A: 255})
		}
	}
	var crudo bytes.Buffer
	if err := png.Encode(&crudo, foto); err != nil {
		t.Fatal(err)
	}
	url := "data:image/png;base64," + base64.StdEncoding.EncodeToString(crudo.Bytes())
	adjuntos := `{"attachments":[{"id":"f1","name":"plano-del-salon-con-las-medidas.png","size":248312,"type":"image/png","dataUrl":"` + url + `"},` +
		`{"id":"f2","name":"contrato-de-alquiler-firmado-2026.pdf","size":948312,"type":"application/pdf","dataUrl":"data:application/pdf;base64,AA=="},` +
		`{"id":"f3","name":"cocina.png","size":900,"type":"image/png","dataUrl":"` + url + `"}]}`
	larga := "<h2>Antes de salir</h2>" + strings.Repeat("<p>Apuntar los contadores y avisar a la gestoría con dos semanas de margen.</p>", 14) +
		"<h2>El día de la mudanza</h2>" + strings.Repeat("<p>Las llaves, primero al portero y luego al casero.</p>", 14) +
		"<h3>La furgoneta</h3>" + strings.Repeat("<p>Recogerla a las ocho.</p>", 10) + "<h2>Gastos</h2>" + strings.Repeat("<p>Uno.</p>", 8)

	sobre := func(p *Pantalla, i int, f func(*api.Note)) {
		n := p.notas[i].Crudo
		f(&n)
		p.notas[i] = DeNota(n)
	}
	dia := func(vista string) func(*Pantalla) {
		return func(p *Pantalla) {
			hoy := "2026-10-01"
			nota := func(id, d, kind, titulo string, hecha bool) api.Note {
				return api.Note{ID: id, NotebookID: "d-" + d, Kind: kind, Title: titulo, Checked: hecha}
			}
			dias := map[string]api.DailyDay{
				"2026-09-28": {Date: "2026-09-28", Total: 2, Pending: 1, Notes: []api.Note{nota("a", "2026-09-28", "todo", "Enviar el presupuesto", false), nota("b", "2026-09-28", "text", "Reunión del jueves", false)}},
				hoy: {Date: hoy, Total: 5, Pending: 1, Notes: []api.Note{
					nota("c", hoy, "todo", "Revisar el contrato del local nuevo", true), nota("d", hoy, "text", "Ideas para la presentación", false),
					nota("g", hoy, "todo", "Comprar cajas", false), nota("h", hoy, "text", "Llamada con Marta", false), nota("i", hoy, "text", "Otra más", false),
				}},
				"2026-10-15": {Date: "2026-10-15", Total: 1, Pending: 1, Notes: []api.Note{nota("e", "2026-10-15", "todo", "Comprar fruta", false)}},
			}
			d := DeCuaderno(api.Notebook{ID: "d-" + hoy, Title: "1 de octubre de 2026", Layout: "list", DailyDate: hoy, Color: "#86198f"})
			p.svc = nil
			p.cuadernos, p.activo = append(p.cuadernos, d), d
			p.notas = DeNotas(dias[hoy].Notes)
			p.dia.vista, p.dia.dias = vista, dias
			p.dia.marcas = map[string]api.DailyDay{"2026-09-28": dias["2026-09-28"]}
		}
	}
	// marcas es una nota de cada clase, para ver todas las marcas juntas (casos «iconos-…»).
	marcas := func(p *Pantalla) {
		n := func(id, tipo, titulo, contenido string, f func(*api.Note)) Nota {
			x := api.Note{ID: id, NotebookID: "c1", Kind: tipo, Title: titulo, Content: contenido}
			if f != nil {
				f(&x)
			}
			return DeNota(x)
		}
		p.notas = []Nota{
			n("i1", "text", "Presupuesto", "<p>Pedir tres.</p>", func(x *api.Note) { x.Pinned = true }),
			n("i2", "todo", "Avisar al casero", "<p>Por escrito.</p>", nil),
			n("i3", "todo", "Comprar cajas", "", func(x *api.Note) { x.Checked = true }),
			n("i4", "link", "Empresa de mudanzas", "", func(x *api.Note) { x.Data = []byte(`{"url":"https://mudanzas.example.eu"}`) }),
			n("i5", "text", "Con su icono y un título que en un teléfono no cabe en una línea", "<p>Texto.</p>", func(x *api.Note) { x.Data = []byte(`{"icon":"todo"}`) }),
			n("i6", "text", "Casillas dentro", `<div class="task-row"><input type="checkbox"><span>Una</span></div><div class="task-row"><input type="checkbox" checked><span>Dos</span></div>`,
				func(x *api.Note) {
					x.States = []api.NoteState{{TagID: "t1", StateID: "s1", Name: "Alta", Color: "#b0413a"}}
				}),
			n("i7", "text", "Con archivo", "", func(x *api.Note) { x.Data = []byte(adjuntos) }),
		}
		p.ponerRecordatorios(map[string]api.NoteReminder{"i2": {NoteID: "i2", NotebookID: "c1", DueAt: time.Now().AddDate(0, 0, 3), RRule: "FREQ=WEEKLY"}})
	}
	hits := []api.NoteHit{
		{ID: "n1", NotebookID: "c1", Notebook: "Mudanza", Kind: "text", Title: "Presupuesto", Snippet: "Pedir tres presupuestos a empresas de mudanza.", UpdatedAt: time.Now()},
		{ID: "n9", NotebookID: "c2", Notebook: "Trabajo", Kind: "todo", Title: "Presupuesto anual", Snippet: "Sin cerrar.", UpdatedAt: time.Now()},
		{ID: "n8", NotebookID: "c2", Notebook: "Trabajo", Kind: "text", Title: "Presupuesto viejo", Snippet: "De hace años.", UpdatedAt: time.Now().AddDate(-1, 0, 0)},
	}
	papelera := func(p *Pantalla) {
		p.vista, p.papelera.Fase = VistaPapelera, Exito
		for i := range 9 {
			p.papelera.Notas = append(p.papelera.Notas, DeNota(api.Note{ID: fmt.Sprint("x", i), Kind: "text", Title: fmt.Sprint("Borrador ", i), Content: "<p>Texto del borrador, para leerlo.</p>"}))
		}
	}
	muchos := func(p *Pantalla) {
		for i := range 9 {
			p.cuadernos = append(p.cuadernos, DeCuaderno(api.Notebook{ID: fmt.Sprint("m", i), Title: fmt.Sprint("Proyecto ", i), OwnerSub: "ana"}))
		}
	}
	nada := func(*Pantalla) {}
	ver := func() image.Image { return foto }
	casos := []struct {
		nombre, vista string
		antes         func(p *Pantalla)
		luego         func(p *Pantalla, w fyne.Window)
	}{
		{"mes", "list", dia(VistaMes), nil},
		{"semana", "list", dia(VistaSem), nil},
		{"dia", "list", dia(VistaDia), nil},
		{"buscar-recientes", "list", func(p *Pantalla) {
			p.vista, p.busqueda.Fase = VistaBusqueda, Vacia
			p.recuerdos.busquedas = []string{"presupuesto", "contrato de alquiler", "#casa"}
			p.busqueda.Recientes = p.recuerdos.busquedas
		}, nil},
		{"buscar-filtros", "list", func(p *Pantalla) {
			p.vista, p.busqueda.Fase, p.busqueda.Consulta, p.busqueda.Buscada = VistaBusqueda, Exito, "presupuesto", "presupuesto"
			p.busqueda.Resultados = hits
			p.busqueda.filtro.Tipo = "text"
		}, nil},
		{"papelera", "list", papelera, nil},
		{"papelera-leer", "list", papelera, func(p *Pantalla, _ fyne.Window) { p.leerDeLaPapelera(p.papelera.Notas[0]) }},
		{"favoritos", "list", func(p *Pantalla) { p.recuerdos.favoritos, p.cajon = []string{"c2", "c3"}, true }, nil},
		{"concentrado", "list", nada, func(p *Pantalla, _ fyne.Window) { p.alternarConcentracion() }},
		{
			"archivos", "list", func(p *Pantalla) { sobre(p, 0, func(n *api.Note) { n.Data = []byte(adjuntos) }) },
			func(p *Pantalla, _ fyne.Window) {
				p.dialogoArchivos()
				time.Sleep(400 * time.Millisecond) // las miniaturas llegan de su rutina
			},
		},
		{"archivos-vacio", "list", nada, func(p *Pantalla, _ fyne.Window) { p.dialogoArchivos() }},
		{"visor-varias", "list", nada, func(p *Pantalla, _ fyne.Window) {
			p.verImagenes([]imagenDeVisor{{img: ver, alt: "Plano"}, {img: ver, alt: "Cocina"}, {img: ver}}, 1)
		}},
		{"reemplazar", "list", nada, func(p *Pantalla, w fyne.Window) {
			p.dialogoReemplazar()
			recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
				if e, ok := o.(*ui.Entrada); ok && e.Rotulo == p.tr.T("editor.find", nil) {
					e.PonerTexto("presupuesto")
				}
			})
		}},
		{"fijadas", "list", func(p *Pantalla) {
			p.vista, p.fijadas.Fase = VistaFijadas, Exito
			p.fijadas.Notas = hits
		}, nil},
		{"tamano", "list", nada, func(p *Pantalla, _ fyne.Window) { p.dialogoTamanoTexto() }},
		{"tamano-grande", "list", func(p *Pantalla) { p.recuerdos.texto = "xl" }, nil},
		{"autobloqueo", "list", nada, func(p *Pantalla, _ fyne.Window) { p.dialogoAutobloqueo() }},
		{"objetivo", "tree", func(p *Pantalla) {
			sobre(p, 0, func(n *api.Note) { n.Data = []byte(`{"objetivo_palabras":40}`) })
			p.lienzo.Seleccionada = "n1"
		}, func(p *Pantalla, _ fyne.Window) { n, _ := p.nota("n1"); p.abrirEditor(n); p.Repintar() }},
		{
			"objetivo-dialogo", "tree", func(p *Pantalla) { p.lienzo.Seleccionada = "n1" },
			func(p *Pantalla, _ fyne.Window) { p.dialogoObjetivo("n1", nil) },
		},
		{"indice", "tree", func(p *Pantalla) {
			sobre(p, 0, func(n *api.Note) { n.Content = larga })
			p.AppURL = func(string) string { return "https://notes.sytue.eu" }
			p.lienzo.Seleccionada, p.lienzo.Indice = "n1", "n1"
		}, func(p *Pantalla, w fyne.Window) {
			p.Repintar()
			p.desplazador.ScrollToOffset(fyne.NewPos(0, 60))
			fila := p.lienzo.vivas["n1"].filasIndice[1]
			w.Canvas().Focus(fila)
		}},
		{"filtro", "list", func(p *Pantalla) {
			p.barra.Filtrando = true
			p.filtro, p.filtroEstado = "presupuesto", "s1"
		}, nil},
		{"filtro-etiqueta", "columns", func(p *Pantalla) { p.filtroEstado = "s1" }, nil},
		{"recordatorio", "list", nada, func(p *Pantalla, w fyne.Window) {
			p.dialogoRecordatorio(p.notas[0])
			puesta := false
			recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
				if e, ok := o.(*ui.Entrada); ok && !puesta {
					puesta = true
					e.PonerTexto(ui.EscribirFecha(time.Now().AddDate(0, 0, -2)))
				}
			})
			pulsarRotulo(t, w, p.tr.T("common.save", nil))
		}},
		{"posponer", "list", nada, func(p *Pantalla, _ fyne.Window) { p.dialogoPosponer(p.notas[2].Crudo) }},
		{"mover", "list", muchos, func(p *Pantalla, _ fyne.Window) { p.elegirDestino(func(Cuaderno) error { return nil }) }},
		{"etiqueta-falta", "list", nada, func(p *Pantalla, w fyne.Window) {
			p.abrirEtiquetas(nuevaEtiqueta())
			pulsarRotulo(t, w, p.tr.T("common.save", nil))
		}},
		{"cola", "list", func(p *Pantalla) {
			conColaSinRed(p)
			p.cola[1].In.Title = "Comprar el regalo de Lucía, que cumple años el jueves, y preguntar en la tienda si lo envuelven y si se puede cambiar después"
		}, nil},
		{"arbol-fallo", "tree", func(p *Pantalla) { p.notas, p.lienzo.Fase = nil, Fallo }, nil},
		{"ir-a-crear", "list", nada, func(p *Pantalla, w fyne.Window) {
			p.abrirIrA()
			recorrerInterno(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
				if e, ok := o.(*ui.Entrada); ok {
					e.PonerTexto("Presupuesto")
				}
			})
		}},
		{"juntar", "list", func(p *Pantalla) {
			p.empezarLote()
			p.lote.marcadas["n1"], p.lote.marcadas["n2"] = true, true
		}, nil},
		{"iconos-lista", "list", marcas, nil},
		{"iconos-tarjetas", "columns", marcas, nil},
		{"iconos-arbol", "tree", marcas, nil},
		{"iconos-lateral", "list", func(p *Pantalla) { marcas(p); p.cajon = true }, nil},
		{"iconos-elegir", "list", func(p *Pantalla) { marcas(p); p.empezarLote() }, nil},
		{"iconos-tareas", "list", func(p *Pantalla) {
			p.vista, p.tareas = VistaTareas, estadoTareas{fase: Exito, estado: api.TareaAbierta, lista: []api.Tarea{
				{ID: "t1", NotebookID: "c1", Kind: "todo", Title: "Llamar a la gestoría", Notebook: "Mudanza"},
				{ID: "t2", NotebookID: "c2", Kind: "todo", Title: "Reservar la furgoneta", Notebook: "Trabajo"},
			}}
		}, nil},
		{"iconos-resultados", "list", func(p *Pantalla) {
			p.vista, p.busqueda.Consulta, p.busqueda.Buscada, p.busqueda.Fase, p.busqueda.Resultados = VistaBusqueda, "presupuesto", "presupuesto", Exito, hits
		}, nil},
	}
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		for _, tam := range []fyne.Size{{Width: 1280, Height: 860}, {Width: 390, Height: 844}, {Width: 360, Height: 740}} {
			for _, c := range casos {
				if tam.Width == 360 && !strings.HasPrefix(c.nombre, "iconos") && c.nombre != "semana" && c.nombre != "dia" {
					continue
				}
				nombre := fmt.Sprintf("tanda-%s-%d-%s", c.nombre, int(tam.Width), map[tema.Variante]string{tema.Claro: "claro", tema.Oscuro: "oscuro"}[v])
				t.Run(nombre, func(t *testing.T) {
					conTema(t, v)
					p, w := montarCaptura(t, tam.Width, tam.Height, c.vista)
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
	// La comparación de versiones, suelta: en el diálogo la pide el servicio.
	for _, ancho := range []float32{640, 340} {
		t.Run(fmt.Sprint("cambios-", ancho), func(t *testing.T) {
			_, w := montarCaptura(t, ancho, 420, "list")
			w.SetContent(container.NewVScroll(cajaCambios(trInterno(t), cambiosEntre(
				textoComparado{"Mudanza", "<p>Pedir tres presupuestos.</p><p>Avisar al casero antes del día quince de este mes, por escrito, y guardar una copia de la carta en la carpeta azul.</p><p>Uno.</p><p>Dos.</p><p>Tres.</p><p>Cuatro.</p><p>Cinco.</p>"},
				textoComparado{"Mudanza de octubre", "<p>Pedir cuatro presupuestos.</p><p>Uno.</p><p>Dos.</p><p>Tres.</p><p>Cuatro.</p><p>Cinco.</p><p>Comprar cinta.</p>"}), tema.Claro)))
			capturar(t, w, fmt.Sprint("tanda-cambios-", ancho))
		})
	}
}
