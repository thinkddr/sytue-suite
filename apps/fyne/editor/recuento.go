// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Recuento son las cifras del «Recuento de palabras» de Docus (`CifrasTexto` de
// `editor/recuento.ts`).
type Recuento struct {
	Palabras int
	// Caracteres son puntos de código, sin los saltos de párrafo.
	Caracteres            int
	CaracteresSinEspacios int
	// Parrafos son las líneas con algo que no sea blanco.
	Parrafos int
}

// LienzoConRecuento es el lienzo que sabe contar el documento y la selección: el folio
// de Docus. Es aparte de [Lienzo] porque solo Docus tiene recuento, como en la web.
type LienzoConRecuento interface {
	// Recuento son las cifras del documento —con las palabras de la barra, las de
	// [Lienzo.Estadisticas], para que barra y diálogo no se contradigan— y las de la
	// selección, o nil si no hay.
	Recuento() (documento Recuento, seleccion *Recuento)
	// PalabrasSeleccionadas son las de la selección, y si la hay. Va aparte porque la
	// barra la pide en cada repintado y contar el documento entero ahí sobraría.
	PalabrasSeleccionadas() (palabras int, hay bool)
}

// RecuentoDelTexto cuenta un texto plano con los párrafos separados por saltos de
// línea. Es `cifrasDelTexto` de la web, con sus mismos vectores
// (`packages/office/test/vectores/docus-recuento.json`): la misma selección no puede
// dar dos números según dónde se mire.
func RecuentoDelTexto(texto string) Recuento {
	var r Recuento
	for _, linea := range strings.FieldsFunc(texto, func(c rune) bool { return c == '\n' || c == '\r' }) {
		conTinta := false
		for _, c := range linea {
			if !EsBlancoJS(c) {
				r.CaracteresSinEspacios++
				conTinta = true
			}
		}
		r.Caracteres += utf8.RuneCountInString(linea)
		if conTinta {
			r.Parrafos++
			r.Palabras += len(strings.FieldsFunc(linea, EsBlancoJS))
		}
	}
	return r
}

// MinutosDeLectura es `minutosDeLectura`: a 200 palabras por minuto, hacia arriba, el
// ritmo con el que Notes dice su «x min». Sin palabras, cero.
func MinutosDeLectura(palabras int) int {
	return (max(0, palabras) + 199) / 200
}

// TextoPlanoDeDescarga es `textoPlanoDeDescarga`: una línea por párrafo, sin las vacías
// ni el blanco del final de cada una, y un salto al final. Sale del mismo texto que el
// recuento, con los mismos vectores (`docus-herramientas.json`).
func TextoPlanoDeDescarga(texto string) string {
	var lineas []string
	for l := range strings.SplitSeq(strings.ReplaceAll(strings.ReplaceAll(texto, "\r\n", "\n"), "\r", "\n"), "\n") {
		l = strings.TrimRightFunc(l, EsBlancoJS)
		if strings.TrimFunc(l, EsBlancoJS) != "" {
			lineas = append(lineas, l)
		}
	}
	if len(lineas) == 0 {
		return ""
	}
	return strings.Join(lineas, "\n") + "\n"
}

