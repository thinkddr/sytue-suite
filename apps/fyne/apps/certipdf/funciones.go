// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Buscar una función por su nombre y usarla, sin saber en qué pestaña está: CertiPDF pone en la
// paleta de la suite (⌘K, Alt+Q) lo de la cinta y lo que hay dentro de los diálogos y de los
// paneles. Es `Funciones.tsx`.

const (
	// capaFunciones es el id de la capa y maxFunciones su `limite: 12`.
	capaFunciones = "certipdf"
	maxFunciones  = 12
	// esperaDelSitio es cuánto se espera a que esté lo que se pide: hay diálogos que antes
	// preguntan qué pueden ofrecer.
	esperaDelSitio = 5 * time.Second
	// aireDelSitio es lo que se deja por encima.
	aireDelSitio float32 = 8
)

// apartado es lo que tiene nombre dentro de un diálogo o de un panel y no en la cinta. Sin
// diálogo, es de un panel.
type apartado struct {
	dialogo Dialogo
	panel   PanelActivo
	claves  []string
}

// apartados son los de `APARTADOS`, en su orden.
var apartados = []apartado{
	{dialogo: DialogoOrganizar, claves: []string{
		"pdf.op.extraer", "pdf.op.borrar", "pdf.op.rotar", "pdf.op.invertir", "pdf.op.combinar", "pdf.op.insertar", "pdf.op.reemplazar",
	}},
	{dialogo: DialogoDividir, claves: []string{"pdf.split.every", "pdf.split.size", "pdf.split.blank", "pdf.split.ranges"}},
	{dialogo: DialogoRecomponer, claves: []string{
		"pdf.recompose.interleave", "pdf.recompose.split", "pdf.recompose.grid", "pdf.recompose.sheets", "pdf.recompose.booklet",
		"pdf.recompose.poster",
	}},
	{dialogo: DialogoCapas, claves: []string{"pdf.op.background", "pdf.op.number", "pdf.op.bates", "pdf.op.header", "pdf.op.footer"}},
	{dialogo: DialogoHerramientas, claves: []string{
		"pdf.tools.compress", "pdf.tools.crop", "pdf.tools.gray", "pdf.tools.scans", "pdf.tools.size", "pdf.tools.ocr",
		"pdf.tools.archive", "pdf.links.fromText",
	}},
	{dialogo: DialogoProteger, claves: []string{"pdf.dialog.proteger.clean", "pdf.meta.editTitle", "pdf.space.fonts", "pdf.initial.title"}},
	{panel: PanelIndice, claves: []string{"pdf.outline.fromTitles", "pdf.outline.page", "pdf.dest.title", "pdf.article.title"}},
	{panel: PanelAdjuntos, claves: []string{"pdf.attachments.add"}},
	{panel: PanelComentarios, claves: []string{"pdf.comments.import", "pdf.comments.export", "pdf.comments.flatten"}},
	{panel: PanelCampos, claves: []string{
		"pdf.fields.export", "pdf.fields.import", "pdf.fields.flatten", "pdf.fields.reset", "pdf.data.gather", "pdf.data.fill",
	}},
	{panel: PanelFirmas, claves: []string{"pdf.ltv.title"}},
	{panel: PanelBuscar, claves: []string{"pdf.replace.title", "pdf.markSearch.title", "pdf.redactSearch.title"}},
}

// UsarPaleta engancha el documento abierto a la paleta de la barra que tiene delante. Dentro de
// un conjunto la barra es de todas las secciones: se la vuelven a dar al pasar al frente,
// después de SoltarPaleta. nil no hace nada.
func (p *Pantalla) UsarPaleta(pa *ui.PaletaDeLaSuite) {
	if pa == nil || pa == p.paleta {
		return
	}
	p.SoltarPaleta()
	// Se calculan cada vez que se abre: lo que hay depende del documento y de cómo se ve.
	dejar := pa.Oir(func(abierta bool, consulta string) {
		if abierta && consulta == "" {
			pa.PonerCapa(capaFunciones, ui.CapaDePaleta{Comandos: p.funciones(), Limite: maxFunciones})
		}
	})
	p.paleta, p.dejarPaleta = pa, func() { dejar(); pa.QuitarCapa(capaFunciones) }
	p.barra.AlBuscar = p.buscarFuncion
	p.Recomponer()
}

