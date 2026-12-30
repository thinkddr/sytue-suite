// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// La galería de formas (`editor/GaleriaFormas.tsx`): todas por grupos. Es la misma en la cinta de
// Diapos, de Calcus y de Docus, en el editor de dibujos y en el móvil.

// FormaUI es una forma que se puede poner: su id, su rótulo y, si es de las once de siempre, su
// icono; el de las demás es su propio dibujo.
type FormaUI struct {
	ID, Clave string
	Icono     iconos.Ed
}

// FormasUI son `FORMAS_SUELTAS`: las que van sueltas en la cinta, en su orden.
var FormasUI = []FormaUI{
	{"rect", "slides.shape.rect", iconos.EdRect},
	{"ellipse", "slides.shape.ellipse", iconos.EdElipse},
	{"line", "slides.shape.line", iconos.EdLinea},
	{"arrow", "slides.shape.arrow", iconos.EdFlecha},
	{"triangle", "slides.shape.triangle", iconos.EdTriangulo},
	{"diamond", "slides.shape.diamond", iconos.EdRombo},
	{"pentagon", "slides.shape.pentagon", iconos.EdPentagono},
	{"hexagon", "slides.shape.hexagon", iconos.EdHexagono},
	{"star", "slides.shape.star", iconos.EdEstrella},
	{"cylinder", "slides.shape.cylinder", iconos.EdCilindro},
	{"callout", "slides.shape.callout", iconos.EdBocadillo},
}

// FormaDe es la forma con ese id —la de una retocada con sus tiradores, la misma—, o la libre que es
// su propio trazado; false si no es ninguna.
func FormaDe(id string) (FormaUI, bool) {
	if escena.EsLibre(id) {
		return FormaUI{ID: id, Clave: "slides.shape.freeform"}, true
	}
	id = escena.SinAjustes(id)
	for _, f := range FormasUI {
		if f.ID == id {
			return f, true
		}
	}
	return FormaUI{ID: id, Clave: "slides.shape." + id}, escena.DeCatalogo(id)
}

// Boton es el de la forma en la cinta.
func (f FormaUI) Boton(rotulo string, alPulsar func()) *BotonCinta {
	b := NuevoBotonCinta(f.Icono, rotulo, alPulsar)
	if ruta := escena.IconoDeForma(f.ID); ruta != "" {
		b.Glifo = iconos.TrazoDeRuta(ruta, IconoBotonCinta, color.NRGBA{A: 255}) // la tinta la pone el botón
	}
	return b
}

// GaleriaFormas es lo que cambia de una galería a otra.
type GaleriaFormas struct {
	// Activa es la que está puesta, si se está cambiando una.
	Activa string
	// Rotulo y Hueco son la clave de lo que hace cada botón y su variable, que es el nombre de la
	// forma; sin ella, el nombre.
	Rotulo, Hueco string
	// SinLineas quita la línea y la flecha fina, que no llevan ni relleno ni texto.
	SinLineas, Inerte bool
	// Movil son botones del tamaño del dedo.
	Movil    bool
	AlElegir func(id string)
}

// columnasGaleria y anchoGaleria son su `grid-cols-8 gap-0.5` de botones de la cinta.
const columnasGaleria = 8

// AnchoGaleriaFormas es lo que mide en la cinta.
func AnchoGaleriaFormas() float32 {
	return columnasGaleria*MedidaBotonCinta().Width + (columnasGaleria-1)*tema.Espacio(0.5)
}

// Pintar es la galería.
func (g GaleriaFormas) Pintar(c *Contexto) fyne.CanvasObject {
	var grupos []fyne.CanvasObject
	for _, gr := range escena.FormasPorGrupo() {
		if g.SinLineas && gr.Grupo == "lines" {
			continue
		}
		botones := make([]fyne.CanvasObject, len(gr.Formas))
		for i, id := range gr.Formas {
			botones[i] = g.boton(c, id)
		}
		rotulo := c.Traducir("slides.shapeGroup." + gr.Grupo)
		if g.Movil {
			grupos = append(grupos, SeccionHojaMovil(rotulo), RejillaMovilAuto(LadoBotonMovil, botones...))
			continue
		}
		grupos = append(grupos, container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(rotulo, tema.TextoXS, ui.Normal, "text-muted"),
			container.New(Envuelta{Hueco: tema.Espacio(0.5), Ancho: AnchoGaleriaFormas()}, botones...)))
	}
	hueco := tema.Espacio(2)
	if g.Movil {
		hueco = tema.Espacio(3)
	}
	return container.New(ui.Columna{Hueco: hueco}, grupos...)
}

func (g GaleriaFormas) boton(c *Contexto, id string) *BotonCinta {
	f, _ := FormaDe(id)
	nombre := c.Traducir(f.Clave)
	rotulo := nombre
	if g.Rotulo != "" {
		rotulo = c.Traducir(g.Rotulo, i18n.Vars{g.Hueco: strings.ToLower(nombre)})
	}
	b := f.Boton(rotulo, func() { g.AlElegir(id) })
	b.Activo, b.Inerte, b.TintaReposo = escena.SinAjustes(g.Activa) == id, g.Inerte, "text"
	if g.Movil {
		b.LadoMin = LadoBotonMovil
	}
	return b
}

// NuevoBotonGaleria es el botón de la cinta que despliega la galería y se cierra al elegir.
func NuevoBotonGaleria(c *Contexto, i iconos.Ed, clave string, g GaleriaFormas) *BotonCinta {
	b := NuevoBotonEmergente(i, c.Traducir(clave), func(cerrar func()) fyne.CanvasObject {
		de := g
		de.AlElegir = func(id string) {
			cerrar()
			g.AlElegir(id)
		}
		return de.Pintar(c)
	})
	b.Inerte = g.Inerte
	return b
}

// NuevoCambiarForma es `CambiarForma`: pone otra forma en el sitio de una, con su texto, su tamaño
// y sus colores.
func NuevoCambiarForma(c *Contexto, forma string, inerte bool, alElegir func(id string)) *BotonCinta {
	return NuevoBotonGaleria(c, iconos.EdOrganizar, "slides.shape.change", GaleriaFormas{
		Activa: forma, Rotulo: "shape.changeTo", Hueco: "kind", SinLineas: true, Inerte: inerte, AlElegir: alElegir,
	})
}
