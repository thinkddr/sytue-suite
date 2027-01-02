// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package figuras es la geometría de lo que se dibuja en una diapositiva, en un documento y en
// una hoja y no es texto: las formas (`slides/shapes.ts`), los conectores
// (`slides/connector.ts`), los gráficos (`slides/grafico.ts`) y los diagramas
// (`slides/smartart.ts`), escritos como el SVG que pone la web. Lo pintan la app nativa, que lo
// rasteriza, y la exportación a PDF, que lo pasa a sus operadores ([PDF]).
package figuras

import (
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/graficos"
)

// N2 es `round2`/`cpx`: centésimas de píxel, como escribe la web sus caminos.
func N2(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// Punto es `ShapePoint`.
type Punto = escena.Punto

// Vertices es `polygonPoints`: los vértices de las formas POLIGONALES; vacío para las
// demás, que se pintan con su primitiva.
func Vertices(forma string, w, h float64) []Punto { return escena.Poligono(forma, w, h) }

// Acotar es `clamp`.
func Acotar(n, lo, hi float64) float64 { return min(hi, max(lo, n)) }

// PuntosSVG es `polygonAttr`.
func PuntosSVG(pts []Punto) string {
	partes := make([]string, len(pts))
	for i, p := range pts {
		partes[i] = N2(p.X) + "," + N2(p.Y)
	}
	return strings.Join(partes, " ")
}

// Cilindro son los trazados de un cilindro.
type Cilindro struct{ cuerpo, costura string }

// MedidasCilindro son los del que cabe en una caja de w×h.
func MedidasCilindro(w, h float64) Cilindro {
	cuerpo, costura := escena.Cilindro(0, 0, w, h)
	return Cilindro{cuerpo, costura}
}

// Cuerpo es `cylinderBodyPath`: el cuerpo, con la tapa de arriba por detrás y la de abajo por
// delante.
func (d Cilindro) Cuerpo() string { return d.cuerpo }

// Costura es `cylinderSeamPath`: el arco frontal de la tapa de arriba.
func (d Cilindro) Costura() string { return d.costura }

// Paleta es CONTENT_PALETTE: los colores que la persona aplica a SU documento. No son
// tokens de interfaz y por eso van en hex, y en hex se guardan en el modelo.
var Paleta = []string{
	"#0A0A0A", "#475569", "#94A3B8", "#FFFFFF", "#F97316", "#DC2626",
	"#D97706", "#16A34A", "#2563EB", "#7C3AED", "#DB2777", "#0D9488",
}

// Los colores del gráfico. Series es CHART_SERIES, el subconjunto AA de CONTENT_PALETTE
// en su orden: más series que colores no se pintan, como en la web.
var Series = []string{"#2563EB", "#DC2626", "#16A34A", "#7C3AED", "#D97706", "#DB2777", "#0D9488"}

const (
	Apagado  = "#475569" // CHART_MUTED = CONTENT_PALETTE[1]
	Eje      = "#94A3B8" // CHART_AXIS = CONTENT_PALETTE[2]
	Reticula = "#E2E8F0" // CHART_GRID = HIGHLIGHT_PALETTE[6]
)

// Serie, Celda y Datos leen la rejilla de un gráfico (`apps/nucleo/office/graficos`).
type Serie = graficos.Serie

// Celda es el valor de una celda: su número, su texto y si es un número.
func Celda(crudo string) (float64, string, bool) { return graficos.Celda(crudo) }

// Datos son los rótulos y las series de la rejilla entera.
func Datos(rejilla [][]string) ([]string, []Serie) { return graficos.Datos(rejilla) }

// Escala es `Scale`.
type Escala struct {
	Min, Max float64
	Marcas   []float64
}

// Marcas es `niceTicks`: paso 1·2·5×10^k con unas cuatro divisiones.
func Marcas(lo, hi float64) Escala {
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo == hi {
		switch {
		case hi > 0:
			lo = 0
		case hi < 0:
			hi = 0
		default:
			hi = 1
		}
	}
	bruto := (hi - lo) / 4
	mag := math.Pow(10, math.Floor(math.Log10(bruto)))
	norm := bruto / mag
	paso := mag
	switch {
	case norm > 5:
		paso = 10 * mag
	case norm > 2:
		paso = 5 * mag
	case norm > 1:
		paso = 2 * mag
	}
	base := math.Floor(lo/paso) * paso
	n := int(math.Round((math.Ceil(hi/paso)*paso - base) / paso))
	marcas := make([]float64, 0, n+1)
	for i := 0; i <= n; i++ {
		v, _ := strconv.ParseFloat(strconv.FormatFloat(base+float64(i)*paso, 'g', 12, 64), 64)
		marcas = append(marcas, v)
	}
	return Escala{Min: marcas[0], Max: marcas[n], Marcas: marcas}
}

// Numero es CHART_NUM: `Intl.NumberFormat('es-ES', { maximumFractionDigits: 2 })`.
// Es-ES FIJO, como en la web: el gráfico no cambia con el idioma de quien lo mira.
func Numero(v float64) string {
	return i18n.FormatNumber("es", math.Round(v*100)/100)
}

// Ancla es el `text-anchor` de un rótulo del SVG.
type Ancla uint8

// Los tres anclajes que usan el gráfico y el diagrama.
const (
	AnclaInicio Ancla = iota
	AnclaMedio
	AnclaFin
)

// Rotulo es un `<text>` del SVG, que `oksvg` no pinta: lo coloca quien pinta en su
// línea base. X e Y en px de la caja; Y es la LÍNEA BASE, como en SVG.
type Rotulo struct {
	Texto string
	X, Y  float64
	Tam   float64
	Ancla Ancla
	Color string
}

// TintaLegible es LOW_CONTRAST de temas.ts: el contraste por debajo del cual una tinta no se lee.
const TintaLegible = 3.0

// Contraste es la razón de contraste de WCAG 2 (de 1 a 21) entre dos «#RRGGBB» o «RRGGBB»; false si
// alguno no lo es.
func Contraste(a, b string) (float64, bool) {
	la, okA := luzWCAG(a)
	lb, okB := luzWCAG(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05), okA && okB
}

func luzWCAG(color string) (float64, bool) {
	hex := strings.TrimPrefix(color, "#")
	n, err := strconv.ParseUint(hex, 16, 32)
	if len(hex) != 6 || err != nil {
		return 0, false
	}
	canal := func(c uint64) float64 {
		x := float64(c) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*canal(n>>16&0xff) + 0.7152*canal(n>>8&0xff) + 0.0722*canal(n&0xff), true
}

// TintaSobre es `tintaDeForma`: esa tinta si se lee sobre el relleno (o si no hay relleno) y, si no,
// la blanca o la negra, la que más contraste. Sobre un degradado, la que se lee sobre su color medio.
func TintaSobre(relleno, tinta string) string {
	relleno = escena.ColorMedio(relleno)
	c, ok := Contraste(relleno, tinta)
	if !ok || c >= TintaLegible {
		return tinta
	}
	blanco, _ := Contraste("#FFFFFF", relleno)
	negro, _ := Contraste(Paleta[0], relleno)
	if blanco >= negro {
		return "#FFFFFF"
	}
	return Paleta[0]
}