// PaletaPropia es para una ventana sin la barra de la suite, la edición local: la pantalla lleva
// la suya, con su Ctrl+K, y en ella solo están las funciones.
func (p *Pantalla) PaletaPropia(t *i18n.Translator, c fyne.Canvas) {
	pa := ui.NuevaPaletaDeLaSuite(t)
	pa.EnLienzo(c)
	pa.Marca(p.t("pdf.functions.search"))
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: fyne.KeyModifierShortcutDefault}, func(fyne.Shortcut) { pa.Alternar() })
	p.UsarPaleta(pa)
}

// SoltarPaleta le quita sus funciones: con otra sección delante no son de lo que se ve.
func (p *Pantalla) SoltarPaleta() {
	if p.dejarPaleta != nil {
		p.dejarPaleta()
	}
	p.paleta, p.dejarPaleta, p.barra.AlBuscar = nil, nil, nil
}

// buscarFuncion abre la paleta: es lo de Alt+Q y el botón de la cinta.
func (p *Pantalla) buscarFuncion() {
	if p.paleta != nil {
		p.paleta.Abrir()
	}
}

// funciones son todas las que hay para el documento abierto; ninguna sin él, o con un diálogo
// suyo delante, que habría que dejar a medias.
func (p *Pantalla) funciones() []ui.ComandoDePaleta {
	if p.Contenido == nil || p.doc == nil || !p.enDocumento() || p.comparada != nil || p.dialogo != nil {
		return nil
	}
	l := &listaDeFunciones{p: p, teclas: p.teclasPorNombre()}
	l.deLaCinta()
	l.deLosPaneles()
	l.deLosApartados()

	l.grupo = p.t("pdf.shortcuts.group.actions")
	l.poner("pdf.shortcuts.goTo", p.pedirPagina)
	l.poner("pdf.shortcuts.save", p.guardarRespuestas)
	l.poner("pdf.shortcuts.undo", p.deshacer)
	l.poner("pdf.shortcuts.title", func() {
		if c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz); c != nil {
			p.verAtajos(c)
		}
	})
	return l.fuera
}

// teclasPorNombre son las de la hoja de «?», por el nombre de lo que hacen.
func (p *Pantalla) teclasPorNombre() map[string]string {
	out := map[string]string{}
	for _, g := range p.gruposDeAtajos() {
		for _, a := range g.Atajos {
			out[a.Descripcion] = strings.Join(a.Teclas, " ")
		}
	}
	return out
}

// listaDeFunciones junta las funciones; grupo es el encabezado de las que se van poniendo.
type listaDeFunciones struct {
	p      *Pantalla
	grupo  string
	teclas map[string]string
	fuera  []ui.ComandoDePaleta
}

func (l *listaDeFunciones) poner(clave string, hacer func()) {
	l.ponerCon(l.p.t(clave), "", iconos.Ninguno, hacer)
}

func (l *listaDeFunciones) ponerCon(rotulo, pista string, icono iconos.Icono, hacer func()) {
	if pista == "" {
		pista = l.teclas[rotulo]
	}
	l.fuera = append(l.fuera, ui.ComandoDePaleta{
		ID: "pdf:" + l.grupo + ":" + rotulo, Rotulo: rotulo, Grupo: l.grupo, Icono: icono, Pista: pista, Ejecutar: hacer,
	})
}

