// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

/*
Lo que se hace con los textos enteros: unirlos, partirlos, enlazarlos y convertirlos en trazados
(`MasConTextos.tsx` de la web). Los enlazados son un solo texto, que sigue de uno en otro.
*/

// Lo que se hace, como lo pide el motor.
const (
	unirTextos    = "unir"
	partirTexto   = "partir"
	enlazarTextos = "enlazar"
	soltarTextos  = "soltar"
	trazarTextos  = "trazar"
	partirPorAhi  = "partir-aqui" // por el cursor, escribiendo; no es del motor
)

// loQueCabe es lo que se puede hacer con esos.
func loQueCabe(suyos []TextoPuesto) map[string]bool {
	varios, enlazables, enlazado := len(suyos) > 1, len(suyos) > 1, false
	mismaPagina := len(suyos) > 0
	for _, t := range suyos {
		mismaPagina = mismaPagina && t.Pagina == suyos[0].Pagina
		enlazables = enlazables && t.SoloMover == ""
		enlazado = enlazado || t.Cadena != ""
	}
	return map[string]bool{
		unirTextos: varios && mismaPagina, enlazarTextos: enlazables, soltarTextos: enlazado, trazarTextos: len(suyos) > 0,
		// De un solo renglón no hay por dónde, salvo escribiendo en él.
		partirTexto: len(suyos) == 1 && suyos[0].conRenglones(),
	}
}

// conRenglones dice si tiene más de uno.
func (t TextoPuesto) conRenglones() bool { return t.Alto > 1.15*t.Tamano+t.Interlineado/2 }

// menuDeTextos es el botón «Más», con lo que hay y lo que se puede.
func (p *Pantalla) menuDeTextos(cabe func() map[string]bool, hacer func(que string)) *Accion {
	var boton *Accion
	boton = enlaceBoton(p.t("ribbon.more"), "primary-text", func() {
		if p.Trabajando && p.escribe == nil {
			return
		}
		m := ui.NuevoMenu(p.puntosDeTextos(cabe(), hacer)...)
		m.Rotulo = p.t("ribbon.more")
		m.Mostrar(boton)
	})
	return boton
}

func (p *Pantalla) puntosDeTextos(cabe map[string]bool, hacer func(que string)) []fyne.CanvasObject {
	punto := func(que, clave string) fyne.CanvasObject {
		e := ui.NuevoElementoMenu(p.t(clave), iconos.Ninguno, func() { hacer(que) })
		e.Denso, e.Inerte = true, !cabe[que]
		return e
	}
	if p.escribe != nil {
		return []fyne.CanvasObject{punto(partirPorAhi, "pdf.block.splitHere")}
	}
	aviso := ui.NuevoParrafo(p.t("pdf.block.outline.hint"), tema.TextoXS, ui.Normal, "text-muted", varianteDeAhora()).A(16 * tema.Rem)
	return []fyne.CanvasObject{
		punto(unirTextos, "pdf.block.join"), punto(partirTexto, "pdf.block.split"),
		punto(enlazarTextos, "pdf.block.link"), punto(soltarTextos, "pdf.block.unlink"),
		ui.NuevoSeparadorMenu(), punto(trazarTextos, "pdf.block.outline"),
		container.New(layout.NewCustomPaddedLayout(0, tema.Espacio(1.5), tema.Espacio(2.5), tema.Espacio(2.5)), aviso),
	}
}

// losDeAntes son los textos de una página antes de un cambio, para saber luego cuáles salen de él.
type losDeAntes map[string]bool

func comoEs(t TextoPuesto) string {
	r := t.Rect
	return fmt.Sprintf("%.0f %.0f %.0f %.0f %s", r[0], r[1], r[2], r[3], t.Texto)
}

func (p *Pantalla) losDeAhora(pagina int) losDeAntes {
	out := losDeAntes{}
	for _, t := range p.bloques.de[pagina] {
		out[comoEs(t)] = true
	}
	return out
}

