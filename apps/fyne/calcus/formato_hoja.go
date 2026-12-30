// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # El formato de varias celdas a la vez (`sheets/formatoHoja.ts`)
//
// Los bordes lado a lado, los estilos de celda con nombre, copiar el formato de un sitio a
// otro (la brocha y «pegar solo el formato») y lo que crece una fila al girar el texto.
// Puro: cada cosa dice qué le toca a cada celda y el libro lo escribe en una operación.

// LadosBorde es LADOS_BORDE, en su orden: qué líneas del rango.
var LadosBorde = []string{"all", "outer", "inner", "t", "b", "l", "r", "h", "v", "none"}

// ordenBorde es `OrdenBorde`. Sin color, el del tema; sin trazo, la línea fina.
type ordenBorde struct {
	Lado  string `json:"side"`
	Color string `json:"color,omitempty"`
	Trazo string `json:"stroke,omitempty"`
}

func saneaBorde(texto string) (ordenBorde, bool) {
	var c struct{ Side, Color, Stroke any }
	if json.Unmarshal([]byte(texto), &c) != nil {
		return ordenBorde{}, false
	}
	o := ordenBorde{}
	o.Lado, _ = c.Side.(string)
	if !contiene(LadosBorde, o.Lado) {
		return ordenBorde{}, false
	}
	if s, _ := c.Color.(string); reHex.MatchString(s) {
		o.Color = s
	}
	if s, _ := c.Stroke.(string); contiene(Trazos, s) {
		o.Trazo = s
	}
	return o, true
}

// fundirBorde es el borde de la celda (c, f) del rango tras la orden: los lados que toca se
// cambian enteros (trazo y color) y los demás se quedan como estaban.
func fundirBorde(b Bordes, o ordenBorde, c, f int, rc formula.Rect) Bordes {
	if o.Lado == "none" {
		return Bordes{}
	}
	contorno := o.Lado == "all" || o.Lado == "outer"
	dentro := o.Lado == "all" || o.Lado == "inner"
	toca := func(filo bool, lado, eje string) bool {
		if filo {
			return contorno || o.Lado == lado
		}
		return dentro || o.Lado == eje
	}
	if toca(f == rc.R1, "t", "h") {
		b.T, b.TC, b.TS = true, o.Color, o.Trazo
	}
	if toca(f == rc.R2, "b", "h") {
		b.B, b.BC, b.BS = true, o.Color, o.Trazo
	}
	if toca(c == rc.C1, "l", "v") {
		b.L, b.LC, b.LS = true, o.Color, o.Trazo
	}
	if toca(c == rc.C2, "r", "v") {
		b.R, b.RC, b.RS = true, o.Color, o.Trazo
	}
	return b
}

// EstilosCelda es ESTILOS_CELDA, en su orden.
var EstilosCelda = []string{"normal", "good", "bad", "neutral", "title", "total", "input"}

// definicionEstilo es DEFINICION_ESTILO: lo que pone cada uno. Bueno, malo y neutral llevan
// además un borde izquierdo distinto (grueso, doble y a trazos): el color no puede ser lo
// único que los distinga.
var definicionEstilo = map[string]struct {
	negrita bool
	e       Estilo
}{
	"normal":  {},
	"good":    {false, Estilo{Relleno: "#DCFCE7", Tinta: "#166534", Bordes: Bordes{L: true, LS: "medium", LC: "#166534"}}},
	"bad":     {false, Estilo{Relleno: "#FEE2E2", Tinta: "#991B1B", Bordes: Bordes{L: true, LS: "double", LC: "#991B1B"}}},
	"neutral": {false, Estilo{Relleno: "#FEF3C7", Tinta: "#92400E", Bordes: Bordes{L: true, LS: "dashed", LC: "#92400E"}}},
	"title":   {true, Estilo{Tam: 14, Bordes: Bordes{B: true, BS: "medium"}}},
	"total":   {true, Estilo{Bordes: Bordes{T: true, B: true, BS: "double"}}},
	"input":   {false, Estilo{Relleno: "#FFEDD5", Tinta: "#0A0A0A", Bordes: Bordes{T: true, R: true, B: true, L: true}}},
}

// conEstiloDeCelda es el estilo de una celda al ponerle uno con nombre: cambia la letra, los
// colores y los bordes; conserva la alineación, el ajuste, el giro y la protección.
func conEstiloDeCelda(previo Estilo, nombre string) Estilo {
	d := definicionEstilo[nombre].e
	previo.Fuente, previo.Tam, previo.Tinta, previo.Relleno = d.Fuente, d.Tam, d.Tinta, d.Relleno
	previo.Subraya, previo.Raya, previo.Tacha, previo.Bordes = false, "", false, d.Bordes
	previo.Tema = ""
	return previo
}

// estiloCopiado es el estilo que deja la brocha: el de origen, con la protección de la
// celda de destino.
func estiloCopiado(origen, destino Estilo) Estilo {
	origen.Bloqueada, origen.Oculta, origen.Tema = destino.Bloqueada, destino.Oculta, ""
	return origen
}

// destinoDeFormato es dónde cae el formato de un origen de `ancho` × `alto`: si se eligió
// una sola celda, del tamaño del origen; si no, el rango elegido, repitiendo el origen en
// mosaico.
func destinoDeFormato(rc formula.Rect, ancho, alto int) formula.Rect {
	if rc.C1 == rc.C2 && rc.R1 == rc.R2 {
		rc.C2, rc.R2 = rc.C1+ancho-1, rc.R1+alto-1
	}
	return rc
}

// altoGirado es el alto que pide un texto de `ancho` × `alto` girado `grados`.
func altoGirado(ancho, alto float64, grados int) float64 {
	a := math.Abs(float64(grados)) * math.Pi / 180
	return math.Ceil(float64(math.Sin(a)*ancho) + float64(math.Cos(a)*alto))
}
