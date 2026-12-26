// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/xml"
	"math"
	"strconv"
	"strings"
	"unicode"

	"fyne.io/fyne/v2"
)

/*
SELECCIONAR TEXTO sobre una página que aquí es un dibujo, para resaltarlo, subrayarlo,
tacharlo o corregirlo (`marcarSeleccion` de `PdfApp.tsx`).

En la web el texto de la página es TEXTO del DOM y lo selecciona el navegador. Aquí la página
llega rasterizada y no hay nada que seleccionar, así que se hace lo que hace el navegador con
la MISMA fuente de verdad: se pide el SVG de esa página —el mismo que pinta la web— y se lee
su capa de texto (pdfsvgseleccion.go del motor), con un `<text>` por renglón y un `<tspan>`
por palabra. Cada uno trae su sitio, su cuerpo y su `textLength`: lo que ocupa en la página.

El orden de la selección es el de la capa, que es el del texto extraído: el mismo que sigue la
selección del navegador sobre el DOM.

Lo que NO es igual, y por qué:

  - ponytail: dentro de una palabra el avance se reparte a partes iguales por carácter: una
    selección que empieza a media palabra puede caer medio carácter antes o después. Se
    releva si el motor manda el avance por glifo.
  - ponytail: el alto de la caja es el de Arial (sube 0,905 y baja 0,212 em), no el de la
    letra que use el navegador. Lo que cambia es el alto del resaltado, no qué texto queda
    marcado.
  - ponytail: sin selección con el teclado (Mayúsculas + flechas). La web la tiene porque
    el navegador la da; aquí haría falta un cursor sobre el dibujo. Se releva con él.
*/

// Lo que sube y baja la caja de un carácter sobre la línea base, en em (Arial).
const (
	subeLetra = 0.905
	bajaLetra = 0.212
)

// TramoTexto es una palabra de la página, un `<tspan>` de su capa de texto.
type TramoTexto struct {
	// M es su matriz: del espacio del texto (x a lo largo de la línea base, y hacia abajo)
	// al SVG.
	M [6]float64
	// Tam es el cuerpo de la letra y Largo lo que mide el tramo, en el espacio del texto.
	Tam, Largo float64
	Runas      []rune
	// Renglon es el suyo, contando los de la página.
	Renglon int
	// Reves: se lee de derecha a izquierda, así que la primera letra es la de la derecha.
	Reves bool
}

// TramosDelSVG saca las palabras de la capa de texto de una página: el último grupo con clase,
// que va encima de todo lo que se ve.
func TramosDelSVG(svg string) []TramoTexto {
	i := strings.LastIndex(svg, `<g class="`)
	if i < 0 {
		return nil
	}
	var out []TramoTexto
	var pagina, renglon [6]float64
	var t TramoTexto
	cuerpo, y, renglones, palabra := 0.0, 0.0, 0, false
	x := xml.NewDecoder(strings.NewReader(svg[i:]))
	for {
		tok, err := x.Token()
		if err != nil {
			return out // el </svg>, que se abrió antes
		}
		switch e := tok.(type) {
		case xml.StartElement:
			a := map[string]string{}
			for _, v := range e.Attr {
				a[v.Name.Local] = v.Value
			}
			switch e.Name.Local {
			case "g":
				pagina = matrizDe(a["transform"])
			case "text":
				renglones++
				renglon, y, cuerpo = porMatriz(matrizDe(a["transform"]), pagina), 0, numero(a["font-size"])
			case "tspan":
				if v, hay := a["y"]; hay { // y sigue así en las que vienen detrás
					y = numero(v)
				}
				t = TramoTexto{M: porMatriz([6]float64{1, 0, 0, 1, numero(a["x"]), y}, renglon), Tam: cuerpo, Largo: numero(a["textLength"]), Renglon: renglones}
				if v, hay := a["font-size"]; hay {
					t.Tam = numero(v)
				}
				palabra = true
			}
		case xml.CharData:
			if !palabra {
				continue
			}
			palabra = false
			t.Runas = []rune(string(e))
			t.Reves = strings.ContainsFunc(string(e), deDerechaAIzquierda)
			if t.Largo <= 0 {
				// ponytail: una que no avanza no lleva `textLength`; medio em por carácter es
				// el ancho medio de una letra latina.
				t.Largo = 0.5 * t.Tam * float64(len(t.Runas))
			}
			out = append(out, t)
		}
	}
}

