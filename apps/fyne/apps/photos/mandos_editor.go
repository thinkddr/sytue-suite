// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/visores"
)

// # Lo que ayuda a revelar en el panel del editor
//
// El ajuste automático y los filtros propios; el histograma y los demás visores, en
// panel_visores.go. Todo se calcula aquí, también con una foto cifrada.

// equilibrar es el «Ajuste automático»: exposición y contraste según la luz de la foto SIN
// color, en un solo cambio. Los demás ajustes no se tocan. Si no hay nada que mejorar, se
// dice y la receta se queda como está.
func (a *App) equilibrar() {
	e := a.ed
	if e == nil || !e.editable() || e.fuente == nil {
		return
	}
	exposicion, contraste, hay := ajusteAutomatico(histograma(visores.Contar(enPequenyo(e.fuente, ladoMuestra), nil)).Barras)
	if !hay {
		e.equilibrada = true
		a.pintarEditor()
		return
	}
	a.cambiarReceta(conValor(conValor(e.receta, api.PasoExposicion, exposicion), api.PasoContraste, contraste))
}

// ---- Los filtros propios ----

// nombreDeFiltro lo deja en lo que cabe en su botón.
func nombreDeFiltro(escrito string) string {
	letras := []rune(strings.TrimSpace(escrito))
	return strings.TrimSpace(string(letras[:min(len(letras), letrasFiltro)]))
}

func (a *App) filtrosPropios() []filtroGuardado { return leerFiltros(a.leerPersonal(claveFiltros)) }

func (a *App) ponerFiltros(l []filtroGuardado) {
	if l == nil {
		l = []filtroGuardado{}
	}
	a.ponerJSON(claveFiltros, l)
	a.pintarEditor()
}

// guardarFiltro pide el nombre y guarda los cuatro ajustes de color de ahora. Con el nombre
// de otro lo sustituye, en su sitio, también con el tope alcanzado.
func (a *App) guardarFiltro() {
	e := a.ed
	if e == nil || !e.editable() || sinValores(e.receta) {
		return
	}
	g := filtroGuardado{
		Exposicion: valorDe(e.receta, api.PasoExposicion), Contraste: valorDe(e.receta, api.PasoContraste),
		Saturacion: valorDe(e.receta, api.PasoSaturacion), Temperatura: valorDe(e.receta, api.PasoTemperatura),
	}
	a.preguntar(a.v.Traduce("editor.saveFilter"), a.v.Traduce("editor.saveFilterPrompt"), a.v.Traduce("editor.save"), "", func(escrito string) {
		if g.Nombre = nombreDeFiltro(escrito); g.Nombre == "" {
			return
		}
		propios := a.filtrosPropios()
		i := slices.IndexFunc(propios, func(f filtroGuardado) bool { return f.Nombre == g.Nombre })
		switch {
		case i >= 0:
			propios[i] = g
		case len(propios) >= topeFiltros:
			a.avisar(ui.AvisoAdvertencia, a.v.Traduce("editor.filterLimit", i18n.Vars{"count": topeFiltros}), "")
			return
		default:
			propios = append(propios, g)
		}
		a.ponerFiltros(propios)
		a.avisar(ui.AvisoExito, a.v.Traduce("editor.filterSaved"), "")
	})
}

// quitarFiltro lo olvida; «Deshacer» lo devuelve a su sitio. La foto se queda como está.
func (a *App) quitarFiltro(g filtroGuardado) {
	propios := a.filtrosPropios()
	i := slices.Index(propios, g)
	if i < 0 {
		return
	}
	a.ponerFiltros(slices.Delete(propios, i, i+1))
	a.avisarDeshacer(a.v.Traduce("editor.removeFilter", i18n.Vars{"name": g.Nombre}), func() {
		ahora := a.filtrosPropios()
		if len(ahora) < topeFiltros && !slices.ContainsFunc(ahora, func(f filtroGuardado) bool { return f.Nombre == g.Nombre }) {
			a.ponerFiltros(slices.Insert(ahora, min(i, len(ahora)), g))
		}
	})
}

// sinValores dice si los cuatro ajustes de color están a 0: no hay filtro que guardar.
func sinValores(r api.Receta) bool { return Filtro{}.puesto(r) }

// ---- Lo que se pinta ----

// anchoPanel es lo que mide el panel del editor: su columna o, por debajo de `md`, la
// ventana.
func anchoPanel(v Vista) float32 {
	if v.Ventana < ui.CorteMD {
		return v.Ventana
	}
	return AnchoPanelEditor - tema.Borde
}

