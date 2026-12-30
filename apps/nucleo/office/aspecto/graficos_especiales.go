// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// # Los gráficos que calculan lo que pintan (`sheets/escenaEspecial.ts`)
//
// Cascada, histograma, Pareto, embudo, cajas y bigotes, rectángulos (treemap), proyección
// solar, burbujas y cotizaciones, con los cálculos de Excel. Como `graficos.go`, es la misma
// escena que la web, y `vectores_test.go` lo comprueba; los `float64(a*b)` no sobran tampoco
// aquí.

// Textos es `TextosGrafico`: los rótulos que no salen de la hoja.
type Textos struct {
	Otros                        string
	Tendencia                    func(serie string) string // nil: el nombre de la serie
	Sube, Baja, Total, Acumulado string
	Region                       *formula.Region // cómo se escriben los números; nil, en español
}

// fuenteGrafico es `FuenteGrafico`: de dónde lee un gráfico.
type fuenteGrafico struct {
	datos Datos
	r     formula.Rect
	get   func(c, f int) formula.Value
	ver   func(c, f int) string // nil: el valor tal cual
}

// graficoEspecial es `GraficoEspecial`.
type graficoEspecial struct {
	nombres []string
	pintar  func(w, h float64) []Marca
}

const (
	grupoColumnas = 0.72
	MaxIntervalos = 100
)

func finitos(vs []float64) []float64 {
	return slices.DeleteFunc(slices.Clone(vs), func(v float64) bool { return !finito(v) })
}

func suma(vs []float64) float64 {
	t := 0.0
	for _, v := range vs {
		t += v
	}
	return t
}

func textoEn(x, y float64, t string, tam float64, fill, ancla string) Marca {
	return texto(cent(x), cent(y), t, tam, fill, ancla)
}

func rectaEn(x1, y1, x2, y2 float64, stroke string) Marca {
	return linea(cent(x1), cent(y1), cent(x2), cent(y2), stroke)
}

// punto es una coordenada de un trazo.
func punto(x, y float64) string { return Num(cent(x)) + " " + Num(cent(y)) }

func rotuloDe(d Datos, i int) string {
	if i < len(d.Rotulos) {
		return d.Rotulos[i]
	}
	return ""
}

// ---- cascada ----

type tramoCascada struct {
	desde, hasta float64
	clase        int // 0 sube, 1 baja, 2 es un total
}

// cascada son los tramos: cada valor sale de donde acabó el anterior; los totales, de cero.
func cascada(valores []float64, totales []int) []tramoCascada {
	acc := 0.0
	out := make([]tramoCascada, len(valores))
	for i, v := range valores {
		t := tramoCascada{desde: acc}
		switch {
		case slices.Contains(totales, i):
			t.desde, t.clase, acc = 0, 2, v
		case v < 0:
			t.clase, acc = 1, acc+v
		default:
			acc += v
		}
		t.hasta = acc
		out[i] = t
	}
	return out
}

func graficoCascada(g Grafico, fu fuenteGrafico, t Textos) *graficoEspecial {
	d := fu.datos
	valores := d.Series[0].Valores
	tramos := cascada(valores, g.Totals)
	nombres := []string{t.Sube, t.Baja}
	if slices.ContainsFunc(tramos, func(x tramoCascada) bool { return x.clase == 2 }) {
		nombres = append(nombres, t.Total)
	}
	return &graficoEspecial{nombres, func(w, h float64) []Marca {
		var rotulos []Marca
		f := marcoPara(g, w, h, padDer)
		vals := make([]float64, 0, 2*len(tramos))
		for _, x := range tramos {
			vals = append(vals, x.desde, x.hasta)
		}
		e := escalaDe(vals, true)
		out := ejeValores(g, f, e, f.y(e, 0), titulosEje(g, f))
		hueco := f.ancho() / float64(max(1, len(tramos)))
		ancho := max(1, float64(hueco*grupoColumnas)-2)
		for i, x := range tramos {
			izq := f.l + float64(hueco*float64(i)) + (hueco-ancho)/2
			a, b := f.y(e, x.desde), f.y(e, x.hasta)
			v := valores[i]
			out = append(out, Marca{
				K: "rect", X: cent(izq), Y: cent(min(a, b)), W: cent(ancho), H: cent(math.Abs(b - a)),
				Fill: ColorSerie(g, x.clase), Title: rotuloDe(d, i) + ": " + g.num(v),
			})
			if i < len(tramos)-1 { // el hilo hasta el siguiente: dice de dónde sale
				out = append(out, rectaEn(izq+ancho, b, izq+ancho+hueco-ancho, b, ColorEje))
			}
			if g.Labels {
				y := min(a, b) - 2
				if v < 0 {
					y = max(a, b) + 8
				}
				rotulos = append(rotulos, textoEn(izq+ancho/2, y, g.num(v), 8, Apagado, "middle"))
			}
		}
		return append(rotulosCategoria(d.Rotulos, f, out), rotulos...)
	}}
}

// ---- histograma ----

type intervalo struct {
	desde, hasta float64
	n            int
}