// deDerechaAIzquierda: es una letra de las escrituras que se leen así.
func deDerechaAIzquierda(r rune) bool {
	return unicode.IsLetter(r) && unicode.In(r, unicode.Arabic, unicode.Hebrew, unicode.Syriac, unicode.Thaana, unicode.Nko)
}

func numero(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// matrizDe lee un `matrix(a b c d e f)`.
func matrizDe(s string) (m [6]float64) {
	for i, v := range strings.Fields(strings.TrimSuffix(strings.TrimPrefix(s, "matrix("), ")")) {
		if i < len(m) {
			m[i] = numero(v)
		}
	}
	return m
}

// porMatriz aplica a y después b.
func porMatriz(a, b [6]float64) [6]float64 {
	return [6]float64{
		a[0]*b[0] + a[1]*b[2], a[0]*b[1] + a[1]*b[3],
		a[2]*b[0] + a[3]*b[2], a[2]*b[1] + a[3]*b[3],
		a[4]*b[0] + a[5]*b[2] + b[4], a[4]*b[1] + a[5]*b[3] + b[5],
	}
}

// hueco es dónde cae, a lo largo del tramo, el hueco `car` entre sus caracteres.
func (t TramoTexto) hueco(car float64) float64 {
	u := t.Largo * car / float64(len(t.Runas))
	if t.Reves {
		return t.Largo - u
	}
	return u
}

// aSVG lleva un punto del espacio del texto al SVG.
func (t TramoTexto) aSVG(u, v float64) (float64, float64) {
	return t.M[0]*u + t.M[2]*v + t.M[4], t.M[1]*u + t.M[3]*v + t.M[5]
}

// aTexto es la inversa: del SVG al espacio del texto. Una matriz degenerada no tiene
// vuelta y deja el punto en el origen del tramo.
func (t TramoTexto) aTexto(x, y float64) (float64, float64) {
	det := t.M[0]*t.M[3] - t.M[2]*t.M[1]
	if det == 0 {
		return 0, 0
	}
	dx, dy := x-t.M[4], y-t.M[5]
	return (t.M[3]*dx - t.M[2]*dy) / det, (-t.M[1]*dx + t.M[0]*dy) / det
}

// caja es lo que ocupan en el SVG los caracteres [desde, hasta) del tramo.
func (t TramoTexto) caja(desde, hasta int) CajaSVG {
	u0, u1 := t.hueco(float64(desde)), t.hueco(float64(hasta))
	v0, v1 := -subeLetra*t.Tam, bajaLetra*t.Tam
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, q := range [4][2]float64{{u0, v0}, {u1, v0}, {u1, v1}, {u0, v1}} {
		x, y := t.aSVG(q[0], q[1])
		minX, minY, maxX, maxY = math.Min(minX, x), math.Min(minY, y), math.Max(maxX, x), math.Max(maxY, y)
	}
	return CajaSVG{X: minX, Y: minY, Ancho: maxX - minX, Alto: maxY - minY}
}

// cursor es una posición en el texto de la página: el tramo y el hueco entre caracteres.
type cursor struct{ tramo, car int }

func (a cursor) antes(b cursor) bool {
	return a.tramo < b.tramo || (a.tramo == b.tramo && a.car < b.car)
}

// cursorEn es el hueco de texto más cercano a un punto del SVG: el tramo cuya caja cae
// más cerca y, dentro, el hueco entre caracteres más cercano.
func cursorEn(tramos []TramoTexto, x, y float64) (cursor, bool) {
	i, pos, ok := enTramo(tramos, x, y)
	if !ok {
		return cursor{}, false
	}
	return cursor{tramo: i, car: min(max(int(math.Round(pos)), 0), len(tramos[i].Runas))}, true
}

// enTramo es el tramo más cercano a un punto del SVG y dónde cae dentro, en caracteres
// (2,4 es a media distancia entre el tercero y el cuarto).
func enTramo(tramos []TramoTexto, x, y float64) (int, float64, bool) {
	mejor, pos, dist := 0, 0.0, math.Inf(1)
	for i, t := range tramos {
		u, v := t.aTexto(x, y)
		cu := math.Max(0, math.Min(u, t.Largo))
		cv := math.Max(-subeLetra*t.Tam, math.Min(v, bajaLetra*t.Tam))
		px, py := t.aSVG(cu, cv)
		if d := math.Hypot(px-x, py-y); d < dist {
			if t.Reves {
				cu = t.Largo - cu
			}
			mejor, pos, dist = i, cu/t.Largo*float64(len(t.Runas)), d
		}
	}
	return mejor, pos, !math.IsInf(dist, 1)
}

// PalabraEn es lo que selecciona un doble clic en ese punto: la palabra (o el hueco, o
// el signo) bajo el puntero, aunque esté en varios tramos porque cambie de cuerpo; con
// `linea`, el triple clic: el renglón entero. Lo devuelve como los dos puntos de un arrastre
// que la selecciona.
func PalabraEn(tramos []TramoTexto, x, y float64, linea bool) (desde, hasta [2]float64, ok bool) {
	i, pos, ok := enTramo(tramos, x, y)
	if !ok || len(tramos[i].Runas) == 0 {
		return desde, hasta, false
	}
	k := min(max(int(pos), 0), len(tramos[i].Runas)-1)
	clase := claseDeLetra(tramos[i].Runas[k])
	sigue := func(c cursor) bool {
		return c.tramo >= 0 && c.tramo < len(tramos) && tramos[c.tramo].Renglon == tramos[i].Renglon &&
			(linea || claseDeLetra(tramos[c.tramo].Runas[c.car]) == clase)
	}
	ini, fin := cursor{i, k}, cursor{i, k}
	for {
		c := cursor{ini.tramo, ini.car - 1}
		if c.car < 0 && c.tramo > 0 {
			c = cursor{c.tramo - 1, len(tramos[c.tramo-1].Runas) - 1}
		}
		if c.car < 0 || !sigue(c) {
			break
		}
		ini = c
	}
	for {
		c := cursor{fin.tramo, fin.car + 1}
		if c.car >= len(tramos[c.tramo].Runas) {
			c = cursor{c.tramo + 1, 0}
		}
		if !sigue(c) {
			break
		}
		fin = c
	}
	return tramos[ini.tramo].puntoDelHueco(ini.car), tramos[fin.tramo].puntoDelHueco(fin.car + 1), true
}

// claseDeLetra junta lo que un doble clic toma de una vez: letras y cifras, espacios, y
// cada signo suelto.
func claseDeLetra(r rune) int {
	switch {
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return 1
	case unicode.IsSpace(r):
		return 2
	}
	return 3 + int(r)
}

// puntoDelHueco es el punto del SVG del hueco `car` del tramo, a media altura de la
// letra: [cursorEn] lo vuelve a dar como ese mismo hueco.
func (t TramoTexto) puntoDelHueco(car int) [2]float64 {
	x, y := t.aSVG(t.hueco(float64(car)), -0.3*t.Tam)
	return [2]float64{x, y}
}

// trozosSeleccion llama a `f` con cada tramo tocado entre dos puntos del SVG y los
// caracteres [ini, fin) que caen dentro, en el orden del documento.
func trozosSeleccion(tramos []TramoTexto, desde, hasta [2]float64, f func(i, ini, fin int)) {
	a, ok1 := cursorEn(tramos, desde[0], desde[1])
	b, ok2 := cursorEn(tramos, hasta[0], hasta[1])
	if !ok1 || !ok2 || a == b {
		return
	}
	if b.antes(a) {
		a, b = b, a
	}
	for i := a.tramo; i <= b.tramo; i++ {
		ini, fin := 0, len(tramos[i].Runas)
		if i == a.tramo {
			ini = a.car
		}
		if i == b.tramo {
			fin = b.car
		}
		if fin > ini {
			f(i, ini, fin)
		}
	}
}

// Seleccion son los trozos de texto entre dos puntos del SVG, en cajas del SVG: una por
// renglón, si va derecho y seguido, y si no, una por palabra (`cuadrosDeSeleccion` en la web).
func Seleccion(tramos []TramoTexto, desde, hasta [2]float64) []CajaSVG {
	var out []CajaSVG
	ant := -1
	trozosSeleccion(tramos, desde, hasta, func(i, ini, fin int) {
		c := tramos[i].caja(ini, fin)
		if ant >= 0 && tramos[ant].Renglon == tramos[i].Renglon && tramos[i].derecho() && out[len(out)-1].cerca(c, tramos[i].Tam) {
			out[len(out)-1] = out[len(out)-1].con(c)
		} else {
			out = append(out, c)
		}
		ant = i
	})
	return out
}

// derecho: su línea base va a lo largo de un lado de la página.
func (t TramoTexto) derecho() bool {
	return math.Abs(t.M[0]) < 1e-3 || math.Abs(t.M[1]) < 1e-3
}

// cerca dice si entre las dos cajas no caben `hueco` puntos.
func (a CajaSVG) cerca(b CajaSVG, hueco float64) bool {
	return b.X-(a.X+a.Ancho) < hueco && a.X-(b.X+b.Ancho) < hueco && b.Y-(a.Y+a.Alto) < hueco && a.Y-(b.Y+b.Alto) < hueco
}

// con es la caja que las cubre a las dos.
func (a CajaSVG) con(b CajaSVG) CajaSVG {
	x, y := math.Min(a.X, b.X), math.Min(a.Y, b.Y)
	return CajaSVG{X: x, Y: y, Ancho: math.Max(a.X+a.Ancho, b.X+b.Ancho) - x, Alto: math.Max(a.Y+a.Alto, b.Y+b.Alto) - y}
}

// TextoSeleccionado es lo que copia Ctrl+C de esa misma selección: los caracteres de cada
// tramo, que ya traen sus espacios, y un salto entre renglones.
func TextoSeleccionado(tramos []TramoTexto, desde, hasta [2]float64) string {
	var b strings.Builder
	ant := -1
	trozosSeleccion(tramos, desde, hasta, func(i, ini, fin int) {
		if ant >= 0 && tramos[ant].Renglon != tramos[i].Renglon {
			b.WriteByte('\n')
		}
		b.WriteString(string(tramos[i].Runas[ini:fin]))
		ant = i
	})
	return b.String()
}

// pedirTramos trae, una vez por página y documento, el SVG de la página `n` y se queda
// con sus tramos de texto.
func (p *Pantalla) pedirTramos(n int) {
	doc := p.doc
	if doc == nil || p.tramos[n] != nil || p.pidiendoTramos[n] {
		return
	}
	if p.tramos == nil {
		p.tramos, p.pidiendoTramos = map[int][]TramoTexto{}, map[int]bool{}
	}
	p.pidiendoTramos[n] = true
	// Lo que llegue después de cambiar el documento es texto de la versión anterior.
	version := p.versionTramos
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		svg, err := doc.SVG(ctx, n)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc || p.versionTramos != version {
				return
			}
			delete(p.pidiendoTramos, n)
			if err == nil {
				// Una página sin texto (un escaneo) se apunta vacía y no nil: no se vuelve
				// a pedir.
				p.tramos[n] = append([]TramoTexto{}, TramosDelSVG(svg)...)
			}
		})
	}()
}

