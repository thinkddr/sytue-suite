// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// «Comentarios y texto marcado»: el `ResumenDeComentarios.tsx` de la web. Un PDF aparte con los
// comentarios, los mismos en una hoja, o la lista de lo resaltado, subrayado y tachado, para
// copiarla o guardarla. Con sus palabras en el idioma de quien lo pide.

var gruposDelResumen = [...]struct{ id, rotulo string }{
	{"pagina", "pdf.outline.pageLabel"},
	{"autor", "pdf.meta.field.author"},
	{"fecha", "pdf.report.date"},
	{"tipo", "pdf.field.type"},
}

// Qué lleva.
const (
	resumenLista = iota
	resumenPaginas
	resumenHoja
	resumenMarcado
)

// formatosDeLoMarcado son los de `op: texto-marcado`.
var formatosDeLoMarcado = [...]string{"txt", "csv", "md"}

type dialogoResumen struct {
	dialogoDePaginas
	que     int
	grupo   int
	formato int
	paginas *campoDePaginas
	marcado *motor.TextoMarcado
	pedido  int // cuál es la última lista pedida
	copiado bool
}

func nuevoDialogoResumen(a *dialogoAbierto) *dialogoResumen {
	d := &dialogoResumen{dialogoDePaginas: dialogoDePaginas{a: a}, paginas: a.campoConCuales()}
	d.paginas.rehacer = func() {
		if d.escrito() {
			d.leer(esperaAlEscribir) // y no una lista por letra
		}
		a.rehacer()
	}
	return d
}

// escrito dice si es de los que se leen aquí mismo, sin hacer otro PDF.
func (d *dialogoResumen) escrito() bool { return d.que == resumenHoja || d.que == resumenMarcado }

func (d *dialogoResumen) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	opciones := []string{a.t("pdf.report.list"), a.t("pdf.report.pages"), a.t("pdf.report.sheet")}
	if puedeCopiar(a.p.Contenido.Permisos) {
		opciones = append(opciones, a.t("pdf.report.marked"))
	}
	que := selectorDialogo(opciones, d.que, ancho, func(i int) {
		d.que, a.fallo = i, ""
		if d.escrito() {
			d.leer(0)
		}
		a.rehacer()
	})
	que.Rotulo = a.t("pdf.report.what")
	if d.escrito() {
		return d.vistaDeLoEscrito(que, ancho)
	}
	rotulos := make([]string, len(gruposDelResumen))
	for i, g := range gruposDelResumen {
		rotulos[i] = a.t(g.rotulo)
	}
	por := selectorDialogo(rotulos, d.grupo, ancho, func(i int) { d.grupo = i })
	por.Rotulo = a.t("common.groupBy")
	ninguno, nota := len(a.p.Contenido.Anotaciones) == 0, "pdf.dialog.copyNote"
	if ninguno {
		nota = "pdf.comments.empty"
	}
	d.pie(a.t("pdf.apply"), ninguno, func() {
		if d.paginas.vale(false) {
			a.aplicar(d.cambio())
		}
	})
	return d.montar(etiquetado(que.Rotulo, ancho, que), d.paginas.vista(a.p.tv, "", ancho), etiquetado(por.Rotulo, ancho, por), notaDialogo(a.t(nota), ancho))
}

func (d *dialogoResumen) cambio() api.PDFCambio {
	campos := map[string]string{"agrupar": gruposDelResumen[d.grupo].id}
	if d.que == resumenPaginas {
		campos["conpaginas"] = "1"
	}
	rotulos, _ := json.Marshal(d.a.p.rotulosDelInforme())
	campos["rotulos"] = string(rotulos)
	return api.PDFCambio{Op: "resumen-comentarios", Campos: d.paginas.en(campos), Sufijo: d.a.t("pdf.suffix.report")}
}

// leer pide la lista, si se entiende de qué páginas y pasado ese tiempo no se ha pedido otra.
func (d *dialogoResumen) leer(espera time.Duration) {
	d.marcado, d.copiado, d.a.fallo = nil, false, ""
	d.pedido++
	pedido := d.pedido
	if _, bien := d.paginas.cuantas(); !bien {
		return
	}
	if espera == 0 {
		d.pedir(pedido)
		return
	}
	time.AfterFunc(espera, func() {
		fyne.Do(func() {
			if d.a.abierto() && d.pedido == pedido {
				d.pedir(pedido)
			}
		})
	})
}

// extension es la del fichero en que se guarda.
func (d *dialogoResumen) extension() string {
	if d.que == resumenHoja {
		return "csv"
	}
	return formatosDeLoMarcado[d.formato]
}

