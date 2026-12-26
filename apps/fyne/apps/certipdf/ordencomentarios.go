// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La cabeza del panel de comentarios —en qué orden salen y cuáles—, el título de cada grupo y la
// marca de visto: `OrdenDeComentarios.tsx`.

// selector es el del panel, con lo que hay ahora para elegir.
func (c *panelComentarios) selector(nombre, rotulo string, opciones []string, elegida int, ancho float32, alElegir func(int)) *ui.Selector {
	s := mandoDe(&c.mandos, nombre, func() *ui.Selector {
		s := ui.NuevoSelector(nil, nil)
		s.Propio = &ui.SelectorPropio{Campo: campoPanel(tema.Espacio(1)), Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
		return s
	})
	s.Opciones, s.Elegida, s.Rotulo, s.Ancho, s.AlElegir = opciones, elegida, rotulo, ancho, alElegir
	return s
}

func (c *panelComentarios) selectorDeOrden() fyne.CanvasObject {
	nombres := make([]string, len(ordenesDeComentarios))
	for i, o := range ordenesDeComentarios {
		nombres[i] = c.t(o.clave)
	}
	rotulo := ui.NuevoRotulo(c.t("list.sort.label"), tema.Texto2XS, ui.Normal, "text-muted")
	hueco := tema.Espacio(1.5)
	return container.New(filaCentrada{hueco: hueco}, rotulo,
		c.selector("orden", rotulo.Texto, nombres, c.orden, anchoUtil()-hueco-rotulo.MinSize().Width, func(i int) {
			c.orden = i
			c.rehacer()
		}))
}

func (c *panelComentarios) filtros(f filtroDeComentarios, opciones map[string][]opcionDeFiltro) fyne.CanvasObject {
	cabeza := mandoDe(&c.mandos, "filtros", func() *detalles {
		d := nuevoDetalles("", false, func(a bool) {
			c.conFiltros = a
			c.rehacer()
		})
		d.esc, d.marca.tinta = tema.Texto2XS, "text-muted"
		return d
	})
	cabeza.resumen = c.t("pivot.zone.filters")
	if n := len(f.de); n > 0 {
		cabeza.resumen += " (" + strconv.Itoa(n) + ")"
	}
	cabeza.Nombre = cabeza.resumen
	partes := []fyne.CanvasObject{cabeza}
	if c.conFiltros {
		for _, campo := range conFiltro {
			partes = append(partes, c.filtroDe(campo, f, opciones[campo.id]))
		}
	}
	return apilar(tema.Espacio(1), partes...)
}

func (c *panelComentarios) filtroDe(campo ordenDeComentarios, f filtroDeComentarios, hay []opcionDeFiltro) fyne.CanvasObject {
	nombres, elegida := make([]string, 1, 1+len(hay)), 0
	nombres[0] = c.t("list.scope.all")
	pedido, filtra := f.de[campo.id]
	for i, o := range hay {
		nombres = append(nombres, o.titulo)
		if filtra && o.clave == pedido {
			elegida = i + 1
		}
	}
	rotulo := ui.NuevoRotulo(c.t(campo.clave), tema.Texto2XS, ui.Normal, "text-muted")
	return apilar(tema.Espacio(0.5), rotulo, c.selector(campo.id, rotulo.Texto, nombres, elegida, anchoUtil(), func(i int) {
		if i == 0 {
			delete(c.elegido.de, campo.id)
		} else {
			c.elegido.de[campo.id] = hay[i-1].clave
		}
		c.rehacer()
	}))
}

func (c *panelComentarios) soloAbiertos() fyne.CanvasObject {
	x := mandoDe(&c.mandos, "abiertos", func() *casillaNativa {
		return nuevaCasillaNativa(c.t("pdf.comments.onlyOpen"), false, func(v bool) {
			c.elegido.soloAbiertos = v
			c.rehacer()
		})
	})
	x.marcada = c.elegido.soloAbiertos
	return x
}

// cuantosSeVen dice cuántos se están viendo de los que hay, y deja verlos todos.
func (c *panelComentarios) cuantosSeVen(n, total int) fyne.CanvasObject {
	texto := ui.NuevoRotulo(c.l.t("pdf.comments.showing", i18n.Vars{"n": strconv.Itoa(n), "total": strconv.Itoa(total)}),
		tema.Texto2XS, ui.Normal, "text-subtle")
	return container.New(filaCentrada{hueco: tema.Espacio(2)}, texto, mandoDe(&c.mandos, "todos", func() *Accion {
		return enlaceBoton(c.t("pdf.fields.reset"), "primary-text", func() {
			c.elegido = filtroDeComentarios{de: map[string]string{}}
			c.filtro.PonerTexto("")
			c.rehacer()
		})
	}))
}

func (c *panelComentarios) tituloDeGrupo(g grupoDeComentarios) fyne.CanvasObject {
	cuantos := ui.NuevoRotulo(strconv.Itoa(len(g.de)), tema.TextoXS, ui.Medio, "text-subtle")
	ancho := anchoUtil() - tema.Espacio(2) - cuantos.MinSize().Width
	titulo := func(ancho float32) fyne.CanvasObject {
		return ui.NuevoParrafo(g.titulo, tema.TextoXS, ui.Medio, "text-muted", varianteDeAhora()).A(ancho)
	}
	nombre := titulo(ancho)
	if ordenesDeComentarios[c.orden].id == "color" {
		punto := puntoDeColor(c.l.c.Anotaciones[g.de[0]].Color)
		nombre = container.New(conPunto{}, punto, titulo(ancho-punto.MinSize().Width-tema.Espacio(2)))
	}
	return container.New(ui.Margen{Arr: tema.Espacio(0.5)}, container.New(aLosLados{}, nombre, cuantos))
}

// marcaDeVisto pone y quita la de quien mira, y dice quién más la ha puesto.
func (c *panelComentarios) marcaDeVisto(a AnotacionLeida, idx int, ancho float32) fyne.CanvasObject {
	yo := c.yo()
	suya := vistoPor(a, yo) == visto
	casilla := mandoDe(&c.mandos, "visto "+strconv.Itoa(idx), func() *casillaNativa {
		return nuevaCasillaNativa(c.t("pdf.comments.seen"), suya, nil)
	})
	casilla.marcada, casilla.Inerte = suya, c.l.trabajando()
	casilla.AlCambiar = func(si bool) {
		estado := "Unmarked"
		if si {
			estado = "Marked"
		}
		c.aplicar(api.PDFCambio{Op: "marcar", Campos: map[string]string{"indice": strconv.Itoa(idx + 1), "estado": estado}},
			"pdf.saved.marked", func(ok bool) {
				if !ok {
					c.rehacer()
				}
			})
	}
	otros := slices.DeleteFunc(slices.Clone(a.VistoPor), func(s string) bool { return s == "" || s == yo })
	if len(otros) == 0 {
		return container.New(alPrincipio{}, casilla)
	}
	return apilar(tema.Espacio(0.5), container.New(alPrincipio{}, casilla),
		ui.NuevoParrafo(c.l.t("pdf.comments.seenBy", i18n.Vars{"names": strings.Join(otros, ", ")}), tema.Texto2XS, ui.Normal, "text-muted", varianteDeAhora()).A(ancho))
}
