// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Ordenar por varias claves (`sheets/ordenar.ts`)
//
// Qué filas quedan en qué orden. Puro: el libro mueve las celdas en una sola operación
// (`moverFilas`). Cada clave va por el valor (el comparador de siempre, compararOrden), por el
// sitio que ocupa en una lista propia («Alta, Media, Baja») o por un color. La ordenación es
// estable: lo que empata en todas las claves se queda como estaba. De izquierda a derecha es lo
// mismo cambiando filas por columnas.

const (
	maxClaves     = 8   // claves como mucho: más no las entiende nadie, y son las de un panel
	maxListaOrden = 200 // elementos de una lista propia
	porRelleno    = "fill"
	porLetra      = "color"
	porIcono      = "icon" // el del formato condicional
	maxFilasEje   = 100    // filas por las que se puede ordenar de izquierda a derecha
)

// claveOrden es una columna de la hoja (0 = A) por la que se ordena; de izquierda a derecha,
// la fila.
type claveOrden struct {
	Col  int  `json:"col"`
	Desc bool `json:"desc,omitempty"`
	// Por es porRelleno, porLetra o porIcono: las celdas de ese Color (o de ese Icono) van al
	// principio; con Desc, al final.
	Por   string `json:"by,omitempty"`
	Color string `json:"color,omitempty"`
	Icono string `json:"icon,omitempty"`
	// Lista son los valores en su orden: lo que no está va detrás, de menor a mayor.
	Lista []string `json:"list,omitempty"`
}

// ordenFilas es `OrdenFilas`. Con Cabecera, la primera fila no se mueve; con Columnas se
// mueven las columnas y las claves son filas.
type ordenFilas struct {
	Cabecera bool         `json:"header"`
	Columnas bool         `json:"across,omitempty"`
	Claves   []claveOrden `json:"keys"`
}

