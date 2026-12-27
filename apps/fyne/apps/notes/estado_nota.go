// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// EL PIE DEL EDITOR: cuántas palabras y letras tiene la nota y cuánto se tarda en leerla
// («128 palabras · 734 caracteres · 1 min de lectura»), en `text-xs text-subtle` al pie
// del cuerpo y a la derecha. Con algo seleccionado cuenta lo seleccionado, que es lo que
// se pregunta al seleccionar un párrafo.
//
// Las cuentas se rehacen SOLO cuando el documento o la selección cambian, no en cada
// repintado: mover el cursor sin seleccionar no las toca.
//
// Pulsarlo pone un objetivo de palabras (objetivo.go): con él dice cuántas van de cuántas, con
// una barra fina debajo.

// PalabrasPorMinuto es el ritmo de lectura del pie: el de lectura en pantalla de un
// adulto, el que usan los editores para su «min de lectura».
const PalabrasPorMinuto = 200

// Medidas del pie: `px-3 py-1`, la caja de `text-xs`.
var (
	pyPieEstado = tema.Espacio(1)
	altoPie     = tema.TextoXS.Linea + 2*pyPieEstado
)

// cuentaTexto son las palabras y los caracteres de un texto: una palabra es un tramo sin
// blancos con al menos una letra o una cifra (un «—» suelto no lo es), y un carácter,
// cualquier letra que no sea un salto de línea ni el hueco de una imagen.
func cuentaTexto(s string) (palabras, caracteres int) {
	for _, r := range s {
		if r != '\n' && r != Objeto {
			caracteres++
		}
	}
	for f := range strings.FieldsSeq(s) {
		if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) >= 0 {
			palabras++
		}
	}
	return palabras, caracteres
}

// cuentaDocumento cuenta lo escrito en el documento: no el hueco que la casilla de una
// tarea deja delante de su texto, ni las reglas.
func cuentaDocumento(d *Documento) (palabras, caracteres int) {
	for _, b := range d.leidos() {
		if !editable(b) {
			continue
		}
		r := []rune(b.Texto())
		p, c := cuentaTexto(string(r[min(inicioEditable(b), len(r)):]))
		palabras, caracteres = palabras+p, caracteres+c
	}
	return palabras, caracteres
}

// minutosLectura es lo que se tarda en leer tantas palabras, redondeado hacia arriba:
// una nota de diez palabras es «1 min», y una vacía, cero.
func minutosLectura(palabras int) int {
	return (palabras + PalabrasPorMinuto - 1) / PalabrasPorMinuto
}

// textoEstadoCon oculta la cuenta de caracteres por debajo de `sm` (`max-sm:hidden` de
// RichText.tsx), para que la línea quepa en una pantalla de teléfono sin recortarse.
func textoEstadoCon(tr *i18n.Translator, palabras, caracteres int, conCaracteres bool) string {
	return textoEstado(tr, tr.T("editor.words", i18n.Vars{"count": palabras}), palabras, caracteres, conCaracteres)
}

// textoEstado es la línea con `van` de primera parte: las palabras, o las que van del objetivo.
func textoEstado(tr *i18n.Translator, van string, palabras, caracteres int, conCaracteres bool) string {
	partes := []string{van}
	if conCaracteres {
		partes = append(partes, tr.T("editor.chars", i18n.Vars{"count": caracteres}))
	}
	partes = append(partes, tr.T("editor.readingTime", i18n.Vars{"minutes": minutosLectura(palabras)}))
	return strings.Join(partes, " · ")
}

// pieEstado es el pie del editor.
type pieEstado struct {
	widget.BaseWidget
	e          *EditorNota
	texto      string
	palabras   int
	caracteres int
	// visto es lo último que se contó: el documento y la selección. Si no cambian, no se
	// vuelve a contar.
	visto      *Documento
	vistoA     Pos
	vistoB     Pos
	conCuentas bool
	// cambiosVistos es el `EditorNota.cambios` de la última cuenta.
	cambiosVistos int
	linea         *canvas.Text
	// dicho es un aviso corto que ocupa la línea hasta el siguiente cambio: el resultado de una
	// cuenta (calculo.go).
	dicho string
	// objetivo son las palabras a las que se quiere llegar; 0, ninguno. alcanzado dice si ya se
	// ha avisado, que es una vez por sesión de escritura. conSeleccion: lo contado es lo
	// seleccionado, y ahí el objetivo no cuenta.
	objetivo                int
	alcanzado, conSeleccion bool
	// sube es lo que el pie se mete en el relleno del cuerpo con el dedo (editorRenderer).
	sube             float32
	encima, enfocado bool
}

