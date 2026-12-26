// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

/*
El ÍNDICE del documento, que es `Indice.tsx`: se pliega por capítulos, señala el de lo que se está
viendo y lleva a cada sitio. Editarlo está en indiceeditor.go, y las cuentas del árbol, en
indicearbol.go.
*/

// arbolDelIndice es lo que se lleva entre recomposiciones del panel.
type arbolDelIndice struct {
	// Se abre como pide el documento, y así sigue mientras sean los mismos marcadores: de es cuáles.
	de       string
	abiertos map[int]bool
	// filas son las que se ven, y actual, la de lo que se está viendo; -1 es ninguna.
	filas  map[int]*filaIndice
	actual int
	// aLaVista es que hay que llevarla a donde se vea.
	aLaVista bool
	mandos   mandos
}

// sangriaIndice es el `paddingInlineStart` de la web: a partir de seis niveles no queda sitio para
// el título.
func sangriaIndice(nivel int) float32 { return float32(min(max(nivel, 0), 6)) * 0.75 * tema.Rem }

// indice es la lista en lectura con «Editar índice» o «Crear índice» debajo, o el borrador en
// edición (ver [panelIndice]).
func (p *PanelLateral) indice() fyne.CanvasObject {
	ancho := anchoUtil() - 2*tema.Espacio(1)
	var partes []fyne.CanvasObject
	if p.indiceP != nil {
		// Al volver se señala otra vez.
		p.arbolP.actual = -1
		partes = p.indiceP.edicion(ancho)
	} else {
		clave := "pdf.outline.edit"
		if len(p.c.Indice) == 0 {
			clave = "pdf.outline.create"
			partes = append(partes, parrafoVacio(p.t("pdf.outline.empty", nil), ancho))
		} else {
			partes = append(partes, p.arbolP.vista(p, ancho)...)
		}
		editar := botonPanel(p.t(clave, nil), tema.TextoXS, tema.Espacio(1.5), func() { p.editarIndice(p.c.Indice, nil) })
		editar.Peso, editar.FondoEncima, editar.Ancho = ui.Medio, "bg-subtle", ancho
		if p.titulosP == nil {
			p.titulosP = &indiceDeTitulos{l: p}
		}
		partes = append(partes, container.New(ui.Margen{Arr: tema.Espacio(1)}, editar))
		partes = append(partes, p.titulosP.vista(ancho)...)
	}
	partes = append(partes, p.destinos(ancho)...)
	partes = append(partes, p.articulos(ancho)...)
	return container.New(ui.Margen{Izq: tema.Espacio(1), Arr: tema.Espacio(1), Der: tema.Espacio(1), Abj: tema.Espacio(1)},
		container.New(ui.Columna{Hueco: tema.Espacio(1)}, partes...))
}

func (p *PanelLateral) irAlMarcador(m Marcador) {
	if p.AlIrA != nil {
		p.AlIrA(m.Pagina + 1)
	}
	if p.pant != nil && m.Altura != nil {
		p.pant.bajarEnLaPagina(m.Pagina+1, *m.Altura)
	}
}

func (x *arbolDelIndice) vista(p *PanelLateral, ancho float32) []fyne.CanvasObject {
	ms := p.c.Indice
	x.alDia(ms)
	x.mandos.empezar()
	x.filas = map[int]*filaIndice{}
	antes := x.actual
	x.actual = x.elActual(ms, p.PaginaActual)
	x.aLaVista = x.actual >= 0 && x.actual != antes

	var partes []fyne.CanvasObject
	conHijos := hayHijos(ms)
	if conHijos {
		partes = append(partes, plegarTodo(p, ancho, func(si bool) {
			for i := range ms {
				x.abiertos[i] = si
			}
			p.Recomponer()
		}))
	}
	seVen := losQueSeVen(ms, func(i int) bool { return x.abiertos[i] })
	filas := make([]fyne.CanvasObject, len(seVen))
	for k, i := range seVen {
		var delante fyne.CanvasObject
		if finDeRama(ms, i) > i+1 {
			b := mandoDe(&x.mandos, strconv.Itoa(i), botonDePlegar)
			delante = b
			alDiaDePlegar(p, b, ms[i], x.abiertos[i], func() {
				x.abiertos[i] = !x.abiertos[i]
				p.Recomponer()
			})
		}
		filas[k] = x.fila(p, i, delante, conHijos, ancho)
	}
	return append(partes, container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...))
}

// alDia: con otros marcadores se abre como los pida el documento.
func (x *arbolDelIndice) alDia(ms []Marcador) {
	var de strings.Builder
	for _, m := range ms {
		fmt.Fprintf(&de, "%d %s\n", m.Nivel, m.Titulo)
	}
	if x.abiertos != nil && de.String() == x.de {
		return
	}
	x.de, x.abiertos = de.String(), make(map[int]bool, len(ms))
	for i, m := range ms {
		x.abiertos[i] = m.Abierto
	}
}

// elActual es el de lo que se ve o, si está plegado, el capítulo que lo lleva dentro.
func (x *arbolDelIndice) elActual(ms []Marcador, pagina int) int {
	suyo, actual := marcadorDeLaPagina(ms, pagina-1), -1
	for _, i := range losQueSeVen(ms, func(i int) bool { return x.abiertos[i] }) {
		if i <= suyo {
			actual = i
		}
	}
	return actual
}

