// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package figuras

import (
	"html"
	"math"
	"slices"
	"strings"
)

// # La escena de un gráfico de diapositiva
//
// Es `slides/grafico.ts` de la web: las marcas —rectángulos, trazos, círculos, líneas y
// textos— ya colocadas en los px de su caja, con la lectura de la rejilla y la escala
// «bonita» de este paquete. Las dos cumplen los mismos vectores
// (`test/vectores/diapos-funciones.json`). El ancho de los textos se ESTIMA (anchoLetra):
// medirlos de verdad daría una leyenda distinta en el navegador, en la app y en el PDF.

const (
	papelGrafico = "#FFFFFF"
	// tintaGrafico es la del tema (`currentColor`): el título y los valores se leen igual
	// sobre un fondo oscuro.
	tintaGrafico = "currentColor"

	// anchoLetra es lo que ocupa una letra, en partes de su cuerpo.
	anchoLetra = 0.55
	// TituloGraficoMax son las letras que puede tener el título de un gráfico.
	TituloGraficoMax = 120
)

// Grafico es `SlideChart`: tipo y rejilla de texto crudo por filas.
type Grafico struct {
	Tipo    string     `json:"type"`
	Rejilla [][]string `json:"grid"`
	// Variante es 'barh' (barras tumbadas), 'area' o 'doughnut' (anillo): un aspecto de su
	// tipo, para que quien no la conozca pinte el tipo.
	Variante string `json:"variant,omitempty"`
	Titulo   string `json:"title,omitempty"`
	// Leyenda es 'bottom' o 'right'; ausente = sin leyenda.
	Leyenda   string   `json:"legend,omitempty"`
	Etiquetas *bool    `json:"labels,omitempty"`
	Colores   []string `json:"colors,omitempty"`
}

// ConEtiquetas dice si lleva escritos los valores.
func (g *Grafico) ConEtiquetas() bool { return g.Etiquetas != nil && *g.Etiquetas }

// VarianteDe es el tipo al que pertenece cada variante.
var VarianteDe = map[string]string{"barh": "bar", "area": "line", "doughnut": "pie"}

// ClasesGrafico son las que se ofrecen, en su orden y con la clave de su rótulo.
var ClasesGrafico = []struct{ ID, Clave string }{
	{"bar", "chart.kind.bar"},
	{"barh", "chart.kind.hbar"},
	{"line", "chart.kind.line"},
	{"area", "chart.kind.area"},
	{"pie", "chart.kind.pie"},
	{"doughnut", "chart.kind.doughnut"},
}

// PonerClase le pone una de ClasesGrafico: su tipo y, si lo es, su variante. Otra no hace nada.
func (g *Grafico) PonerClase(clase string) {
	if tipo, ok := VarianteDe[clase]; ok {
		g.Tipo, g.Variante = tipo, clase
	} else if slices.Contains([]string{"bar", "line", "pie"}, clase) {
		g.Tipo, g.Variante = clase, ""
	}
}

// PonerColor cambia el color de la serie o porción `k`; el de su puesto no se escribe.
func (g *Grafico) PonerColor(k int, hex string) {
	lista := slices.Clone(g.Colores)
	for len(lista) <= k {
		lista = append(lista, "")
	}
	if hex == Series[k%len(Series)] {
		hex = ""
	}
	lista[k] = hex
	for len(lista) > 0 && lista[len(lista)-1] == "" {
		lista = lista[:len(lista)-1]
	}
	if len(lista) == 0 {
		lista = nil
	}
	g.Colores = lista
}

// ClaseGrafico es qué gráfico es: su variante si casa con su tipo; si no, el tipo.
func ClaseGrafico(g *Grafico) string {
	if t, ok := VarianteDe[g.Variante]; ok && t == g.Tipo {
		return g.Variante
	}
	return g.Tipo
}

// ColorDeSerie es el color de la serie o porción `k`: el elegido o el de su puesto.
func ColorDeSerie(g *Grafico, k int) string {
	if k < len(g.Colores) && reHex.MatchString(g.Colores[k]) {
		return g.Colores[k]
	}
	return Series[k%len(Series)]
}

