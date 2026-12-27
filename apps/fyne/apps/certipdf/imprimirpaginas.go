// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// «Imprimir páginas…»: cuáles (o por marcadores), si van con los comentarios, marcas de corte y
// sangrado, sobreimpresión y si van como imagen. Es `ImprimirPaginas.tsx`.

// loQueSeImprime es lo que sale en el papel además de la página.
var loQueSeImprime = [...]struct {
	ver    motor.QueSeImprime
	rotulo string
}{
	{"", "pdf.print.what.all"},
	{motor.SinComentarios, "pdf.print.what.document"},
	{motor.SoloPagina, "pdf.print.what.page"},
}

// maxSangradoMM es el tope de sangrado en milímetros que admite el motor.
const maxSangradoMM = 50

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

func (q *queSeImprime) en(campos map[string]string) {
	if ver := loQueSeImprime[q.cual].ver; ver != "" {
		campos["anotaciones"] = string(ver)
	}
}

// sangradoEscrito lee el sangrado en mm (0..50); vacío vale 0.
func sangradoEscrito(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, true
	}
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > maxSangradoMM {
		return 0, false
	}
	return v, true
}

type dialogoImprimir struct {
	dialogoDePaginas
	paginas        *campoDePaginas
	que            queSeImprime
	comoImagen     bool
	marcas         bool
	sangrado       *ui.Entrada
	sangradoTexto  string
	sobreimpresion bool
	porMarcadores  bool
	marcadores     map[int]bool
}

// nuevoDialogoImprimir propone la página que se mira.
func nuevoDialogoImprimir(a *dialogoAbierto) *dialogoImprimir {
	d := &dialogoImprimir{
		dialogoDePaginas: dialogoDePaginas{a: a},
		paginas:          a.campoConCuales(),
		sangradoTexto:    "3",
		marcadores:       map[int]bool{},
	}
	d.paginas.rehacer = func() {}
	d.paginas.poner(strconv.Itoa(a.p.PaginaActual))
	d.paginas.rehacer = a.rehacer // aún no había nada que rehacer
	d.sangrado = entradaDialogo("3", 0)
	d.sangrado.Rotulo = a.t("pdf.print.bleed")
	d.sangrado.PonerTexto(d.sangradoTexto)
	d.sangrado.AlCambiar(func(s string) {
		d.sangradoTexto = s
		a.apagar(!d.listo())
	})
	return d
}

// tieneMarcadores dice si el documento trae índice por el que elegir páginas.
func (d *dialogoImprimir) tieneMarcadores() bool {
	return d.a.p.Contenido != nil && len(d.a.p.Contenido.Indice) > 0
}

// marcadoresElegidos son los índices 0-based en preorden marcados, ordenados.
func (d *dialogoImprimir) marcadoresElegidos() []int {
	if !d.tieneMarcadores() {
		return nil
	}
	total := len(d.a.p.Contenido.Indice)
	var out []int
	for idx, on := range d.marcadores {
		if on && idx >= 0 && idx < total {
			out = append(out, idx)
		}
	}
	slices.Sort(out)
	return out
}

// paginasDeMarcadores calcula las páginas (1-based) que cubren los marcadores elegidos.
func (d *dialogoImprimir) paginasDeMarcadores() ([]int, bool) {
	elegidos := d.marcadoresElegidos()
	if len(elegidos) == 0 {
		return nil, false
	}
	indice := make([]motor.Marcador, len(d.a.p.Contenido.Indice))
	for i, m := range d.a.p.Contenido.Indice {
		indice[i] = motor.Marcador{Titulo: m.Titulo, Pagina: m.Pagina, Nivel: m.Nivel}
	}
	pags0, err := motor.PaginasDeMarcadoresEnIndice(indice, d.a.total(), elegidos)
	if err != nil || len(pags0) == 0 {
		return nil, false
	}
	pags1 := make([]int, len(pags0))
	for i, p0 := range pags0 {
		pags1[i] = p0 + 1
	}
	return pags1, true
}

// listo dice si lo elegido se puede mandar a imprimir.
func (d *dialogoImprimir) listo() bool {
	if d.marcas {
		if _, ok := sangradoEscrito(d.sangradoTexto); !ok {
			return false
		}
	}
	if d.porMarcadores && d.tieneMarcadores() {
		_, ok := d.paginasDeMarcadores()
		return ok
	}
	_, bien := d.paginas.cuantas()
	return bien
}

