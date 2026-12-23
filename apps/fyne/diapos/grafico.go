// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"fmt"
	"math"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/editor/figuras"
)

// # La escena de un gráfico de diapositiva
//
// Es `slides/grafico.ts` de la web: las marcas —rectángulos, trazos, círculos, líneas y
// textos— ya colocadas en los px de su caja, con la lectura de la rejilla y la escala
// «bonita» de `editor/figuras`. Las dos cumplen los mismos vectores
// (`test/vectores/diapos-funciones.json`). El ancho de los textos se ESTIMA (anchoLetra):
// medirlos de verdad daría una leyenda distinta en el navegador y aquí.

var (
	seriesGrafico = figuras.Series
	marcasBonitas = figuras.Marcas
	numeroGrafico = figuras.Numero
)

const (
	apagadoGrafico = figuras.Apagado
	ejeGrafico     = figuras.Eje
	reticulaGraf   = figuras.Reticula
	papelGrafico   = "#FFFFFF"
	// tintaGrafico es la del tema (`currentColor`): el título y los valores se leen igual
	// sobre un fondo oscuro.
	tintaGrafico = "currentColor"

	// anchoLetra es lo que ocupa una letra, en partes de su cuerpo.
	anchoLetra       = 0.55
	tituloGraficoMax = 120
)

// varianteDe es el tipo al que pertenece cada variante.
var varianteDe = map[string]string{"barh": "bar", "area": "line", "doughnut": "pie"}

// ClaseGrafico es qué gráfico es: su variante si casa con su tipo; si no, el tipo.
func ClaseGrafico(g *Grafico) string {
	if t, ok := varianteDe[g.Variante]; ok && t == g.Tipo {
		return g.Variante
	}
	return g.Tipo
}

// datosGrafico son los rótulos y las series de la rejilla entera.
func datosGrafico(g *Grafico) ([]string, []figuras.Serie) { return figuras.Datos(g.Rejilla) }

// ColorDeSerie es el color de la serie o porción `k`: el elegido o el de su puesto.
func ColorDeSerie(g *Grafico, k int) string {
	if k < len(g.Colores) && reHex.MatchString(g.Colores[k]) {
		return g.Colores[k]
	}
	return seriesGrafico[k%len(seriesGrafico)]
}

// tituloDeGrafico es el título en una línea, o "" si no lleva.
func tituloDeGrafico(g *Grafico) string {
	r := []rune(strings.Join(strings.Fields(g.Titulo), " "))
	return string(r[:min(len(r), tituloGraficoMax)])
}

// marca es una marca de la escena: `ChartMark`. K dice cuál es y qué campos usa.
type marca struct {
	K              string // rect, path, circle, line o text
	X, Y, W, H     float64
	X1, X2, Y1, Y2 float64
	R              float64
	D              string
	Relleno, Trazo string
	Grosor         float64
	Opacidad       float64 // 0 = opaca
	Redondo        bool
	Texto          string
	Tam            float64
	Ancla          figuras.Ancla
	// Titulo es el rótulo de la marca para quien lee con lector: «Enero — Norte: 10».
	Titulo string
}

// escenaGrafico son las marcas de un gráfico. Vacia = no hay datos que pintar, y el lienzo
// enseña `slides.chart.noData`.
type escenaGrafico struct {
	marcas []marca
	vacia  bool
	letra  float64
}

// margenes es el hueco del dibujo dentro de la caja de w×h px.
type margenes struct{ l, r, t, b, w, h float64 }

func (m margenes) ancho() float64 { return max(1, m.w-m.l-m.r) }
func (m margenes) alto() float64  { return max(1, m.h-m.t-m.b) }

type porcion struct {
	nombre, color string
	valor         float64
}

func cortar(t string, n int) string {
	r := []rune(t)
	if len(r) <= n {
		return t
	}
	return string(r[:n-1]) + "…"
}