// TituloDeGrafico es su título en una línea, o "" si no lleva.
func TituloDeGrafico(g *Grafico) string {
	r := []rune(strings.Join(strings.Fields(g.Titulo), " "))
	return string(r[:min(len(r), TituloGraficoMax)])
}

// Marca es una marca de la escena: `ChartMark`. K dice cuál es y qué campos usa.
type Marca struct {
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
	Ancla          Ancla
	// Titulo es el rótulo de la marca para quien lee con lector: «Enero — Norte: 10».
	Titulo string
}

// EscenaGrafico son las marcas de un gráfico. Vacia es que no hay datos que pintar, y el lienzo
// enseña `slides.chart.noData`.
type EscenaGrafico struct {
	Marcas []Marca
	Vacia  bool
	Letra  float64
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

// EscenaDeGrafico es la escena de un gráfico en una caja de vw×vh px.
func EscenaDeGrafico(g *Grafico, vw, vh float64) EscenaGrafico {
	clase, redondo := ClaseGrafico(g), g.Tipo == "pie"
	rotulos, series := Datos(g.Rejilla)
	s := EscenaGrafico{Letra: max(7, min(11, vh*0.06))}
	var partes []porcion
	if redondo && len(series) > 0 {
		for i, r := range rotulos {
			if i < len(series[0].Valores) && series[0].Valores[i] > 0 {
				partes = append(partes, porcion{r, ColorDeSerie(g, i), series[0].Valores[i]})
			}
		}
	}
	if len(rotulos) == 0 || len(series) == 0 || (redondo && len(partes) == 0) {
		s.Vacia = true
		return s
	}
	series = series[:min(len(series), len(Series))]
	m := margenes{l: min(38, vw*0.16), r: 6, t: 8, b: min(20, vh*0.14), w: vw, h: vh}
	switch {
	case redondo:
		m.l, m.b = 6, 6
	case clase == "barh":
		m.l = min(64, vw*0.24)
	}
	if titulo := TituloDeGrafico(g); titulo != "" {
		cuerpo := R2(s.Letra * 1.35)
		cabe := max(4, int(math.Floor((vw-12)/(cuerpo*anchoLetra))))
		s.texto(vw/2, R2(4+cuerpo), cortar(titulo, cabe), cuerpo, tintaGrafico, AnclaMedio)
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

func (s *EscenaGrafico) poner(m Marca) { s.Marcas = append(s.Marcas, m) }

func (s *EscenaGrafico) texto(x, y float64, t string, tam float64, color string, a Ancla) {
	s.poner(Marca{K: "text", X: R2(x), Y: y, Texto: t, Tam: tam, Relleno: color, Ancla: a})
}

func (s *EscenaGrafico) linea(x1, x2, y1, y2 float64, color string) {
	s.poner(Marca{K: "line", X1: x1, X2: x2, Y1: y1, Y2: y2, Trazo: color})
}

// leyenda pone la leyenda y le quita su sitio al dibujo.
func (s *EscenaGrafico) leyenda(derecha bool, items []porcion, m *margenes) {
	muestra, fila := R2(s.Letra*0.8), R2(s.Letra*1.5)
	rotulo := func(n string) string { return cortar(n, 16) }
	ancho := func(n string) float64 {
		return muestra + 4 + float64(len([]rune(rotulo(n))))*s.Letra*anchoLetra
	}
	poner := func(it porcion, x, y float64) {
		s.poner(Marca{K: "rect", X: R2(x), Y: R2(y - muestra), W: muestra, H: muestra, Relleno: it.color})
		s.texto(x+muestra+4, R2(y-muestra*0.1), rotulo(it.nombre), s.Letra, Apagado, AnclaInicio)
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
func extremosDe(series []Serie, cero bool) (lo, hi float64) {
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

func rangoDe(e Escala) float64 {
	if e.Max == e.Min {
		return 1
	}
	return e.Max - e.Min
}

func tituloDeMarca(rotulos []string, i int, s Serie, v float64) string {
	r := ""
	if i < len(rotulos) {
		r = rotulos[i]
	}
	return r + " — " + s.Nombre + ": " + Numero(v)
}

// cartesiano son las columnas, las líneas y las áreas: el eje de valores, a la izquierda.
func (s *EscenaGrafico) cartesiano(g *Grafico, clase string, rotulos []string, series []Serie, m margenes) {
	if g.ConEtiquetas() {
		m.t += s.Letra // la de la más alta no se mete en el título
	}
	w, h := m.ancho(), m.alto()
	// Con barras o áreas el eje incluye el cero: truncarlo exagera las diferencias.
	conCero := clase != "line"
	esc := Marcas(extremosDe(series, conCero))
	yDe := func(v float64) float64 { return m.t + (esc.Max-v)/rangoDe(esc)*h }
	n := max(1, len(rotulos))
	hueco := w / float64(n)
	xDe := func(i int) float64 { return m.l + hueco*(float64(i)+0.5) }
	paso := int(math.Ceil(float64(n) / max(1, math.Floor(w/(s.Letra*4)))))
	for _, v := range esc.Marcas {
		y := R2(yDe(v))
		s.linea(m.l, m.w-m.r, y, y, Reticula)
		s.poner(Marca{
			K: "text", X: m.l - 3, Y: R2(y + s.Letra*0.32), Texto: Numero(v), Tam: s.Letra,
			Relleno: Apagado, Ancla: AnclaFin,
		})
	}
	valores := EscenaGrafico{Letra: s.Letra}
	valor := func(x, y, v float64) {
		if g.ConEtiquetas() {
			valores.texto(x, R2(y), Numero(v), R2(s.Letra*0.9), tintaGrafico, AnclaMedio)
		}
	}
	if clase == "bar" {
		s.columnas(g, rotulos, series, m, hueco, yDe, valor)
	} else {
		s.lineas(g, series, clase == "area", xDe, yDe, valor)
	}
	base := R2(m.t + h)
	if conCero {
		base = R2(yDe(0))
	}
	s.linea(m.l, m.w-m.r, base, base, Eje)
	// Los rótulos de categoría van bajo el dibujo, a media altura de su franja.
	franja := min(20, m.h*0.14)
	for i, r := range rotulos {
		if i%paso == 0 && r != "" {
			s.texto(xDe(i), R2(m.t+h+franja/2+s.Letra*0.3), cortar(r, 8), s.Letra, Apagado, AnclaMedio)
		}
	}
	s.Marcas = append(s.Marcas, valores.Marcas...)
}

func (s *EscenaGrafico) columnas(g *Grafico, rotulos []string, series []Serie, m margenes, hueco float64,
	yDe func(float64) float64, valor func(x, y, v float64),
) {
	grupo := hueco * 0.72
	bw := grupo / float64(max(1, len(series)))
	y0 := yDe(0)
	for k, serie := range series {
		for i, v := range serie.Valores {
			yv := yDe(v)
			x := m.l + float64(i)*hueco + (hueco-grupo)/2 + float64(k)*bw + 1
			s.poner(Marca{
				K: "rect", X: R2(x), Y: R2(min(yv, y0)), W: R2(max(1, bw-2)), H: R2(math.Abs(yv - y0)),
				Relleno: ColorDeSerie(g, k), Titulo: tituloDeMarca(rotulos, i, serie, v),
			})
			y := yv + s.Letra
			if v >= 0 {
				y = min(yv, y0) - 2
			}
			valor(x+max(1, bw-2)/2, y, v)
		}
	}
}

func (s *EscenaGrafico) lineas(g *Grafico, series []Serie, area bool,
	xDe func(int) float64, yDe func(float64) float64, valor func(x, y, v float64),
) {
	for k, serie := range series {
		var d strings.Builder
		for i, v := range serie.Valores {
			orden := "L"
			if i == 0 {
				orden = "M"
			}
			d.WriteString(orden + N2(R2(xDe(i))) + " " + N2(R2(yDe(v))))
		}
		if area {
			cero := N2(R2(yDe(0)))
			s.poner(Marca{
				K:       "path",
				D:       d.String() + "L" + N2(R2(xDe(len(serie.Valores)-1))) + " " + cero + "L" + N2(R2(xDe(0))) + " " + cero + "Z",
				Relleno: ColorDeSerie(g, k), Opacidad: 0.25,
			})
		}
		s.poner(Marca{K: "path", D: d.String(), Relleno: "none", Trazo: ColorDeSerie(g, k), Grosor: 2, Redondo: true})
		for i, v := range serie.Valores {
			valor(xDe(i), yDe(v)-4, v)
		}
	}
}

// barrasTumbadas son las barras horizontales: la primera categoría abajo, como Excel,
// PowerPoint y Calcus.
func (s *EscenaGrafico) barrasTumbadas(g *Grafico, rotulos []string, series []Serie, m margenes) {
	w, h := m.ancho(), m.alto()
	esc := Marcas(extremosDe(series, true))
	xDe := func(v float64) float64 { return m.l + (v-esc.Min)/rangoDe(esc)*w }
	n := max(1, len(rotulos))
	hueco := h / float64(n)
	for _, v := range esc.Marcas {
		x := R2(xDe(v))
		s.linea(x, x, m.t, R2(m.t+h), Reticula)
		s.texto(x, R2(m.t+h+s.Letra*1.2), Numero(v), s.Letra, Apagado, AnclaMedio)
	}
	grupo := hueco * 0.72
	bh := grupo / float64(max(1, len(series)))
	x0 := xDe(0)
	valores := EscenaGrafico{Letra: s.Letra}
	for k, serie := range series {
		for i, v := range serie.Valores {
			xv := xDe(v)
			y := m.t + float64(n-1-i)*hueco + (hueco-grupo)/2 + float64(k)*bh + 1
			alto := max(1, bh-2)
			s.poner(Marca{
				K: "rect", X: R2(min(xv, x0)), Y: R2(y), W: R2(math.Abs(xv - x0)), H: R2(alto),
				Relleno: ColorDeSerie(g, k), Titulo: tituloDeMarca(rotulos, i, serie, v),
			})
			if !g.ConEtiquetas() {
				continue
			}
			x, ancla := xv+3, AnclaInicio
			if v < 0 {
				x, ancla = xv-3, AnclaFin
			}
			valores.texto(x, R2(y+alto/2+s.Letra*0.3), Numero(v), R2(s.Letra*0.9), tintaGrafico, ancla)
		}
	}
	s.linea(R2(x0), R2(x0), m.t, R2(m.t+h), Eje)
	paso := int(math.Ceil(float64(n) / max(1, math.Floor(h/(s.Letra*1.3)))))
	cabe := max(3, int(math.Floor((m.l-5)/(s.Letra*anchoLetra))))
	for i, r := range rotulos {
		if i%paso == 0 && r != "" {
			s.texto(m.l-4, R2(m.t+float64(n-1-i)*hueco+hueco/2+s.Letra*0.32), cortar(r, cabe), s.Letra,
				Apagado, AnclaFin)
		}
	}
	s.Marcas = append(s.Marcas, valores.Marcas...)
}

// circular son el circular y el anillo: sectores de la primera serie.
func (s *EscenaGrafico) circular(g *Grafico, partes []porcion, anillo bool, m margenes) {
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
		return N2(R2(cx+radio*math.Cos(a))) + " " + N2(R2(cy+radio*math.Sin(a)))
	}
	valores := EscenaGrafico{Letra: s.Letra}
	a := -math.Pi / 2
	for _, p := range partes {
		frac := p.valor / total
		a1 := a + frac*2*math.Pi
		mr := Marca{
			Relleno: p.color, Trazo: papelGrafico, Grosor: 1.5,
			Titulo: p.nombre + ": " + Numero(p.valor) + " (" + Numero(frac*100) + " %)",
		}
		grande := "0"
		if frac > 0.5 {
			grande = "1"
		}
		arco := func(radio float64, barrido string, hasta float64) string {
			v := N2(R2(radio))
			return "A" + v + " " + v + " 0 " + grande + " " + barrido + " " + en(hasta, radio)
		}
		switch {
		case frac > 0.9995 && anillo:
			mr.K, mr.X, mr.Y, mr.R = "circle", R2(cx), R2(cy), R2((r+r0)/2)
			mr.Relleno, mr.Trazo, mr.Grosor = "none", p.color, R2(r-r0)
		case frac > 0.9995:
			mr.K, mr.X, mr.Y, mr.R = "circle", R2(cx), R2(cy), R2(r)
		case anillo:
			mr.K, mr.D = "path", "M"+en(a, r)+arco(r, "1", a1)+"L"+en(a1, r0)+arco(r0, "0", a)+"Z"
		default:
			mr.K, mr.D = "path", "M"+N2(R2(cx))+" "+N2(R2(cy))+"L"+en(a, r)+arco(r, "1", a1)+"Z"
		}
		s.poner(mr)
		// Una porción muy fina no tiene sitio para su porcentaje.
		if g.ConEtiquetas() && frac >= 0.06 {
			medio, radio := (a+a1)/2, r*0.65
			if anillo {
				radio = (r + r0) / 2
			}
			valores.texto(cx+radio*math.Cos(medio), R2(cy+radio*math.Sin(medio)+s.Letra*0.32),
				Numero(Redondo(frac*100))+" %", s.Letra, papelGrafico, AnclaMedio)
		}
		a = a1
	}
	s.Marcas = append(s.Marcas, valores.Marcas...)
}

// SVG son las marcas que no son texto en una caja de vw×vh px. `oksvg` no pinta `<text>`:
// los rótulos los coloca el lienzo.
func (s EscenaGrafico) SVG(vw, vh float64) []byte {
	var b strings.Builder
	CabeceraSVG(&b, vw, vh)
	for _, m := range s.Marcas {
		if m.K != "text" {
			m.Titulo = ""
			b.WriteString(m.svg())
		}
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

// MarcasHTML son todas las marcas como las escribe la web (`marcaSvg`): con sus textos y con el
// rótulo de cada una.
func (s EscenaGrafico) MarcasHTML() string {
	var b strings.Builder
	for _, m := range s.Marcas {
		b.WriteString(m.svg())
	}
	return b.String()
}

func (m Marca) svg() string {
	titulo, opacidad, trazo := "", "", ""
	if m.Titulo != "" {
		titulo = "<title>" + html.EscapeString(m.Titulo) + "</title>"
	}
	if m.Opacidad > 0 {
		opacidad = ` fill-opacity="` + N2(m.Opacidad) + `"`
	}
	if m.Trazo != "" {
		trazo = ` stroke="` + m.Trazo + `" stroke-width="` + N2(m.Grosor) + `"`
	}
	// Cada atributo, con su espacio delante.
	n := func(nombre string, v float64) string { return " " + nombre + `="` + N2(v) + `"` }
	x := func(nombre, v string) string { return " " + nombre + `="` + v + `"` }
	const nitido = ` shape-rendering="crispEdges"`
	switch m.K {
	case "rect":
		return "<rect" + n("x", m.X) + n("y", m.Y) + n("width", m.W) + n("height", m.H) + x("fill", m.Relleno) + nitido + ">" + titulo + "</rect>"
	case "path":
		if m.Redondo {
			trazo += x("stroke-linecap", "round")
		}
		return "<path" + x("d", m.D) + x("fill", m.Relleno) + opacidad + trazo + x("stroke-linejoin", "round") + ">" + titulo + "</path>"
	case "circle":
		return "<circle" + n("cx", m.X) + n("cy", m.Y) + n("r", m.R) + x("fill", m.Relleno) + opacidad + trazo + ">" + titulo + "</circle>"
	case "line":
		return "<line" + n("x1", m.X1) + n("y1", m.Y1) + n("x2", m.X2) + n("y2", m.Y2) + x("stroke", m.Trazo) + n("stroke-width", 1) + nitido + "/>"
	}
	ancla := map[Ancla]string{AnclaInicio: "start", AnclaMedio: "middle", AnclaFin: "end"}[m.Ancla]
	return "<text" + n("x", m.X) + n("y", m.Y) + x("text-anchor", ancla) + n("font-size", m.Tam) + x("fill", m.Relleno) + ">" + html.EscapeString(m.Texto) + "</text>"
}

// Rotulos son los textos de la escena, con `tinta` en los que van con la del tema.
func (s EscenaGrafico) Rotulos(tinta string) []Rotulo {
	var fuera []Rotulo
	for _, m := range s.Marcas {
		if m.K != "text" {
			continue
		}
		color := m.Relleno
		if color == tintaGrafico {
			color = tinta
		}
		fuera = append(fuera, Rotulo{Texto: m.Texto, X: m.X, Y: m.Y, Tam: m.Tam, Ancla: m.Ancla, Color: color})
	}
	return fuera
}