// campos son los que se mandan a `/pdf/pages` (`op: imprimir`).
func (d *dialogoImprimir) campos() map[string]string {
	campos := map[string]string{}
	if d.porMarcadores && d.tieneMarcadores() {
		elegidos := d.marcadoresElegidos()
		partes := make([]string, len(elegidos))
		for i, idx := range elegidos {
			partes[i] = strconv.Itoa(idx)
		}
		campos["marcadores"] = strings.Join(partes, ",")
	} else {
		d.paginas.en(campos)
	}
	d.que.en(campos)
	if d.comoImagen {
		campos["imagen"] = "1"
	}
	if d.marcas {
		campos["marcas"] = "1"
		if v, ok := sangradoEscrito(d.sangradoTexto); ok && v > 0 {
			campos["sangrado"] = strconv.FormatFloat(v, 'f', -1, 64)
		}
	}
	if d.sobreimpresion {
		campos["sobreimpresion"] = "1"
	}
	return campos
}

func (d *dialogoImprimir) vistaMarcadores(ancho float32) fyne.CanvasObject {
	a := d.a
	indice := a.p.Contenido.Indice
	filas := make([]fyne.CanvasObject, 0, len(indice))
	for i, m := range indice {
		idx := i
		sangria := float32(min(max(m.Nivel, 0), 6)) * tema.Espacio(4)
		rotulo := m.Titulo
		if m.Pagina >= 0 {
			rotulo += " (" + a.p.Contenido.NombreDePagina(m.Pagina+1) + ")"
		}
		c := casillaDeDialogo(rotulo, d.marcadores[idx], max(ancho-sangria, 80), func(si bool) {
			if si {
				d.marcadores[idx] = true
			} else {
				delete(d.marcadores, idx)
			}
			a.rehacer()
		})
		if sangria > 0 {
			c = container.New(ui.Margen{Izq: sangria}, c)
		}
		filas = append(filas, c)
	}
	lista := fyne.CanvasObject(container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...))
	if len(filas) > 6 {
		lista = container.New(topeAlto{alto: tema.Espacio(48)}, container.NewVScroll(lista))
	}
	partes := []fyne.CanvasObject{notaDialogo(a.t("pdf.print.bookmarksHint"), ancho), lista}
	if pags, ok := d.paginasDeMarcadores(); ok {
		partes = append(partes, notaDialogo(a.t("pdf.dialog.organizar.pages")+": "+comoRangos(pags), ancho))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, partes...)
}

func (d *dialogoImprimir) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	d.pie(a.t("pdf.menu.print"), !d.listo(), func() {
		campos := d.campos()
		a.cerrar()
		a.p.imprimirPaginas(campos)
	})
	var partes []fyne.CanvasObject
	if d.tieneMarcadores() {
		partes = append(partes, casillaDeDialogo(a.t("pdf.print.byBookmarks"), d.porMarcadores, ancho, func(si bool) {
			d.porMarcadores = si
			a.rehacer()
		}))
	}
	if d.porMarcadores && d.tieneMarcadores() {
		partes = append(partes, d.vistaMarcadores(ancho))
	} else {
		partes = append(partes, d.paginas.vista(a.p.tv, "", ancho))
	}
	partes = append(partes, d.que.vista(a, ancho))
	imagen := casillaDeDialogo(a.t("pdf.print.asImage"), d.comoImagen, ancho, func(si bool) { d.comoImagen = si })
	partes = append(partes, container.New(ui.Columna{Hueco: tema.Espacio(1)}, imagen, notaDialogo(a.t("pdf.print.asImage.note"), ancho)))
	marcas := casillaDeDialogo(a.t("pdf.print.marks"), d.marcas, ancho, func(si bool) {
		d.marcas = si
		a.rehacer()
	})
	if d.marcas {
		d.sangrado.Ancho = ancho
		d.sangrado.Rotulo = a.t("pdf.print.bleed")
		partes = append(partes, container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, marcas, etiquetado(d.sangrado.Rotulo, ancho, d.sangrado)))
	} else {
		partes = append(partes, marcas)
	}
	partes = append(partes, casillaDeDialogo(a.t("pdf.print.overprint"), d.sobreimpresion, ancho, func(si bool) { d.sobreimpresion = si }))
	return d.montar(partes...)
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
