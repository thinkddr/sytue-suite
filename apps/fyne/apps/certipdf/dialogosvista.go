// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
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
	case DialogoExportar, DialogoEnImagenes:
		// Lo escrito en el formulario también sale.
		p.conLasRespuestas(func() {
			p.montarDialogo(p.t("pdf.export.title"), ui.DialogoMD, func(a *dialogoAbierto) pintaDialogo {
				e := nuevoDialogoExportar(a)
				if d == DialogoEnImagenes {
					e.Formato = pdfoficina.PNG
				}
				return e.vista
			})
		})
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
	// rotulo es la clave del suyo; vacío, «Páginas».
	rotulo string
	// Con conCuales se eligen además solo las pares, las apaisadas…; hojas son las del
	// documento abierto. Si son menos que el total, no se sabe de cuál será.
	conCuales bool
	hojas     []Pagina
	cuales    string
}

func nuevoCampoDePaginas(total int, rehacer func()) *campoDePaginas {
	c := &campoDePaginas{entrada: entradaDialogo("1,3,5-8", 0), total: total, rehacer: rehacer}
	c.entrada.AlCambiar(func(s string) {
		if strings.Contains(s, ":") {
			c.entrada.PonerTexto(strings.ReplaceAll(s, ":", "")) // cuáles se elige en su lista
			return
		}
		c.rehacer()
	})
	return c
}

// campoConCuales es el que además elige solo las pares, las impares, las apaisadas o las verticales.
func (a *dialogoAbierto) campoConCuales() *campoDePaginas {
	c := nuevoCampoDePaginas(a.total(), a.rehacer)
	c.conCuales, c.hojas = true, a.p.Contenido.Paginas
	return c
}

// texto es lo que se manda: «1-20:pares».
func (c *campoDePaginas) texto() string {
	escritas := strings.TrimSpace(c.entrada.Texto())
	if !c.conCuales || c.cuales == "" {
		return escritas
	}
	return escritas + ":" + c.cuales
}

// poner es lo contrario de texto.
func (c *campoDePaginas) poner(texto string) {
	escritas, cuales := partesDePaginas(texto)
	c.cuales = cuales
	c.entrada.PonerTexto(escritas)
}

// elegidas son las páginas; nil si no se entiende, y vacío si ninguna es como se pide.
func (c *campoDePaginas) elegidas() []int { return paginasPedidas(c.texto(), c.total, c.hojas) }

// cuantas son las elegidas; false si no se entiende o no hay ninguna.
func (c *campoDePaginas) cuantas() (int, bool) {
	n := len(c.elegidas())
	return n, n > 0
}

// vale es la validación al enviar: si no, el foco va al campo, que dice por qué.
func (c *campoDePaginas) vale(obligado bool) bool {
	if obligado && c.texto() == "" && !c.entrada.Requerida() {
		return false
	}
	_, bien := c.cuantas()
	if !bien {
		if l := fyne.CurrentApp().Driver().CanvasForObject(c.entrada); l != nil {
			ui.Enfocar(l, c.entrada)
		}
	}
	return bien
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
	if vacio == "" {
		vacio = t("pdf.insert.fromHint", nil)
	}
	return c.vistaCon(t, vacio, ancho)
}

// vistaCon es la misma, y sin `vacio` no dice nada mientras valga.
func (c *campoDePaginas) vistaCon(t func(string, i18n.Vars) string, vacio string, ancho float32) fyne.CanvasObject {
	c.entrada.Rotulo = t(cmp.Or(c.rotulo, "pdf.dialog.organizar.pages"), nil)
	hueco := tema.Espacio(2)
	c.entrada.Ancho = ancho
	if c.conCuales {
		c.entrada.Ancho = (ancho - hueco) / 2
	}
	campo := etiquetado(c.entrada.Rotulo, c.entrada.Ancho, c.entrada)
	if c.conCuales {
		// La lista es un píxel más alta, y las dos se apoyan abajo.
		baja := max(altoSelectNativoSM-c.entrada.MinSize().Height, 0)
		campo = container.New(ui.Rejilla{Fijas: 2, Hueco: hueco},
			container.New(ui.Margen{Arr: baja}, campo), c.selectorDeCuales(t, c.entrada.Ancho))
	}
	partes := []fyne.CanvasObject{campo}
	if elegidas := c.elegidas(); len(elegidas) == 0 {
		mal := t("pdf.error.pagesNone", nil)
		if elegidas == nil {
			mal = t("pdf.pages.invalid", i18n.Vars{"total": c.total})
		}
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		partes = append(partes, ui.NuevoParrafo(mal, tema.Texto2XS, ui.Normal, "danger-text", v).A(ancho))
	} else if vacio != "" {
		partes = append(partes, notaDialogo(vacio, ancho))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, partes...)
}

// cualesPaginas son las del motor, en el orden de la web, con su rótulo.
var cualesPaginas = []struct{ cuales, clave string }{
	{"", "pdf.pages.all"},
	{motor.SoloPares, "pdf.pages.even"},
	{motor.SoloImpares, "pdf.pages.odd"},
	{motor.SoloApaisadas, "pdf.pages.landscape"},
	{motor.SoloVerticales, "pdf.pages.portrait"},
}

func (c *campoDePaginas) selectorDeCuales(t func(string, i18n.Vars) string, ancho float32) fyne.CanvasObject {
	nombres, elegida := make([]string, len(cualesPaginas)), 0
	for i, x := range cualesPaginas {
		nombres[i] = t(x.clave, nil)
		if x.cuales == c.cuales {
			elegida = i
		}
	}
	s := selectorDialogo(nombres, elegida, ancho, func(i int) { c.cuales = cualesPaginas[i].cuales; c.rehacer() })
	s.Rotulo = t("pdf.pages.which", nil)
	return etiquetado(s.Rotulo, ancho, s)
}