// seleccionar es la selección mientras se arrastra con una de las de marcar texto,
// y su anotación al soltar (`marcarSeleccion`). Con la mano se queda puesta para
// copiarla ([Pantalla.copiarSeleccion]); el SVG de la página se pide al primer arrastre,
// no al pasar por ella, porque casi nadie selecciona.
func (p *Pantalla) seleccionar(h *Hoja, g Gesto, fin bool) {
	if g.Clics > 1 {
		// ponytail: si el texto de la página no ha llegado, el doble clic se pierde (lo
		// pide para el siguiente).
		tramos, hay := p.tramos[h.Numero()]
		if !hay {
			p.pedirTramos(h.Numero())
			return
		}
		if g.Desde, g.Hasta, hay = PalabraEn(tramos, g.Desde[0], g.Desde[1], g.Clics > 2); !hay {
			return
		}
	}
	mano := h.Herramienta() == Mano
	if mano {
		// Una sola selección en todo el documento, como la del navegador: la nueva quita
		// la anterior, y un clic sin arrastrar solo quita, sin ir a por el texto.
		// ponytail: no pasa de una hoja a otra; la del navegador sí.
		p.copiable = ""
		for _, o := range p.hojas {
			if (o != h || g.Desde == g.Hasta) && len(o.seleccion) > 0 {
				o.PonerSeleccion(nil)
			}
		}
		if g.Desde == g.Hasta {
			return
		}
	}
	n := h.Numero()
	tramos, hay := p.tramos[n]
	if !hay {
		p.pedirTramos(n)
		return
	}
	if h.Herramienta() == Insertar {
		if fin {
			p.insertarTexto(h, tramos, g.Hasta)
		}
		return
	}
	cajas := Seleccion(tramos, g.Desde, g.Hasta)
	if mano {
		h.PonerSeleccion(cajas)
		if fin {
			p.copiable = TextoSeleccionado(tramos, g.Desde, g.Hasta)
		}
		return
	}
	if !fin {
		h.PonerSeleccion(cajas)
		return
	}
	h.PonerSeleccion(nil)
	if len(cajas) == 0 {
		return
	}
	pag := h.pagina
	cuadros := make([]Rect, len(cajas))
	for i, c := range cajas {
		ax, ay := APDF(pag, c.X, c.Y)
		bx, by := APDF(pag, c.X+c.Ancho, c.Y+c.Alto)
		cuadros[i] = Rect{math.Min(ax, bx), math.Min(ay, by), math.Max(ax, bx), math.Max(ay, by)}
	}
	a := p.marcaDe(h)
	a.Cuadros = cuadros
	if h.Herramienta() == Reemplazar {
		p.preguntar(p.t("pdf.prompt.replaceText"), "", true, func(texto string) {
			a.Texto = texto
			p.comentar([]AnotacionNueva{a})
		})
		return
	}
	p.comentar([]AnotacionNueva{a})
}

