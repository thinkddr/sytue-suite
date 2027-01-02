// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"
	"unicode"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/portapapeles"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Elegir, copiar y citar el texto de un mensaje
//
// En la web lo pone el navegador; aquí, `ui.Elector`: sobre la prosa si el correo se ve con
// formato, y sobre las líneas ya repartidas si se lee en texto. Solo hay una selección en
// todo el hilo, como en una página: empezar otra quita la anterior.

// elegible es el Elector de la tarjeta que se está viendo, o nil.
func (t *TarjetaMensaje) elegible() *ui.Elector {
	if !t.Expandida {
		return nil
	}
	if t.fmtc != nil && t.fmtc.prosa != nil {
		return t.fmtc.prosa.Elegible()
	}
	return t.elector
}

// verElector pone el Elector del cuerpo en texto, que nace la primera vez que hace falta, o lo
// esconde. Dice si es nuevo.
func (r *tarjetaRenderer) verElector(si bool) bool {
	t := r.t
	nuevo := si && t.elector == nil
	if nuevo {
		t.elector, t.capaElector = ui.NuevoElector(&t.elegidos, t)
		t.elector.EnlaceEn = t.enlaceEn
		t.prepararElector(t.elector)
	}
	if t.capaElector != nil {
		verlo(t.capaElector, si)
	}
	return nuevo
}

// colocarElector lo pone sobre el cuerpo, su firma y, desplegada, la cita (yCita; negativa, plegada).
func (r *tarjetaRenderer) colocarElector(p fyne.Position, yFirma, yCita float32, tam fyne.Size) {
	t := r.t
	if t.capaElector == nil || !t.capaElector.Visible() {
		return
	}
	t.elegidos = textoDeTarjeta{origen: p}
	t.elegidos.poner(r.texto, r.enLineas, t.letra(), p.X, p.Y)
	if len(r.enFirma) > 0 {
		t.elegidos.poner(r.textoFirma, r.enFirma, t.letraFirma(), p.X, yFirma)
	}
	if yCita >= 0 {
		t.elegidos.poner(r.cita, r.enCitada, t.letra(), p.X+sangriaCita, yCita)
	}
	t.capaElector.Move(p)
	t.capaElector.Resize(tam)
	t.capaElector.Refresh()
}

// prepararElector engancha el menú y la selección única del hilo a un Elector.
func (t *TarjetaMensaje) prepararElector(e *ui.Elector) {
	e.AlElegir = t.L.empiezaSeleccion
	e.Menu = func(enlace string) []fyne.CanvasObject { return t.menuDeTexto(e, enlace) }
}

// empiezaSeleccion quita la selección que hubiera en otro mensaje.
func (x *Lector) empiezaSeleccion(e *ui.Elector) {
	if x.elector != nil && x.elector != e {
		x.elector.Quitar()
	}
	x.elector = e
}

// CopiarElegido copia lo elegido en el hilo, con su formato si lo tiene. Dice si había algo.
func (x *Lector) CopiarElegido() bool {
	if x.elector == nil {
		return false
	}
	texto, html := x.elector.Elegido()
	if texto == "" {
		return false
	}
	return copiarElegido(html, texto) == nil
}

// copiarElegido es la puerta al portapapeles; las pruebas la cierran.
var copiarElegido = portapapeles.CopiarConFormato

// menuDeTexto es el menú del texto: copiar el enlace de debajo, copiar, elegir todo y responder
// citando lo elegido.
func (t *TarjetaMensaje) menuDeTexto(e *ui.Elector, enlace string) []fyne.CanvasObject {
	tr := t.L.T
	var els []fyne.CanvasObject
	if enlace != "" {
		if els = t.menuDeEnlace(enlace); len(els) > 0 {
			els = append(els, ui.NuevoSeparadorMenu())
		}
	}
	if e.Hay() {
		els = append(els, ui.NuevoElementoMenu(tr.T("editor.copy", nil), iconos.Ninguno, func() { t.L.CopiarElegido() }))
	}
	els = append(els, ui.NuevoElementoMenu(tr.T("editor.selectAll", nil), iconos.Ninguno, e.ElegirTodo))
	if c := t.elementoCitar(); c != nil && e.Hay() {
		c.Icono = iconos.Ninguno
		els = append(els, ui.NuevoSeparadorMenu(), c)
	}
	return els
}

// elementoCitar es «Responder citando lo seleccionado»; nil donde no se responde. Inerte sin
// nada elegido, y no escondido: así se sabe que existe.
func (t *TarjetaMensaje) elementoCitar() *ui.ElementoMenu {
	l := t.L
	if l.AlCitar == nil {
		return nil
	}
	texto := ""
	if e := t.elegible(); e != nil {
		texto, _ = e.Elegido()
		texto = strings.TrimSpace(texto)
	}
	m := t.Mensaje
	c := elementoIcono(l.T.T("reader.quoteSelection", nil), iconos.Cita, func() { l.AlCitar(m, texto) })
	c.Inerte = texto == ""
	return c
}

// lineaElegible es una línea de texto pintada: su sitio en la tarjeta y sus letras. En
// `original[i]` está dónde cae la letra i en el texto entero; tiene una más, el final.
type lineaElegible struct {
	x, y     float32
	letra    tema.Escalon
	letras   []rune
	original []int
}

// textoDeTarjeta es el cuerpo en texto de la tarjeta, para el Elector. Los puntos son letras
// del texto entero —no de la línea pintada—: así lo elegido aguanta un cambio de ancho, y
// lo que se copia es lo que decía el correo y no cómo se ha repartido.
type textoDeTarjeta struct {
	textoPlano
	lineas []lineaElegible
	// origen es la esquina del Elector en la tarjeta.
	origen fyne.Position
}

