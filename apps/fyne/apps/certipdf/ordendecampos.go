// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// «Orden de tabulación»: el `OrdenDeCampos.tsx` de la web.

// camposPorPagina son los de cada una (desde 0), en el orden del tabulador.
func (c *Contenido) camposPorPagina() map[int][]campoEnSitio {
	return c.camposEn(func(x Campo) []SitioDeCampo { return x.Sitios })
}

func (c *Contenido) camposEn(sitios func(Campo) []SitioDeCampo) map[int][]campoEnSitio {
	out := map[int][]campoEnSitio{}
	if c == nil {
		return out
	}
	for _, x := range c.Campos {
		for i, s := range sitios(x) {
			out[s.Pagina] = append(out[s.Pagina], campoEnSitio{x: x, s: s, i: i})
		}
	}
	for _, suyos := range out {
		slices.SortStableFunc(suyos, func(a, b campoEnSitio) int { return a.s.Orden - b.s.Orden })
	}
	return out
}

// campoEnSitio es un campo en uno de sus sitios, el i.
type campoEnSitio struct {
	x Campo
	s SitioDeCampo
	i int
}

func (x campoEnSitio) cual() campoElegido { return campoElegido{x.x.Nombre, x.i} }

var modosDeOrden = []struct{ modo, clave string }{
	{"mano", "pdf.field.order.hand"}, {"filas", "pdf.field.order.rows"}, {"columnas", "pdf.field.order.columns"},
}

type filaDeOrden struct {
	nombre string
	orden  int
	*mandosDeOrden
}

// mandosDeOrden suben y bajan una fila de la lista de un diálogo.
type mandosDeOrden struct{ subir, bajar *ui.BotonIcono }

// mandosDeOrden los crea; el foco va con la fila: si ya no puede seguir, a su otro botón.
func (a *dialogoAbierto) mandosDeOrden(nombre string, mover func(paso int)) *mandosDeOrden {
	m := &mandosDeOrden{}
	boton := func(icono iconos.Icono, clave string, paso int) *ui.BotonIcono {
		return botonBarra(icono, a.t(clave)+": "+nombre, ui.LadoIconoSM, iconos.TallaXS, func() {
			mover(paso)
			a.rehacer()
			botones := []*ui.BotonIcono{m.subir, m.bajar}
			if paso > 0 {
				slices.Reverse(botones)
			}
			if c := fyne.CurrentApp().Driver().CanvasForObject(a.cuerpo); c != nil {
				c.Focus(botones[slices.IndexFunc(botones, func(b *ui.BotonIcono) bool { return !b.Inerte })])
			}
		})
	}
	m.subir, m.bajar = boton(iconos.ChevronArriba, "common.moveUp", -1), boton(iconos.ChevronAbajo, "common.moveDown", 1)
	return m
}

type dialogoOrden struct {
	dialogoDePaginas
	enPaginas map[int][]campoEnSitio
	conCampos []int
	modo      int
	paginas   *campoDePaginas
	pagina    int
	filas     []*filaDeOrden
	deAntes   []int
}

func nuevoDialogoOrden(a *dialogoAbierto) *dialogoOrden {
	c := a.p.Contenido
	d := &dialogoOrden{dialogoDePaginas: dialogoDePaginas{a: a}, enPaginas: c.camposPorPagina(), paginas: nuevoCampoDePaginas(c.Total, a.rehacer)}
	d.conCampos = slices.Sorted(maps.Keys(d.enPaginas))
	d.verPagina(max(slices.Index(d.conCampos, a.p.PaginaActual-1), 0))
	return d
}

func (d *dialogoOrden) verPagina(i int) {
	d.pagina, d.filas = 0, nil
	if i < len(d.conCampos) {
		d.pagina = d.conCampos[i]
	}
	for _, c := range d.enPaginas[d.pagina] {
		f := &filaDeOrden{nombre: cmp.Or(c.x.Nombre, c.x.Etiqueta), orden: c.s.Orden}
		if o := cmp.Or(c.s.Opcion, c.s.Valor); o != "" {
			f.nombre += " · " + o
		}
		f.mandosDeOrden = d.a.mandosDeOrden(f.nombre, func(paso int) {
			i := slices.Index(d.filas, f)
			d.filas[i], d.filas[i+paso] = d.filas[i+paso], d.filas[i]
		})
		d.filas = append(d.filas, f)
	}
	d.deAntes = d.orden()
}

