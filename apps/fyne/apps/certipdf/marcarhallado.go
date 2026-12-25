// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Resaltar, subrayar o tachar de una vez lo que se ha buscado: el `MarcarHallazgos` de la web.
// Las apariciones se repasan en la misma lista con casillas de «Buscar para censurar».

// marcaDeHallazgo es lo que se le puede hacer a lo encontrado: su anotación, la que queda en el
// PDF y su nombre.
type marcaDeHallazgo struct {
	tipo, leida, clave string
	// con es la herramienta que la pone: va con su color y su opacidad.
	con Herramienta
}

var marcasDeHallazgo = []marcaDeHallazgo{
	{"resaltado", "Highlight", "pdf.tool.highlight", Resaltar},
	{"subrayado", "Underline", "pdf.tool.underline", Subrayar},
	{"ondulado", "Squiggly", "pdf.tool.squiggle", Ondular},
	{"tachado", "StrikeOut", "pdf.tool.strike", Tachar},
}

// marcarBuscando es el estado de «Marcar lo encontrado».
type marcarBuscando struct {
	abierto bool
	cual    int
	// descartadas son las que se han quitado, por su sitio, de las que quedaban por marcar.
	descartadas map[int]bool
	de          []ZonaEncontrada
}

// holguraDeMarca: con más de esto entre sus lados, dos cajas no son la misma.
const holguraDeMarca = 2

// porMarcar son las que se pueden marcar: las que están escritas en una página, y no en un
// comentario ni en el índice, y no llevan ya esa marca. Marcar dos veces lo mismo lo oscurece.
func (p *Pantalla) porMarcar(leida string) []ZonaEncontrada {
	return slices.DeleteFunc(slices.Clone(p.halla.lista), func(z ZonaEncontrada) bool {
		if z.Marcador != nil || len(z.Zonas) == 0 || p.enUnComentario(z) {
			return true
		}
		caja := z.Zonas[0]
		for _, r := range z.Zonas[1:] {
			caja = Rect{min(caja[0], r[0]), min(caja[1], r[1]), max(caja[2], r[2]), max(caja[3], r[3])}
		}
		return slices.ContainsFunc(p.Contenido.Anotaciones, func(a AnotacionLeida) bool {
			return a.Tipo == leida && a.Pagina == z.Pagina && !slices.ContainsFunc([]int{0, 1, 2, 3}, func(i int) bool {
				return math.Abs(a.Rect[i]-caja[i]) > holguraDeMarca
			})
		})
	})
}

func mismasZonas(a, b []ZonaEncontrada) bool {
	return slices.EqualFunc(a, b, func(x, y ZonaEncontrada) bool {
		return x.Pagina == y.Pagina && slices.Equal(x.Zonas, y.Zonas)
	})
}

// cajaMarcar no está si no hay nada encontrado o el documento no deja comentar.
func (b *panelBuscar) cajaMarcar() []fyne.CanvasObject {
	p, c := b.l.pant, &b.marcar
	if p == nil || !p.halla.hay() || !p.barra.PuedeAnotar {
		return nil
	}
	resumen := nuevoDetalles(b.t("pdf.markSearch.title"), c.abierto, func(a bool) {
		c.abierto = a
		b.rehacer()
	})
	dentro := []fyne.CanvasObject{resumen}
	if c.abierto {
		ancho := anchoUtil() - 2*tema.Borde - 2*tema.Espacio(2)
		dentro = append(dentro, container.New(ui.Margen{Arr: tema.Espacio(2)},
			container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, b.marcarVista(ancho)...)))
	}
	return []fyne.CanvasObject{nuevoRecuadroDe(container.New(ui.Columna{}, dentro...), anchoUtil())}
}

func (b *panelBuscar) marcarVista(ancho float32) []fyne.CanvasObject {
	p, c, l := b.l.pant, &b.marcar, b.l
	que := marcasDeHallazgo[c.cual]
	quedan := p.porMarcar(que.leida)
	// Lo descartado vale para esas apariciones: con otra búsqueda u otra marca, son otras.
	if c.descartadas == nil || !mismasZonas(c.de, quedan) {
		c.descartadas, c.de = map[int]bool{}, quedan
	}
	nombres := make([]string, len(marcasDeHallazgo))
	for i, m := range marcasDeHallazgo {
		nombres[i] = b.t(m.clave)
	}
	tipo := ui.NuevoSelector(nombres, func(i int) {
		c.cual, c.descartadas = i, nil
		b.rehacer()
	})
	tipo.Elegida, tipo.Rotulo = c.cual, b.t("pdf.markSearch.how")
	tipo.Propio = &ui.SelectorPropio{Campo: campoPanel(tema.Espacio(1.5)), Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
	e := p.barra.trazos.de(que.con)
	color := p.barra.muestraQueAbre(colorDePapel(e.color, ColorPapel), true, "pdf.color.other", e.color, func(h string) {
		p.barra.cambiarTrazo(que.con, cambioDeTrazo{Color: &h})
		b.rehacer()
	})
	tipo.Ancho = ancho - tema.Espacio(2) - color.MinSize().Width
	out := []fyne.CanvasObject{container.New(filaCentrada{hueco: tema.Espacio(2)}, tipo, color)}
	if len(quedan) == 0 {
		return append(out, notaDialogo(b.t("pdf.markSearch.none"), ancho))
	}
	marcar := botonPrimario("", tema.TextoXS, tema.Espacio(3), tema.Espacio(1.5), func() {
		p.anotar(marcasDeTexto(quedan, c.descartadas, que.tipo, e), nil)
	})
	pie := container.New(alPrincipio{}, marcar)
	alMarcar := func() {
		marcar.Texto = l.t("pdf.markSearch.apply", i18n.Vars{"n": len(quedan) - len(c.descartadas)})
		marcar.Inerte = l.trabajando() || len(c.descartadas) == len(quedan)
		marcar.Refresh()
		pie.Refresh()
	}
	alMarcar()
	return append(out, b.elegirHallados(quedan, c.descartadas, ancho, alMarcar), pie)
}

// marcasDeTexto son las anotaciones de lo encontrado, menos lo que se ha descartado: una por
// aparición, aunque ocupe varios renglones.
func marcasDeTexto(encontradas []ZonaEncontrada, descartadas map[int]bool, tipo string, e estiloDeTrazo) []AnotacionNueva {
	var out []AnotacionNueva
	for i, z := range encontradas {
		if !descartadas[i] {
			out = append(out, AnotacionNueva{Pagina: z.Pagina, Tipo: tipo, Cuadros: z.Zonas, Color: ColorARGB(e.color), Opacidad: float64(e.opacidad) / 100, Grosor: 1})
		}
	}
	return out
}
