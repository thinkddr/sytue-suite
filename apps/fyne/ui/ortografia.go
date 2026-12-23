// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image"
	"image/color"
	"math"
	"slices"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ortografia"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// Revision es lo que hace falta para revisar la ortografía de un campo.
type Revision struct {
	// Idiomas son los que se prueban con lo escrito.
	Idiomas []string
	// Anadir y Nada son los textos del menú: «Añadir al diccionario» y «Sin sugerencias».
	Anadir, Nada string
}

// revision es la de un editor. Se mira en segundo plano: abrir un diccionario tarda.
type revision struct {
	Revision
	e *editor

	visto   string // el último texto que se ha mandado mirar
	mirando bool

	de      []rune // el texto al que se refieren las faltas
	faltas  []ortografia.Falta
	idioma  string
	escrito int // dónde estaba el cursor al cambiar el texto: esa palabra aún se está escribiendo

	vez    int // cambia cuando se repinta el editor o cambian las faltas
	puesto colocacion
	trozos []trozoMalo
	lineas []fyne.CanvasObject
	ancla  *canvas.Rectangle // la palabra de la que cuelga el menú: no se ve
}

// colocacion es de lo que depende dónde va el subrayado.
type colocacion struct {
	tam      fyne.Size
	corrido  fyne.Position
	cursor   [2]int
	vez      int
	variante tema.Variante
}

// trozoMalo es lo que ocupa una falta en un renglón: y es lo alto de sus letras.
type trozoMalo struct {
	falta     ortografia.Falta
	x0, x1, y float32
}

// enSegundoPlano y deVuelta los cambian los tests.
var (
	enSegundoPlano = func(f func()) { go f() }
	deVuelta       = fyne.Do
)

func (e *editor) revisar(r Revision) {
	if e.ortografia = nil; !ortografia.Hay(r.Idiomas) {
		return
	}
	e.ortografia = &revision{Revision: r, e: e, de: []rune(e.Text), escrito: -1, ancla: canvas.NewRectangle(color.Transparent)}
	e.ortografia.mirar()
}

// RevisarOrtografia: ver Entrada.RevisarOrtografia.
func (p *EditorPlano) RevisarOrtografia(r Revision) { p.revisar(r) }

// mirar revisa lo escrito si ha cambiado. Mientras se mira, lo que había se queda en su sitio.
func (r *revision) mirar() {
	if r == nil {
		return
	}
	r.vez++
	if r.e.Text != string(r.de) {
		r.mover([]rune(r.e.Text))
		if r.escrito = -1; r.e.enfocado {
			r.escrito = r.e.CursorTextOffset()
		}
	}
	if r.mirando || r.e.Text == r.visto {
		return
	}
	texto := r.e.Text
	r.visto, r.mirando = texto, true
	enSegundoPlano(func() {
		faltas, idioma := ortografia.Faltas(texto, r.Idiomas)
		deVuelta(func() {
			r.mirando = false
			if r.e.Text == texto {
				r.faltas, r.idioma = faltas, idioma
			}
			r.e.Refresh() // que mira lo que se haya escrito mientras
		})
	})
}

// yaNoSeEscribe: al salir del campo, la palabra a medias también se señala.
func (r *revision) yaNoSeEscribe() {
	if r != nil {
		r.escrito = -1
	}
}

// mover lleva las faltas a donde han quedado tras cambiar el texto; la que se ha tocado se quita.
func (r *revision) mover(ahora []rune) {
	antes := 0
	for antes < min(len(r.de), len(ahora)) && r.de[antes] == ahora[antes] {
		antes++
	}
	detras := 0
	for detras < min(len(r.de), len(ahora))-antes && r.de[len(r.de)-1-detras] == ahora[len(ahora)-1-detras] {
		detras++
	}
	letra := func(i int) bool { return i >= 0 && i < len(ahora) && unicode.IsLetter(ahora[i]) }
	var quedan []ortografia.Falta
	for _, f := range r.faltas {
		corre := len(ahora) - len(r.de)
		switch {
		case f.Hasta <= antes && !letra(f.Hasta):
			quedan = append(quedan, f)
		case f.Desde >= len(r.de)-detras && !letra(f.Desde+corre-1):
			quedan = append(quedan, ortografia.Falta{Desde: f.Desde + corre, Hasta: f.Hasta + corre, Palabra: f.Palabra})
		}
	}
	r.faltas, r.de = quedan, ahora
}

