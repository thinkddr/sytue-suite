// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

// margenVentana es lo que la ventana de recorte sobresale de la caja por cada
// lado, en píxeles: las aristas que el recorte añade quedan fuera de la caja.
const margenVentana = 1

// enVentana dice si todo el subcamino, relativo a la caja, cabe en la ventana.
// Un NaN no cabe: la comparación es falsa.
func enVentana(s []punto, ancho, alto float32) bool {
	for _, p := range s {
		if !(p.x >= -margenVentana && p.x <= ancho+margenVentana &&
			p.y >= -margenVentana && p.y <= alto+margenVentana) {
			return false
		}
	}
	return true
}

// recortarAVentana deja un subcamino cerrado, ya relativo a la caja, dentro de
// la ventana [-1, ancho+1] × [-1, alto+1] (Sutherland–Hodgman). El rasterizador
// de `vector` pasa las coordenadas a punto fijo de 32 bits: con una CTM enorme
// desbordaban y dividía entre cero, y con una y muy lejos recorría millones de
// filas fuera de la caja. Como la ventana es convexa, el número de vueltas de
// cada punto de dentro no cambia, y la cobertura de la caja tampoco: lo que se
// cambia por un tramo del borde de la ventana estaba fuera de ella. Los puntos
// que no son números finitos se descartan.
func recortarAVentana(s []punto, ancho, alto float32) []punto {
	out := make([]punto, 0, len(s)+4)
	for _, p := range s {
		if finitos(float64(p.x), float64(p.y)) {
			out = append(out, p)
		}
	}
	bordes := [4]struct {
		eje    int // 0: x, 1: y
		limite float32
		menor  bool // dentro es «menor o igual que el límite»
	}{
		{0, -margenVentana, false},
		{0, ancho + margenVentana, true},
		{1, -margenVentana, false},
		{1, alto + margenVentana, true},
	}
	sig := make([]punto, 0, len(out)+4)
	for _, b := range bordes {
		if len(out) == 0 {
			break
		}
		dentro := func(p punto) bool {
			v := p.x
			if b.eje == 1 {
				v = p.y
			}
			if b.menor {
				return v <= b.limite
			}
			return v >= b.limite
		}
		corte := func(a, c punto) punto {
			av, cv := float64(a.x), float64(c.x)
			if b.eje == 1 {
				av, cv = float64(a.y), float64(c.y)
			}
			t := (float64(b.limite) - av) / (cv - av)
			q := punto{
				x: float32(float64(a.x) + t*(float64(c.x)-float64(a.x))),
				y: float32(float64(a.y) + t*(float64(c.y)-float64(a.y))),
			}
			if b.eje == 0 {
				q.x = b.limite
			} else {
				q.y = b.limite
			}
			return q
		}
		sig = sig[:0]
		prev := out[len(out)-1]
		for _, p := range out {
			switch dp, dq := dentro(p), dentro(prev); {
			case dp && dq:
				sig = append(sig, p)
			case dp:
				sig = append(sig, corte(prev, p), p)
			case dq:
				sig = append(sig, corte(prev, p))
			}
			prev = p
		}
		out, sig = sig, out
	}
	return out
}
