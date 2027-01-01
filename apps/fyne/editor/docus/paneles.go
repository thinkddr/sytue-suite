// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"errors"
	"image/color"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Los dos paneles del carril que viven del FOLIO: «Buscar» (`SearchPanel.tsx`) y
// «Esquema» (`OutlinePanel.tsx`). Los que viven del servicio —comentarios— son de la app.

// ---- buscar ----

// coincidencia es un trozo de un bloque que casa con la búsqueda. La de una expresión lleva lo
// que casó cada grupo, para los `$1` del reemplazo.
type coincidencia struct {
	b, desde, hasta int
	casado          *casado
}

// sustituto es el texto que entra en su lugar.
func (m coincidencia) sustituto(por string) string {
	if m.casado != nil {
		return m.casado.sustitutoDe(por)
	}
	return por
}

// Buscar resalta las coincidencias y devuelve cuántas hay. A diferencia de la web —que
// busca nodo de texto a nodo de texto y no ve «ho<b>la</b>»—, aquí se busca en el texto
// del bloque entero: una palabra con media negrita también se encuentra.
func (f *Folio) Buscar(q string, mayus, palabra bool) int {
	f.resaltes, f.activa = nil, 0
	f.buscado.q, f.buscado.mayus, f.buscado.palabra, f.buscado.fallo = q, mayus, palabra, ""
	var re *regexp.Regexp
	if f.buscado.expresion && q != "" {
		var err error
		if re, err = compilarExpresion(q, mayus); err != nil {
			f.buscado.fallo = motivoDeExpresion(err)
			f.pag.Refresh()
			return 0
		}
	}
	aguja := []rune(q)
	for i, b := range f.bloques {
		if !f.deTexto(i) {
			continue
		}
		casan := func() []coincidencia {
			if re != nil {
				return casarBloque(re, b.Texto(), palabra)
			}
			var out []coincidencia
			for _, m := range editor.Casar([]rune(b.Texto()), aguja, mayus, palabra) {
				out = append(out, coincidencia{desde: m[0], hasta: m[1]})
			}
			return out
		}()
		for _, m := range casan {
			if len(f.resaltes) == editor.MaxCoincidencias {
				break
			}
			m.b = i
			f.resaltes = append(f.resaltes, m)
		}
	}
	f.pag.Refresh()
	return len(f.resaltes)
}

// casarBloque es lo que casa la expresión en un párrafo. Un objeto —una imagen— no es ningún
// carácter: se quita del texto y las posiciones se devuelven a las del bloque. Tampoco cuenta
// el salto que cierra el párrafo.
func casarBloque(re *regexp.Regexp, texto string, palabra bool) []coincidencia {
	var limpio []rune
	var donde []int
	for i, r := range []rune(strings.TrimSuffix(texto, "\n")) {
		if r != rico.ObjetoRuna {
			limpio, donde = append(limpio, r), append(donde, i)
		}
	}
	var out []coincidencia
	for _, c := range casarExpresion(re, string(limpio)) {
		if palabra && ((c.desde > 0 && esDePalabra(limpio[c.desde-1])) || (c.hasta < len(limpio) && esDePalabra(limpio[c.hasta]))) {
			continue
		}
		out = append(out, coincidencia{desde: donde[c.desde], hasta: donde[c.hasta-1] + 1, casado: &c})
	}
	return out
}

// PonerExpresion enciende o apaga las expresiones regulares ([editor.BuscableConExpresion]).
func (f *Folio) PonerExpresion(activa bool) { f.buscado.expresion = activa }

// FalloDeExpresion es la clave de por qué la última expresión no vale, o "".
func (f *Folio) FalloDeExpresion() string { return f.buscado.fallo }

func motivoDeExpresion(err error) string {
	switch {
	case errors.Is(err, errNoAdmitido):
		return "find.regex.unsupported"
	case errors.Is(err, errLarga):
		return "find.regex.long"
	}
	return "find.regex.invalid"
}

var (
	_ editor.ResaltesDeBusqueda   = (*Folio)(nil)
	_ editor.BuscableConExpresion = (*Folio)(nil)
)

// OcultarResaltes deja de pintar las coincidencias al cerrar el panel, como la web.
func (f *Folio) OcultarResaltes() {
	f.ocultos = true
	f.pag.Refresh()
}

// MostrarResaltes las vuelve a pintar al abrirlo: busca otra vez lo tecleado —el
// documento ha podido cambiar— y se queda en la coincidencia que se estaba viendo.
func (f *Folio) MostrarResaltes() {
	f.ocultos = false
	activa := f.activa
	if n := f.Buscar(f.buscado.q, f.buscado.mayus, f.buscado.palabra); n > 0 {
		f.activa = min(activa, n-1)
	}
	f.pag.Refresh()
}

// IrACoincidencia activa la i-ésima (con vuelta) y la lleva a la vista.
func (f *Folio) IrACoincidencia(i int) {
	n := len(f.resaltes)
	if n == 0 {
		return
	}
	f.activa = (i%n + n) % n
	m := f.resaltes[f.activa]
	f.llevarAVista(punto{m.b, m.desde})
	f.pag.Refresh()
}

