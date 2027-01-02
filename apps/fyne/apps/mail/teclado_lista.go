// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// El teclado de la lista: el `tabindex` itinerante de `List.tsx`, como en Contactos.
//
// La lista es UNA parada del tabulador —la fila del cursor—, ↑ ↓ Inicio Fin la recorren,
// Intro y Espacio abren y cualquier otra letra SUBE a la ventana, donde están los atajos
// de la app. `widget.List` recicla las filas al desplazar, así que la fila no sabe quién
// es: `Bandeja.filas` lleva qué conversación enseña cada una.

var (
	_ fyne.Focusable   = (*FilaConversacion)(nil)
	_ fyne.Disableable = (*FilaConversacion)(nil)
	_ fyne.Disableable = (*listaBandeja)(nil)
)

// Disabled saca del tabulador a las filas que no son la del cursor. Se siguen pulsando.
func (f *FilaConversacion) Disabled() bool { return !f.EsCursor }

// Enable y Disable completan `fyne.Disableable`: el recorrido lo decide el cursor.
func (f *FilaConversacion) Enable()  {}
func (f *FilaConversacion) Disable() {}

// FocusGained y FocusLost encienden el aro y el triaje (`group-focus-within`).
func (f *FilaConversacion) FocusGained() { f.enfocada = true; f.Refresh() }
func (f *FilaConversacion) FocusLost()   { f.enfocada, f.sinAro = false, false; f.Refresh() }

// TypedRune abre con Espacio y deja subir las demás letras.
func (f *FilaConversacion) TypedRune(r rune) {
	f.teclear()
	if r == ' ' {
		f.abrirConTecla()
		return
	}
	ui.SubirRuna(lienzoDe(f), r)
}

// TypedKey abre con Intro y le pasa ↑ ↓ Inicio Fin a la lista. Lo demás sube: Escape
// cierra la capa de encima o, sin ella, vacía la selección.
func (f *FilaConversacion) TypedKey(k *fyne.KeyEvent) {
	f.teclear()
	switch k.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		f.abrirConTecla()
	case fyne.KeyUp, fyne.KeyDown, fyne.KeyHome, fyne.KeyEnd:
		if f.AlMover != nil {
			f.AlMover(k.Name)
		}
	default:
		subirTecla(f, k)
	}
}

// abrirConTecla no hace nada en una celda que la rueda convirtió en rótulo o en el pie
// con el foco puesto: ahí la fila guarda una conversación que ya no se ve.
func (f *FilaConversacion) abrirConTecla() {
	if f.EsCursor && f.AlAbrir != nil {
		f.AlAbrir()
	}
}

// teclear enciende el aro de una fila que cogió el foco con el ratón (`:focus-visible`).
func (f *FilaConversacion) teclear() {
	if f.sinAro {
		f.sinAro = false
		f.Refresh()
	}
}

// aroVisible es `:focus-visible`.
func (f *FilaConversacion) aroVisible() bool { return f.enfocada && !f.sinAro }

// enfocarConClic le da el foco sin aro, como el navegador con un clic: después, las
// flechas siguen desde ella. En el teléfono, nada (`ui.Enfocar`).
func (f *FilaConversacion) enfocarConClic() {
	if f.alTocar == nil || f.enfocada {
		return
	}
	f.alTocar()
	f.sinAro = true
	if c := lienzoDe(f); c != nil {
		ui.Enfocar(c, f)
	}
	f.sinAro = f.enfocada
}

// conFoco es `:focus-within`: la fila, su casilla o un botón de su triaje.
func (f *FilaConversacion) conFoco() bool { return f.enfocada || f.focoDentro > 0 }

// pasarFoco lleva la cuenta del foco de lo que va dentro, como `pasar` la del puntero.
func (f *FilaConversacion) pasarFoco(d int) {
	f.focoDentro = max(f.focoDentro+d, 0)
	f.Refresh()
}

func (c *casillaFila) FocusGained() {
	c.Eleccion.FocusGained()
	c.enfocada = true
	c.fila.pasarFoco(1)
}

func (c *casillaFila) FocusLost() {
	c.Eleccion.FocusLost()
	if c.enfocada {
		c.enfocada = false
		c.fila.pasarFoco(-1)
	}
}

// TypedRune marca con Espacio; las demás letras suben.
func (c *casillaFila) TypedRune(r rune) {
	if r == ' ' {
		c.Eleccion.TypedRune(r)
		return
	}
	ui.SubirRuna(lienzoDe(c), r)
}

// TypedKey: ↑ ↓ también mueven desde la casilla, como el `keydown` que sube a la lista.
func (c *casillaFila) TypedKey(k *fyne.KeyEvent) { teclaDentro(c.fila, c, k) }

func (b *botonTriaje) FocusGained() {
	b.Boton.FocusGained()
	b.conFoco = true
	b.fila.pasarFoco(1)
}

func (b *botonTriaje) FocusLost() {
	b.Boton.FocusLost()
	if b.conFoco {
		b.conFoco = false
		b.fila.pasarFoco(-1)
	}
}

// TypedRune pulsa con Espacio; las demás letras suben.
func (b *botonTriaje) TypedRune(r rune) {
	if r == ' ' {
		b.Boton.TypedRune(r)
		return
	}
	ui.SubirRuna(lienzoDe(b), r)
}

// TypedKey pulsa con Intro.
func (b *botonTriaje) TypedKey(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
		b.Boton.TypedKey(k)
		return
	}
	teclaDentro(b.fila, b, k)
}