var _ ui.TextoElegible = (*textoDeTarjeta)(nil)

// poner añade las líneas repartidas de `texto`, colocadas desde (x, y) y separadas por el
// alto de la letra. Repartir solo toca los blancos: las demás letras van en su orden.
func (x *textoDeTarjeta) poner(texto string, lineas []string, letra tema.Escalon, px, py float32) {
	if len(x.texto) > 0 {
		x.texto = append(x.texto, '\n')
	}
	k := len(x.texto)
	x.texto = append(x.texto, []rune(texto)...)
	for i, l := range lineas {
		li := lineaElegible{x: px, y: py + float32(i)*letra.Linea, letra: letra, letras: []rune(l)}
		li.original = make([]int, 0, len(li.letras)+1)
		for _, r := range li.letras {
			if !unicode.IsSpace(r) {
				for k < len(x.texto) && unicode.IsSpace(x.texto[k]) {
					k++
				}
			}
			li.original = append(li.original, min(k, len(x.texto)))
			if !unicode.IsSpace(r) {
				k++
			}
		}
		li.original = append(li.original, min(k, len(x.texto)))
		x.lineas = append(x.lineas, li)
	}
}

func (x *textoDeTarjeta) ancho(l lineaElegible, n int) float32 {
	if n <= 0 {
		return 0
	}
	return ui.Medir(string(l.letras[:n]), l.letra, ui.Normal).Width
}

// PuntoEn es la letra más cercana de la línea más cercana.
func (x *textoDeTarjeta) PuntoEn(p fyne.Position) (ui.Punto, bool) {
	p = p.Add(x.origen)
	mejor, dist := -1, float32(0)
	for i, l := range x.lineas {
		d := max(l.y-p.Y, p.Y-l.y-l.letra.Linea, 0)
		if mejor < 0 || d < dist {
			mejor, dist = i, d
		}
	}
	if mejor < 0 {
		return ui.Punto{}, false
	}
	l := x.lineas[mejor]
	// La primera letra que acaba pasado el puntero, y de ella el canto que quede más cerca.
	lo, hi := 0, len(l.letras)
	for lo < hi {
		if m := (lo + hi) / 2; l.x+x.ancho(l, m+1) < p.X {
			lo = m + 1
		} else {
			hi = m
		}
	}
	if lo < len(l.letras) && p.X-l.x-x.ancho(l, lo) > l.x+x.ancho(l, lo+1)-p.X {
		lo++
	}
	return ui.Punto{O: l.original[lo]}, true
}

// Franjas son las líneas de `a` a `b`; la que sigue en la siguiente, con el hueco del salto.
func (x *textoDeTarjeta) Franjas(a, b ui.Punto) []ui.Franja {
	var out []ui.Franja
	for _, l := range x.lineas {
		n := len(l.letras)
		i, j := 0, n
		for i < n && l.original[i] < a.O {
			i++
		}
		for j > i && l.original[j] > b.O {
			j--
		}
		if l.original[n] < a.O || l.original[0] >= b.O || (n > 0 && i == j) {
			continue
		}
		x0, x1 := x.ancho(l, i), x.ancho(l, j)
		if l.original[n] < b.O {
			x1 += l.letra.Tam * 0.3
		}
		out = append(out, ui.Franja{
			Pos: fyne.NewPos(l.x+x0, l.y).Subtract(x.origen), Tam: fyne.NewSize(x1-x0, l.letra.Linea),
		})
	}
	return out
}

// textoPlano es un texto sin formato: lo que se elige en él sin saber dónde se pinta.
type textoPlano struct{ texto []rune }

// PalabraEn es la palabra de ese punto: lo que hay entre dos blancos, sin los signos de los
// lados.
func (x *textoPlano) PalabraEn(p ui.Punto) (ui.Punto, ui.Punto) {
	esDe := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) }
	a := min(p.O, len(x.texto))
	if a == len(x.texto) || !esDe(x.texto[a]) {
		if a == 0 || !esDe(x.texto[a-1]) {
			return ui.Punto{O: a}, ui.Punto{O: min(a+1, len(x.texto))}
		}
		a--
	}
	b := a
	for a > 0 && esDe(x.texto[a-1]) {
		a--
	}
	for b < len(x.texto) && esDe(x.texto[b]) {
		b++
	}
	return ui.Punto{O: a}, ui.Punto{O: b}
}

// ParrafoEn va de salto a salto de línea.
func (x *textoPlano) ParrafoEn(p ui.Punto) (ui.Punto, ui.Punto) {
	a := min(p.O, len(x.texto))
	b := a
	for a > 0 && x.texto[a-1] != '\n' {
		a--
	}
	for b < len(x.texto) && x.texto[b] != '\n' {
		b++
	}
	return ui.Punto{O: a}, ui.Punto{O: b}
}

// Extremos son los del texto entero.
func (x *textoPlano) Extremos() (ui.Punto, ui.Punto) {
	return ui.Punto{}, ui.Punto{O: len(x.texto)}
}

// TextoEntre es el trozo tal como venía.
func (x *textoPlano) TextoEntre(a, b ui.Punto) string {
	i, j := min(a.O, len(x.texto)), min(b.O, len(x.texto))
	return string(x.texto[i:max(i, j)])
}

// HTMLEntre: el texto no tiene formato.
func (x *textoPlano) HTMLEntre(_, _ ui.Punto) string { return "" }