var (
	_ fyne.Accessible    = (*pieEstado)(nil)
	_ fyne.Tappable      = (*pieEstado)(nil)
	_ fyne.Disableable   = (*pieEstado)(nil)
	_ fyne.Focusable     = (*pieEstado)(nil)
	_ desktop.Hoverable  = (*pieEstado)(nil)
	_ desktop.Cursorable = (*pieEstado)(nil)
)

// conPie le pone el pie al editor. Es de Notepads: el redactor de Mail no lo lleva.
func (e *EditorNota) conPie() {
	if e.estado != nil {
		return
	}
	p := &pieEstado{e: e}
	p.ExtendBaseWidget(p)
	e.estado = p
	e.refrescarEstado()
}

// refrescarEstado rehace las cuentas si el documento o la selección han cambiado.
func (e *EditorNota) refrescarEstado() {
	p := e.estado
	if p == nil {
		return
	}
	a, b := e.seleccion()
	if p.conCuentas && p.visto == e.doc && p.vistoA == a && p.vistoB == b && !p.sucio() {
		return
	}
	var palabras, caracteres int
	if a != b {
		palabras, caracteres = cuentaTexto(e.doc.TextoEntre(a, b))
	} else {
		palabras, caracteres = cuentaDocumento(e.doc)
	}
	p.visto, p.vistoA, p.vistoB, p.conCuentas = e.doc, a, b, true
	p.palabras, p.caracteres, p.conSeleccion, p.dicho = palabras, caracteres, a != b, ""
	p.limpio()
	if p.enObjetivo() && p.palabras >= p.objetivo && !p.alcanzado {
		p.alcanzado = true
		llamar1(e.AlAvisar, e.tr.T("note.wordGoalReached", nil))
	}
	if t := p.lineaActual(); t != p.texto {
		p.texto = t
		p.Refresh()
	}
}

// ponerObjetivo cambia el de la nota. Si lo escrito ya llega, no se celebra: nadie lo ha alcanzado
// escribiendo.
func (e *EditorNota) ponerObjetivo(n int) {
	p := e.estado
	if p == nil {
		return
	}
	palabras, _ := cuentaDocumento(e.doc)
	p.objetivo, p.alcanzado = n, palabras >= n
	p.texto = p.lineaActual()
	p.Refresh()
}

// decirEnPie enseña un aviso corto en el pie. Fyne no tiene regiones vivas y un aviso flotante por
// cada cuenta estorbaría: aquí se ve, y se lee al llegar al pie.
func (e *EditorNota) decirEnPie(texto string) {
	if p := e.estado; p != nil {
		p.dicho, p.texto = texto, texto
		p.Refresh()
	}
}

// enObjetivo dice si el pie enseña cuánto falta.
func (p *pieEstado) enObjetivo() bool { return p.objetivo > 0 && !p.conSeleccion }

func (p *pieEstado) conCaracteres() bool {
	w := anchoLienzo(p)
	return w == 0 || w >= ui.CorteSM
}

func (p *pieEstado) lineaActual() string {
	if p.dicho != "" {
		return p.dicho
	}
	if !p.enObjetivo() {
		return textoEstadoCon(p.e.tr, p.palabras, p.caracteres, p.conCaracteres())
	}
	van := p.e.tr.T("note.wordGoalProgress", i18n.Vars{"count": p.palabras, "goal": p.objetivo})
	if p.palabras >= p.objetivo {
		van = "✓ " + van // alcanzado: no solo por el color de la barra
	}
	return textoEstado(p.e.tr, van, p.palabras, p.caracteres, p.conCaracteres())
}

// sucio y limpio llevan la cuenta de los cambios en el MISMO documento: el editor
// escribe sobre el modelo en su sitio, así que el puntero no basta.
func (p *pieEstado) sucio() bool { return p.e.cambios != p.cambiosVistos }
func (p *pieEstado) limpio()     { p.cambiosVistos = p.e.cambios }

// AccessibilityLabel es la línea entera y, si se pulsa, para qué.
func (p *pieEstado) AccessibilityLabel() string {
	if p.Disabled() {
		return p.texto
	}
	if p.enObjetivo() && p.palabras >= p.objetivo {
		return p.texto + ". " + p.e.tr.T("note.wordGoalReached", nil)
	}
	return p.texto + ". " + p.e.tr.T("note.wordGoal", nil)
}

