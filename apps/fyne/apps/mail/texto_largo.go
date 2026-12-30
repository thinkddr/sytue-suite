// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Texto tal cual
//
// Es el `<pre tabIndex={0}>` de la web, el del original y el de un adjunto de texto: letra de
// ancho fijo, las líneas largas partidas, su propio desplazamiento, y se elige y se copia.
//
// Un original de 200 000 caracteres son miles de líneas: en pantalla solo hay las que se ven, y
// de lo elegido, las franjas de esas.

const (
	rellenoEscrito float32 = 3 * 0.25 * tema.Rem
	// altoLineaTexto es `text-xs leading-relaxed`.
	altoLineaTexto float32 = 1.625 * 0.75 * tema.Rem
	// tabulador es el `tab-size` de la hoja de estilos.
	tabulador = 4
)

var letraEscrito = fyne.TextStyle{Monospace: true}

// textoLargo es la caja con el texto.
type textoLargo struct {
	ui.Pulsable
	hoja     *hojaEscrito
	elector  *ui.Elector
	desplaza *container.Scroll
	tope     float32
	// deRaton es que el foco se lo ha dado el ratón: no lleva anillo (`:focus-visible`).
	deRaton bool
	// cursor es la última letra pulsada: desde ella elige Mayús con las flechas. x es la
	// columna que se sigue al subir y bajar por líneas más cortas; -1, la del cursor.
	cursor    ui.Punto
	hayCursor bool
	x         float32
	// alPasar es lo que hacen las flechas de los lados: el adjunto anterior y el siguiente.
	alPasar func(paso int)
	alMenu  func() []fyne.CanvasObject
}

var (
	_ fyne.Focusable    = (*textoLargo)(nil)
	_ fyne.Shortcutable = (*textoLargo)(nil)
)

// nuevoTextoLargo crea la caja de un texto, que crece hasta `tope`.
func nuevoTextoLargo(texto, rotulo string, tope float32) *textoLargo {
	e := &textoLargo{tope: tope, x: -1, hoja: &hojaEscrito{}}
	e.Nombre = rotulo
	e.hoja.texto = []rune(texto)
	e.elector, e.hoja.capa = ui.NuevoElector(&e.hoja.textoEscrito, e)
	e.hoja.ExtendBaseWidget(e.hoja)
	e.desplaza = container.NewVScroll(e.hoja)
	e.desplaza.OnScrolled = func(fyne.Position) { e.ver() }
	e.elector.AlMover = e.asomar // al arrastrar fuera, el texto sigue al puntero
	e.elector.Menu = func(string) []fyne.CanvasObject {
		if e.alMenu == nil {
			return nil
		}
		return e.alMenu()
	}
	e.ExtendBaseWidget(e)
	return e
}

// AccessibilityRole es el de un texto con nombre (`role="region"` no existe en Fyne).
func (e *textoLargo) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// AltoPara es el alto a ese ancho, hasta su tope (`ui.AltoA`).
func (e *textoLargo) AltoPara(ancho float32) float32 {
	e.hoja.repartir(ancho - 2*tema.Borde)
	return min(e.tope, e.hoja.alto()+2*tema.Borde)
}

// ver pone en la hoja lo que se ve.
func (e *textoLargo) ver() { e.hoja.ver(e.desplaza.Offset.Y, e.desplaza.Size().Height) }

// tomarFoco es lo que hace el navegador al pulsar en él. Con el dedo no: no hay teclas que
// recibir.
func (e *textoLargo) tomarFoco() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(e); c != nil && !ui.EsTactil() && c.Focused() != fyne.Focusable(e) {
		e.deRaton = true
		c.Focus(e)
	}
}

// Tapped deja el cursor donde se pulsa.
func (e *textoLargo) Tapped(ev *fyne.PointEvent) {
	if ev != nil {
		e.cursor, e.hayCursor = e.hoja.PuntoEn(ev.Position)
		e.x = -1
	}
	e.tomarFoco()
}

// FocusLost olvida de quién era el foco.
func (e *textoLargo) FocusLost() {
	e.deRaton = false
	e.Pulsable.FocusLost()
}

// TypedRune baja una página con el espacio; las letras son de la app.
func (e *textoLargo) TypedRune(r rune) {
	if r == ' ' {
		e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyPageDown})
		return
	}
	ui.SubirRuna(e.Lienzo(), r)
}

// TypedShortcut atiende copiar y elegirlo todo.
func (e *textoLargo) TypedShortcut(s fyne.Shortcut) {
	switch s.(type) {
	case *fyne.ShortcutCopy:
		e.copiar()
	case *fyne.ShortcutSelectAll:
		e.elector.ElegirTodo()
	}
}

// copiar deja lo elegido en el portapapeles. Dice si había algo.
func (e *textoLargo) copiar() bool {
	texto, html := e.elector.Elegido()
	return texto != "" && copiarElegido(html, texto) == nil
}

