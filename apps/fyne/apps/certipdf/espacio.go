// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// En qué se va el espacio del documento, junto a «Comprimir»: si pesa por los adjuntos o por
// las fuentes, comprimir las imágenes no lo arregla. Es `EspacioDelDocumento.tsx`.

// preguntarEspacio se lo pide al motor. Si no se puede saber no se dice: comprimir va igual.
func (d *dialogoHerramientas) preguntarEspacio() {
	p := d.a.p
	if p.doc == nil || p.doc.pdf == nil {
		return
	}
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var e motor.EspacioDelDocumento
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "espacio"}, &e)
		fyne.Do(func() {
			defer p.avisarRed()
			if err == nil && e.Total > 0 {
				d.espacio = &e
				if d.a.abierto() {
					d.a.rehacer()
				}
			}
		})
	}()
}

func (d *dialogoHerramientas) espacioVista(ancho float32) fyne.CanvasObject {
	e, a := d.espacio, d.a
	loc := i18n.Locale(a.p.Idioma)
	partes := []struct {
		clave string
		bytes int
	}{
		{"pdf.space.images", e.Imagenes},
		{"pdf.space.fonts", e.Fuentes},
		{"pdf.space.content", e.Contenido},
		{"pdf.panel.attachments", e.Adjuntos},
		{"pdf.space.other", e.Otros},
	}
	filas := append(make([]fyne.CanvasObject, 0, 1+len(partes)), ui.NuevoRotulo(
		a.t("pdf.space.title")+" · "+i18n.FormatBytes(loc, float64(e.Total)), tema.TextoXS, ui.Normal, "text-muted"))
	for _, x := range partes {
		cuanto := i18n.FormatBytes(loc, float64(x.bytes)) + " · " + i18n.FormatPercent(loc, float64(x.bytes)/float64(e.Total))
		filas = append(filas, container.New(conLineaArriba{sep: tema.Espacio(1)}, filetePanel(),
			container.New(anchoFijo{ancho: ancho}, container.New(aLosLados{},
				ui.NuevoRotulo(a.t(x.clave), tema.TextoXS, ui.Normal, "text"),
				ui.NuevoRotulo(cuanto, tema.TextoXS, ui.Normal, "text-muted")))))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...)
}

// textoDelAhorro es lo que se ha quitado al comprimir. El motor devuelve el documento de
// antes si no baja.
func (p *Pantalla) textoDelAhorro(ahorro, bytes string) string {
	pct, _ := strconv.Atoi(ahorro)
	if pct <= 0 {
		return p.t("pdf.saved.notSmaller")
	}
	n, _ := strconv.ParseFloat(bytes, 64)
	loc := i18n.Locale(p.Idioma)
	return p.tv("pdf.saved.smaller", i18n.Vars{"size": i18n.FormatBytes(loc, n), "pct": i18n.FormatPercent(loc, float64(pct)/100)})
}