func plano(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// saneaLista son los elementos de una lista propia, sin blancos ni repetidos.
func saneaLista(v any) []string {
	xs, _ := v.([]any)
	vistos := map[string]bool{}
	var out []string
	for _, x := range xs {
		s, _ := x.(string)
		if p := plano(s); p != "" && !vistos[p] && len(out) < maxListaOrden {
			vistos[p] = true
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

// saneaOrden es la orden saneada contra el rango: claves de dentro y sin repetir; false si
// no queda ninguna.
func saneaOrden(texto string, rc formula.Rect) (ordenFilas, bool) {
	var c struct {
		Cabecera any `json:"header"`
		Columnas any `json:"across"`
		Claves   []struct {
			Col, Desc, By, Color, Icon, List any
		} `json:"keys"`
	}
	if json.Unmarshal([]byte(texto), &c) != nil {
		return ordenFilas{}, false
	}
	o := ordenFilas{Cabecera: c.Cabecera == true, Columnas: c.Columnas == true}
	desde, hasta := rc.C1, rc.C2
	if o.Columnas {
		desde, hasta = rc.R1, rc.R2
	}
	for _, k := range c.Claves {
		n, ok := k.Col.(float64)
		if !ok || n != math.Trunc(n) || n < float64(desde) || n > float64(hasta) || len(o.Claves) >= maxClaves {
			continue
		}
		clave := claveOrden{Col: int(n), Desc: k.Desc == true}
		if por, _ := k.By.(string); por == porRelleno || por == porLetra {
			color, _ := k.Color.(string)
			if !reHex.MatchString(color) {
				continue
			}
			clave.Por, clave.Color = por, strings.ToLower(color)
		} else if por == porIcono {
			icono, _ := k.Icon.(string)
			if !reIcono.MatchString(icono) {
				continue
			}
			clave.Por, clave.Icono = por, icono
		} else {
			clave.Lista = saneaLista(k.List)
		}
		if !slices.ContainsFunc(o.Claves, clave.igual) {
			o.Claves = append(o.Claves, clave)
		}
	}
	return o, len(o.Claves) > 0
}

// igual dice si las dos ordenan por lo mismo: una columna solo ordena una vez por sus valores,
// y una por cada color o icono.
func (k claveOrden) igual(o claveOrden) bool {
	return k.Col == o.Col && k.Por == o.Por && k.Color == o.Color && k.Icono == o.Icono
}

// celdaOrden es lo que se mira de una celda para ordenarla.
type celdaOrden struct {
	v     formula.Value
	color string // el que mira su clave, o el icono, si va por ellos
}

// muestra es el color o el icono por el que va la clave; ponMuestra lo cambia.
func (k claveOrden) muestra() string { return cmp.Or(k.Color, k.Icono) }

func (k *claveOrden) ponMuestra(s string) {
	if k.Color, k.Icono = s, ""; k.Por == porIcono {
		k.Color, k.Icono = "", s
	}
}

// colorQueOrdena es el color (o el icono) de un estilo que mira una clave.
func colorQueOrdena(e estiloVisto, por string) string {
	switch por {
	case porRelleno:
		return strings.ToLower(e.Relleno)
	case porIcono:
		return e.icono
	}
	return strings.ToLower(e.Tinta)
}

// comparador dice cómo quedan dos celdas según la clave.
func (k claveOrden) comparador() func(a, b celdaOrden) int {
	dir := 1
	if k.Desc {
		dir = -1
	}
	if k.Por != "" {
		es := func(x celdaOrden) int {
			if x.color == k.muestra() {
				return 0
			}
			return 1
		}
		return func(a, b celdaOrden) int { return dir * (es(a) - es(b)) }
	}
	if len(k.Lista) == 0 {
		return func(a, b celdaOrden) int { return compararOrden(a.v, b.v, dir) }
	}
	sitio := map[string]int{}
	for i, x := range k.Lista {
		sitio[plano(x)] = i
	}
	return func(a, b celdaOrden) int {
		x, enX := sitio[plano(formula.Display(a.v))]
		y, enY := sitio[plano(formula.Display(b.v))]
		switch {
		case enX && enY:
			return dir * (x - y)
		case enX:
			return -1
		case enY:
			return 1
		}
		return compararOrden(a.v, b.v, 1)
	}
}

// filasOrdenadas son las filas dadas, en el orden que piden las claves; de izquierda a derecha,
// las columnas: `valor` y `estilo` reciben la clave y la fila, en ese orden.
func filasOrdenadas(filas []int, claves []claveOrden, valor func(c, f int) formula.Value, estilo func(c, f int) estiloVisto) []int {
	type conCeldas struct {
		f int
		x []celdaOrden
	}
	xs := mapear(filas, func(f int) conCeldas {
		return conCeldas{f, mapear(claves, func(k claveOrden) celdaOrden {
			c := celdaOrden{v: valor(k.Col, f)}
			if k.Por != "" {
				c.color = colorQueOrdena(estilo(k.Col, f), k.Por)
			}
			return c
		})}
	})
	comparan := mapear(claves, claveOrden.comparador)
	slices.SortStableFunc(xs, func(a, b conCeldas) int {
		for i, compara := range comparan {
			if d := compara(a.x[i], b.x[i]); d != 0 {
				return d
			}
		}
		return 0
	})
	return mapear(xs, func(x conCeldas) int { return x.f })
}

// loQueHay es lo que hay en una columna (o en una fila) por lo que se puede ordenar: sus
// valores, en el orden en que aparecen, y sus colores y sus iconos, por la clave que los mira.
type loQueHay struct {
	valores []string
	colores map[string][]string
}

func queHay(n int, celda func(i int) (formula.Value, estiloVisto)) loQueHay {
	h := loQueHay{colores: map[string][]string{}}
	valores := map[string]bool{}
	for i := range n {
		v, e := celda(i)
		if s := strings.TrimSpace(formula.Display(v)); s != "" && len(h.valores) < maxListaOrden && !valores[plano(s)] {
			valores[plano(s)] = true
			h.valores = append(h.valores, s)
		}
		for _, por := range []string{porRelleno, porLetra, porIcono} {
			if c := colorQueOrdena(e, por); c != "" && !slices.Contains(h.colores[por], c) {
				h.colores[por] = append(h.colores[por], c)
			}
		}
	}
	return h
}

// listaSugerida es la de las conocidas (días y meses) que lleva alguno de esos valores; si
// ninguna, esos valores, para ponerlos en orden.
func listaSugerida(valores []string, conocidas [][]string) []string {
	hay := conjuntoDe(mapear(valores, plano))
	for _, l := range conocidas {
		if slices.ContainsFunc(l, func(x string) bool { return hay[plano(x)] }) {
			return l
		}
	}
	return valores
}

func mapear[A, B any](xs []A, f func(A) B) []B {
	out := make([]B, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// pareceCabecera dice si la primera fila del rango son encabezados: sí cuando es todo texto
// y, en alguna columna, lo de debajo no lo es. Una tabla que es toda texto no se puede
// saber: la persona lo marca.
func pareceCabecera(rc formula.Rect, valor func(c, f int) formula.Value) bool {
	if rc.R2 <= rc.R1 {
		return false
	}
	distinta := false
	for c := rc.C1; c <= rc.C2; c++ {
		if s, ok := valor(c, rc.R1).(string); !ok || s == "" {
			return false
		}
		if _, texto := valor(c, rc.R1+1).(string); !texto {
			distinta = true
		}
	}
	return distinta
}