// pasoRedondo es el 1, 2, 2,5 o 5 (por su potencia de diez) más cercano a `x`.
func pasoRedondo(x float64) float64 {
	mag := math.Pow(10, math.Floor(math.Log10(x)))
	n := x / mag
	redondo := 10.0
	switch {
	case n < 1.4:
		redondo = 1
	case n < 2.25:
		redondo = 2
	case n < 3.5:
		redondo = 2.5
	case n < 7:
		redondo = 5
	}
	return aPrecision(mag * redondo)
}

// intervalos son `cuantos` iguales del menor al mayor o, con 0, los del ancho que da la regla
// de Scott llevado a un número redondo. El primero incluye sus dos bordes; los demás, el de
// arriba.
func intervalos(valores []float64, cuantos int) []intervalo {
	n := len(valores)
	if n == 0 {
		return nil
	}
	lo, hi := slices.Min(valores), slices.Max(valores)
	if lo == hi {
		return []intervalo{{lo, hi, n}}
	}
	desde, total := lo, max(1, cuantos)
	paso := (hi - lo) / float64(total)
	if cuantos == 0 {
		media := suma(valores) / float64(n)
		cuad := 0.0
		for _, v := range valores {
			cuad += float64((v - media) * (v - media))
		}
		scott := float64(3.49*math.Sqrt(cuad/float64(n-1))) / math.Cbrt(float64(n))
		for {
			paso = pasoRedondo(scott)
			desde = aPrecision(math.Floor(aPrecision(lo/paso)) * paso)
			tramos := math.Max(1, math.Ceil(aPrecision((hi-desde)/paso)))
			scott = paso * 2
			if tramos <= MaxIntervalos {
				total = int(tramos)
				break
			}
		}
	}
	out := make([]intervalo, total)
	for i := range out {
		out[i].desde = aPrecision(desde + float64(float64(i)*paso))
		out[i].hasta = aPrecision(desde + float64(float64(i+1)*paso))
	}
	for _, v := range valores {
		i := int(math.Ceil(aPrecision((v-desde)/paso))) - 1
		out[min(total-1, max(0, i))].n++
	}
	return out
}

func graficoHistograma(g Grafico, fu fuenteGrafico, _ Textos) *graficoEspecial {
	d := extraerDatosCon(fu.r, fu.get, g.ByRow, fu.ver, lecturaDatos{vacio: math.NaN()})
	if len(d.Series) == 0 {
		return nil
	}
	tramos := intervalos(finitos(d.Series[0].Valores), g.Bins)
	if len(tramos) == 0 {
		return nil
	}
	return &graficoEspecial{[]string{d.Series[0].Nombre}, func(w, h float64) []Marca {
		var rotulos []Marca
		f := marcoPara(g, w, h, 16) // el último borde lleva su número debajo
		// Son recuentos: con pocos, la escala no baja de uno en uno.
		vals := make([]float64, 0, 1+len(tramos))
		vals = append(vals, 4)
		for _, x := range tramos {
			vals = append(vals, float64(x.n))
		}
		e := escalaDe(vals, true)
		out := ejeValores(g, f, e, f.y(e, 0), titulosEje(g, f))
		hueco := f.ancho() / float64(len(tramos))
		cada := (len(tramos) + 5) / 6
		borde := func(i int, v float64) {
			if i%cada == 0 {
				out = append(out, textoEn(f.l+float64(hueco*float64(i)), f.t+f.alto()+14, g.num(v), 9, Apagado, "middle"))
			}
		}
		for i, x := range tramos {
			y := f.y(e, float64(x.n))
			out = append(out, Marca{
				K: "rect", X: cent(f.l + float64(hueco*float64(i)) + 1), Y: cent(y), W: cent(max(1, hueco-2)), H: cent(f.y(e, 0) - y),
				Fill: ColorSerie(g, 0), Title: g.num(x.desde) + " – " + g.num(x.hasta) + ": " + g.num(float64(x.n)),
			})
			if g.Labels && x.n > 0 {
				rotulos = append(rotulos, textoEn(f.l+float64(hueco*(float64(i)+0.5)), y-2, g.num(float64(x.n)), 8, Apagado, "middle"))
			}
			borde(i, x.desde)
		}
		borde(len(tramos), tramos[len(tramos)-1].hasta)
		return append(out, rotulos...)
	}}
}

// ---- Pareto ----

type barraPareto struct {
	nombre           string
	valor, acumulado float64
}

// pareto son las categorías de mayor a menor, juntas las que se llaman igual, con el
// porcentaje que van sumando.
func pareto(rotulos []string, valores []float64) []barraPareto {
	var barras []barraPareto
	donde := map[string]int{}
	for i, n := range rotulos {
		k, hay := donde[n]
		if !hay {
			k = len(barras)
			donde[n] = k
			barras = append(barras, barraPareto{nombre: n})
		}
		if i < len(valores) {
			barras[k].valor += valores[i]
		}
	}
	barras = slices.DeleteFunc(barras, func(b barraPareto) bool { return b.valor <= 0 })
	slices.SortStableFunc(barras, func(a, b barraPareto) int { return cmp.Compare(b.valor, a.valor) })
	total, acc := 0.0, 0.0
	for _, b := range barras {
		total += b.valor
	}
	for i := range barras {
		acc += barras[i].valor
		barras[i].acumulado = acc / total * 100
	}
	return barras
}

