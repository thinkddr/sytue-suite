// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import "strings"

// Pieza es un trazado de una forma de Diapos o de Calcus: su contorno o, si es Abierta, una línea
// que no se rellena.
type Pieza struct {
	D        string
	Abierta  bool
	Picuda   bool // las esquinas, en punta; si no, redondas
	Romos    bool // los extremos, redondos
	Continua bool // no lleva las rayas del trazo
}

// rayas son los tipos de trazo en múltiplos del grosor: raya, hueco… Los de OOXML.
var rayas = map[string][]float64{"dash": {4, 3}, "dot": {1, 3}, "dashDot": {4, 3, 1, 3}}

// Rayas son las de ese trazo con ese grosor, en px; ninguna si es continuo.
func Rayas(raya string, grosor float64) []float64 {
	d := rayas[raya]
	out := make([]float64, len(d))
	for i, n := range d {
		out[i] = n * grosor
	}
	return out
}

// MargenDeTrazo es lo que hay que meter hacia dentro el dibujo de una forma para que un borde más
// grueso que el de serie no se salga de la caja.
func MargenDeTrazo(grosor float64) float64 { return max(0, grosor/2-1) }

// PiezasDeForma es `FormaSvg` de la web: los trazados de una forma en una caja de w×h px.
func PiezasDeForma(forma string, w, h, grosor float64, raya string) []Pieza {
	e := MargenDeTrazo(grosor)
	iw, ih := max(1, w-2*e), max(1, h-2*e)
	if pts := Poligono(forma, iw, ih); len(pts) > 0 {
		var b strings.Builder
		for i, p := range pts {
			b.WriteString(map[bool]string{true: "M", false: "L"}[i == 0] + s2(p.X+e) + " " + s2(p.Y+e))
		}
		return []Pieza{{D: b.String() + "Z"}}
	}
	if cuerpo, lineas, ok := trazadoDesde(e, forma, iw, ih); ok {
		var out []Pieza
		if cuerpo != "" {
			out = append(out, Pieza{D: cuerpo})
		}
		if lineas != "" {
			out = append(out, Pieza{D: lineas, Abierta: true, Romos: len(rayas[raya]) == 0})
		}
		return out
	}
	switch forma {
	case "cylinder":
		cuerpo, costura := Cilindro(e, e, iw, ih)
		return []Pieza{{D: cuerpo}, {D: costura, Abierta: true, Romos: true}}
	case "ellipse":
		rx, ry := max(1, iw/2-1), max(1, ih/2-1)
		arco := "A" + s2(rx) + " " + s2(ry) + " 0 1 1 "
		return []Pieza{{D: "M" + s2(w/2+rx) + " " + s2(h/2) + arco + s2(w/2-rx) + " " + s2(h/2) + arco + s2(w/2+rx) + " " + s2(h/2) + "Z"}}
	case "line", "arrow":
		x0 := max(2, grosor/2)
		// Un extremo redondeado se comería los huecos de un trazo discontinuo.
		out := []Pieza{{D: "M" + s2(x0) + " " + s2(h/2) + "L" + s2(w-x0) + " " + s2(h/2), Abierta: true, Romos: len(rayas[raya]) == 0}}
		if forma == "arrow" {
			out = append(out, puntaDeLinea(w-x0, h, grosor, -1))
		}
		return out
	}
	return []Pieza{{D: "M" + s2(1+e) + " " + s2(1+e) + "h" + s2(max(1, iw-2)) + "v" + s2(max(1, ih-2)) + "h" + s2(-max(1, iw-2)) + "Z", Picuda: true}}
}

// PuntaAlPrincipio es la que lleva, además o en vez de la del final, una línea en una caja de alto h.
func PuntaAlPrincipio(h, grosor float64) Pieza { return puntaDeLinea(max(2, grosor/2), h, grosor, 1) }

// puntaDeLinea es la punta con su vértice en `x`, abierta hacia `dir`.
func puntaDeLinea(x, h, grosor, dir float64) Pieza {
	k := max(1, grosor/3)
	return Pieza{
		D:       "M" + s2(x+dir*12*k) + " " + s2(h/2-7*k) + "L" + s2(x) + " " + s2(h/2) + "L" + s2(x+dir*12*k) + " " + s2(h/2+7*k),
		Abierta: true, Romos: true, Continua: true,
	}
}
