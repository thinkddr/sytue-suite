// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// El armazón de los diálogos de páginas: el `camposDeDialogo.tsx` de la web. A diferencia
// de los de `dialogos.go`, no se cierran si no ha salido bien: lo colocado en el
// organizador cuesta rehacerlo, y el motivo se dice dentro.

// abrirDialogoDeVista abre los que viven fuera de `dialogos.go`; false si no es de estos.
func (p *Pantalla) abrirDialogoDeVista(d Dialogo) bool {
	switch d {
	case DialogoPaginas:
		p.montarDialogo(p.t("pdf.menu.pages"), ui.DialogoXL, func(a *dialogoAbierto) pintaDialogo { return nuevoOrganizador(a).vista })
	case DialogoDividir:
		p.montarDialogo(p.t("pdf.menu.split"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoDividir(a).vista })
	case DialogoRecomponer:
		p.montarDialogo(p.t("pdf.menu.recompose"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoRecomponer(a).vista })
	case DialogoRotulos:
		p.montarDialogo(p.t("pdf.menu.labels"), ui.DialogoLG, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoRotulos(a).vista })
	case DialogoImagenes:
		p.montarDialogo(p.t("pdf.menu.images"), ui.DialogoLG, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoImagenes(a).vista })
	case DialogoResumen:
		p.montarDialogo(p.t("pdf.comments.report"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoResumen(a).vista })
	case DialogoRecuento:
		p.montarDialogo(p.t("wordcount.title"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoRecuento(a).vista })
	case DialogoTransiciones:
		p.montarDialogo(p.t("pdf.trans.title"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoTransiciones(a).vista })
	case DialogoAcciones:
		// Por la acción pasa el fichero, con sus respuestas.
		p.conLasRespuestas(func() {
			p.montarDialogo(p.t("pdf.menu.actions"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoAcciones(a).vista })
		})
	case DialogoComparar:
		// Lo que se compara es el documento con sus respuestas.
		p.conLasRespuestas(func() {
			p.montarDialogo(p.t("pdf.dialog.comparar.title"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo { return nuevoDialogoComparar(a).vista })
		})
	default:
		return false
	}
	return true
}

type pintaDialogo = func(ancho float32) fyne.CanvasObject

func (p *Pantalla) montarDialogo(titulo string, talla ui.TallaDialogo, armar func(*dialogoAbierto) pintaDialogo) {
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil {
		return
	}
	a := &dialogoAbierto{p: p, cuerpo: container.New(ui.Columna{}), talla: talla}
	a.pintar = armar(a)
	a.dlg = ui.NuevoDialogo(titulo, a.cuerpo).Con(talla, nil)
	a.dlg.AlCerrar = a.cerrar
	p.dialogo = a
	a.rehacer()
	a.dlg.Mostrar(c)
}

// abierto dice si sigue siendo el diálogo que se ve: lo que se le contesta tarde a uno
// cerrado no se pinta.
func (a *dialogoAbierto) abierto() bool { return a.p.dialogo == a }

// dialogoDePaginas es lo que tienen en común: los márgenes del cuerpo y el pie.
type dialogoDePaginas struct{ a *dialogoAbierto }

func (d *dialogoDePaginas) montar(partes ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, partes...)
}

// pie son «Cancelar» y el botón que hace el trabajo; Intro en un campo es ese botón.
func (d *dialogoDePaginas) pie(rotulo string, inerte bool, enviar func()) {
	a := d.a
	inerte = inerte || a.p.Trabajando
	si := ui.NuevoBoton(rotulo, enviar).Con(ui.Primario, ui.TallaMD)
	si.Inerte = inerte
	a.enviar = func() {
		if !si.Inerte {
			enviar()
		}
	}
	a.pie, a.botonAplicar = container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
		ui.NuevoBoton(a.t("pdf.cancel"), a.descartar).Con(ui.Fantasma, ui.TallaMD), si), si
}

// pieDeTanda es el de lo que pasa por muchos documentos: parar y, al acabar, volver o cerrar.
func (d *dialogoDePaginas) pieDeTanda(acabada, parando bool, cerrar, volver func()) {
	t := d.a.t
	if acabada {
		d.a.pie = container.New(ui.Fila{Hueco: ui.HuecoPieDialogo},
			ui.NuevoBoton(t("mobile.back"), volver).Con(ui.Fantasma, ui.TallaMD),
			ui.NuevoBoton(t("pdf.close"), cerrar).Con(ui.Primario, ui.TallaMD))
		return
	}
	rotulo := "pdf.autoscroll.stop"
	if parando {
		rotulo = "pdf.working"
	}
	b := ui.NuevoBoton(t(rotulo), cerrar).Con(ui.Fantasma, ui.TallaMD)
	b.Inerte = parando
	d.a.pie = b
}