func graficoPareto(g Grafico, fu fuenteGrafico, t Textos) *graficoEspecial {
	serie := fu.datos.Series[0]
	barras := pareto(fu.datos.Rotulos, serie.Valores)
	if len(barras) == 0 {
		return nil
	}
	return &graficoEspecial{[]string{serie.Nombre, t.Acumulado}, func(w, h float64) []Marca {
		var rotulos []Marca
		f := marcoPara(g, w, h, padDer2)
		vals := mapear(barras, func(b barraPareto) float64 { return b.valor })
		e := escalaDe(vals, true)
		pct := escalaEje{Min: 0, Max: 100, Marcas: []float64{0, 20, 40, 60, 80, 100}}
		out := ejeValores(g, f, e, f.y(e, 0), titulosEje(g, f))
		hueco := f.ancho() / float64(len(barras))
		xc := func(i int) float64 { return f.l + float64(hueco*(float64(i)+0.5)) }
		ancho := max(1, float64(hueco*grupoColumnas)-2)
		var linea strings.Builder
		for i, b := range barras {
			y := f.y(e, b.valor)
			out = append(out, Marca{
				K: "rect", X: cent(xc(i) - ancho/2), Y: cent(y), W: cent(ancho), H: cent(f.y(e, 0) - y),
				Fill: ColorSerie(g, 0), Title: b.nombre + ": " + g.num(b.valor),
			})
			if g.Labels {
				rotulos = append(rotulos, textoEn(xc(i), y-2, g.num(b.valor), 8, Apagado, "middle"))
			}
			letra := "L"
			if i == 0 {
				letra = "M"
			}
			linea.WriteString(letra + punto(xc(i), f.y(pct, b.acumulado)))
		}
		col := ColorSerie(g, 1)
		out = append(out, Marca{K: "path", D: linea.String(), Fill: "none", Stroke: col, SW: 2, Round: true})
		for i, b := range barras {
			if len(barras) > 24 {
				break
			}
			out = append(out, Marca{
				K: "circle", CX: cent(xc(i)), CY: cent(f.y(pct, b.acumulado)), R: 2.5, Fill: col, Stroke: papelGrafico, SW: 1,
				Title: b.nombre + " — " + t.Acumulado + ": " + g.num(b.acumulado) + " %",
			})
		}
		x := f.W - padDer2
		out = append(out, rectaEn(x, f.t, x, f.t+f.alto(), ColorEje))
		for _, p := range pct.Marcas {
			out = append(out, textoEn(x+4, f.y(pct, p)+3, g.num(p)+" %", 9, Apagado, "start"))
		}
		out = rotulosCategoria(mapear(barras, func(b barraPareto) string { return b.nombre }), f, out)
		return append(out, rotulos...)
	}}
}

// ---- embudo ----

func graficoEmbudo(g Grafico, fu fuenteGrafico, _ Textos) *graficoEspecial {
	serie := fu.datos.Series[0]
	if len(serie.Valores) == 0 {
		return nil
	}
	mayor := slices.Max(serie.Valores)
	if mayor <= 0 {
		return nil
	}
	return &graficoEspecial{[]string{serie.Nombre}, func(w, h float64) []Marca {
		var out []Marca
		alto := (h - 16) / float64(len(serie.Valores))
		medio := (padIzq + w - padDer) / 2
		for i, v := range serie.Valores {
			y := 8 + float64(alto*float64(i))
			ancho := max(0, v) / mayor * (w - padIzq - padDer)
			nombre := rotuloDe(fu.datos, i)
			out = append(out, Marca{
				K: "rect", X: cent(medio - ancho/2), Y: cent(y + 1), W: cent(ancho), H: cent(max(1, alto-2)), Fill: ColorSerie(g, 0),
				Title: nombre + ": " + g.num(v) + " (" + g.num(v/mayor*100) + " %)",
			})
			if alto < 9 {
				continue
			}
			if nombre != "" {
				out = append(out, textoEn(padIzq-5, y+alto/2+3, recortarRotulo(nombre, 9), 9, Apagado, "end"))
			}
			switch {
			case !g.Labels:
			case ancho >= 30: // dentro si cabe; si no, al lado
				out = append(out, textoEn(medio, y+alto/2+3, g.num(v), 8, papelGrafico, "middle"))
			default:
				out = append(out, textoEn(medio+ancho/2+3, y+alto/2+3, g.num(v), 8, Apagado, "start"))
			}
		}
		return out
	}}
}

// ---- cajas y bigotes ----

type cajaBigotes struct {
	min, max, q1, mediana, q3, media float64
	atipicos                         []float64
}