// deLaCinta saca las funciones de los propios botones de las seis pestañas: lo que se añada a
// la cinta se encuentra sin apuntarlo aquí.
func (l *listaDeFunciones) deLaCinta() {
	b := l.p.barra
	activa, grupos, porciento := b.activa, b.grupos, b.porciento
	defer func() { b.activa, b.grupos, b.porciento = activa, grupos, porciento }()
	for q := PestInicio; q <= PestVer; q++ {
		b.activa, b.grupos = q, nil
		l.grupo = b.t(rotuloPestana[q])
		b.bandaDeGrupos()
		for _, g := range b.grupos {
			if g.Rotulo == b.t("pdf.ribbon.group.stroke") {
				continue // es con qué se dibuja, no algo que hacer
			}
			for _, o := range g.Controles {
				l.deUnMando(o, "")
			}
		}
		if q == PestAnotar {
			for _, o := range b.botonesDeHerramienta(masMedidas) {
				l.deUnMando(o, "")
			}
		}
		if q == PestVer && !b.EnColumna {
			l.poner("pdf.zoom.visible", func() { b.ajuste(AjusteContenido) })
			l.poner("pdf.initial.actual", func() { l.p.PonerZoom(zoomDe(100)) })
		}
		if q == PestOrganizar {
			l.deUnMando(b.siSeCopia(b.botonDialogo("pdf.tools.images", DialogoEnImagenes)), "")
			l.poner("pdf.many.title", l.p.buscarEnVarios)
		}
	}
}

// deUnMando son las de un control de la cinta: un botón es una, y una lista, una por opción. Lo
// apagado con su motivo —lo que el autor no deja— se ofrece, y al elegirlo se dice por qué no;
// lo que ahora no hace nada, no.
func (l *listaDeFunciones) deUnMando(o fyne.CanvasObject, pista string) {
	switch x := o.(type) {
	case *ui.Pista:
		l.deUnMando(x.Hijo, x.Rotulo)
	case *fyne.Container:
		for _, h := range x.Objects {
			l.deUnMando(h, pista)
		}
	case *Accion:
		if x == l.p.barra.porciento || x.Despliega {
			return // lo que da a elegir se encuentra aparte
		}
		l.deUnBoton(x.Texto, pista, iconos.Ninguno, x.Inerte, x.AlPulsar)
	case *ui.BotonIcono:
		icono := x.Icono
		if x.Glifo != nil {
			icono = iconos.Ninguno // la paleta solo pinta los del catálogo
		}
		l.deUnBoton(x.Rotulo, pista, icono, x.Inerte, x.AlPulsar)
	case *ui.Selector:
		for i, opcion := range x.Opciones {
			l.ponerCon(opcion, x.Rotulo, iconos.Ninguno, func() { x.AlElegir(i) })
		}
	}
}

func (l *listaDeFunciones) deUnBoton(rotulo, pista string, icono iconos.Icono, apagado bool, hacer func()) {
	switch {
	case !apagado:
		l.ponerCon(rotulo, "", icono, hacer)
	case pista != "" && pista != rotulo:
		l.ponerCon(rotulo, pista, icono, func() { l.p.avisarDe(pista) })
	}
}

func (l *listaDeFunciones) deLosPaneles() {
	p := l.p
	l.grupo = p.t("pdf.panel.title")
	for _, x := range tiraDelPanel(p.Contenido) {
		l.poner(x.clave, func() { p.abrirPanel(x.id) })
	}
	if p.Trabajando {
		return
	}
	l.poner("pdf.press", p.abrirImprenta)
	l.poner("pdf.actions.doc.title", p.abrirAcciones)
}

func (l *listaDeFunciones) deLosApartados() {
	p := l.p
	for _, a := range apartados {
		if a.dialogo != SinDialogo && p.Trabajando {
			continue // como los botones de la cinta que los abren
		}
		l.grupo = p.t(a.titulo(p.Contenido))
		for _, clave := range a.claves {
			l.poner(clave, func() { p.verApartado(a, p.t(clave)) })
		}
	}
}

// titulo es la clave de cómo se llama donde está.
func (a apartado) titulo(c *Contenido) string {
	switch a.dialogo {
	case SinDialogo:
		for _, x := range tiraDelPanel(c) {
			if x.id == a.panel {
				return x.clave
			}
		}
	case DialogoDividir:
		return "pdf.menu.split"
	case DialogoRecomponer:
		return "pdf.menu.recompose"
	default:
	}
	return "pdf.dialog." + nombreDialogo[a.dialogo] + ".title"
}

