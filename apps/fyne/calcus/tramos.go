// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # La letra de una parte del texto de una celda
//
// En la web, con la celda abierta, la negrita o el color van a lo seleccionado, y la celda guarda
// «uno <b>dos</b>». El núcleo lo lee como tramos (formula.TramoCelda); aquí se pintan, uno por
// `canvas.Text` y todos sobre la misma línea base, y se cambian.

// letraPintada es la de un trozo de una línea.
type letraPintada struct {
	tam    float32
	subida float32 // lo que un índice sube, o baja, de la línea base
	cara   fyne.Resource
	estilo fyne.TextStyle
	tinta  color.NRGBA
}

type trozoPintado struct {
	texto string
	letra letraPintada
}

// lineaPintada es una línea de la celda, con lo que ocupa. `base` es su línea base, contada desde
// arriba.
type lineaPintada struct {
	trozos            []trozoPintado
	ancho, alto, base float32
}

func (l letraPintada) vestir(t *canvas.Text) {
	t.TextSize, t.FontSource, t.TextStyle, t.Color = l.tam, l.cara, l.estilo, l.tinta
}

func (l letraPintada) medir(s string) float32 {
	tam, _ := fyne.CurrentApp().Driver().RenderedTextSize(s, l.tam, l.estilo, l.cara)
	return tam.Width
}

// lineaDe es la línea base de esa letra en una caja de alto `alto`.
func (l letraPintada) lineaDe(alto float32) float32 {
	return ui.LineaBaseConCara(tema.Escalon{Tam: l.tam, Linea: alto}, l.cara)
}

// trozosDe son los del texto que se ve en una celda; nil si es de una sola letra, la de `base`.
func (l *Libro) trozosDe(c, f int, texto string, e Estilo, base letraPintada, z float32) []trozoPintado {
	tramos := formula.TramosVistos(l.HTML(c, f), texto)
	if tramos == nil {
		return nil
	}
	negrita, cursiva, _ := l.Formato(c, f)
	out := make([]trozoPintado, 0, len(tramos))
	for _, t := range tramos {
		x := base
		if t.Negrita != negrita || t.Cursiva != cursiva || t.Fuente != "" {
			fuente := t.Fuente
			if fuente == "" {
				fuente = e.Fuente
			}
			x.cara, x.estilo = caraCelda(fuente, t.Negrita, t.Cursiva)
		}
		x.estilo.Underline, x.estilo.Strikethrough = e.Subraya || t.Subraya, e.Tacha || t.Tacha
		if t.Tam > 0 {
			x.tam = float32(t.Tam) * 4 / 3 * z
		}
		// `sup` y `sub` de la hoja de estilos de la suite: al 75 %, medio cuerpo arriba o un cuarto abajo.
		if t.Sup || t.Sub {
			x.tam *= 0.75
			x.subida = x.tam * map[bool]float32{true: 0.5, false: -0.25}[t.Sup]
		}
		if col, ok := tokens.ParseColor(t.Tinta); ok {
			x.tinta = col
		}
		out = append(out, trozoPintado{t.Texto, x})
	}
	return out
}

// cortarTrozos son los de los octetos [desde, hasta) del texto.
func cortarTrozos(trozos []trozoPintado, desde, hasta int) []trozoPintado {
	var out []trozoPintado
	for _, t := range trozos {
		a, b := max(desde, 0), min(hasta, len(t.texto))
		if a < b {
			out = append(out, trozoPintado{t.texto[a:b], t.letra})
		}
		desde, hasta = desde-len(t.texto), hasta-len(t.texto)
	}
	return out
}

func anchoTrozos(trozos []trozoPintado) (ancho float32) {
	for _, t := range trozos {
		ancho += t.letra.medir(t.texto)
	}
	return ancho
}

// reducir es «Reducir hasta ajustar»: baja la letra de la celda, y la de sus trozos con ella, hasta que
// el texto quepa. `tam` es el cuerpo entero de la celda.
func (l *letraPintada) reducir(texto string, trozos []trozoPintado, tam, cabe float32) {
	pide := l.medir(texto)
	if trozos != nil {
		pide = anchoTrozos(trozos)
	}
	menor := reducirLetra(tam, pide, cabe)
	if menor >= l.tam {
		return
	}
	for i := range trozos {
		trozos[i].letra.tam *= menor / tam
		trozos[i].letra.subida *= menor / tam
	}
	l.tam = menor
}

// lineaCon monta una línea como el navegador: cada trozo en su caja, todas sobre la misma línea base,
// y la de la celda siempre. `fija` es el alto de caja de una celda sin ajustar; 0, el del cuerpo de
// cada trozo. Un índice no agranda la línea.
func lineaCon(trozos []trozoPintado, celda letraPintada, alto, fija float32) lineaPintada {
	l := lineaPintada{trozos: trozos, ancho: anchoTrozos(trozos), base: celda.lineaDe(alto)}
	abajo := alto - l.base
	for _, t := range trozos {
		if t.letra.subida != 0 {
			continue
		}
		caja := t.letra.caja(fija)
		b := t.letra.lineaDe(caja)
		l.base, abajo = max(l.base, b), max(abajo, caja-b)
	}
	l.alto = l.base + abajo
	return l
}