// nuevos son los que no estaban igual: el que sale de unir varios, o los trozos de uno.
func (a losDeAntes) nuevos(ahora []TextoPuesto) (ids []string) {
	for _, t := range ahora {
		if !a[comoEs(t)] {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// partir deja de escribir y parte lo escrito por el cursor.
func (e *escritura) partir() {
	p := e.p
	en, _ := e.editor.Seleccion()
	luego := func(bien bool) {
		// Si se ha tecleado más mientras se guardaba, sigue abierto.
		if bien && p.escribe == nil && e.de.ID != "" {
			p.cambiarTextos(elegidos{pagina: e.de.Pagina, ids: []string{e.de.ID}}, map[string]any{"hacer": partirTexto, "en": []int{en}}, nil)
		}
	}
	e.salir(func(bien bool) {
		switch {
		case !bien: // no se ha guardado: sigue abierto, y no se parte más tarde
		case p.escribe == e:
			e.cola = append(e.cola, luego) // aún se tiene que volver a leer
		default:
			luego(true)
		}
	})
}

// porElCursor dice si deja algo a cada lado.
func (e *escritura) porElCursor() map[string]bool {
	en, _ := e.editor.Seleccion()
	return map[string]bool{partirPorAhi: en > 0 && en < utf8.RuneCountInString(e.editor.Texto())}
}

// --- Los números de la cadena ------------------------------------------------------

// eslabon es uno de los enlazados: dónde empieza y dónde acaba, en el SVG, y su puesto.
type eslabon struct {
	empieza, acaba [2]float64
	// fuera es hacia dónde se sale de él por la esquina por la que empieza.
	fuera fyne.Delta
	lugar int
	// sigue es en cuál sigue el texto; -1, en ninguno.
	sigue int
}

// capaDeCadenas enseña, encima de las zonas de los textos, el número de cada uno de los
// enlazados y por dónde sigue el texto. No coge el ratón.
type capaDeCadenas struct {
	widget.BaseWidget
	h         *Hoja
	eslabones []eslabon
}

// cadenasDeLaHoja es la suya; nil si no hay textos enlazados.
func (p *Pantalla) cadenasDeLaHoja(h *Hoja) *capaDeCadenas {
	c := &capaDeCadenas{h: h}
	type sitio struct {
		cadena string
		origen int
		lugar  int
	}
	puesto := map[sitio]int{}
	for _, t := range p.bloques.de[h.pagina.Numero-1] {
		if t.Cadena == "" {
			continue
		}
		q := t.esquinas(h.pagina)
		puesto[sitio{t.Cadena, t.origenCadena(), t.Lugar}] = len(c.eslabones)
		c.eslabones = append(c.eslabones, eslabon{empieza: q[0], acaba: q[2], fuera: haciaFuera(t.Giro), lugar: t.Lugar, sigue: -1})
	}
	if len(c.eslabones) == 0 {
		return nil
	}
	for s, k := range puesto {
		if sigue, hay := puesto[sitio{s.cadena, s.origen, s.lugar + 1}]; hay {
			c.eslabones[k].sigue = sigue
		}
	}
	c.ExtendBaseWidget(c)
	return c
}

// haciaFuera es arriba y a la izquierda, como se lee.
func haciaFuera(giro float64) fyne.Delta {
	sen, cos := math.Sincos(giro * math.Pi / 180)
	return fyne.NewDelta(float32(sen-cos), float32(-sen-cos))
}

func (c *capaDeCadenas) CreateRenderer() fyne.WidgetRenderer {
	r := &cadenasRenderer{c: c}
	for _, e := range c.eslabones {
		l := canvas.NewLine(color.Transparent)
		l.StrokeWidth, l.Hidden = 1.2, e.sigue < 0
		r.lineas = append(r.lineas, l)
		r.chapas = append(r.chapas, canvas.NewRectangle(color.Transparent))
		r.numeros = append(r.numeros, ui.Texto(strconv.Itoa(e.lugar), tema.Texto2XS, ui.SemiNegrita, color.NRGBA{}))
	}
	r.Refresh()
	return r
}

type cadenasRenderer struct {
	c       *capaDeCadenas
	lineas  []*canvas.Line
	chapas  []*canvas.Rectangle
	numeros []*canvas.Text
}

func (r *cadenasRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *cadenasRenderer) Destroy()           {}

func (r *cadenasRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 3*len(r.lineas))
	for _, l := range r.lineas {
		objs = append(objs, l)
	}
	for i, x := range r.chapas {
		objs = append(objs, x, r.numeros[i])
	}
	return objs
}

func (r *cadenasRenderer) Layout(fyne.Size) {
	z := r.c.h.zoom
	en := func(q [2]float64) fyne.Position { return fyne.NewPos(float32(q[0]*z), float32(q[1]*z)) }
	alto := tema.Espacio(4)
	for i, e := range r.c.eslabones {
		if e.sigue >= 0 {
			r.lineas[i].Position1, r.lineas[i].Position2 = en(e.acaba), en(r.c.eslabones[e.sigue].empieza)
		}
		mide := ui.Medir(r.numeros[i].Text, tema.Texto2XS, ui.SemiNegrita).Width
		ancho := max(mide+2*tema.Espacio(1), alto)
		// Fuera de la esquina, para no tapar la primera letra.
		q := en(e.empieza).AddXY(0.35*alto*e.fuera.DX-ancho/2, 0.35*alto*e.fuera.DY-alto/2)
		r.chapas[i].CornerRadius = alto / 2
		r.chapas[i].Move(q)
		r.chapas[i].Resize(fyne.NewSize(ancho, alto))
		ui.ColocarTexto(r.numeros[i], tema.Texto2XS, q.X+(ancho-mide)/2, q.Y+(alto-tema.Texto2XS.Linea)/2)
	}
}

func (r *cadenasRenderer) Refresh() {
	v, a := varianteDeAhora(), r.c.h.papel.acento()
	for i := range r.lineas {
		r.lineas[i].StrokeColor = color.NRGBA{R: a.R, G: a.G, B: a.B, A: 153}
		r.chapas[i].FillColor, r.numeros[i].Color = tema.Color("primary", v), tema.Color("on-primary", v)
	}
	r.Layout(r.c.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}