// AccessibilityRole: un botón, o texto que se lee si no hay objetivo que poner.
func (p *pieEstado) AccessibilityRole() fyne.AccessibleRole {
	if p.Disabled() {
		return fyne.AccessibleRoleText
	}
	return fyne.AccessibleRoleButton
}

// Disabled lo saca del tabulador cuando solo se lee.
func (p *pieEstado) Disabled() bool { return p.e.AlObjetivo == nil }
func (p *pieEstado) Enable()        {}
func (p *pieEstado) Disable()       {}

func (p *pieEstado) Tapped(*fyne.PointEvent) { llamar0(p.e.AlObjetivo) }

func (p *pieEstado) FocusGained() { p.enfocado = true; p.Refresh() }

// FocusLost: el pie es del editor, así que irse de él es irse del editor, como desde el cuerpo.
func (p *pieEstado) FocusLost() {
	p.enfocado = false
	p.Refresh()
	fyne.Do(p.e.zona.comprobarSalida)
}

func (p *pieEstado) TypedRune(r rune) {
	if r == ' ' {
		p.Tapped(nil)
	}
}

func (p *pieEstado) TypedKey(k *fyne.KeyEvent) {
	if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
		p.Tapped(nil)
	}
	if k.Name == fyne.KeyEscape {
		p.e.reenfocar()
	}
}

func (p *pieEstado) MouseIn(*desktop.MouseEvent)    { p.encima = true; p.Refresh() }
func (p *pieEstado) MouseMoved(*desktop.MouseEvent) {}
func (p *pieEstado) MouseOut()                      { p.encima = false; p.Refresh() }

func (p *pieEstado) Cursor() desktop.Cursor {
	if p.Disabled() {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (p *pieEstado) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p.linea = ui.Texto(p.texto, tema.TextoXS, ui.Normal, tema.Color("text-subtle", v))
	r := &pieEstadoRenderer{
		p: p, carril: canvas.NewRectangle(nil), hecho: canvas.NewRectangle(nil),
		aro: ui.NuevoAro(tema.RadioSM, ui.SinHueco, v),
	}
	r.Refresh()
	return r
}

type pieEstadoRenderer struct {
	p             *pieEstado
	carril, hecho *canvas.Rectangle
	aro           *ui.Aro
}

func (r *pieEstadoRenderer) MinSize() fyne.Size { return fyne.NewSize(0, altoPie) }
func (r *pieEstadoRenderer) Objects() []fyne.CanvasObject {
	return append([]fyne.CanvasObject{r.p.linea, r.carril, r.hecho}, r.aro.Objetos()...)
}
func (r *pieEstadoRenderer) Destroy() {}

func (r *pieEstadoRenderer) Layout(t fyne.Size) {
	if r.p.conCuentas {
		r.p.texto = r.p.lineaActual()
	}
	l := r.p.linea
	ancho := ui.Truncar(l, r.p.texto, tema.TextoXS, ui.Normal, max(t.Width-2*PXZonaEd, 0))
	x := max(t.Width-PXZonaEd-ancho, PXZonaEd)
	ui.ColocarTexto(l, tema.TextoXS, x, r.p.sube+pyPieEstado)
	r.aro.ColocarEn(fyne.NewPos(x-pyPieEstado, r.p.sube+tema.Borde), fyne.NewSize(ancho+2*pyPieEstado, altoPie-2*tema.Borde))
	entera := max(t.Width-2*PXZonaEd, 0)
	y := r.p.sube + altoPie - altoBarraObjetivo
	r.carril.Move(fyne.NewPos(PXZonaEd, y))
	r.carril.Resize(fyne.NewSize(entera, altoBarraObjetivo))
	r.hecho.Move(r.carril.Position())
	r.hecho.Resize(fyne.NewSize(entera*min(float32(r.p.palabras)/float32(max(r.p.objetivo, 1)), 1), altoBarraObjetivo))
}

func (r *pieEstadoRenderer) Refresh() {
	p, v := r.p, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	tinta, barra := "text-subtle", "primary"
	if !p.Disabled() && (p.encima || p.enfocado) {
		tinta = "text"
	}
	if p.palabras >= p.objetivo {
		barra = "success-text"
	}
	p.linea.Color = tema.Color(tinta, v)
	r.carril.FillColor, r.hecho.FillColor = tema.Color("border", v), tema.Color(barra, v)
	r.carril.Hidden, r.hecho.Hidden = !p.enObjetivo(), !p.enObjetivo()
	r.aro.Pintar(v)
	r.aro.Ver(p.enfocado)
	r.Layout(p.Size())
	canvas.Refresh(p)
}