// EsBlancoJS es el `\s` de JavaScript y no `unicode.IsSpace`: el de Go toma también
// U+0085 y deja fuera U+FEFF, y con eso una misma selección contaría distinto. Es
// exportado porque «Limpiar texto» de Calcus recorta con la misma regla que la web.
func EsBlancoJS(c rune) bool {
	switch c {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return c >= 0x2000 && c <= 0x200a
}

// AtajoRecuento es Ctrl/Cmd+Mayús+C, el de Docs de Google: abre el recuento. Solo en
// Docus; en Calcus y Diapos no es suyo y se deja pasar.
func (c *Contexto) AtajoRecuento(s *desktop.CustomShortcut) bool {
	if c == nil || s == nil || s.KeyName != fyne.KeyC ||
		s.Modifier != fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift ||
		c.Tipo != Documento || c.AbrirRecuento == nil {
		return false
	}
	c.AbrirRecuento()
	return true
}

// abrirRecuento enseña el diálogo con las cifras de AHORA: es una foto, no se rehace
// mientras se lee (como en la web).
func (b *BarraEstado) abrirRecuento() {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(b)
	if lienzo == nil || b.ctx.Tipo != Documento {
		return
	}
	_, paginas, palabras := b.cifras()
	documento := Recuento{Palabras: palabras}
	var seleccion *Recuento
	if l, ok := b.ctx.Lienzo.(LienzoConRecuento); ok {
		documento, seleccion = l.Recuento()
	}
	tr := b.ctx.Traducir
	bloques := []fyne.CanvasObject{
		CuerpoRecuento(b.ctx, paginas, documento, seleccion),
		cuerpoObjetivo(b.ctx, documento.Palabras, b.Refresh),
	}
	if l, ok := b.ctx.Lienzo.(LienzoDeDocumento); ok {
		bloques = append(bloques, cuerpoLegibilidad(b.ctx, l))
	}
	d := ui.NuevoDialogo(tr("wordcount.title"), container.New(ui.Columna{Hueco: tema.Espacio(4)}, bloques...)).Con(ui.DialogoMD, nil)
	d.RotuloCerrar = tr("ui.close")
	d.Mostrar(lienzo)
}

// CuerpoRecuento es la tabla del diálogo: un dato por fila y, con selección, una
// columna para ella antes de la del documento (RecuentoDialog.tsx).
func CuerpoRecuento(ctx *Contexto, paginas int, documento Recuento, seleccion *Recuento) fyne.CanvasObject {
	tr := ctx.Traducir
	num := func(n int) string { return i18n.FormatNumber(ctx.Loc, float64(n)) }
	type fila struct {
		clave    string
		doc, sel int
		sinSel   bool
	}
	s := Recuento{}
	if seleccion != nil {
		s = *seleccion
	}
	filas := []fila{
		// Las páginas de una selección no se cuentan sin maquetarla aparte: celda vacía
		// antes que un número inventado.
		{"wordcount.pages", paginas, 0, true},
		{"wordcount.words", documento.Palabras, s.Palabras, false},
		{"wordcount.characters", documento.Caracteres, s.Caracteres, false},
		{"wordcount.charactersNoSpaces", documento.CaracteresSinEspacios, s.CaracteresSinEspacios, false},
		{"wordcount.paragraphs", documento.Parrafos, s.Parrafos, false},
		{"wordcount.readingTime", MinutosDeLectura(documento.Palabras), MinutosDeLectura(s.Palabras), false},
	}
	// La cabecera del rótulo va vacía: en la web es `sr-only`, y aquí el nombre ya lo da el
	// título del diálogo. Las cifras miden lo que su cabecera y el rótulo se queda el
	// resto, que «Caracteres sin espacios» no quepa partido entre tres.
	columnas := []ui.ColumnaTabla{{Clave: "dato"}}
	cifra := func(clave, rotulo string) ui.ColumnaTabla {
		ancho := ui.MedirVersal(rotulo, tema.TextoXS, ui.PesoCabeceraTabla) + 2*ui.MargenCelda + tema.Borde
		return ui.ColumnaTabla{Clave: clave, Rotulo: rotulo, Alineacion: ui.Fin, Ancho: max(ancho, AnchoCifraRecuento)}
	}
	if seleccion != nil {
		columnas = append(columnas, cifra("seleccion", tr("wordcount.selection")))
	}
	columnas = append(columnas, cifra("documento", tr("wordcount.document")))
	tabla := ui.NuevaTabla(columnas, func() int { return len(filas) }, func(i, col int) string {
		f := filas[i]
		switch columnas[col].Clave {
		case "dato":
			return tr(f.clave)
		case "seleccion":
			if f.sinSel {
				return ""
			}
			return num(f.sel)
		}
		return num(f.doc)
	})
	// La tabla de la suite virtualiza el cuerpo y pide de mínimo una fila: aquí son
	// cinco fijas y se ven enteras, sin desplazamiento dentro del diálogo.
	alto := ui.AltoCabeceraTabla + float32(len(filas))*ui.AltoFilaTabla() + 2*tema.Borde
	return container.New(ui.AltoFijo(alto), tabla)
}

// cuerpoObjetivo es el objetivo de palabras: se guarda según se escribe, y lo que no es un
// número lo quita, como en la web.
func cuerpoObjetivo(ctx *Contexto, palabras int, alCambiar func()) fyne.CanvasObject {
	tr := ctx.Traducir
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	barra := ui.NuevaBarraProgreso(tr("goal.title"), 0)
	falta := ui.NuevoRotulo("", tema.TextoSM, ui.Normal, "text-muted")
	progreso := container.New(ui.Columna{Hueco: tema.Espacio(2)}, barra, falta)
	col := container.New(ui.Columna{Hueco: tema.Espacio(2)})
	pintar := func(objetivo int) {
		if objetivo == 0 {
			progreso.Hide()
			col.Refresh()
			return
		}
		barra.Fraccion = float64(palabras) / float64(objetivo)
		falta.Texto = tr("goal.reached")
		if palabras < objetivo {
			falta.Texto = tr("goal.left", i18n.Vars{"n": i18n.FormatNumber(ctx.Loc, float64(objetivo-palabras))})
		}
		progreso.Show()
		progreso.Refresh()
		col.Refresh()
	}
	objetivo := ObjetivoDe(ctx.Documento)
	campo := ui.NuevaEntrada("")
	campo.Rotulo = tr("goal.title")
	if objetivo > 0 {
		campo.PonerTexto(strconv.Itoa(objetivo))
	}
	campo.AlCambiar(func(texto string) {
		n, err := strconv.Atoi(strings.TrimSpace(texto))
		if err != nil || n < 0 || n > ObjetivoMaximo {
			n = 0
		}
		FijarObjetivo(ctx.Documento, n)
		pintar(n)
		alCambiar()
	})
	col.Objects = []fyne.CanvasObject{
		container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(tr("goal.title"), tema.TextoSM, ui.Medio, "text"), campo,
			ui.NuevoParrafo(tr("goal.hint"), tema.TextoXS, ui.Normal, "text-muted", v)),
		progreso,
	}
	pintar(objetivo)
	return col
}