func (l letraPintada) caja(fija float32) float32 {
	if fija > 0 {
		return fija
	}
	return l.tam * interlineado
}

// colocar pone los trozos de la línea desde (x, y), cada uno en el texto que le den.
func (l lineaPintada) colocar(x, y, fija float32, dame func() *canvas.Text) {
	for _, t := range l.trozos {
		lt, caja := dame(), t.letra.caja(fija)
		t.letra.vestir(lt)
		lt.Text = t.texto
		dy := float32(0)
		if len(l.trozos) > 1 || l.base > 0 {
			dy = l.base - t.letra.lineaDe(caja) - t.letra.subida
		}
		ui.ColocarTexto(lt, tema.Escalon{Tam: t.letra.tam, Linea: caja}, x, y+dy)
		lt.Show()
		x += t.letra.medir(t.texto)
	}
}

// lineasCon reparte el texto en las líneas que se ven. `trozos` son los de la celda, o nil.
func lineasCon(texto string, trozos []trozoPintado, celda letraPintada, esc tema.Escalon, ajustar bool, ancho float32) []lineaPintada {
	fija := esc.Linea
	if ajustar {
		fija = 0
	}
	medir := func(i, j int) float32 { return celda.medir(texto[i:j]) }
	if trozos != nil {
		medir = func(i, j int) float32 { return anchoTrozos(cortarTrozos(trozos, i, j)) }
	}
	partes := [][2]int{{0, len(texto)}}
	if ajustar {
		partes = partirLineas(texto, ancho, medir)
	}
	out := make([]lineaPintada, 0, len(partes))
	for _, p := range partes {
		if trozos != nil {
			out = append(out, lineaCon(cortarTrozos(trozos, p[0], p[1]), celda, esc.Linea, fija))
			continue
		}
		t := texto[p[0]:p[1]]
		out = append(out, lineaPintada{trozos: []trozoPintado{{t, celda}}, ancho: celda.medir(t), alto: esc.Linea})
	}
	return out
}

// ---- cambiarla ----

// trozoElegido es lo que estaba seleccionado del texto de una celda al cerrarla, en caracteres: lo
// siguiente que se mande de letra es para eso, hasta que se elija otra celda. Pulsar un botón cierra la
// celda, así que se guarda aquí.
type trozoElegido struct {
	celda        Celda
	desde, hasta int
}

// apuntarTrozo guarda lo seleccionado de la celda que se cierra. Todo el texto es la celda entera, y
// una fórmula o un número no llevan letra por partes.
func (r *Rejilla) apuntarTrozo() {
	r.trozo = nil
	desde, hasta := r.ed.Seleccion()
	if desde == hasta || hasta-desde >= utf8.RuneCountInString(r.ed.Texto()) || strings.HasPrefix(r.ed.Texto(), "=") {
		return
	}
	r.trozo = &trozoElegido{celda: r.sel, desde: desde, hasta: hasta}
}

// trozoVivo es el trozo elegido, si sigue siendo de la celda activa y esta es un texto.
func (r *Rejilla) trozoVivo() *trozoElegido {
	t := r.trozo
	if t == nil || t.celda != r.sel || r.ext != nil {
		return nil
	}
	if _, texto := r.L.Valor(t.celda.C, t.celda.F).(string); !texto || esFormula(r.L.HTML(t.celda.C, t.celda.F)) {
		return nil
	}
	return t
}

// letraDelTrozo es la que llevan todos sus caracteres: lo que marca la cinta.
func (l *Libro) letraDelTrozo(t *trozoElegido) formula.LetraTramo {
	html, primera := l.HTML(t.celda.C, t.celda.F), true
	var comun formula.LetraTramo
	formula.LetraEn(html, t.desde, t.hasta, func(x *formula.LetraTramo) {
		if primera {
			comun, primera = *x, false
			return
		}
		comun.Negrita, comun.Cursiva = comun.Negrita && x.Negrita, comun.Cursiva && x.Cursiva
		comun.Subraya, comun.Tacha = comun.Subraya && x.Subraya, comun.Tacha && x.Tacha
		comun.Sup, comun.Sub = comun.Sup && x.Sup, comun.Sub && x.Sub
	})
	return comun
}

// cambiarTrozo cambia la letra del trozo en un paso de deshacer.
func (l *Libro) cambiarTrozo(t *trozoElegido, cambiar func(*formula.LetraTramo)) {
	antes := l.HTML(t.celda.C, t.celda.F)
	if html := formula.LetraEn(antes, t.desde, t.hasta, cambiar); html != antes {
		l.anotar()
		l.poner(l.f.activa, t.celda.C, t.celda.F, html)
	}
}