// apagar pone al día el botón que hace el trabajo, sin rehacer el diálogo.
func (a *dialogoAbierto) apagar(si bool) {
	if a.botonAplicar != nil {
		a.botonAplicar.Inerte = si
		a.botonAplicar.Refresh()
	}
}

// avisoDeColor es `rounded-md p-2 text-xs` con esos dos tokens.
func avisoDeColor(texto, tinta, fondo string, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := tema.Espacio(2)
	papel := ui.NuevoLiso(fondo)
	papel.Radio = tema.RadioMD
	return container.NewStack(papel, container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m},
		ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, tinta, v).A(ancho-2*m)))
}

// textoDeDialogo es `<p class="text-text-muted text-xs">`.
func textoDeDialogo(texto string, ancho float32) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text-muted", v).A(ancho)
}

// etiquetado es [conRotulo] con el rótulo partido en los renglones que haga falta: uno
// largo en una sola línea ensancharía la hoja del teléfono.
func etiquetado(rotulo string, ancho float32, controles ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: tema.Espacio(1)},
		append([]fyne.CanvasObject{textoDeDialogo(rotulo, ancho)}, controles...)...)
}

// casillaDeDialogo es `<label class="text-text-muted flex items-center gap-2 text-xs">`.
func casillaDeDialogo(rotulo string, marcada bool, ancho float32, f func(bool)) fyne.CanvasObject {
	return enDialogo(casillaDeFirma(rotulo, marcada, f), ancho)
}

func enDialogo(c *casillaNativa, ancho float32) fyne.CanvasObject {
	c.hueco, c.tinta, c.ancho = tema.Espacio(2), "text-muted", ancho
	if ui.EsTactil() {
		return container.New(&centradoEnAlto{alto: ui.SueloTactilBarra, llena: true}, c)
	}
	return c
}

// topeDePaginas es el de un documento que aún no se ha leído (`TOPE_DE_PAGINAS`).
const topeDePaginas = 10_000

// campoDePaginas es qué páginas, escritas a mano: vacío son todas, y lo que no se entiende
// se dice al escribirlo y no se manda.
type campoDePaginas struct {
	entrada *ui.Entrada
	total   int
	rehacer func()
}

func nuevoCampoDePaginas(total int, rehacer func()) *campoDePaginas {
	c := &campoDePaginas{entrada: entradaDialogo("1,3,5-8", 0), total: total, rehacer: rehacer}
	c.entrada.AlCambiar(func(string) { c.rehacer() })
	return c
}

func (c *campoDePaginas) texto() string { return strings.TrimSpace(c.entrada.Texto()) }

// elegidas son las páginas; ninguna si no se entiende.
func (c *campoDePaginas) elegidas() []int {
	return paginasEscritas(cmp.Or(c.texto(), "1-"+strconv.Itoa(c.total)), c.total)
}

// cuantas son las elegidas; false si no se entiende.
func (c *campoDePaginas) cuantas() (int, bool) {
	n := len(c.elegidas())
	return n, n > 0
}

// en pone el campo en los del cambio, si hay algo escrito.
func (c *campoDePaginas) en(campos map[string]string) map[string]string {
	if c.texto() != "" {
		campos["paginas"] = c.texto()
	}
	return campos
}

// vista es el campo con su nota; `vacio` es qué pasa si se deja así, y sin él van todas.
func (c *campoDePaginas) vista(t func(string, i18n.Vars) string, vacio string, ancho float32) fyne.CanvasObject {
	c.entrada.Ancho = ancho
	c.entrada.Rotulo = t("pdf.dialog.organizar.pages", nil)
	if vacio == "" {
		vacio = t("pdf.insert.fromHint", nil)
	}
	nota := notaDialogo(vacio, ancho)
	if _, ok := c.cuantas(); !ok {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		nota = ui.NuevoParrafo(t("pdf.pages.invalid", i18n.Vars{"total": c.total}), tema.Texto2XS, ui.Normal, "danger-text", v).A(ancho)
	}
	return etiquetado(c.entrada.Rotulo, ancho, c.entrada, nota)
}