// ondas es el subrayado, puesto donde están ahora las letras. Lo pide Fyne en cada fotograma.
func (r *revision) ondas() []fyne.CanvasObject {
	e := r.e
	ahora := colocacion{
		tam: e.Size(), corrido: e.corrido(), cursor: [2]int{e.CursorRow, e.CursorColumn}, vez: r.vez,
		variante: tema.De(fyne.CurrentApp().Settings().ThemeVariant()),
	}
	if ahora != r.puesto {
		r.puesto = ahora
		r.colocar()
	}
	return r.lineas
}

// colocar busca qué renglones ocupa cada falta y subraya las que se ven.
func (r *revision) colocar() {
	r.trozos = r.trozos[:0]
	r.lineas = []fyne.CanvasObject{r.ancla}
	e := r.e
	if len(r.faltas) == 0 {
		return
	}
	fila, columna, cursor := e.CursorRow, e.CursorColumn, e.CursorTextOffset()
	defer func() { e.CursorRow, e.CursorColumn = fila, columna }()
	faltas, corrido := r.faltas, r.puesto.corrido
	for f, inicio := 0, 0; ; f++ {
		e.CursorRow, e.CursorColumn = f+1, 0
		sigue := e.CursorTextOffset()
		ultima := sigue <= inicio // una fila que no existe empieza en cero
		if ultima {
			sigue = len(r.de) + 1
		}
		for len(faltas) > 0 && faltas[0].Hasta <= inicio {
			faltas = faltas[1:]
		}
		for _, x := range faltas {
			if x.Desde >= sigue {
				break
			}
			e.CursorRow, e.CursorColumn = f, max(x.Desde, inicio)-inicio
			de := e.CursorPosition()
			e.CursorColumn = min(x.Hasta, sigue) - inicio
			// El cursor va centrado en su letra, y su borde de arriba, por encima del renglón.
			de = de.Subtract(corrido).AddXY(AnchoCursor/2, AnchoCursor)
			a := e.CursorPosition().X - corrido.X + AnchoCursor/2
			r.trozos = append(r.trozos, trozoMalo{x, max(de.X, 0), min(a, r.puesto.tam.Width), de.Y})
		}
		if ultima || len(faltas) == 0 || len(r.trozos) > 0 && r.trozos[len(r.trozos)-1].y > r.puesto.tam.Height {
			break
		}
		inicio = sigue
	}
	_, base := r.letra()
	for _, t := range r.trozos {
		escribiendo := cursor == r.escrito && t.falta.Desde <= cursor && cursor <= t.falta.Hasta
		if y := t.y + base + bajoLaBase; !escribiendo && t.x1 > t.x0 && y > 0 && y < r.puesto.tam.Height {
			o := nuevaOnda(r.puesto.variante)
			o.Move(fyne.NewPos(t.x0, y))
			o.Resize(fyne.NewSize(t.x1-t.x0, altoDeOnda))
			r.lineas = append(r.lineas, o)
		}
	}
}

// altoDeOnda es lo que ocupa el subrayado, y bajoLaBase, lo que baja de la línea base.
const altoDeOnda, bajoLaBase float32 = 3, 1

// nuevaOnda es la raya ondulada de una falta.
func nuevaOnda(v tema.Variante) *canvas.Raster {
	tinta := tema.Color("danger", v)
	return canvas.NewRaster(func(ancho, alto int) image.Image {
		m := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
		px := float64(alto) / float64(altoDeOnda) // píxeles por punto
		const periodo, grosor = 4, 1.1
		for x := range ancho {
			sube := math.Abs(math.Mod((float64(x)+0.5)/px, periodo)-periodo/2) / (periodo / 2) // de 0 a 1
			y := (grosor/2 + sube*(float64(altoDeOnda)-grosor)) * px
			for j := range alto {
				lejos := math.Abs(float64(j)+0.5-y) - grosor*px/2
				c := tinta
				c.A = uint8(math.Round(float64(tinta.A) * min(max(0.5-lejos, 0), 1)))
				m.SetNRGBA(x, j, c)
			}
		}
		return m
	})
}

// menu enseña las sugerencias de la palabra mal escrita que hay ahí. false si no hay ninguna.
func (r *revision) menu(en fyne.Position) bool {
	if r == nil || r.e.Entry.Disabled() {
		return false
	}
	r.ondas()
	alto, _ := r.letra()
	i := slices.IndexFunc(r.trozos, func(t trozoMalo) bool {
		return en.X >= t.x0 && en.X <= t.x1 && en.Y >= t.y && en.Y <= t.y+alto
	})
	if i < 0 {
		return false
	}
	r.sugerir(r.trozos[i])
	return true
}