// letraDelParche es lo que un parche de estilo dice de la letra; nil si no dice nada de ella.
func letraDelParche(p Parche) func(*formula.LetraTramo) {
	type intacto struct{}
	c := estiloCrudo{
		Fuente: intacto{}, Tam: intacto{}, Tinta: intacto{}, Subraya: intacto{}, Tacha: intacto{},
		Superindice: intacto{}, Subindice: intacto{},
	}
	p(&c)
	var cambios []func(*formula.LetraTramo)
	for _, x := range []struct {
		valor any
		poner func(*formula.LetraTramo, any)
	}{
		{c.Fuente, func(l *formula.LetraTramo, v any) { l.Fuente, _ = v.(string) }},
		{c.Tam, func(l *formula.LetraTramo, v any) { l.Tam, _ = v.(float64) }},
		{c.Tinta, func(l *formula.LetraTramo, v any) { l.Tinta, _ = v.(string) }},
		{c.Subraya, func(l *formula.LetraTramo, v any) { l.Subraya = v == true }},
		{c.Tacha, func(l *formula.LetraTramo, v any) { l.Tacha = v == true }},
		{c.Superindice, func(l *formula.LetraTramo, v any) { l.Sup = v == true }},
		{c.Subindice, func(l *formula.LetraTramo, v any) { l.Sub = v == true }},
	} {
		if x.valor != any(intacto{}) {
			cambios = append(cambios, func(l *formula.LetraTramo) { x.poner(l, x.valor) })
		}
	}
	if len(cambios) == 0 {
		return nil
	}
	return func(l *formula.LetraTramo) {
		for _, f := range cambios {
			f(l)
		}
	}
}

// mandarTrozo ejecuta una orden de letra sobre el trozo elegido. Devuelve false si no hay ninguno o la
// orden es de la celda entera.
func (r *Rejilla) mandarTrozo(negrita, cursiva bool, parche Parche) bool {
	t := r.trozoVivo()
	if t == nil {
		return false
	}
	switch l := r.L.letraDelTrozo(t); {
	case negrita:
		r.L.cambiarTrozo(t, func(x *formula.LetraTramo) { x.Negrita = !l.Negrita })
	case cursiva:
		r.L.cambiarTrozo(t, func(x *formula.LetraTramo) { x.Cursiva = !l.Cursiva })
	default:
		cambiar := letraDelParche(parche)
		if cambiar == nil {
			return false
		}
		r.L.cambiarTrozo(t, cambiar)
	}
	return true
}

// letraEnEdicion es Ctrl+B y Ctrl+I con la celda abierta: guarda lo escrito, da la letra a lo
// seleccionado y sigue escribiendo donde estaba.
func (r *Rejilla) letraEnEdicion(s fyne.Shortcut) bool {
	a, ok := s.(*desktop.CustomShortcut)
	if !ok || a.Modifier != fyne.KeyModifierShortcutDefault || a.KeyName != fyne.KeyB && a.KeyName != fyne.KeyI {
		return false
	}
	desde, hasta := r.ed.Seleccion()
	if strings.HasPrefix(r.ed.Texto(), "=") || !r.guardarEdicion() {
		return true
	}
	r.NegritaOCursiva(a.KeyName == fyne.KeyB)
	r.Editar("")
	r.ed.Seleccionar(desde, hasta)
	return true
}

// igualarLetra quita de los trozos de las celdas del rango la letra que se acaba de poner a la celda
// entera, como Excel: si no, la palabra en rojo seguiría en rojo.
func (l *Libro) igualarLetra(cambiar func(*formula.LetraTramo), c1, f1, c2, f2 int) {
	if cambiar == nil {
		return
	}
	nuevas := map[Celda]string{}
	for k, html := range l.h().celdas {
		if k.C < c1 || k.C > c2 || k.F < f1 || k.F > f2 {
			continue
		}
		if h := sinLetraPropia(html, cambiar); h != html {
			nuevas[k] = h
		}
	}
	for k, html := range nuevas {
		l.poner(l.f.activa, k.C, k.F, html)
	}
}

// sinLetraPropia es la celda sin lo que sus trozos dicen de la letra que toca `cambiar`.
func sinLetraPropia(html string, cambiar func(*formula.LetraTramo)) string {
	if formula.TramosDistintos(html) == nil {
		return html
	}
	marca := formula.LetraTramo{Subraya: true, Tacha: true, Sup: true, Sub: true, Tinta: "-", Fuente: "-", Tam: -1}
	cambiar(&marca)
	return formula.LetraEn(html, 0, len(html), func(x *formula.LetraTramo) {
		if marca.Tinta != "-" {
			x.Tinta = ""
		}
		if marca.Fuente != "-" {
			x.Fuente = ""
		}
		if marca.Tam >= 0 {
			x.Tam = 0
		}
		x.Subraya, x.Tacha = x.Subraya && marca.Subraya, x.Tacha && marca.Tacha
		x.Sup, x.Sub = x.Sup && marca.Sup, x.Sub && marca.Sub
	})
}
