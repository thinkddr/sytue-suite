// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// AnchoEsquema es el del carril cuando enseña el esquema en vez de las miniaturas
// (`ESQUEMA_W` de SlidesCanvas.tsx).
const AnchoEsquema float32 = 320

// sangriaEsquema es el tabulador de los campos: el `[tab-size:3]` de la web.
const sangriaEsquema = 1

// AlternarEsquema cambia las miniaturas del carril por el texto de las diapositivas, y al revés.
// Es de la vista: no toca el documento.
func (e *Editor) AlternarEsquema() {
	e.TerminarEscritura()
	e.esquema = !e.esquema
	e.recomponer()
	e.raiz.Refresh()
	e.refrescarCinta()
}

// verEsquema: el patrón no tiene diapositivas que enseñar.
func (e *Editor) verEsquema() bool { return e.esquema && !e.patron }

// BotonesDeVista es [editor.LienzoConVista]: el suyo del grupo «Mostrar» de la pestaña Vista.
func (e *Editor) BotonesDeVista(c *editor.Contexto) []fyne.CanvasObject {
	b := editor.NuevoBotonCinta(iconos.EdEsquema, c.Traducir("slides.outline.view"), e.AlternarEsquema)
	b.Activo = e.esquema
	return []fyne.CanvasObject{b}
}

// panelEsquema es `EsquemaPanel.tsx`: por cada diapositiva su número y un campo por caja de
// texto. Aquí van el teclado y el cursor; qué le pasa al HTML de cada caja, en esquema.go.
//
// El tabulador sube y baja de nivel, así que para salir del campo con el teclado hay que pulsar
// antes Esc: lo dice la nota de arriba.
type panelEsquema struct {
	e       *Editor
	caja    *fyne.Container
	nota    *ui.Parrafo
	filas   []filaEsquema
	campos  map[string]*campoEsquema
	ancho   float32
	alto    float32
	marca   *canvas.Rectangle
	conNota bool
}

type filaEsquema struct {
	numero *numeroEsquema
	textos []fyne.CanvasObject // *campoEsquema, o *ui.Parrafo si la caja solo se lee
}

func nuevoPanelEsquema(e *Editor) *panelEsquema {
	p := &panelEsquema{e: e, marca: canvas.NewRectangle(color.NRGBA{})}
	p.nota = ui.NuevoParrafo("", tema.Texto2XS, ui.Normal, "text-muted", e.variante())
	p.caja = container.New(p)
	return p
}

// rehacer trae el esquema al día. Los campos que siguen se conservan, con su cursor.
func (p *panelEsquema) rehacer() {
	e, v := p.e, p.e.variante()
	antes := p.campos
	p.campos = map[string]*campoEsquema{}
	p.filas = p.filas[:0]
	p.conNota = !e.ctx.SoloLectura && !e.enTira()
	p.nota = ui.NuevoParrafo(e.t("slides.outline.hint"), tema.Texto2XS, ui.Normal, "text-muted", v)
	p.marca.FillColor = tema.Color("accent", v)
	objs := []fyne.CanvasObject{p.marca}
	if p.conNota {
		objs = append(objs, p.nota)
	}
	for i := range e.m.Diapos {
		d := &e.m.Diapos[i]
		f := filaEsquema{numero: nuevoNumeroEsquema(e, i)}
		titulo, resto := d.cajasDeEsquema()
		if titulo >= 0 {
			resto = append([]int{titulo}, resto...)
		}
		for _, k := range resto {
			rs, ok := renglonesDe(d.Cajas[k].HTML)
			if !ok {
				// Una caja con una tabla o una cita se lee aquí y se escribe en la diapositiva.
				f.textos = append(f.textos, ui.NuevoParrafo(textoPlano(d.Cajas[k].HTML), tema.TextoXS, ui.Normal, "text-muted", v))
				continue
			}
			clave := d.ID + ":" + d.Cajas[k].ID
			c := antes[clave]
			if c == nil || c.titulo != (k == titulo) {
				c = nuevoCampoEsquema(p, k == titulo)
			}
			c.diapo, c.caja, c.i, c.k = d.ID, d.Cajas[k].ID, i, k
			c.sincronizar(valorDe(rs))
			p.campos[clave] = c
			f.textos = append(f.textos, c)
		}
		p.filas = append(p.filas, f)
		objs = append(append(objs, f.numero), f.textos...)
	}
	p.caja.Objects = objs
	p.medir(p.ancho)
}