// escenaDeGrafico es la escena de un gráfico en una caja de vw×vh px.
func escenaDeGrafico(g *Grafico, vw, vh float64) escenaGrafico {
	clase, redondo := ClaseGrafico(g), g.Tipo == "pie"
	rotulos, series := datosGrafico(g)
	s := escenaGrafico{letra: max(7, min(11, vh*0.06))}
	var partes []porcion
	if redondo && len(series) > 0 {
		for i, r := range rotulos {
			if i < len(series[0].Valores) && series[0].Valores[i] > 0 {
				partes = append(partes, porcion{r, ColorDeSerie(g, i), series[0].Valores[i]})
			}
		}
	}
	if len(rotulos) == 0 || len(series) == 0 || (redondo && len(partes) == 0) {
		s.vacia = true
		return s
	}
	series = series[:min(len(series), len(seriesGrafico))]
	m := margenes{l: min(38, vw*0.16), r: 6, t: 8, b: min(20, vh*0.14), w: vw, h: vh}
	switch {
	case redondo:
		m.l, m.b = 6, 6
	case clase == "barh":
		m.l = min(64, vw*0.24)
	}
	if titulo := tituloDeGrafico(g); titulo != "" {
		cuerpo := r2(s.letra * 1.35)
		cabe := max(4, int(math.Floor((vw-12)/(cuerpo*anchoLetra))))
		s.texto(vw/2, r2(4+cuerpo), cortar(titulo, cabe), cuerpo, tintaGrafico, figuras.AnclaMedio)
		m.t += cuerpo + 6
	}
	if g.Leyenda == "bottom" || g.Leyenda == "right" {
		items := partes
		if !redondo {
			items = make([]porcion, len(series))
			for k, x := range series {
				items[k] = porcion{nombre: x.Nombre, color: ColorDeSerie(g, k)}
			}
		}
		s.leyenda(g.Leyenda == "right", items, &m)
	}
	switch {
	case redondo:
		s.circular(g, partes, clase == "doughnut", m)
	case clase == "barh":
		s.barrasTumbadas(g, rotulos, series, m)
	default:
		s.cartesiano(g, clase, rotulos, series, m)
	}
	return s
}

func (s *escenaGrafico) poner(m marca) { s.marcas = append(s.marcas, m) }

func (s *escenaGrafico) texto(x, y float64, t string, tam float64, color string, a figuras.Ancla) {
	s.poner(marca{K: "text", X: r2(x), Y: y, Texto: t, Tam: tam, Relleno: color, Ancla: a})
}

func (s *escenaGrafico) linea(x1, x2, y1, y2 float64, color string) {
	s.poner(marca{K: "line", X1: x1, X2: x2, Y1: y1, Y2: y2, Trazo: color})
}

// leyenda pone la leyenda y le quita su sitio al dibujo.
func (s *escenaGrafico) leyenda(derecha bool, items []porcion, m *margenes) {
	muestra, fila := r2(s.letra*0.8), r2(s.letra*1.5)
	rotulo := func(n string) string { return cortar(n, 16) }
	ancho := func(n string) float64 {
		return muestra + 4 + float64(len([]rune(rotulo(n))))*s.letra*anchoLetra
	}
	poner := func(it porcion, x, y float64) {
		s.poner(marca{K: "rect", X: r2(x), Y: r2(y - muestra), W: muestra, H: muestra, Relleno: it.color})
		s.texto(x+muestra+4, r2(y-muestra*0.1), rotulo(it.nombre), s.letra, apagadoGrafico, figuras.AnclaInicio)
	}
	if derecha {
		mayor := 0.0
		for _, it := range items {
			mayor = max(mayor, ancho(it.nombre))
		}
		w := min(m.w*0.35, mayor+8)
		vistos := items[:min(len(items), max(1, int(math.Floor((m.h-m.t-4)/fila))))]
		y0 := m.t + (m.h-m.t-float64(len(vistos))*fila)/2
		for i, it := range vistos {
			poner(it, m.w-w, y0+float64(i+1)*fila-(fila-muestra)/2)
		}
		m.r += w + 2
		return
	}
	// Debajo: en las filas que hagan falta (dos como mucho), cada una centrada.
	filas := [][]porcion{nil}
	x := 0.0
	for _, it := range items {
		w := ancho(it.nombre) + 12
		if x > 0 && x+w > m.w-12 {
			if len(filas) == 2 {
				break
			}
			filas = append(filas, nil)
			x = 0
		}
		filas[len(filas)-1] = append(filas[len(filas)-1], it)
		x += w
	}
	for i, f := range filas {
		total := 0.0
		for _, it := range f {
			total += ancho(it.nombre) + 12
		}
		px := (m.w - (total - 12)) / 2
		y := m.h - 4 - float64(len(filas)-1-i)*fila
		for _, it := range f {
			poner(it, px, y)
			px += ancho(it.nombre) + 12
		}
	}
	m.b += float64(len(filas))*fila + 2
}