// cajaDe es el resumen de unos valores, con cuartiles exclusivos (CUARTIL.EXC) y bigotes a 1,5
// veces la caja; falso sin ninguno.
func cajaDe(valores []float64) (cajaBigotes, bool) {
	n := len(valores)
	if n == 0 {
		return cajaBigotes{}, false
	}
	v := slices.Sorted(slices.Values(valores))
	cuantil := func(p float64) float64 {
		pos := min(float64(n), max(1, float64(p*float64(n+1))))
		i := int(math.Floor(pos))
		a, b := v[i-1], v[i-1]
		if i < n {
			b = v[i]
		}
		return a + float64((pos-float64(i))*(b-a))
	}
	c := cajaBigotes{q1: cuantil(0.25), mediana: cuantil(0.5), q3: cuantil(0.75), media: suma(v) / float64(n)}
	lejos := float64(1.5 * (c.q3 - c.q1))
	c.min, c.max = c.q1, c.q3
	hay := false
	for _, x := range v {
		if x < c.q1-lejos || x > c.q3+lejos {
			c.atipicos = append(c.atipicos, x)
			continue
		}
		if !hay {
			c.min, hay = x, true
		}
		c.max = x
	}
	return c, true
}

// conNumeros dice si hay algún número en la columna `c`, sin contar la fila R1, que puede ser
// la cabecera.
func conNumeros(r formula.Rect, get func(c, f int) formula.Value, c int) bool {
	for f := min(r.R1+1, r.R2); f <= r.R2; f++ {
		if _, ok := get(c, f).(float64); ok {
			return true
		}
	}
	return false
}

func graficoCajas(g Grafico, fu fuenteGrafico, _ Textos) *graficoEspecial {
	// Una primera columna de números no son rótulos: es otra serie.
	r, get := orientar(fu.r, fu.get, g.ByRow)
	rotulados := !conNumeros(r, get, r.C1)
	d := extraerDatosCon(fu.r, fu.get, g.ByRow, fu.ver, lecturaDatos{vacio: math.NaN(), sinRotulos: !rotulados})
	series := d.Series[:min(len(d.Series), len(ColoresSerie))]
	// Las filas con el mismo rótulo son una caja; sin rótulos, todas.
	filas := make([]string, len(d.Rotulos))
	if rotulados && r.C2 > r.C1 {
		filas = d.Rotulos
	}
	var cats []string
	for _, x := range filas {
		if !slices.Contains(cats, x) {
			cats = append(cats, x)
		}
	}
	todos := make([]float64, 0, len(series)*len(d.Rotulos))
	for _, s := range series {
		todos = append(todos, finitos(s.Valores)...)
	}
	if len(todos) == 0 {
		return nil
	}
	return &graficoEspecial{mapear(series, func(s Serie) string { return s.Nombre }), func(w, h float64) []Marca {
		var rotulos []Marca
		f := marcoPara(g, w, h, padDer)
		e := escalaDe(todos, false)
		out := ejeValores(g, f, e, f.y(e, e.Min), titulosEje(g, f))
		hueco := f.ancho() / float64(len(cats))
		paso := float64(hueco*grupoColumnas) / float64(len(series))
		ancho := min(60, max(2, paso-4))
		for i, cat := range cats {
			for k, s := range series {
				var vals []float64
				for j, v := range s.Valores {
					if finito(v) && filas[j] == cat {
						vals = append(vals, v)
					}
				}
				c, ok := cajaDe(vals)
				if !ok {
					continue
				}
				x := f.l + float64(hueco*float64(i)) + (hueco-float64(hueco*grupoColumnas))/2 + float64(paso*(float64(k)+0.5))
				nombre := unirNoVacios(" — ", cat, s.Nombre)
				out = append(out, marcasDeCaja(c, func(v float64) float64 { return f.y(e, v) }, x, ancho, ColorSerie(g, k), nombre, g.num)...)
				if g.Labels {
					rotulos = append(rotulos, textoEn(x+ancho/2+2, f.y(e, c.mediana)+3, g.num(c.mediana), 8, Apagado, "start"))
				}
			}
		}
		return append(rotulosCategoria(cats, f, out), rotulos...)
	}}
}

// marcasDeCaja pinta una caja con sus bigotes, su mediana, su media (un aspa) y sus atípicos.
func marcasDeCaja(c cajaBigotes, y func(float64) float64, x, ancho float64, col, nombre string, num func(float64) string) []Marca {
	var out []Marca
	izq, der := x-ancho/2, x+ancho/2
	for _, b := range [][2]float64{{c.max, c.q3}, {c.q1, c.min}} {
		if b[0] != b[1] {
			out = append(out, rectaEn(x, y(b[0]), x, y(b[1]), col))
		}
	}
	for _, v := range []float64{c.max, c.min} {
		out = append(out, rectaEn(x-ancho/4, y(v), x+ancho/4, y(v), col))
	}
	cinco := mapear([]float64{c.min, c.q1, c.mediana, c.q3, c.max}, num)
	m := y(c.media)
	out = append(out,
		Marca{
			K: "path", D: "M" + punto(izq, y(c.q3)) + "L" + punto(der, y(c.q3)) + "L" + punto(der, y(c.q1)) + "L" + punto(izq, y(c.q1)) + "Z",
			Fill: col, Op: 0.25, Stroke: col, SW: 1.5, Title: nombre + ": " + strings.Join(cinco, " · "),
		},
		Marca{K: "path", D: "M" + punto(izq, y(c.mediana)) + "L" + punto(der, y(c.mediana)), Fill: "none", Stroke: col, SW: 2},
		Marca{
			K: "path", D: "M" + punto(x-2.5, m-2.5) + "L" + punto(x+2.5, m+2.5) + "M" + punto(x-2.5, m+2.5) + "L" + punto(x+2.5, m-2.5),
			Fill: "none", Stroke: col, SW: 1.5,
		})
	for _, v := range c.atipicos {
		out = append(out, Marca{K: "circle", CX: cent(x), CY: cent(y(v)), R: 2, Fill: col, Title: nombre + ": " + num(v)})
	}
	return out
}