// medir reparte el ancho y deja apuntado el alto que hace falta.
func (p *panelEsquema) medir(ancho float32) {
	p.ancho = ancho
	if ancho <= 0 {
		return
	}
	p2, p1 := tema.Espacio(2), tema.Espacio(1)
	y := p2
	if p.conNota {
		x := p2 + tema.Espacio(1.5)
		alto := ui.AltoParrafo(p.nota, ancho-2*x)
		p.nota.Move(fyne.NewPos(x, y))
		p.nota.Resize(fyne.NewSize(ancho-2*x, alto))
		y += alto + p2
	}
	p.marca.Hide()
	ladoNumero := ui.SueloTactil(tema.Espacio(7))
	xTexto := p2 + 2 + p1 + ladoNumero + p1
	anchoTexto := max(ancho-p2-xTexto, tema.Espacio(10))
	for i, f := range p.filas {
		f.numero.Move(fyne.NewPos(p2+2+p1, y))
		f.numero.Resize(fyne.NewSize(ladoNumero, ladoNumero))
		alto := float32(0)
		for _, o := range f.textos {
			h := p.colocarTexto(o, fyne.NewPos(xTexto, y+alto), anchoTexto)
			alto += h
		}
		alto = max(alto, ladoNumero)
		if i == p.e.activa {
			p.marca.Move(fyne.NewPos(p2, y))
			p.marca.Resize(fyne.NewSize(2, alto))
			p.marca.Show()
		}
		y += alto + p1
	}
	p.alto = y + p2 - p1
}

func (p *panelEsquema) colocarTexto(o fyne.CanvasObject, pos fyne.Position, ancho float32) float32 {
	if t, ok := o.(*ui.Parrafo); ok {
		x, y := tema.Espacio(1.5), tema.Espacio(1)
		alto := ui.AltoParrafo(t, ancho-2*x)
		t.Move(pos.AddXY(x, y))
		t.Resize(fyne.NewSize(ancho-2*x, alto))
		return alto + 2*y
	}
	alto := float32(0)
	if c, ok := o.(*campoEsquema); ok {
		alto = c.altoPara(ancho)
	}
	o.Move(pos)
	o.Resize(fyne.NewSize(ancho, alto))
	return alto
}

// MinSize y Layout son los del contenedor que va dentro del desplazador del carril.
func (p *panelEsquema) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, p.alto) }

func (p *panelEsquema) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	if t.Width != p.ancho {
		p.medir(t.Width)
	}
}

// campoDe es el de esa caja; sin ella, el primero de la diapositiva.
func (p *panelEsquema) campoDe(diapo, caja string) *campoEsquema {
	if c := p.campos[diapo+":"+caja]; c != nil {
		return c
	}
	for _, c := range p.enOrden() {
		if c.diapo == diapo {
			return c
		}
	}
	return nil
}

func (p *panelEsquema) enOrden() []*campoEsquema {
	var out []*campoEsquema
	for _, f := range p.filas {
		for _, o := range f.textos {
			if c, ok := o.(*campoEsquema); ok {
				out = append(out, c)
			}
		}
	}
	return out
}

// enfocar lleva el cursor a un campo: al principio, o al final con `alFinal`.
func (p *panelEsquema) enfocar(diapo, caja string, alFinal bool) {
	c := p.campoDe(diapo, caja)
	if c == nil {
		return
	}
	if l := fyne.CurrentApp().Driver().CanvasForObject(p.e.raiz); l != nil {
		l.Focus(c.area)
	}
	pos := 0
	if alFinal {
		pos = len([]rune(c.area.Texto()))
	}
	c.area.PonerCursor(pos)
	c.area.Refresh()
	p.alaVista(c)
}

// alaVista corre el carril lo justo para que se vea el renglón en el que está el cursor.
func (p *panelEsquema) alaVista(c *campoEsquema) {
	d := p.e.carril.desliz
	arriba := c.Position().Y + float32(c.area.CursorRow)*c.escalon().Linea
	abajo := arriba + c.escalon().Linea + 2*tema.Espacio(1)
	y := min(max(d.Offset.Y, abajo-d.Size().Height), arriba)
	if y != d.Offset.Y {
		d.ScrollToOffset(fyne.NewPos(0, max(y, 0)))
	}
}

// cambiar hace lo que quita o añade diapositivas, si se puede, y lleva el cursor donde toque.
// `f` dice qué diapositiva queda activa; -1 = no se puede, y no se toca nada.
func (p *panelEsquema) cambiar(f func(m *Modelo) int, foco func() (diapo, caja string, alFinal bool)) {
	if f(p.e.m.copiar()) < 0 {
		return
	}
	p.e.cambiar(func() { p.e.activa = f(p.e.m) }, true)
	p.enfocar(foco())
}

