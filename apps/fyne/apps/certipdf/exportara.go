// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"errors"
	"path/filepath"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// «Exportar a…»: el documento, o unas páginas, en Word, RTF, Excel, PowerPoint, HTML, texto o imágenes.
// Es `ExportarA.tsx`; aquí se pregunta dónde se guarda. Como último paso de una acción sale el
// documento entero, y se guarda como las demás copias.

const opExportar = "exportar"

// escribirComo pregunta dónde y lo guarda; las pruebas la cambian.
var escribirComo = ficheros.EscribirComo

var formatosDeExportar = append([]pdfoficina.Formato{pdfoficina.DOCX, pdfoficina.RTF, pdfoficina.XLSX, pdfoficina.PPTX, pdfoficina.HTML, pdfoficina.Plano}, formatosDeImagen...)

func nombreDeFormato(f pdfoficina.Formato, t func(string) string) string {
	switch f {
	case pdfoficina.DOCX:
		return "Word (.docx)"
	case pdfoficina.RTF:
		return "RTF (.rtf)"
	case pdfoficina.XLSX:
		return "Excel (.xlsx)"
	case pdfoficina.PPTX:
		return "PowerPoint (.pptx)"
	case pdfoficina.PNG:
		return "PNG (.png)"
	case pdfoficina.JPEG:
		return "JPEG (.jpg)"
	case pdfoficina.TIFF:
		return "TIFF (.tiff)"
	case pdfoficina.HTML, pdfoficina.Plano:
	}
	return t("pdf.export.format." + string(f))
}

// hojasDeExcel son las de [pdfoficina.Opciones], en el orden en que se ofrecen.
var hojasDeExcel = []string{"tabla", "pagina", "una"}

type dialogoExportar struct {
	dialogoDePaginas
	// Opciones es lo elegido en cada formato: cambiar a otro no lo borra.
	pdfoficina.Opciones
	paginas  *campoDePaginas
	haciendo bool
	hechas   int // las páginas que ya están, si van en imágenes
}

func nuevoDialogoExportar(a *dialogoAbierto) *dialogoExportar {
	d := &dialogoExportar{
		dialogoDePaginas: dialogoDePaginas{a: a},
		Opciones:         pdfoficina.Opciones{Formato: pdfoficina.DOCX},
		paginas:          a.campoConCuales(),
	}
	if a.paso != nil && a.paso.Exportar != nil {
		d.Opciones = *a.paso.Exportar
	}
	d.Hojas = cmp.Or(d.Hojas, hojasDeExcel[0])
	d.PPP, d.Calidad = cmp.Or(d.PPP, pdfoficina.PPPDeSiempre), cmp.Or(d.Calidad, pdfoficina.CalidadDeSiempre)
	return d
}

func (d *dialogoExportar) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	elegir := func(rotulo string, opciones []string, elegida int, f func(int), nota ...fyne.CanvasObject) fyne.CanvasObject {
		s := selectorDialogo(opciones, elegida, ancho, f)
		s.Rotulo = a.t(rotulo)
		return etiquetado(s.Rotulo, ancho, append([]fyne.CanvasObject{s}, nota...)...)
	}
	casilla := func(rotulo string, v *bool) fyne.CanvasObject {
		return casillaDeDialogo(a.t(rotulo), *v, ancho, func(si bool) { *v = si })
	}
	formatos := make([]string, len(formatosDeExportar))
	for i, f := range formatosDeExportar {
		formatos[i] = nombreDeFormato(f, a.t)
	}
	partes := []fyne.CanvasObject{elegir("pdf.export.format", formatos, slices.Index(formatosDeExportar, d.Formato), func(i int) {
		d.Formato, a.fallo = formatosDeExportar[i], ""
		a.rehacer()
	})}
	if a.paso == nil {
		partes = append(partes, d.paginas.vista(a.p.tv, "", ancho))
	}
	switch d.Formato {
	case pdfoficina.DOCX, pdfoficina.RTF:
		cual, nota := 0, "pdf.export.layout.flow.note"
		if d.ComoLaHoja {
			cual, nota = 1, "pdf.export.layout.page.note"
		}
		partes = append(partes,
			elegir("pdf.export.layout", []string{a.t("pdf.export.layout.flow"), a.t("pdf.export.layout.page")}, cual, func(i int) {
				d.ComoLaHoja = i == 1
				a.rehacer()
			}, notaDialogo(a.t(nota), ancho)))
	case pdfoficina.XLSX:
		partes = append(partes,
			elegir("pdf.export.sheets", []string{a.t("pdf.export.sheets.table"), a.t("pdf.export.sheets.page"), a.t("pdf.export.sheets.one")},
				slices.Index(hojasDeExcel, d.Hojas), func(i int) { d.Hojas = hojasDeExcel[i] }),
			casilla("pdf.export.tablesOnly", &d.SoloTablas))
	case pdfoficina.PNG, pdfoficina.JPEG, pdfoficina.TIFF:
		partes = append(partes, d.deImagen(ancho, elegir)...)
	case pdfoficina.PPTX, pdfoficina.HTML, pdfoficina.Plano:
	}
	if d.conImagenes() {
		partes = append(partes, casilla("pdf.export.noImages", &d.SinImagenes))
	}
	if d.haciendo && d.hechas > 0 {
		partes = append(partes, notaDialogo(a.p.tv("pdf.split.progress", i18n.Vars{"n": d.hechas, "total": len(d.hojas())}), ancho))
	}
	d.elPie()
	return d.montar(partes...)
}