// letra es lo que ocupa a lo alto la del editor, y dónde cae su línea base.
func (r *revision) letra() (alto, base float32) {
	th := r.e.Theme()
	tam, base := fyne.CurrentApp().Driver().RenderedTextSize("Hg", th.Size(theme.SizeNameText), r.e.TextStyle, th.Font(r.e.TextStyle))
	return tam.Height, base
}

// menuDelCursor es el menú de la palabra en la que está el cursor, para la tecla de menú.
func (r *revision) menuDelCursor() bool {
	if r == nil || r.e.Entry.Disabled() {
		return false
	}
	r.ondas()
	c := r.e.CursorTextOffset()
	i := slices.IndexFunc(r.trozos, func(t trozoMalo) bool { return t.falta.Desde <= c && c <= t.falta.Hasta })
	if i < 0 {
		return false
	}
	r.sugerir(r.trozos[i])
	return true
}

// sugerir abre el menú de esa palabra, colgando de ella.
func (r *revision) sugerir(t trozoMalo) {
	idioma := r.idioma
	enSegundoPlano(func() {
		salen := ortografia.Sugerencias(t.falta.Palabra, idioma)
		deVuelta(func() {
			lienzo := fyne.CurrentApp().Driver().CanvasForObject(r.e)
			if lienzo == nil || !slices.Contains(r.faltas, t.falta) {
				return // se ha seguido escribiendo
			}
			defer r.e.campo.sinSalir()()
			enfocar(lienzo, r.e)
			alto, _ := r.letra()
			r.ancla.Move(fyne.NewPos(t.x0, t.y))
			r.ancla.Resize(fyne.NewSize(t.x1-t.x0, alto))
			m := NuevoMenu(r.opciones(t.falta, idioma, salen)...)
			m.AlInicio, m.Rotulo, m.Ancla = true, t.falta.Palabra, r.ancla
			m.Mostrar(r.e)
		})
	})
}

func (r *revision) opciones(f ortografia.Falta, idioma string, salen []string) []fyne.CanvasObject {
	var son []fyne.CanvasObject
	pon := func(rotulo string, pulsar func()) {
		x := NuevoElementoMenu(rotulo, iconos.Ninguno, pulsar)
		x.Denso, x.Inerte = true, pulsar == nil
		son = append(son, x)
	}
	for _, s := range salen {
		pon(s, func() { r.cambiar(f, s) })
	}
	if len(salen) == 0 {
		pon(r.Nada, nil)
	}
	son = append(son, NuevoSeparadorMenu())
	pon(r.Anadir, func() { r.aprender(f.Palabra, idioma) })
	son = append(son, NuevoSeparadorMenu())
	atajo := func(rotulo string, s fyne.Shortcut) { pon(lang.L(rotulo), func() { r.e.TypedShortcut(s) }) }
	p := fyne.CurrentApp().Clipboard()
	atajo("Undo", &fyne.ShortcutUndo{})
	atajo("Cut", &fyne.ShortcutCut{Clipboard: p})
	atajo("Copy", &fyne.ShortcutCopy{Clipboard: p})
	atajo("Paste", &fyne.ShortcutPaste{Clipboard: p})
	atajo("Select all", &fyne.ShortcutSelectAll{})
	return son
}

func (r *revision) aprender(palabra, idioma string) {
	enSegundoPlano(func() {
		ortografia.Aprender(palabra, idioma)
		deVuelta(func() {
			r.visto = "" // todo puede haber cambiado
			r.faltas = slices.DeleteFunc(slices.Clone(r.faltas), func(f ortografia.Falta) bool { return f.Palabra == palabra })
			r.e.Refresh()
		})
	})
}

// cambiar pone la sugerencia en lugar de la palabra, como si se hubiera pegado encima.
func (r *revision) cambiar(f ortografia.Falta, por string) {
	e := r.e
	if !slices.Contains(r.faltas, f) {
		return
	}
	e.Entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome}) // suelta lo seleccionado
	e.PonerCursor(f.Desde)
	mayus := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	e.Entry.KeyDown(mayus)
	for range f.Hasta - f.Desde {
		e.Entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	}
	e.KeyUp(mayus)
	e.Entry.TypedShortcut(&fyne.ShortcutPaste{Clipboard: textoAPegar(por)})
}