// ---- el número ----

// numeroEsquema es el botón con el número de la diapositiva: la elige, y con Ctrl/⌘+Mayús+↑/↓
// la cambia de sitio, como su miniatura.
type numeroEsquema struct {
	ui.Pulsable

	e *Editor
	i int
}

func nuevoNumeroEsquema(e *Editor, i int) *numeroEsquema {
	n := &numeroEsquema{e: e, i: i}
	clave := "slides.aria.slideOf"
	if e.m.Diapos[i].EstaOculta() {
		clave = "slides.aria.slideOfHidden"
	}
	n.Nombre = e.ctx.Traducir(clave, i18n.Vars{"n": i + 1, "total": len(e.m.Diapos)})
	if t := TituloCast(e.m.Diapos[i]); t != "" {
		n.Nombre += ". " + t
	}
	n.AlPulsar = func() { e.Elegir(i) }
	n.ExtendBaseWidget(n)
	return n
}

// TypedShortcut atiende lo del marco y el cambio de sitio.
func (n *numeroEsquema) TypedShortcut(s fyne.Shortcut) {
	if c, ok := s.(*desktop.CustomShortcut); ok && n.e.ctx.AtajoDelEditor(c) {
		return
	}
	a := n.i + pasoDeDiapo(s)
	if a == n.i || a < 0 || a >= len(n.e.m.Diapos) || n.e.ctx.SoloLectura {
		return
	}
	n.e.Mover(n.i, a)
	if l := fyne.CurrentApp().Driver().CanvasForObject(n.e.raiz); l != nil {
		l.Focus(n.e.carril.esquema.filas[a].numero)
	}
}

func (n *numeroEsquema) CreateRenderer() fyne.WidgetRenderer {
	v := n.e.variante()
	r := &numeroEsquemaRenderer{
		n: n, aro: ui.NuevoAro(tema.RadioSM, ui.SinHueco, v).Abierto(),
		texto: ui.Texto(strconv.Itoa(n.i+1), tema.TextoXS, ui.Normal, tema.Color("text-muted", v)),
		tacha: canvas.NewRectangle(color.NRGBA{}),
	}
	r.objetos = append(r.aro.Objetos(), r.texto, r.tacha)
	r.Refresh()
	return r
}

type numeroEsquemaRenderer struct {
	n       *numeroEsquema
	aro     *ui.Aro
	texto   *canvas.Text
	tacha   *canvas.Rectangle
	objetos []fyne.CanvasObject
}

func (r *numeroEsquemaRenderer) MinSize() fyne.Size {
	lado := ui.SueloTactil(tema.Espacio(7))
	return fyne.NewSize(lado, lado)
}
func (r *numeroEsquemaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *numeroEsquemaRenderer) Destroy()                     {}

func (r *numeroEsquemaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	ancho := ui.Medir(r.texto.Text, tema.TextoXS, ui.Normal).Width
	x := (t.Width - ancho) / 2
	ui.ColocarTexto(r.texto, tema.TextoXS, x, (t.Height-tema.TextoXS.Linea)/2)
	r.tacha.Move(fyne.NewPos(x, t.Height/2))
	r.tacha.Resize(fyne.NewSize(ancho, tema.Borde))
}

func (r *numeroEsquemaRenderer) Refresh() {
	v := r.n.e.variante()
	tinta := tema.Color("text-muted", v)
	if r.n.Encima() {
		tinta = tema.Color("text", v)
	}
	r.texto.Color, r.tacha.FillColor = tinta, tinta
	r.tacha.Hidden = r.n.i >= len(r.n.e.m.Diapos) || !r.n.e.m.Diapos[r.n.i].EstaOculta()
	r.aro.Pintar(v)
	r.aro.Ver(r.n.Enfocado())
	r.Layout(r.n.Size())
	r.texto.Refresh()
	r.tacha.Refresh()
}

// ---- el campo ----

// campoEsquema es el `<textarea>` de una caja: un renglón por párrafo, y un tabulador delante
// por cada nivel.
type campoEsquema struct {
	widget.BaseWidget

	p           *panelEsquema
	diapo, caja string // sus identificadores; i y k, sus puestos
	i, k        int
	titulo      bool
	area        *ui.EditorPlano
	enfoca      bool
	// suelto es Esc: el siguiente tabulador sale del campo.
	suelto bool
}