// avisarDe enseña una frase en la franja de avisos.
func (p *Pantalla) avisarDe(frase string) {
	p.Error, p.Aviso = "", frase
	p.Recomponer()
}

// verApartado abre el diálogo o el panel y deja delante lo que se llama así.
func (p *Pantalla) verApartado(a apartado, nombre string) {
	if a.dialogo == SinDialogo {
		p.abrirPanel(a.panel)
		if p.panel != nil && p.panel.Abierto() == a.panel {
			llevarA(p.panel.raiz, func() *container.Scroll { return p.panel.desplazador }, nombre)
		}
		return
	}
	abrir := func() {
		antes := p.dialogo
		p.abrirDialogo(a.dialogo)
		if d := p.dialogo; d != nil && d != antes {
			d.llevarA(nombre)
		}
	}
	if a.dialogo == DialogoDividir || a.dialogo == DialogoRecomponer {
		abrir() // no necesitan lo escrito en el formulario
		return
	}
	p.conLasRespuestas(abrir)
}

// llevarA deja delante lo que se llama así. Hay diálogos que antes preguntan qué pueden ofrecer:
// si aún no está se espera y, si lo que llega lo empuja, se vuelve a traer.
func (a *dialogoAbierto) llevarA(nombre string) {
	e := &sitioEsperado{nombre: nombre, hasta: time.Now().Add(esperaDelSitio)}
	a.espera = e
	a.verLoEsperado()
}

// sitioEsperado es lo que se ha pedido por su nombre en un diálogo; llego es que ya se ha dejado
// delante, y quieto, cómo quedó todo entonces.
type sitioEsperado struct {
	nombre string
	hasta  time.Time
	llego  bool
	quieto comoEsta
}

// comoEsta es por dónde va alguien en un diálogo: en qué campo, con qué escrito y a qué altura.
type comoEsta struct {
	foco    fyne.Focusable
	escrito string
	y       float32
}

func (a *dialogoAbierto) comoEsta() comoEsta {
	x := comoEsta{foco: a.enfocado(), y: a.dlg.Desplazador().Offset.Y}
	if e, ok := x.foco.(*ui.Entrada); ok {
		x.escrito = e.Texto()
	}
	return x
}

func (a *dialogoAbierto) enfocado() fyne.Focusable {
	if c := fyne.CurrentApp().Driver().CanvasForObject(a.p.raiz); c != nil {
		return c.Focused()
	}
	return nil
}

// seguirEsperando se llama antes de rehacer el cuerpo: a quien ya se ha puesto a otra cosa no se
// le mueve nada.
func (a *dialogoAbierto) seguirEsperando() {
	if e := a.espera; e != nil && (time.Now().After(e.hasta) || a.comoEsta() != e.quieto) {
		a.espera = nil
	}
}

// verLoEsperado se llama con el cuerpo ya rehecho.
func (a *dialogoAbierto) verLoEsperado() {
	e := a.espera
	if e == nil {
		return
	}
	a.espera = nil // abrir lo plegado rehace el cuerpo
	if s := a.dlg.Desplazador(); e.llego {
		ponerDelante(a.cuerpo, s, e.nombre)
	} else {
		e.llego = llevarA(a.cuerpo, func() *container.Scroll { return s }, e.nombre)
	}
	e.quieto = a.comoEsta()
	a.espera = e
}

// llevarA deja delante el sitio de `donde` que se llama así: elige la opción o abre lo plegado, y
// lo trae a la vista. Un botón no se pulsa: buscar una función no es mandar hacerla.
func llevarA(donde *fyne.Container, desplaza func() *container.Scroll, nombre string) bool {
	sitio, _ := porSuNombre(donde, nombre)
	if sitio == nil {
		return false
	}
	switch x := sitio.(type) {
	case *ui.Selector:
		if i := slices.Index(x.Opciones, nombre); i != x.Elegida {
			x.Elegida = i
			x.AlElegir(i)
		}
	case *detalles:
		if !x.abierto {
			x.AlPulsar()
		}
	case *Accion:
		if x.Elige {
			x.AlPulsar()
		}
	}
	// Lo de alrededor se ha podido volver a montar.
	ponerDelante(donde, desplaza(), nombre)
	return true
}