func (d *dialogoExportar) elPie() {
	a := d.a
	if a.paso != nil {
		d.pie(a.t("pdf.apply"), false, func() { a.aplicar(api.PDFCambio{Op: opExportar, Datos: d.lasSuyas()}) })
		return
	}
	rotulo := "pdf.export.run"
	if d.haciendo {
		rotulo = "pdf.working"
	}
	_, bien := d.paginas.cuantas()
	d.pie(a.t(rotulo), !bien || d.haciendo, d.exportar)
}

func (d *dialogoExportar) conImagenes() bool {
	return d.Formato != pdfoficina.XLSX && d.Formato != pdfoficina.Plano && !esImagen(d.Formato)
}

// lasSuyas son las opciones de ese formato, sin lo elegido en otro.
func (d *dialogoExportar) lasSuyas() pdfoficina.Opciones {
	o := pdfoficina.Opciones{Formato: d.Formato, SinImagenes: d.conImagenes() && d.SinImagenes}
	documento := ""
	if d.a.paso == nil {
		documento = d.a.p.nombreSinExtension() // en una acción, el de cada uno
	}
	switch d.Formato {
	case pdfoficina.DOCX, pdfoficina.RTF:
		o.ComoLaHoja = d.ComoLaHoja
	case pdfoficina.XLSX:
		o.Hojas, o.SoloTablas = d.Hojas, d.SoloTablas
		o.Nombres = pdfoficina.Nombres{Tabla: d.a.t("caption.table"), Pagina: d.a.t("pdf.page.n"), Texto: d.a.t("pdf.field.kind.text"), Documento: documento}
	case pdfoficina.HTML:
		o.Nombres.Documento = documento
	case pdfoficina.PNG, pdfoficina.JPEG, pdfoficina.TIFF:
		o.PPP, o.Color, o.Una = d.PPP, d.Color, d.enUna()
		if d.Formato == pdfoficina.JPEG {
			o.Calidad = d.Calidad
		}
		if d.Formato == pdfoficina.PNG {
			o.Entrelazado = d.Entrelazado
		}
	case pdfoficina.PPTX, pdfoficina.Plano:
	}
	return o
}

func (d *dialogoExportar) exportar() {
	a, p := d.a, d.a.p
	e := &exportador{
		ctx: p.ctx, doc: p.doc, o: d.lasSuyas(), titulo: a.t("pdf.export.title"), nombre: p.nombreSinExtension(), total: a.total(),
		escribir: escribirComo, carpeta: elegirCarpeta,
		sigue: func(hechas int) (si bool) {
			fyne.DoAndWait(func() {
				if si = a.abierto(); si && hechas > 0 {
					d.hechas = hechas
					a.rehacer()
				}
			})
			return si
		},
	}
	hojas, paginas := d.hojas(), d.paginas.texto()
	d.haciendo, d.hechas, a.fallo = true, 0, ""
	a.rehacer()
	go func() {
		var ruta string
		var sueltas int
		var err error
		if esImagen(e.o.Formato) {
			ruta, sueltas, err = e.enImagenes(hojas)
		} else {
			ruta, err = e.enSuFormato(paginas)
		}
		fyne.Do(func() { d.acabar(e.o, ruta, sueltas, err) })
	}()
}

// falloAlExportar es por qué no se ha podido.
func (p *Pantalla) falloAlExportar(o pdfoficina.Opciones, err error) string {
	var e *api.Error
	if o.SoloTablas && errors.As(err, &e) && e.Code() == "pdf_export_empty" {
		return p.t("pdf.export.noTables")
	}
	return p.mensajeDeError(err, "doc.msg.exportFailed")
}

// acabar cierra el diálogo si se ha guardado; con un fallo, o si no se ha elegido dónde, sigue abierto.
// Con `sueltas`, son las imágenes que hay en la carpeta que dice la ruta.
func (d *dialogoExportar) acabar(o pdfoficina.Opciones, ruta string, sueltas int, err error) {
	a, p := d.a, d.a.p
	defer p.avisarRed()
	d.haciendo = false
	switch {
	case err != nil:
		a.fallo = p.falloAlExportar(o, err)
	case ruta != "":
		p.Error, p.Aviso = "", p.tv("pdf.export.done", i18n.Vars{"name": filepath.Base(ruta)})
		if sueltas > 0 {
			p.Aviso = p.tv("pdf.images.saved", i18n.Vars{"n": sueltas})
		}
		if a.abierto() {
			a.cerrar()
		}
		p.Recomponer()
		return
	}
	if a.abierto() {
		a.rehacer()
	}
}
