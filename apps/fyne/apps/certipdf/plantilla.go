// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Crear un PDF nuevo desde una plantilla del motor (`motor.PlantillasPDF`): el diálogo que
// se abre desde la portada con «Desde una plantilla».

const maxPaginasPlantilla = 20

type tamanoPlantilla struct {
	id, clave string
}

var tamanosPlantilla = []tamanoPlantilla{
	{"a4", "layout.size.a4"},
	{"carta", "layout.size.letter"},
	{"a5", "A5"},
	{"a3", "A3"},
}

type dialogoPlantilla struct {
	dialogoDePaginas
	pdf        *api.PDF
	plantillas []string
	plantilla  int
	tamano     int
	horizontal bool
	paginas    *ui.Entrada
	titulo     *ui.Entrada
	creando    bool
}

// AbrirPlantilla abre el diálogo para crear un PDF nuevo desde una plantilla, guardarlo en
// la carpeta «PDF» y abrirlo.
func (p *Pantalla) AbrirPlantilla(pdf *api.PDF) {
	if pdf == nil || p.dialogo != nil {
		return
	}
	d := &dialogoPlantilla{
		pdf:        pdf,
		plantillas: motor.PlantillasPDF(),
	}
	p.montarDialogo(p.t("pdf.template.title"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo {
		d.a = a
		d.paginas = entradaDialogo("1", 0)
		d.paginas.Rotulo = a.t("pdf.template.pages")
		d.paginas.PonerTexto("1")
		d.paginas.AlCambiar(func(string) {
			_, ok := d.numPaginas()
			d.paginas.Invalida = !ok
			d.paginas.Refresh()
			a.apagar(d.creando || !ok)
		})
		d.titulo = entradaDialogo("", 0)
		d.titulo.Rotulo = a.t("pdf.template.docTitle")
		return d.vista
	})
}

func (d *dialogoPlantilla) numPaginas() (int, bool) {
	s := strings.TrimSpace(d.paginas.Texto())
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > maxPaginasPlantilla {
		return 0, false
	}
	return n, true
}

func (d *dialogoPlantilla) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	nombresPlantilla := make([]string, len(d.plantillas))
	for i, id := range d.plantillas {
		nombresPlantilla[i] = a.t("pdf.template.kind." + id)
	}
	selPlantilla := selectorDialogo(nombresPlantilla, d.plantilla, ancho, func(i int) {
		d.plantilla = i
		a.fallo = ""
	})
	selPlantilla.Rotulo = a.t("pdf.template.pick")

	nombresTamano := make([]string, len(tamanosPlantilla))
	for i, tm := range tamanosPlantilla {
		if strings.Contains(tm.clave, ".") {
			nombresTamano[i] = a.t(tm.clave)
		} else {
			nombresTamano[i] = tm.clave
		}
	}
	selTamano := selectorDialogo(nombresTamano, d.tamano, ancho, func(i int) {
		d.tamano = i
		a.fallo = ""
	})
	selTamano.Rotulo = a.t("pdf.template.size")

	d.paginas.Ancho = ancho
	d.titulo.Ancho = ancho
	_, ok := d.numPaginas()
	d.paginas.Invalida = !ok

	rotulo := "pdf.template.create"
	if d.creando {
		rotulo = "pdf.template.creating"
	}
	d.pie(a.t(rotulo), d.creando || !ok, d.crear)

	return d.montar(
		etiquetado(selPlantilla.Rotulo, ancho, selPlantilla),
		etiquetado(selTamano.Rotulo, ancho, selTamano),
		casillaDeDialogo(a.t("pdf.template.landscape"), d.horizontal, ancho, func(si bool) { d.horizontal = si }),
		etiquetado(d.paginas.Rotulo, ancho, d.paginas),
		etiquetado(d.titulo.Rotulo, ancho, d.titulo),
	)
}

func (d *dialogoPlantilla) opciones() (motor.OpcionesPlantilla, bool) {
	n, ok := d.numPaginas()
	if !ok || d.plantilla < 0 || d.plantilla >= len(d.plantillas) || d.tamano < 0 || d.tamano >= len(tamanosPlantilla) {
		return motor.OpcionesPlantilla{}, false
	}
	return motor.OpcionesPlantilla{
		Plantilla:  d.plantillas[d.plantilla],
		Tamano:     tamanosPlantilla[d.tamano].id,
		Horizontal: d.horizontal,
		Paginas:    n,
		Titulo:     strings.TrimSpace(d.titulo.Texto()),
	}, true
}

func (d *dialogoPlantilla) crear() {
	if d.creando {
		return
	}
	op, ok := d.opciones()
	if !ok {
		return
	}
	a, p := d.a, d.a.p
	d.creando, a.fallo = true, ""
	a.rehacer()
	nombre := op.Titulo
	if nombre == "" {
		nombre = a.t("pdf.template.kind." + op.Plantilla)
	}
	if nombre == "" {
		nombre = a.t("pdf.new.filename")
	}
	pdf, ctx := d.pdf, p.ctx
	go func() {
		ctx, parar := context.WithTimeout(ctx, 2*time.Minute)
		defer parar()
		datos, err := pdf.DePlantilla(ctx, op)
		var f api.File
		if err == nil {
			f, err = pdf.Subir(ctx, nombre, bytes.NewReader(datos), int64(len(datos)))
		}
		//nolint:contextcheck // el documento que se abre vive lo que la ventana, no lo que esta creación.
		fyne.Do(func() {
			defer p.avisarRed()
			d.creando = false
			if err != nil {
				a.fallo = p.mensajeDeError(err, "pdf.template.failed")
				if a.abierto() {
					a.rehacer()
				}
				return
			}
			if a.abierto() {
				a.cerrar()
			}
			ruta := "/" + api.PDFCarpeta + "/" + f.Name
			if p.RutaDeReciente != nil {
				if r := p.RutaDeReciente(f); r != "" {
					ruta = r
				}
			}
			if p.AlAbrirRuta != nil {
				p.AlAbrirRuta(ruta)
				return
			}
			p.Abrir(&Documento{pdf: pdf, ruta: ruta, fichero: f, datos: datos})
		})
	}()
}