func (d *dialogoResumen) pedir(pedido int) {
	p, doc := d.a.p, d.a.p.doc
	rotulos, _ := json.Marshal(p.rotulosDelInforme())
	campos := d.paginas.en(map[string]string{"op": "texto-marcado", "formato": d.extension(), "idioma": p.Idioma, "rotulos": string(rotulos)})
	if d.que == resumenHoja {
		campos["lista"] = "comentarios"
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var m motor.TextoMarcado
		err := doc.Leer(ctx, "/pdf/tools", campos, &m)
		fyne.Do(func() {
			defer p.avisarRed()
			if !d.a.abierto() || d.pedido != pedido {
				return
			}
			if err != nil {
				d.a.fallo = p.mensajeDeError(err, "pdf.error.open")
			} else {
				d.marcado = &m
			}
			d.a.rehacer()
		})
	}()
}

// filasDeLoMarcado son las que se ven de la lista sin desplazarla.
const filasDeLoMarcado = 9

func (d *dialogoResumen) vistaDeLoEscrito(que *ui.Selector, ancho float32) fyne.CanvasObject {
	a := d.a
	rotulo, ninguno := a.t("pdf.panel.comments"), "pdf.report.none"
	if len(a.p.Contenido.Anotaciones) == 0 {
		ninguno = "pdf.comments.empty"
	}
	partes := []fyne.CanvasObject{etiquetado(que.Rotulo, ancho, que), d.paginas.vista(a.p.tv, "", ancho)}
	if d.que == resumenMarcado {
		rotulo, ninguno = a.t("pdf.report.marked"), "pdf.report.marked.none"
		formato := selectorDialogo([]string{".txt", ".csv", "Markdown (.md)"}, d.formato, ancho, func(i int) {
			d.formato = i
			d.leer(0)
			a.rehacer()
		})
		formato.Rotulo = a.t("pivot.format")
		partes = append(partes, etiquetado(formato.Rotulo, ancho, formato))
	}
	hay := d.marcado != nil && d.marcado.Cuantos > 0
	d.pie(a.t("pdf.menu.download"), !hay, func() {
		nombre := a.p.nombreSinExtension() + " - " + rotulo + "." + d.extension()
		a.p.guardarTexto(nombre, d.marcado.Texto)
		a.cerrar()
	})
	_, bien := d.paginas.cuantas()
	switch {
	case hay:
		lista := ui.NuevaAreaTexto("")
		lista.Rotulo, lista.Filas, lista.Ancho = rotulo, filasDeLoMarcado, ancho
		lista.PonerTexto(strings.TrimPrefix(d.marcado.Texto, "\ufeff"))
		lista.SoloLectura(true)
		partes = append(partes, lista)
	case d.marcado != nil:
		partes = append(partes, notaDialogo(a.t(ninguno), ancho))
	case bien && a.fallo == "":
		partes = append(partes, notaDialogo(a.t("pdf.ai.working"), ancho))
	}
	copiar := ui.NuevoBoton(a.t("pdf.ai.copy"), func() {
		fyne.CurrentApp().Clipboard().SetContent(d.marcado.Texto)
		d.copiado = true
		a.rehacer()
	}).Con(ui.Secundario, ui.TallaMD)
	copiar.Inerte = !hay
	partes = append(partes, container.New(alPrincipio{}, copiar))
	if d.copiado {
		partes = append(partes, notaDialogo(a.t("ai.copied"), ancho))
	}
	return d.montar(partes...)
}

// rotulosDelInforme son las palabras del resumen: `rotulosDelResumen` del motor, que las
// tiene en inglés.
func (p *Pantalla) rotulosDelInforme() map[string]string {
	out := map[string]string{
		"titulo":  p.tv("pdf.report.title", i18n.Vars{"name": p.nombreSinExtension()}),
		"pagina":  p.tv("pdf.page.n", i18n.Vars{"n": "{n}"}),
		"anonimo": p.t("pdf.comments.anonymous"), "sinfecha": p.t("pdf.report.noDate"), "faltan": p.t("pdf.report.missing"),
		"sintexto": p.t("pdf.page.noText"), "respuesta": p.t("pdf.report.reply"), "columna-numero": p.t("pdf.report.number"), "columna-pagina": p.t("pdf.outline.pageLabel"), "columna-texto": p.t("pdf.report.marked"),
		"columna-tipo": p.t("pdf.field.type"), "columna-color": p.t("palette.colorLabel"), "columna-autor": p.t("pdf.meta.field.author"),
		"columna-fecha": p.t("pdf.report.date"), "columna-estado": p.t("pdf.comments.state.label"), "columna-comentario": p.t("pdf.kind.Text"),
	}
	for _, c := range ColoresAnotacion {
		out[c.Hex] = p.t(c.Clave)
	}
	for _, a := range p.Contenido.Anotaciones {
		out[a.Tipo] = p.t(claveDeTipo(a.Tipo))
	}
	for _, e := range estadosRevision {
		out[e] = p.t("pdf.comments.state." + e)
	}
	return out
}