// desplazarA mueve el desplazamiento de la página y avisa a OnScrolled (que ScrollToOffset
// no llama), para repintar la ventana visible y actualizar el número de página.
func (f *Folio) desplazarA(pos fyne.Position) {
	if f.scroll == nil {
		return
	}
	antes := f.scroll.Offset
	f.scroll.ScrollToOffset(pos)
	if f.scroll.Offset != antes && f.scroll.OnScrolled != nil {
		f.scroll.OnScrolled(f.scroll.Offset)
	}
}

// llevarAVista desplaza la página para que q quede a la vista, hacia el centro.
func (f *Folio) llevarAVista(q punto) {
	if f.caja != nil || f.scroll == nil {
		return
	}
	_, y, alto, ok := f.caretEnMaqueta(q)
	if !ok {
		return
	}
	z := f.escala()
	_, oy := f.pag.origen()
	vista := f.scroll.Size().Height
	destino := oy + y*z + alto*z/2 - vista/2 // `block: 'center'`
	tope := max(f.pag.MinSize().Height-vista, 0)
	f.desplazarA(fyne.NewPos(f.scroll.Offset.X, min(max(destino, 0), tope)))
}

// Reemplazar cambia la coincidencia activa por `por`, y la siguiente pasa a ser la
// activa: la primera que empieza en el cursor o después (el texto recién puesto no se
// vuelve a encontrar aunque contenga lo buscado).
func (f *Folio) Reemplazar(por, q string, mayus, palabra bool) {
	if !f.editable() || len(f.resaltes) == 0 {
		return
	}
	m := f.resaltes[f.activa]
	por = m.sustituto(por)
	f.antesDeCambiar(false)
	f.bloques[m.b].Editar().Sustituir(m.desde, m.hasta, por)
	f.ed = nil
	f.cur = punto{m.b, m.desde + len([]rune(por))}
	f.anc = f.cur
	f.cambiado()
	f.Buscar(q, mayus, palabra)
	for i, r := range f.resaltes {
		if !(punto{r.b, r.desde}).antes(f.cur) {
			f.IrACoincidencia(i)
			return
		}
	}
	f.IrACoincidencia(0)
}

// ReemplazarTodo cambia todas, de la última a la primera para que las posiciones de las
// de delante sigan valiendo. Es UN paso de deshacer.
func (f *Folio) ReemplazarTodo(por, q string, mayus, palabra bool) {
	if !f.editable() || len(f.resaltes) == 0 {
		return
	}
	f.antesDeCambiar(false)
	for _, m := range slices.Backward(f.resaltes) {
		f.bloques[m.b].Editar().Sustituir(m.desde, m.hasta, m.sustituto(por))
	}
	f.ed = nil
	f.cambiado()
	f.Buscar(q, mayus, palabra)
}

// Activa es la coincidencia que se está viendo, y Coincidencias cuántas hay.
func (f *Folio) Activa() int { return f.activa }

// Coincidencias es cuántas hay resaltadas.
func (f *Folio) Coincidencias() int { return len(f.resaltes) }

// Editable dice si se puede reemplazar.
func (f *Folio) Editable() bool { return f.editable() }

// PanelBuscar es el cuerpo de «Buscar» (el de `editor`, sobre este folio). Se construye
// UNA vez por folio: lo tecleado se conserva al cerrar y abrir el panel. La pausa de lo
// tecleado va con el reloj del folio, que las pruebas paran.
func (f *Folio) PanelBuscar(t func(string, i18n.Vars) string) fyne.CanvasObject {
	if f.buscador == nil {
		f.buscador = editor.NuevoBuscador(f, t)
		f.buscador.Programar = func(d time.Duration, fn func()) { f.Programar(d, fn) }
	}
	return f.buscador.Objeto()
}

// botonPequeno vive en `editor` desde que Calcus busca con el mismo panel.
type botonPequeno = editor.BotonPequeno

// nuevoBotonAccion es ACTION_CLASS de Bibliografia.tsx: `h-6 w-full` con el texto en
// medio (el botón pequeño lo centra siempre, como un `<button>`).
func nuevoBotonAccion(texto string, alPulsar func()) *botonPequeno {
	b := editor.NuevoBotonPequeno(texto, alPulsar)
	b.Alto = tema.Espacio(6)
	return b
}

// MargenCuerpo es el `p-3` de los cuerpos de panel.
var MargenCuerpo = tema.Espacio(3)

func trim(s string) string {
	rs := []rune(s)
	i, j := 0, len(rs)
	for i < j && unicode.IsSpace(rs[i]) {
		i++
	}
	for j > i && unicode.IsSpace(rs[j-1]) {
		j--
	}
	return string(rs[i:j])
}