func nuevoCampoEsquema(p *panelEsquema, titulo bool) *campoEsquema {
	c := &campoEsquema{p: p, titulo: titulo}
	c.area = ui.NuevoEditorPlanoMultilinea(c.escalon(), c.alEnfocar)
	marca := "slides.placeholder.body"
	if titulo {
		marca = "slides.placeholder.title"
		c.area.Cara(ui.SemiNegrita.Cara(), fyne.TextStyle{})
	} else {
		c.area.Cara(nil, fyne.TextStyle{TabWidth: sangriaEsquema})
	}
	c.area.PlaceHolder = p.e.t(marca)
	c.area.Tecla, c.area.Atajo = c.tecla, c.atajo
	c.area.AlCambiar(c.alCambiar)
	c.ExtendBaseWidget(c)
	return c
}

func (c *campoEsquema) escalon() tema.Escalon {
	if c.titulo {
		return tema.TextoSM
	}
	return tema.TextoXS
}

// AccessibilityLabel es «Diapositiva n: Título», o «… Caja de texto».
func (c *campoEsquema) AccessibilityLabel() string {
	que := "slides.textBox"
	if c.titulo {
		que = "slides.layout.title"
	}
	return c.p.e.ctx.Traducir("slides.number", i18n.Vars{"n": c.i + 1}) + ": " + c.p.e.t(que)
}

// AccessibilityRole es contenedor: dentro está el área de texto, que se anuncia sola.
func (c *campoEsquema) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// sincronizar trae el texto de la caja sin pisar lo que se está tecleando.
func (c *campoEsquema) sincronizar(valor string) {
	if c.area.Texto() != valor {
		c.area.AlCambiar(nil)
		c.area.SetText(valor)
		c.area.AlCambiar(c.alCambiar)
	}
	c.area.SoloLectura(c.p.e.ctx.SoloLectura || (!c.p.e.autorizado() && c.p.e.m.DiapoBloqueada(c.diapo)))
}

func (c *campoEsquema) alEnfocar(si bool) {
	c.enfoca, c.suelto = si, false
	if si {
		c.p.e.TerminarEscritura()
		c.p.e.Elegir(c.i)
	}
	c.Refresh()
}

func (c *campoEsquema) alCambiar(s string) {
	c.p.e.cambiarLigero("esquema:"+c.diapo+":"+c.caja, func() { c.p.e.m.EscribirEnEsquema(c.i, c.k, s) })
	c.p.alaVista(c)
}

// poner escribe `por` en lugar de esas runas y deja elegido lo que se diga.
func (c *campoEsquema) poner(desde, hasta int, por string, a, b int) {
	r := []rune(c.area.Texto())
	c.area.SetText(string(r[:desde]) + por + string(r[hasta:]))
	c.area.Seleccionar(a, b)
	c.p.alaVista(c)
}

func (c *campoEsquema) teclear(por string) {
	a, b := c.area.Seleccion()
	fin := a + len([]rune(por))
	c.poner(a, b, por, fin, fin)
}

// renglon es en cuál está esa runa.
func (c *campoEsquema) renglon(runa int) int {
	return strings.Count(string([]rune(c.area.Texto())[:runa]), "\n")
}

func (c *campoEsquema) nivel(renglon int) int { return leerValor(c.area.Texto())[renglon].Nivel }

func (c *campoEsquema) nueva() Diapo {
	e := c.p.e
	return e.m.NuevaDiapoCon(e.m.disenoPorDefecto(c.i, e.t), e.t)
}

func (c *campoEsquema) tecla(k *fyne.KeyEvent) bool {
	libre, mayus := c.suelto, ui.Mayus() || c.area.Mayus()
	c.suelto = k.Name == fyne.KeyEscape || (libre && (k.Name == desktop.KeyShiftLeft || k.Name == desktop.KeyShiftRight))
	if c.area.Disabled() {
		return false
	}
	switch k.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		c.intro(mayus)
		return true
	case fyne.KeyTab:
		if libre || (c.titulo && mayus) {
			c.salir(mayus)
		} else {
			c.tabulador(mayus)
		}
		return true
	case fyne.KeyBackspace:
		return c.titulo && c.area.Texto() == "" && c.retroceso()
	case fyne.KeyUp, fyne.KeyDown:
		return !mayus && c.flecha(k.Name == fyne.KeyDown)
	default:
		return false
	}
}

