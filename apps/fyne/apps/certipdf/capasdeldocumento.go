// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// CapaDocumento es un grupo de contenido opcional (OCG), en el orden de la lista del documento.
type CapaDocumento struct {
	ID      int    `json:"id"`
	Nombre  string `json:"nombre"`
	Visible bool   `json:"visible"`
	// Nivel es lo hondo que cuelga de otras, y Grupo el título que la abarca.
	Nivel int    `json:"nivel"`
	Grupo string `json:"grupo"`
	// Bloqueada: quien la hizo no quiere que se encienda ni se apague.
	Bloqueada bool `json:"bloqueada"`
	Sube      bool `json:"sube"`
	Baja      bool `json:"baja"`
}

// capaQueSeVa es el sitio de la que se borra o se junta, y el documento en el que estaba.
type capaQueSeVa struct {
	lugar int
	de    *Contenido
}

// capas es `CapasDelDocumento.tsx`: qué capas se ven, y lo que se hace con cada una o con todas.
// Los mandos son los mismos al rehacer la lista, así que tras un cambio el foco sigue en su capa.
func (e *panelEditar) capas(ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// Los números de las capas son los del documento que se leyó: mientras se lee otro, no valen.
	quieto := e.l.trabajando() || e.cargando
	capas := e.analisis.Capas
	dentro := ancho - 2*tema.Borde - 2*tema.Espacio(2)
	filas := make([]fyne.CanvasObject, 0, len(capas)+2)
	for i, c := range capas {
		sangria := tema.Espacio(4) * float32(min(max(c.Nivel, 0), 2))
		if c.Grupo != "" {
			if i == 0 || capas[i-1].Grupo != c.Grupo {
				filas = append(filas, container.New(ui.Margen{Izq: sangria, Arr: tema.Espacio(1)},
					ui.NuevoParrafo(c.Grupo, tema.Texto2XS, ui.Normal, "text-muted", v).A(dentro-sangria)))
			}
			// Las del grupo, un paso más adentro que su título.
			sangria += tema.Espacio(4)
		}
		filas = append(filas, container.New(ui.Margen{Izq: sangria}, e.filaDeCapa(i, dentro-sangria, quieto)))
	}
	aplanar := mandoDe(&e.mandos, "aplanar", func() *Accion {
		return botonPanel(e.t("pdf.layer.flatten"), tema.Texto2XS, tema.Espacio(1), func() {
			e.cambiarCapas(map[string]any{"hacer": "aplanar"})
		})
	})
	aplanar.Inerte = quieto
	aplanar.Refresh()
	filas = append(filas,
		container.New(ui.Margen{Arr: tema.Espacio(2), Abj: tema.Espacio(1)},
			ui.NuevoParrafo(e.t("pdf.layer.flattenHint"), tema.Texto2XS, ui.Normal, "text-muted", v).A(dentro)),
		container.New(alPrincipio{}, aplanar))
	return nuevaLeyenda(e.t("pdf.edit.layers"), container.New(ui.Columna{}, filas...), ancho)
}

// filaDeCapa es su casilla, que reescribe cuáles se ven, y el botón de su menú.
func (e *panelEditar) filaDeCapa(i int, ancho float32, quieto bool) fyne.CanvasObject {
	capas := e.analisis.Capas
	c := capas[i]
	id := strconv.Itoa(c.ID)
	nombre := e.nombreDeCapa(c)

	menu := mandoDe(&e.mandos, "menu "+id, func() *ui.BotonIcono { return botonBarra(iconos.Puntos, "", ui.LadoIconoSM, 14, nil) })
	menu.Rotulo = e.l.t("pdf.layer.options", i18n.Vars{"v": nombre})
	// Sin soltar el foco: con el teclado, el menú lo devuelve aquí al cerrarse.
	menu.AlPulsar = func() { e.menuDeCapa(i, quieto).Mostrar(menu) }

	casilla := mandoDe(&e.mandos, "ver "+id, func() *casillaNativa { return nuevaCasillaNativa("", false, nil) })
	casilla.esc, casilla.hueco, casilla.tinta = tema.TextoXS, tema.Espacio(2), "text"
	casilla.ancho = ancho - menu.MinSize().Width - tema.Espacio(1)
	casilla.rotulo, casilla.Nombre = nombre, nombre
	casilla.marcada, casilla.Inerte = c.Visible, quieto || c.Bloqueada
	casilla.AlCambiar = func(marcado bool) {
		var visibles []string
		for _, x := range capas {
			if x.ID == c.ID && marcado || x.ID != c.ID && x.Visible {
				visibles = append(visibles, strconv.Itoa(x.ID))
			}
		}
		e.aplicarCapas(map[string]string{"visibles": strings.Join(visibles, ",")})
	}
	casilla.Refresh()
	return container.New(aLosLados{}, casilla, menu)
}