// opcionDelEditor es un botón que se queda pulsado: un filtro, una proporción.
func opcionDelEditor(rotulo string, elegida, inerte bool, al func()) *BotonEditor {
	b := NuevoBotonEditor(rotulo, al)
	b.MargenX, b.MargenY, b.Radio, b.Elegido, b.Inerte = margenOpcion(), tema.Espacio(0.5), tema.RadioSM, elegida, inerte
	return b
}

// filaFiltros son los de un toque y los propios —el que coincide con los deslizadores sale
// elegido, y pulsarlo lo quita—, y debajo lo que se hace con ellos y el histograma.
func filaFiltros(v Vista, d Editor) fyne.CanvasObject {
	apagado, t := d.apagado(), d.taller()
	hijos := make([]fyne.CanvasObject, 0, len(Filtros)+len(d.Propios))
	anyadir := func(rotulo string, f Filtro) {
		hijos = append(hijos, opcionDelEditor(rotulo, f.puesto(d.Receta), apagado, func() {
			if d.AlFiltro != nil {
				d.AlFiltro(f)
			}
		}))
	}
	for _, f := range Filtros {
		anyadir(v.Traduce(f.Clave), f)
	}
	var mio *filtroGuardado
	for _, g := range d.Propios {
		anyadir(g.Nombre, g.filtro())
		if mio == nil && g.filtro().puesto(d.Receta) {
			mio = &g
		}
	}
	ancho := anchoPanel(v) - 2*RellenoPanel
	guardar := ui.NuevoBoton(v.Traduce("editor.saveFilter"), d.AlGuardarFiltro).Con(ui.Fantasma, ui.TallaSM)
	guardar.Inerte = apagado || sinValores(d.Receta)
	acciones := []fyne.CanvasObject{guardar}
	if mio != nil {
		quitar := ui.NuevoBoton(v.Traduce("editor.removeFilter", i18n.Vars{"name": mio.Nombre}), func() { d.AlQuitarFiltro(*mio) }).Con(ui.Fantasma, ui.TallaSM)
		quitar.Inerte = apagado
		encoger(quitar, ancho)
		acciones = append(acciones, quitar)
	}
	acciones = append(acciones, opcionDelEditor(v.Traduce("editor.histogram"), t.luz.abierto, apagado, d.AlHistograma))
	flujo := ui.Flujo{Hueco: tema.Espacio(1), Ancho: ancho}
	bloques := []ui.Bloque{
		{Obj: ParrafoEn(v.Traduce("editor.filters"), tema.TextoSM, ui.Normal, "text", v.Variante), Margen: tema.Espacio(1.5)},
		{Obj: container.New(flujo, hijos...), Margen: tema.Espacio(1.5)},
		{Obj: container.New(flujo, acciones...)},
	}
	if t.luz.abierto {
		bloques[2].Margen = tema.Espacio(2)
		bloques = append(bloques, t.panelDeVisores(v, d)...)
	}
	return ui.PilaBloques(bloques...)
}

// encoger deja el rótulo de un botón en lo que cabe (`truncate`); entero, lo dice su nombre
// accesible.
func encoger(b *ui.Boton, cabe float32) {
	sobra := b.MinSize().Width - cabe
	if sobra <= 0 {
		return
	}
	t := ui.Texto(b.Texto, tema.TextoSM, ui.Medio, color.NRGBA{})
	ui.Truncar(t, b.Texto, tema.TextoSM, ui.Medio, ui.Medir(b.Texto, tema.TextoSM, ui.Medio).Width-sobra)
	b.Rotulo, b.Texto = b.Texto, t.Text
}

// botonAutomatico es «Ajuste automático» y, si no había nada que mejorar, que ya está bien.
func botonAutomatico(v Vista, d Editor) fyne.CanvasObject {
	b := ui.NuevoBoton(v.Traduce("editor.auto"), d.AlAutomatico).Con(ui.Secundario, ui.TallaSM)
	b.Inerte = d.apagado()
	bloques := []ui.Bloque{{Obj: b}}
	if d.Equilibrada {
		bloques[0].Margen = tema.Espacio(1)
		bloques = append(bloques, bloqueLargo(ui.NuevoParrafo(v.Traduce("editor.autoNothing"), tema.TextoXS, ui.Normal, "text-muted", v.Variante), 0))
	}
	return ui.PilaBloques(bloques...)
}