func (c *campoEsquema) salir(atras bool) {
	l := fyne.CurrentApp().Driver().CanvasForObject(c)
	switch {
	case l == nil:
	case atras:
		l.FocusPrevious()
	default:
		l.FocusNext()
	}
}

// intro parte: el título, en dos diapositivas; el texto, en dos renglones del mismo nivel. Con
// Mayús es un salto dentro del renglón.
func (c *campoEsquema) intro(mayus bool) {
	a, b := c.area.Seleccion()
	switch {
	case mayus:
		c.teclear(string(saltoDeLinea))
	case c.titulo:
		r := []rune(c.area.Texto())
		c.partir(string(r[:a]), string(r[b:]))
	default:
		c.teclear("\n" + strings.Repeat("\t", c.nivel(c.renglon(a))))
	}
}

// partir hace la diapositiva nueva. El cursor va a ella, salvo que la nueva sea la de delante.
func (c *campoEsquema) partir(antes, despues string) {
	nueva, diapo := c.nueva(), c.diapo
	if antes != "" || despues == "" {
		diapo = nueva.ID
	}
	c.p.cambiar(func(m *Modelo) int {
		if pos := m.PartirDiapo(c.i, c.k, antes, despues, nueva); diapo == nueva.ID {
			return pos
		}
		return c.i + 1
	}, func() (string, string, bool) { return diapo, "", false })
}

// tabulador cambia de nivel los renglones elegidos; en el primer nivel, Mayús+Tabulador hace del
// renglón el título de una diapositiva nueva, y Tabulador en un título junta la diapositiva con
// la de delante.
func (c *campoEsquema) tabulador(mayus bool) {
	a, _ := c.area.Seleccion()
	linea := c.renglon(a)
	switch {
	case !c.titulo && !mayus:
		c.cambiarNivel(1)
	case !c.titulo && c.nivel(linea) > 0:
		c.cambiarNivel(-1)
	case !c.titulo:
		nueva := c.nueva()
		c.p.cambiar(func(m *Modelo) int {
			if !m.Ascender(c.i, c.k, linea, nueva) {
				return -1
			}
			return c.i + 1
		}, func() (string, string, bool) { return nueva.ID, "", false })
	case c.i > 0:
		diapo, caja := c.p.ultimaCaja(c.i - 1)
		c.p.cambiar(func(m *Modelo) int {
			if !m.Degradar(c.i) {
				return -1
			}
			return c.i - 1
		}, func() (string, string, bool) { return diapo, caja, true })
	}
}

// ultimaCaja es la diapositiva `i` y la última de sus cajas de texto.
func (p *panelEsquema) ultimaCaja(i int) (diapo, caja string) {
	d := &p.e.m.Diapos[i]
	titulo, resto := d.cajasDeEsquema()
	if len(resto) > 0 {
		return d.ID, d.Cajas[resto[len(resto)-1]].ID
	}
	if titulo >= 0 {
		return d.ID, d.Cajas[titulo].ID
	}
	return d.ID, ""
}

// retroceso en un título vacío quita la diapositiva si no tiene nada más.
func (c *campoEsquema) retroceso() bool {
	if !c.p.e.m.copiar().BorrarSiVacia(c.i) {
		return false
	}
	otra := max(c.i-1, 0)
	diapo, caja := c.p.ultimaCaja(otra)
	if c.i == 0 {
		diapo, caja = c.p.e.m.Diapos[1].ID, ""
	}
	alFinal := c.i > 0
	c.p.cambiar(func(m *Modelo) int {
		m.BorrarSiVacia(c.i)
		return otra
	}, func() (string, string, bool) { return diapo, caja, alFinal })
	return true
}

// flecha pasa al campo de al lado cuando este se acaba.
func (c *campoEsquema) flecha(abajo bool) bool {
	a, b := c.area.Seleccion()
	paso := 0
	if abajo && a == len([]rune(c.area.Texto())) {
		paso = 1
	} else if !abajo && b == 0 {
		paso = -1
	}
	campos := c.p.enOrden()
	for i, x := range campos {
		if x == c && paso != 0 && i+paso >= 0 && i+paso < len(campos) {
			otro := campos[i+paso]
			c.p.enfocar(otro.diapo, otro.caja, !abajo)
			return true
		}
	}
	return false
}