// ponerDelante trae a la vista lo que se llama así, y le da el foco. Un título o lo desplegado
// van arriba, que lo suyo viene detrás.
func ponerDelante(donde *fyne.Container, s *container.Scroll, nombre string) {
	sitio, foco := porSuNombre(donde, nombre)
	if sitio == nil {
		return
	}
	d := fyne.CurrentApp().Driver()
	y, alto := d.AbsolutePositionForObject(sitio).Y-d.AbsolutePositionForObject(s.Content).Y, sitio.Size().Height
	arriba := false
	switch sitio.(type) {
	case *ui.Rotulo, *ui.Parrafo, *detalles:
		arriba = true
	}
	if arriba || y < s.Offset.Y || y+alto > s.Offset.Y+s.Size().Height {
		tope := max(s.Content.MinSize().Height-s.Size().Height, 0)
		s.ScrollToOffset(fyne.NewPos(s.Offset.X, min(max(y-aireDelSitio, 0), tope)))
	}
	// En el móvil enfocar un campo saca el teclado, que tapa lo que se acaba de traer.
	if c := d.CanvasForObject(sitio); c != nil && foco != nil && !ui.EsTactil() {
		c.Focus(foco)
	}
}

// porSuNombre es lo que se llama así, en el orden en que se ve, y a qué se le da el foco: a ello
// mismo o, si es un título, al primer mando que lleva debajo.
func porSuNombre(donde fyne.CanvasObject, nombre string) (sitio fyne.CanvasObject, foco fyne.Focusable) {
	recorrer(donde, func(o fyne.CanvasObject) bool {
		if sitio == nil {
			if !seLlama(o, nombre) {
				return true
			}
			sitio = o
		}
		f, ok := o.(fyne.Focusable)
		if !ok || !enfocable(o) {
			return true
		}
		foco = f
		return false
	})
	return sitio, foco
}

func enfocable(o fyne.CanvasObject) bool {
	switch x := o.(type) {
	case *Accion:
		return !x.Inerte
	case *ui.Boton:
		return !x.Inerte
	case *ui.BotonIcono:
		return !x.Inerte
	case fyne.Disableable:
		return !x.Disabled()
	}
	return true
}

// seLlama dice si es lo que lleva ese nombre; lo plegado puede llevar detrás cuántos hay.
func seLlama(o fyne.CanvasObject, nombre string) bool {
	switch x := o.(type) {
	case *ui.Rotulo:
		return x.Texto == nombre
	case *ui.Parrafo:
		return x.Texto == nombre
	case *Accion:
		return x.Texto == nombre
	case *detalles:
		cuantos, es := strings.CutPrefix(x.resumen, nombre)
		return es && strings.Trim(cuantos, " 0123456789") == ""
	case *ui.Selector:
		return slices.Contains(x.Opciones, nombre)
	}
	return false
}

// recorrer visita lo que se ve, en orden; `seguir` devuelve false para parar.
func recorrer(o fyne.CanvasObject, seguir func(fyne.CanvasObject) bool) bool {
	if o == nil || !o.Visible() {
		return true
	}
	if !seguir(o) {
		return false
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case *container.Scroll:
		hijos = []fyne.CanvasObject{x.Content}
	case *ui.DesplazaLado:
		hijos = []fyne.CanvasObject{x.Contenido}
	case *ui.Pista:
		hijos = []fyne.CanvasObject{x.Hijo}
	case *recuadro:
		hijos = []fyne.CanvasObject{x.dentro}
	}
	for _, h := range hijos {
		if !recorrer(h, seguir) {
			return false
		}
	}
	return true
}
