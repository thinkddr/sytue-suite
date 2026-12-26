// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// «Imprimir páginas…»: cuáles, si van con los comentarios y si van como imagen. Es `ImprimirPaginas.tsx`.

// loQueSeImprime es lo que sale en el papel además de la página.
var loQueSeImprime = [...]struct {
	ver    motor.QueSeImprime
	rotulo string
}{
	{"", "pdf.print.what.all"},
	{motor.SinComentarios, "pdf.print.what.document"},
	{motor.SoloPagina, "pdf.print.what.page"},
}

// queSeImprime es el desplegable, y lo elegido en él.
type queSeImprime struct{ cual int }

func (q *queSeImprime) vista(a *dialogoAbierto, ancho float32) fyne.CanvasObject {
	rotulos := make([]string, len(loQueSeImprime))
	for i, x := range loQueSeImprime {
		rotulos[i] = a.t(x.rotulo)
	}
	s := selectorDialogo(rotulos, q.cual, ancho, func(i int) { q.cual = i })
	s.Rotulo = a.t("pdf.print.what")
	return etiquetado(s.Rotulo, ancho, s)
}

func (q *queSeImprime) en(campos map[string]string) map[string]string {
	if ver := loQueSeImprime[q.cual].ver; ver != "" {
		campos["anotaciones"] = string(ver)
	}
	return campos
}

type dialogoImprimir struct {
	dialogoDePaginas
	paginas    *campoDePaginas
	que        queSeImprime
	comoImagen bool
}

// nuevoDialogoImprimir propone la página que se mira.
func nuevoDialogoImprimir(a *dialogoAbierto) *dialogoImprimir {
	d := &dialogoImprimir{dialogoDePaginas: dialogoDePaginas{a: a}, paginas: a.campoConCuales()}
	d.paginas.rehacer = func() {}
	d.paginas.poner(strconv.Itoa(a.p.PaginaActual))
	d.paginas.rehacer = a.rehacer // aún no había nada que rehacer
	return d
}

func (d *dialogoImprimir) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	_, bien := d.paginas.cuantas()
	d.pie(a.t("pdf.menu.print"), !bien, func() {
		campos := d.que.en(d.paginas.en(map[string]string{}))
		if d.comoImagen {
			campos["imagen"] = "1"
		}
		a.cerrar()
		a.p.imprimirPaginas(campos)
	})
	imagen := casillaDeDialogo(a.t("pdf.print.asImage"), d.comoImagen, ancho, func(si bool) { d.comoImagen = si })
	return d.montar(
		d.paginas.vista(a.p.tv, "", ancho), d.que.vista(a, ancho),
		container.New(ui.Columna{Hueco: tema.Espacio(1)}, imagen, notaDialogo(a.t("pdf.print.asImage.note"), ancho)),
	)
}

// pedirPaginasQueImprimir pregunta cuáles.
func (p *Pantalla) pedirPaginasQueImprimir() {
	if p.doc == nil || p.Contenido == nil || p.Trabajando || !puedeImprimir(p.Contenido.Permisos) || sinImpresion() {
		return
	}
	p.montarDialogo(p.t("pdf.print.some"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoImprimir(a).vista })
}

// imprimirPaginas saca las de esos campos a un PDF que no se guarda en ningún sitio y se lo da
// al sistema. Es una copia para el papel: el documento se queda como está, con sus firmas, y en
// ella se ven igual, así que no hay nada que preguntar; al motor sí hay que decírselo. En
// papel sale lo escrito en el formulario, así que primero se guarda.
func (p *Pantalla) imprimirPaginas(campos map[string]string) {
	campos["op"], campos["invalidar_firmas"] = motor.PagePrint, "1"
	p.conLasRespuestas(func() { p.imprimirCopia(campos) })
}