// atajo atiende las combinaciones: deshacer es de la presentación entera —una diapositiva
// partida también se deshace—, y Ctrl/⌘+Intro va del título al texto, y del texto a una
// diapositiva nueva.
func (c *campoEsquema) atajo(s fyne.Shortcut) bool {
	switch x := s.(type) {
	case *fyne.ShortcutUndo:
		c.deshacer(false)
		return true
	case *fyne.ShortcutRedo:
		c.deshacer(true)
		return true
	case *desktop.CustomShortcut:
		if c.p.e.ctx.AtajoDelEditor(x) {
			return true
		}
		if (x.KeyName != fyne.KeyReturn && x.KeyName != fyne.KeyEnter) || c.area.Disabled() ||
			x.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) == 0 {
			return false
		}
		if _, resto := c.p.e.m.Diapos[c.i].cajasDeEsquema(); c.titulo && len(resto) > 0 {
			c.p.enfocar(c.diapo, c.p.e.m.Diapos[c.i].Cajas[resto[0]].ID, true)
		} else {
			c.partir(c.area.Texto(), "")
		}
		return true
	}
	return false
}

func (c *campoEsquema) deshacer(rehacer bool) {
	e := c.p.e
	e.Deshacer(rehacer)
	if d := e.m.Diapos[e.activa].ID; d != c.diapo || c.p.campos[c.diapo+":"+c.caja] != c {
		c.p.enfocar(d, "", true)
	}
}

// cambiarNivel baja (+1) o sube (-1) de nivel los renglones elegidos.
func (c *campoEsquema) cambiarNivel(paso int) {
	valor := []rune(c.area.Texto())
	rs := leerValor(string(valor))
	a, b := c.area.Seleccion()
	desde, hasta := c.renglon(a), c.renglon(b)
	antes := rs[:desde]
	inicio := 0
	if desde > 0 {
		inicio = len([]rune(valorDe(antes))) + 1
	}
	viejos := []rune(valorDe(rs[desde : hasta+1]))
	primero, total := 0, 0
	for i := desde; i <= hasta; i++ {
		// Nadie baja más de un nivel por debajo del de arriba.
		tope := 1
		if i > 0 {
			tope = min(maxNivel, rs[i-1].Nivel+1)
		}
		nivel := max(0, rs[i].Nivel-1)
		if paso > 0 {
			nivel = max(rs[i].Nivel, min(tope, rs[i].Nivel+1))
		}
		d := nivel - rs[i].Nivel
		rs[i].Nivel = nivel
		if i == desde {
			primero = d
		}
		total += d
	}
	if total == 0 {
		return
	}
	nuevoA := max(inicio, a+primero)
	nuevoB := b + total
	if desde == hasta {
		nuevoB = max(nuevoA, b+primero)
	}
	c.poner(inicio, inicio+len(viejos), valorDe(rs[desde:hasta+1]), nuevoA, nuevoB)
}

// rellenoCampoEsquema es el `px-1.5 py-1` del `<textarea>`.
func rellenoCampoEsquema() (x, y float32) { return tema.Espacio(1.5), tema.Espacio(1) }

// altoPara es el que le hace falta con ese ancho (`field-sizing-content`).
func (c *campoEsquema) altoPara(ancho float32) float32 {
	x, y := rellenoCampoEsquema()
	c.area.Colocar(fyne.NewPos(x, y), fyne.NewSize(ancho-2*x, max(c.Size().Height-2*y, c.escalon().Linea)))
	return max(ui.SueloTactil(0), c.area.AltoTexto()+2*y)
}

func (c *campoEsquema) MinSize() fyne.Size {
	c.ExtendBaseWidget(c)
	return fyne.NewSize(0, c.escalon().Linea)
}

func (c *campoEsquema) CreateRenderer() fyne.WidgetRenderer {
	r := &campoEsquemaRenderer{c: c, aro: ui.NuevoAro(tema.RadioSM, ui.SinHueco, c.p.e.variante()).Abierto()}
	r.objetos = append(r.aro.Objetos(), c.area.Objeto())
	r.Refresh()
	return r
}

type campoEsquemaRenderer struct {
	c       *campoEsquema
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *campoEsquemaRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *campoEsquemaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *campoEsquemaRenderer) Destroy()                     {}

func (r *campoEsquemaRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	x, y := rellenoCampoEsquema()
	r.c.area.Colocar(fyne.NewPos(x, y), fyne.NewSize(max(t.Width-2*x, 0), max(t.Height-2*y, 0)))
}

func (r *campoEsquemaRenderer) Refresh() {
	r.aro.Pintar(r.c.p.e.variante())
	r.aro.Ver(r.c.enfoca)
	r.Layout(r.c.Size())
}