// marcaDeTexto es `MARCA_DE_TEXTO`: las herramientas que marcan texto y la anotación que
// ponen.
var marcaDeTexto = map[Herramienta]string{
	Resaltar: "resaltado", Subrayar: "subrayado", Ondular: "ondulado", Tachar: "tachado",
	Reemplazar: "sustitucion", Insertar: "insercion",
}

// marcaDe es la marca de texto de la herramienta en la mano, a la tinta de la cinta.
func (p *Pantalla) marcaDe(h *Hoja) AnotacionNueva {
	hex, _ := p.tintaElegida()
	a := AnotacionNueva{
		Pagina: h.pagina.Numero - 1, Tipo: marcaDeTexto[h.Herramienta()],
		Color: ColorARGB(hex), Opacidad: 1, Grosor: float64(p.barra.trazo().grosor),
	}
	if a.Tipo == "resaltado" {
		a.Opacidad = 0.4
	}
	return a
}

// huecoDeTexto es a dónde apunta una inserción: el pie del hueco entre letras más cercano,
// o el propio punto si no hay texto a menos de un renglón.
func huecoDeTexto(tramos []TramoTexto, en [2]float64) [2]float64 {
	c, ok := cursorEn(tramos, en[0], en[1])
	if !ok {
		return en
	}
	t := tramos[c.tramo]
	if u, v := t.aTexto(en[0], en[1]); v < -(1+subeLetra)*t.Tam || v > (1+bajaLetra)*t.Tam || u < -t.Tam || u > t.Largo+t.Tam {
		return en
	}
	x, y := t.aSVG(t.Largo*float64(c.car)/float64(len(t.Runas)), bajaLetra*t.Tam)
	return [2]float64{x, y}
}

// insertarTexto pregunta qué falta ahí y lo deja puesto.
func (p *Pantalla) insertarTexto(h *Hoja, tramos []TramoTexto, en [2]float64) {
	q := huecoDeTexto(tramos, en)
	a := p.marcaDe(h)
	a.Puntos = make([][2]float64, 1)
	a.Puntos[0][0], a.Puntos[0][1] = APDF(h.pagina, q[0], q[1])
	p.preguntar(p.t("pdf.prompt.insertText"), "", true, func(texto string) {
		a.Texto = texto
		p.comentar([]AnotacionNueva{a})
	})
}