// TypedKey desplaza con las flechas, y con Mayús elige.
func (e *textoLargo) TypedKey(k *fyne.KeyEvent) {
	pagina := max(e.desplaza.Size().Height-2*altoLineaTexto, altoLineaTexto)
	var x int
	var y float32
	switch k.Name {
	case fyne.KeyUp:
		y = -altoLineaTexto
	case fyne.KeyDown:
		y = altoLineaTexto
	case fyne.KeyPageUp:
		y = -pagina
	case fyne.KeyPageDown:
		y = pagina
	case fyne.KeyHome:
		y = -e.hoja.alto()
	case fyne.KeyEnd:
		y = e.hoja.alto()
	case fyne.KeyLeft:
		x = -1
	case fyne.KeyRight:
		x = 1
	case desktop.KeyMenu:
		e.elector.TappedSecondary(&fyne.PointEvent{Position: fyne.NewPos(rellenoEscrito, e.desplaza.Offset.Y+rellenoEscrito)})
		return
	default:
		e.Pulsable.TypedKey(k)
		return
	}
	switch {
	case ui.Mayus():
		e.extender(k.Name, x, y)
	case x != 0 && e.alPasar != nil:
		e.alPasar(x)
	case x != 0:
		ui.SubirTecla(e.Lienzo(), k)
	default:
		e.irA(e.desplaza.Offset.Y + y)
	}
}

func (e *textoLargo) irA(y float32) {
	tope := max(e.hoja.alto()-e.desplaza.Size().Height, 0)
	e.desplaza.ScrollToOffset(fyne.NewPos(0, min(max(y, 0), tope)))
}

// extender lleva lo elegido desde donde estaba, o desde el cursor, una letra, unas líneas o
// hasta el canto de la suya.
func (e *textoLargo) extender(tecla fyne.KeyName, x int, y float32) {
	h := e.hoja
	if len(h.lineas) == 0 {
		return
	}
	ancla, cur := e.elector.Puntos()
	if !e.elector.Hay() {
		if !e.hayCursor {
			e.cursor = ui.Punto{O: h.lineas[h.lineaA(e.desplaza.Offset.Y)].desde}
		}
		ancla, cur = e.cursor, e.cursor
	}
	i := h.lineaDe(cur.O)
	switch {
	case x != 0:
		cur.O = min(max(cur.O+x, 0), len(h.texto))
	case tecla == fyne.KeyHome:
		cur.O = h.lineas[i].desde
	case tecla == fyne.KeyEnd:
		cur.O = h.lineas[i].hasta
	default:
		if e.x < 0 {
			e.x = h.ancho(h.lineas[i], cur.O)
		}
		switch hasta := i + int(y/altoLineaTexto); {
		case hasta < 0:
			cur.O = 0
		case hasta >= len(h.lineas):
			cur.O = len(h.texto)
		default:
			cur.O = h.letraEn(h.lineas[hasta], e.x)
		}
	}
	if x != 0 || tecla == fyne.KeyHome || tecla == fyne.KeyEnd {
		e.x = -1
	}
	e.cursor, e.hayCursor = ancla, true // si lo elegido se queda en nada, se sigue desde aquí
	e.elector.Elegir(ancla, cur)
	e.asomar()
}

// asomar trae a la vista el final de lo elegido.
func (e *textoLargo) asomar() {
	_, cur := e.elector.Puntos()
	y := rellenoEscrito + float32(e.hoja.lineaDe(cur.O))*altoLineaTexto
	arriba, alto := e.desplaza.Offset.Y, e.desplaza.Size().Height
	switch {
	case y < arriba+rellenoEscrito:
		e.irA(y - rellenoEscrito)
	case y+altoLineaTexto > arriba+alto-rellenoEscrito:
		e.irA(y + altoLineaTexto + rellenoEscrito - alto)
	}
}

// CreateRenderer: la caja, el texto y el anillo.
func (e *textoLargo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &textoLargoRenderer{
		e: e, caja: ui.NuevaCaja(tema.Color("surface-sunken", v), tema.Color("border", v), tema.RadioMD),
		aro: ui.NuevoAro(tema.RadioMD, ui.SinHueco, v).Abierto(),
	}
	r.objetos = append(append(r.caja.Objetos(), e.desplaza), r.aro.Objetos()...)
	return r
}

type textoLargoRenderer struct {
	e       *textoLargo
	caja    *ui.Caja
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *textoLargoRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, min(r.e.tope, 2*rellenoEscrito+altoLineaTexto))
}

func (r *textoLargoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *textoLargoRenderer) Destroy()                     {}

func (r *textoLargoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.caja.Pintar(tema.Color("surface-sunken", v), tema.Color("border", v))
	r.aro.Pintar(v)
	r.aro.Ver(r.e.Enfocado() && !r.e.deRaton)
	r.e.ver()
	canvas.Refresh(r.e)
}

