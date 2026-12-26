// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
)

// intercambio es «Exportar comentarios», si los hay, e «Importar comentarios», el
// `IntercambioDeComentarios` de Paneles.tsx: es como revisan varios un mismo PDF, cada uno
// en su copia y con su lector, sin mandarse el documento.
func (c *panelComentarios) intercambio(exportar bool) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var botones []fyne.CanvasObject
	boton := func(clave string, alPulsar func()) {
		b := botonPanel(c.t(clave), tema.TextoXS, tema.Espacio(1.5), alPulsar)
		b.Inerte = c.l.trabajando()
		botones = append(botones, container.New(alPrincipio{}, b))
	}
	if exportar {
		boton("pdf.comments.export", c.exportar)
	}
	boton("pdf.comments.import", c.importar)
	return container.New(ui.Margen{Arr: tema.Espacio(2)}, container.New(ui.Columna{Hueco: tema.Espacio(1.5)},
		append(botones, ui.NuevoParrafo(c.t("pdf.comments.exchange"), tema.Texto2XS, ui.Normal, "text-subtle", v).A(anchoUtil()))...))
}

// exportar deja los comentarios en descargas, en FDF, que lleva también el dibujo de cada
// uno: en un XFDF solo viaja el de los sellos.
func (c *panelComentarios) exportar() {
	p := c.l.pant
	if p == nil || p.doc == nil {
		return
	}
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		datos, err := doc.Binario(ctx, "/pdf/form", map[string]string{"op": "exportar-comentarios", "formato": "fdf"})
		if err != nil {
			fyne.Do(func() { p.falloAlAplicar(err, nil) })
			return
		}
		if carpeta, err := ficheros.Carpeta(); err == nil {
			_, _ = ficheros.Guardar(carpeta, ficheroDeComentarios(doc.Ruta()), bytes.NewReader(datos))
		}
	}()
}

// ficheroDeComentarios es el nombre del documento con otra extensión.
func ficheroDeComentarios(ruta string) string {
	nombre := ruta[strings.LastIndexByte(ruta, '/')+1:]
	if n := len(nombre) - len(".pdf"); n > 0 && strings.EqualFold(nombre[n:], ".pdf") {
		nombre = nombre[:n]
	}
	return nombre + ".fdf"
}

func (c *panelComentarios) importar() {
	if p := c.l.pant; p != nil && p.doc != nil {
		p.traerFichero(c.t("pdf.comments.import"), api.PDFCambio{Op: "importar-comentarios"}, "")
	}
}