// extremosDe son el menor y el mayor valor de las series; con `cero`, el cero cuenta.
func extremosDe(series []figuras.Serie, cero bool) (lo, hi float64) {
	if !cero {
		lo, hi = 0, 1
	}
	primero := !cero
	for _, s := range series {
		for _, v := range s.Valores {
			if primero {
				lo, hi, primero = v, v, false
			}
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	return lo, hi
}

func rangoDe(e figuras.Escala) float64 {
	if e.Max == e.Min {
		return 1
	}
	return e.Max - e.Min
}

func tituloDeMarca(rotulos []string, i int, s figuras.Serie, v float64) string {
	r := ""
	if i < len(rotulos) {
		r = rotulos[i]
	}
	return r + " — " + s.Nombre + ": " + numeroGrafico(v)
}

// cartesiano son las columnas, las líneas y las áreas: el eje de valores, a la izquierda.
func (s *escenaGrafico) cartesiano(g *Grafico, clase string, rotulos []string, series []figuras.Serie, m margenes) {
	if cierto(g.Etiquetas) {
		m.t += s.letra // la de la más alta no se mete en el título
	}
	w, h := m.ancho(), m.alto()
	// Con barras o áreas el eje incluye el cero: truncarlo exagera las diferencias.
	conCero := clase != "line"
	esc := marcasBonitas(extremosDe(series, conCero))
	yDe := func(v float64) float64 { return m.t + (esc.Max-v)/rangoDe(esc)*h }
	n := max(1, len(rotulos))
	hueco := w / float64(n)
	xDe := func(i int) float64 { return m.l + hueco*(float64(i)+0.5) }
	paso := int(math.Ceil(float64(n) / max(1, math.Floor(w/(s.letra*4)))))
	for _, v := range esc.Marcas {
		y := r2(yDe(v))
		s.linea(m.l, m.w-m.r, y, y, reticulaGraf)
		s.poner(marca{
			K: "text", X: m.l - 3, Y: r2(y + s.letra*0.32), Texto: numeroGrafico(v), Tam: s.letra,
			Relleno: apagadoGrafico, Ancla: figuras.AnclaFin,
		})
	}
	valores := escenaGrafico{letra: s.letra}
	valor := func(x, y, v float64) {
		if cierto(g.Etiquetas) {
			valores.texto(x, r2(y), numeroGrafico(v), r2(s.letra*0.9), tintaGrafico, figuras.AnclaMedio)
		}
	}
	if clase == "bar" {
		s.columnas(g, rotulos, series, m, hueco, yDe, valor)
	} else {
		s.lineas(g, series, clase == "area", xDe, yDe, valor)
	}
	base := r2(m.t + h)
	if conCero {
		base = r2(yDe(0))
	}
	s.linea(m.l, m.w-m.r, base, base, ejeGrafico)
	// Los rótulos de categoría van bajo el dibujo, a media altura de su franja.
	franja := min(20, m.h*0.14)
	for i, r := range rotulos {
		if i%paso == 0 && r != "" {
			s.texto(xDe(i), r2(m.t+h+franja/2+s.letra*0.3), cortar(r, 8), s.letra, apagadoGrafico, figuras.AnclaMedio)
		}
	}
	s.marcas = append(s.marcas, valores.marcas...)
}

func (s *escenaGrafico) columnas(g *Grafico, rotulos []string, series []figuras.Serie, m margenes, hueco float64,
	yDe func(float64) float64, valor func(x, y, v float64),
) {
	grupo := hueco * 0.72
	bw := grupo / float64(max(1, len(series)))
	y0 := yDe(0)
	for k, serie := range series {
		for i, v := range serie.Valores {
			yv := yDe(v)
			x := m.l + float64(i)*hueco + (hueco-grupo)/2 + float64(k)*bw + 1
			s.poner(marca{
				K: "rect", X: r2(x), Y: r2(min(yv, y0)), W: r2(max(1, bw-2)), H: r2(math.Abs(yv - y0)),
				Relleno: ColorDeSerie(g, k), Titulo: tituloDeMarca(rotulos, i, serie, v),
			})
			y := yv + s.letra
			if v >= 0 {
				y = min(yv, y0) - 2
			}
			valor(x+max(1, bw-2)/2, y, v)
		}
	}
}

func (s *escenaGrafico) lineas(g *Grafico, series []figuras.Serie, area bool,
	xDe func(int) float64, yDe func(float64) float64, valor func(x, y, v float64),
) {
	for k, serie := range series {
		var d strings.Builder
		for i, v := range serie.Valores {
			orden := "L"
			if i == 0 {
				orden = "M"
			}
			d.WriteString(orden + n2(r2(xDe(i))) + " " + n2(r2(yDe(v))))
		}
		if area {
			cero := n2(r2(yDe(0)))
			s.poner(marca{
				K:       "path",
				D:       d.String() + "L" + n2(r2(xDe(len(serie.Valores)-1))) + " " + cero + "L" + n2(r2(xDe(0))) + " " + cero + "Z",
				Relleno: ColorDeSerie(g, k), Opacidad: 0.25,
			})
		}
		s.poner(marca{K: "path", D: d.String(), Relleno: "none", Trazo: ColorDeSerie(g, k), Grosor: 2, Redondo: true})
		for i, v := range serie.Valores {
			valor(xDe(i), yDe(v)-4, v)
		}
	}
}

// barrasTumbadas son las barras horizontales: la primera categoría abajo, como Excel,
// PowerPoint y Calcus.
func (s *escenaGrafico) barrasTumbadas(g *Grafico, rotulos []string, series []figuras.Serie, m margenes) {
	w, h := m.ancho(), m.alto()
	esc := marcasBonitas(extremosDe(series, true))
	xDe := func(v float64) float64 { return m.l + (v-esc.Min)/rangoDe(esc)*w }
	n := max(1, len(rotulos))
	hueco := h / float64(n)
	for _, v := range esc.Marcas {
		x := r2(xDe(v))
		s.linea(x, x, m.t, r2(m.t+h), reticulaGraf)
		s.texto(x, r2(m.t+h+s.letra*1.2), numeroGrafico(v), s.letra, apagadoGrafico, figuras.AnclaMedio)
	}
	grupo := hueco * 0.72
	bh := grupo / float64(max(1, len(series)))
	x0 := xDe(0)
	valores := escenaGrafico{letra: s.letra}
	for k, serie := range series {
		for i, v := range serie.Valores {
			xv := xDe(v)
			y := m.t + float64(n-1-i)*hueco + (hueco-grupo)/2 + float64(k)*bh + 1
			alto := max(1, bh-2)
			s.poner(marca{
				K: "rect", X: r2(min(xv, x0)), Y: r2(y), W: r2(math.Abs(xv - x0)), H: r2(alto),
				Relleno: ColorDeSerie(g, k), Titulo: tituloDeMarca(rotulos, i, serie, v),
			})
			if !cierto(g.Etiquetas) {
				continue
			}
			x, ancla := xv+3, figuras.AnclaInicio
			if v < 0 {
				x, ancla = xv-3, figuras.AnclaFin
			}
			valores.texto(x, r2(y+alto/2+s.letra*0.3), numeroGrafico(v), r2(s.letra*0.9), tintaGrafico, ancla)
		}
	}
	s.linea(r2(x0), r2(x0), m.t, r2(m.t+h), ejeGrafico)
	paso := int(math.Ceil(float64(n) / max(1, math.Floor(h/(s.letra*1.3)))))
	cabe := max(3, int(math.Floor((m.l-5)/(s.letra*anchoLetra))))
	for i, r := range rotulos {
		if i%paso == 0 && r != "" {
			s.texto(m.l-4, r2(m.t+float64(n-1-i)*hueco+hueco/2+s.letra*0.32), cortar(r, cabe), s.letra,
				apagadoGrafico, figuras.AnclaFin)
		}
	}
	s.marcas = append(s.marcas, valores.marcas...)
}

// circular son el circular y el anillo: sectores de la primera serie.
func (s *escenaGrafico) circular(g *Grafico, partes []porcion, anillo bool, m margenes) {
	total := 0.0
	for _, p := range partes {
		total += p.valor
	}
	cx, cy := m.l+m.ancho()/2, m.t+m.alto()/2
	r := max(1, min(m.ancho(), m.alto())/2-2)
	r0 := 0.0
	if anillo {
		r0 = r * 0.58
	}
	en := func(a, radio float64) string {
		return n2(r2(cx+radio*math.Cos(a))) + " " + n2(r2(cy+radio*math.Sin(a)))
	}
	valores := escenaGrafico{letra: s.letra}
	a := -math.Pi / 2
	for _, p := range partes {
		frac := p.valor / total
		a1 := a + frac*2*math.Pi
		mr := marca{
			Relleno: p.color, Trazo: papelGrafico, Grosor: 1.5,
			Titulo: p.nombre + ": " + numeroGrafico(p.valor) + " (" + numeroGrafico(frac*100) + " %)",
		}
		grande := "0"
		if frac > 0.5 {
			grande = "1"
		}
		arco := func(radio float64, barrido string, hasta float64) string {
			v := n2(r2(radio))
			return "A" + v + " " + v + " 0 " + grande + " " + barrido + " " + en(hasta, radio)
		}
		switch {
		case frac > 0.9995 && anillo:
			mr.K, mr.X, mr.Y, mr.R = "circle", r2(cx), r2(cy), r2((r+r0)/2)
			mr.Relleno, mr.Trazo, mr.Grosor = "none", p.color, r2(r-r0)
		case frac > 0.9995:
			mr.K, mr.X, mr.Y, mr.R = "circle", r2(cx), r2(cy), r2(r)
		case anillo:
			mr.K, mr.D = "path", "M"+en(a, r)+arco(r, "1", a1)+"L"+en(a1, r0)+arco(r0, "0", a)+"Z"
		default:
			mr.K, mr.D = "path", "M"+n2(r2(cx))+" "+n2(r2(cy))+"L"+en(a, r)+arco(r, "1", a1)+"Z"
		}
		s.poner(mr)
		// Una porción muy fina no tiene sitio para su porcentaje.
		if cierto(g.Etiquetas) && frac >= 0.06 {
			medio, radio := (a+a1)/2, r*0.65
			if anillo {
				radio = (r + r0) / 2
			}
			valores.texto(cx+radio*math.Cos(medio), r2(cy+radio*math.Sin(medio)+s.letra*0.32),
				numeroGrafico(redondoJS(frac*100))+" %", s.letra, papelGrafico, figuras.AnclaMedio)
		}
		a = a1
	}
	s.marcas = append(s.marcas, valores.marcas...)
}

// svg son las marcas que no son texto en una caja de vw×vh px. `oksvg` no pinta `<text>`:
// los rótulos los coloca el lienzo.
func (s escenaGrafico) svg(vw, vh float64) []byte {
	var b strings.Builder
	cabeceraSVG(&b, vw, vh)
	for _, m := range s.marcas {
		switch m.K {
		case "rect":
			fmt.Fprintf(&b, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`, n2(m.X), n2(m.Y), n2(m.W), n2(m.H), m.Relleno)
		case "line":
			fmt.Fprintf(&b, `<line x1="%s" x2="%s" y1="%s" y2="%s" stroke="%s" stroke-width="1"/>`,
				n2(m.X1), n2(m.X2), n2(m.Y1), n2(m.Y2), m.Trazo)
		case "circle":
			fmt.Fprintf(&b, `<circle cx="%s" cy="%s" r="%s" fill="%s" stroke="%s" stroke-width="%s"/>`,
				n2(m.X), n2(m.Y), n2(m.R), m.Relleno, m.Trazo, n2(m.Grosor))
		case "path":
			fmt.Fprintf(&b, `<path d="%s" fill="%s"`, m.D, m.Relleno)
			if m.Opacidad > 0 {
				fmt.Fprintf(&b, ` fill-opacity="%s"`, n2(m.Opacidad))
			}
			if m.Trazo != "" {
				fmt.Fprintf(&b, ` stroke="%s" stroke-width="%s"`, m.Trazo, n2(m.Grosor))
			}
			if m.Redondo {
				b.WriteString(` stroke-linecap="round"`)
			}
			b.WriteString(` stroke-linejoin="round"/>`)
		}
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

// rotulos son los textos de la escena, con `tinta` en los que van con la del tema.
func (s escenaGrafico) rotulos(tinta string) []figuras.Rotulo {
	var fuera []figuras.Rotulo
	for _, m := range s.marcas {
		if m.K != "text" {
			continue
		}
		color := m.Relleno
		if color == tintaGrafico {
			color = tinta
		}
		fuera = append(fuera, figuras.Rotulo{Texto: m.Texto, X: m.X, Y: m.Y, Tam: m.Tam, Ancla: m.Ancla, Color: color})
	}
	return fuera
}