func (r *textoLargoRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	r.aro.Colocar(t)
	r.e.hoja.repartir(t.Width - 2*tema.Borde)
	r.e.desplaza.Move(fyne.NewPos(tema.Borde, tema.Borde))
	r.e.desplaza.Resize(fyne.NewSize(max(t.Width-2*tema.Borde, 0), max(t.Height-2*tema.Borde, 0)))
	r.e.desplaza.Refresh() // la hoja mide otra cosa
	r.e.ver()
}

// ---- El texto repartido ----

// lineaEscrita es una línea pintada: sus letras en el texto, sin el salto.
type lineaEscrita struct{ desde, hasta int }

// textoEscrito es el texto en letra de ancho fijo, para el Elector. Los puntos son letras del
// texto: lo que se copia es lo que decía, no cómo se ha partido.
type textoEscrito struct {
	textoPlano
	lineas []lineaEscrita
	// vista son las líneas que se ven, de la primera a la de detrás de la última.
	vista  [2]int
	avance float32
}

var _ ui.TextoElegible = (*textoEscrito)(nil)

// columnasDe es lo que ocupa una letra que va en esa columna. Lo que no es de esta letra lo pinta
// otra más ancha: con dos nunca se sale.
func columnasDe(r rune, columna int) int {
	switch {
	case r == '\t':
		return tabulador - columna%tabulador
	case r >= 0x1100:
		return 2
	}
	return 1
}

// partirEscrito reparte el texto en líneas de tantas columnas: por el último blanco, que se queda
// en la línea, o por donde caiga si no hay (`whitespace-pre-wrap [overflow-wrap:anywhere]`).
func partirEscrito(texto []rune, caben int) []lineaEscrita {
	caben = max(caben, tabulador)
	out := make([]lineaEscrita, 0, len(texto)/caben+1)
	desde, corte, columna := 0, 0, 0
	for i := 0; i < len(texto); i++ {
		r := texto[i]
		if r == '\n' {
			out = append(out, lineaEscrita{desde, i})
			desde, corte, columna = i+1, i+1, 0
			continue
		}
		n := columnasDe(r, columna)
		blanco := r == ' ' || r == '\t'
		if columna+n > caben && !blanco { // un blanco cuelga del final, no salta
			if corte == desde {
				corte = i
			}
			out = append(out, lineaEscrita{desde, corte})
			desde, columna, i = corte, 0, corte-1
			continue
		}
		columna += n
		if blanco {
			corte = i + 1
		}
	}
	return append(out, lineaEscrita{desde, len(texto)})
}

// lineaDe es la línea en la que está esa letra.
func (x *textoEscrito) lineaDe(o int) int {
	i, _ := slices.BinarySearchFunc(x.lineas, o+1, func(l lineaEscrita, o int) int { return l.desde - o })
	return max(i-1, 0)
}

// lineaA es la línea que hay a esa altura de la hoja.
func (x *textoEscrito) lineaA(y float32) int {
	return min(max(int((y-rellenoEscrito)/altoLineaTexto), 0), max(len(x.lineas)-1, 0))
}

// pintada es lo que se pinta de esas letras, con los tabuladores en blancos; propias dice que
// son todas de la letra de ancho fijo.
func (x *textoEscrito) pintada(desde, hasta int) (s string, propias bool) {
	var b strings.Builder
	columna, propias := 0, true
	for _, r := range x.texto[desde:hasta] {
		n := columnasDe(r, columna)
		if columna += n; r == '\t' {
			b.WriteString(strings.Repeat(" ", n))
			continue
		}
		propias = propias && r < 0x300
		b.WriteRune(r)
	}
	return b.String(), propias
}

// ancho es lo que hay de la línea hasta esa letra.
func (x *textoEscrito) ancho(l lineaEscrita, o int) float32 {
	s, propias := x.pintada(l.desde, min(max(o, l.desde), l.hasta))
	if propias {
		return float32(len([]rune(s))) * x.avance
	}
	return fyne.MeasureText(s, tema.TextoXS.Tam, letraEscrito).Width
}

// letraEn es la letra de la línea cuyo canto queda más cerca de esa distancia.
func (x *textoEscrito) letraEn(l lineaEscrita, d float32) int {
	lo, hi := l.desde, l.hasta
	for lo < hi {
		if m := (lo + hi) / 2; x.ancho(l, m+1) < d {
			lo = m + 1
		} else {
			hi = m
		}
	}
	if lo < l.hasta && d-x.ancho(l, lo) > x.ancho(l, lo+1)-d {
		lo++
	}
	return lo
}