// teclaDentro es la tecla de lo que va dentro de la fila: las de la lista la mueven y lo
// demás, Escape incluido, sube.
func teclaDentro(f *FilaConversacion, o fyne.CanvasObject, k *fyne.KeyEvent) {
	if ui.EsCierre(k) || f.AlMover == nil || ui.VecinoEnLista(1, 3, k.Name) < 0 {
		subirTecla(o, k)
		return
	}
	f.AlMover(k.Name)
}

func lienzoDe(o fyne.CanvasObject) fyne.Canvas {
	return fyne.CurrentApp().Driver().CanvasForObject(o)
}

func subirTecla(o fyne.CanvasObject, k *fyne.KeyEvent) {
	if !ui.SubirEscape(o, k) {
		ui.SubirTecla(lienzoDe(o), k)
	}
}

// La lista de Fyne se enfoca y mueve con las flechas su propio resaltado, que aquí no se
// pinta: fuera del recorrido, porque la parada es la fila.

// Disabled la deja siempre fuera.
func (l *listaBandeja) Disabled() bool { return true }

// Enable y Disable completan `fyne.Disableable`.
func (l *listaBandeja) Enable()  {}
func (l *listaBandeja) Disable() {}

// CursorFila es la fila del cursor del teclado; -1 sin filas.
func (b *Bandeja) CursorFila() int {
	return min(max(b.cursor, 0), len(b.Conversaciones)-1)
}

// seguirAbierta lleva el cursor a la conversación que se acaba de abrir (el efecto de
// `selected` en `ListItem`), una vez: después las flechas se lo pueden llevar.
func (b *Bandeja) seguirAbierta() {
	if b.AbiertaID == b.cursorDe {
		return
	}
	i := slices.IndexFunc(b.Conversaciones, func(c Conversacion) bool { return c.HiloID == b.AbiertaID })
	if i >= 0 || b.AbiertaID == "" {
		b.cursorDe = b.AbiertaID
	}
	if i >= 0 {
		b.cursor = i
	}
}

// tecladoDeFila le dice a una fila reciclada qué índice enseña y si es la del cursor.
func (b *Bandeja) tecladoDeFila(f *FilaConversacion, i int) {
	if b.filas == nil {
		b.filas = map[*FilaConversacion]int{}
	}
	antes, estaba := b.filas[f]
	b.filas[f] = i
	// La rueda puede reciclar la fila ENFOCADA para otra conversación: el foco se queda en
	// el widget y el cursor se va con él, o Intro abriría una y el aro estaría en otra.
	if f.enfocada && estaba && antes != i {
		b.cursor = i
	}
	f.EsCursor = i == b.CursorFila()
	f.alTocar = func() {
		b.cursor = b.filas[f]
		for otra, j := range b.filas {
			otra.EsCursor = j == b.cursor
		}
	}
	f.AlMover = func(k fyne.KeyName) { b.moverFoco(b.filas[f], k) }
}

// sinFila quita del teclado una fila cuya celda enseña ahora un rótulo o el pie. Si tenía
// el foco, las flechas siguen valiendo desde el cursor.
func (b *Bandeja) sinFila(f *FilaConversacion) {
	delete(b.filas, f)
	f.EsCursor = false
	f.alTocar = nil
	f.AlMover = func(k fyne.KeyName) { b.moverFoco(b.CursorFila(), k) }
}

func (b *Bandeja) moverFoco(desde int, k fyne.KeyName) {
	if d := ui.VecinoEnLista(desde, len(b.Conversaciones), k); d >= 0 {
		b.EnfocarFila(d)
	}
}

// EnfocarFila lleva el cursor a la fila `i`, la trae a la vista y le da el foco. En ese
// orden: Fyne se niega a enfocar lo que está fuera del recorrido. En el teléfono solo la
// trae a la vista (`ui.Enfocar`).
func (b *Bandeja) EnfocarFila(i int) {
	if i < 0 || i >= len(b.Conversaciones) {
		return
	}
	b.cursor = i
	b.VerFila(i)
	if b.r == nil || !b.r.cuerpo.Visible() {
		return
	}
	b.r.lista.Refresh()
	c := lienzoDe(b)
	if c == nil {
		return
	}
	// La lista guarda en reserva filas que ya no pinta y que dijeron enseñar la misma: el
	// gestor de foco no enfoca lo que no está en el árbol, así que vale la que se lo queda.
	for f, j := range b.filas {
		if j != i || !f.Visible() {
			continue
		}
		ui.Enfocar(c, f)
		if c.Focused() == fyne.Focusable(f) {
			return
		}
	}
}

// soltarFoco suelta la fila enfocada cuando la lista deja de verse (esqueleto, vacío):
// Fyne deja el foco en lo escondido.
func (b *Bandeja) soltarFoco() {
	for f := range b.filas {
		if !f.conFoco() {
			continue
		}
		if c := lienzoDe(b); c != nil {
			c.Unfocus()
		}
		return
	}
}

// esquinaFila es la del aro de una fila: 4, el del `outline` de la hoja.
var esquinaFila = max(tema.RadioMD-tema.AnilloFoco, 0)

// colocarAro pone el aro POR DENTRO de la fila: la lista recorta lo que sobresale.
func (r *filaRenderer) colocarAro(pos fyne.Position, tam fyne.Size) {
	ma := r.aro.Margen()
	r.aro.ColocarEn(pos.AddXY(ma, ma), tam.SubtractWidthHeight(2*ma, 2*ma))
}