func unirNoVacios(sep string, partes ...string) string {
	return strings.Join(slices.DeleteFunc(slices.Clone(partes), func(s string) bool { return s == "" }), sep)
}

// ---- jerarquías: rectángulos y proyección solar ----

// rama es `Rama`: su valor es lo que suman sus hijas, que van de mayor a menor.
type rama struct {
	nombre string
	valor  float64
	hijas  []*rama
	k      int // el puesto en que apareció la de arriba del todo: de él sale el color
}

// jerarquia lee el rango como un árbol: las columnas de delante son los niveles, de fuera
// adentro, y la primera con números es el valor. Un rótulo vacío de un nivel de fuera repite
// el de la fila de arriba. Solo cuentan los valores positivos.
func jerarquia(fu fuenteGrafico, porFilas bool) []*rama {
	r, get := orientar(fu.r, fu.get, porFilas)
	col := r.C1
	if r.C2 > r.C1 {
		col++
	}
	for col < r.C2 && !conNumeros(r, get, col) {
		col++
	}
	f1 := r.R1
	if r.R2 > r.R1 && esTextoNoVacio(get(col, r.R1)) {
		f1++
	}
	leer := func(c, f int) string {
		switch {
		case fu.ver == nil:
			return textoCelda(get(c, f))
		case porFilas:
			return fu.ver(f, c)
		}
		return fu.ver(c, f)
	}
	raiz := &rama{}
	antes := make([]string, col-r.C1)
	for f := f1; f <= r.R2; f++ {
		niveles := make([]string, len(antes))
		for i := range niveles {
			niveles[i] = leer(r.C1+i, f)
			if niveles[i] == "" && i < len(niveles)-1 {
				niveles[i] = antes[i]
			}
		}
		copy(antes, niveles)
		if len(niveles) == 0 {
			n := strconv.Itoa(f + 1)
			if porFilas {
				n = formula.NumToCol(f)
			}
			niveles = []string{n}
		}
		if v, ok := numeroFinito(get(col, f)); ok && v > 0 {
			raiz.sumar(niveles, v)
		}
	}
	raiz.ordenar()
	return raiz.hijas
}

func (n *rama) sumar(niveles []string, v float64) {
	for d, nombre := range niveles {
		i := slices.IndexFunc(n.hijas, func(x *rama) bool { return x.nombre == nombre })
		if i < 0 {
			k := n.k
			if d == 0 {
				k = len(n.hijas)
			}
			i = len(n.hijas)
			n.hijas = append(n.hijas, &rama{nombre: nombre, k: k})
		}
		n = n.hijas[i]
		n.valor += v
	}
}

func (n *rama) ordenar() {
	slices.SortStableFunc(n.hijas, func(a, b *rama) int { return cmp.Compare(b.valor, a.valor) })
	for _, h := range n.hijas {
		h.ordenar()
	}
}

// fondo es cuántos niveles hay de ella para dentro.
func (n *rama) fondo() int {
	m := 0
	for _, h := range n.hijas {
		m = max(m, h.fondo())
	}
	return m + 1
}

type hojaRama struct {
	ruta  []string
	valor float64
}

func (n *rama) hojas(ruta []string) []hojaRama {
	aqui := append(slices.Clone(ruta), n.nombre)
	if len(n.hijas) == 0 {
		return []hojaRama{{aqui, n.valor}}
	}
	var out []hojaRama
	for _, h := range n.hijas {
		out = append(out, h.hojas(aqui)...)
	}
	return out
}

// losa es `Cuadro`: un rectángulo.
type losa struct{ x, y, w, h float64 }