// PuntoEn es la letra más cercana.
func (x *textoEscrito) PuntoEn(p fyne.Position) (ui.Punto, bool) {
	if len(x.lineas) == 0 {
		return ui.Punto{}, false
	}
	return ui.Punto{O: x.letraEn(x.lineas[x.lineaA(p.Y)], p.X-rellenoEscrito)}, true
}

// Franjas son las de las líneas que se ven; la que sigue en la siguiente, con el hueco del salto.
func (x *textoEscrito) Franjas(a, b ui.Punto) []ui.Franja {
	var out []ui.Franja
	for i := x.vista[0]; i < min(x.vista[1], len(x.lineas)); i++ {
		l := x.lineas[i]
		if l.hasta < a.O || l.desde >= b.O {
			continue
		}
		x0, x1 := x.ancho(l, a.O), x.ancho(l, b.O)
		if l.hasta < b.O {
			x1 += tema.TextoXS.Tam * 0.3
		}
		if x1 > x0 {
			out = append(out, ui.Franja{
				Pos: fyne.NewPos(rellenoEscrito+x0, rellenoEscrito+float32(i)*altoLineaTexto),
				Tam: fyne.NewSize(x1-x0, altoLineaTexto),
			})
		}
	}
	return out
}

// hojaEscrito es lo que se desplaza: mide lo que el texto entero y solo pinta lo que se ve.
type hojaEscrito struct {
	widget.BaseWidget
	textoEscrito
	capa    fyne.CanvasObject // el Elector, tal como se coloca
	mide    float32
	pintado []*canvas.Text
}

// repartir parte el texto para ese ancho.
func (h *hojaEscrito) repartir(ancho float32) {
	if ancho == h.mide {
		return
	}
	const muestra = 64
	h.avance = max(fyne.MeasureText(strings.Repeat("M", muestra), tema.TextoXS.Tam, letraEscrito).Width/muestra, 1)
	h.mide, h.vista = ancho, [2]int{}
	h.lineas = partirEscrito(h.texto, int((ancho-2*rellenoEscrito)/h.avance))
}

func (h *hojaEscrito) alto() float32 {
	return float32(len(h.lineas))*altoLineaTexto + 2*rellenoEscrito
}

// ver pinta las líneas que caen entre `arriba` y `alto` más abajo.
func (h *hojaEscrito) ver(arriba, alto float32) {
	if len(h.lineas) == 0 {
		return // aún no se sabe a qué ancho
	}
	vista := [2]int{h.lineaA(arriba), h.lineaA(arriba+alto) + 1}
	tinta := tema.Color("text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	if vista == h.vista && len(h.pintado) > 0 && h.pintado[0].Color == tinta {
		return
	}
	h.vista = vista
	for len(h.pintado) < vista[1]-vista[0] {
		l := canvas.NewText("", tinta)
		l.TextSize, l.TextStyle = tema.TextoXS.Tam, letraEscrito
		h.pintado = append(h.pintado, l)
	}
	h.pintado = h.pintado[:vista[1]-vista[0]]
	for i, l := range h.pintado {
		n := vista[0] + i
		l.Text, _ = h.pintada(h.lineas[n].desde, h.lineas[n].hasta)
		l.Color = tinta
		ui.ColocarTexto(l, tema.Escalon{Tam: tema.TextoXS.Tam, Linea: altoLineaTexto}, rellenoEscrito, rellenoEscrito+float32(n)*altoLineaTexto)
		l.Refresh()
	}
	h.capa.Refresh()
	canvas.Refresh(h)
}

// CreateRenderer: lo elegido va debajo de las letras.
func (h *hojaEscrito) CreateRenderer() fyne.WidgetRenderer { return &hojaRenderer{h} }

type hojaRenderer struct{ h *hojaEscrito }

func (r *hojaRenderer) MinSize() fyne.Size { return fyne.NewSize(0, r.h.alto()) }
func (r *hojaRenderer) Destroy()           {}
func (r *hojaRenderer) Refresh()           { canvas.Refresh(r.h) }

func (r *hojaRenderer) Layout(t fyne.Size) {
	r.h.capa.Move(fyne.Position{})
	r.h.capa.Resize(t)
}

func (r *hojaRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(r.h.pintado)+1)
	out = append(out, r.h.capa)
	for _, l := range r.h.pintado {
		out = append(out, l)
	}
	return out
}

// menuDeEscrito es el menú de ese texto: copiar lo elegido y elegirlo todo.
func (b *Buzon) menuDeEscrito(e *textoLargo) []fyne.CanvasObject {
	var els []fyne.CanvasObject
	if e.elector.Hay() {
		els = append(els, ui.NuevoElementoMenu(b.P.T.T("editor.copy", nil), iconos.Ninguno, func() { e.copiar() }))
	}
	return append(els, ui.NuevoElementoMenu(b.P.T.T("editor.selectAll", nil), iconos.Ninguno, e.elector.ElegirTodo))
}