// alCambiarPagina señala otro si toca, y lo lleva a la vista.
func (x *arbolDelIndice) alCambiarPagina(p *PanelLateral) {
	if p.on != PanelIndice || p.indiceP != nil || len(x.filas) == 0 {
		return
	}
	antes := x.actual
	if x.actual = x.elActual(p.c.Indice, p.PaginaActual); x.actual == antes {
		return
	}
	for _, i := range []int{antes, x.actual} {
		if f := x.filas[i]; f != nil {
			f.actual = i == x.actual
			f.Refresh()
		}
	}
	x.aLaVista = true
	x.trasComponer(p)
}

func (x *arbolDelIndice) trasComponer(p *PanelLateral) {
	f := x.filas[x.actual]
	if p.on == PanelIndice && x.aLaVista && f != nil {
		p.llevarALaVista(f)
	}
}

func (x *arbolDelIndice) fila(p *PanelLateral, i int, delante fyne.CanvasObject, conHijos bool, ancho float32) fyne.CanvasObject {
	m := p.c.Indice[i]
	m.Titulo = p.nombreDelMarcador(m)
	f := nuevaFilaIndice()
	f.m, f.px, f.dedo, f.actual = m, tema.Espacio(1.5), true, i == x.actual
	f.ancho = ancho - sangriaIndice(m.Nivel)
	if conHijos {
		f.ancho -= anchoDePlegar()
	}
	nombre := []string{m.Titulo}
	if c, hay := tokens.TonoDeUsuario(m.Color); hay {
		nombre = append(nombre, p.t(c.Clave(), nil))
	}
	pista := ""
	switch {
	case m.Pagina >= 0:
		f.AlPulsar = func() { p.irAlMarcador(m) }
		nombre = append(nombre, p.t("pdf.page.n", i18n.Vars{"n": strconv.Itoa(m.Pagina + 1)}))
	case m.Web != "":
		f.fuera, f.AlPulsar = true, func() { abrirFuera(m.Web) }
		pista = p.t("pdf.link.external", i18n.Vars{"url": strings.TrimPrefix(m.Web, "mailto:")})
		nombre = append(nombre, pista)
	default:
		f.Inerte = true
		pista = p.t("pdf.outline.noTarget", nil)
		if nombre = append(nombre, pista); m.Hace != "" {
			f.nota = queHace(m.Hace, func(c string) string { return p.t(c, nil) })
			nombre = append(nombre, f.nota)
		}
	}
	f.Nombre = strings.Join(nombre, ". ")
	f.Refresh()
	x.filas[i] = f
	return enSuNivel(m.Nivel, delante, conHijos, p.conPista(f, pista))
}

// conPista le pone su `title`, si tiene.
func (p *PanelLateral) conPista(o fyne.CanvasObject, texto string) fyne.CanvasObject {
	if texto == "" || p.pant == nil {
		return o
	}
	return p.pant.barra.pista(o, texto)
}

// ---- Lo que comparte con el editor ----

// nombreDelMarcador: el que viene sin título se dice, que si no es una fila en blanco.
func (p *PanelLateral) nombreDelMarcador(m Marcador) string {
	if strings.TrimSpace(m.Titulo) == "" {
		return p.t("pdf.article.untitled", nil)
	}
	return m.Titulo
}

func hayHijos(ms []Marcador) bool {
	for i := 1; i < len(ms); i++ {
		if ms[i].Nivel > ms[i-1].Nivel {
			return true
		}
	}
	return false
}

// enSuNivel pone una fila con su sangría y el botón de plegarla delante. Si hay algo que plegar, la
// que no lo tiene deja su hueco: así los títulos de un nivel van a la misma altura.
func enSuNivel(nivel int, delante fyne.CanvasObject, conHijos bool, fila fyne.CanvasObject) fyne.CanvasObject {
	izq := sangriaIndice(nivel)
	if delante != nil {
		fila = container.New(filaCentrada{}, delante, fila)
	} else if conHijos {
		izq += anchoDePlegar()
	}
	return container.New(ui.Margen{Izq: izq}, fila)
}

func anchoDePlegar() float32 { return ui.SueloTactil(ui.LadoIconoSM) }

func botonDePlegar() *ui.BotonIcono {
	b := ui.NuevoBotonIcono(iconos.ChevronDerecha, "", nil)
	b.Lado, b.TamIcono = anchoDePlegar(), 12
	b.Trazo, b.TrazoEncima, b.FondoEncima = "text-muted", "", "bg-subtle"
	return b
}

func alDiaDePlegar(p *PanelLateral, b *ui.BotonIcono, m Marcador, abierto bool, plegar func()) {
	b.Icono = iconos.ChevronDerecha
	if abierto {
		b.Icono = iconos.ChevronAbajo
	}
	b.Rotulo, b.AlPulsar = p.t("pdf.outline.children", i18n.Vars{"titulo": p.nombreDelMarcador(m)}), plegar
	b.Refresh()
}

// plegarTodo son «Desplegar todo» y «Plegar todo».
func plegarTodo(p *PanelLateral, ancho float32, todos func(si bool)) fyne.CanvasObject {
	boton := func(clave string, si bool) fyne.CanvasObject {
		b := NuevaAccion(p.t(clave, nil), func() { todos(si) })
		b.Escalon, b.Peso, b.PX, b.PY, b.Radio = tema.Texto2XS, ui.Normal, tema.Espacio(1.5), tema.Espacio(1), radioFila
		b.Tinta, b.TintaEncima, b.FondoEncima, b.Sobre = "text-muted", "text", "bg-subtle", "menu-surface"
		return paraElDedo(b)
	}
	return container.New(ui.Flujo{Hueco: tema.Espacio(1), Ancho: ancho},
		boton("pdf.outline.expandAll", true), boton("pdf.outline.collapseAll", false))
}