// cuadros reparte un rectángulo entre unos valores, de mayor a menor, en piezas lo más
// cuadradas que se puede (el «squarified treemap» de Bruls, Huizing y Van Wijk).
func cuadros(valores []float64, s losa) []losa {
	escala := float64(s.w*s.h) / suma(valores)
	out := make([]losa, 0, len(valores))
	for i := 0; i < len(valores); {
		lado := min(s.w, s.h)
		mayor := float64(valores[i] * escala)
		fila, peor := 0.0, math.Inf(1)
		j := i
		for ; j < len(valores); j++ {
			a := float64(valores[j] * escala)
			t := fila + a
			forma := math.Max(float64(float64(lado*lado)*mayor)/float64(t*t), float64(t*t)/float64(float64(lado*lado)*a))
			if forma > peor {
				break
			}
			peor, fila = forma, t
		}
		if j == i {
			j++ // sin sitio (redondeos): de uno en uno, que siempre acaba
		}
		grueso := 0.0
		if lado > 0 {
			grueso = fila / lado
		}
		pos := 0.0
		for ; i < j; i++ {
			largo := 0.0
			if grueso > 0 {
				largo = float64(valores[i]*escala) / grueso
			}
			if s.w >= s.h {
				out = append(out, losa{s.x, s.y + pos, grueso, largo})
			} else {
				out = append(out, losa{s.x + pos, s.y, largo, grueso})
			}
			pos += largo
		}
		if s.w >= s.h {
			s.x, s.w = s.x+grueso, s.w-grueso
		} else {
			s.y, s.h = s.y+grueso, s.h-grueso
		}
	}
	return out
}

func colorRama(g Grafico, k int) string {
	if k < len(ColoresSerie) {
		return ColorSerie(g, k)
	}
	return Apagado
}

// nombresDeRamas son los de las ramas de fuera en el orden en que aparecieron: el de sus
// colores.
func nombresDeRamas(ramas []*rama) []string {
	r := slices.SortedFunc(slices.Values(ramas), func(a, b *rama) int { return a.k - b.k })
	return mapear(r[:min(len(r), len(ColoresSerie))], func(x *rama) string { return x.nombre })
}

func graficoRectangulos(g Grafico, fu fuenteGrafico, _ Textos) *graficoEspecial {
	ramas := jerarquia(fu, g.ByRow)
	if len(ramas) == 0 {
		return nil
	}
	return &graficoEspecial{nombresDeRamas(ramas), func(w, h float64) []Marca {
		var out []Marca
		grupos := cuadros(mapear(ramas, func(x *rama) float64 { return x.valor }), losa{4, 4, w - 8, h - 8})
		for i, rm := range ramas {
			hojas := rm.hojas(nil)
			slices.SortStableFunc(hojas, func(a, b hojaRama) int { return cmp.Compare(b.valor, a.valor) })
			c, m := grupos[i], 0.0
			if len(hojas) > 1 {
				m = 1 // un grupo se separa más que sus hojas
			}
			piezas := cuadros(mapear(hojas, func(x hojaRama) float64 { return x.valor }),
				losa{c.x + m, c.y + m, max(0, c.w-float64(2*m)), max(0, c.h-float64(2*m))})
			for j, hoja := range hojas {
				p := piezas[j]
				pw, ph := p.w-1.5, p.h-1.5
				if pw <= 0 || ph <= 0 {
					continue
				}
				ruta := slices.DeleteFunc(slices.Clone(hoja.ruta), func(s string) bool { return s == "" })
				out = append(out, Marca{
					K: "rect", X: cent(p.x + 0.75), Y: cent(p.y + 0.75), W: cent(pw), H: cent(ph), Fill: colorRama(g, rm.k),
					Title: strings.Join(ruta, " · ") + ": " + g.num(hoja.valor),
				})
				caben := int(math.Floor((pw - 6) / 4.5))
				if caben < 3 || ph < 12 {
					continue
				}
				nombre := ""
				if len(ruta) > 0 {
					nombre = ruta[len(ruta)-1]
				}
				out = append(out, textoEn(p.x+4, p.y+10.5, recortarRotulo(nombre, caben), 8, papelGrafico, "start"))
				if g.Labels && ph >= 22 {
					out = append(out, textoEn(p.x+4, p.y+20, recortarRotulo(g.num(hoja.valor), caben), 8, papelGrafico, "start"))
				}
			}
		}
		return out
	}}
}

// anillo es un trozo de anillo entre dos radios y dos ángulos. La vuelta entera va en dos
// mitades: un arco que acaba donde empieza no se pinta.
func anillo(cx, cy, r0, r1, a, b float64) string {
	en := func(r, ang float64) string {
		return punto(cx+float64(r*math.Cos(ang)), cy+float64(r*math.Sin(ang)))
	}
	arco := func(r, hasta float64, grande bool, sentido string) string {
		g := "0"
		if grande {
			g = "1"
		}
		return "A" + Num(cent(r)) + " " + Num(cent(r)) + " 0 " + g + " " + sentido + " " + en(r, hasta)
	}
	if b-a > 1.999*math.Pi {
		m := a + math.Pi
		return "M" + en(r1, a) + arco(r1, m, false, "1") + arco(r1, a, false, "1") + "ZM" + en(r0, a) + arco(r0, m, false, "0") + arco(r0, a, false, "0") + "Z"
	}
	grande := b-a > math.Pi
	return "M" + en(r1, a) + arco(r1, b, grande, "1") + "L" + en(r0, b) + arco(r0, a, grande, "0") + "Z"
}