func (e *panelEditar) nombreDeCapa(c CapaDocumento) string {
	if c.Nombre == "" {
		return e.t("pdf.edit.layerUnnamed")
	}
	return c.Nombre
}

// menuDeCapa es lo que se puede hacer con la capa que está en ese sitio.
func (e *panelEditar) menuDeCapa(i int, quieto bool) *ui.Menu {
	capas := e.analisis.Capas
	c := capas[i]
	opcion := func(texto string, inerte bool, f func()) *ui.ElementoMenu {
		x := ui.NuevoElementoMenu(texto, iconos.Ninguno, f)
		x.Denso, x.Inerte = true, quieto || inerte
		return x
	}
	cambiar := func(hacer string, mas map[string]any) func() {
		return func() {
			cambio := map[string]any{"hacer": hacer, "capas": []int{c.ID}}
			for k, v := range mas {
				cambio[k] = v
			}
			// Si se va, el foco pasa a la que queda en su sitio.
			if hacer == "borrar" || hacer == "juntar" {
				e.seVa = capaQueSeVa{i, e.de}
			}
			e.cambiarCapas(cambio)
		}
	}
	borrar := opcion(e.t("pdf.layer.deleteAll"), false, cambiar("borrar", nil))
	borrar.Peligro = true
	filas := []fyne.CanvasObject{
		opcion(e.t("file.rename"), false, func() {
			e.l.pant.preguntar(e.t("pdf.layer.name"), c.Nombre, true, func(nombre string) {
				if nombre = strings.TrimSpace(nombre); nombre != "" && nombre != c.Nombre {
					cambiar("renombrar", map[string]any{"nombre": nombre})()
				}
			})
		}),
		opcion(e.t("common.moveUp"), !c.Sube, cambiar("mover", map[string]any{"pasos": -1})),
		opcion(e.t("common.moveDown"), !c.Baja, cambiar("mover", map[string]any{"pasos": 1})),
		borrar,
	}
	if len(capas) > 1 {
		filas = append(filas, ui.NuevoSeparadorMenu())
	}
	for k, x := range capas {
		if k != i {
			rotulo := e.l.t("pdf.layer.mergeWith", i18n.Vars{"v": e.nombreDeCapa(x)})
			filas = append(filas, opcion(rotulo, false, cambiar("juntar", map[string]any{"con": x.ID})))
		}
	}
	m := ui.NuevoMenu(filas...)
	m.Rotulo = e.l.t("pdf.layer.options", i18n.Vars{"v": e.nombreDeCapa(c)})
	return m
}

func (e *panelEditar) cambiarCapas(cambio map[string]any) {
	b, err := json.Marshal(cambio)
	if err != nil {
		return
	}
	e.aplicarCapas(map[string]string{"cambio": string(b)})
}

func (e *panelEditar) aplicarCapas(campos map[string]string) {
	if p := e.l.pant; p != nil {
		p.Aplicar(api.PDFCambio{Op: "capas", Campos: campos}, e.t("pdf.saved.annotated"), func(hecho bool) {
			if !hecho {
				e.seVa = capaQueSeVa{}
			}
		})
	}
}

// recogerFoco: la capa que tenía el teclado puede haber dejado de estar, y al reescribirse el
// documento otra puede llevar su número. Pasa a la que queda en su sitio.
func (e *panelEditar) recogerFoco() {
	if e.cargando {
		return
	}
	seFue := e.seVa.de != nil && e.seVa.de != e.de
	lugar := 0
	if seFue {
		lugar, e.seVa = e.seVa.lugar, capaQueSeVa{}
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(e.vista)
	if c == nil || c.Focused() == nil {
		return
	}
	if f := c.Focused(); !e.mandos.perdido(f) && (!seFue || !e.mandos.tiene(f)) {
		return
	}
	if e.analisis == nil || len(e.analisis.Capas) == 0 {
		c.Unfocus()
		return
	}
	cual := e.analisis.Capas[min(lugar, len(e.analisis.Capas)-1)]
	if b, es := e.mandos.puestos["menu "+strconv.Itoa(cual.ID)].(fyne.Focusable); es {
		c.Focus(b)
	}
}
