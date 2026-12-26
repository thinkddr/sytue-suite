// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Estadísticas de una columna (`sheets/estadisticas.ts`)
//
// Cuántas celdas tiene, cuántas vacías, cuántos valores distintos, el mínimo, el máximo, la
// media y cómo se reparten.

// tramoReparto es un tramo de la distribución: de Desde a Hasta, o un Texto que se repite.
type tramoReparto struct {
	Desde *float64 `json:"desde,omitempty"`
	Hasta *float64 `json:"hasta,omitempty"`
	Texto *string  `json:"texto,omitempty"`
	N     int      `json:"n"`
}

// estadisticasColumna es `EstadisticasColumna`. Las cifras son nil si no hay números.
type estadisticasColumna struct {
	Total   int      `json:"total"`
	Vacias  int      `json:"vacias"`
	Unicos  int      `json:"unicos"`
	Numeros int      `json:"numeros"`
	Textos  int      `json:"textos"`
	Errores int      `json:"errores"`
	Suma    *float64 `json:"suma,omitempty"`
	Media   *float64 `json:"media,omitempty"`
	Mediana *float64 `json:"mediana,omitempty"`
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	// Reparto va en tramos iguales si PorTramos; si no, son los textos que más se repiten.
	Reparto   []tramoReparto `json:"reparto"`
	PorTramos bool           `json:"porTramos"` //nolint:tagliatelle // el nombre lo fija la web
}

const (
	tramosReparto     = 6
	frecuentesReparto = 6
)

// estadisticasDeColumna son las de una columna, celda a celda y en orden. Los lógicos
// cuentan como texto.
func estadisticasDeColumna(valores []formula.Value) estadisticasColumna {
	var nums []float64
	cuantos := map[string]int{}
	var orden []string // de aparición: con él se deshacen los empates
	out := estadisticasColumna{Total: len(valores), Reparto: []tramoReparto{}}
	for _, v := range valores {
		if v == "" || v == nil {
			out.Vacias++
			continue
		}
		clave := formula.Display(v)
		switch x := v.(type) {
		case formula.Error:
			out.Errores++
		case float64:
			nums = append(nums, x)
		case bool:
			clave = "FALSE"
			if x {
				clave = "TRUE"
			}
		}
		if cuantos[clave] == 0 {
			orden = append(orden, clave)
		}
		cuantos[clave]++
	}
	llenas := out.Total - out.Vacias
	out.Unicos, out.Numeros = len(cuantos), len(nums)
	out.Textos = llenas - out.Numeros - out.Errores
	out.PorTramos = len(nums)*2 >= llenas && len(nums) > 0
	if len(nums) > 0 {
		slices.Sort(nums)
		suma := 0.0
		for _, n := range nums {
			suma += n
		}
		mitad := len(nums) / 2
		mediana := nums[mitad]
		if len(nums)%2 == 0 {
			mediana = (nums[mitad-1] + nums[mitad]) / 2
		}
		out.Suma, out.Media, out.Mediana = new(redondo(suma)), new(redondo(suma/float64(len(nums)))), new(redondo(mediana))
		out.Min, out.Max = &nums[0], &nums[len(nums)-1]
		if out.PorTramos {
			out.Reparto = repartirEnTramos(nums)
		}
	}
	if !out.PorTramos {
		slices.SortStableFunc(orden, func(a, b string) int { return cmp.Compare(cuantos[b], cuantos[a]) })
		for _, texto := range orden[:min(len(orden), frecuentesReparto)] {
			out.Reparto = append(out.Reparto, tramoReparto{Texto: &texto, N: cuantos[texto]})
		}
	}
	return out
}

// repartirEnTramos son tramos iguales de [mín, máx] de unos números ordenados; el último
// incluye el máximo.
func repartirEnTramos(nums []float64) []tramoReparto {
	lo, hi := nums[0], nums[len(nums)-1]
	if lo == hi {
		return []tramoReparto{{Desde: &lo, Hasta: &hi, N: len(nums)}}
	}
	paso := (hi - lo) / tramosReparto
	out := make([]tramoReparto, tramosReparto)
	for i := range out {
		out[i].Desde = new(redondo(lo + float64(float64(i)*paso)))
		out[i].Hasta = new(redondo(lo + float64(float64(i+1)*paso)))
	}
	out[tramosReparto-1].Hasta = &hi
	for _, v := range nums {
		out[min(tramosReparto-1, int(math.Floor((v-lo)/paso)))].N++
	}
	return out
}