func graficoSolar(g Grafico, fu fuenteGrafico, _ Textos) *graficoEspecial {
	ramas := jerarquia(fu, g.ByRow)
	if len(ramas) == 0 {
		return nil
	}
	niveles, total := 0, 0.0
	for _, r := range ramas {
		niveles = max(niveles, r.fondo())
		total += r.valor
	}
	return &graficoEspecial{nombresDeRamas(ramas), func(w, h float64) []Marca {
		var out, rotulos []Marca
		cx, cy := w/2, h/2
		radio := min(w, h)/2 - 8
		hueco := float64(radio * 0.24)
		grueso := (radio - hueco) / float64(niveles)
		var pintar func(nodos []*rama, d int, a float64, ruta string)
		pintar = func(nodos []*rama, d int, a float64, ruta string) {
			for _, n := range nodos {
				b := a + float64(n.valor/total*2*math.Pi)
				nombre := unirNoVacios(" · ", ruta, n.nombre)
				if n.nombre != "" {
					r0 := hueco + float64(grueso*float64(d))
					out = append(out, Marca{
						K: "path", D: anillo(cx, cy, r0, r0+grueso, a, b), Fill: colorRama(g, n.k), Stroke: papelGrafico, SW: 1.5,
						Title: nombre + ": " + g.num(n.valor) + " (" + g.num(n.valor/total*100) + " %)",
					})
					rm := r0 + grueso/2
					largo := float64((b - a) * rm)
					caben := int(math.Floor((min(float64(grueso*1.6), largo) - 4) / 4.5))
					if caben >= 3 && largo >= 12 {
						t := n.nombre
						if g.Labels {
							t = g.num(n.valor)
						}
						rotulos = append(rotulos, textoEn(cx+float64(rm*math.Cos((a+b)/2)), cy+float64(rm*math.Sin((a+b)/2))+3,
							recortarRotulo(t, caben), 8, papelGrafico, "middle"))
					}
				}
				pintar(n.hijas, d+1, a, nombre)
				a = b
			}
		}
		pintar(ramas, 0, -math.Pi/2, "")
		return append(out, rotulos...)
	}}
}

// ---- burbujas ----

// conAire es una escala con sitio a los lados: que una burbuja no se salga.
func conAire(vs []float64) escalaEje {
	lo, hi := slices.Min(vs), slices.Max(vs)
	aire := float64((hi - lo) * 0.1)
	if hi <= lo {
		aire = float64(math.Abs(hi) * 0.1)
		if aire == 0 {
			aire = 1
		}
	}
	return escalaBonita(lo-aire, hi+aire)
}

type burbuja struct{ x, y, t float64 }

// graficoBurbujas: la primera columna es la X; las demás van de dos en dos, la Y y el tamaño.
func graficoBurbujas(g Grafico, fu fuenteGrafico, _ Textos) *graficoEspecial {
	xy := extraerXY(fu.r, fu.get, g.ByRow)
	var series [][]burbuja
	var nombres []string
	var xs, ys []float64
	mayor := 0.0
	for c := 0; c < len(xy.Series) && len(series) < len(ColoresSerie); c += 2 {
		var puntos []burbuja
		for i, x := range xy.X {
			p := burbuja{x, xy.Series[c].Valores[i], 1}
			if c+1 < len(xy.Series) {
				p.t = xy.Series[c+1].Valores[i]
			}
			if finito(p.x) && finito(p.y) && finito(p.t) && p.t > 0 {
				puntos = append(puntos, p)
				xs, ys, mayor = append(xs, p.x), append(ys, p.y), max(mayor, p.t)
			}
		}
		series, nombres = append(series, puntos), append(nombres, xy.Series[c].Nombre)
	}
	if len(xs) == 0 {
		return nil
	}
	return &graficoEspecial{nombres, func(w, h float64) []Marca {
		var rotulos []Marca
		f := marcoPara(g, w, h, padDer)
		ex, ey := conAire(xs), conAire(ys)
		xDe := func(v float64) float64 { return proyectar(v, ex.Min, ex.Max, f.l, f.W-f.r) }
		out := ejeValores(g, f, ey, f.y(ey, ey.Min), titulosEje(g, f))
		for _, v := range ex.Marcas {
			out = append(out, textoEn(xDe(v), f.H-f.b+14, g.num(v), 9, Apagado, "middle"))
		}
		// La mayor mide de ancho la cuarta parte del lado corto, como en Excel; el área, no el
		// radio, es lo que va con el tamaño.
		radio := min(f.ancho(), f.alto()) / 8
		for k, puntos := range series {
			// Las grandes debajo: una pequeña no se queda tapada.
			orden := slices.Clone(puntos)
			slices.SortStableFunc(orden, func(a, b burbuja) int { return cmp.Compare(b.t, a.t) })
			for _, p := range orden {
				out = append(out, Marca{
					K: "circle", CX: cent(xDe(p.x)), CY: cent(f.y(ey, p.y)), R: cent(max(1, float64(radio*math.Sqrt(p.t/mayor)))),
					Fill: ColorSerie(g, k), Op: 0.6, Stroke: papelGrafico, SW: 1,
					Title: nombres[k] + ": (" + g.num(p.x) + ", " + g.num(p.y) + ") · " + g.num(p.t),
				})
				if g.Labels {
					rotulos = append(rotulos, textoEn(xDe(p.x), f.y(ey, p.y)+3, g.num(p.t), 8, Apagado, "middle"))
				}
			}
		}
		return append(out, rotulos...)
	}}
}