var clavesDeBanda = map[string]string{
	"muyFacil": "readability.veryEasy", "facil": "readability.easy", "normal": "readability.normal",
	"dificil": "readability.hard", "muyDificil": "readability.veryHard",
}

// cuerpoLegibilidad es lo fácil que se lee el texto, con las palabras por frase.
func cuerpoLegibilidad(ctx *Contexto, l LienzoDeDocumento) fyne.CanvasObject {
	texto, idioma := l.CuerpoDeTexto()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	col := container.New(ui.Columna{Hueco: tema.Espacio(1)},
		ui.NuevoRotulo(ctx.Traducir("readability.title"), tema.TextoSM, ui.SemiNegrita, "text"))
	r, ok := LegibilidadDe(texto, language.Make(string(idioma)))
	if !ok {
		col.Add(ui.NuevoParrafo(ctx.Traducir("readability.none"), tema.TextoSM, ui.Normal, "text-muted", v))
		return col
	}
	num := func(n float64) string { return i18n.FormatNumber(ctx.Loc, n) }
	col.Add(ui.NuevoParrafo(ctx.Traducir(clavesDeBanda[r.Banda]), tema.TextoSM, ui.Normal, "text", v))
	col.Add(ui.NuevoParrafo(num(float64(r.Indice))+"/100 · "+
		ctx.Traducir("readability.sentence", i18n.Vars{"n": num(r.PalabrasPorFrase)}), tema.TextoSM, ui.Normal, "text-muted", v))
	return col
}

// AnchoCifraRecuento es el mínimo de una columna de cifras: un número de siete cifras
// con sus separadores y el `px-3` de cada lado.
const AnchoCifraRecuento float32 = 96