func (d *dialogoOrden) orden() []int {
	out := make([]int, len(d.filas))
	for i, f := range d.filas {
		out[i] = f.orden
	}
	return out
}

// enSitio apaga el que ya no puede seguir. Los botones son los mismos aunque la fila se mueva:
// hay que repintarlos.
func (m *mandosDeOrden) enSitio(i, de int) {
	m.subir.Inerte, m.bajar.Inerte = i == 0, i == de-1
	m.subir.Refresh()
	m.bajar.Refresh()
}

func (d *dialogoOrden) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	hueco := tema.Espacio(3)
	medio := (ancho - hueco) / 2
	modos := make([]string, len(modosDeOrden))
	for i, m := range modosDeOrden {
		modos[i] = a.t(m.clave)
	}
	modo := selectorDialogo(modos, d.modo, medio, func(i int) { d.modo = i; a.rehacer() })
	modo.Rotulo = a.t("slides.arrange.order")
	datos := d.datos()
	d.pie(a.t("pdf.apply"), len(datos) == 0, func() {
		a.aplicarCon(api.PDFCambio{Op: "ordenar-campos", Datos: datos}, a.t("pdf.saved.fieldsOrdered"))
	})
	if d.modo > 0 {
		return d.montar(container.New(ui.Rejilla{Fijas: 2, Hueco: hueco},
			etiquetado(modo.Rotulo, medio, modo), d.paginas.vista(a.p.tv, "", medio)))
	}
	numeros := make([]string, len(d.conCampos))
	for i, n := range d.conCampos {
		numeros[i] = strconv.Itoa(n + 1)
	}
	pagina := selectorDialogo(numeros, max(slices.Index(d.conCampos, d.pagina), 0), medio, func(i int) { d.verPagina(i); a.rehacer() })
	pagina.Rotulo = a.t("pdf.outline.pageLabel")
	return d.montar(container.New(ui.Rejilla{Fijas: 2, Hueco: hueco},
		etiquetado(modo.Rotulo, medio, modo), etiquetado(pagina.Rotulo, medio, pagina)), d.lista(ancho))
}

func (d *dialogoOrden) lista(ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m, numero := tema.Espacio(2), tema.Espacio(6)
	filas := make([]fyne.CanvasObject, len(d.filas))
	for i, f := range d.filas {
		f.enSitio(i, len(d.filas))
		libre := ancho - 2*m - numero - 3*m - f.subir.MinSize().Width - f.bajar.MinSize().Width
		filas[i] = container.New(ui.Margen{Izq: m, Arr: tema.Espacio(0.5), Der: m, Abj: tema.Espacio(0.5)},
			container.New(filaCentrada{hueco: m},
				ui.NuevoParrafo(strconv.Itoa(i+1)+".", tema.TextoXS, ui.Normal, "text-muted", v).A(numero),
				ui.NuevoParrafo(f.nombre, tema.TextoSM, ui.Normal, "text", v).A(libre), f.subir, f.bajar))
	}
	marco := canvas.NewRectangle(nil)
	marco.StrokeColor, marco.StrokeWidth, marco.CornerRadius = tema.Color("border", v), tema.Borde, tema.RadioMD
	return container.NewStack(marco, container.New(ui.Columna{}, filas...))
}

// datos es el orden que se manda; nada si no hay qué cambiar.
func (d *dialogoOrden) datos() []motor.OrdenDePagina {
	if d.modo == 0 {
		orden := d.orden()
		if slices.Equal(orden, d.deAntes) {
			return nil
		}
		return []motor.OrdenDePagina{{Pagina: d.pagina, Modo: "mano", Orden: orden}}
	}
	paginas := d.conCampos
	if escrito := d.paginas.texto(); escrito != "" {
		paginas = nil
		for _, n := range paginasEscritas(escrito, d.a.p.Contenido.Total) {
			if len(d.enPaginas[n-1]) > 0 {
				paginas = append(paginas, n-1)
			}
		}
	}
	out := make([]motor.OrdenDePagina, len(paginas))
	for i, n := range paginas {
		out[i] = motor.OrdenDePagina{Pagina: n, Modo: modosDeOrden[d.modo].modo}
	}
	return out
}

func (p *Pantalla) abrirOrdenDeCampos() {
	if p.Contenido != nil && !p.Trabajando {
		p.montarDialogo(p.t("pdf.field.order"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoOrden(a).vista })
	}
}