// ---- cotizaciones ----

type diaBolsa struct {
	i                        int
	nombre                   string
	abre, alto, bajo, cierra float64
}

// graficoCotizaciones: tres columnas son máximo, mínimo y cierre; cuatro, apertura, máximo,
// mínimo y cierre, en velas.
func graficoCotizaciones(g Grafico, fu fuenteGrafico, t Textos) *graficoEspecial {
	d := extraerDatosCon(fu.r, fu.get, g.ByRow, fu.ver, lecturaDatos{vacio: math.NaN()})
	if len(d.Series) < 3 {
		return nil
	}
	velas := len(d.Series) >= 4
	cols, nombres := []int{2, 0, 1, 2}, []string{d.Series[2].Nombre}
	if velas {
		cols, nombres = []int{0, 1, 2, 3}, []string{t.Sube, t.Baja}
	}
	var dias []diaBolsa
	var vals []float64
	for i, n := range d.Rotulos {
		v := mapear(cols, func(c int) float64 { return d.Series[c].Valores[i] })
		if slices.ContainsFunc(v, func(x float64) bool { return !finito(x) }) {
			continue
		}
		dias = append(dias, diaBolsa{i, n, v[0], v[1], v[2], v[3]})
		vals = append(vals, v...)
	}
	if len(dias) == 0 {
		return nil
	}
	return &graficoEspecial{nombres, func(w, h float64) []Marca {
		var rotulos []Marca
		f := marcoPara(g, w, h, padDer)
		e := escalaDe(vals, false)
		out := ejeValores(g, f, e, f.y(e, e.Min), titulosEje(g, f))
		hueco := f.ancho() / float64(len(d.Rotulos))
		ancho := min(24, max(2, float64(hueco*grupoColumnas)-2))
		for _, x := range dias {
			cx := f.l + float64(hueco*(float64(x.i)+0.5))
			y, y0 := f.y(e, x.cierra), f.y(e, x.abre)
			cotas := []float64{x.alto, x.bajo, x.cierra}
			cuerpo := Marca{K: "rect", X: cent(cx), Y: cent(y - 1), W: cent(ancho / 2), H: 2, Fill: ColorSerie(g, 0)}
			if velas {
				cotas = []float64{x.abre, x.alto, x.bajo, x.cierra}
				cuerpo.X, cuerpo.Y, cuerpo.W, cuerpo.H = cent(cx-ancho/2), cent(min(y, y0)), cent(ancho), cent(max(1, math.Abs(y-y0)))
				if x.cierra < x.abre {
					cuerpo.Fill = ColorSerie(g, 1)
				}
			}
			cuerpo.Title = x.nombre + ": " + strings.Join(mapear(cotas, g.num), " · ")
			out = append(out, rectaEn(cx, f.y(e, x.alto), cx, f.y(e, x.bajo), cuerpo.Fill), cuerpo)
			if g.Labels {
				rotulos = append(rotulos, textoEn(cx, f.y(e, x.alto)-3, g.num(x.cierra), 8, Apagado, "middle"))
			}
		}
		return append(rotulosCategoria(d.Rotulos, f, out), rotulos...)
	}}
}

// EsEspecial dice si el tipo es de los que calculan lo que pintan (cascada, histograma…).
func EsEspecial(tipo string) bool { return especiales[tipo] != nil }

// especiales son `ESPECIALES`: quién pinta cada tipo.
var especiales = map[string]func(Grafico, fuenteGrafico, Textos) *graficoEspecial{
	"waterfall": graficoCascada,
	"histogram": graficoHistograma,
	"pareto":    graficoPareto,
	"funnel":    graficoEmbudo,
	"box":       graficoCajas,
	"treemap":   graficoRectangulos,
	"sunburst":  graficoSolar,
	"bubble":    graficoBurbujas,
	"stock":     graficoCotizaciones,
}

// ---- el gráfico dinámico ----

// DatosDeDinamica es `pivotChartData`: lo escrito en la tabla dinámica, sin sus subtotales ni
// sus totales. Falso si la tabla no tiene valores.
func DatosDeDinamica(p analisis.Dinamica, get func(c, f int) formula.Value, ver func(c, f int) string, sangria func(c, f int) int) (Datos, bool) {
	cuerpo, ok := analisis.LeerCuerpo(p, ver, sangria)
	if !ok {
		return Datos{}, false
	}
	d := Datos{Rotulos: cuerpo.Rotulos}
	for i, c := range cuerpo.Columnas {
		s := Serie{Nombre: cuerpo.Nombres[i]}
		for _, f := range cuerpo.Filas {
			x, _ := numeroFinito(get(c, f))
			if !finito(x) {
				x = 0
			}
			s.Valores = append(s.Valores, x)
		}
		d.Series = append(d.Series, s)
	}
	return d, true
}
