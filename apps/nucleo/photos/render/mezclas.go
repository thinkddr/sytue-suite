// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import "math"

// mezclaDe son los modos de fusión, con las fórmulas del W3C (Compositing and Blending) para
// los que las tienen. `a` es lo que había y `b`, lo que pone la capa, los dos en 0..1.
func mezclaDe(modo string) func(a, b rgb) rgb {
	if f := canalACanal(modo); f != nil {
		return func(a, b rgb) rgb { return rgb{f(a[0], b[0]), f(a[1], b[1]), f(a[2], b[2])} }
	}
	switch modo {
	case "tono":
		return func(a, b rgb) rgb { return conLum(conSat(b, satDe(a)), lumDe(a)) }
	case "saturacion":
		return func(a, b rgb) rgb { return conLum(conSat(a, satDe(b)), lumDe(a)) }
	case "color":
		return func(a, b rgb) rgb { return conLum(b, lumDe(a)) }
	case "luminosidad":
		return func(a, b rgb) rgb { return conLum(a, lumDe(b)) }
	case "colormasoscuro":
		return func(a, b rgb) rgb { return elegir(a, b, lumDe(a) <= lumDe(b)) }
	case "colormasclaro":
		return func(a, b rgb) rgb { return elegir(a, b, lumDe(a) >= lumDe(b)) }
	}
	return nil
}

// canalACanal son los modos de fusión que miran cada canal por su lado.
//
//nolint:gocyclo,gocognit // una rama por modo: la ramificación ES la tabla
func canalACanal(modo string) func(a, b float64) float64 {
	fuerte := func(a, b float64) float64 {
		if b <= 0.5 {
			return 2 * a * b
		}
		return 1 - 2*(1-a)*(1-b)
	}
	quemar := func(a, b float64) float64 {
		if a >= 1 {
			return 1
		}
		if b <= 0 {
			return 0
		}
		return 1 - min(1, (1-a)/b)
	}
	esquivar := func(a, b float64) float64 {
		if a <= 0 {
			return 0
		}
		if b >= 1 {
			return 1
		}
		return min(1, a/(1-b))
	}
	reflejar := func(a, b float64) float64 {
		if b >= 1 {
			return 1
		}
		return min(1, a*a/(1-b))
	}
	switch modo {
	case "multiplicar":
		return func(a, b float64) float64 { return a * b }
	case "trama":
		return func(a, b float64) float64 { return 1 - (1-a)*(1-b) }
	case "superponer":
		return func(a, b float64) float64 { return fuerte(b, a) }
	case "luzfuerte":
		return fuerte
	case "luzsuave":
		return func(a, b float64) float64 {
			if b <= 0.5 {
				return a - (1-2*b)*a*(1-a)
			}
			d := math.Sqrt(a)
			if a <= 0.25 {
				d = ((16*a-12)*a + 4) * a
			}
			return a + (2*b-1)*(d-a)
		}
	case "luzlineal":
		return func(a, b float64) float64 { return clamp01(a + 2*b - 1) }
	case "sobreexponer":
		return esquivar
	case "subexponer":
		return quemar
	case "oscurecer":
		return func(a, b float64) float64 { return min(a, b) }
	case "aclarar":
		return func(a, b float64) float64 { return max(a, b) }
	case "diferencia":
		return func(a, b float64) float64 { return math.Abs(a - b) }
	case "exclusion":
		return func(a, b float64) float64 { return a + b - 2*a*b }
	case "sumar":
		return func(a, b float64) float64 { return min(1, a+b) }
	case "restar":
		return func(a, b float64) float64 { return max(0, a-b) }
	case "quemalineal":
		return func(a, b float64) float64 { return max(0, a+b-1) }
	case "luzviva":
		return func(a, b float64) float64 {
			if b <= 0.5 {
				return quemar(a, 2*b)
			}
			return esquivar(a, 2*b-1)
		}
	case "luzfocal":
		return func(a, b float64) float64 {
			if b <= 0.5 {
				return min(a, 2*b)
			}
			return max(a, 2*b-1)
		}
	case "mezcladura":
		return func(a, b float64) float64 {
			if a+b >= 1 {
				return 1
			}
			return 0
		}
	case "dividir":
		return func(a, b float64) float64 { return min(1, a/max(b, 1.0/255)) }
	case "media":
		return func(a, b float64) float64 { return (a + b) / 2 }
	case "negacion":
		return func(a, b float64) float64 { return 1 - math.Abs(1-a-b) }
	case "reflejo":
		return reflejar
	case "brillo":
		return func(a, b float64) float64 { return reflejar(b, a) }
	case "contranegado":
		return func(a, b float64) float64 {
			if b <= 0.5 {
				return clamp01(1 - a - 2*b*(1-2*a))
			}
			return a + (2*b-1)*(1-2*a)
		}
	}
	return nil
}

func elegir(a, b rgb, laDeDebajo bool) rgb {
	if laDeDebajo {
		return a
	}
	return b
}

func lumDe(c rgb) float64 { return luminancia(c[0], c[1], c[2]) }

func satDe(c rgb) float64 { return max(c[0], c[1], c[2]) - min(c[0], c[1], c[2]) }

func conLum(c rgb, l float64) rgb {
	sumarA(&c, l-lumDe(c))
	l = lumDe(c)
	lo, hi := min(c[0], c[1], c[2]), max(c[0], c[1], c[2])
	for i := range c {
		if lo < 0 {
			c[i] = l + (c[i]-l)*l/(l-lo+1e-9)
		}
		if hi > 1 {
			c[i] = l + (c[i]-l)*(1-l)/(hi-l+1e-9)
		}
	}
	return c
}

func conSat(c rgb, s float64) rgb {
	lo, croma := min(c[0], c[1], c[2]), satDe(c)
	if croma <= 0 {
		return rgb{}
	}
	return rgb{(c[0] - lo) / croma * s, (c[1] - lo) / croma * s, (c[2] - lo) / croma * s}
}