// llevarArriba desplaza para que el bloque i quede arriba (`block: 'start'`).
func (f *Folio) llevarArriba(i int) {
	if i < 0 || i >= len(f.cajas) {
		return
	}
	z := f.escala()
	_, oy := f.pag.origen()
	tope := max(f.pag.MinSize().Height-f.scroll.Size().Height, 0)
	f.scroll.ScrollToOffset(fyne.NewPos(f.scroll.Offset.X, min(max(oy+f.cajas[i].y*z, 0), tope)))
}

// filaEsquema es ROW_BTN: `block w-full truncate rounded-sm py-1 pr-2 text-left text-sm
// text-text hover:bg-bg-subtle`.
type filaEsquema struct {
	widget.BaseWidget
	Texto            string
	nivel            int
	alPulsar         func()
	alLlegar         func() // el puntero o el foco: enseña los mandos de su sección
	encima, enfocado bool
}

func nuevaFilaEsquema(texto string, nivel int, alPulsar func()) *filaEsquema {
	f := &filaEsquema{Texto: texto, nivel: nivel, alPulsar: alPulsar}
	f.ExtendBaseWidget(f)
	return f
}

func (f *filaEsquema) Tapped(*fyne.PointEvent) {
	if f.alPulsar != nil {
		f.alPulsar()
	}
}

func (f *filaEsquema) llegar() {
	if f.alLlegar != nil {
		f.alLlegar()
	}
	f.Refresh()
}

func (f *filaEsquema) MouseIn(*desktop.MouseEvent)    { f.encima = true; f.llegar() }
func (f *filaEsquema) MouseMoved(*desktop.MouseEvent) {}
func (f *filaEsquema) MouseOut()                      { f.encima = false; f.Refresh() }
func (f *filaEsquema) FocusGained()                   { f.enfocado = true; f.llegar() }
func (f *filaEsquema) FocusLost()                     { f.enfocado = false; f.Refresh() }
func (f *filaEsquema) TypedRune(r rune) {
	if r == ' ' {
		f.Tapped(nil)
	}
}

func (f *filaEsquema) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(f, e) { // Escape y «atrás» son del diálogo de encima
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		f.Tapped(nil)
	}
}
func (f *filaEsquema) AccessibilityLabel() string             { return f.Texto }
func (f *filaEsquema) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// sangriaEsquema es la de cada nivel (`pl-0`, `pl-3`… `pl-12`).
func sangriaEsquema(nivel int) float32 {
	return tema.Espacio([]float32{0, 3, 6, 8, 10, 12}[min(max(nivel, 1), 6)-1])
}

// peso es el `font-medium` de los títulos de primer nivel.
func (f *filaEsquema) peso() ui.Peso {
	if f.nivel == 1 {
		return ui.Medio
	}
	return ui.Normal
}

func (f *filaEsquema) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(0, ui.SueloTactil(tema.TextoSM.Linea+2*tema.Espacio(1)))
}

func (f *filaEsquema) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaEsquemaRenderer{f: f, caja: ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioSM), aro: ui.NuevoAro(tema.RadioSM, ui.SinHueco, v)}
	r.texto = ui.Texto(f.Texto, tema.TextoSM, f.peso(), tema.Color("text", v))
	r.objs = r.aro.Antes(append(r.caja.Objetos(), r.texto)...)
	return r
}

type filaEsquemaRenderer struct {
	f     *filaEsquema
	caja  *ui.Caja
	aro   *ui.Aro
	texto *canvas.Text
	objs  []fyne.CanvasObject
}

func (r *filaEsquemaRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *filaEsquemaRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *filaEsquemaRenderer) Destroy()                     {}
func (r *filaEsquemaRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	r.aro.Colocar(t)
	x := tema.Espacio(1)
	ui.Truncar(r.texto, r.f.Texto, tema.TextoSM, r.f.peso(), max(t.Width-2*x, 0))
	ui.ColocarTexto(r.texto, tema.TextoSM, x, (t.Height-tema.TextoSM.Linea)/2)
}

func (r *filaEsquemaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := color.NRGBA{}
	if r.f.encima {
		fondo = tema.Color("bg-subtle", v)
	}
	r.caja.Pintar(fondo, color.NRGBA{})
	r.texto.Color = tema.Color("text", v)
	r.texto.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.f.enfocado)
	if s := r.f.Size(); s.Width > 0 { // sin tamaño todavía: la caja con borde saldría negativa
		r.Layout(s)
	}
}

// panelesDe es el `Paneles` del contexto de Docus: buscar, esquema y revisión los da el
// folio.
func panelesDe(f *Folio, t func(string, i18n.Vars) string, loc i18n.Locale) func(editor.Panel) fyne.CanvasObject {
	return func(p editor.Panel) fyne.CanvasObject {
		switch p {
		case editor.PanelBuscar:
			return f.PanelBuscar(t)
		case editor.PanelEsquema:
			return f.PanelEsquema(t)
		case editor.PanelRevision:
			return f.PanelRevision(t, loc)
		case editor.PanelAccesibilidad:
			return f.PanelAccesibilidad()
		case editor.SinPanel, editor.PanelComentarios, editor.PanelActividad, editor.PanelIA:
		}
		return nil
	}
}
